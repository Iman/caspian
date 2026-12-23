// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh
//
// Package shadowtls is a client for ShadowTLS (versions 3 and 2) with a
// Shadowsocks connection inside it, built on sing-shadowtls and
// sing-shadowsocks.
//
// The layers, outermost first: TCP from the DialFunc, a real TLS handshake with
// the server's cover site (uTLS, Chrome ClientHello), ShadowTLS record framing,
// Shadowsocks. ShadowTLS carries TCP only.
package shadowtls

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"slices"
	"strconv"
	"sync"
	"time"

	utls "github.com/refraction-networking/utls"
	shadowsocks "github.com/sagernet/sing-shadowsocks"
	"github.com/sagernet/sing-shadowsocks/shadowimpl"
	stls "github.com/sagernet/sing-shadowtls"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
)

// DialFunc is the only way this package opens a socket to a server.
type DialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// Config describes one server.
type Config struct {
	Server     string // host:port of the ShadowTLS server
	Version    int    // 3 or 2; 0 means 3
	Password   string // ShadowTLS password
	ServerName string // SNI of the cover site the server hands the handshake to
	Method     string // Shadowsocks method, AEAD or 2022
	Key        string // Shadowsocks password, or base64 key for a 2022 method
	// RootCAs is for tests only; nil means the system roots.
	RootCAs *x509.CertPool
}

// Errors never carry the text of the underlying error, which can hold an
// address or a secret.
var (
	ErrNoUDP     = errors.New("shadowtls: UDP is not supported")
	ErrConfig    = errors.New("shadowtls: invalid configuration")
	ErrDial      = errors.New("shadowtls: could not connect to the server")
	ErrHandshake = errors.New("shadowtls: handshake failed")
	ErrClosed    = errors.New("shadowtls: client is closed")
	ErrNetwork   = errors.New("shadowtls: unsupported network")
	ErrAddress   = errors.New("shadowtls: invalid destination address")
	ErrIO        = errors.New("shadowtls: connection failed")
)

var methods = []string{
	"aes-128-gcm", "aes-192-gcm", "aes-256-gcm",
	"chacha20-ietf-poly1305", "xchacha20-ietf-poly1305",
	"2022-blake3-aes-128-gcm", "2022-blake3-aes-256-gcm", "2022-blake3-chacha20-poly1305",
}

const handshakeTimeout = 10 * time.Second

func invalid(field string) error { return fmt.Errorf("%w: %s", ErrConfig, field) }

func validPort(s string) bool {
	n, err := strconv.ParseUint(s, 10, 16)
	return err == nil && n != 0
}

// Validate reports the first bad field by name, never by value.
func (c Config) Validate() error {
	host, port, err := net.SplitHostPort(c.Server)
	switch {
	case err != nil || host == "" || !validPort(port):
		return invalid("server must be host:port")
	case c.Version != 0 && c.Version != 2 && c.Version != 3:
		return invalid("version must be 2 or 3")
	case c.Password == "":
		return invalid("password is empty")
	case c.ServerName == "" || net.ParseIP(c.ServerName) != nil:
		return invalid("server name must be a domain name")
	case !slices.Contains(methods, c.Method):
		return invalid("unsupported Shadowsocks method")
	case c.Key == "":
		return invalid("Shadowsocks key is empty")
	}
	if _, err := shadowimpl.FetchMethod(c.Method, c.Key, time.Now); err != nil {
		return invalid("Shadowsocks key does not fit the method")
	}
	return nil
}

// Client dials destinations through one ShadowTLS server. It is safe for
// concurrent use and starts no goroutines of its own.
type Client struct {
	cfg    Config
	dial   DialFunc
	tls    *stls.Client
	method shadowsocks.Method

	roots   *x509.CertPool // nil means the system roots; tests set it
	timeout time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	mu    sync.Mutex
	socks map[net.Conn]struct{} // nil once closed
}

// New checks cfg and returns a client. It opens no socket.
func New(cfg Config, dial DialFunc) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if dial == nil {
		return nil, invalid("no dial function")
	}
	if cfg.Version == 0 {
		cfg.Version = 3
	}
	method, err := shadowimpl.FetchMethod(cfg.Method, cfg.Key, time.Now)
	if err != nil {
		return nil, invalid("Shadowsocks key does not fit the method")
	}
	c := &Client{cfg: cfg, dial: dial, method: method, roots: cfg.RootCAs, timeout: handshakeTimeout, socks: map[net.Conn]struct{}{}}
	// Server and Dialer stay unset: the library must never dial by itself, so
	// only DialContextConn is used.
	c.tls, err = stls.NewClient(stls.ClientConfig{
		Version:      cfg.Version,
		Password:     cfg.Password,
		StrictMode:   true, // version 3 requires TLS 1.3 on the cover site
		TLSHandshake: c.handshake,
		Logger:       logger.NOP(),
	})
	if err != nil {
		return nil, invalid("version")
	}
	c.ctx, c.cancel = context.WithCancel(context.Background())
	return c, nil
}

// handshake runs the outer TLS handshake with a Chrome ClientHello. Version 3
// hides an HMAC in the session ID, so sign fills it before the hello is sent.
func (c *Client) handshake(ctx context.Context, conn net.Conn, sign stls.TLSSessionIDGeneratorFunc) error {
	u := utls.UClient(conn, &utls.Config{ServerName: c.cfg.ServerName, RootCAs: c.roots}, utls.HelloChrome_Auto)
	if sign != nil {
		if err := u.BuildHandshakeState(); err != nil {
			return err
		}
		hello := u.HandshakeState.Hello
		// Raw is type(1) length(3) version(2) random(32) idLength(1) id(32).
		const start, size = 39, 32
		if len(hello.SessionId) != size || len(hello.Raw) < start+size {
			return ErrHandshake
		}
		id := make([]byte, size)
		if err := sign(hello.Raw, id); err != nil {
			return err
		}
		hello.SessionId = id
		copy(hello.Raw[start:], id)
	}
	return u.HandshakeContext(ctx)
}

// DialContext opens a TCP connection to address through the server.
func (c *Client) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	switch network {
	case "tcp", "tcp4", "tcp6":
	case "udp", "udp4", "udp6":
		return nil, ErrNoUDP
	default:
		return nil, ErrNetwork
	}
	host, port, err := net.SplitHostPort(address)
	if err != nil || host == "" || len(host) > 255 || !validPort(port) {
		return nil, ErrAddress
	}
	if c.ctx.Err() != nil {
		return nil, ErrClosed
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	defer context.AfterFunc(c.ctx, cancel)()

	raw, err := c.dial(ctx, "tcp", c.cfg.Server)
	if err != nil {
		return nil, c.fail(ErrDial, ctx)
	}
	if !c.track(raw) {
		raw.Close()
		return nil, ErrClosed
	}
	// The Shadowsocks header write below takes no context.
	stop := context.AfterFunc(ctx, func() { _ = raw.SetDeadline(time.Unix(1, 0)) })
	defer stop()

	tlsConn, err := c.tls.DialContextConn(ctx, raw)
	if err != nil {
		c.drop(raw)
		return nil, c.fail(ErrHandshake, ctx)
	}
	// plainConn hides the library's buffer and vector writers: in
	// sing-shadowtls v0.2.1 the version 3 WriteVectorised computes a different
	// tag from Write.
	inner, err := c.method.DialConn(plainConn{tlsConn}, M.ParseSocksaddr(address))
	if err != nil || !stop() {
		c.drop(raw)
		return nil, c.fail(ErrHandshake, ctx)
	}
	return &conn{Conn: inner, raw: raw, client: c}, nil
}

// ListenPacket always fails: ShadowTLS carries TCP only.
func (c *Client) ListenPacket(context.Context) (net.PacketConn, error) { return nil, ErrNoUDP }

// Close closes every socket and ends every dial in progress.
func (c *Client) Close() error {
	c.cancel()
	c.mu.Lock()
	socks := c.socks
	c.socks = nil
	c.mu.Unlock()
	for s := range socks {
		_ = s.Close()
	}
	return nil
}

func (c *Client) fail(kind error, ctx context.Context) error {
	if c.ctx.Err() != nil {
		return ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%w: %w", kind, err)
	}
	return kind
}

func (c *Client) track(s net.Conn) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.socks == nil {
		return false
	}
	c.socks[s] = struct{}{}
	return true
}

func (c *Client) drop(s net.Conn) {
	c.mu.Lock()
	delete(c.socks, s)
	c.mu.Unlock()
	_ = s.Close()
}

type plainConn struct{ net.Conn }

// conn strips addresses out of errors and unregisters the socket on Close.
type conn struct {
	net.Conn
	raw    net.Conn
	client *Client
}

func (c *conn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	return n, clean(err)
}

func (c *conn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	return n, clean(err)
}

func (c *conn) Close() error {
	c.client.drop(c.raw)
	return nil
}

func clean(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, net.ErrClosed):
		return net.ErrClosed
	case errors.Is(err, os.ErrDeadlineExceeded):
		return os.ErrDeadlineExceeded
	case errors.Is(err, io.EOF):
		return io.EOF
	}
	return ErrIO
}
