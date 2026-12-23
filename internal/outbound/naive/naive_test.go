// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package naive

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
	"encoding/binary"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	mrand "math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	utls "github.com/refraction-networking/utls"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/http2"
)

const (
	fakeServer = "naive.invalid:443" // only the test DialFunc can reach it
	user       = "synthetic-user"
	pass       = "synthetic-password"
)

func validConfig() Config { return Config{Server: fakeServer, Username: user, Password: pass} }

func TestValidate(t *testing.T) {
	require.NoError(t, validConfig().Validate())
	for name, change := range map[string]func(*Config){
		"IP server":   func(c *Config) { c.Server = "192.0.2.1:8443" },
		"IPv6 server": func(c *Config) { c.Server = "[2001:db8::1]:443" },
		"server name": func(c *Config) { c.ServerName = "front.example.com" },
	} {
		c := validConfig()
		change(&c)
		assert.NoError(t, c.Validate(), name)
	}
	for name, change := range map[string]func(*Config){
		"no server":       func(c *Config) { c.Server = "" },
		"no port":         func(c *Config) { c.Server = "naive.invalid" },
		"port 0":          func(c *Config) { c.Server = "naive.invalid:0" },
		"no host":         func(c *Config) { c.Server = ":443" },
		"a URL":           func(c *Config) { c.Server = "https://naive.invalid:443" },
		"no user":         func(c *Config) { c.Username = "" },
		"colon in user":   func(c *Config) { c.Username = "a:b" },
		"no password":     func(c *Config) { c.Password = "" },
		"newline in pass": func(c *Config) { c.Password = "secret\r\n" },
		"port in SNI":     func(c *Config) { c.ServerName = "front.example.com:443" },
		"space in SNI":    func(c *Config) { c.ServerName = "front example" },
	} {
		c := validConfig()
		change(&c)
		err := c.Validate()
		if assert.ErrorIs(t, err, ErrConfig, name) {
			for _, secret := range []string{user, pass, "naive.invalid", "secret", "front"} {
				assert.NotContains(t, err.Error(), secret, name)
			}
		}
	}
	_, err := New(validConfig(), nil)
	assert.ErrorIs(t, err, ErrConfig, "nil DialFunc")
}

// --- test server, written from the README's padding specification ---

type testServer struct {
	addr     string
	echo     string
	roots    *x509.CertPool
	certPEM  []byte
	keyPEM   []byte
	padding  bool // answer with a padding header, as a naive server does
	padded   atomic.Int32
	problems atomic.Value
	stop     func()
}

func certificate(t *testing.T) (tls.Certificate, *x509.CertPool, []byte, []byte) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "naive.invalid"},
		DNSNames: []string{"naive.invalid"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	require.NoError(t, err)
	cert, err := x509.ParseCertificate(der)
	require.NoError(t, err)
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	keyDER, err := x509.MarshalECPrivateKey(priv)
	require.NoError(t, err)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: priv}, roots,
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
}

// serve accepts until stopped; stop waits for every handler.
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

func startServer(t *testing.T, padding bool) *testServer {
	t.Helper()
	cert, roots, certPEM, keyPEM := certificate(t)
	s := &testServer{roots: roots, certPEM: certPEM, keyPEM: keyPEM, padding: padding}
	echo, stopEcho := serve(t, func(c net.Conn) { _, _ = io.Copy(c, c) })
	s.echo = echo
	var handlers sync.WaitGroup
	addr, stop := serve(t, func(c net.Conn) {
		tc := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{cert}, NextProtos: []string{"h2"}})
		if tc.Handshake() != nil {
			return
		}
		(&http2.Server{}).ServeConn(tc, &http2.ServeConnOpts{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handlers.Add(1)
			defer handlers.Done()
			s.handle(w, r)
		})})
	})
	s.addr = addr
	s.stop = func() { stop(); handlers.Wait(); stopEcho() }
	return s
}

func (s *testServer) complain(msg string) { s.problems.Store(msg) }

func (s *testServer) handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodConnect {
		s.complain("not CONNECT")
		return
	}
	if r.Header.Get("Proxy-Authorization") != "Basic "+base64.StdEncoding.EncodeToString([]byte(user+":"+pass)) {
		w.WriteHeader(http.StatusProxyAuthRequired)
		return
	}
	// The User-Agent must name the Chrome version the ClientHello imitates.
	if !strings.Contains(r.UserAgent(), " Chrome/"+utls.HelloChrome_Auto.Version+".0.0.0 ") {
		s.complain("User-Agent and ClientHello name different Chrome versions")
	}
	if p := r.Header.Get("Padding"); len(p) < 16 || len(p) > 32 {
		s.complain("request padding header length")
	}
	switch r.Host {
	case "refused.example.com:80":
		w.WriteHeader(http.StatusForbidden)
		return
	case "slow.example.com:80":
		<-r.Context().Done()
		return
	}
	up, err := net.Dial("tcp", r.Host)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	defer up.Close()
	if s.padding {
		w.Header().Set("Padding", strings.Repeat("~", 30))
	}
	w.WriteHeader(http.StatusOK)
	flush := w.(http.Flusher)
	flush.Flush()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer up.(*net.TCPConn).CloseWrite()
		if s.padding {
			for range 8 {
				var h [3]byte
				if _, err := io.ReadFull(r.Body, h[:]); err != nil {
					return
				}
				data := make([]byte, int(binary.BigEndian.Uint16(h[:2])))
				zeros := make([]byte, int(h[2]))
				if _, err := io.ReadFull(r.Body, data); err != nil {
					return
				}
				if _, err := io.ReadFull(r.Body, zeros); err != nil {
					return
				}
				if !bytes.Equal(zeros, make([]byte, len(zeros))) {
					s.complain("padding is not zeros")
				}
				s.padded.Add(1)
				_, _ = up.Write(data)
			}
		}
		_, _ = io.Copy(up, r.Body)
	}()
	buf := make([]byte, 40000)
	for i := 0; ; i++ {
		n, err := up.Read(buf)
		if n > 0 {
			out := buf[:n]
			if s.padding && i < 8 {
				pad := mrand.IntN(256)
				out = append([]byte{byte(n >> 8), byte(n), byte(pad)}, buf[:n]...)
				out = append(out, make([]byte, pad)...)
			}
			if _, werr := w.Write(out); werr != nil {
				break
			}
			flush.Flush()
		}
		if err != nil {
			break
		}
	}
	select {
	case <-done:
	case <-r.Context().Done():
		up.Close()
		<-done
	case <-time.After(time.Second):
	}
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

func newClient(t *testing.T, cfg Config, target string, roots *x509.CertPool) (*Client, *recorder) {
	t.Helper()
	r := &recorder{target: target}
	c, err := New(cfg, r.dial)
	require.NoError(t, err)
	c.roots = roots
	t.Cleanup(func() { c.Close() })
	return c, r
}

func ctxT(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// exchange sends messages one at a time, so both directions pass the eight
// padded frames and go on unpadded.
func exchange(ctx context.Context, c *Client, dest string, sizes ...int) error {
	conn, err := c.DialContext(ctx, "tcp", dest)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	for _, size := range sizes {
		msg := make([]byte, size)
		_, _ = rand.Read(msg)
		werr := make(chan error, 1)
		go func() { _, err := conn.Write(msg); werr <- err }()
		got := make([]byte, size)
		if _, err := io.ReadFull(conn, got); err != nil {
			return err
		}
		if err := <-werr; err != nil {
			return err
		}
		if !bytes.Equal(got, msg) {
			return errors.New("echo differs")
		}
	}
	return nil
}

var sizes = []int{1, 2, 300, 17000, 65535, 70000, 5, 6, 7, 8, 9, 10, 1 << 20, 3}

func TestEcho(t *testing.T) {
	for _, padding := range []bool{true, false} {
		s := startServer(t, padding)
		c, r := newClient(t, validConfig(), s.addr, s.roots)
		assert.NoError(t, exchange(ctxT(t), c, s.echo, sizes...), "padding %v", padding)
		assert.Nil(t, s.problems.Load())
		if padding {
			assert.EqualValues(t, 8, s.padded.Load())
		}
		require.NoError(t, c.Close())
		assert.EqualValues(t, 0, r.open.Load(), "sockets left open")
		s.stop()
	}
}

func TestStreamsShareOneConnection(t *testing.T) {
	s := startServer(t, true)
	c, r := newClient(t, validConfig(), s.addr, s.roots)
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			assert.NoError(t, exchange(ctxT(t), c, s.echo, 4000, 100))
		}()
	}
	wg.Wait()
	assert.EqualValues(t, 1, r.dials.Load())
}

func TestReconnectsAfterTheServerDrops(t *testing.T) {
	s := startServer(t, true)
	c, r := newClient(t, validConfig(), s.addr, s.roots)
	require.NoError(t, exchange(ctxT(t), c, s.echo, 10))
	s.stop()
	next := startServer(t, true)
	r.target, c.roots = next.addr, next.roots
	require.Eventually(t, func() bool { return exchange(ctxT(t), c, next.echo, 10) == nil }, 5*time.Second, 50*time.Millisecond)
}

func TestWrongCredentialCarriesNothing(t *testing.T) {
	s := startServer(t, true)
	cfg := validConfig()
	cfg.Password = "wrong-password"
	c, _ := newClient(t, cfg, s.addr, s.roots)
	err := exchange(ctxT(t), c, s.echo, 10)
	assert.ErrorIs(t, err, ErrAuth)
	for _, secret := range []string{"wrong-password", user, "naive.invalid", "127.0.0.1"} {
		assert.NotContains(t, err.Error(), secret)
	}
	assert.EqualValues(t, 0, s.padded.Load())

	c2, r := newClient(t, validConfig(), s.addr, s.roots)
	assert.ErrorIs(t, exchange(ctxT(t), c2, "refused.example.com:80", 1), ErrRefused)
	assert.NoError(t, exchange(ctxT(t), c2, s.echo, 10), "a refusal must not spoil the connection")
	assert.EqualValues(t, 1, r.dials.Load())

	c3, r3 := newClient(t, validConfig(), s.addr, x509.NewCertPool())
	assert.ErrorIs(t, exchange(ctxT(t), c3, s.echo, 10), ErrHandshake, "untrusted certificate")
	assert.EqualValues(t, 0, r3.open.Load())
}

func TestSilentServerFailsInTime(t *testing.T) {
	silent, _ := serve(t, func(c net.Conn) { _, _ = io.Copy(io.Discard, c) })
	s := startServer(t, true)
	for name, tc := range map[string]struct {
		target, dest string
		want         error
	}{
		"silent before TLS": {silent, "192.0.2.10:80", ErrHandshake},
		"silent on CONNECT": {s.addr, "slow.example.com:80", ErrRefused},
	} {
		c, _ := newClient(t, validConfig(), tc.target, s.roots)
		c.timeout = 300 * time.Millisecond
		start := time.Now()
		_, err := c.DialContext(context.Background(), "tcp", tc.dest)
		assert.ErrorIs(t, err, tc.want, name)
		assert.ErrorIs(t, err, context.DeadlineExceeded, name)
		assert.Less(t, time.Since(start), 3*time.Second, name)
	}
}

func TestCloseInterruptsDialAndRead(t *testing.T) {
	silent, _ := serve(t, func(c net.Conn) { _, _ = io.Copy(io.Discard, c) })
	c, r := newClient(t, validConfig(), silent, nil)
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

	s := startServer(t, true)
	c2, _ := newClient(t, validConfig(), s.addr, s.roots)
	conn, err := c2.DialContext(ctxT(t), "tcp", s.echo)
	require.NoError(t, err)
	go func() { time.Sleep(100 * time.Millisecond); c2.Close() }()
	_, err = conn.Read(make([]byte, 1))
	assert.Error(t, err)
}

func TestStopStartAndNoLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	s := startServer(t, true)
	for range 3 {
		c, r := newClient(t, validConfig(), s.addr, s.roots)
		conn, err := c.DialContext(ctxT(t), "tcp", s.echo) // left open: Close must end it
		require.NoError(t, err)
		require.NoError(t, exchange(ctxT(t), c, s.echo, 1000))
		require.NoError(t, c.Close())
		require.NoError(t, c.Close())
		assert.EqualValues(t, 0, r.open.Load())
		_, err = c.DialContext(ctxT(t), "tcp", s.echo)
		assert.ErrorIs(t, err, ErrClosed)
		conn.Close()
	}
	s.stop()
	for deadline := time.Now().Add(5 * time.Second); runtime.NumGoroutine() > before && time.Now().Before(deadline); {
		time.Sleep(20 * time.Millisecond)
	}
	if !assert.LessOrEqual(t, runtime.NumGoroutine(), before) {
		buf := make([]byte, 1<<16)
		t.Log(string(buf[:runtime.Stack(buf, true)]))
	}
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
	for _, bad := range []string{"secret-user-text", "a b:80", "a/b:80", "example.com:0"} {
		_, err = c.DialContext(ctxT(t), "tcp", bad)
		assert.ErrorIs(t, err, ErrAddress, bad)
		assert.NotContains(t, err.Error(), "secret")
	}
	_, err = c.DialContext(ctxT(t), "udp", "example.com:53")
	assert.ErrorIs(t, err, ErrNoUDP)
	_, err = c.DialContext(ctxT(t), "unix", "example.com:53")
	assert.ErrorIs(t, err, ErrNetwork)
	_, err = c.ListenPacket(ctxT(t))
	assert.ErrorIs(t, err, ErrNoUDP)
}

// TestReferenceServer runs against the naive fork of Caddy's forwardproxy,
// built from public source. Set CASPIAN_NAIVE_CADDY to the binary.
func TestReferenceServer(t *testing.T) {
	binary := os.Getenv("CASPIAN_NAIVE_CADDY")
	if binary == "" {
		t.Skip("CASPIAN_NAIVE_CADDY is not set")
	}
	_, roots, certPEM, keyPEM := certificate(t)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "cert.pem"), certPEM, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "key.pem"), keyPEM, 0o600))
	free, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := free.Addr().String()
	_, port, _ := net.SplitHostPort(addr)
	free.Close()
	config := "{\n  admin off\n  auto_https off\n  skip_install_trust\n  order forward_proxy first\n}\n" +
		":" + port + ", naive.invalid:" + port + " {\n  bind 127.0.0.1\n  tls " + filepath.Join(dir, "cert.pem") + " " + filepath.Join(dir, "key.pem") +
		"\n  forward_proxy {\n    basic_auth " + user + " " + pass + "\n    hide_ip\n    hide_via\n    probe_resistance\n    acl {\n      allow all\n    }\n  }\n  respond \"cover\" 404\n}\n"
	file := filepath.Join(dir, "Caddyfile")
	require.NoError(t, os.WriteFile(file, []byte(config), 0o600))
	cmd := exec.Command(binary, "run", "--config", file, "--adapter", "caddyfile")
	cmd.Env = append(os.Environ(), "HOME="+dir, "XDG_DATA_HOME="+dir, "XDG_CONFIG_HOME="+dir)
	var log bytes.Buffer
	cmd.Stderr, cmd.Stdout = &log, &log
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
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
	}, 10*time.Second, 50*time.Millisecond)

	echo, _ := serve(t, func(c net.Conn) { _, _ = io.Copy(c, c) })
	c, r := newClient(t, validConfig(), addr, roots)
	assert.NoError(t, exchange(ctxT(t), c, echo, sizes...))
	assert.NoError(t, exchange(ctxT(t), c, echo, sizes...), "second stream on the same connection")
	assert.EqualValues(t, 1, r.dials.Load())

	bad := validConfig()
	bad.Password = "wrong-password"
	c2, _ := newClient(t, bad, addr, roots)
	assert.ErrorIs(t, exchange(ctxT(t), c2, echo, 10), ErrRefused, "probe resistance hides the 407")
}
