// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh
//
// Package dnstunnel is a dnstt-compatible DNS tunnel client.
//
// The tunnel carries byte streams to whatever the tunnel server forwards to;
// that far end must be a SOCKS5 proxy. Queries go to a recursive resolver over
// UDP, DoT or DoH, and every socket is opened with the caller's DialFunc.
package dnstunnel

import (
	"context"
	"crypto/x509"
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/net2share/vaydns/client"
	"github.com/net2share/vaydns/dns"
	"github.com/net2share/vaydns/noise"
	"github.com/net2share/vaydns/turbotunnel"
	kcp "github.com/xtaci/kcp-go/v5"
	"github.com/xtaci/smux"
	"golang.org/x/net/proxy"

	_ "caspianbyoc.org/caspian/internal/outbound/quiet" // the libraries log nothing
)

// DialFunc is the only way this package may open a socket towards the internet.
type DialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// Resolver transports and far-end kinds.
const (
	TransportUDP = "udp"
	TransportDoT = "dot"
	TransportDoH = "doh"
	FarEndSOCKS5 = "socks5"
)

// ErrNoUDP means the tunnel carries one byte stream only.
var ErrNoUDP = errors.New("dnstunnel: this tunnel cannot carry UDP")

// Errors never carry a value from the Config or an address.
var (
	errClosed  = errors.New("dnstunnel: client is closed")
	errTunnel  = errors.New("dnstunnel: no answer from the tunnel server (check the domain, key and resolver)")
	errStream  = errors.New("dnstunnel: could not open a stream in the tunnel")
	errFarEnd  = errors.New("dnstunnel: the far-end SOCKS5 proxy refused the connection or did not answer")
	errNetwork = errors.New("dnstunnel: unsupported network")
	errNoDial  = errors.New("dnstunnel: no dial function")
)

const (
	defaultConnectTimeout = 30 * time.Second
	// minMTU is the smallest KCP MTU the library accepts.
	minMTU = 50
)

// Config describes one tunnel.
type Config struct {
	Domain    string // zone delegated to the tunnel server
	PublicKey string // server's Noise public key, 64 hex digits
	Transport string // TransportUDP, TransportDoT or TransportDoH
	Resolver  string // host:port for UDP and DoT, https URL for DoH
	FarEnd    string // what the server forwards to; only FarEndSOCKS5
	Username  string // optional, for the far-end SOCKS5 proxy
	Password  string
	// VayDNS selects the VayDNS wire format. The default is the ordinary
	// dnstt format.
	VayDNS bool
	// ConnectTimeout bounds one DialContext; zero means 30 seconds.
	ConnectTimeout time.Duration

	rootCAs *x509.CertPool // tests only
}

type parsed struct {
	domain dns.Name
	key    []byte
	wire   turbotunnel.WireConfig
	maxQ   int
	mtu    int
}

// Validate reports the first bad field without echoing its value.
func (c Config) Validate() error {
	_, err := c.parse()
	return err
}

func (c Config) parse() (p parsed, err error) {
	bad := func(what string) (parsed, error) { return parsed{}, errors.New("dnstunnel: " + what) }
	p.domain, err = dns.ParseName(c.Domain)
	if err != nil || len(p.domain) == 0 || strings.Contains(c.Domain, "..") {
		return bad("tunnel domain is missing or not a domain name")
	}
	p.key, err = noise.DecodeKey(c.PublicKey)
	if err != nil {
		return bad("public key must be 64 hex digits")
	}
	p.wire, p.maxQ = turbotunnel.WireConfig{ClientIDSize: 8, Compat: true}, 253
	if c.VayDNS {
		p.wire, p.maxQ = turbotunnel.WireConfig{ClientIDSize: 2}, 101
	}
	p.mtu = client.DNSNameCapacity(p.domain, p.maxQ, 0) - p.wire.DataOverhead()
	if p.mtu < minMTU {
		return bad("tunnel domain is too long to leave room for data")
	}
	switch c.Transport {
	case TransportUDP, TransportDoT:
		host, port, err := net.SplitHostPort(c.Resolver)
		n, perr := strconv.ParseUint(port, 10, 16)
		if err != nil || host == "" || perr != nil || n == 0 {
			return bad("resolver must be host:port")
		}
	case TransportDoH:
		u, err := url.Parse(c.Resolver)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" {
			return bad("DoH resolver must be an https URL")
		}
	default:
		return bad("resolver transport must be udp, dot or doh")
	}
	if c.FarEnd != FarEndSOCKS5 {
		return bad("far end must be socks5")
	}
	if (c.Username == "") != (c.Password == "") || len(c.Username) > 255 || len(c.Password) > 255 {
		return bad("SOCKS5 user name and password go together, each at most 255 bytes")
	}
	if c.ConnectTimeout < 0 {
		return bad("connect timeout is negative")
	}
	return p, nil
}

// Client is one configured tunnel. Its session is made on first use and made
// again after it dies.
type Client struct {
	cfg  Config
	p    parsed
	dial DialFunc

	ctx    context.Context
	cancel context.CancelFunc

	turn chan struct{} // held while the session is read or replaced
	sess *session

	closeOnce sync.Once
}

type session struct {
	carrier *carrier
	packets *client.DNSPacketConn
	kcp     *kcp.UDPSession
	mux     *smux.Session
}

func (s *session) close() {
	if s.mux != nil {
		_ = s.mux.Close()
	}
	_ = s.kcp.Close()
	_ = s.packets.Close()
	_ = s.carrier.Close()
}

// New returns a client; nothing is dialled until first use.
func New(cfg Config, dial DialFunc) (*Client, error) {
	p, err := cfg.parse()
	if err != nil {
		return nil, err
	}
	if dial == nil {
		return nil, errNoDial
	}
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = defaultConnectTimeout
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Client{cfg: cfg, p: p, dial: dial, ctx: ctx, cancel: cancel, turn: make(chan struct{}, 1)}, nil
}

// DialContext opens a TCP connection to address through the tunnel. The
// address is resolved by the far end.
func (c *Client) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	switch network {
	case "tcp", "tcp4", "tcp6":
	case "udp", "udp4", "udp6":
		return nil, ErrNoUDP
	default:
		return nil, errNetwork
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.ConnectTimeout)
	defer cancel()
	defer context.AfterFunc(c.ctx, cancel)()

	sess, err := c.session(ctx)
	if err != nil {
		return nil, err
	}
	stream, err := sess.mux.OpenStream()
	if err != nil {
		c.drop(sess)
		return nil, errStream
	}
	var auth *proxy.Auth
	if c.cfg.Username != "" {
		auth = &proxy.Auth{User: c.cfg.Username, Password: c.cfg.Password}
	}
	d, err := proxy.SOCKS5("tcp", "far-end:1", auth, connDialer{stream})
	if err != nil {
		_ = stream.Close()
		return nil, errFarEnd
	}
	if _, err := d.(proxy.ContextDialer).DialContext(ctx, "tcp", address); err != nil {
		_ = stream.Close()
		if c.ctx.Err() != nil {
			return nil, errClosed
		}
		return nil, errFarEnd
	}
	// The SOCKS library leaves the handshake deadline in place.
	_ = stream.SetDeadline(time.Time{})
	return stream, nil
}

// ListenPacket always fails: the far end is one byte stream, and no SOCKS5
// proxy behind it can relay UDP.
func (c *Client) ListenPacket(context.Context) (net.PacketConn, error) { return nil, ErrNoUDP }

// Close ends the session, its streams, sockets and goroutines.
func (c *Client) Close() error {
	c.closeOnce.Do(func() {
		c.cancel()
		c.turn <- struct{}{}
		if c.sess != nil {
			c.sess.close()
			c.sess = nil
		}
		<-c.turn
	})
	return nil
}

func (c *Client) drop(s *session) {
	c.turn <- struct{}{}
	defer func() { <-c.turn }()
	if c.sess == s {
		s.close()
		c.sess = nil
	}
}

// session returns the live session, making one if there is none.
func (c *Client) session(ctx context.Context) (*session, error) {
	select {
	case c.turn <- struct{}{}:
	case <-ctx.Done():
		return nil, c.why()
	}
	defer func() { <-c.turn }()
	if c.ctx.Err() != nil {
		return nil, errClosed
	}
	if c.sess != nil {
		if !c.sess.mux.IsClosed() {
			return c.sess, nil
		}
		c.sess.close()
		c.sess = nil
	}
	s, err := c.connect(ctx)
	if err != nil {
		return nil, c.why()
	}
	c.sess = s
	return s, nil
}

func (c *Client) why() error {
	if c.ctx.Err() != nil {
		return errClosed
	}
	return errTunnel
}

func (c *Client) connect(ctx context.Context) (*session, error) {
	car, err := newCarrier(c.cfg, c.dial)
	if err != nil {
		return nil, err
	}
	remote := turbotunnel.DummyAddr{}
	s := &session{carrier: car}
	s.packets = client.NewDNSPacketConn(car, remote, c.p.domain, nil, c.p.maxQ, 0, c.p.wire, nil,
		dns.RRTypeTXT, turbotunnel.QueueSize, turbotunnel.QueueOverflowDrop)
	s.kcp, err = kcp.NewConn2(remote, nil, 0, 0, s.packets)
	if err != nil {
		_ = s.packets.Close()
		_ = car.Close()
		return nil, err
	}
	s.kcp.SetStreamMode(true)
	s.kcp.SetNoDelay(0, 0, 0, 1)
	s.kcp.SetWindowSize(turbotunnel.QueueSize/2, turbotunnel.QueueSize/2)
	if !s.kcp.SetMtu(c.p.mtu) {
		s.close()
		return nil, errTunnel
	}
	// The handshake blocks on the server's answer; closing KCP unblocks it.
	stop := context.AfterFunc(ctx, func() { _ = s.kcp.Close() })
	secure, err := noise.NewClient(s.kcp, c.p.key)
	if !stop() || err != nil {
		s.close()
		return nil, errTunnel
	}
	mux := smux.DefaultConfig()
	mux.Version = 2
	mux.MaxStreamBuffer = 1 << 20
	mux.KeepAliveInterval, mux.KeepAliveTimeout = client.DnsttKeepAlive, client.DnsttIdleTimeout
	if c.cfg.VayDNS {
		mux.KeepAliveInterval, mux.KeepAliveTimeout = client.DefaultKeepAlive, client.DefaultIdleTimeout
	}
	s.mux, err = smux.Client(secure, mux)
	if err != nil {
		s.close()
		return nil, errTunnel
	}
	return s, nil
}

// connDialer hands the SOCKS library an already open stream.
type connDialer struct{ conn net.Conn }

func (d connDialer) Dial(string, string) (net.Conn, error) { return d.conn, nil }

func (d connDialer) DialContext(context.Context, string, string) (net.Conn, error) {
	return d.conn, nil
}
