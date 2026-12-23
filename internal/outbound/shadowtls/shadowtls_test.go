// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package shadowtls

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"errors"
	"io"
	"math/big"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sagernet/sing-shadowsocks"
	"github.com/sagernet/sing-shadowsocks/shadowaead"
	"github.com/sagernet/sing-shadowsocks/shadowaead_2022"
	stls "github.com/sagernet/sing-shadowtls"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	fakeServer = "shadowtls.invalid:443" // only the test DialFunc can reach it
	frontName  = "front.example.com"
	outerPass  = "synthetic-outer-password"
)

var key2022 = base64.StdEncoding.EncodeToString([]byte("synthetic-16-key"))

func validConfig() Config {
	return Config{Server: fakeServer, Version: 3, Password: outerPass, ServerName: frontName,
		Method: "2022-blake3-aes-128-gcm", Key: key2022}
}

func TestValidate(t *testing.T) {
	require.NoError(t, validConfig().Validate())
	good := map[string]func(*Config){
		"version 0 means 3": func(c *Config) { c.Version = 0 },
		"version 2":         func(c *Config) { c.Version = 2 },
		"legacy aead":       func(c *Config) { c.Method, c.Key = "chacha20-ietf-poly1305", "synthetic" },
		"IP server":         func(c *Config) { c.Server = "192.0.2.1:8443" },
		"IPv6 server":       func(c *Config) { c.Server = "[2001:db8::1]:443" },
	}
	for name, change := range good {
		c := validConfig()
		change(&c)
		assert.NoError(t, c.Validate(), name)
	}
	bad := map[string]func(*Config){
		"no server":           func(c *Config) { c.Server = "" },
		"no port":             func(c *Config) { c.Server = "shadowtls.invalid" },
		"port 0":              func(c *Config) { c.Server = "shadowtls.invalid:0" },
		"port too big":        func(c *Config) { c.Server = "shadowtls.invalid:70000" },
		"no host":             func(c *Config) { c.Server = ":443" },
		"version 1":           func(c *Config) { c.Version = 1 },
		"version 4":           func(c *Config) { c.Version = 4 },
		"no password":         func(c *Config) { c.Password = "" },
		"no server name":      func(c *Config) { c.ServerName = "" },
		"IP server name":      func(c *Config) { c.ServerName = "192.0.2.1" },
		"no method":           func(c *Config) { c.Method = "" },
		"method none":         func(c *Config) { c.Method = "none" },
		"stream method":       func(c *Config) { c.Method = "aes-256-cfb" },
		"no key":              func(c *Config) { c.Key = "" },
		"2022 key too short":  func(c *Config) { c.Key = base64.StdEncoding.EncodeToString([]byte("short")) },
		"2022 key not base64": func(c *Config) { c.Key = "%%%secret%%%" },
	}
	for name, change := range bad {
		c := validConfig()
		change(&c)
		err := c.Validate()
		if assert.ErrorIs(t, err, ErrConfig, name) {
			for _, secret := range []string{c.Password, c.Key, "shadowtls.invalid", "192.0.2.1"} {
				if secret != "" {
					assert.NotContains(t, err.Error(), secret, name)
				}
			}
		}
	}
	_, err := New(validConfig(), nil)
	assert.ErrorIs(t, err, ErrConfig, "nil DialFunc")
}

// --- reference server: sing-shadowtls service, sing-shadowsocks inside ---

type handlerFunc func(context.Context, net.Conn)

func (f handlerFunc) NewConnectionEx(ctx context.Context, conn net.Conn, _, _ M.Socksaddr, _ N.CloseHandlerFunc) {
	f(ctx, conn)
}

type ssHandler struct{}

func (ssHandler) NewConnection(ctx context.Context, conn net.Conn, m M.Metadata) error {
	defer conn.Close()
	up, err := net.Dial("tcp", m.Destination.String())
	if err != nil {
		return err
	}
	defer up.Close()
	go func() { _, _ = io.Copy(up, conn); up.Close() }()
	_, err = io.Copy(conn, up)
	return err
}
func (ssHandler) NewPacketConnection(context.Context, N.PacketConn, M.Metadata) error { return nil }
func (ssHandler) NewError(context.Context, error)                                     {}

// serve accepts until closed; close waits for every handler.
func serve(t *testing.T, handle func(net.Conn)) (string, func()) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	var mu sync.Mutex
	var wg sync.WaitGroup
	conns := []net.Conn{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			conns = append(conns, c)
			mu.Unlock()
			wg.Add(1)
			go func() { defer wg.Done(); defer c.Close(); handle(c) }()
		}
	}()
	var once sync.Once
	stop := func() {
		once.Do(func() {
			l.Close()
			mu.Lock()
			for _, c := range conns {
				c.Close()
			}
			mu.Unlock()
			wg.Wait()
		})
	}
	t.Cleanup(stop)
	return l.Addr().String(), stop
}

type fixture struct {
	server string
	echo   string
	roots  *x509.CertPool
	stop   func()
}

// cover starts the TLS site the handshake is borrowed from, and an echo target.
func cover(t *testing.T) (front, echo string, roots *x509.CertPool, stop func()) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: frontName},
		DNSNames: []string{frontName}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	require.NoError(t, err)
	cert, err := x509.ParseCertificate(der)
	require.NoError(t, err)
	roots = x509.NewCertPool()
	roots.AddCert(cert)

	front, stopFront := serve(t, func(c net.Conn) {
		s := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: priv}}})
		_, _ = io.Copy(io.Discard, s)
	})
	echo, stopEcho := serve(t, func(c net.Conn) { _, _ = io.Copy(c, c) })
	return front, echo, roots, func() { stopEcho(); stopFront() }
}

func shadowsocksServer(t *testing.T, method, key string) shadowsocks.Service {
	t.Helper()
	var ss shadowsocks.Service
	var err error
	if strings.HasPrefix(method, "2022-") {
		ss, err = shadowaead_2022.NewServiceWithPassword(method, key, 60, ssHandler{}, nil)
	} else {
		ss, err = shadowaead.NewService(method, nil, key, 60, ssHandler{})
	}
	require.NoError(t, err)
	return ss
}

func startServers(t *testing.T, version int, method, key string) fixture {
	t.Helper()
	front, echo, roots, stopCover := cover(t)
	ss := shadowsocksServer(t, method, key)
	service, err := stls.NewService(stls.ServiceConfig{
		Version:    version,
		Password:   outerPass,
		Users:      []stls.User{{Name: "u", Password: outerPass}},
		Handshake:  stls.HandshakeConfig{Server: M.ParseSocksaddr(front), Dialer: N.SystemDialer},
		StrictMode: true,
		Handler: handlerFunc(func(ctx context.Context, c net.Conn) {
			_ = ss.NewConnection(ctx, c, M.Metadata{})
		}),
		Logger: logger.NOP(),
	})
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	server, stopServer := serve(t, func(c net.Conn) {
		_ = service.NewConnection(ctx, c, M.Socksaddr{}, M.Socksaddr{}, nil)
	})
	return fixture{server: server, echo: echo, roots: roots, stop: func() {
		cancel()
		stopServer()
		stopCover()
	}}
}

// recorder is a DialFunc that is the only route to the server.
type recorder struct {
	target      string
	dials, open atomic.Int32
}

type countedConn struct {
	net.Conn
	once sync.Once
	r    *recorder
}

func (c *countedConn) Close() error {
	c.once.Do(func() { c.r.open.Add(-1) })
	return c.Conn.Close()
}

func (r *recorder) dial(ctx context.Context, network, address string) (net.Conn, error) {
	if network != "tcp" || address != fakeServer {
		return nil, errors.New("unexpected dial " + network + " " + address)
	}
	r.dials.Add(1)
	c, err := (&net.Dialer{}).DialContext(ctx, "tcp", r.target)
	if err != nil {
		return nil, err
	}
	r.open.Add(1)
	return &countedConn{Conn: c, r: r}, nil
}

func newClient(t *testing.T, cfg Config, f fixture) (*Client, *recorder) {
	t.Helper()
	r := &recorder{target: f.server}
	c, err := New(cfg, r.dial)
	require.NoError(t, err)
	c.roots = f.roots
	t.Cleanup(func() { c.Close() })
	return c, r
}

func ctxT(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func echoOnce(ctx context.Context, c *Client, dest string, size int) error {
	conn, err := c.DialContext(ctx, "tcp", dest)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	msg := make([]byte, size)
	_, _ = rand.Read(msg)
	go func() { _, _ = conn.Write(msg) }()
	got := make([]byte, size)
	if _, err := io.ReadFull(conn, got); err != nil {
		return err
	}
	if !bytes.Equal(got, msg) {
		return errors.New("echo differs")
	}
	return nil
}

func TestEcho(t *testing.T) {
	for _, tc := range []struct {
		version     int
		method, key string
	}{
		{3, "2022-blake3-aes-128-gcm", key2022},
		{3, "aes-256-gcm", "synthetic-inner"},
		{2, "2022-blake3-aes-128-gcm", key2022},
		{2, "chacha20-ietf-poly1305", "synthetic-inner"},
	} {
		f := startServers(t, tc.version, tc.method, tc.key)
		cfg := validConfig()
		cfg.Version, cfg.Method, cfg.Key = tc.version, tc.method, tc.key
		c, r := newClient(t, cfg, f)
		for _, size := range []int{1, 100, 20000, 1 << 20} {
			assert.NoError(t, echoOnce(ctxT(t), c, f.echo, size), "v%d %s %d bytes", tc.version, tc.method, size)
		}
		assert.EqualValues(t, 4, r.dials.Load())
		require.NoError(t, c.Close())
		assert.EqualValues(t, 0, r.open.Load(), "sockets left open")
		f.stop()
	}
}

func TestWrongCredentialCarriesNothing(t *testing.T) {
	for name, change := range map[string]func(*Config){
		"v3 outer password": func(c *Config) { c.Password = "wrong-outer" },
		"v2 outer password": func(c *Config) { c.Version, c.Password = 2, "wrong-outer" },
		"inner key":         func(c *Config) { c.Key = base64.StdEncoding.EncodeToString([]byte("another-16-bytes")) },
		"untrusted front":   func(c *Config) { c.ServerName = "other.example.com" },
	} {
		// sing-shadowtls v0.2.1 has a data race in its version 2 SERVER
		// fallback; TestReferenceServer covers the case against the Rust one.
		if raceDetector && name == "v2 outer password" {
			continue
		}
		cfg := validConfig()
		change(&cfg)
		version := 3
		if cfg.Version == 2 {
			version = 2
		}
		f := startServers(t, version, cfg.Method, key2022)
		c, r := newClient(t, cfg, f)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err := echoOnce(ctx, c, f.echo, 64)
		cancel()
		if assert.Error(t, err, name) {
			for _, secret := range []string{cfg.Password, cfg.Key, "shadowtls.invalid", "127.0.0.1"} {
				assert.NotContains(t, err.Error(), secret, name)
			}
		}
		require.NoError(t, c.Close())
		assert.EqualValues(t, 0, r.open.Load(), name)
		f.stop()
	}
}

func TestSilentServerFailsInTime(t *testing.T) {
	silent, _ := serve(t, func(c net.Conn) { _, _ = io.Copy(io.Discard, c) })
	for _, version := range []int{2, 3} {
		cfg := validConfig()
		cfg.Version = version
		c, r := newClient(t, cfg, fixture{server: silent})
		c.timeout = 300 * time.Millisecond
		start := time.Now()
		_, err := c.DialContext(context.Background(), "tcp", "192.0.2.10:80")
		assert.ErrorIs(t, err, ErrHandshake)
		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Less(t, time.Since(start), 3*time.Second)
		assert.EqualValues(t, 0, r.open.Load())
	}
}

func TestCloseInterruptsDialAndRead(t *testing.T) {
	silent, _ := serve(t, func(c net.Conn) { _, _ = io.Copy(io.Discard, c) })
	c, r := newClient(t, validConfig(), fixture{server: silent})
	done := make(chan error)
	go func() {
		_, err := c.DialContext(context.Background(), "tcp", "192.0.2.10:80")
		done <- err
	}()
	require.Eventually(t, func() bool { return r.open.Load() == 1 }, time.Second, time.Millisecond)
	c.Close()
	select {
	case err := <-done:
		assert.ErrorIs(t, err, ErrClosed)
	case <-time.After(2 * time.Second):
		t.Fatal("dial survived Close")
	}
	assert.EqualValues(t, 0, r.open.Load())

	f := startServers(t, 3, "2022-blake3-aes-128-gcm", key2022)
	c2, _ := newClient(t, validConfig(), f)
	conn, err := c2.DialContext(ctxT(t), "tcp", f.echo)
	require.NoError(t, err)
	go func() { time.Sleep(100 * time.Millisecond); c2.Close() }()
	_, err = conn.Read(make([]byte, 1))
	assert.ErrorIs(t, err, net.ErrClosed)
}

func TestStopStartAndNoLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	f := startServers(t, 3, "2022-blake3-aes-128-gcm", key2022)
	for range 3 {
		c, r := newClient(t, validConfig(), f)
		conn, err := c.DialContext(ctxT(t), "tcp", f.echo) // left open: Close must end it
		require.NoError(t, err)
		require.NoError(t, echoOnce(ctxT(t), c, f.echo, 1000))
		require.NoError(t, c.Close())
		require.NoError(t, c.Close())
		assert.EqualValues(t, 0, r.open.Load())
		_, err = c.DialContext(ctxT(t), "tcp", f.echo)
		assert.ErrorIs(t, err, ErrClosed)
		conn.Close()
	}
	f.stop()
	// Not require.Eventually: it runs the condition in a goroutine of its own.
	for deadline := time.Now().Add(5 * time.Second); runtime.NumGoroutine() > before && time.Now().Before(deadline); {
		time.Sleep(20 * time.Millisecond)
	}
	assert.LessOrEqual(t, runtime.NumGoroutine(), before)
}

func TestDialFailureAndBadArguments(t *testing.T) {
	c, err := New(validConfig(), func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("dial tcp 192.0.2.1:443: refused")
	})
	require.NoError(t, err)
	defer c.Close()
	_, err = c.DialContext(ctxT(t), "tcp", "example.com:80")
	assert.ErrorIs(t, err, ErrDial)
	assert.NotContains(t, err.Error(), "192.0.2.1")
	_, err = c.DialContext(ctxT(t), "tcp", "secret-user-text")
	assert.ErrorIs(t, err, ErrAddress)
	assert.NotContains(t, err.Error(), "secret-user-text")
	_, err = c.DialContext(ctxT(t), "udp", "example.com:53")
	assert.ErrorIs(t, err, ErrNoUDP)
	_, err = c.DialContext(ctxT(t), "unix", "example.com:53")
	assert.ErrorIs(t, err, ErrNetwork)
	_, err = c.ListenPacket(ctxT(t))
	assert.ErrorIs(t, err, ErrNoUDP)
}

// TestReferenceServer runs against the original Rust implementation,
// github.com/ihciah/shadow-tls, built from public source. Set
// CASPIAN_SHADOWTLS_SERVER to the binary.
func TestReferenceServer(t *testing.T) {
	binary := os.Getenv("CASPIAN_SHADOWTLS_SERVER")
	if binary == "" {
		t.Skip("CASPIAN_SHADOWTLS_SERVER is not set")
	}
	for _, version := range []int{3, 2} {
		front, echo, roots, _ := cover(t)
		ss := shadowsocksServer(t, "2022-blake3-aes-128-gcm", key2022)
		inner, _ := serve(t, func(c net.Conn) { _ = ss.NewConnection(context.Background(), c, M.Metadata{}) })
		free, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		addr := free.Addr().String()
		free.Close()
		args := []string{"server", "--listen", addr, "--server", inner, "--tls", front, "--password", outerPass}
		if version == 3 {
			args = append([]string{"--v3", "--strict"}, args...)
		}
		var log bytes.Buffer
		cmd := exec.Command(binary, args...)
		cmd.Stdout, cmd.Stderr = &log, &log
		require.NoError(t, cmd.Start())
		kill := sync.OnceFunc(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
		t.Cleanup(func() {
			kill()
			if t.Failed() {
				t.Log(log.String())
			}
		})
		require.Eventually(t, func() bool {
			c, err := net.Dial("tcp", addr)
			if err == nil {
				c.Close()
			}
			return err == nil
		}, 5*time.Second, 50*time.Millisecond)

		cfg := validConfig()
		cfg.Version = version
		c, _ := newClient(t, cfg, fixture{server: addr, roots: roots})
		for _, size := range []int{1, 20000, 1 << 20} {
			assert.NoError(t, echoOnce(ctxT(t), c, echo, size), "v%d %d bytes", version, size)
		}
		cfg.Password = "wrong-outer"
		bad, _ := newClient(t, cfg, fixture{server: addr, roots: roots})
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		assert.Error(t, echoOnce(ctx, bad, echo, 64), "v%d wrong password", version)
		cancel()
		kill()
	}
}
