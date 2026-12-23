// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package dnstunnel

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/net2share/vaydns/turbotunnel"
	utls "github.com/refraction-networking/utls"
	"golang.org/x/net/http2"
)

const (
	udpWorkers = 64
	dohWorkers = 16
	// queryTimeout is well over the one second a dnstt server may hold a
	// response while it waits for data.
	queryTimeout = 5 * time.Second
	dialTimeout  = 15 * time.Second
	maxMessage   = 64 * 1024
)

// carrier moves whole DNS messages to the resolver and back. It is the
// net.PacketConn under the DNS encoding, and the only thing here that dials.
type carrier struct {
	ctx     context.Context
	cancel  context.CancelFunc
	out, in chan []byte
	wg      sync.WaitGroup
	cleanup func()
}

func newCarrier(cfg Config, dial DialFunc) (*carrier, error) {
	// Not tied to the client's context: the session closes the layers above
	// first, so that they do not see this one fail and log it.
	ctx, cancel := context.WithCancel(context.Background())
	c := &carrier{ctx: ctx, cancel: cancel, out: make(chan []byte, turbotunnel.QueueSize), in: make(chan []byte, turbotunnel.QueueSize)}
	start := func(n int, run func()) {
		for range n {
			c.wg.Add(1)
			go func() { defer c.wg.Done(); run() }()
		}
	}
	// shake runs TLS over a dialled connection with a browser-like hello.
	shake := func(ctx context.Context, address, name string, id utls.ClientHelloID) (*utls.UConn, error) {
		raw, err := dial(ctx, "tcp", address)
		if err != nil {
			return nil, err
		}
		conn := utls.UClient(raw, &utls.Config{ServerName: name, RootCAs: cfg.rootCAs}, id)
		if err := conn.HandshakeContext(ctx); err != nil {
			_ = raw.Close()
			return nil, err
		}
		return conn, nil
	}
	switch cfg.Transport {
	case TransportUDP:
		start(udpWorkers, func() { c.perQuery(func(q []byte) error { return c.udp(dial, cfg.Resolver, q) }) })
	case TransportDoT:
		name, _, err := net.SplitHostPort(cfg.Resolver)
		if err != nil {
			cancel()
			return nil, err
		}
		start(1, func() {
			c.stream(func(ctx context.Context) (net.Conn, error) {
				// No ALPN: a resolver that advertises "dot" would refuse a browser's list.
				return shake(ctx, cfg.Resolver, name, utls.HelloRandomizedNoALPN)
			})
		})
	case TransportDoH:
		u, err := url.Parse(cfg.Resolver)
		if err != nil {
			cancel()
			return nil, err
		}
		address, name := dohAddress(u), u.Hostname()
		// Closing the idle connections is not enough: one that just had a
		// request cancelled is not idle yet, and would outlive the client.
		var mu sync.Mutex
		var opened []net.Conn
		h2 := &http2.Transport{DialTLSContext: func(ctx context.Context, _, _ string, _ *tls.Config) (net.Conn, error) {
			conn, err := shake(ctx, address, name, utls.HelloChrome_Auto)
			if err != nil {
				return nil, err
			}
			if conn.ConnectionState().NegotiatedProtocol != "h2" {
				_ = conn.Close()
				return nil, errors.New("dnstunnel: DoH resolver does not speak HTTP/2")
			}
			mu.Lock()
			defer mu.Unlock()
			if c.ctx.Err() != nil {
				_ = conn.Close()
				return nil, net.ErrClosed
			}
			opened = append(opened, conn.NetConn())
			return conn, nil
		}}
		c.cleanup = func() {
			mu.Lock()
			defer mu.Unlock()
			for _, conn := range opened {
				_ = conn.Close()
			}
			h2.CloseIdleConnections()
		}
		client := &http.Client{
			Transport: h2,
			// A redirect would send queries somewhere the user did not name.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}
		start(dohWorkers, func() { c.perQuery(func(q []byte) error { return c.https(client, cfg.Resolver, q) }) })
	}
	return c, nil
}

func (c *carrier) deliver(p []byte) {
	select {
	case c.in <- p:
	default: // KCP resends what is lost.
	}
}

// pause waits for d, and reports false when the carrier is closing.
func (c *carrier) pause(d time.Duration) bool {
	select {
	case <-c.ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}

// perQuery runs one exchange for each outgoing message, backing off on errors.
func (c *carrier) perQuery(exchange func([]byte) error) {
	const first, most = 100 * time.Millisecond, 5 * time.Second
	wait := first
	for {
		select {
		case <-c.ctx.Done():
			return
		case q := <-c.out:
			if exchange(q) == nil {
				wait = first
				continue
			}
			if !c.pause(wait) {
				return
			}
			wait = min(2*wait, most)
		}
	}
}

// udp sends one query from its own socket, so each has a fresh source port, and
// skips answers that do not match it or carry an error: those are what an
// injector sends.
func (c *carrier) udp(dial DialFunc, resolver string, query []byte) error {
	ctx, cancel := context.WithTimeout(c.ctx, queryTimeout)
	defer cancel()
	conn, err := dial(ctx, "udp", resolver)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { _ = conn.Close() })()
	if _, err := conn.Write(query); err != nil {
		return err
	}
	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			return err
		}
		if n >= 12 && buf[0] == query[0] && buf[1] == query[1] && buf[2]&0x80 != 0 && buf[3]&0x0f == 0 {
			c.deliver(buf[:n])
			return nil
		}
	}
}

func (c *carrier) https(client *http.Client, endpoint string, query []byte) error {
	ctx, cancel := context.WithTimeout(c.ctx, dialTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(query))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/dns-message")
	req.Header.Set("Content-Type", "application/dns-message")
	req.Header.Set("User-Agent", "")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New("dnstunnel: DoH resolver refused the query")
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxMessage))
	if err != nil {
		return err
	}
	c.deliver(body)
	return nil
}

// stream keeps one length-prefixed connection (DoT) open and pipelines on it.
func (c *carrier) stream(open func(context.Context) (net.Conn, error)) {
	for c.ctx.Err() == nil {
		ctx, cancel := context.WithTimeout(c.ctx, dialTimeout)
		conn, err := open(ctx)
		cancel()
		if err != nil {
			if !c.pause(time.Second) {
				return
			}
			continue
		}
		c.pipeline(conn)
		if !c.pause(100 * time.Millisecond) {
			return
		}
	}
}

func (c *carrier) pipeline(conn net.Conn) {
	ctx, cancel := context.WithCancel(c.ctx)
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	read := make(chan struct{})
	go func() {
		defer close(read)
		defer cancel()
		for {
			var n uint16
			if binary.Read(conn, binary.BigEndian, &n) != nil {
				return
			}
			p := make([]byte, n)
			if _, err := io.ReadFull(conn, p); err != nil {
				return
			}
			c.deliver(p)
		}
	}()
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
		case q := <-c.out:
			if _, err := conn.Write(append(binary.BigEndian.AppendUint16(nil, uint16(len(q))), q...)); err != nil {
				cancel()
			}
		}
	}
	cancel()
	stop()
	_ = conn.Close()
	<-read
}

// ReadFrom returns the next answer from the resolver.
func (c *carrier) ReadFrom(p []byte) (int, net.Addr, error) {
	select {
	case <-c.ctx.Done():
		return 0, nil, net.ErrClosed
	case msg := <-c.in:
		return copy(p, msg), turbotunnel.DummyAddr{}, nil
	}
}

// WriteTo queues a query; it drops it when the queue is full.
func (c *carrier) WriteTo(p []byte, _ net.Addr) (int, error) {
	if c.ctx.Err() != nil {
		return 0, net.ErrClosed
	}
	select {
	case c.out <- bytes.Clone(p):
	default:
	}
	return len(p), nil
}

// Close ends every worker and socket before it returns.
func (c *carrier) Close() error {
	c.cancel()
	c.wg.Wait()
	if c.cleanup != nil {
		c.cleanup()
	}
	return nil
}

// LocalAddr and the deadlines complete net.PacketConn; nothing here uses them.
func (c *carrier) LocalAddr() net.Addr              { return turbotunnel.DummyAddr{} }
func (c *carrier) SetDeadline(time.Time) error      { return nil }
func (c *carrier) SetReadDeadline(time.Time) error  { return nil }
func (c *carrier) SetWriteDeadline(time.Time) error { return nil }
