// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package dnstunnel

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/net2share/vaydns/noise"
	"github.com/stretchr/testify/require"

	"caspianbyoc.org/caspian/internal/outbound/dnstunnel/dnstunneltest"
)

func directDial(ctx context.Context, network, address string) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, network, address)
}

var serverOnce sync.Map

// buildDir holds the servers built for this run.
var buildDir string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "caspian-dnsrig")
	if err != nil {
		panic(err)
	}
	buildDir = dir
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// buildServer builds a public server once per run.
func buildServer(t *testing.T, kind string) string {
	t.Helper()
	v, _ := serverOnce.LoadOrStore(kind, sync.OnceValues(func() (string, error) {
		dir := filepath.Join(buildDir, kind)
		if err := os.Mkdir(dir, 0o700); err != nil {
			return "", err
		}
		return dnstunneltest.Build(dir, kind)
	}))
	path, err := v.(func() (string, error))()
	require.NoError(t, err, "building the %s server", kind)
	return path
}

func freeUDPAddr(t *testing.T) string {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	defer pc.Close()
	return pc.LocalAddr().String()
}

// startTunnelServer runs the real server and returns its DNS address and key.
func startTunnelServer(t *testing.T, kind, upstream string) (addr, pubkey string) {
	t.Helper()
	bin := buildServer(t, kind)
	priv, err := noise.GeneratePrivkey()
	require.NoError(t, err)
	pub := noise.PubkeyFromPrivkey(priv)
	addr = freeUDPAddr(t)
	var cmd *exec.Cmd
	if kind == "dnstt" {
		cmd = exec.Command(bin, "-udp", addr, "-privkey", hex.EncodeToString(priv), "t.example.com", upstream)
	} else {
		cmd = exec.Command(bin, "-udp", addr, "-privkey", hex.EncodeToString(priv), "-domain", "t.example.com", "-upstream", upstream)
	}
	require.NoError(t, cmd.Start())
	t.Cleanup(func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() })
	return addr, hex.EncodeToString(pub)
}

func startEcho(t *testing.T) string {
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
			go func() { defer c.Close(); _, _ = io.Copy(c, c) }()
		}
	}()
	return l.Addr().String()
}

// farEnd is a SOCKS5 server standing where the tunnel server forwards to. It
// knows one name, "echo.invalid:7", so a client that resolved names itself
// could not reach anything.
type farEnd struct {
	addr     string
	conns    atomic.Int32
	connects atomic.Int32
}

func startFarEnd(t *testing.T, echo, user, pass string) *farEnd {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { l.Close() })
	f := &farEnd{addr: l.Addr().String()}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			f.conns.Add(1)
			go f.serve(c, echo, user, pass)
		}
	}()
	return f
}

func (f *farEnd) serve(c net.Conn, echo, user, pass string) {
	defer c.Close()
	read := func(n int) []byte {
		b := make([]byte, n)
		if _, err := io.ReadFull(c, b); err != nil {
			return nil
		}
		return b
	}
	h := read(2)
	if h == nil || h[0] != 5 {
		return
	}
	methods := read(int(h[1]))
	want := byte(0)
	if user != "" {
		want = 2
	}
	if !strings.Contains(string(methods), string([]byte{want})) {
		_, _ = c.Write([]byte{5, 0xff})
		return
	}
	_, _ = c.Write([]byte{5, want})
	if want == 2 {
		a := read(2)
		if a == nil {
			return
		}
		u := read(int(a[1]))
		pl := read(1)
		if pl == nil {
			return
		}
		p := read(int(pl[0]))
		if string(u) != user || string(p) != pass {
			_, _ = c.Write([]byte{1, 1})
			return
		}
		_, _ = c.Write([]byte{1, 0})
	}
	r := read(4)
	if r == nil || r[3] != 3 {
		return
	}
	n := read(1)
	if n == nil {
		return
	}
	host := read(int(n[0]))
	port := read(2)
	if string(host) != "echo.invalid" || binary.BigEndian.Uint16(port) != 7 {
		_, _ = c.Write([]byte{5, 4, 0, 1, 0, 0, 0, 0, 0, 0})
		return
	}
	d, err := net.Dial("tcp", echo)
	if err != nil {
		return
	}
	defer d.Close()
	f.connects.Add(1)
	_, _ = c.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
	go func() { _, _ = io.Copy(d, c); d.Close() }()
	_, _ = io.Copy(c, d)
}

// recursive forwards one query to the tunnel server, as a resolver would.
func recursive(server string, q []byte) []byte {
	c, err := net.Dial("udp", server)
	if err != nil {
		return nil
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.Write(q); err != nil {
		return nil
	}
	buf := make([]byte, 4096)
	n, err := c.Read(buf)
	if err != nil {
		return nil
	}
	return buf[:n]
}

// startResolver serves UDP, DoT or DoH in front of server. It returns the
// config Resolver string, which names a host that does not resolve, the real
// loopback address behind it, and the CA to trust.
func startResolver(t *testing.T, transport, server string) (configured, real string, pool *x509.CertPool) {
	t.Helper()
	switch transport {
	case TransportUDP:
		pc, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		t.Cleanup(func() { pc.Close() })
		go func() {
			for {
				buf := make([]byte, 4096)
				n, from, err := pc.ReadFrom(buf)
				if err != nil {
					return
				}
				go func() {
					if r := recursive(server, buf[:n]); r != nil {
						_, _ = pc.WriteTo(r, from)
					}
				}()
			}
		}()
		return "resolver.invalid:53", pc.LocalAddr().String(), nil
	default:
		h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q, _ := io.ReadAll(r.Body)
			resp := recursive(server, q)
			if r.ProtoMajor != 2 || resp == nil {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			w.Header().Set("Content-Type", "application/dns-message")
			_, _ = w.Write(resp)
		})
		s := httptest.NewUnstartedServer(h)
		s.EnableHTTP2 = true
		s.StartTLS()
		t.Cleanup(s.Close)
		pool = x509.NewCertPool()
		pool.AddCert(s.Certificate())
		if transport == TransportDoH {
			return "https://example.com/dns-query", s.Listener.Addr().String(), pool
		}
		l, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: s.TLS.Certificates})
		require.NoError(t, err)
		t.Cleanup(func() { l.Close() })
		go func() {
			for {
				c, err := l.Accept()
				if err != nil {
					return
				}
				go serveDoT(c, server)
			}
		}()
		return "example.com:853", l.Addr().String(), pool
	}
}

func serveDoT(c net.Conn, server string) {
	defer c.Close()
	var mu sync.Mutex
	for {
		var n uint16
		if binary.Read(c, binary.BigEndian, &n) != nil {
			return
		}
		q := make([]byte, n)
		if _, err := io.ReadFull(c, q); err != nil {
			return
		}
		go func() {
			if r := recursive(server, q); r != nil {
				mu.Lock()
				defer mu.Unlock()
				_, _ = c.Write(append(binary.BigEndian.AppendUint16(nil, uint16(len(r))), r...))
			}
		}()
	}
}

// mapDial is the only route to the rig: the configured resolver name does not
// resolve, so a socket opened any other way reaches nothing.
type mapDial struct {
	mu    sync.Mutex
	to    string
	calls []string
}

func (m *mapDial) dial(ctx context.Context, network, address string) (net.Conn, error) {
	m.mu.Lock()
	m.calls = append(m.calls, network+" "+address)
	m.mu.Unlock()
	return directDial(ctx, network, m.to)
}

func (m *mapDial) seen() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.calls...)
}
