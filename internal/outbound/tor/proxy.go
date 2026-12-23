// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net"
	"slices"
	"strconv"
	"sync"
	"time"
)

const (
	handshakeTimeout = 10 * time.Second
	upstreamTimeout  = 30 * time.Second
)

// loopback is the SOCKS5 proxy tor and its transport reach the network through.
// It asks for a password made for this client, so that no other local process
// can use the uplink through it.
type loopback struct {
	addr, user, pass string

	dial    DialFunc
	allowed []string // Config.Endpoints: the caller has routes for these only
	ctx     context.Context
	cancel  context.CancelFunc
	listen  net.Listener
	wg      sync.WaitGroup
}

// secret is hex, because tor writes both into a proxy URI without escaping.
func secret() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // never fails
	return hex.EncodeToString(b)
}

// newLoopback serves a proxy that will dial the allowed host:ports only.
func newLoopback(dial DialFunc, allowed []string) (*loopback, error) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	p := &loopback{addr: l.Addr().String(), user: secret(), pass: secret(), dial: dial, allowed: allowed, listen: l}
	p.ctx, p.cancel = context.WithCancel(context.Background())
	p.wg.Add(1)
	go p.accept()
	return p, nil
}

func (p *loopback) accept() {
	defer p.wg.Done()
	for {
		c, err := p.listen.Accept()
		if err != nil {
			if p.ctx.Err() != nil {
				return
			}
			time.Sleep(50 * time.Millisecond)
			continue
		}
		p.wg.Add(1)
		go p.serve(c)
	}
}

func (p *loopback) close() error {
	p.cancel()
	err := p.listen.Close()
	p.wg.Wait()
	return err
}

func (p *loopback) serve(c net.Conn) {
	defer p.wg.Done()
	defer c.Close()
	defer context.AfterFunc(p.ctx, func() { _ = c.Close() })()

	_ = c.SetDeadline(time.Now().Add(handshakeTimeout))
	dest, ok := p.handshake(c)
	if !ok {
		return
	}
	// version, reply, reserved, IPv4 0.0.0.0:0
	reply := []byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0}
	if !slices.Contains(p.allowed, dest) {
		reply[1] = 2 // not allowed by the ruleset
		_, _ = c.Write(reply)
		return
	}
	ctx, cancel := context.WithTimeout(p.ctx, upstreamTimeout)
	up, err := p.dial(ctx, "tcp", dest)
	cancel()
	if err != nil {
		reply[1] = 1
		_, _ = c.Write(reply)
		return
	}
	defer up.Close()
	defer context.AfterFunc(p.ctx, func() { _ = up.Close() })()
	if _, err := c.Write(reply); err != nil {
		return
	}
	_ = c.SetDeadline(time.Time{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = io.Copy(up, c)
		_, _ = up.Close(), c.Close()
	}()
	_, _ = io.Copy(c, up)
	_, _ = up.Close(), c.Close()
	<-done
}

// handshake speaks RFC 1928 and 1929: password, then CONNECT.
func (p *loopback) handshake(c net.Conn) (string, bool) {
	read := func(n int) []byte {
		b := make([]byte, n)
		if _, err := io.ReadFull(c, b); err != nil {
			return nil
		}
		return b
	}
	counted := func() []byte {
		n := read(1)
		if n == nil {
			return nil
		}
		return read(int(n[0]))
	}
	if v := read(1); v == nil || v[0] != 5 {
		return "", false
	}
	offered := false
	for _, m := range counted() {
		offered = offered || m == 2
	}
	if !offered {
		_, _ = c.Write([]byte{5, 0xff})
		return "", false
	}
	if _, err := c.Write([]byte{5, 2}); err != nil {
		return "", false
	}
	if v := read(1); v == nil || v[0] != 1 {
		return "", false
	}
	user, pass := counted(), counted()
	if subtle.ConstantTimeCompare(user, []byte(p.user))&subtle.ConstantTimeCompare(pass, []byte(p.pass)) != 1 {
		_, _ = c.Write([]byte{1, 1})
		return "", false
	}
	if _, err := c.Write([]byte{1, 0}); err != nil {
		return "", false
	}
	head := read(4)
	if head == nil || head[0] != 5 || head[1] != 1 {
		return "", false
	}
	var host string
	switch head[3] {
	case 1:
		if ip := read(net.IPv4len); ip != nil {
			host = net.IP(ip).String()
		}
	case 4:
		if ip := read(net.IPv6len); ip != nil {
			host = net.IP(ip).String()
		}
	case 3:
		host = string(counted())
	}
	port := read(2)
	if host == "" || port == nil {
		return "", false
	}
	return canonical(host, strconv.Itoa(int(binary.BigEndian.Uint16(port)))), true
}
