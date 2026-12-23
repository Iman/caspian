// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh
//
// Package mieru connects to a mieru server through github.com/enfein/mieru.
//
// Every socket to the server is opened by the DialFunc given to New. The mieru
// library is handed a documentation address in place of the server, so it never
// resolves a name and never knows where the server is.
//
// mieru derives its keys from the wall clock. The client and the server must
// agree on the time to within a few minutes, or the server ignores the client.
package mieru

import (
	"context"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/enfein/mieru/v3/apis/client"
	apicommon "github.com/enfein/mieru/v3/apis/common"
	"github.com/enfein/mieru/v3/apis/model"
	"github.com/enfein/mieru/v3/pkg/appctl/appctlpb"
	mlog "github.com/enfein/mieru/v3/pkg/log"
	"github.com/enfein/mieru/v3/pkg/stderror"
	"google.golang.org/protobuf/proto"
)

// Caspian logs nothing from the library: its lines name the server and the
// local socket. The library's client API installs an empty formatter, which any
// other user of the library can replace, so the output is discarded as well.
func init() { mlog.SetOutput(io.Discard) }

// DialFunc opens a socket to the server. network is "tcp" or "udp".
type DialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// PortBinding is a port, or a range of ports, and the transport spoken on it.
type PortBinding struct {
	Port      int
	EndPort   int    // 0 for a single port, otherwise the last port of a range
	Transport string // "TCP" or "UDP"
}

// Config is one mieru server and one user of it.
type Config struct {
	Server       string // host name or IP address, without a port
	Ports        []PortBinding
	Username     string
	Password     string
	MTU          int    // 0 for the library default, otherwise 1280 to 1500
	Multiplexing string // "", MULTIPLEXING_OFF, _LOW, _MIDDLE or _HIGH
}

var (
	errServer       = errors.New("mieru: server is missing or not a host name or IP address")
	errPorts        = errors.New("mieru: a port binding is missing, out of range or has an unknown transport")
	errUsername     = errors.New("mieru: user name is missing or longer than 64 bytes")
	errPassword     = errors.New("mieru: password is missing or longer than 64 bytes")
	errMTU          = errors.New("mieru: MTU must be 0 or from 1280 to 1500")
	errMultiplexing = errors.New("mieru: unknown multiplexing level")
	errDial         = errors.New("mieru: a dial function is required")
	errStart        = errors.New("mieru: the library refused the configuration")
	errDestination  = errors.New("mieru: destination must be tcp host:port")
	errHandshake    = errors.New("mieru: the server did not accept the connection")
	errBroken       = errors.New("mieru: connection failed")
)

// Validate reports whether the configuration can be used.
func (c Config) Validate() error {
	if !validHost(c.Server) {
		return errServer
	}
	if len(c.Ports) == 0 {
		return errPorts
	}
	for _, p := range c.Ports {
		t := strings.ToUpper(p.Transport)
		if p.Port < 1 || p.Port > 65535 || (t != "TCP" && t != "UDP") ||
			(p.EndPort != 0 && (p.EndPort < p.Port || p.EndPort > 65535)) {
			return errPorts
		}
	}
	if c.Username == "" || len(c.Username) > 64 {
		return errUsername
	}
	if c.Password == "" || len(c.Password) > 64 {
		return errPassword
	}
	if c.MTU != 0 && (c.MTU < 1280 || c.MTU > 1500) {
		return errMTU
	}
	if c.Multiplexing != "" {
		if _, ok := appctlpb.MultiplexingLevel_value[c.Multiplexing]; !ok {
			return errMultiplexing
		}
	}
	return nil
}

func validHost(h string) bool {
	if h == "" || len(h) > 253 {
		return false
	}
	if _, err := netip.ParseAddr(h); err == nil {
		return true
	}
	return strings.IndexFunc(h, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' && r != '-' && r != '_'
	}) < 0
}

// placeholder stands in for the server inside the library (RFC 5737).
const placeholder = "192.0.2.1"

const dialTimeout = 10 * time.Second

// Client carries connections through one mieru server.
type Client struct {
	server string
	dial   DialFunc
	inner  client.Client

	mu      sync.Mutex
	closed  bool
	sockets map[*socket]struct{}
	wg      sync.WaitGroup
}

// New starts a client. Nothing is sent until the first connection.
func New(cfg Config, dial DialFunc) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if dial == nil {
		return nil, errDial
	}
	bindings := make([]*appctlpb.PortBinding, 0, len(cfg.Ports))
	for _, p := range cfg.Ports {
		b := &appctlpb.PortBinding{Protocol: appctlpb.TransportProtocol_TCP.Enum()}
		if strings.EqualFold(p.Transport, "UDP") {
			b.Protocol = appctlpb.TransportProtocol_UDP.Enum()
		}
		if p.EndPort != 0 {
			b.PortRange = proto.String(strconv.Itoa(p.Port) + "-" + strconv.Itoa(p.EndPort))
		} else {
			b.Port = proto.Int32(int32(p.Port))
		}
		bindings = append(bindings, b)
	}
	profile := &appctlpb.ClientProfile{
		ProfileName: proto.String("caspian"),
		User:        &appctlpb.User{Name: proto.String(cfg.Username), Password: proto.String(cfg.Password)},
		Servers:     []*appctlpb.ServerEndpoint{{IpAddress: proto.String(placeholder), PortBindings: bindings}},
	}
	if cfg.MTU != 0 {
		profile.Mtu = proto.Int32(int32(cfg.MTU))
	}
	if cfg.Multiplexing != "" {
		level := appctlpb.MultiplexingLevel(appctlpb.MultiplexingLevel_value[cfg.Multiplexing])
		profile.Multiplexing = &appctlpb.MultiplexingConfig{Level: level.Enum()}
	}
	c := &Client{server: cfg.Server, dial: dial, inner: client.NewClient(), sockets: map[*socket]struct{}{}}
	if err := c.inner.Store(&client.ClientConfig{Profile: profile, Dialer: dialer{c}, PacketDialer: dialer{c}}); err != nil {
		return nil, errStart
	}
	if err := c.inner.Start(); err != nil {
		return nil, errStart
	}
	return c, nil
}

// DialContext opens a TCP connection to address through the server.
func (c *Client) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	n, perr := strconv.ParseUint(port, 10, 16)
	if (network != "tcp" && network != "tcp4" && network != "tcp6") || err != nil || perr != nil || n == 0 || host == "" || len(host) > 255 {
		return nil, errDestination
	}
	to := model.NetAddrSpec{Net: "tcp", AddrSpec: model.AddrSpec{Port: int(n)}}
	if ip := net.ParseIP(host); ip != nil {
		to.IP = ip
	} else {
		to.FQDN = host
	}
	conn, err := c.connect(ctx, to)
	if err != nil {
		return nil, err
	}
	return &stream{Conn: conn, remote: to}, nil
}

// ListenPacket opens a UDP association. Each datagram names its own destination.
func (c *Client) ListenPacket(ctx context.Context) (net.PacketConn, error) {
	conn, err := c.connect(ctx, model.NetAddrSpec{Net: "udp", AddrSpec: model.AddrSpec{IP: net.IPv4zero}})
	if err != nil {
		return nil, err
	}
	tunnel := apicommon.NewUDPAssociateWrapper(apicommon.NewPacketOverStreamTunnel(conn), apicommon.UDPAssociateReadFromFQDN{})
	return &packets{PacketConn: tunnel, buf: make([]byte, 65535)}, nil
}

// connect runs the library's dial and handshake, which only partly honour ctx.
// An abandoned attempt ends by the library's 10 second read limit or by Close.
func (c *Client) connect(ctx context.Context, to net.Addr) (net.Conn, error) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil, net.ErrClosed
	}
	c.wg.Add(1)
	c.mu.Unlock()

	type result struct {
		conn net.Conn
		err  error
	}
	done := make(chan result)
	go func() {
		defer c.wg.Done()
		conn, err := c.inner.DialContext(ctx, to)
		if err != nil && conn != nil {
			_ = conn.Close()
		}
		select {
		case done <- result{conn, err}:
		case <-ctx.Done():
			if err == nil {
				_ = conn.Close()
			}
		}
	}()
	select {
	case r := <-done:
		if r.err == nil {
			return r.conn, nil
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if c.isClosed() {
			return nil, net.ErrClosed
		}
		return nil, errHandshake
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (c *Client) isClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

// Close ends every connection and socket of the client.
func (c *Client) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	sockets := c.sockets
	c.sockets = nil
	c.mu.Unlock()

	_ = c.inner.Stop()
	// The library can finish a dial after Stop has swept its list, so the
	// sockets are closed here as well.
	for s := range sockets {
		_ = s.Conn.Close()
	}
	c.wg.Wait()
	return nil
}

// open is the only place a socket to the server is made.
func (c *Client) open(ctx context.Context, network, libraryAddress string) (*socket, error) {
	_, port, err := net.SplitHostPort(libraryAddress)
	if err != nil {
		return nil, errBroken
	}
	ctx, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()
	conn, err := c.dial(ctx, network, net.JoinHostPort(c.server, port))
	if err != nil {
		return nil, errBroken
	}
	s := &socket{Conn: conn, client: c}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		_ = conn.Close()
		return nil, net.ErrClosed
	}
	c.sockets[s] = struct{}{}
	return s, nil
}

// dialer is what the library calls to reach the server.
type dialer struct{ c *Client }

func (d dialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	s, err := d.c.open(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (d dialer) ListenPacket(ctx context.Context, network, laddr, raddr string) (net.PacketConn, error) {
	peer, err := netip.ParseAddrPort(raddr)
	if err != nil {
		return nil, errBroken
	}
	s, err := d.c.open(ctx, "udp", raddr)
	if err != nil {
		return nil, err
	}
	return &connected{socket: s, peer: net.UDPAddrFromAddrPort(peer)}, nil
}

type socket struct {
	net.Conn
	client *Client
}

func (s *socket) Close() error {
	s.client.mu.Lock()
	delete(s.client.sockets, s)
	s.client.mu.Unlock()
	return s.Conn.Close()
}

// connected presents a connected UDP socket as the PacketConn the library wants.
type connected struct {
	*socket
	peer net.Addr
}

func (c *connected) ReadFrom(p []byte) (int, net.Addr, error) {
	n, err := c.Read(p)
	return n, c.peer, err
}

func (c *connected) WriteTo(p []byte, _ net.Addr) (int, error) { return c.Write(p) }

// stream keeps library error text, which can name addresses, inside the package.
type stream struct {
	net.Conn
	remote net.Addr
}

func (s *stream) Read(p []byte) (int, error) {
	n, err := s.Conn.Read(p)
	return n, scrub(err)
}

func (s *stream) Write(p []byte) (int, error) {
	n, err := s.Conn.Write(p)
	return n, scrub(err)
}

func (s *stream) RemoteAddr() net.Addr { return s.remote }

type packets struct {
	net.PacketConn
	rmu, wmu sync.Mutex
	buf      []byte // whole datagrams are read here, so a short read cannot break the framing
}

func (p *packets) ReadFrom(b []byte) (int, net.Addr, error) {
	p.rmu.Lock()
	defer p.rmu.Unlock()
	n, addr, err := p.PacketConn.ReadFrom(p.buf)
	if err != nil {
		return 0, nil, scrub(err)
	}
	return copy(b, p.buf[:n]), addr, nil
}

func (p *packets) WriteTo(b []byte, addr net.Addr) (int, error) {
	p.wmu.Lock()
	defer p.wmu.Unlock()
	n, err := p.PacketConn.WriteTo(b, addr)
	return n, scrub(err)
}

func scrub(err error) error {
	switch {
	case err == nil, err == io.EOF:
		return err
	case errors.Is(err, net.ErrClosed), errors.Is(err, io.ErrClosedPipe):
		return net.ErrClosed
	// The library reports an expired deadline with an error of its own.
	case errors.Is(err, os.ErrDeadlineExceeded), stderror.IsTimeout(err):
		return os.ErrDeadlineExceeded
	default:
		return errBroken
	}
}
