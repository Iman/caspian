// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh
//
// Package ssr is a ShadowsocksR client. The wire formats come from mihomo's
// SSR transports (GPL-3.0); this package gives them the dialler, lifetime and
// error behaviour Caspian needs.
//
// The ciphers ShadowsocksR uses are old. "none" does not encrypt, rc4-md5 is
// broken, and none of the others authenticates the data.
package ssr

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/metacubex/mihomo/transport/shadowsocks/core"
	"github.com/metacubex/mihomo/transport/shadowsocks/shadowstream"
	"github.com/metacubex/mihomo/transport/ssr/obfs"
	"github.com/metacubex/mihomo/transport/ssr/protocol"

	_ "caspianbyoc.org/caspian/internal/outbound/quiet" // the libraries log nothing
)

// DialFunc is the only way this package may open a socket towards the internet.
type DialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// Errors never carry a value from the Config or an address.
var (
	errDial    = errors.New("ssr: could not reach the server")
	errIO      = errors.New("ssr: the connection to the server failed")
	errData    = errors.New("ssr: the server's data did not decode (check the password, method and protocol)")
	errAddress = errors.New("ssr: destination is not host:port")
	errNetwork = errors.New("ssr: unsupported network")
	errNoDial  = errors.New("ssr: no dial function")
)

const defaultConnectTimeout = 15 * time.Second

var (
	methods = map[string]bool{
		"none": true, "dummy": true, "rc4-md5": true,
		"aes-128-cfb": true, "aes-192-cfb": true, "aes-256-cfb": true,
		"aes-128-ctr": true, "aes-192-ctr": true, "aes-256-ctr": true,
		"chacha20": true, "chacha20-ietf": true, "xchacha20": true,
	}
	protocols = map[string]bool{
		"origin": true, "auth_sha1_v4": true, "auth_aes128_md5": true,
		"auth_aes128_sha1": true, "auth_chain_a": true, "auth_chain_b": true,
	}
	obfses = map[string]bool{
		"plain": true, "http_simple": true, "http_post": true, "random_head": true,
		"tls1.2_ticket_auth": true, "tls1.2_ticket_fastauth": true,
	}
)

// Config describes one server, with the names ssr:// links use.
type Config struct {
	Server        string // host name or IP, without the port
	Port          int
	Password      string
	Method        string // stream cipher or "none"
	Protocol      string // "origin", "auth_aes128_md5", ...; "_compatible" is accepted
	ProtocolParam string // "userID:userPassword" on multi-user servers
	Obfs          string // "plain", "tls1.2_ticket_auth", ...; "_compatible" is accepted
	ObfsParam     string // host name the obfuscation pretends to visit
	// ConnectTimeout bounds one DialContext; zero means 15 seconds.
	ConnectTimeout time.Duration
}

func (c Config) normalised() Config {
	c.Method = strings.ToLower(c.Method)
	if c.Method == "none" {
		c.Method = "dummy"
	}
	c.Protocol = strings.TrimSuffix(c.Protocol, "_compatible")
	c.Obfs = strings.TrimSuffix(c.Obfs, "_compatible")
	return c
}

// Validate reports the first bad field without echoing its value.
func (c Config) Validate() error {
	c = c.normalised()
	bad := func(what string) error { return errors.New("ssr: " + what) }
	switch {
	case c.Server == "" || len(c.Server) > 253 || strings.ContainsAny(c.Server, " /\t\r\n[]"):
		return bad("server must be a host name or IP address without a port")
	case strings.Contains(c.Server, ":") && net.ParseIP(c.Server) == nil:
		return bad("server must be a host name or IP address without a port")
	case c.Port < 1 || c.Port > 65535:
		return bad("port is out of range")
	case c.Password == "":
		return bad("password is empty")
	case !methods[c.Method]:
		return bad("method is not a ShadowsocksR cipher this client supports")
	case !protocols[c.Protocol]:
		return bad("protocol is not supported")
	case !obfses[c.Obfs]:
		return bad("obfs is not supported")
	case len(c.ObfsParam) > 255 && strings.HasPrefix(c.Obfs, "tls"):
		return bad("obfs parameter is too long for a TLS server name")
	case c.ConnectTimeout < 0:
		return bad("connect timeout is negative")
	}
	if id, _, found := strings.Cut(c.ProtocolParam, ":"); found && strings.HasPrefix(c.Protocol, "auth_") {
		// The library would log a warning and silently use another user.
		if _, err := strconv.ParseUint(id, 10, 32); err != nil {
			return bad("protocol parameter must be userID:password with a numeric user ID")
		}
	}
	return nil
}

// Client is one configured server.
type Client struct {
	cfg      Config
	dial     DialFunc
	address  string
	cipher   core.Cipher
	obfs     obfs.Obfs
	protocol protocol.Protocol

	ctx    context.Context
	cancel context.CancelFunc
	mu     sync.Mutex
	open   map[io.Closer]struct{}
}

// New returns a client; nothing is dialled until first use.
func New(cfg Config, dial DialFunc) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if dial == nil {
		return nil, errNoDial
	}
	cfg = cfg.normalised()
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = defaultConnectTimeout
	}
	failed := errors.New("ssr: could not set up the cipher, protocol or obfs")
	ciph, err := core.PickCipher(cfg.Method, nil, cfg.Password)
	if err != nil {
		return nil, failed
	}
	var key []byte
	var ivSize int
	if stream, ok := ciph.(*core.StreamCipher); ok {
		key, ivSize = stream.Key, stream.IVSize()
	} else {
		key = core.Kdf(cfg.Password, 16)
	}
	o, overhead, err := obfs.PickObfs(cfg.Obfs, &obfs.Base{Host: cfg.Server, Port: cfg.Port, Key: key, IVSize: ivSize, Param: cfg.ObfsParam})
	if err != nil {
		return nil, failed
	}
	p, err := protocol.PickProtocol(cfg.Protocol, &protocol.Base{Key: key, Overhead: overhead, Param: cfg.ProtocolParam})
	if err != nil {
		return nil, failed
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Client{
		cfg: cfg, dial: dial, address: net.JoinHostPort(cfg.Server, strconv.Itoa(cfg.Port)),
		cipher: ciph, obfs: o, protocol: p, ctx: ctx, cancel: cancel, open: map[io.Closer]struct{}{},
	}, nil
}

// track remembers a socket so that Close ends it.
func (c *Client) track(s io.Closer) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ctx.Err() != nil {
		return false
	}
	c.open[s] = struct{}{}
	return true
}

func (c *Client) forget(s io.Closer) {
	c.mu.Lock()
	delete(c.open, s)
	c.mu.Unlock()
}

// Close ends every connection.
func (c *Client) Close() error {
	c.mu.Lock()
	c.cancel()
	open := c.open
	c.open = map[io.Closer]struct{}{}
	c.mu.Unlock()
	for s := range open {
		_ = s.Close()
	}
	return nil
}

func (c *Client) connect(ctx context.Context, network string) (net.Conn, error) {
	if c.ctx.Err() != nil {
		return nil, net.ErrClosed
	}
	conn, err := c.dial(ctx, network, c.address)
	if err != nil {
		return nil, errDial
	}
	if !c.track(conn) {
		_ = conn.Close()
		return nil, net.ErrClosed
	}
	return conn, nil
}

// DialContext opens a TCP connection to address through the server. The server
// sends no reply to the request, so except with the TLS and random-head
// obfuscations a wrong password or a dead server shows only when the
// connection is read.
func (c *Client) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	switch network {
	case "tcp", "tcp4", "tcp6":
	default:
		return nil, errNetwork
	}
	header, err := encodeAddress(address)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.ConnectTimeout)
	defer cancel()
	defer context.AfterFunc(c.ctx, cancel)()

	raw, err := c.connect(ctx, "tcp")
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { _ = raw.Close() })
	conn, err := c.wrap(raw, header)
	if !stop() || err != nil {
		c.forget(raw)
		_ = raw.Close()
		return nil, errDial
	}
	return &streamConn{Conn: conn, client: c, raw: raw}, nil
}

// wrap layers obfs, cipher and protocol over raw and sends the request.
func (c *Client) wrap(raw net.Conn, header []byte) (net.Conn, error) {
	obfuscated := c.obfs.StreamConn(raw)
	conn := c.cipher.StreamConn(obfuscated)
	var iv []byte
	if stream, ok := conn.(*shadowstream.Conn); ok {
		var err error
		if iv, err = stream.ObtainWriteIV(); err != nil {
			return nil, err
		}
	}
	conn = c.protocol.StreamConn(conn, iv)
	if _, err := conn.Write(header); err != nil {
		return nil, err
	}
	// The TLS and random-head obfuscations hold the request back until the
	// server has answered. Finish that here, before the caller can read and
	// write at the same time, which those layers do not allow.
	if waitsForServer(c.cfg.Obfs) {
		if _, err := obfuscated.Read(make([]byte, 1)); err != nil {
			return nil, err
		}
	}
	return conn, nil
}

func waitsForServer(obfsName string) bool {
	return strings.HasPrefix(obfsName, "tls") || obfsName == "random_head"
}

// clean removes addresses from an error and keeps what callers test for.
func clean(err error) error {
	var ne net.Error
	switch {
	case err == nil:
		return nil
	case errors.Is(err, io.EOF):
		return io.EOF
	case errors.Is(err, net.ErrClosed):
		return net.ErrClosed
	case errors.As(err, &ne) && ne.Timeout():
		return os.ErrDeadlineExceeded
	}
	return errIO
}

// streamConn makes the library's stream behave as a net.Conn.
type streamConn struct {
	net.Conn // the layered stream
	client   *Client
	raw      net.Conn
	rmu, wmu sync.Mutex
}

// Read waits for data: the library returns nothing while a frame is
// incomplete, and a hostile frame must not stop the process.
func (s *streamConn) Read(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	s.rmu.Lock()
	defer s.rmu.Unlock()
	defer func() {
		if recover() != nil {
			n, err = 0, errData
		}
	}()
	for n == 0 && err == nil {
		n, err = s.Conn.Read(p)
	}
	return n, clean(err)
}

// Write copies first: some protocols encrypt the slice they are given.
func (s *streamConn) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	s.wmu.Lock()
	defer s.wmu.Unlock()
	if _, err := s.Conn.Write(append([]byte(nil), p...)); err != nil {
		return 0, clean(err)
	}
	return len(p), nil
}

func (s *streamConn) Close() error {
	s.client.forget(s.raw)
	return clean(s.raw.Close())
}
