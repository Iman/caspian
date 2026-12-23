// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh
//
// Package naive is a pure Go client for NaiveProxy servers, written from the
// public description in the naiveproxy README: HTTP/2 CONNECT over TLS with
// Basic proxy authorisation, a padding header, and padding of the first eight
// reads and writes of each tunnel.
//
// It is not Chromium. The TLS ClientHello imitates Chrome through uTLS, but the
// HTTP/2 layer is golang.org/x/net/http2, whose SETTINGS values, header order
// and flow control differ from Chrome's, and RST_STREAM frames are not padded.
// An observer that looks past the ClientHello can tell it from NaiveProxy.
//
// The protocol is TCP only.
package naive

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	utls "github.com/refraction-networking/utls"
	"golang.org/x/net/http2"
)

// DialFunc is the only way this package opens a socket to a server.
type DialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// Config describes one server.
type Config struct {
	Server     string // host:port of the server
	Username   string
	Password   string
	ServerName string // TLS name to send and verify; empty means the host of Server
	// RootCAs is for tests only; nil means the system roots.
	RootCAs *x509.CertPool
}

// Errors never carry the text of the underlying error, which can hold an
// address or a secret.
var (
	ErrNoUDP     = errors.New("naive: UDP is not supported")
	ErrConfig    = errors.New("naive: invalid configuration")
	ErrDial      = errors.New("naive: could not connect to the server")
	ErrHandshake = errors.New("naive: handshake failed")
	ErrAuth      = errors.New("naive: the server rejected the user name or password")
	ErrRefused   = errors.New("naive: the server did not open the tunnel")
	ErrClosed    = errors.New("naive: client is closed")
	ErrNetwork   = errors.New("naive: unsupported network")
	ErrAddress   = errors.New("naive: invalid destination address")
	ErrIO        = errors.New("naive: connection failed")
)

const (
	handshakeTimeout = 10 * time.Second
	closeGrace       = time.Second // lets the last bytes leave before the stream is reset
	paddedFrames     = 8
	maxPadding       = 255
	chunk            = 16<<10 - 3 - maxPadding // a padded frame fits one DATA frame
)

// The User-Agent takes its Chrome version from the ClientHello being imitated,
// so a uTLS update moves both together.
var (
	clientHello = utls.HelloChrome_Auto
	userAgent   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/" +
		clientHello.Version + ".0.0.0 Safari/537.36"
)

func invalid(field string) error { return fmt.Errorf("%w: %s", ErrConfig, field) }

func validHost(h string) bool {
	return h != "" && len(h) <= 255 && !strings.ContainsFunc(h, func(r rune) bool {
		return r <= ' ' || r >= 0x7f || strings.ContainsRune(`/\?#@%[]`, r)
	})
}

func splitAddress(a string) (host string, ok bool) {
	host, port, err := net.SplitHostPort(a)
	n, perr := strconv.ParseUint(port, 10, 16)
	return host, err == nil && perr == nil && n != 0 && validHost(host)
}

// Validate reports the first bad field by name, never by value.
func (c Config) Validate() error {
	_, ok := splitAddress(c.Server)
	switch {
	case !ok:
		return invalid("server must be host:port")
	case c.Username == "" || strings.Contains(c.Username, ":") || strings.ContainsFunc(c.Username, unicode.IsControl):
		return invalid("user name")
	case c.Password == "" || strings.ContainsFunc(c.Password, unicode.IsControl):
		return invalid("password")
	case c.ServerName != "" && net.ParseIP(c.ServerName) == nil && (!validHost(c.ServerName) || strings.Contains(c.ServerName, ":")):
		return invalid("server name")
	}
	return nil
}

// Client opens tunnels through one server, many of them over one HTTP/2
// connection. It is safe for concurrent use.
type Client struct {
	cfg  Config
	dial DialFunc
	h2   *http2.Transport

	roots   *x509.CertPool // nil means the system roots; tests set it
	timeout time.Duration

	ctx    context.Context // ends every dial and stream
	cancel context.CancelFunc
	wg     sync.WaitGroup // stream goroutines

	dialing chan struct{} // one server handshake at a time

	mu       sync.Mutex
	closed   bool
	sessions []session
}

// session is one TLS and HTTP/2 connection to the server.
type session struct {
	cc  *http2.ClientConn
	raw net.Conn
}

// New checks cfg and returns a client. It opens no socket.
func New(cfg Config, dial DialFunc) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if dial == nil {
		return nil, invalid("no dial function")
	}
	if cfg.ServerName == "" {
		cfg.ServerName, _ = splitAddress(cfg.Server)
	}
	c := &Client{
		cfg:   cfg,
		roots: cfg.RootCAs,
		dial:  dial,
		h2: &http2.Transport{
			DisableCompression: true,
			// Chrome's values, where the library lets them be set.
			MaxHeaderListSize:         262144,
			MaxDecoderHeaderTableSize: 65536,
			// Finds a dead connection that would otherwise take every new tunnel.
			ReadIdleTimeout: 30 * time.Second,
			PingTimeout:     10 * time.Second,
		},
		timeout: handshakeTimeout,
		dialing: make(chan struct{}, 1),
	}
	c.ctx, c.cancel = context.WithCancel(context.Background())
	return c, nil
}

// DialContext opens a TCP tunnel to address. A server may answer before it has
// reached the destination; an unreachable destination then reads as closed.
func (c *Client) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	switch network {
	case "tcp", "tcp4", "tcp6":
	case "udp", "udp4", "udp6":
		return nil, ErrNoUDP
	default:
		return nil, ErrNetwork
	}
	if _, ok := splitAddress(address); !ok {
		return nil, ErrAddress
	}
	if c.ctx.Err() != nil {
		return nil, ErrClosed
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	defer context.AfterFunc(c.ctx, cancel)()

	for {
		cc, reused, err := c.session(ctx)
		if err != nil {
			return nil, err
		}
		conn, err := c.connect(ctx, cc, address)
		if err == nil {
			return conn, nil
		}
		// A connection that has been idle may be dead: try once on a new one.
		if reused && errors.Is(err, ErrIO) && ctx.Err() == nil {
			cc.SetDoNotReuse()
			continue
		}
		if c.ctx.Err() != nil {
			return nil, ErrClosed
		}
		if errors.Is(err, ErrIO) {
			err = ErrRefused
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			cc.SetDoNotReuse()
			return nil, fmt.Errorf("%w: %w", ErrRefused, ctxErr)
		}
		return nil, err
	}
}

// ListenPacket always fails: HTTP CONNECT carries TCP only.
func (c *Client) ListenPacket(context.Context) (net.PacketConn, error) { return nil, ErrNoUDP }

// Close ends every tunnel, connection and goroutine.
func (c *Client) Close() error {
	c.mu.Lock()
	c.closed = true
	sessions := c.sessions
	c.sessions = nil
	c.mu.Unlock()
	c.cancel()
	for _, s := range sessions {
		_ = s.raw.Close()
		_ = s.cc.Close()
	}
	c.wg.Wait()
	return nil
}

// reserve takes a stream slot on a live connection and forgets dead ones.
func (c *Client) reserve() *http2.ClientConn {
	c.mu.Lock()
	defer c.mu.Unlock()
	var found *http2.ClientConn
	live := c.sessions[:0]
	for _, s := range c.sessions {
		if s.cc.State().Closed {
			_ = s.raw.Close()
			continue
		}
		live = append(live, s)
		if found == nil && s.cc.ReserveNewRequest() {
			found = s.cc
		}
	}
	clear(c.sessions[len(live):])
	c.sessions = live
	return found
}

func (c *Client) session(ctx context.Context) (cc *http2.ClientConn, reused bool, err error) {
	if cc := c.reserve(); cc != nil {
		return cc, true, nil
	}
	select {
	case c.dialing <- struct{}{}:
		defer func() { <-c.dialing }()
	case <-ctx.Done():
		return nil, false, c.fail(ErrDial, ctx)
	}
	if cc := c.reserve(); cc != nil {
		return cc, true, nil
	}

	raw, err := c.dial(ctx, "tcp", c.cfg.Server)
	if err != nil {
		return nil, false, c.fail(ErrDial, ctx)
	}
	// Close and the deadline both have to reach a handshake that is blocked.
	stop := context.AfterFunc(ctx, func() { _ = raw.Close() })
	defer stop()

	// The Chrome ClientHello offers h2 and http/1.1.
	u := utls.UClient(raw, &utls.Config{ServerName: c.cfg.ServerName, RootCAs: c.roots}, clientHello)
	if u.HandshakeContext(ctx) != nil || u.ConnectionState().NegotiatedProtocol != http2.NextProtoTLS {
		_ = raw.Close()
		return nil, false, c.fail(ErrHandshake, ctx)
	}
	cc, err = c.h2.NewClientConn(u)
	if err != nil || !stop() {
		_ = raw.Close()
		return nil, false, c.fail(ErrHandshake, ctx)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		_ = raw.Close()
		return nil, false, ErrClosed
	}
	cc.ReserveNewRequest()
	c.sessions = append(c.sessions, session{cc, raw})
	return cc, false, nil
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

// connect sends CONNECT on cc. ctx bounds the wait for the response only; the
// tunnel itself lives until it or the client is closed.
func (c *Client) connect(ctx context.Context, cc *http2.ClientConn, address string) (net.Conn, error) {
	streamCtx, reset := context.WithCancel(c.ctx)
	body, send := io.Pipe()
	req := (&http.Request{
		Method: http.MethodConnect,
		URL:    &url.URL{Host: address},
		Host:   address,
		Header: http.Header{
			"Proxy-Authorization": {"Basic " + base64.StdEncoding.EncodeToString([]byte(c.cfg.Username+":"+c.cfg.Password))},
			"Padding":             {paddingHeader()},
			"User-Agent":          {userAgent},
		},
		Body:          body,
		ContentLength: -1,
	}).WithContext(streamCtx)

	stop := context.AfterFunc(ctx, reset)
	resp, err := cc.RoundTrip(req)
	if !stop() && err == nil {
		resp.Body.Close()
		err = context.Canceled
	}
	if err == nil && resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		err = ErrRefused
		if resp.StatusCode == http.StatusProxyAuthRequired {
			err = ErrAuth
		}
	} else if err != nil {
		err = ErrIO
	}
	if err != nil {
		reset()
		send.Close()
		return nil, err
	}

	// A server without the padding layer is a plain HTTP/2 proxy.
	frames := 0
	if resp.Header.Get("Padding") != "" {
		frames = paddedFrames
	}
	// net.Pipe gives the caller deadlines and a Close that unblocks.
	app, inner := net.Pipe()
	t := &tunnel{Conn: app, reset: reset}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		reset()
		send.Close()
		resp.Body.Close()
		return nil, ErrClosed
	}
	c.wg.Add(2)
	context.AfterFunc(streamCtx, func() {
		_ = inner.Close()
		_ = body.CloseWithError(ErrClosed)
		_ = resp.Body.Close()
	})
	go func() { // caller to server
		defer c.wg.Done()
		upload(send, inner, frames)
		_ = send.Close()
	}()
	go func() { // server to caller
		defer c.wg.Done()
		if err := download(inner, resp.Body, frames); err != nil {
			t.broken.Store(true)
		}
		_ = inner.Close()
	}()
	return t, nil
}

// paddingHeader is 16 to 32 symbols that HPACK does not Huffman code.
func paddingHeader() string {
	const symbols = "!#$()+<>?@[]^`{}"
	b := make([]byte, 16+rand.IntN(17))
	for i := range b {
		b[i] = symbols[rand.IntN(len(symbols))]
	}
	return string(b)
}

// upload copies to the server, padding the first frames writes: two bytes of
// data length, one of padding length, the data, then zeros.
func upload(dst io.Writer, src io.Reader, frames int) {
	buf := make([]byte, 3+chunk+maxPadding)
	for {
		n, err := src.Read(buf[3 : 3+chunk])
		if n > 0 {
			out := buf[3 : 3+n]
			if frames > 0 {
				frames--
				pad := rand.IntN(maxPadding + 1)
				binary.BigEndian.PutUint16(buf, uint16(n))
				buf[2] = byte(pad)
				clear(buf[3+n : 3+n+pad])
				out = buf[:3+n+pad]
			}
			if _, werr := dst.Write(out); werr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// download copies from the server, removing the padding of the first frames
// reads. It returns an error only when the server side broke the stream.
func download(dst io.Writer, src io.Reader, frames int) error {
	for ; frames > 0; frames-- {
		var head [3]byte
		if _, err := io.ReadFull(src, head[:]); err != nil {
			return ignoreEOF(err)
		}
		if _, err := io.CopyN(dst, src, int64(binary.BigEndian.Uint16(head[:]))); err != nil {
			return err
		}
		if _, err := io.CopyN(io.Discard, src, int64(head[2])); err != nil {
			return err
		}
	}
	_, err := io.Copy(dst, src)
	return err
}

func ignoreEOF(err error) error {
	if err == io.EOF {
		return nil
	}
	return err
}

// tunnel is the caller's end of one stream.
type tunnel struct {
	net.Conn
	reset  context.CancelFunc
	broken atomic.Bool // the stream ended with an error, not a clean end
	once   sync.Once
}

func (t *tunnel) Read(p []byte) (int, error) {
	n, err := t.Conn.Read(p)
	if err == io.EOF && t.broken.Load() {
		err = ErrIO
	}
	return n, err
}

func (t *tunnel) Close() error {
	t.once.Do(func() {
		_ = t.Conn.Close()
		time.AfterFunc(closeGrace, t.reset)
	})
	return nil
}
