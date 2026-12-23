// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package juicity

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"io"
	"net"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"caspianbyoc.org/caspian/internal/outbound/juicity/juicitytest"
)

const (
	testUUID = "00000000-0000-4000-8000-000000000001"
	testPass = "synthetic-password"
)

var testUUIDBytes = []byte{0, 0, 0, 0, 0, 0, 0x40, 0, 0x80, 0, 0, 0, 0, 0, 0, 1}

// server is what a test client talks to: the stand-in below, or juicity-server.
type server struct {
	port  int
	stop  func()
	conns func() int // QUIC connections accepted, nil when not observable
}

type startFunc func(t *testing.T, pki testPKI) server

func config(port int, pki testPKI) Config {
	return Config{Server: fakeHost, Port: port, UUID: testUUID, Password: testPass, SNI: certName, PinnedCertChainSHA256: pinOf(pki.certPEM)}
}

// chainHash is juicity's hash of a certificate chain.
func pinOf(chainPEM []byte) string {
	var h []byte
	for {
		var block *pem.Block
		block, chainPEM = pem.Decode(chainPEM)
		if block == nil {
			return base64.URLEncoding.EncodeToString(h)
		}
		sum := sha256.Sum256(block.Bytes)
		if h == nil {
			h = sum[:]
		} else {
			next := sha256.Sum256(append(h, sum[:]...))
			h = next[:]
		}
	}
}

func newClient(t *testing.T, c Config, r *redirect) *Client {
	t.Helper()
	cl, err := New(c, r.dial)
	require.NoError(t, err)
	t.Cleanup(func() { _ = cl.Close() })
	return cl
}

// standIn is a small server for the juicity wire format, written for tests.
// TestAgainstJuicityServer checks the same client against the real one.
func standIn(t *testing.T, pki testPKI) server {
	t.Helper()
	srv, err := juicitytest.Start(juicitytest.Options{Cert: pki.cert, UUID: testUUIDBytes, Password: testPass})
	require.NoError(t, err)
	t.Cleanup(srv.Stop)
	return server{port: srv.Port, stop: srv.Stop, conns: srv.Conns}
}

func TestValidate(t *testing.T) {
	pki := newPKI(t)
	require.NoError(t, config(443, pki).Validate())
	raw, err := base64.URLEncoding.DecodeString(pinOf(pki.certPEM))
	require.NoError(t, err)
	for _, pin := range []string{"", hex.EncodeToString(raw), base64.StdEncoding.EncodeToString(raw)} {
		c := config(443, pki)
		c.PinnedCertChainSHA256, c.CongestionControl, c.SNI = pin, "cubic", ""
		require.NoError(t, c.Validate())
	}
	for name, change := range map[string]func(*Config){
		"no server":      func(c *Config) { c.Server = "" },
		"server slash":   func(c *Config) { c.Server = "a/b" },
		"no port":        func(c *Config) { c.Port = 0 },
		"port high":      func(c *Config) { c.Port = 70000 },
		"no uuid":        func(c *Config) { c.UUID = "" },
		"bad uuid":       func(c *Config) { c.UUID = "secretword" },
		"short uuid":     func(c *Config) { c.UUID = testUUID[:35] },
		"no password":    func(c *Config) { c.Password = "" },
		"bad pin":        func(c *Config) { c.PinnedCertChainSHA256 = "secretword" },
		"short pin":      func(c *Config) { c.PinnedCertChainSHA256 = "abcd" },
		"bad congestion": func(c *Config) { c.CongestionControl = "secretword" },
	} {
		t.Run(name, func(t *testing.T) {
			c := config(443, pki)
			change(&c)
			err := c.Validate()
			require.Error(t, err)
			for _, secret := range []string{testPass, testUUID, fakeHost, "secretword", "a/b"} {
				assert.NotContains(t, err.Error(), secret)
			}
			_, nerr := New(c, (&redirect{}).dial)
			require.Error(t, nerr)
		})
	}
	_, err = New(config(443, pki), nil)
	require.Error(t, err)
}

func carriesTCPAndUDP(t *testing.T, start startFunc) {
	pki := newPKI(t)
	s := start(t, pki)
	r := &redirect{}
	c := newClient(t, config(s.port, pki), r)
	require.NoError(t, carryTCP(t, c, tcpEcho(t)))
	require.NoError(t, carryUDP(t, c, udpEcho(t)))
	carryUDPByName(t, c, udpEcho(t).Port)
	deadlinesAreTimeouts(t, c, tcpEcho(t))
	calls, open := r.counts()
	assert.Equal(t, 1, calls)
	assert.Equal(t, 1, open)
	require.NoError(t, c.Close())
	_, open = r.counts()
	assert.Zero(t, open, "sockets left open")
}

func serverSpeaksFirst(t *testing.T, start startFunc) {
	pki := newPKI(t)
	s := start(t, pki)
	c := newClient(t, config(s.port, pki), &redirect{})
	conn, err := c.DialContext(ctxFor(t, 5*time.Second), "tcp", greeter(t))
	require.NoError(t, err)
	defer conn.Close()
	require.NoError(t, conn.SetDeadline(time.Now().Add(5*time.Second)))
	got := make([]byte, 5)
	_, err = io.ReadFull(conn, got)
	require.NoError(t, err)
	assert.Equal(t, "hello", string(got))
}

func wrongCredentialCarriesNothing(t *testing.T, start startFunc) {
	pki := newPKI(t)
	s := start(t, pki)
	for name, change := range map[string]func(*Config){
		"password":     func(c *Config) { c.Password = "wrong-value" },
		"uuid":         func(c *Config) { c.UUID = "00000000-0000-4000-8000-000000000002" },
		"pin":          func(c *Config) { c.PinnedCertChainSHA256 = pinOf(newPKI(t).certPEM) },
		"system roots": func(c *Config) { c.PinnedCertChainSHA256 = "" },
	} {
		t.Run(name, func(t *testing.T) {
			cfg := config(s.port, pki)
			change(&cfg)
			r := &redirect{}
			c := newClient(t, cfg, r)
			err := carryTCP(t, c, tcpEcho(t))
			require.Error(t, err)
			for _, secret := range []string{testPass, "wrong-value", testUUID, fakeHost, "127.0.0.1", certName} {
				assert.NotContains(t, err.Error(), secret)
			}
			require.Error(t, carryUDP(t, c, udpEcho(t)))
			require.NoError(t, c.Close())
			_, open := r.counts()
			assert.Zero(t, open)
		})
	}
}

// Servers allow 100 streams per connection. A hotspot needs more.
func moreStreamsThanOneConnectionAllows(t *testing.T, start startFunc) {
	pki := newPKI(t)
	s := start(t, pki)
	r := &redirect{}
	c := newClient(t, config(s.port, pki), r)
	echo := tcpEcho(t)
	conns := make([]net.Conn, 0, 150)
	for range 150 {
		conn, err := c.DialContext(ctxFor(t, 10*time.Second), "tcp", echo)
		require.NoError(t, err)
		conns = append(conns, conn)
	}
	for _, conn := range conns {
		require.NoError(t, conn.SetDeadline(time.Now().Add(10*time.Second)))
		_, err := conn.Write([]byte("x"))
		require.NoError(t, err)
		_, err = io.ReadFull(conn, make([]byte, 1))
		require.NoError(t, err)
	}
	calls, _ := r.counts()
	assert.GreaterOrEqual(t, calls, 2)
}

func closeLeavesNothingAndStartsAgain(t *testing.T, start startFunc) {
	pki := newPKI(t)
	echo, udp := tcpEcho(t), udpEcho(t)
	round := func() {
		s := start(t, pki)
		r := &redirect{}
		c := newClient(t, config(s.port, pki), r)
		require.NoError(t, carryTCP(t, c, echo))
		require.NoError(t, carryUDP(t, c, udp))
		conn, err := c.DialContext(ctxFor(t, 5*time.Second), "tcp", echo)
		require.NoError(t, err)
		pc, err := c.ListenPacket(ctxFor(t, 5*time.Second))
		require.NoError(t, err)
		read := make(chan error, 2)
		go func() { _, err := conn.Read(make([]byte, 1)); read <- err }()
		go func() { _, _, err := pc.ReadFrom(make([]byte, 1)); read <- err }()
		require.NoError(t, c.Close())
		require.NoError(t, c.Close())
		for range 2 {
			select {
			case err := <-read:
				require.Error(t, err)
			case <-time.After(5 * time.Second):
				t.Fatal("Close did not end a pending read")
			}
		}
		_, open := r.counts()
		assert.Zero(t, open)
		_, err = c.DialContext(ctxFor(t, time.Second), "tcp", echo)
		require.ErrorIs(t, err, net.ErrClosed)
		_, err = c.ListenPacket(ctxFor(t, time.Second))
		require.ErrorIs(t, err, net.ErrClosed)
		s.stop()
	}
	round()
	time.Sleep(300 * time.Millisecond)
	baseline := runtime.NumGoroutine()
	round()
	settle(t, baseline)
}

func scenarios(t *testing.T, start startFunc) {
	for name, f := range map[string]func(*testing.T, startFunc){
		"carries TCP and UDP":   carriesTCPAndUDP,
		"server speaks first":   serverSpeaksFirst,
		"wrong credential":      wrongCredentialCarriesNothing,
		"many streams":          moreStreamsThanOneConnectionAllows,
		"close and start again": closeLeavesNothingAndStartsAgain,
	} {
		t.Run(name, func(t *testing.T) { f(t, start) })
	}
}

func TestClient(t *testing.T) { scenarios(t, standIn) }

func TestInsecure(t *testing.T) {
	pki := newPKI(t)
	s := standIn(t, pki)
	cfg := config(s.port, pki)
	cfg.PinnedCertChainSHA256, cfg.Insecure = "", true
	require.NoError(t, carryTCP(t, newClient(t, cfg, &redirect{}), tcpEcho(t)))
}

func TestReconnectsAfterTheConnectionIsLost(t *testing.T) {
	pki := newPKI(t)
	s := standIn(t, pki)
	r := &redirect{}
	c := newClient(t, config(s.port, pki), r)
	echo := tcpEcho(t)
	require.NoError(t, carryTCP(t, c, echo))
	c.mu.Lock()
	for _, l := range c.links {
		_ = l.conn.CloseWithError(0, "")
	}
	c.mu.Unlock()
	require.Eventually(t, func() bool { _, open := r.counts(); return open == 0 }, 5*time.Second, 20*time.Millisecond)
	require.NoError(t, carryTCP(t, c, echo))
}

func TestSilentServerFailsWithinBound(t *testing.T) {
	pki := newPKI(t)
	sock, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	defer sock.Close()
	r := &redirect{}
	c := newClient(t, config(sock.LocalAddr().(*net.UDPAddr).Port, pki), r)
	for _, f := range []func() error{
		func() error { _, err := c.DialContext(ctxFor(t, time.Second), "tcp", "192.0.2.10:80"); return err },
		func() error { _, err := c.ListenPacket(ctxFor(t, time.Second)); return err },
	} {
		start := time.Now()
		require.ErrorIs(t, f(), context.DeadlineExceeded)
		assert.Less(t, time.Since(start), 4*time.Second)
	}
	// Close interrupts a dial that has no deadline of its own.
	errc := make(chan error, 1)
	go func() { _, err := c.DialContext(context.Background(), "tcp", "192.0.2.10:80"); errc <- err }()
	time.Sleep(200 * time.Millisecond)
	require.NoError(t, c.Close())
	select {
	case err := <-errc:
		require.ErrorIs(t, err, net.ErrClosed)
	case <-time.After(3 * time.Second):
		t.Fatal("Close did not end a pending dial")
	}
	_, open := r.counts()
	assert.Zero(t, open)
}

func TestRefusesOtherNetworksAndBadAddresses(t *testing.T) {
	c := newClient(t, config(443, newPKI(t)), &redirect{})
	for _, tc := range [][2]string{{"udp", "192.0.2.1:53"}, {"tcp", "no-port"}, {"tcp", "192.0.2.1:0"}, {"tcp", "192.0.2.1:70000"}} {
		_, err := c.DialContext(ctxFor(t, time.Second), tc[0], tc[1])
		require.Error(t, err)
		assert.NotContains(t, err.Error(), tc[1])
	}
}
