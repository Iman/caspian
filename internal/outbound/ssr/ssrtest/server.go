// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

// Package ssrtest is a minimal origin/plain/aes-256-ctr ShadowsocksR server
// written from the Shadowsocks stream-cipher description, independent of the
// client library, for tests.
package ssrtest

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"io"
	"net"
	"strconv"
	"time"
)

// Start runs the server on addr, for TCP and UDP, until stop is called.
// redirect, when set, names where a destination is really dialled.
func Start(addr, password string, redirect func(network, target string) string) (stop func(), err error) {
	if redirect == nil {
		redirect = func(_, target string) string { return target }
	}
	var key, prev []byte
	for len(key) < 32 {
		sum := md5.Sum(append(prev, password...))
		prev = sum[:]
		key = append(key, prev...)
	}
	block, err := aes.NewCipher(key[:32])
	if err != nil {
		return nil, err
	}
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	pc, err := net.ListenPacket("udp", addr)
	if err != nil {
		_ = l.Close()
		return nil, err
	}
	seal := func(p []byte) []byte {
		out := make([]byte, 16+len(p))
		_, _ = rand.Read(out[:16])
		cipher.NewCTR(block, out[:16]).XORKeyStream(out[16:], p)
		return out
	}
	// split returns the destination and the length of its header: type 1 is an
	// IPv4 address and type 3 a length-prefixed name.
	split := func(p []byte) (string, int) {
		var host string
		n := 0
		switch {
		case len(p) >= 7 && p[0] == 1:
			host, n = net.IP(p[1:5]).String(), 5
		case len(p) >= 2 && p[0] == 3 && len(p) >= 4+int(p[1]):
			host, n = string(p[2:2+int(p[1])]), 2+int(p[1])
		default:
			return "", 0
		}
		return net.JoinHostPort(host, strconv.Itoa(int(p[n])<<8|int(p[n+1]))), n + 2
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				iv := make([]byte, 16)
				if _, err := io.ReadFull(c, iv); err != nil {
					return
				}
				r := cipher.StreamReader{S: cipher.NewCTR(block, iv), R: c}
				head := make([]byte, 2)
				if _, err := io.ReadFull(r, head); err != nil {
					return
				}
				rest := 5
				if head[0] == 3 {
					rest = int(head[1]) + 2
				}
				head = append(head, make([]byte, rest)...)
				if _, err := io.ReadFull(r, head[2:]); err != nil {
					return
				}
				dest, n := split(head)
				if n == 0 {
					return
				}
				d, err := net.Dial("tcp", redirect("tcp", dest))
				if err != nil {
					return
				}
				defer d.Close()
				go func() { _, _ = io.Copy(d, r); d.Close() }()
				out := make([]byte, 16)
				_, _ = rand.Read(out)
				if _, err := c.Write(out); err != nil {
					return
				}
				_, _ = io.Copy(cipher.StreamWriter{S: cipher.NewCTR(block, out), W: c}, d)
			}()
		}
	}()
	go func() {
		buf := make([]byte, 65536)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			if n < 16 {
				continue
			}
			p := make([]byte, n-16)
			cipher.NewCTR(block, buf[:16]).XORKeyStream(p, buf[16:n])
			dest, h := split(p)
			if h == 0 {
				continue
			}
			go func() {
				d, err := net.Dial("udp", redirect("udp", dest))
				if err != nil {
					return
				}
				defer d.Close()
				_ = d.SetDeadline(time.Now().Add(2 * time.Second))
				_, _ = d.Write(p[h:])
				resp := make([]byte, 65536)
				m, err := d.Read(resp)
				if err != nil {
					return
				}
				_, _ = pc.WriteTo(seal(append(p[:h:h], resp[:m]...)), from)
			}()
		}
	}()
	return func() { _ = l.Close(); _ = pc.Close() }, nil
}
