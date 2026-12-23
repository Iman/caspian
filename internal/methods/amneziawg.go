// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package methods

// AmneziaWG: github.com/amnezia-vpn/amneziawg-go's device over the engine's own
// userspace network stack (proxy/wireguard, CreateNetTUN). amneziawg-go's
// tun/netstack is built on gvisor, which the engine does not use.
//
// amneziawg-go keeps the message types in package variables, so one process
// can run one set of AmneziaWG parameters at a time. This program runs one
// proxy outbound.

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strings"
	"sync"

	awgconn "github.com/amnezia-vpn/amneziawg-go/conn"
	"github.com/amnezia-vpn/amneziawg-go/device"
	"github.com/amnezia-vpn/amneziawg-go/device/awg"
	awgtun "github.com/amnezia-vpn/amneziawg-go/tun"
	xlog "github.com/xtls/xray-core/common/log"
	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/features/dns"
	"github.com/xtls/xray-core/infra/conf"
	xtun "github.com/xtls/xray-core/proxy/tun"
	"github.com/xtls/xray-core/proxy/wireguard"
	"golang.zx2c4.com/wireguard/tun"
)

const defaultMTU = 1420

// NetstackTUN is the engine's userspace stack as an amneziawg-go device sees
// it. Exported for the test server, which gives a handler to take what arrives.
func NetstackTUN(addresses []netip.Addr, mtu int, handler xtun.ConnectionHandler) (awgtun.Device, *wireguard.Net, error) {
	dev, netstack, err := wireguard.CreateNetTUN(addresses, nil, mtu, handler)
	if err != nil {
		return nil, nil, err
	}
	t := &tunAdapter{Device: dev, events: make(chan awgtun.Event, 10)}
	go func() {
		defer close(t.events)
		for e := range dev.Events() {
			t.events <- awgtun.Event(e)
		}
	}()
	return t, netstack, nil
}

// tunAdapter differs from the engine's device only in the type of its events.
type tunAdapter struct {
	tun.Device
	events chan awgtun.Event
}

func (t *tunAdapter) Events() <-chan awgtun.Event { return t.events }

type wireGuardSettings struct {
	SecretKey string   `json:"secretKey"`
	Address   []string `json:"address"`
	Peers     []struct {
		PublicKey    string   `json:"publicKey"`
		PreSharedKey string   `json:"preSharedKey"`
		Endpoint     string   `json:"endpoint"`
		KeepAlive    uint32   `json:"keepAlive"`
		AllowedIPs   []string `json:"allowedIPs"`
	} `json:"peers"`
	MTU                            int
	Jc, Jmin, Jmax, S1, S2         int
	H1, H2, H3, H4                 uint32
	I1, I2, I3, I4, I5, J1, J2, J3 string
	ITime                          int64 `json:"itime"`
}

// uapi writes the device configuration. Device-wide lines come before the
// peer's.
func (s *wireGuardSettings) uapi() (string, error) {
	var b strings.Builder
	var bad bool
	key := func(name, value string) {
		h, err := conf.ParseWireGuardKey(value)
		if raw, derr := hex.DecodeString(h); err != nil || derr != nil || len(raw) != 32 {
			bad = true
		}
		fmt.Fprintf(&b, "%s=%s\n", name, h)
	}
	// A line break in a value would add a line of its own.
	line := func(name, value string) {
		bad = bad || strings.ContainsAny(value, "\r\n")
		fmt.Fprintf(&b, "%s=%s\n", name, value)
	}
	key("private_key", s.SecretKey)
	for name, v := range map[string]int64{
		"jc": int64(s.Jc), "jmin": int64(s.Jmin), "jmax": int64(s.Jmax), "s1": int64(s.S1), "s2": int64(s.S2),
		"h1": int64(s.H1), "h2": int64(s.H2), "h3": int64(s.H3), "h4": int64(s.H4), "itime": s.ITime,
	} {
		if v != 0 {
			fmt.Fprintf(&b, "%s=%d\n", name, v)
		}
	}
	for _, p := range []struct{ name, value string }{
		{"i1", s.I1}, {"i2", s.I2}, {"i3", s.I3}, {"i4", s.I4}, {"i5", s.I5},
		{"j1", s.J1}, {"j2", s.J2}, {"j3", s.J3},
	} {
		if p.value == "" {
			continue
		}
		if _, err := awg.Parse(p.name, p.value); err != nil {
			bad = true
		}
		line(p.name, p.value)
	}
	peer := s.Peers[0]
	key("public_key", peer.PublicKey)
	if peer.PreSharedKey != "" {
		key("preshared_key", peer.PreSharedKey)
	}
	line("endpoint", peer.Endpoint)
	for _, a := range peer.AllowedIPs {
		line("allowed_ip", a)
	}
	if peer.KeepAlive != 0 {
		fmt.Fprintf(&b, "persistent_keepalive_interval=%d\n", peer.KeepAlive)
	}
	if bad {
		return "", errConfig
	}
	return b.String(), nil
}

func parseAmneziaWG(o outbound) (*method, error) {
	var s wireGuardSettings
	if json.Unmarshal(o.Settings, &s) != nil || len(s.Peers) != 1 || len(s.Address) == 0 {
		return nil, errConfig
	}
	var addresses []netip.Addr
	var has4, has6 bool
	for _, a := range s.Address {
		addr, err := netip.ParseAddr(a)
		if err != nil {
			return nil, errConfig
		}
		has4, has6 = has4 || addr.Is4(), has6 || addr.Is6()
		addresses = append(addresses, addr)
	}
	host, port, err := net.SplitHostPort(s.Peers[0].Endpoint)
	if err != nil {
		return nil, errConfig
	}
	p, err := xnet.PortFromString(port)
	if err != nil {
		return nil, errConfig
	}
	config, err := s.uapi()
	if err != nil {
		return nil, err
	}
	mtu := s.MTU
	if mtu == 0 {
		mtu = defaultMTU
	}
	m := &method{protocol: "amneziawg", server: xnet.ParseAddress(host), port: p}
	m.start = func(h *Handler) (tunnel, error) {
		tunDevice, netstack, err := NetstackTUN(addresses, mtu, nil)
		if err != nil {
			return nil, errors.New("the userspace network stack did not start")
		}
		dev := device.NewDevice(tunDevice, &bind{h: h}, &device.Logger{
			Verbosef: func(string, ...any) {},
			// The engine's log ring redacts what it is given.
			Errorf: func(format string, args ...any) {
				xlog.Record(&xlog.GeneralMessage{Severity: xlog.Severity_Error, Content: fmt.Sprintf(format, args...)})
			},
		})
		t := &awgTunnel{dev: dev, net: netstack, dns: h.dns, ip: dns.IPOption{IPv4Enable: has4, IPv6Enable: has6}}
		// The library's error can quote the line it choked on, so it is not
		// passed on.
		if dev.IpcSet(config) != nil || dev.Up() != nil {
			dev.Close()
			return nil, errConfig
		}
		return t, nil
	}
	return m, nil
}

type awgTunnel struct {
	dev *device.Device
	net *wireguard.Net
	dns dns.Client
	ip  dns.IPOption
}

// resolve turns a destination into an address. A name is looked up with the
// engine's DNS, which goes through this tunnel, and only in the families the
// profile has an address for.
func (t *awgTunnel) resolve(d xnet.Destination) (netip.AddrPort, error) {
	addr := d.Address
	if addr.Family().IsDomain() {
		ips, _, err := t.dns.LookupIP(addr.Domain(), t.ip)
		if err != nil {
			return netip.AddrPort{}, err
		}
		if len(ips) == 0 {
			return netip.AddrPort{}, dns.ErrEmptyResponse
		}
		addr = xnet.IPAddress(ips[0])
	}
	a, ok := netip.AddrFromSlice(addr.IP())
	if !ok {
		return netip.AddrPort{}, errConfig
	}
	return netip.AddrPortFrom(a.Unmap(), d.Port.Value()), nil
}

func (t *awgTunnel) DialTCP(ctx context.Context, dest xnet.Destination) (net.Conn, error) {
	to, err := t.resolve(dest)
	if err != nil {
		return nil, err
	}
	return t.net.DialContextTCPAddrPort(ctx, to)
}

func (t *awgTunnel) ListenPacket(_ context.Context, dest xnet.Destination) (packetConn, error) {
	to, err := t.resolve(dest)
	if err != nil {
		return nil, err
	}
	conn, err := t.net.DialUDPAddrPort(netip.AddrPort{}, to)
	if err != nil {
		return nil, err
	}
	// The stack's datagram socket, which takes any destination.
	packets, ok := conn.(net.PacketConn)
	if !ok {
		_ = conn.Close()
		return nil, errConfig
	}
	return &netstackPackets{PacketConn: packets, t: t}, nil
}

func (t *awgTunnel) Close() error {
	t.dev.Close()
	return nil
}

type netstackPackets struct {
	net.PacketConn
	t *awgTunnel
}

func (n *netstackPackets) ReadFrom(p []byte) (int, xnet.Destination, error) {
	size, addr, err := n.PacketConn.ReadFrom(p)
	if err != nil {
		return 0, xnet.Destination{}, err
	}
	return size, xnet.DestinationFromAddr(addr), nil
}

func (n *netstackPackets) WriteTo(p []byte, dest xnet.Destination) error {
	to, err := n.t.resolve(dest)
	if err != nil {
		return err
	}
	_, err = n.PacketConn.WriteTo(p, net.UDPAddrFromAddrPort(to))
	return err
}

// bind carries the device's datagrams over one socket from Handler.open,
// reopened on the next send if it fails.
type bind struct {
	h *Handler

	mu     sync.Mutex
	conn   net.Conn
	in     chan []byte
	closed chan struct{}
}

func (b *bind) Open(port uint16) ([]awgconn.ReceiveFunc, uint16, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	in, closed := make(chan []byte, 256), make(chan struct{})
	b.in, b.closed = in, closed
	receive := func(packets [][]byte, sizes []int, endpoints []awgconn.Endpoint) (int, error) {
		select {
		case p := <-in:
			sizes[0], endpoints[0] = copy(packets[0], p), endpoint{}
			return 1, nil
		case <-closed:
			return 0, net.ErrClosed
		}
	}
	return []awgconn.ReceiveFunc{receive}, port, nil
}

func (b *bind) socket() (net.Conn, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed == nil {
		return nil, os.ErrClosed
	}
	if b.conn != nil {
		return b.conn, nil
	}
	ctx, cancel := context.WithTimeout(b.h.ctx, dialTimeout)
	defer cancel()
	conn, err := b.h.open(ctx, b.h.serverDest(xnet.Network_UDP))
	if err != nil {
		return nil, err
	}
	b.conn = conn
	go b.read(conn, b.in, b.closed)
	return conn, nil
}

func (b *bind) read(conn net.Conn, in chan<- []byte, closed <-chan struct{}) {
	defer b.drop(conn)
	packet := make([]byte, device.MaxMessageSize)
	for {
		n, err := conn.Read(packet)
		if err != nil {
			return
		}
		select {
		case in <- append([]byte(nil), packet[:n]...):
		case <-closed:
			return
		}
	}
}

func (b *bind) drop(conn net.Conn) {
	b.mu.Lock()
	if b.conn == conn {
		b.conn = nil
	}
	b.mu.Unlock()
	_ = conn.Close()
}

func (b *bind) Close() error {
	b.mu.Lock()
	conn, closed := b.conn, b.closed
	b.conn, b.closed = nil, nil
	b.mu.Unlock()
	if closed != nil {
		close(closed)
	}
	if conn != nil {
		return conn.Close()
	}
	return nil
}

func (b *bind) Send(packets [][]byte, _ awgconn.Endpoint) error {
	conn, err := b.socket()
	if err != nil {
		return err
	}
	for _, p := range packets {
		if _, err := conn.Write(p); err != nil {
			b.drop(conn)
			return err
		}
	}
	return nil
}

func (b *bind) SetMark(uint32) error { return nil } // the dialer applies marks
func (b *bind) BatchSize() int       { return 1 }

func (b *bind) ParseEndpoint(string) (awgconn.Endpoint, error) { return endpoint{}, nil }

// endpoint is the one peer. Where it is, is the Handler's business.
type endpoint struct{}

func (endpoint) ClearSrc()           {}
func (endpoint) SrcToString() string { return "" }
func (endpoint) DstToString() string { return "server" }
func (endpoint) DstToBytes() []byte  { return []byte("server") }
func (endpoint) DstIP() netip.Addr   { return netip.Addr{} }
func (endpoint) SrcIP() netip.Addr   { return netip.Addr{} }
