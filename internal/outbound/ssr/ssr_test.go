// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package ssr

import (
	"bytes"
	"context"
	"crypto/rand"
	"io"
	"net"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"caspianbyoc.org/caspian/internal/outbound/ssr/ssrtest"
)

const secret = "synthetic-SECRET-password"

func goodConfig() Config {
	return Config{Server: "ssr.invalid", Port: 8388, Password: secret, Method: "aes-256-ctr", Protocol: "origin", Obfs: "plain"}
}

func TestValidate(t *testing.T) {
	require.NoError(t, goodConfig().Validate())
	for _, m := range []string{"none", "rc4-md5", "aes-128-cfb", "aes-192-cfb", "AES-256-CFB", "aes-128-ctr", "aes-192-ctr", "chacha20", "chacha20-ietf", "xchacha20"} {
		c := goodConfig()
		c.Method = m
		assert.NoError(t, c.Validate(), m)
	}
	for _, p := range []string{"origin", "auth_sha1_v4", "auth_sha1_v4_compatible", "auth_aes128_md5", "auth_aes128_sha1", "auth_chain_a", "auth_chain_b"} {
		c := goodConfig()
		c.Protocol, c.ProtocolParam = p, "1234:synthetic"
		assert.NoError(t, c.Validate(), p)
	}
	for _, o := range []string{"plain", "http_simple", "http_simple_compatible", "http_post", "random_head", "tls1.2_ticket_auth", "tls1.2_ticket_fastauth"} {
		c := goodConfig()
		c.Obfs, c.ObfsParam = o, "front.example.com"
		assert.NoError(t, c.Validate(), o)
	}
	bad := map[string]func(*Config){
		"no server":                  func(c *Config) { c.Server = "" },
		"server with port":           func(c *Config) { c.Server = "ssr.invalid:8388" },
		"server with space":          func(c *Config) { c.Server = "a b" },
		"port zero":                  func(c *Config) { c.Port = 0 },
		"port high":                  func(c *Config) { c.Port = 65536 },
		"no password":                func(c *Config) { c.Password = "" },
		"no method":                  func(c *Config) { c.Method = "" },
		"aead method":                func(c *Config) { c.Method = "aes-256-gcm" },
		"unknown method":             func(c *Config) { c.Method = "salsa20" },
		"no protocol":                func(c *Config) { c.Protocol = "" },
		"unknown protocol":           func(c *Config) { c.Protocol = "auth_chain_f" },
		"no obfs":                    func(c *Config) { c.Obfs = "" },
		"unknown obfs":               func(c *Config) { c.Obfs = "tls1.3" },
		"bad user id":                func(c *Config) { c.Protocol, c.ProtocolParam = "auth_chain_a", "abc:def" },
		"obfs param newline in host": func(c *Config) { c.Obfs, c.ObfsParam = "tls1.2_ticket_auth", strings.Repeat("a", 300) },
		"negative timeout":           func(c *Config) { c.ConnectTimeout = -1 },
	}
	for name, mutate := range bad {
		c := goodConfig()
		mutate(&c)
		err := c.Validate()
		assert.Error(t, err, name)
		if err != nil {
			assert.NotContains(t, err.Error(), "SECRET", name)
			assert.NotContains(t, err.Error(), "ssr.invalid", name)
		}
		_, err = New(c, directDial)
		assert.Error(t, err, name)
	}
	_, err := New(goodConfig(), nil)
	assert.Error(t, err, "nil dial")
}

func directDial(ctx context.Context, network, address string) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, network, address)
}

// mapDial is the only route to a test server: its configured name does not
// resolve, so a socket opened any other way reaches nothing.
type mapDial struct {
	to    string
	mu    sync.Mutex
	calls []string
	open  atomic.Int32
}

func (m *mapDial) dial(ctx context.Context, network, address string) (net.Conn, error) {
	m.mu.Lock()
	m.calls = append(m.calls, network+" "+address)
	m.mu.Unlock()
	c, err := directDial(ctx, network, m.to)
	if err != nil {
		return nil, err
	}
	m.open.Add(1)
	return &counted{Conn: c, open: &m.open}, nil
}

type counted struct {
	net.Conn
	open *atomic.Int32
	once sync.Once
}

func (c *counted) Close() error {
	c.once.Do(func() { c.open.Add(-1) })
	return c.Conn.Close()
}

type echoes struct {
	tcp, udp string
	accepted atomic.Int32
}

func startEchoes(t *testing.T) *echoes {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { l.Close(); pc.Close() })
	e := &echoes{tcp: l.Addr().String(), udp: pc.LocalAddr().String()}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			e.accepted.Add(1)
			go func() { defer c.Close(); _, _ = io.Copy(c, c) }()
		}
	}()
	go func() {
		buf := make([]byte, 65536)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			_, _ = pc.WriteTo(buf[:n], from)
		}
	}()
	return e
}

// startPlainServer runs the ssrtest server.
func startPlainServer(t *testing.T, password string) string {
	t.Helper()
	addr := freeAddr(t)
	stop, err := ssrtest.Start(addr, password, nil)
	require.NoError(t, err)
	t.Cleanup(stop)
	return addr
}

func echoTCP(t *testing.T, c *Client, dest string, size int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := c.DialContext(ctx, "tcp", dest)
	require.NoError(t, err)
	defer conn.Close()
	require.NoError(t, conn.SetDeadline(time.Now().Add(10*time.Second)))
	msg := make([]byte, size)
	_, _ = rand.Read(msg)
	want := bytes.Clone(msg)
	for round := range 3 {
		errs := make(chan error, 1)
		go func() { _, err := conn.Write(msg); errs <- err }()
		got := make([]byte, size)
		_, err = io.ReadFull(conn, got)
		require.NoError(t, err, "round %d", round)
		require.NoError(t, <-errs)
		require.True(t, bytes.Equal(want, got), "echo differs in round %d", round)
		require.True(t, bytes.Equal(want, msg), "Write changed the caller's buffer")
	}
}

func echoUDP(t *testing.T, c *Client, dest string) {
	t.Helper()
	pc, err := c.ListenPacket(context.Background())
	require.NoError(t, err)
	defer pc.Close()
	to, err := net.ResolveUDPAddr("udp", dest)
	require.NoError(t, err)
	require.NoError(t, pc.SetDeadline(time.Now().Add(10*time.Second)))
	for _, size := range []int{1, 100, 1200} {
		msg := make([]byte, size)
		_, _ = rand.Read(msg)
		want := bytes.Clone(msg)
		_, err = pc.WriteTo(msg, to)
		require.NoError(t, err)
		require.True(t, bytes.Equal(want, msg), "WriteTo changed the caller's buffer")
		got := make([]byte, 2000)
		n, from, err := pc.ReadFrom(got)
		require.NoError(t, err, "size %d", size)
		assert.Equal(t, want, got[:n])
		assert.Equal(t, to.String(), from.String())
	}
}

func client(t *testing.T, cfg Config, d *mapDial) *Client {
	t.Helper()
	c, err := New(cfg, d.dial)
	require.NoError(t, err)
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestEcho(t *testing.T) {
	e := startEchoes(t)
	d := &mapDial{to: startPlainServer(t, secret)}
	c := client(t, goodConfig(), d)
	echoTCP(t, c, e.tcp, 32*1024)
	echoUDP(t, c, e.udp)
	require.NotEmpty(t, d.calls)
	for _, call := range d.calls {
		assert.Contains(t, []string{"tcp ssr.invalid:8388", "udp ssr.invalid:8388"}, call)
	}
	require.NoError(t, c.Close())
	assert.Zero(t, d.open.Load(), "sockets left open")
}

// readFails asserts that nothing comes back before the deadline.
func readFails(t *testing.T, conn net.Conn) error {
	t.Helper()
	require.NoError(t, conn.SetDeadline(time.Now().Add(2*time.Second)))
	_, _ = conn.Write([]byte("hello"))
	n, err := conn.Read(make([]byte, 64))
	require.Error(t, err)
	assert.Zero(t, n)
	assert.NotContains(t, err.Error(), "127.0.0.1")
	return err
}

func TestWrongPasswordCarriesNothing(t *testing.T) {
	e := startEchoes(t)
	cfg := goodConfig()
	cfg.Password = "synthetic-wrong"
	c := client(t, cfg, &mapDial{to: startPlainServer(t, secret)})
	conn, err := c.DialContext(context.Background(), "tcp", e.tcp)
	require.NoError(t, err, "SSR has no server reply to wait for")
	readFails(t, conn)
	assert.Zero(t, e.accepted.Load())
}

func silentServer(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() { defer c.Close(); _, _ = io.Copy(io.Discard, c) }()
		}
	}()
	return l.Addr().String()
}

func TestSilentServer(t *testing.T) {
	addr := silentServer(t)
	for _, obfs := range []string{"plain", "http_simple"} {
		cfg := goodConfig()
		cfg.Obfs = obfs
		conn, err := client(t, cfg, &mapDial{to: addr}).DialContext(context.Background(), "tcp", "192.0.2.1:80")
		require.NoError(t, err)
		readFails(t, conn)
	}
	for _, obfs := range []string{"tls1.2_ticket_auth", "random_head"} {
		cfg := goodConfig()
		cfg.Obfs, cfg.ConnectTimeout = obfs, time.Second
		d := &mapDial{to: addr}
		start := time.Now()
		_, err := client(t, cfg, d).DialContext(context.Background(), "tcp", "192.0.2.1:80")
		require.Error(t, err, obfs)
		assert.Less(t, time.Since(start), 3*time.Second)
		assert.Zero(t, d.open.Load())
	}
}

func TestDialFailureIsBoundedAndQuiet(t *testing.T) {
	cfg := goodConfig()
	cfg.ConnectTimeout = time.Second
	c, err := New(cfg, func(ctx context.Context, _, _ string) (net.Conn, error) {
		<-ctx.Done()
		return nil, &net.DNSError{Err: "no such host", Name: "ssr.invalid"}
	})
	require.NoError(t, err)
	defer c.Close()
	_, err = c.DialContext(context.Background(), "tcp", "192.0.2.1:80")
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "ssr.invalid")
}

// left returns the stack of a goroutine still inside the client or the SSR
// layers; the test rig's own goroutines do not count.
func left() string {
	buf := make([]byte, 1<<21)
	for _, g := range strings.Split(string(buf[:runtime.Stack(buf, true)]), "\n\n") {
		for _, mark := range []string{"ssr.(*Client)", "ssr.(*streamConn)", "ssr.(*packetConn)", "ssr.(*datagrams)", "mihomo/transport"} {
			if strings.Contains(g, mark) {
				return g
			}
		}
	}
	return ""
}

func TestCloseAndStartAgain(t *testing.T) {
	e := startEchoes(t)
	d := &mapDial{to: startPlainServer(t, secret)}
	for range 2 {
		c := client(t, goodConfig(), d)
		conn, err := c.DialContext(context.Background(), "tcp", e.tcp)
		require.NoError(t, err)
		pc, err := c.ListenPacket(context.Background())
		require.NoError(t, err)
		blocked := make(chan error, 2)
		go func() { _, err := conn.Read(make([]byte, 1)); blocked <- err }()
		go func() { _, _, err := pc.ReadFrom(make([]byte, 1)); blocked <- err }()
		require.NoError(t, c.Close())
		require.NoError(t, c.Close())
		for range 2 {
			select {
			case err := <-blocked:
				assert.Error(t, err)
			case <-time.After(3 * time.Second):
				t.Fatal("Close left a read blocked")
			}
		}
		_, err = c.DialContext(context.Background(), "tcp", e.tcp)
		assert.Error(t, err)
		_, err = c.ListenPacket(context.Background())
		assert.Error(t, err)
	}
	assert.Zero(t, d.open.Load(), "sockets left open")
	assert.Eventually(t, func() bool { return left() == "" }, 5*time.Second, 50*time.Millisecond, "%s", left())
	echoTCP(t, client(t, goodConfig(), d), e.tcp, 64)
}
