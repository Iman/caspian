// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package methods

import (
	"context"
	"encoding/json"
	"net"
	"sync"
	"time"

	"github.com/xtls/xray-core/common"
	"github.com/xtls/xray-core/common/buf"
	"github.com/xtls/xray-core/common/errors"
	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/common/session"
	"github.com/xtls/xray-core/common/signal"
	"github.com/xtls/xray-core/common/task"
	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/features/dns"
	"github.com/xtls/xray-core/features/policy"
	"github.com/xtls/xray-core/transport"
	"github.com/xtls/xray-core/transport/internet"
	"google.golang.org/protobuf/types/known/structpb"
)

// dialTimeout bounds reaching the server: the socket, the handshake and the
// first stream. It is under the sixteen seconds of the engine's own dialer
// plus its handshake, so a silent server is reported rather than waited on.
const dialTimeout = 15 * time.Second

// tunnel is one method's connection to its server.
type tunnel interface {
	DialTCP(ctx context.Context, dest xnet.Destination) (net.Conn, error)
	ListenPacket(ctx context.Context, dest xnet.Destination) (packetConn, error)
	Close() error
}

// packetConn carries datagrams to and from any destination.
type packetConn interface {
	ReadFrom(p []byte) (int, xnet.Destination, error)
	WriteTo(p []byte, dest xnet.Destination) error
	Close() error
}

// method is a parsed outbound: where its server is and how to start it.
type method struct {
	protocol string
	server   xnet.Address
	port     xnet.Port
	start    func(h *Handler) (tunnel, error)
	// timeout bounds one dial through the tunnel; zero means dialTimeout.
	timeout time.Duration
}

func parse(o outbound) (*method, error) {
	var m *method
	var err error
	switch o.Protocol {
	case "tuic":
		m, err = parseTUIC(o)
	case "anytls":
		m, err = parseAnyTLS(o)
	case "amneziawg":
		return parseAmneziaWG(o)
	default:
		return parseWave2(o)
	}
	if err != nil {
		return nil, err
	}
	var head struct {
		Address string `json:"address"`
		Port    uint16 `json:"port"`
	}
	if json.Unmarshal(o.Settings, &head) != nil || head.Address == "" || head.Port == 0 {
		return nil, errConfig
	}
	m.server, m.port = xnet.ParseAddress(head.Address), xnet.Port(head.Port)
	return m, nil
}

// Handler is the engine outbound for every method here.
type Handler struct {
	*method
	policy policy.Manager
	dns    dns.Client

	// ctx ends when the handler is closed.
	ctx    context.Context
	cancel context.CancelFunc

	// starting is held while the tunnel is brought up or taken down. It is not
	// mu: a device being brought up sends at once when its profile has a
	// keepalive, and sending goes through open, which takes mu.
	starting sync.Mutex

	mu      sync.Mutex
	dialer  internet.Dialer
	tunnel  tunnel
	sockets map[*socket]struct{}
	closed  bool
}

func newHandler(ctx context.Context, settings *structpb.Struct) (*Handler, error) {
	var o outbound
	if json.Unmarshal([]byte(settings.Fields["outbound"].GetStringValue()), &o) != nil {
		return nil, errConfig
	}
	m, err := parse(o)
	if err != nil {
		return nil, err
	}
	v := core.MustFromContext(ctx)
	h := &Handler{
		method:  m,
		policy:  v.GetFeature(policy.ManagerType()).(policy.Manager),
		dns:     v.GetFeature(dns.ClientType()).(dns.Client),
		sockets: map[*socket]struct{}{},
	}
	h.ctx, h.cancel = context.WithCancel(context.Background())
	return h, nil
}

// socket is a connection to the server that Close will not forget.
type socket struct {
	net.Conn
	h    *Handler
	once sync.Once
	err  error
}

func (s *socket) Close() error {
	s.once.Do(func() {
		s.err = s.Conn.Close()
		s.h.mu.Lock()
		delete(s.h.sockets, s)
		s.h.mu.Unlock()
	})
	return s.err
}

// open is the only place this package reaches the network.
func (h *Handler) open(ctx context.Context, dest xnet.Destination) (net.Conn, error) {
	h.mu.Lock()
	dialer, closed := h.dialer, h.closed
	h.mu.Unlock()
	if closed {
		return nil, net.ErrClosed
	}
	conn, err := dialer.Dial(ctx, dest)
	if err != nil {
		// Logged here because the client packages report their own words only,
		// and the engine's log would otherwise not say why nothing carried. The
		// engine redacts it.
		errors.LogInfoInner(ctx, err, "could not open a socket to the server")
		return nil, err
	}
	s := &socket{Conn: conn, h: h}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		_ = conn.Close()
		return nil, net.ErrClosed
	}
	h.sockets[s] = struct{}{}
	return s, nil
}

// serverDest is the one server of a method that has one.
func (h *Handler) serverDest(network xnet.Network) xnet.Destination {
	return xnet.Destination{Network: network, Address: h.server, Port: h.port}
}

// use returns the running tunnel, starting it on first use.
func (h *Handler) use(dialer internet.Dialer) (tunnel, error) {
	h.starting.Lock()
	defer h.starting.Unlock()
	h.mu.Lock()
	t, closed := h.tunnel, h.closed
	h.dialer = dialer
	h.mu.Unlock()
	if closed {
		return nil, net.ErrClosed
	}
	if t != nil {
		return t, nil
	}
	t, err := h.start(h)
	if err != nil {
		return nil, err
	}
	h.mu.Lock()
	h.tunnel = t
	h.mu.Unlock()
	return t, nil
}

// Close stops the tunnel and closes every socket before it returns, so that a
// stop followed by a start begins from nothing.
func (h *Handler) Close() error {
	h.mu.Lock()
	h.closed = true // open now refuses
	h.mu.Unlock()
	h.cancel()
	h.starting.Lock() // a start under way finishes first
	defer h.starting.Unlock()
	h.mu.Lock()
	t := h.tunnel
	h.tunnel = nil
	h.mu.Unlock()
	var err error
	if t != nil {
		err = t.Close()
	}
	h.mu.Lock()
	left := make([]*socket, 0, len(h.sockets))
	for s := range h.sockets {
		left = append(left, s)
	}
	h.mu.Unlock()
	for _, s := range left {
		_ = s.Close()
	}
	return err
}

// Process implements proxy.Outbound. There is no fallback: a failure here ends
// the connection.
func (h *Handler) Process(ctx context.Context, link *transport.Link, dialer internet.Dialer) error {
	outbounds := session.OutboundsFromContext(ctx)
	ob := outbounds[len(outbounds)-1]
	if !ob.Target.IsValid() {
		return errConfig
	}
	ob.Name = h.protocol
	ob.CanSpliceCopy = 3
	target := ob.Target

	t, err := h.use(dialer)
	if err != nil {
		return err
	}
	timeouts := h.policy.ForLevel(0).Timeouts
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	timer := signal.CancelAfterInactivity(ctx, cancel, timeouts.ConnectionIdle)
	dialCtx, done := context.WithTimeout(ctx, max(h.timeout, dialTimeout))
	defer done()

	var reader buf.Reader
	var writer buf.Writer
	if target.Network == xnet.Network_UDP {
		conn, err := t.ListenPacket(dialCtx, target)
		if err != nil {
			return err
		}
		defer func() { _ = conn.Close() }()
		p := &packets{conn: conn, dest: target}
		reader, writer = p, p
	} else {
		conn, err := t.DialTCP(dialCtx, target)
		if err != nil {
			return err
		}
		defer func() { _ = conn.Close() }()
		reader, writer = buf.NewReader(conn), buf.NewWriter(conn)
	}

	request := func() error {
		defer timer.SetTimeout(timeouts.DownlinkOnly)
		return buf.Copy(link.Reader, writer, buf.UpdateActivity(timer))
	}
	response := func() error {
		defer timer.SetTimeout(timeouts.UplinkOnly)
		return buf.Copy(reader, link.Writer, buf.UpdateActivity(timer))
	}
	if err := task.Run(ctx, request, task.OnSuccess(response, task.Close(link.Writer))); err != nil {
		common.Interrupt(link.Reader)
		common.Interrupt(link.Writer)
		return err
	}
	return nil
}

// packets adapts a packetConn to the engine's buffers.
type packets struct {
	conn packetConn
	dest xnet.Destination
}

func (p *packets) ReadMultiBuffer() (buf.MultiBuffer, error) {
	b := buf.New()
	b.Resize(0, buf.Size)
	n, from, err := p.conn.ReadFrom(b.Bytes())
	if err != nil {
		b.Release()
		return nil, err
	}
	b.Resize(0, int32(n))
	b.UDP = &from
	return buf.MultiBuffer{b}, nil
}

func (p *packets) WriteMultiBuffer(mb buf.MultiBuffer) error {
	defer buf.ReleaseMulti(mb)
	for _, b := range mb {
		if b == nil {
			continue
		}
		dest := p.dest
		if b.UDP != nil {
			dest = *b.UDP
		}
		if err := p.conn.WriteTo(b.Bytes(), dest); err != nil {
			return err
		}
	}
	return nil
}
