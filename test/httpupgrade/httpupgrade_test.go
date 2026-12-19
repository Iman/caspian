// SPDX-License-Identifier: AGPL-3.0-or-later

// Package httpupgrade_test isolates Xray's process-wide dialer from the appliance.
package httpupgrade_test

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"testing"
	"time"

	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/transport/internet"
	"github.com/xtls/xray-core/transport/internet/httpupgrade"
)

const switching = "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\n"

type pipeAdapter struct {
	net.Conn
	writing chan struct{}
}

func (p *pipeAdapter) Dial(string, string) (net.Conn, error) { return p, nil }

func (p *pipeAdapter) Write(b []byte) (int, error) {
	select {
	case p.writing <- struct{}{}:
	default:
	}
	return p.Conn.Write(b)
}

type result struct {
	conn     net.Conn
	err      error
	panicked bool
}

// No parallel subtests. Always join the dial before resetting the global dialer.
func start(t *testing.T, ctx context.Context, blockWrite bool) (net.Conn, <-chan result) {
	t.Helper()
	client, peer := net.Pipe()
	p := &pipeAdapter{client, make(chan struct{}, 1)}
	internet.UseAlternativeSystemDialer(internet.WithAdapter(p))
	out := make(chan result, 1)
	done := make(chan struct{})
	t.Cleanup(func() {
		peer.Close()
		client.Close()
		<-done
		internet.UseAlternativeSystemDialer(nil)
	})
	peer.SetDeadline(time.Now().Add(4 * time.Second))
	go func() {
		defer close(done)
		var r result
		defer func() {
			r.panicked = recover() != nil
			out <- r
		}()
		settings := &internet.MemoryStreamConfig{ProtocolName: "httpupgrade", ProtocolSettings: &httpupgrade.Config{Path: "/test"}}
		r.conn, r.err = httpupgrade.Dial(ctx, xnet.TCPDestination(xnet.LocalHostIP, 80), settings)
	}()
	if blockWrite {
		select {
		case <-p.writing:
		case <-time.After(time.Second):
			t.Fatal("dial did not attempt a write")
		}
	} else {
		req, err := http.ReadRequest(bufio.NewReader(peer))
		if err != nil {
			t.Fatal(err)
		}
		req.Body.Close()
		if req.URL.Path != "/test" || req.Header.Get("Upgrade") != "websocket" {
			t.Fatal("unexpected upgrade request")
		}
	}
	return peer, out
}

func finish(t *testing.T, out <-chan result) result {
	t.Helper()
	select {
	case r := <-out:
		if r.panicked {
			t.Fatal("dial panicked during handshake")
		}
		return r
	case <-time.After(time.Second):
		t.Fatal("dial still blocked after one second")
		return result{}
	}
}

func handoff(t *testing.T, buffered bool) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	peer, out := start(t, ctx, false)
	header := switching
	if buffered {
		header += "hello"
	}
	written := make(chan error, 1)
	go func() {
		_, err := io.WriteString(peer, header)
		if err == nil && !buffered {
			_, err = io.WriteString(peer, "hello")
		}
		written <- err
	}()
	r := finish(t, out)
	if r.err != nil || r.conn == nil {
		t.Fatalf("handshake failed: %v", r.err)
	}
	defer r.conn.Close()
	cancel()
	r.conn.SetReadDeadline(time.Now().Add(time.Second))
	var b [5]byte
	if _, err := io.ReadFull(r.conn, b[:]); err != nil || string(b[:]) != "hello" {
		t.Fatalf("payload lost after handoff: %v", err)
	}
	if err := <-written; err != nil {
		t.Fatal(err)
	}
}

func TestSuccessfulHandoff(t *testing.T) { handoff(t, false) }

// Compare unmodified engine revisions with
// CASPIAN_HTTPUPGRADE_EDGE=1 go test -count=1 ./test/httpupgrade
func TestHandshakeEdges(t *testing.T) {
	if os.Getenv("CASPIAN_HTTPUPGRADE_EDGE") != "1" {
		t.Skip("set CASPIAN_HTTPUPGRADE_EDGE=1 for upstream regression probes")
	}
	for _, name := range []string{"cancellation", "deadline", "blocked_write", "rejection"} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if name == "deadline" {
				var stop context.CancelFunc
				ctx, stop = context.WithTimeout(ctx, 300*time.Millisecond)
				defer stop()
			}
			peer, out := start(t, ctx, name == "blocked_write")
			switch name {
			case "rejection":
				if _, err := io.WriteString(peer, "HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\n\r\n"); err != nil {
					t.Fatal(err)
				}
			case "deadline":
				<-ctx.Done()
			default:
				cancel()
			}
			r := finish(t, out)
			if r.err == nil || r.conn != nil {
				t.Fatal("handshake did not return a failure")
			}
			peer.SetReadDeadline(time.Now().Add(time.Second))
			if _, err := peer.Read(make([]byte, 1)); err != io.EOF {
				t.Fatalf("peer did not observe close: %v", err)
			}
		})
	}
	t.Run("buffered", func(t *testing.T) { handoff(t, true) })
}
