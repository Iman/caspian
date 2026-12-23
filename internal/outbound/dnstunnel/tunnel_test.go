// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package dnstunnel

import (
	"bytes"
	"context"
	"io"
	"net"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type rig struct {
	cfg  Config
	dial *mapDial
	far  *farEnd
}

func newRig(t *testing.T, kind, transport, user, pass string) rig {
	t.Helper()
	far := startFarEnd(t, startEcho(t), user, pass)
	server, pub := startTunnelServer(t, kind, far.addr)
	configured, real, pool := startResolver(t, transport, server)
	return rig{
		cfg: Config{Domain: "t.example.com", PublicKey: pub, Transport: transport, Resolver: configured,
			FarEnd: FarEndSOCKS5, Username: user, Password: pass, VayDNS: kind == "vaydns",
			ConnectTimeout: 20 * time.Second, rootCAs: pool},
		dial: &mapDial{to: real},
		far:  far,
	}
}

func echoOnce(t *testing.T, c *Client, size int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := c.DialContext(ctx, "tcp", "echo.invalid:7")
	require.NoError(t, err)
	defer conn.Close()
	require.NoError(t, conn.SetDeadline(time.Now().Add(30*time.Second)))
	msg := bytes.Repeat([]byte("caspian-"), size/8)
	_, err = conn.Write(msg)
	require.NoError(t, err)
	got := make([]byte, len(msg))
	_, err = io.ReadFull(conn, got)
	require.NoError(t, err)
	assert.True(t, bytes.Equal(msg, got), "echo differs")
}

func TestEcho(t *testing.T) {
	for _, tc := range []struct{ name, kind, transport, user, pass string }{
		{"dnstt udp", "dnstt", TransportUDP, "", ""},
		{"dnstt dot", "dnstt", TransportDoT, "", ""},
		{"dnstt doh", "dnstt", TransportDoH, "", ""},
		{"dnstt udp socks auth", "dnstt", TransportUDP, "synthetic-user", "synthetic-pass"},
		{"vaydns udp", "vaydns", TransportUDP, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, tc.kind, tc.transport, tc.user, tc.pass)
			c, err := New(r.cfg, r.dial.dial)
			require.NoError(t, err)
			defer c.Close()
			echoOnce(t, c, 4096)
			echoOnce(t, c, 64)
			want := map[string]string{TransportUDP: "udp ", TransportDoT: "tcp ", TransportDoH: "tcp "}[tc.transport]
			calls := r.dial.seen()
			require.NotEmpty(t, calls)
			address := r.cfg.Resolver
			if tc.transport == TransportDoH {
				address = "example.com:443"
			}
			for _, call := range calls {
				assert.Equal(t, want+address, call)
				assert.Contains(t, r.cfg.Endpoints(), strings.SplitN(call, " ", 2)[1])
			}
		})
	}
}

func dialFails(t *testing.T, r rig, within time.Duration) error {
	t.Helper()
	c, err := New(r.cfg, r.dial.dial)
	require.NoError(t, err)
	defer c.Close()
	start := time.Now()
	conn, err := c.DialContext(context.Background(), "tcp", "echo.invalid:7")
	if conn != nil {
		conn.Close()
	}
	require.Error(t, err)
	assert.Less(t, time.Since(start), within)
	assert.NotContains(t, err.Error(), "invalid:")
	assert.NotContains(t, err.Error(), "synthetic")
	assert.NotContains(t, err.Error(), "example.com")
	return err
}

func TestWrongCredentialCarriesNothing(t *testing.T) {
	t.Run("server key", func(t *testing.T) {
		r := newRig(t, "dnstt", TransportUDP, "", "")
		r.cfg.PublicKey, r.cfg.ConnectTimeout = testKey, 4*time.Second
		dialFails(t, r, 8*time.Second)
		assert.Zero(t, r.far.conns.Load(), "the far end must not be reached")
	})
	t.Run("socks password", func(t *testing.T) {
		r := newRig(t, "dnstt", TransportUDP, "synthetic-user", "synthetic-pass")
		r.cfg.Password = "synthetic-wrong"
		dialFails(t, r, 25*time.Second)
		assert.Zero(t, r.far.connects.Load())
	})
}

func TestSilentServer(t *testing.T) {
	for _, transport := range []string{TransportUDP, TransportDoT, TransportDoH} {
		t.Run(transport, func(t *testing.T) {
			// A tunnel server that reads and never answers: resolver up, nothing behind.
			silent, err := net.ListenPacket("udp", "127.0.0.1:0")
			require.NoError(t, err)
			defer silent.Close()
			configured, real, pool := startResolver(t, transport, silent.LocalAddr().String())
			cfg := goodConfig()
			cfg.Transport, cfg.Resolver, cfg.rootCAs, cfg.ConnectTimeout = transport, configured, pool, 3*time.Second
			dialFails(t, rig{cfg: cfg, dial: &mapDial{to: real}}, 6*time.Second)
		})
	}
}

// left lists the goroutines the client or its libraries still run. The rig's
// own goroutines, and the KCP scheduler that lives as long as the process, do
// not count.
func left() []string {
	buf := make([]byte, 1<<22)
	var out []string
	for _, g := range strings.Split(string(buf[:runtime.Stack(buf, true)]), "\n\n") {
		for _, mark := range []string{"dnstunnel.(*carrier)", "dnstunnel.newCarrier", "net2share/vaydns", "xtaci/smux", "kcp-go/v5.(*UDPSession)", "(*ClientConn)", "(*clientConnReadLoop)"} {
			if strings.Contains(g, mark) {
				out = append(out, g)
				break
			}
		}
	}
	return out
}

func ended(t *testing.T) {
	t.Helper()
	assert.Eventually(t, func() bool { return len(left()) == 0 }, 15*time.Second, 100*time.Millisecond)
	if l := left(); len(l) > 0 {
		t.Fatalf("still running:\n%s", strings.Join(l, "\n\n"))
	}
}

func TestCloseAndStartAgain(t *testing.T) {
	for _, transport := range []string{TransportUDP, TransportDoT, TransportDoH} {
		t.Run(transport, func(t *testing.T) {
			r := newRig(t, "dnstt", transport, "", "")
			cycle := func() {
				c, err := New(r.cfg, r.dial.dial)
				require.NoError(t, err)
				conn, err := c.DialContext(context.Background(), "tcp", "echo.invalid:7")
				require.NoError(t, err)
				_, err = conn.Write([]byte("open at close"))
				require.NoError(t, err)
				require.NoError(t, c.Close())
				require.NoError(t, c.Close())
				_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
				_, err = io.ReadAll(conn)
				_ = err
				_, err = c.DialContext(context.Background(), "tcp", "echo.invalid:7")
				require.Error(t, err, "a closed client carries nothing")
			}
			cycle()
			ended(t)
			cycle()
			ended(t)
			c, err := New(r.cfg, r.dial.dial)
			require.NoError(t, err)
			defer c.Close()
			echoOnce(t, c, 64)
		})
	}
}

func TestCloseDuringHandshake(t *testing.T) {
	silent, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	defer silent.Close()
	c, err := New(goodConfig(), (&mapDial{to: silent.LocalAddr().String()}).dial)
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() {
		_, err := c.DialContext(context.Background(), "tcp", "echo.invalid:7")
		done <- err
	}()
	time.Sleep(500 * time.Millisecond)
	require.NoError(t, c.Close())
	select {
	case err := <-done:
		assert.Error(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("Close did not end the pending dial")
	}
	ended(t)
}
