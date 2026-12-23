// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh
//
// Package hysteria1 connects to a Hysteria 1 server through
// github.com/sagernet/sing-quic.
//
// Every socket to the server is opened by the DialFunc given to New.
package hysteria1

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/sagernet/quic-go"
	qtls "github.com/sagernet/sing-quic"
	"github.com/sagernet/sing-quic/hysteria"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	aTLS "github.com/sagernet/sing/common/tls"
)

// DialFunc opens a socket to the server. network is always "udp" here.
type DialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// Config is one Hysteria 1 server and one user of it.
type Config struct {
	Server      string        // host name or IP address, without a port
	Port        int           // may be 0 when Ports is set
	Ports       string        // port hopping, for example "443,20000-30000"
	HopInterval time.Duration // 0 for the library default of 30 seconds, otherwise at least 5 seconds

	Auth     string // auth_str; the coordinator decodes a base64 "auth"
	Obfs     string // xplus password, empty for none
	SNI      string // empty to use Server
	ALPN     string // empty for "hysteria"
	Insecure bool   // skip certificate verification
	CA       []byte // PEM; empty for the system roots

	UpMbps   int // required by the protocol
	DownMbps int // required by the protocol

	RecvWindowConn uint64 // per stream window in bytes, 0 for the default
	RecvWindow     uint64 // per connection window in bytes, 0 for the default
	Protocol       string // "" or "udp"; faketcp and wechat-video are not carried
}

// ErrNoUDP is returned by ListenPacket when the server has UDP turned off.
var ErrNoUDP = errors.New("hysteria1: the server does not carry UDP")

var (
	errServer      = errors.New("hysteria1: server is missing or not a host name or IP address")
	errPort        = errors.New("hysteria1: port is missing or out of range")
	errHop         = errors.New("hysteria1: hop interval must be 0 or at least 5 seconds")
	errAuth        = errors.New("hysteria1: authentication string is too long")
	errSpeed       = errors.New("hysteria1: up and down speed must be from 1 to 100000 Mbps")
	errProtocol    = errors.New("hysteria1: only the udp protocol is carried")
	errCA          = errors.New("hysteria1: no certificate found in the CA")
	errWindow      = errors.New("hysteria1: receive window must be 0 or from 65536 to 1073741824")
	errDial        = errors.New("hysteria1: a dial function is required")
	errStart       = errors.New("hysteria1: the library refused the configuration")
	errDestination = errors.New("hysteria1: destination must be tcp host:port")
	errHandshake   = errors.New("hysteria1: the server did not accept the connection")
	errBroken      = errors.New("hysteria1: connection failed")
)

const maxMbps = 100_000

// Validate reports whether the configuration can be used.
func (c Config) Validate() error {
	if !validHost(c.Server) {
		return errServer
	}
	ports, err := c.portRanges()
	if err != nil || (len(ports) == 0 && c.Port == 0) || c.Port < 0 || c.Port > 65535 {
		return errPort
	}
	if c.HopInterval != 0 && c.HopInterval < 5*time.Second {
		return errHop
	}
	if len(c.Auth) > 65535 {
		return errAuth
	}
	if c.UpMbps < 1 || c.UpMbps > maxMbps || c.DownMbps < 1 || c.DownMbps > maxMbps {
		return errSpeed
	}
	if c.Protocol != "" && c.Protocol != "udp" {
		return errProtocol
	}
	if len(c.CA) != 0 && !x509.NewCertPool().AppendCertsFromPEM(c.CA) {
		return errCA
	}
	for _, w := range []uint64{c.RecvWindowConn, c.RecvWindow} {
		if w != 0 && (w < 1<<16 || w > 1<<30) {
			return errWindow
		}
	}
	return nil
}

// portRanges turns "443,20000-30000" into the library's "a:b" form.
func (c Config) portRanges() ([]string, error) {
	if c.Ports == "" {
		return nil, nil
	}
	var out []string
	for _, part := range strings.Split(c.Ports, ",") {
		from, to, ranged := strings.Cut(strings.TrimSpace(part), "-")
		if !ranged {
			to = from
		}
		a, aerr := strconv.ParseUint(from, 10, 16)
		b, berr := strconv.ParseUint(to, 10, 16)
		if aerr != nil || berr != nil || a == 0 || b < a {
			return nil, errPort
		}
		out = append(out, from+":"+to)
	}
	return out, nil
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

const dialTimeout = 10 * time.Second

// Client carries connections through one Hysteria 1 server, over one QUIC
// connection that is opened on first use and again after it is lost.
type Client struct {
	dial   DialFunc
	inner  *hysteria.Client
	cancel context.CancelFunc

	mu      sync.Mutex
	closed  bool
	sockets map[*socket]struct{}
	wg      sync.WaitGroup
}

// New prepares a client. Nothing is sent until the first connection.
func New(cfg Config, dial DialFunc) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if dial == nil {
		return nil, errDial
	}
	ports, _ := cfg.portRanges()
	tlsConfig := &tls.Config{
		ServerName:         cfg.SNI,
		NextProtos:         []string{cfg.ALPN},
		InsecureSkipVerify: cfg.Insecure,
		MinVersion:         tls.VersionTLS13,
	}
	if tlsConfig.ServerName == "" {
		tlsConfig.ServerName = cfg.Server
	}
	if cfg.ALPN == "" {
		tlsConfig.NextProtos = []string{hysteria.DefaultALPN}
	}
	if len(cfg.CA) != 0 {
		tlsConfig.RootCAs = x509.NewCertPool()
		tlsConfig.RootCAs.AppendCertsFromPEM(cfg.CA)
	}
	ctx, cancel := context.WithCancel(context.Background())
	c := &Client{dial: dial, cancel: cancel, sockets: map[*socket]struct{}{}}
	inner, err := hysteria.NewClient(hysteria.ClientOptions{
		Context:       ctx,
		Dialer:        dialer{c},
		Logger:        logger.NOP(),
		ServerAddress: M.ParseSocksaddrHostPort(cfg.Server, uint16(cfg.Port)),
		ServerPorts:   ports,
		HopInterval:   cfg.HopInterval,
		SendBPS:       uint64(cfg.UpMbps) * hysteria.MbpsToBps,
		ReceiveBPS:    uint64(cfg.DownMbps) * hysteria.MbpsToBps,
		XPlusPassword: cfg.Obfs,
		Password:      cfg.Auth,
		TLSConfig:     stdTLS{tlsConfig},
		QUICOptions: qtls.QUICOptions{
			StreamReceiveWindow:     cfg.RecvWindowConn,
			ConnectionReceiveWindow: cfg.RecvWindow,
		},
	})
	if err != nil {
		cancel()
		return nil, errStart
	}
	c.inner = inner
	return c, nil
}

// DialContext opens a TCP connection to address through the server. A
// destination the server cannot reach is reported by the first Read.
func (c *Client) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	n, perr := strconv.ParseUint(port, 10, 16)
	if (network != "tcp" && network != "tcp4" && network != "tcp6") || err != nil || perr != nil || n == 0 || host == "" || len(host) > 255 {
		return nil, errDestination
	}
	to := M.ParseSocksaddrHostPort(host, uint16(n))
	if c.isClosed() {
		return nil, net.ErrClosed
	}
	conn, err := c.inner.DialConn(ctx, to)
	if err != nil {
		return nil, c.failure(ctx)
	}
	// The library sends the request with the first data. Send it now, so that
	// a destination that speaks first is connected.
	if _, err := conn.Write(nil); err != nil {
		_ = conn.Close()
		return nil, c.failure(ctx)
	}
	return &stream{Conn: conn, remote: to}, nil
}

// ListenPacket opens a UDP session. Each datagram names its own destination, but
// a server can judge the session by the one it is opened with, so destination is
// the real one: a server that rejects private addresses closes 0.0.0.0 at once.
func (c *Client) ListenPacket(ctx context.Context, destination string) (net.PacketConn, error) {
	to := M.ParseSocksaddr(destination)
	if !to.IsValid() || to.Port == 0 {
		return nil, errDestination
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil, net.ErrClosed
	}
	c.wg.Add(1)
	c.mu.Unlock()

	type result struct {
		conn net.PacketConn
		err  error
	}
	done := make(chan result)
	go func() {
		// The library waits for the server's reply without a context. An
		// abandoned attempt ends when the QUIC connection does.
		defer c.wg.Done()
		conn, err := c.inner.ListenPacket(ctx, to)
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
			return &packets{PacketConn: r.conn}, nil
		}
		// The library gives this case no error value of its own.
		if strings.Contains(r.err.Error(), "UDP disabled") {
			return nil, ErrNoUDP
		}
		return nil, c.failure(ctx)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// failure replaces library errors, which can name the server, with our own.
func (c *Client) failure(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.isClosed() {
		return net.ErrClosed
	}
	return errHandshake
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

	_ = c.inner.CloseWithError(net.ErrClosed)
	c.cancel()
	for s := range sockets {
		_ = s.Conn.Close()
	}
	c.wg.Wait()
	return nil
}

// dialer is what the library calls to reach the server, once per connection
// and once per port hop.
type dialer struct{ c *Client }

// DialContext is the only place a socket to the server is made.
func (d dialer) DialContext(ctx context.Context, _ string, destination M.Socksaddr) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()
	conn, err := d.c.dial(ctx, "udp", destination.String())
	if err != nil {
		return nil, errBroken
	}
	s := &socket{Conn: conn, client: d.c}
	d.c.mu.Lock()
	defer d.c.mu.Unlock()
	if d.c.closed {
		_ = conn.Close()
		return nil, net.ErrClosed
	}
	d.c.sockets[s] = struct{}{}
	return s, nil
}

func (d dialer) ListenPacket(context.Context, M.Socksaddr) (net.PacketConn, error) {
	return nil, errBroken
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

// stdTLS gives the library a standard library TLS configuration.
type stdTLS struct{ config *tls.Config }

func (t stdTLS) ServerName() string                { return t.config.ServerName }
func (t stdTLS) SetServerName(name string)         { t.config.ServerName = name }
func (t stdTLS) NextProtos() []string              { return t.config.NextProtos }
func (t stdTLS) SetNextProtos(protos []string)     { t.config.NextProtos = protos }
func (t stdTLS) HandshakeTimeout() time.Duration   { return 0 }
func (t stdTLS) SetHandshakeTimeout(time.Duration) {}
func (t stdTLS) STDConfig() (*tls.Config, error)   { return t.config, nil }
func (t stdTLS) Client(c net.Conn) (aTLS.Conn, error) {
	return tls.Client(c, t.config), nil
}
func (t stdTLS) Clone() aTLS.Config { return stdTLS{t.config.Clone()} }

// maxDatagramFrame is what official Hysteria 1 clients advertise. The official
// server sizes its UDP fragments by this value alone. With quic-go's default of
// 16383 it queues a reply larger than a packet that can never be sent, and no
// later reply passes it.
const maxDatagramFrame = 1200

// The methods below make stdTLS a qtls.Config, which is how the library lets a
// caller adjust the QUIC configuration it dials with.
func (t stdTLS) Dial(ctx context.Context, conn net.Conn, config *quic.Config) (*quic.Conn, error) {
	config = config.Clone()
	config.MaxDatagramFrameSize = maxDatagramFrame
	return quic.DialConn(ctx, conn, t.config, config)
}

func (t stdTLS) DialEarly(ctx context.Context, conn net.Conn, config *quic.Config) (*quic.Conn, error) {
	return t.Dial(ctx, conn, config)
}

// The library uses these two for HTTP/3 only, which Hysteria 1 does not speak.
func (t stdTLS) CreateTransport(net.Conn, **quic.Conn, *quic.Config) http.RoundTripper {
	return nil
}

func (t stdTLS) CreatePacketTransport(net.PacketConn, net.Addr, **quic.Conn, *quic.Config) http.RoundTripper {
	return nil
}

var _ qtls.Config = stdTLS{}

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

type packets struct{ net.PacketConn }

func (p *packets) ReadFrom(b []byte) (int, net.Addr, error) {
	n, addr, err := p.PacketConn.ReadFrom(b)
	return n, addr, scrub(err)
}

func (p *packets) WriteTo(b []byte, addr net.Addr) (int, error) {
	to := M.ParseSocksaddr(addr.String())
	if !to.IsValid() || to.Port == 0 {
		return 0, errDestination
	}
	n, err := p.PacketConn.WriteTo(b, to)
	return n, scrub(err)
}

// Sends never block, so the library has no write deadline to set.
func (p *packets) SetDeadline(t time.Time) error    { return p.PacketConn.SetReadDeadline(t) }
func (p *packets) SetWriteDeadline(time.Time) error { return nil }

func scrub(err error) error {
	var ne net.Error
	switch {
	case err == nil, err == io.EOF:
		return err
	case errors.Is(err, net.ErrClosed), errors.Is(err, os.ErrClosed), errors.Is(err, io.ErrClosedPipe):
		return net.ErrClosed
	case errors.Is(err, os.ErrDeadlineExceeded), errors.As(err, &ne) && ne.Timeout():
		return os.ErrDeadlineExceeded
	default:
		return errBroken
	}
}
