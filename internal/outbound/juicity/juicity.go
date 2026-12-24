// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 Iman Samizadeh
//
// This file is AGPL version 3 only, unlike the rest of Caspian: it holds code
// adapted from juicity and daeuniverse/outbound (see Origin below), which
// grant no "or later" option.
//
// Package juicity connects to a juicity server.
//
// The protocol is small: QUIC with TLS 1.3 and ALPN "h3", one unidirectional
// stream that authenticates the connection, and one bidirectional stream per
// TCP connection or UDP session. It runs here on the quic-go that xray-core
// already links, because the published client library links code that carries
// no licence.
//
// Origin, for NOTICE. This client was written after reading the source of:
//
//   - juicity v0.5.0, https://github.com/juicity/juicity, AGPL-3.0,
//     Copyright (c) 2023 juicity (server/server.go, internal/relay,
//     cmd/client/run.go, cmd/server/gen_link.go, common/utils.go,
//     config/config.go)
//   - daeuniverse/outbound c607702d1c85,
//     https://github.com/daeuniverse/outbound, AGPL-3.0, Copyright (c)
//     2022-2024 daeuniverse Organization (protocol/juicity, and parts of
//     protocol/tuic and protocol/trojanc)
//
// No file was copied. Parts are adapted: chainHash follows juicity's
// GenerateCertChainHash, parsePin its order of pin encodings, and stream.Close
// the closing order of the library's Conn. The wire format is theirs.
//
// Every socket to the server is opened by the DialFunc given to New.
package juicity

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/apernet/quic-go"
	"github.com/xtls/xray-core/transport/internet/hysteria/congestion"
	"github.com/xtls/xray-core/transport/internet/hysteria/congestion/bbr"
)

// DialFunc opens a socket to the server. network is always "udp" here.
type DialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// Config is one juicity server and one user of it.
type Config struct {
	Server   string // host name or IP address, without a port
	Port     int
	UUID     string
	Password string
	SNI      string // empty to use Server
	Insecure bool   // skip certificate verification

	// PinnedCertChainSHA256 is juicity's hash of the server's certificate
	// chain, in base64 or hex. When set, it alone decides whether the
	// certificate is accepted.
	PinnedCertChainSHA256 string

	CongestionControl string // "" or "bbr", "cubic", "new_reno"
}

var (
	errServer      = errors.New("juicity: server is missing or not a host name or IP address")
	errPort        = errors.New("juicity: port is missing or out of range")
	errUUID        = errors.New("juicity: UUID is missing or malformed")
	errPassword    = errors.New("juicity: password is missing")
	errPin         = errors.New("juicity: certificate chain hash is not a SHA-256 in base64 or hex")
	errCongestion  = errors.New("juicity: unknown congestion control")
	errDial        = errors.New("juicity: a dial function is required")
	errDestination = errors.New("juicity: destination must be host:port")
	errHandshake   = errors.New("juicity: the server did not accept the connection")
	errPinMismatch = errors.New("juicity: certificate chain hash does not match")
	errBroken      = errors.New("juicity: connection failed")
)

// Validate reports whether the configuration can be used.
func (c Config) Validate() error {
	if !validHost(c.Server) {
		return errServer
	}
	if c.Port < 1 || c.Port > 65535 {
		return errPort
	}
	if _, err := parseUUID(c.UUID); err != nil {
		return err
	}
	if c.Password == "" {
		return errPassword
	}
	if _, err := parsePin(c.PinnedCertChainSHA256); err != nil {
		return err
	}
	switch c.CongestionControl {
	case "", "bbr", "cubic", "new_reno":
		return nil
	}
	return errCongestion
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

func parseUUID(s string) (id [16]byte, err error) {
	if len(s) == 36 && s[8] == '-' && s[13] == '-' && s[18] == '-' && s[23] == '-' {
		s = s[:8] + s[9:13] + s[14:18] + s[19:23] + s[24:]
	}
	b, derr := hex.DecodeString(s)
	if derr != nil || len(b) != len(id) {
		return id, errUUID
	}
	return [16]byte(b), nil
}

// parsePin accepts the encodings juicity accepts. A 64 character hex hash is
// also valid base64, so only a 32 byte result counts.
func parsePin(s string) ([]byte, error) {
	if s == "" {
		return nil, nil
	}
	for _, decode := range []func(string) ([]byte, error){
		base64.URLEncoding.DecodeString, base64.StdEncoding.DecodeString, hex.DecodeString,
	} {
		if b, err := decode(s); err == nil && len(b) == sha256.Size {
			return b, nil
		}
	}
	return nil, errPin
}

func chainHash(rawCerts [][]byte) []byte {
	var h []byte
	for _, cert := range rawCerts {
		sum := sha256.Sum256(cert)
		if h != nil {
			sum = sha256.Sum256(append(h, sum[:]...))
		}
		h = sum[:]
	}
	return h
}

// peer stands in for the server's address inside quic-go (RFC 5737). The
// socket is already connected, so nothing is ever sent to it.
var peer = net.IPv4(192, 0, 2, 1)

// Client carries connections through one juicity server. A server allows about
// 100 streams on a QUIC connection, so more connections are opened as needed.
type Client struct {
	server   string
	id       [16]byte
	password string
	bbr      bool
	tls      *tls.Config
	dial     DialFunc

	ctx     context.Context // ends with Close
	cancel  context.CancelFunc
	dialing chan struct{} // one connection is set up at a time
	wg      sync.WaitGroup

	mu     sync.Mutex
	closed bool
	links  []*link
}

type link struct {
	socket    net.Conn
	transport *quic.Transport
	conn      *quic.Conn
	once      sync.Once
}

func (l *link) close() {
	l.once.Do(func() {
		if l.conn != nil {
			_ = l.conn.CloseWithError(0, "")
		}
		// The socket goes first: a transport cannot interrupt the read of a
		// socket that ignores deadlines.
		_ = l.socket.Close()
		_ = l.transport.Close()
	})
}

// New prepares a client. Nothing is sent until the first connection.
func New(cfg Config, dial DialFunc) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if dial == nil {
		return nil, errDial
	}
	id, _ := parseUUID(cfg.UUID)
	pin, _ := parsePin(cfg.PinnedCertChainSHA256)
	tlsConfig := &tls.Config{
		ServerName:         cfg.SNI,
		NextProtos:         []string{"h3"},
		MinVersion:         tls.VersionTLS13,
		InsecureSkipVerify: cfg.Insecure,
	}
	if tlsConfig.ServerName == "" {
		tlsConfig.ServerName = cfg.Server
	}
	if pin != nil {
		tlsConfig.InsecureSkipVerify = true // replaced by the comparison below
		tlsConfig.VerifyPeerCertificate = func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			if subtle.ConstantTimeCompare(chainHash(rawCerts), pin) != 1 {
				return errPinMismatch
			}
			return nil
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Client{
		server:   net.JoinHostPort(cfg.Server, strconv.Itoa(cfg.Port)),
		id:       id,
		password: cfg.Password,
		bbr:      cfg.CongestionControl == "" || cfg.CongestionControl == "bbr",
		tls:      tlsConfig,
		dial:     dial,
		ctx:      ctx,
		cancel:   cancel,
		dialing:  make(chan struct{}, 1),
	}, nil
}

const (
	tcpRequest = 1
	udpRequest = 3
)

// DialContext opens a TCP connection to address through the server. The
// protocol has no reply: a refused credential or destination is reported by
// the first Read.
func (c *Client) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	if network != "tcp" && network != "tcp4" && network != "tcp6" {
		return nil, errDestination
	}
	header, err := appendAddress([]byte{tcpRequest}, address)
	if err != nil {
		return nil, err
	}
	s, err := c.openStream(ctx)
	if err != nil {
		return nil, err
	}
	out := &stream{s: s, remote: name{"tcp", address}}
	// Sent now, so that a destination that speaks first is connected.
	if _, err := out.Write(header); err != nil {
		_ = out.Close()
		return nil, err
	}
	return out, nil
}

// ListenPacket opens a UDP session. Each datagram names its own destination.
func (c *Client) ListenPacket(ctx context.Context) (net.PacketConn, error) {
	s, err := c.openStream(ctx)
	if err != nil {
		return nil, err
	}
	return &packets{stream: stream{s: s, remote: name{"udp", ""}}}, nil
}

// openStream returns a stream on a connection that has room for one.
func (c *Client) openStream(ctx context.Context) (*quic.Stream, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(c.ctx, cancel)
	defer stop()

	select {
	case c.dialing <- struct{}{}:
		defer func() { <-c.dialing }()
	case <-ctx.Done():
		return nil, c.failure(ctx)
	}
	c.mu.Lock()
	links := slices.Clone(c.links)
	closed := c.closed
	c.mu.Unlock()
	if closed {
		return nil, net.ErrClosed
	}
	for _, l := range links {
		if s, err := l.conn.OpenStream(); err == nil {
			return s, nil
		}
	}
	l, err := c.connect(ctx)
	if err != nil {
		return nil, c.failure(ctx)
	}
	s, err := l.conn.OpenStreamSync(ctx)
	if err != nil {
		return nil, c.failure(ctx)
	}
	return s, nil
}

// connect makes and authenticates a new QUIC connection.
func (c *Client) connect(ctx context.Context) (*link, error) {
	// The only place a socket to the server is made.
	socket, err := c.dial(ctx, "udp", c.server)
	if err != nil {
		return nil, errBroken
	}
	_, port, _ := net.SplitHostPort(c.server)
	p, _ := strconv.Atoi(port)
	remote := &net.UDPAddr{IP: peer, Port: p}
	l := &link{socket: socket, transport: &quic.Transport{Conn: &connected{Conn: socket, peer: remote}}}
	l.conn, err = l.transport.Dial(ctx, remote, c.tls, &quic.Config{
		HandshakeIdleTimeout: 8 * time.Second,
		MaxIdleTimeout:       30 * time.Second,
		KeepAlivePeriod:      10 * time.Second,
	})
	if err == nil {
		err = c.authenticate(ctx, l.conn)
	}
	if err != nil {
		l.close()
		return nil, errHandshake
	}
	if c.bbr {
		congestion.UseBBR(l.conn, bbr.ProfileStandard)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		l.close()
		return nil, net.ErrClosed
	}
	c.links = append(c.links, l)
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		<-l.conn.Context().Done()
		c.mu.Lock()
		c.links = slices.DeleteFunc(c.links, func(x *link) bool { return x == l })
		c.mu.Unlock()
		l.close()
	}()
	return l, nil
}

// authenticate sends version 0, command 0, the UUID and a token bound to this
// TLS session. The stream stays open for the life of the connection.
func (c *Client) authenticate(ctx context.Context, conn *quic.Conn) error {
	state := conn.ConnectionState().TLS
	token, err := state.ExportKeyingMaterial(string(c.id[:]), []byte(c.password), 32)
	if err != nil {
		return err
	}
	uni, err := conn.OpenUniStreamSync(ctx)
	if err != nil {
		return err
	}
	_, err = uni.Write(append(append([]byte{0, 0}, c.id[:]...), token...))
	return err
}

func (c *Client) failure(ctx context.Context) error {
	if c.ctx.Err() != nil {
		return net.ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return errHandshake
}

// Close ends every connection and socket of the client.
func (c *Client) Close() error {
	c.mu.Lock()
	c.closed = true
	links := c.links
	c.links = nil
	c.mu.Unlock()
	c.cancel()
	for _, l := range links {
		l.close()
	}
	// A connection attempt that is still running ends with the context.
	c.dialing <- struct{}{}
	<-c.dialing
	c.wg.Wait()
	return nil
}

// connected presents a connected UDP socket as the PacketConn quic-go wants.
type connected struct {
	net.Conn
	peer net.Addr
}

func (c *connected) ReadFrom(p []byte) (int, net.Addr, error) {
	n, err := c.Read(p)
	return n, c.peer, err
}

func (c *connected) WriteTo(p []byte, _ net.Addr) (int, error) { return c.Write(p) }

// SetReadBuffer and SetWriteBuffer let quic-go enlarge a real socket's buffers.
func (c *connected) SetReadBuffer(n int) error {
	if b, ok := c.Conn.(interface{ SetReadBuffer(int) error }); ok {
		return b.SetReadBuffer(n)
	}
	return nil
}

func (c *connected) SetWriteBuffer(n int) error {
	if b, ok := c.Conn.(interface{ SetWriteBuffer(int) error }); ok {
		return b.SetWriteBuffer(n)
	}
	return nil
}

type name struct{ network, address string }

func (n name) Network() string { return n.network }
func (n name) String() string  { return n.address }

// stream is one QUIC stream as a net.Conn.
type stream struct {
	s      *quic.Stream
	remote net.Addr
	wmu    sync.Mutex // quic-go forbids Close during Write
}

func (s *stream) Read(p []byte) (int, error) {
	n, err := s.s.Read(p)
	return n, scrub(err)
}

func (s *stream) Write(p []byte) (int, error) {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	n, err := s.s.Write(p)
	return n, scrub(err)
}

// CloseWrite ends the sending direction only.
func (s *stream) CloseWrite() error {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	return scrub(s.s.Close())
}

func (s *stream) Close() error {
	s.s.CancelRead(0)
	_ = s.s.SetWriteDeadline(time.Now()) // releases a blocked Write
	s.wmu.Lock()
	defer s.wmu.Unlock()
	_ = s.s.Close()
	return nil
}

func (s *stream) LocalAddr() net.Addr                { return name{s.remote.Network(), ""} }
func (s *stream) RemoteAddr() net.Addr               { return s.remote }
func (s *stream) SetDeadline(t time.Time) error      { return s.s.SetDeadline(t) }
func (s *stream) SetReadDeadline(t time.Time) error  { return s.s.SetReadDeadline(t) }
func (s *stream) SetWriteDeadline(t time.Time) error { return s.s.SetWriteDeadline(t) }

// packets carries datagrams over one stream. The stream opens with the request
// type and the first destination; each datagram is then address, length, data.
type packets struct {
	stream
	rmu  sync.Mutex
	sent bool // guarded by wmu
}

func (p *packets) WriteTo(b []byte, addr net.Addr) (int, error) {
	if len(b) > 0xffff {
		return 0, errDestination
	}
	p.wmu.Lock()
	defer p.wmu.Unlock()
	var frame []byte
	var err error
	if !p.sent {
		if frame, err = appendAddress([]byte{udpRequest}, addr.String()); err != nil {
			return 0, err
		}
	}
	if frame, err = appendAddress(frame, addr.String()); err != nil {
		return 0, err
	}
	frame = append(binary.BigEndian.AppendUint16(frame, uint16(len(b))), b...)
	if _, err := p.s.Write(frame); err != nil {
		return 0, scrub(err)
	}
	p.sent = true
	return len(b), nil
}

// ReadFrom returns one datagram, cut to fit b. A deadline that expires in the
// middle of a datagram leaves the session unusable.
func (p *packets) ReadFrom(b []byte) (int, net.Addr, error) {
	p.rmu.Lock()
	defer p.rmu.Unlock()
	from, err := readAddress(p.s)
	if err != nil {
		return 0, nil, scrub(err)
	}
	var size [2]byte
	if _, err := io.ReadFull(p.s, size[:]); err != nil {
		return 0, nil, scrub(err)
	}
	length := int(binary.BigEndian.Uint16(size[:]))
	n, err := io.ReadFull(p.s, b[:min(length, len(b))])
	if err == nil {
		_, err = io.CopyN(io.Discard, p.s, int64(length-n))
	}
	if err != nil {
		return 0, nil, scrub(err)
	}
	return n, from, nil
}

// Address types on the wire.
const (
	atypIPv4   = 1
	atypDomain = 3
	atypIPv6   = 4
)

func appendAddress(b []byte, address string) ([]byte, error) {
	host, port, err := net.SplitHostPort(address)
	n, perr := strconv.ParseUint(port, 10, 16)
	if err != nil || perr != nil || n == 0 || host == "" || len(host) > 255 {
		return nil, errDestination
	}
	switch ip, err := netip.ParseAddr(host); {
	case err != nil:
		b = append(append(b, atypDomain, byte(len(host))), host...)
	case ip.Unmap().Is4():
		v4 := ip.Unmap().As4()
		b = append(append(b, atypIPv4), v4[:]...)
	default:
		v6 := ip.As16()
		b = append(append(b, atypIPv6), v6[:]...)
	}
	return binary.BigEndian.AppendUint16(b, uint16(n)), nil
}

func readAddress(r io.Reader) (net.Addr, error) {
	var head [2]byte
	if _, err := io.ReadFull(r, head[:1]); err != nil {
		return nil, err
	}
	var size int
	switch head[0] {
	case atypIPv4:
		size = 4
	case atypIPv6:
		size = 16
	case atypDomain:
		if _, err := io.ReadFull(r, head[1:]); err != nil {
			return nil, err
		}
		size = int(head[1])
	default:
		return nil, errBroken
	}
	rest := make([]byte, size+2)
	if _, err := io.ReadFull(r, rest); err != nil {
		return nil, err
	}
	port := binary.BigEndian.Uint16(rest[size:])
	if head[0] == atypDomain {
		return name{"udp", net.JoinHostPort(string(rest[:size]), strconv.Itoa(int(port)))}, nil
	}
	return &net.UDPAddr{IP: rest[:size], Port: int(port)}, nil
}

// scrub keeps library error text, which can name addresses, inside the package.
func scrub(err error) error {
	var ne net.Error
	switch {
	case err == nil, err == io.EOF:
		return err
	case errors.Is(err, net.ErrClosed):
		return net.ErrClosed
	case errors.Is(err, os.ErrDeadlineExceeded), errors.As(err, &ne) && ne.Timeout():
		return os.ErrDeadlineExceeded
	default:
		return errBroken
	}
}
