// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tunnel

// ShadowTLS, NaiveProxy, mieru, Juicity, Hysteria 1, the DNS tunnel,
// ShadowsocksR and Tor through the real engine, on loopback. They are rows of
// the table in newmethods_test.go, so every test there runs them too. The
// servers are the public libraries' own where one exists as a library, the
// packages' own test servers otherwise, and the public dnstt server. Tor is the
// tor package's stand-in program: no real tor runs here.

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"caspianbyoc.org/caspian/internal/engine"
	"caspianbyoc.org/caspian/internal/link"
	"caspianbyoc.org/caspian/internal/methods"
	"caspianbyoc.org/caspian/internal/outbound/dnstunnel/dnstunneltest"
	"caspianbyoc.org/caspian/internal/outbound/juicity/juicitytest"
	"caspianbyoc.org/caspian/internal/outbound/mieru/mierutest"
	"caspianbyoc.org/caspian/internal/outbound/ssr/ssrtest"
	"caspianbyoc.org/caspian/internal/xcfg"

	mierupb "github.com/enfein/mieru/v3/pkg/appctl/appctlpb"
	"github.com/net2share/vaydns/noise"
	"github.com/sagernet/sing-quic/hysteria"
	"github.com/sagernet/sing-shadowsocks/shadowaead"
	shadowtls "github.com/sagernet/sing-shadowtls"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/net/http2"
	"google.golang.org/protobuf/proto"
)

const (
	credWave2 = "caspian-test-wave2-password"
	credSSKey = "caspian-test-inner-password"
)

// torStandIns puts copies of this test binary where the tor stand-ins are
// looked for, and returns what to remove afterwards. TestMain calls it.
func torStandIns() (func(), error) {
	dir, err := os.MkdirTemp("", "caspian-tor")
	if err != nil {
		return nil, err
	}
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	binary, err := os.ReadFile(self)
	if err != nil {
		return nil, err
	}
	for _, name := range []string{"tor", "lyrebird"} {
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		if err := os.WriteFile(filepath.Join(dir, name), binary, 0o755); err != nil {
			return nil, err
		}
		if name = strings.TrimSuffix(name, ".exe"); name == "tor" {
			methods.TorPath = filepath.Join(dir, exeName(name))
		} else {
			methods.TransportPath = filepath.Join(dir, exeName(name))
		}
	}
	methods.SetTorDataDir(filepath.Join(dir, "data"))
	torDataDirInTest = filepath.Join(dir, "data")
	return func() { _ = os.RemoveAll(dir) }, nil
}

var torDataDirInTest string

func exeName(n string) string {
	if runtime.GOOS == "windows" {
		return n + ".exe"
	}
	return n
}

// --- servers ---

// accept runs handle for every connection until the test ends.
func accept(t *testing.T, handle func(net.Conn)) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var conns []net.Conn
	t.Cleanup(func() {
		_ = l.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, c := range conns {
			_ = c.Close()
		}
	})
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			conns = append(conns, c)
			mu.Unlock()
			go func() {
				defer func() { _ = c.Close() }()
				handle(c)
			}()
		}
	}()
	return l.Addr().(*net.TCPAddr).Port
}

// toPorts sends whatever destination was asked for to the two loopback ports.
func toPorts(tcp, udp int) func(string, string) string {
	return func(network, _ string) string {
		if network == "udp" {
			return fmt.Sprintf("127.0.0.1:%d", udp)
		}
		return fmt.Sprintf("127.0.0.1:%d", tcp)
	}
}

func trust(t *testing.T, cert serverCert) {
	t.Helper()
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(strings.Join(cert.certPEM, "\n"))) {
		t.Fatal("the test certificate did not load")
	}
	methods.RootCAs = pool
}

type shadowHandler func(context.Context, net.Conn)

func (h shadowHandler) NewConnection(ctx context.Context, c net.Conn, _ M.Metadata) error {
	h(ctx, c)
	return nil
}
func (h shadowHandler) NewConnectionEx(ctx context.Context, c net.Conn, _, _ M.Socksaddr, _ N.CloseHandlerFunc) {
	defer func() { _ = c.Close() }()
	h(ctx, c)
}
func (shadowHandler) NewPacketConnection(context.Context, N.PacketConn, M.Metadata) error { return nil }
func (shadowHandler) NewError(context.Context, error)                                     {}

func startShadowTLSServer(t *testing.T, cert serverCert, tcp int) int {
	t.Helper()
	trust(t, cert)
	cover := testTLS(t, cert)
	front := accept(t, func(c net.Conn) { _, _ = io.Copy(io.Discard, tls.Server(c, cover)) })
	inner, err := shadowaead.NewService("aes-128-gcm", nil, credSSKey, 60,
		shadowHandler(func(_ context.Context, c net.Conn) { pipeTo(c, tcp) }))
	if err != nil {
		t.Fatal(err)
	}
	outer, err := shadowtls.NewService(shadowtls.ServiceConfig{
		Version: 3, Users: []shadowtls.User{{Name: "test", Password: credWave2}}, StrictMode: true,
		Handshake: shadowtls.HandshakeConfig{Server: M.ParseSocksaddr(fmt.Sprintf("127.0.0.1:%d", front)), Dialer: N.SystemDialer},
		Handler:   shadowHandler(func(ctx context.Context, c net.Conn) { _ = inner.NewConnection(ctx, c, M.Metadata{}) }),
		Logger:    logger.NOP(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return accept(t, func(c net.Conn) {
		_ = outer.NewConnection(context.Background(), c, M.Socksaddr{}, M.Socksaddr{}, nil)
	})
}

// startNaiveServer is HTTP/2 CONNECT with Basic authorisation and no padding
// reply, which is a server a naive client may talk to.
func startNaiveServer(t *testing.T, cert serverCert, tcp int) int {
	t.Helper()
	trust(t, cert)
	config := testTLS(t, cert, "h2")
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:"+credWave2))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect || r.Header.Get("Proxy-Authorization") != want {
			w.WriteHeader(http.StatusProxyAuthRequired)
			return
		}
		up, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", tcp))
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		defer func() { _ = up.Close() }()
		w.WriteHeader(http.StatusOK)
		flush := w.(http.Flusher)
		flush.Flush()
		go func() { _, _ = io.Copy(up, r.Body) }()
		b := make([]byte, 32<<10)
		for {
			n, err := up.Read(b)
			if n > 0 {
				if _, werr := w.Write(b[:n]); werr != nil {
					return
				}
				flush.Flush()
			}
			if err != nil {
				return
			}
		}
	})
	return accept(t, func(c net.Conn) {
		// The HTTP/2 server reads the TLS state before it reads a byte.
		secure := tls.Server(c, config)
		if secure.Handshake() != nil {
			return
		}
		(&http2.Server{}).ServeConn(secure, &http2.ServeConnOpts{Handler: handler})
	})
}

func startMieruServer(t *testing.T, tcp, udp int) int {
	t.Helper()
	port := freeLoopbackPort(t)
	stop, err := mierutest.Start(port, "TCP", "user", credWave2, toPorts(tcp, udp))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return port
}

func startJuicityServer(t *testing.T, cert serverCert, tcp, udp int) int {
	t.Helper()
	pair := testTLS(t, cert).Certificates[0]
	id, _ := hex.DecodeString(strings.ReplaceAll(credTUICUUID, "-", ""))
	s, err := juicitytest.Start(juicitytest.Options{Cert: pair, UUID: id, Password: credWave2, Redirect: toPorts(tcp, udp)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Stop)
	return s.Port
}

// publicOnly refuses a UDP session opened to no real destination, as a server
// with a rule against private addresses does.
type publicOnly struct{ forwarder }

func (p publicOnly) NewPacketConnectionEx(ctx context.Context, conn N.PacketConn, source, destination M.Socksaddr, done N.CloseHandlerFunc) {
	if destination.Port == 0 || destination.Addr.IsUnspecified() {
		_ = conn.Close()
		return
	}
	p.forwarder.NewPacketConnectionEx(ctx, conn, source, destination, done)
}

func startHysteria1Server(t *testing.T, cert serverCert, f forwarder) int {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	s, err := hysteria.NewService[int](hysteria.ServiceOptions{
		Context: ctx, Logger: logger.NOP(), SendBPS: 12_500_000, ReceiveBPS: 12_500_000,
		UDPTimeout: time.Minute, Handler: publicOnly{f}, TLSConfig: stdServerTLS{testTLS(t, cert, "hysteria")},
	})
	if err != nil {
		t.Fatal(err)
	}
	s.UpdateUsers([]int{0}, []string{credWave2})
	pc, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Start(pc); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cancel(); _ = s.Close(); _ = pc.Close() })
	return pc.LocalAddr().(*net.UDPAddr).Port
}

func startSSRServer(t *testing.T, tcp, udp int) int {
	t.Helper()
	var last error
	for range 20 { // the port has to be free for TCP and UDP
		port := freeLoopbackPort(t)
		stop, err := ssrtest.Start(fmt.Sprintf("127.0.0.1:%d", port), credWave2, toPorts(tcp, udp))
		if err == nil {
			t.Cleanup(stop)
			return port
		}
		last = err
	}
	t.Fatal(last)
	return 0
}

// socksServer is the far end behind the tunnel server: SOCKS5 CONNECT with no
// authentication, to one loopback port.
func socksServer(tcp int) func(net.Conn) {
	return func(c net.Conn) {
		read := func(n int) []byte {
			b := make([]byte, n)
			if _, err := io.ReadFull(c, b); err != nil {
				return nil
			}
			return b
		}
		hello := read(2)
		if hello == nil || read(int(hello[1])) == nil {
			return
		}
		_, _ = c.Write([]byte{5, 0})
		head := read(4)
		if head == nil {
			return
		}
		n := 4
		if head[3] == 3 {
			length := read(1)
			if length == nil {
				return
			}
			n = int(length[0])
		}
		if read(n+2) == nil {
			return
		}
		_, _ = c.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
		pipeTo(c, tcp)
	}
}

var (
	dnsttOnce sync.Once
	dnsttPath string
	dnsttErr  error
	dnsttDir  string
	dnsttKey  atomic.Value // the public key of the server started last
)

func startDNSTunnelServer(t *testing.T, tcp int) int {
	t.Helper()
	dnsttOnce.Do(func() {
		dnsttDir, dnsttErr = os.MkdirTemp("", "caspian-dnstt")
		if dnsttErr == nil {
			dnsttPath, dnsttErr = dnstunneltest.Build(dnsttDir, "dnstt")
		}
	})
	if dnsttErr != nil {
		t.Fatalf("building the dnstt server: %v", dnsttErr)
	}
	priv, err := noise.GeneratePrivkey()
	if err != nil {
		t.Fatal(err)
	}
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := pc.LocalAddr().(*net.UDPAddr).Port
	_ = pc.Close()
	far := accept(t, socksServer(tcp))
	cmd := exec.Command(dnsttPath, "-udp", fmt.Sprintf("127.0.0.1:%d", port), "-privkey", hex.EncodeToString(priv),
		"t.example.com", fmt.Sprintf("127.0.0.1:%d", far))
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() })
	dnsttKey.Store(hex.EncodeToString(noise.PubkeyFromPrivkey(priv)))
	// Wait for it to hold its port.
	for range 100 {
		probe, err := net.ListenPacket("udp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			return port
		}
		_ = probe.Close()
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the dnstt server did not start")
	return 0
}

// torBridges holds which fake bridges turn tor away.
var torBridges sync.Map

// startTorBridge is what the tor stand-in expects behind its bridge line: a
// line naming the destination, answered "OK". One that refuses answers nothing
// useful, so tor never finishes starting.
func startTorBridge(t *testing.T, tcp int) int {
	t.Helper()
	var port atomic.Int32
	p := accept(t, func(c net.Conn) {
		var line []byte
		b := make([]byte, 1)
		for {
			if _, err := io.ReadFull(c, b); err != nil {
				return
			}
			if b[0] == '\n' {
				break
			}
			line = append(line, b[0])
		}
		if _, refused := torBridges.Load(int(port.Load())); refused {
			_, _ = io.WriteString(c, "NO\n")
			return
		}
		_, _ = io.WriteString(c, "OK\n")
		if string(line) != "bootstrap" {
			pipeTo(c, tcp)
		}
	})
	port.Store(int32(p))
	return p
}

// --- the rows ---

func wave2Methods() []ownMethod {
	portOf := func(address string) int {
		_, p, _ := net.SplitHostPort(address)
		n, _ := strconv.Atoi(p)
		return n
	}
	hostOf := func(address string) string {
		h, _, _ := net.SplitHostPort(address)
		return h
	}
	pick := func(wrong bool) string {
		if wrong {
			return wrongCredential
		}
		return credWave2
	}
	quote := func(v any) string {
		b, _ := json.Marshal(v)
		return string(b)
	}
	row := func(name, silent string, noUDP bool, bounded time.Duration,
		serve func(t *testing.T, cert serverCert, tcp, udp int) int,
		config func(address, pin string, wrong bool) string) ownMethod {
		return ownMethod{name: name, host: originHost, tcpPort: 80, udpPort: 7, silent: silent,
			noUDP: noUDP, bounded: bounded, serve: serve, config: config}
	}
	var shadowCert, naiveCert, hysteriaCert serverCert
	return []ownMethod{
		row("shadowtls", "tcp", true, 20*time.Second,
			func(t *testing.T, cert serverCert, tcp, _ int) int {
				shadowCert = cert
				return startShadowTLSServer(t, shadowCert, tcp)
			},
			func(address, _ string, wrong bool) string {
				return fmt.Sprintf(`{"outbounds":[{"type":"shadowsocks","detour":"st","method":"aes-128-gcm","password":%q},`+
					`{"type":"shadowtls","tag":"st","server":%q,"server_port":%d,"version":3,"password":%q,`+
					`"tls":{"enabled":true,"server_name":%q}}]}`,
					credSSKey, hostOf(address), portOf(address), pick(wrong), certCommonName)
			}),
		row("naive", "tcp", true, 20*time.Second,
			func(t *testing.T, cert serverCert, tcp, _ int) int {
				naiveCert = cert
				return startNaiveServer(t, naiveCert, tcp)
			},
			func(address, _ string, wrong bool) string {
				return fmt.Sprintf(`{"outbounds":[{"type":"naive","server":%q,"server_port":%d,"username":"user","password":%q,`+
					`"tls":{"enabled":true,"server_name":%q}}]}`, hostOf(address), portOf(address), pick(wrong), certCommonName)
			}),
		row("mieru", "tcp", false, 25*time.Second,
			func(t *testing.T, _ serverCert, tcp, udp int) int { return startMieruServer(t, tcp, udp) },
			func(address, _ string, wrong bool) string {
				return fmt.Sprintf("mierus://user:%s@%s?profile=p&port=%d&protocol=TCP", pick(wrong), hostOf(address), portOf(address))
			}),
		row("juicity", "udp", false, 20*time.Second,
			startJuicityServer,
			func(address, pin string, wrong bool) string {
				return fmt.Sprintf("juicity://%s:%s@%s?sni=%s&pinned_certchain_sha256=%s",
					credTUICUUID, pick(wrong), address, certCommonName, pin)
			}),
		row("hysteria1", "udp", false, 20*time.Second,
			func(t *testing.T, cert serverCert, tcp, udp int) int {
				hysteriaCert = cert
				return startHysteria1Server(t, hysteriaCert, forwarder{tcp, udp})
			},
			func(address, _ string, wrong bool) string {
				// The certificate is the server's, when one has been started.
				ca := hysteriaCert.certPEM
				tlsBlock := map[string]any{"enabled": true, "server_name": certCommonName}
				if len(ca) != 0 {
					tlsBlock["certificate"] = ca
				}
				return fmt.Sprintf(`{"outbounds":[{"type":"hysteria","server":%q,"server_port":%d,"up_mbps":50,"down_mbps":50,"auth_str":%q,"tls":%s}]}`,
					hostOf(address), portOf(address), pick(wrong), quote(tlsBlock))
			}),
		row("ssr", "tcp", false, 0,
			func(t *testing.T, _ serverCert, tcp, udp int) int { return startSSRServer(t, tcp, udp) },
			func(address, _ string, wrong bool) string {
				b64 := base64.RawURLEncoding.EncodeToString
				return "ssr://" + b64([]byte(fmt.Sprintf("%s:%d:origin:aes-256-ctr:plain:%s", hostOf(address), portOf(address),
					b64([]byte(pick(wrong))))))
			}),
		row("dnstunnel", "udp", true, 40*time.Second,
			func(t *testing.T, _ serverCert, tcp, _ int) int { return startDNSTunnelServer(t, tcp) },
			func(address, _ string, wrong bool) string {
				// The credential of a tunnel is the server's public key.
				key, ok := dnsttKey.Load().(string)
				if !ok || wrong {
					key = strings.Repeat("11", 32)
				}
				return fmt.Sprintf(`{"dnstunnel":{"domain":"t.example.com","publicKey":%q,"transport":"udp","resolver":%q}}`, key, address)
			}),
		row("tor", "tcp", true, 0,
			func(t *testing.T, _ serverCert, tcp, _ int) int { return startTorBridge(t, tcp) },
			func(address, _ string, wrong bool) string {
				// Tor has no credential of the user's. The nearest thing is a
				// bridge that turns it away.
				if wrong {
					torBridges.Store(portOf(address), true)
				}
				return "obfs4 " + address + " cert=aGVsbG8 iat-mode=0"
			}),
	}
}

// wave2ProtocolCases are the rows of the carriage table for the share links
// among these methods. ShadowTLS, the DNS tunnel and Tor have no share link.
func wave2ProtocolCases() []protocolCase {
	row := func(scheme string, tls bool, serve func(t *testing.T, cert serverCert, originPort int) int,
		shareLink func(port int, secret, pin string) string) protocolCase {
		return protocolCase{name: scheme, scheme: scheme, secret: credWave2, wrongSecret: wrongCredential,
			usesTLS: tls, serve: serve, shareLink: shareLink}
	}
	mieru := func(t *testing.T, _ serverCert, originPort int) int { return startMieruServer(t, originPort, 0) }
	b64 := base64.RawURLEncoding.EncodeToString
	return []protocolCase{
		row("naive+https", false, startNaiveServer, func(port int, secret, _ string) string {
			return fmt.Sprintf("naive+https://user:%s@127.0.0.1:%d#Caspian%%20test", secret, port)
		}),
		row("mierus", false, mieru, func(port int, secret, _ string) string {
			return fmt.Sprintf("mierus://user:%s@127.0.0.1?profile=p&port=%d&protocol=TCP", secret, port)
		}),
		row("mieru", false, mieru, func(port int, secret, _ string) string {
			raw, err := proto.Marshal(&mierupb.ClientConfig{ActiveProfile: proto.String("p"),
				Profiles: []*mierupb.ClientProfile{{ProfileName: proto.String("p"),
					User: &mierupb.User{Name: proto.String("user"), Password: proto.String(secret)},
					Servers: []*mierupb.ServerEndpoint{{IpAddress: proto.String("127.0.0.1"),
						PortBindings: []*mierupb.PortBinding{{Port: proto.Int32(int32(port)), Protocol: mierupb.TransportProtocol_TCP.Enum()}}}},
				}}})
			if err != nil {
				panic(err)
			}
			return "mieru://" + base64.StdEncoding.EncodeToString(raw)
		}),
		row("juicity", true, func(t *testing.T, cert serverCert, originPort int) int {
			return startJuicityServer(t, cert, originPort, 0)
		}, func(port int, secret, pin string) string {
			return fmt.Sprintf("juicity://%s:%s@127.0.0.1:%d?sni=%s&pinned_certchain_sha256=%s#Caspian%%20test",
				credTUICUUID, secret, port, certCommonName, pin)
		}),
		row("hysteria", false, func(t *testing.T, cert serverCert, originPort int) int {
			methods.RootCAPEM = []byte(strings.Join(cert.certPEM, "\n"))
			t.Cleanup(func() { methods.RootCAPEM = nil })
			return startHysteria1Server(t, cert, forwarder{tcp: originPort})
		}, func(port int, secret, _ string) string {
			return fmt.Sprintf("hysteria://127.0.0.1:%d?auth=%s&upmbps=50&downmbps=50#Caspian%%20test", port, secret)
		}),
		row("ssr", false, func(t *testing.T, _ serverCert, originPort int) int {
			return startSSRServer(t, originPort, 0)
		}, func(port int, secret, _ string) string {
			return "ssr://" + b64([]byte(fmt.Sprintf("127.0.0.1:%d:origin:aes-256-ctr:plain:%s", port, b64([]byte(secret)))))
		}),
	}
}

// --- what only the new rows need ---

func wave2Only(t *testing.T, keep func(ownMethod) bool, run func(t *testing.T, m ownMethod)) {
	t.Helper()
	for _, m := range wave2Methods() {
		if keep(m) {
			t.Run(m.name, func(t *testing.T) { run(t, m) })
		}
	}
}

// countingUDP counts the datagrams that reach it.
func countingUDP(t *testing.T) (int, *atomic.Int32) {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pc.Close() })
	var n atomic.Int32
	go func() {
		b := make([]byte, 65535)
		for {
			size, from, err := pc.ReadFrom(b)
			if err != nil {
				return
			}
			n.Add(1)
			_, _ = pc.WriteTo(b[:size], from)
		}
	}()
	return pc.LocalAddr().(*net.UDPAddr).Port, &n
}

// A method without UDP drops it. Nothing is sent another way.
func TestMethodsWithoutUDPBlockIt(t *testing.T) {
	wave2Only(t, func(m ownMethod) bool { return m.noUDP }, func(t *testing.T, m ownMethod) {
		token := newToken(t, "no-udp")
		origin := startEndpoint(t, token)
		udpPort, arrived := countingUDP(t)
		cert := makeServerCert(t)
		server := m.serve(t, cert, origin.port, udpPort)
		e, proxy, _ := startOwn(t, m.config(fmt.Sprintf("127.0.0.1:%d", server), cert.pinHex, false))
		// The tunnel is up first, so that silence means blocked.
		if body, err := socksGet(proxy, m.host, m.tcpPort, "/", carryTimeout); err != nil || body != token {
			t.Fatalf("tcp did not carry: %q %v\n%v", body, err, e.Logs())
		}
		if err := socksUDPEcho(proxy, m.host, udpPort, blockedTimeout, []byte("udp")); err == nil {
			t.Fatal("udp was answered")
		}
		if n := arrived.Load(); n != 0 {
			t.Fatalf("%d datagram(s) left the box", n)
		}
	})
}

// dnsOverTCP answers every A query with one documentation address.
func dnsOverTCP(c net.Conn) {
	for {
		var size uint16
		if binary.Read(c, binary.BigEndian, &size) != nil {
			return
		}
		q := make([]byte, size)
		if _, err := io.ReadFull(c, q); err != nil {
			return
		}
		var m dnsmessage.Message
		if m.Unpack(q) != nil || len(m.Questions) == 0 {
			return
		}
		m.Response, m.RecursionAvailable, m.Additionals = true, true, nil
		if m.Questions[0].Type == dnsmessage.TypeA {
			m.Answers = []dnsmessage.Resource{{
				Header: dnsmessage.ResourceHeader{Name: m.Questions[0].Name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET, TTL: 60},
				Body:   &dnsmessage.AResource{A: [4]byte{192, 0, 2, 42}},
			}}
		}
		out, err := m.Pack()
		if err != nil {
			return
		}
		if _, err := c.Write(append(binary.BigEndian.AppendUint16(nil, uint16(len(out))), out...)); err != nil {
			return
		}
	}
}

// Hotspot clients ask over UDP. Behind a method that carries TCP only, the
// box's own resolver queries have to cross it over TCP.
func TestMethodsWithoutUDPStillResolveNames(t *testing.T) {
	wave2Only(t, func(m ownMethod) bool { return m.noUDP }, func(t *testing.T, m ownMethod) {
		resolver := accept(t, dnsOverTCP)
		cert := makeServerCert(t)
		udpPort, arrived := countingUDP(t)
		server := m.serve(t, cert, resolver, udpPort)
		l, err := link.Parse(m.config(fmt.Sprintf("127.0.0.1:%d", server), cert.pinHex, false))
		if err != nil {
			t.Fatal(err)
		}
		dnsPort := freeLoopbackPort(t)
		e := engine.New()
		if _, err := startOnLoopbackPort(t, func(port int) error {
			o := xcfg.Defaults()
			o.Link = l
			o.TUN.Disabled = true
			o.SOCKS.Listen, o.SOCKS.Port = "127.0.0.1", uint16(port)
			o.LocalDNS.Enabled, o.LocalDNS.Port = true, uint16(dnsPort)
			o.DNS.Intercept = true
			doc, err := xcfg.Build(o)
			if err != nil {
				t.Fatal(err)
			}
			return e.Start(context.Background(), doc)
		}); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = e.Stop() })

		name := dnsmessage.MustNewName("name.example.com.")
		query, err := (&dnsmessage.Message{Header: dnsmessage.Header{ID: 7, RecursionDesired: true},
			Questions: []dnsmessage.Question{{Name: name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET}}}).Pack()
		if err != nil {
			t.Fatal(err)
		}
		c, err := net.Dial("udp", fmt.Sprintf("127.0.0.1:%d", dnsPort))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		b := make([]byte, 1500)
		deadline := time.Now().Add(carryTimeout)
		for {
			if _, err := c.Write(query); err != nil {
				t.Fatal(err)
			}
			_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
			n, err := c.Read(b)
			var answer dnsmessage.Message
			if err == nil && answer.Unpack(b[:n]) == nil && len(answer.Answers) == 1 {
				if a, ok := answer.Answers[0].Body.(*dnsmessage.AResource); ok && a.A == [4]byte{192, 0, 2, 42} {
					break
				}
			}
			if time.Now().After(deadline) {
				t.Fatalf("no answer through the tunnel: %v\n%v", err, e.Logs())
			}
		}
		if n := arrived.Load(); n != 0 {
			t.Fatalf("%d datagram(s) left the box", n)
		}
	})
}

// Tor is a second process. It has to be gone when the engine stops.
func TestStoppingTheEngineStopsTor(t *testing.T) {
	wave2Only(t, func(m ownMethod) bool { return m.name == "tor" }, func(t *testing.T, m ownMethod) {
		token := newToken(t, "tor-stop")
		origin := startEndpoint(t, token)
		server := m.serve(t, serverCert{}, origin.port, 0)
		e, proxy, _ := startOwn(t, m.config(fmt.Sprintf("127.0.0.1:%d", server), "", false))
		if body, err := socksGet(proxy, m.host, m.tcpPort, "/", carryTimeout); err != nil || body != token {
			t.Fatalf("did not carry: %q %v\n%v", body, err, e.Logs())
		}
		raw, err := os.ReadFile(filepath.Join(torDataDirInTest, "fake-pid"))
		if err != nil {
			t.Fatal(err)
		}
		pid, _ := strconv.Atoi(string(raw))
		if err := e.Stop(); err != nil {
			t.Fatal(err)
		}
		p, err := os.FindProcess(pid)
		if runtime.GOOS != "windows" && err == nil && p.Signal(syscall.Signal(0)) == nil {
			t.Fatalf("tor (pid %d) is still running after stop", pid)
		}
	})
}
