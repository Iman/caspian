// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package hysteria1

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/sagernet/sing-quic/hysteria"
	"github.com/sagernet/sing/common/buf"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	aTLS "github.com/sagernet/sing/common/tls"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testAuth = "synthetic-auth"
	testObfs = "synthetic-obfs"
)

// reference is sing-quic's own Hysteria 1 server.

type serverTLS struct{ cfg *tls.Config }

func (s serverTLS) ServerName() string                 { return s.cfg.ServerName }
func (s serverTLS) SetServerName(n string)             { s.cfg.ServerName = n }
func (s serverTLS) NextProtos() []string               { return s.cfg.NextProtos }
func (s serverTLS) SetNextProtos(p []string)           { s.cfg.NextProtos = p }
func (s serverTLS) HandshakeTimeout() time.Duration    { return 0 }
func (s serverTLS) SetHandshakeTimeout(time.Duration)  {}
func (s serverTLS) STDConfig() (*tls.Config, error)    { return s.cfg, nil }
func (s serverTLS) Client(net.Conn) (aTLS.Conn, error) { return nil, net.ErrClosed }
func (s serverTLS) Server(net.Conn) (aTLS.Conn, error) { return nil, net.ErrClosed }
func (s serverTLS) Clone() aTLS.Config                 { return serverTLS{s.cfg.Clone()} }
func (s serverTLS) Start() error                       { return nil }
func (s serverTLS) Close() error                       { return nil }

type relay struct{}

func (relay) NewConnectionEx(ctx context.Context, conn net.Conn, _ M.Socksaddr, dst M.Socksaddr, _ N.CloseHandlerFunc) {
	defer conn.Close()
	up, err := net.Dial("tcp", dst.String())
	if err != nil {
		_ = N.ReportHandshakeFailure(conn, err)
		return
	}
	defer up.Close()
	if N.ReportHandshakeSuccess(conn) != nil {
		return
	}
	go func() {
		_, _ = io.Copy(up, conn)
		_ = up.Close()
	}()
	_, _ = io.Copy(conn, up)
}

// A server that rejects private addresses, a usual rule, also rejects a session
// opened to 0.0.0.0, whatever its datagrams name.
func (relay) NewPacketConnectionEx(ctx context.Context, conn N.PacketConn, _ M.Socksaddr, dst M.Socksaddr, _ N.CloseHandlerFunc) {
	defer conn.Close()
	if dst.Port == 0 || dst.Addr.IsUnspecified() {
		return
	}
	sock, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return
	}
	defer sock.Close()
	go func() {
		b := make([]byte, 65535)
		for {
			n, from, err := sock.ReadFromUDP(b)
			if err != nil {
				return
			}
			if conn.WritePacket(buf.As(append([]byte(nil), b[:n]...)).ToOwned(), M.SocksaddrFromNet(from).Unwrap()) != nil {
				return
			}
		}
	}()
	for {
		p := buf.NewSize(65535)
		to, err := conn.ReadPacket(p)
		if err != nil {
			p.Release()
			return
		}
		if addr, err := net.ResolveUDPAddr("udp4", to.String()); err == nil {
			_, _ = sock.WriteToUDP(p.Bytes(), addr)
		}
		p.Release()
	}
}

type serverOptions struct {
	obfs, alpn  string
	udpDisabled bool
}

// startServer is swapped by TestAgainstHysteriaServer.
var startServer = libraryServer

func libraryServer(t *testing.T, pki testPKI, o serverOptions) (int, func()) {
	t.Helper()
	if o.alpn == "" {
		o.alpn = "hysteria"
	}
	ctx, cancel := context.WithCancel(context.Background())
	s, err := hysteria.NewService[int](hysteria.ServiceOptions{
		Context: ctx, Logger: logger.NOP(), SendBPS: 12_500_000, ReceiveBPS: 12_500_000,
		XPlusPassword: o.obfs, UDPDisabled: o.udpDisabled, UDPTimeout: time.Minute, Handler: relay{},
		TLSConfig: serverTLS{&tls.Config{Certificates: []tls.Certificate{pki.cert}, NextProtos: []string{o.alpn}, MinVersion: tls.VersionTLS13}},
	})
	require.NoError(t, err)
	s.UpdateUsers([]int{1}, []string{testAuth})
	sock, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	require.NoError(t, s.Start(sock))
	done := false
	stop := func() {
		if !done {
			done = true
			cancel()
			_ = s.Close()
			_ = sock.Close()
		}
	}
	t.Cleanup(stop)
	return sock.LocalAddr().(*net.UDPAddr).Port, stop
}

func config(port int, pki testPKI) Config {
	return Config{Server: fakeHost, Port: port, Auth: testAuth, SNI: certName, CA: pki.caPEM, UpMbps: 100, DownMbps: 100}
}

func newClient(t *testing.T, c Config, r *redirect) *Client {
	t.Helper()
	cl, err := New(c, r.dial)
	require.NoError(t, err)
	t.Cleanup(func() { _ = cl.Close() })
	return cl
}

func TestValidate(t *testing.T) {
	pki := newPKI(t)
	require.NoError(t, config(443, pki).Validate())
	full := config(443, pki)
	full.Ports, full.Port, full.HopInterval = "443,20000-20010", 0, 10*time.Second
	full.Obfs, full.ALPN, full.Protocol, full.CA = testObfs, "h3", "udp", nil
	full.RecvWindowConn, full.RecvWindow, full.Auth = 1<<20, 1<<22, ""
	require.NoError(t, full.Validate())

	for name, change := range map[string]func(*Config){
		"no server":     func(c *Config) { c.Server = "" },
		"server slash":  func(c *Config) { c.Server = "a/b" },
		"no port":       func(c *Config) { c.Port = 0 },
		"port high":     func(c *Config) { c.Port = 70000 },
		"ports text":    func(c *Config) { c.Ports = "secretword" },
		"ports reverse": func(c *Config) { c.Ports = "20-10" },
		"ports zero":    func(c *Config) { c.Ports = "0-10" },
		"hop too short": func(c *Config) { c.Ports, c.HopInterval = "20-30", time.Second },
		"no up":         func(c *Config) { c.UpMbps = 0 },
		"no down":       func(c *Config) { c.DownMbps = 0 },
		"negative up":   func(c *Config) { c.UpMbps = -1 },
		"faketcp":       func(c *Config) { c.Protocol = "faketcp" },
		"wechat":        func(c *Config) { c.Protocol = "wechat-video" },
		"bad CA":        func(c *Config) { c.CA = []byte("secretword") },
		"long auth":     func(c *Config) { c.Auth = string(make([]byte, 70000)) },
		"tiny window":   func(c *Config) { c.RecvWindow = 1 },
	} {
		t.Run(name, func(t *testing.T) {
			c := config(443, pki)
			change(&c)
			err := c.Validate()
			require.Error(t, err)
			for _, secret := range []string{testAuth, fakeHost, "secretword", "a/b"} {
				assert.NotContains(t, err.Error(), secret)
			}
			_, nerr := New(c, (&redirect{}).dial)
			require.Error(t, nerr)
		})
	}
	_, err := New(config(443, pki), nil)
	require.Error(t, err)
}

func TestCarriesTCPAndUDPThroughDialFunc(t *testing.T) {
	for name, obfs := range map[string]string{"plain": "", "obfs": testObfs} {
		t.Run(name, func(t *testing.T) {
			pki := newPKI(t)
			port, _ := startServer(t, pki, serverOptions{obfs: obfs})
			r := &redirect{}
			cfg := config(port, pki)
			cfg.Obfs = obfs
			c := newClient(t, cfg, r)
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
		})
	}
}

func TestLargeDatagramIsFragmented(t *testing.T) {
	pki := newPKI(t)
	port, _ := startServer(t, pki, serverOptions{})
	c := newClient(t, config(port, pki), &redirect{})
	pc, err := c.ListenPacket(ctxFor(t, 5*time.Second), "192.0.2.1:53")
	require.NoError(t, err)
	defer pc.Close()
	require.NoError(t, pc.SetDeadline(time.Now().Add(5*time.Second)))
	echo, got := udpEcho(t), make([]byte, 8192)
	// 1250 bytes is the first size that needs fragments from the official
	// server. The small one last shows the session still works.
	for _, size := range []int{1250, 4000, 100} {
		msg := make([]byte, size)
		msg[size-1] = 7
		_, err = pc.WriteTo(msg, echo)
		require.NoError(t, err)
		n, _, err := pc.ReadFrom(got)
		require.NoError(t, err)
		require.Equal(t, msg, got[:n])
	}
}

func TestServerSpeaksFirstAndRefusedDestination(t *testing.T) {
	pki := newPKI(t)
	port, _ := startServer(t, pki, serverOptions{})
	c := newClient(t, config(port, pki), &redirect{})
	conn, err := c.DialContext(ctxFor(t, 5*time.Second), "tcp", greeter(t))
	require.NoError(t, err)
	defer conn.Close()
	require.NoError(t, conn.SetDeadline(time.Now().Add(5*time.Second)))
	got := make([]byte, 5)
	_, err = io.ReadFull(conn, got)
	require.NoError(t, err)
	assert.Equal(t, "hello", string(got))

	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	closed := l.Addr().String()
	require.NoError(t, l.Close())
	refused, err := c.DialContext(ctxFor(t, 5*time.Second), "tcp", closed)
	require.NoError(t, err) // the reply is read with the first data
	defer refused.Close()
	require.NoError(t, refused.SetDeadline(time.Now().Add(5*time.Second)))
	_, err = refused.Read(got)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "127.0.0.1")
}

func refusedBy(t *testing.T, cfg Config) {
	t.Helper()
	r := &redirect{}
	c := newClient(t, cfg, r)
	err := carryTCP(t, c, tcpEcho(t))
	require.Error(t, err)
	for _, secret := range []string{testAuth, testObfs, "wrong-value", fakeHost, "127.0.0.1", certName} {
		assert.NotContains(t, err.Error(), secret)
	}
	require.Error(t, carryUDP(t, c, udpEcho(t)))
	require.NoError(t, c.Close())
	_, open := r.counts()
	assert.Zero(t, open)
}

func TestWrongCredentialAndCertificateCarryNothing(t *testing.T) {
	pki := newPKI(t)
	port, _ := startServer(t, pki, serverOptions{})
	obfsPort, _ := startServer(t, pki, serverOptions{obfs: testObfs})
	for name, cfg := range map[string]Config{
		"auth":         func() Config { c := config(port, pki); c.Auth = "wrong-value"; return c }(),
		"obfs":         func() Config { c := config(obfsPort, pki); c.Obfs = "wrong-value"; return c }(),
		"obfs missing": config(obfsPort, pki),
		"other CA":     config(port, newPKI(t)),
		"system roots": func() Config { c := config(port, pki); c.CA = nil; return c }(),
		"wrong name":   func() Config { c := config(port, pki); c.SNI = "other.invalid"; return c }(),
		"server name":  func() Config { c := config(port, pki); c.SNI = ""; return c }(),
		"alpn":         func() Config { c := config(port, pki); c.ALPN = "h3"; return c }(),
	} {
		t.Run(name, func(t *testing.T) { refusedBy(t, cfg) })
	}
}

func TestInsecureAndALPN(t *testing.T) {
	pki := newPKI(t)
	port, _ := startServer(t, pki, serverOptions{alpn: "h3"})
	cfg := config(port, pki)
	cfg.ALPN, cfg.CA, cfg.Insecure, cfg.SNI = "h3", nil, true, ""
	require.NoError(t, carryTCP(t, newClient(t, cfg, &redirect{}), tcpEcho(t)))
}

func TestUDPDisabledByServer(t *testing.T) {
	pki := newPKI(t)
	port, _ := startServer(t, pki, serverOptions{udpDisabled: true})
	c := newClient(t, config(port, pki), &redirect{})
	_, err := c.ListenPacket(ctxFor(t, 5*time.Second), "192.0.2.1:53")
	require.ErrorIs(t, err, ErrNoUDP)
	require.NoError(t, carryTCP(t, c, tcpEcho(t)))
}

func TestUDPNeedsADestination(t *testing.T) {
	c := newClient(t, config(443, newPKI(t)), &redirect{})
	for _, destination := range []string{"", "192.0.2.1", "192.0.2.1:0", ":53"} {
		_, err := c.ListenPacket(ctxFor(t, time.Second), destination)
		require.ErrorIs(t, err, errDestination, destination)
	}
}

func TestPortHopping(t *testing.T) {
	pki := newPKI(t)
	port, _ := startServer(t, pki, serverOptions{})
	cfg := config(0, pki)
	cfg.Ports = strconv.Itoa(port)
	r := &redirect{}
	c := newClient(t, cfg, r)
	require.NoError(t, carryTCP(t, c, tcpEcho(t)))
	require.NoError(t, c.Close())
	_, open := r.counts()
	assert.Zero(t, open)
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
		func() error { _, err := c.ListenPacket(ctxFor(t, time.Second), "192.0.2.1:53"); return err },
	} {
		start := time.Now()
		require.ErrorIs(t, f(), context.DeadlineExceeded)
		assert.Less(t, time.Since(start), 4*time.Second)
	}
	require.NoError(t, c.Close())
	_, open := r.counts()
	assert.Zero(t, open)
}

func TestCloseLeavesNothingAndStartsAgain(t *testing.T) {
	pki := newPKI(t)
	echo, udp := tcpEcho(t), udpEcho(t)
	round := func() {
		port, stop := startServer(t, pki, serverOptions{})
		r := &redirect{}
		c := newClient(t, config(port, pki), r)
		require.NoError(t, carryTCP(t, c, echo))
		require.NoError(t, carryUDP(t, c, udp))
		conn, err := c.DialContext(ctxFor(t, 5*time.Second), "tcp", echo)
		require.NoError(t, err)
		pc, err := c.ListenPacket(ctxFor(t, 5*time.Second), "192.0.2.1:53")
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
		_, err = c.ListenPacket(ctxFor(t, time.Second), "192.0.2.1:53")
		require.ErrorIs(t, err, net.ErrClosed)
		stop()
	}
	round()
	time.Sleep(300 * time.Millisecond)
	baseline := runtime.NumGoroutine()
	round()
	settle(t, baseline)
}

func TestRefusesOtherNetworksAndBadAddresses(t *testing.T) {
	c := newClient(t, config(443, newPKI(t)), &redirect{})
	for _, tc := range [][2]string{{"udp", "192.0.2.1:53"}, {"tcp", "no-port"}, {"tcp", "192.0.2.1:0"}, {"tcp", "192.0.2.1:70000"}} {
		_, err := c.DialContext(ctxFor(t, time.Second), tc[0], tc[1])
		require.Error(t, err)
		assert.NotContains(t, err.Error(), tc[1])
	}
}
