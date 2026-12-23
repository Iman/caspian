// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package hysteria1

import (
	"context"
	"io"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// fakeHost can never be resolved or routed. A socket that reaches the server
// without going through the test DialFunc therefore carries nothing.
const fakeHost = "proxy.invalid"

// redirect is the only route from fakeHost to the loopback server.
type redirect struct {
	mu    sync.Mutex
	calls int
	last  time.Time // when the latest socket was opened
	open  map[*countedConn]struct{}
}

func (r *redirect) dial(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil || (host != fakeHost && host != "127.0.0.1") {
		return nil, net.UnknownNetworkError("test dialer refused an unexpected address")
	}
	var d net.Dialer
	conn, err := d.DialContext(ctx, network, net.JoinHostPort("127.0.0.1", port))
	if err != nil {
		return nil, err
	}
	c := &countedConn{Conn: conn, r: r}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.open == nil {
		r.open = map[*countedConn]struct{}{}
	}
	r.calls++
	r.last = time.Now()
	r.open[c] = struct{}{}
	return c, nil
}

func (r *redirect) counts() (calls, open int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.calls, len(r.open)
}

type countedConn struct {
	net.Conn
	r     *redirect
	muted atomic.Bool
}

// mute silences every socket open now. Sockets opened later work, as after an
// uplink has dropped and come back.
func (r *redirect) mute() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for c := range r.open {
		c.muted.Store(true)
	}
}

func (c *countedConn) Write(p []byte) (int, error) {
	if c.muted.Load() {
		return len(p), nil
	}
	return c.Conn.Write(p)
}

func (c *countedConn) Read(p []byte) (int, error) {
	for {
		n, err := c.Conn.Read(p)
		if err != nil || !c.muted.Load() {
			return n, err
		}
	}
}

func (c *countedConn) Close() error {
	c.r.mu.Lock()
	delete(c.r.open, c)
	c.r.mu.Unlock()
	return c.Conn.Close()
}

func tcpEcho(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				_, _ = io.Copy(c, c)
			}()
		}
	}()
	return l.Addr().String()
}

// greeter speaks first, as SSH and SMTP servers do.
func greeter(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			_, _ = c.Write([]byte("hello"))
			_ = c.Close()
		}
	}()
	return l.Addr().String()
}

func udpEcho(t *testing.T) *net.UDPAddr {
	t.Helper()
	pc, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	t.Cleanup(func() { _ = pc.Close() })
	go func() {
		buf := make([]byte, 65535)
		for {
			n, from, err := pc.ReadFromUDP(buf)
			if err != nil {
				return
			}
			_, _ = pc.WriteToUDP(buf[:n], from)
		}
	}()
	return pc.LocalAddr().(*net.UDPAddr)
}

func ctxFor(t *testing.T, d time.Duration) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), d)
	t.Cleanup(cancel)
	return ctx
}

// carryTCP sends one message through the client and reads it back.
func carryTCP(t *testing.T, c *Client, target string) error {
	t.Helper()
	conn, err := c.DialContext(ctxFor(t, 5*time.Second), "tcp", target)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}
	msg := []byte(strings.Repeat("caspian ", 8192))
	errc := make(chan error, 1)
	go func() {
		_, err := conn.Write(msg)
		errc <- err
	}()
	got := make([]byte, len(msg))
	if _, err := io.ReadFull(conn, got); err != nil {
		return err
	}
	if err := <-errc; err != nil {
		return err
	}
	require.Equal(t, msg, got)
	return nil
}

func carryUDP(t *testing.T, c *Client, target *net.UDPAddr) error {
	t.Helper()
	pc, err := c.ListenPacket(ctxFor(t, 5*time.Second), target.String())
	if err != nil {
		return err
	}
	defer pc.Close()
	buf := make([]byte, 2048)
	for _, size := range []int{1, 512, 1200} {
		msg := []byte(strings.Repeat("u", size))
		if err := pc.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			return err
		}
		if _, err := pc.WriteTo(msg, target); err != nil {
			return err
		}
		n, from, err := pc.ReadFrom(buf)
		if err != nil {
			return err
		}
		require.Equal(t, msg, buf[:n])
		require.Equal(t, target.String(), from.String())
	}
	return nil
}

type named string

func (named) Network() string  { return "udp" }
func (n named) String() string { return string(n) }

// carryUDPByName leaves the lookup of the destination to the server.
func carryUDPByName(t *testing.T, c *Client, port int) {
	t.Helper()
	pc, err := c.ListenPacket(ctxFor(t, 5*time.Second), "localhost:"+strconv.Itoa(port))
	require.NoError(t, err)
	defer pc.Close()
	require.NoError(t, pc.SetDeadline(time.Now().Add(5*time.Second)))
	_, err = pc.WriteTo([]byte("by name"), named("localhost:"+strconv.Itoa(port)))
	require.NoError(t, err)
	got := make([]byte, 64)
	n, _, err := pc.ReadFrom(got)
	require.NoError(t, err)
	require.Equal(t, "by name", string(got[:n]))
}

// deadlinesAreTimeouts checks what a relay depends on: an expired deadline
// must look like one.
func deadlinesAreTimeouts(t *testing.T, c *Client, target string) {
	t.Helper()
	conn, err := c.DialContext(ctxFor(t, 5*time.Second), "tcp", target)
	require.NoError(t, err)
	defer conn.Close()
	pc, err := c.ListenPacket(ctxFor(t, 5*time.Second), target)
	require.NoError(t, err)
	defer pc.Close()
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(200*time.Millisecond)))
	require.NoError(t, pc.SetDeadline(time.Now().Add(200*time.Millisecond)))
	_, terr := conn.Read(make([]byte, 1))
	_, _, uerr := pc.ReadFrom(make([]byte, 1))
	for _, err := range []error{terr, uerr} {
		var ne net.Error
		require.ErrorAs(t, err, &ne)
		require.True(t, ne.Timeout())
		require.ErrorIs(t, err, os.ErrDeadlineExceeded)
	}
}

// settle waits until the goroutine count is back at the baseline.
func settle(t *testing.T, baseline int) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for runtime.NumGoroutine() > baseline {
		if time.Now().After(deadline) {
			buf := make([]byte, 1<<20)
			t.Fatalf("goroutines: %d, baseline %d\n%s", runtime.NumGoroutine(), baseline, buf[:runtime.Stack(buf, true)])
		}
		time.Sleep(50 * time.Millisecond)
	}
}
