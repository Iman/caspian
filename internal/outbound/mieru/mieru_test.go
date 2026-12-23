// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package mieru

import (
	"context"
	"io"
	"net"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"caspianbyoc.org/caspian/internal/outbound/mieru/mierutest"
)

const (
	testUser = "synthetic-user"
	testPass = "synthetic-password"
)

func good() Config {
	return Config{Server: fakeHost, Ports: []PortBinding{{Port: 2012, Transport: "TCP"}}, Username: testUser, Password: testPass}
}

func TestValidate(t *testing.T) {
	require.NoError(t, good().Validate())
	ok := good()
	ok.Ports = []PortBinding{{Port: 2000, EndPort: 2010, Transport: "udp"}, {Port: 443, Transport: "TCP"}}
	ok.MTU = 1400
	ok.Multiplexing = "MULTIPLEXING_HIGH"
	require.NoError(t, ok.Validate())

	for name, change := range map[string]func(*Config){
		"no server":     func(c *Config) { c.Server = "" },
		"server spaces": func(c *Config) { c.Server = "a b" },
		"no ports":      func(c *Config) { c.Ports = nil },
		"port zero":     func(c *Config) { c.Ports = []PortBinding{{Port: 0, Transport: "TCP"}} },
		"port high":     func(c *Config) { c.Ports = []PortBinding{{Port: 65536, Transport: "TCP"}} },
		"range reversed": func(c *Config) {
			c.Ports = []PortBinding{{Port: 20, EndPort: 10, Transport: "TCP"}}
		},
		"bad transport":    func(c *Config) { c.Ports[0].Transport = "QUIC" },
		"no user":          func(c *Config) { c.Username = "" },
		"long user":        func(c *Config) { c.Username = strings.Repeat("a", 65) },
		"no password":      func(c *Config) { c.Password = "" },
		"long password":    func(c *Config) { c.Password = strings.Repeat("a", 65) },
		"mtu low":          func(c *Config) { c.MTU = 1000 },
		"mtu high":         func(c *Config) { c.MTU = 9000 },
		"bad multiplexing": func(c *Config) { c.Multiplexing = "LOTS" },
	} {
		t.Run(name, func(t *testing.T) {
			c := good()
			c.Ports = append([]PortBinding(nil), c.Ports...)
			change(&c)
			err := c.Validate()
			require.Error(t, err)
			assert.NotContains(t, err.Error(), testPass)
			assert.NotContains(t, err.Error(), testUser)
			assert.NotContains(t, err.Error(), fakeHost)
			assert.NotContains(t, err.Error(), "LOTS")
			_, nerr := New(c, (&redirect{}).dial)
			require.Error(t, nerr)
		})
	}
	_, err := New(good(), nil)
	require.Error(t, err)
}

func freePort(t *testing.T, transport string) int {
	t.Helper()
	if transport == "UDP" {
		pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
		require.NoError(t, err)
		defer pc.Close()
		return pc.LocalAddr().(*net.UDPAddr).Port
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// startServer runs mieru's own server.
func startServer(t *testing.T, transport string) (port int, stop func()) {
	t.Helper()
	port = freePort(t, transport)
	stopServer, err := mierutest.Start(port, transport, testUser, testPass, nil)
	require.NoError(t, err)
	done := false
	stop = func() {
		if !done {
			done = true
			stopServer()
		}
	}
	t.Cleanup(stop)
	return port, stop
}

func config(port int, transport string) Config {
	c := good()
	c.Ports = []PortBinding{{Port: port, Transport: transport}}
	return c
}

func newClient(t *testing.T, c Config, r *redirect) *Client {
	t.Helper()
	cl, err := New(c, r.dial)
	require.NoError(t, err)
	t.Cleanup(func() { _ = cl.Close() })
	return cl
}

func transports(t *testing.T, f func(t *testing.T, transport string)) {
	for _, tr := range []string{"TCP", "UDP"} {
		t.Run(tr, func(t *testing.T) { f(t, tr) })
	}
}

func TestCarriesTCPAndUDPThroughDialFunc(t *testing.T) {
	transports(t, func(t *testing.T, tr string) {
		port, _ := startServer(t, tr)
		r := &redirect{}
		c := newClient(t, config(port, tr), r)
		require.NoError(t, carryTCP(t, c, tcpEcho(t)))
		require.NoError(t, carryUDP(t, c, udpEcho(t)))
		carryUDPByName(t, c, udpEcho(t).Port)
		deadlinesAreTimeouts(t, c, tcpEcho(t))
		calls, open := r.counts()
		assert.Positive(t, calls)
		assert.Positive(t, open)
		require.NoError(t, c.Close())
		_, open = r.counts()
		assert.Zero(t, open, "sockets left open")
	})
}

func TestServerSpeaksFirst(t *testing.T) {
	port, _ := startServer(t, "TCP")
	c := newClient(t, config(port, "TCP"), &redirect{})
	conn, err := c.DialContext(ctxFor(t, 5*time.Second), "tcp", greeter(t))
	require.NoError(t, err)
	defer conn.Close()
	require.NoError(t, conn.SetDeadline(time.Now().Add(5*time.Second)))
	got := make([]byte, 5)
	_, err = io.ReadFull(conn, got)
	require.NoError(t, err)
	assert.Equal(t, "hello", string(got))
}

func TestWrongCredentialCarriesNothing(t *testing.T) {
	transports(t, func(t *testing.T, tr string) {
		port, _ := startServer(t, tr)
		for _, change := range []func(*Config){
			func(c *Config) { c.Password = "not-the-password" },
			func(c *Config) { c.Username = "not-the-user" },
		} {
			cfg := config(port, tr)
			change(&cfg)
			c := newClient(t, cfg, &redirect{})
			conn, err := c.DialContext(ctxFor(t, 2*time.Second), "tcp", tcpEcho(t))
			if err == nil {
				_ = conn.Close()
			}
			require.Error(t, err)
			assert.NotContains(t, err.Error(), cfg.Password)
			assert.NotContains(t, err.Error(), fakeHost)
			assert.NotContains(t, err.Error(), "127.0.0.1")
		}
	})
}

func TestSilentServerFailsWithinBound(t *testing.T) {
	transports(t, func(t *testing.T, tr string) {
		var port int
		if tr == "TCP" {
			l, err := net.Listen("tcp4", "127.0.0.1:0")
			require.NoError(t, err)
			defer l.Close()
			port = l.Addr().(*net.TCPAddr).Port
		} else {
			pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
			require.NoError(t, err)
			defer pc.Close()
			port = pc.LocalAddr().(*net.UDPAddr).Port
		}
		r := &redirect{}
		c := newClient(t, config(port, tr), r)
		start := time.Now()
		_, err := c.DialContext(ctxFor(t, time.Second), "tcp", "192.0.2.10:80")
		require.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Less(t, time.Since(start), 4*time.Second)
		require.NoError(t, c.Close())
		_, open := r.counts()
		assert.Zero(t, open)
	})
}

func TestCloseLeavesNothingAndStartsAgain(t *testing.T) {
	transports(t, func(t *testing.T, tr string) {
		echo, udp := tcpEcho(t), udpEcho(t)
		round := func() {
			port, stop := startServer(t, tr)
			r := &redirect{}
			c := newClient(t, config(port, tr), r)
			require.NoError(t, carryTCP(t, c, echo))
			require.NoError(t, carryUDP(t, c, udp))
			// Left open on purpose: Close must end them.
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
			stop()
		}
		round() // lets the library start its process-wide goroutines
		time.Sleep(300 * time.Millisecond)
		baseline := runtime.NumGoroutine()
		round() // stop then start carries again
		settle(t, baseline)
	})
}

func TestRefusesOtherNetworksAndBadAddresses(t *testing.T) {
	c := newClient(t, good(), &redirect{})
	for _, tc := range [][2]string{{"udp", "192.0.2.1:53"}, {"tcp", "no-port"}, {"tcp", "192.0.2.1:0"}, {"tcp", "192.0.2.1:" + strconv.Itoa(70000)}} {
		_, err := c.DialContext(ctxFor(t, time.Second), tc[0], tc[1])
		require.Error(t, err)
		assert.NotContains(t, err.Error(), tc[1])
	}
}
