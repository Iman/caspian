// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package ssr

import (
	"context"
	"encoding/binary"
	"net"
	"strconv"
	"sync"

	N "github.com/metacubex/mihomo/common/net"
)

// encodeAddress writes a destination in the SOCKS5 address format.
func encodeAddress(address string) ([]byte, error) {
	host, port, err := net.SplitHostPort(address)
	n, perr := strconv.ParseUint(port, 10, 16)
	if err != nil || perr != nil || host == "" || len(host) > 255 {
		return nil, errAddress
	}
	var out []byte
	if ip := net.ParseIP(host); ip == nil {
		out = append([]byte{3, byte(len(host))}, host...)
	} else if v4 := ip.To4(); v4 != nil {
		out = append([]byte{1}, v4...)
	} else {
		out = append([]byte{4}, ip.To16()...)
	}
	return binary.BigEndian.AppendUint16(out, uint16(n)), nil
}

type namedAddr string

func (a namedAddr) Network() string { return "udp" }
func (a namedAddr) String() string  { return string(a) }

// decodeAddress reads a SOCKS5 address and returns it with its length.
func decodeAddress(p []byte) (net.Addr, int) {
	if len(p) < 2 {
		return nil, 0
	}
	var n int
	switch p[0] {
	case 1:
		n = 1 + net.IPv4len
	case 4:
		n = 1 + net.IPv6len
	case 3:
		n = 2 + int(p[1])
	default:
		return nil, 0
	}
	if len(p) < n+2 {
		return nil, 0
	}
	port := int(binary.BigEndian.Uint16(p[n:]))
	if p[0] == 3 {
		return namedAddr(net.JoinHostPort(string(p[2:n]), strconv.Itoa(port))), n + 2
	}
	return &net.UDPAddr{IP: append(net.IP(nil), p[1:n]...), Port: port}, n + 2
}

// datagrams shows the dialled, connected socket as the net.PacketConn the
// library wraps, and remembers whether the socket itself failed.
type datagrams struct {
	net.Conn
	mu     sync.Mutex
	broken error
}

func (d *datagrams) ReadFrom(p []byte) (int, net.Addr, error) {
	n, err := d.Conn.Read(p)
	d.mu.Lock()
	d.broken = err
	d.mu.Unlock()
	return n, d.RemoteAddr(), err
}

func (d *datagrams) WriteTo(p []byte, _ net.Addr) (int, error) { return d.Conn.Write(p) }

func (d *datagrams) failed() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.broken
}

// ListenPacket opens a UDP association through the server. The server must
// have UDP enabled; obfuscation never applies to UDP in ShadowsocksR.
func (c *Client) ListenPacket(ctx context.Context) (net.PacketConn, error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.ConnectTimeout)
	defer cancel()
	raw, err := c.connect(ctx, "udp")
	if err != nil {
		return nil, err
	}
	socket := &datagrams{Conn: raw}
	layered := c.protocol.PacketConn(c.cipher.PacketConn(N.NewEnhancePacketConn(socket)))
	return &packetConn{PacketConn: layered, client: c, socket: socket, raw: raw}, nil
}

type packetConn struct {
	net.PacketConn // the layered association
	client         *Client
	socket         *datagrams
	raw            net.Conn
	rmu, wmu       sync.Mutex
	buf            [65536]byte
}

func (p *packetConn) WriteTo(b []byte, addr net.Addr) (n int, err error) {
	if addr == nil {
		return 0, errAddress
	}
	header, err := encodeAddress(addr.String())
	if err != nil {
		return 0, err
	}
	p.wmu.Lock()
	defer p.wmu.Unlock()
	if _, err := p.PacketConn.WriteTo(append(header, b...), p.raw.RemoteAddr()); err != nil {
		return 0, clean(err)
	}
	return len(b), nil
}

// ReadFrom skips datagrams that do not decode: anyone can send one.
func (p *packetConn) ReadFrom(b []byte) (int, net.Addr, error) {
	p.rmu.Lock()
	defer p.rmu.Unlock()
	for {
		n, err := p.read()
		if err != nil {
			if sockErr := p.socket.failed(); sockErr != nil {
				return 0, nil, clean(sockErr)
			}
			continue
		}
		from, h := decodeAddress(p.buf[:n])
		if h == 0 {
			continue
		}
		return copy(b, p.buf[h:n]), from, nil
	}
}

func (p *packetConn) read() (n int, err error) {
	defer func() {
		if recover() != nil {
			n, err = 0, errData
		}
	}()
	n, _, err = p.PacketConn.ReadFrom(p.buf[:])
	return n, err
}

func (p *packetConn) Close() error {
	p.client.forget(p.raw)
	return clean(p.raw.Close())
}
