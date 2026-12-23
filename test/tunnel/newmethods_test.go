// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tunnel

// WireGuard, AmneziaWG, TUIC and AnyTLS, on loopback. The peers are the public
// libraries' own servers: the engine's wireguard inbound, an amneziawg-go
// device, sing-quic's tuic.Service and sing-anytls's Service. Every key is made
// for the run and every address is loopback or a documentation range.

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"caspianbyoc.org/caspian/internal/engine"
	"caspianbyoc.org/caspian/internal/link"
	"caspianbyoc.org/caspian/internal/methods"
	"caspianbyoc.org/caspian/internal/xcfg"

	awgconn "github.com/amnezia-vpn/amneziawg-go/conn"
	awgdevice "github.com/amnezia-vpn/amneziawg-go/device"
	anytls "github.com/anytls/sing-anytls"
	"github.com/anytls/sing-anytls/padding"
	"github.com/sagernet/sing-quic/tuic"
	"github.com/sagernet/sing/common/buf"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	aTLS "github.com/sagernet/sing/common/tls"
	"github.com/sagernet/sing/common/uot"
	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/transport/internet"
	"golang.org/x/crypto/curve25519"
)

const (
	credTUICUUID = "11111111-2222-4333-8444-777777777777"
	credTUIC     = "caspian-test-tuic-password"
	credAnyTLS   = "caspian-test-anytls-password"

	// tunnelledHost is where the WireGuard rows send their requests. They
	// cannot use originHost: a WireGuard client resolves names itself, and
	// nothing resolves a .invalid one. It is a documentation address outside
	// xcfg.PrivateRanges, so the client routes it to the proxy, and nothing
	// answers it directly.
	tunnelledHost = "192.0.2.10"

	wgClientAddress = "10.66.0.2"

	// awgParams is the obfuscation both ends of the AmneziaWG tests use.
	awgParams = "Jc = 4\nJmin = 40\nJmax = 70\nS1 = 15\nS2 = 25\nH1 = 1111\nH2 = 2222\nH3 = 3333\nH4 = 4444\n"
)

// testKeys are one run's WireGuard keys.
type testKeys struct{ serverPriv, serverPub, clientPriv, clientPub, otherPriv string }

var wgKeys = sync.OnceValue(func() testKeys {
	pair := func() (string, string) {
		var priv [32]byte
		_, _ = rand.Read(priv[:])
		pub, err := curve25519.X25519(priv[:], curve25519.Basepoint)
		if err != nil {
			panic(err)
		}
		return base64.StdEncoding.EncodeToString(priv[:]), base64.StdEncoding.EncodeToString(pub)
	}
	var k testKeys
	k.serverPriv, k.serverPub = pair()
	k.clientPriv, k.clientPub = pair()
	k.otherPriv, _ = pair()
	return k
})

func wireGuardShareLink(port int, secret, _ string) string {
	k := wgKeys()
	q := strings.NewReplacer("+", "%2B", "/", "%2F", "=", "%3D")
	return fmt.Sprintf("wireguard://%s@127.0.0.1:%d?publickey=%s&address=%s#Caspian%%20test",
		q.Replace(secret), port, q.Replace(k.serverPub), wgClientAddress)
}

func wireGuardInbound(port int, _ serverCert) string {
	k := wgKeys()
	return fmt.Sprintf(`{
    "tag": "in", "listen": "127.0.0.1", "port": %d, "protocol": "wireguard",
    "settings": {"secretKey": %q, "noKernelTun": true,
      "peers": [{"publicKey": %q, "allowedIPs": ["%s/32"]}]}
  }`, port, k.serverPriv, k.clientPub, wgClientAddress)
}

// --- servers ---

func testTLS(t *testing.T, cert serverCert, alpn ...string) *tls.Config {
	t.Helper()
	pair, err := tls.X509KeyPair([]byte(strings.Join(cert.certPEM, "\n")), []byte(strings.Join(cert.keyPEM, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	return &tls.Config{Certificates: []tls.Certificate{pair}, NextProtos: alpn}
}

// stdServerTLS adapts a *tls.Config to the interface sing-quic takes.
type stdServerTLS struct{ c *tls.Config }

func (s stdServerTLS) ServerName() string                  { return s.c.ServerName }
func (s stdServerTLS) SetServerName(n string)              { s.c.ServerName = n }
func (s stdServerTLS) NextProtos() []string                { return s.c.NextProtos }
func (s stdServerTLS) SetNextProtos(p []string)            { s.c.NextProtos = p }
func (s stdServerTLS) HandshakeTimeout() time.Duration     { return 0 }
func (s stdServerTLS) SetHandshakeTimeout(time.Duration)   {}
func (s stdServerTLS) STDConfig() (*aTLS.STDConfig, error) { return s.c, nil }
func (s stdServerTLS) Client(c net.Conn) (aTLS.Conn, error) {
	return tls.Client(c, s.c), nil
}
func (s stdServerTLS) Server(c net.Conn) (aTLS.Conn, error) { return tls.Server(c, s.c), nil }
func (s stdServerTLS) Clone() aTLS.Config                   { return stdServerTLS{s.c.Clone()} }
func (s stdServerTLS) Start() error                         { return nil }
func (s stdServerTLS) Close() error                         { return nil }

// silence reads what a client sends and answers nothing.
type silence struct{}

func (silence) NewConnectionEx(_ context.Context, conn net.Conn, _, _ M.Socksaddr, _ N.CloseHandlerFunc) {
	_, _ = io.Copy(io.Discard, conn)
}

// forwarder is the whole reach of the tuic and anytls test servers: TCP goes to
// one loopback port and UDP to one loopback port, whatever was asked for.
type forwarder struct{ tcp, udp int }

func (f forwarder) NewConnectionEx(_ context.Context, conn net.Conn, _, destination M.Socksaddr, _ N.CloseHandlerFunc) {
	defer func() { _ = conn.Close() }()
	_ = N.ReportHandshakeSuccess(conn)
	if destination.Fqdn == uot.MagicAddress {
		req, err := uot.ReadRequest(conn)
		if err != nil {
			return
		}
		f.packets(uot.NewConn(conn, *req))
		return
	}
	pipeTo(conn, f.tcp)
}

func (f forwarder) NewPacketConnectionEx(_ context.Context, conn N.PacketConn, _, _ M.Socksaddr, _ N.CloseHandlerFunc) {
	defer func() { _ = conn.Close() }()
	f.packets(conn)
}

func (f forwarder) packets(conn interface {
	ReadPacket(*buf.Buffer) (M.Socksaddr, error)
	WritePacket(*buf.Buffer, M.Socksaddr) error
}) {
	out, err := net.Dial("udp", fmt.Sprintf("127.0.0.1:%d", f.udp))
	if err != nil {
		return
	}
	defer func() { _ = out.Close() }()
	for {
		b := buf.NewPacket()
		dest, err := conn.ReadPacket(b)
		if err != nil {
			b.Release()
			return
		}
		_, _ = out.Write(b.Bytes())
		b.Release()
		_ = out.SetReadDeadline(time.Now().Add(5 * time.Second))
		reply := make([]byte, 65535)
		n, err := out.Read(reply)
		if err != nil {
			continue
		}
		r := buf.NewPacket()
		_, _ = r.Write(reply[:n])
		if conn.WritePacket(r, dest) != nil {
			return
		}
	}
}

func pipeTo(conn net.Conn, port int) {
	out, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return
	}
	defer func() { _ = out.Close() }()
	go func() { _, _ = io.Copy(out, conn) }()
	_, _ = io.Copy(conn, out)
}

func startTUICServer(t *testing.T, cert serverCert, f forwarder) int {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	svc, err := tuic.NewService[int](tuic.ServiceOptions{
		Context: ctx, Logger: logger.NOP(), Handler: f,
		UDPTimeout: time.Minute, // zero ends a UDP session at once
		TLSConfig:  stdServerTLS{testTLS(t, cert, "h3")},
	})
	if err != nil {
		t.Fatal(err)
	}
	id, _ := hex.DecodeString(strings.ReplaceAll(credTUICUUID, "-", ""))
	svc.UpdateUsers([]int{0}, [][16]byte{[16]byte(id)}, []string{credTUIC})
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Start(pc); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cancel(); _ = svc.Close(); _ = pc.Close() })
	return pc.LocalAddr().(*net.UDPAddr).Port
}

func startAnyTLSServer(t *testing.T, cert serverCert, f forwarder) int {
	t.Helper()
	svc, err := anytls.NewService(anytls.ServiceConfig{
		Users:   []anytls.User{{Name: "test", Password: credAnyTLS}},
		Handler: f, Logger: logger.NOP(), PaddingScheme: padding.DefaultPaddingScheme,
		// A wrong password gets silence rather than a closed connection, as a
		// server with a fallback would not close it either. It also keeps the
		// race detector away from a defect in sing-anytls v0.0.13:
		// session/stream.go reads Stream.dieErr in Write without a lock while
		// Session.Close writes it, so a server that closes during a write is
		// reported as a race inside the library.
		FallbackHandler: silence{},
	})
	if err != nil {
		t.Fatal(err)
	}
	l, err := tls.Listen("tcp", "127.0.0.1:0", testTLS(t, cert))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var mu sync.Mutex
	var conns []net.Conn
	t.Cleanup(func() {
		cancel()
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
				_ = svc.NewConnection(ctx, c, M.Socksaddr{}, nil)
			}()
		}
	}()
	return l.Addr().(*net.TCPAddr).Port
}

// netForwarder is the AmneziaWG server's side of the userspace stack: every
// connection that comes out of the tunnel goes to one loopback port.
type netForwarder struct{ tcp, udp int }

func (f netForwarder) HandleConnection(c net.Conn, destination xnet.Destination) {
	defer func() { _ = c.Close() }()
	if destination.Network == xnet.Network_TCP {
		pipeTo(c, f.tcp)
		return
	}
	out, err := net.Dial("udp", fmt.Sprintf("127.0.0.1:%d", f.udp))
	if err != nil {
		return
	}
	defer func() { _ = out.Close() }()
	go func() { _, _ = io.Copy(c, out) }()
	_, _ = io.Copy(out, c)
}

// The AmneziaWG server runs in a second copy of this test binary:
// amneziawg-go keeps its message types in package variables, so a server and a
// client in one process share them.
const awgServerEnv = "CASPIAN_TEST_AWG_SERVER"

// startChild runs this binary as a server, waits for the line carrying prefix
// and returns the rest of it. The child is stopped when the test ends.
func startChild(t *testing.T, env, prefix string) (string, error) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), env)
	stderr := &bytes.Buffer{}
	cmd.Stderr = stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return "", err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	kill := time.AfterFunc(2*time.Minute, func() { _ = cmd.Process.Kill() })
	t.Cleanup(func() {
		_ = in.Close()
		done := make(chan struct{})
		go func() { _ = cmd.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
		kill.Stop()
	})
	found := make(chan string, 1)
	go func() {
		defer close(found)
		lines := bufio.NewScanner(out)
		sent := false
		for lines.Scan() {
			if rest, ok := strings.CutPrefix(lines.Text(), prefix); ok && !sent {
				sent = true
				found <- rest
			}
		}
	}()
	select {
	case rest, ok := <-found:
		if ok {
			return rest, nil
		}
	case <-time.After(30 * time.Second):
	}
	return "", fmt.Errorf("the child server did not start: %s", stderr)
}

// serveAmneziaWG is that second copy. The variable holds "tcpPort udpPort
// serverKeyHex clientPublicHex". It prints its port and runs until its input
// closes.
func serveAmneziaWG(spec string) {
	var tcpPort, udpPort int
	var priv, pub string
	must := func(err error) {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	_, err := fmt.Sscan(spec, &tcpPort, &udpPort, &priv, &pub)
	must(err)
	tun, _, err := methods.NetstackTUN([]netip.Addr{netip.MustParseAddr(tunnelledHost)}, 1420,
		netForwarder{tcpPort, udpPort})
	must(err)
	dev := awgdevice.NewDevice(tun, awgconn.NewDefaultBind(), awgdevice.NewLogger(awgdevice.LogLevelSilent, ""))
	params := strings.NewReplacer(" = ", "=", "Jc", "jc", "Jmin", "jmin", "Jmax", "jmax",
		"S", "s", "H", "h").Replace(awgParams)
	must(dev.IpcSet(fmt.Sprintf("private_key=%s\nlisten_port=0\n%spublic_key=%s\nallowed_ip=%s/32\n",
		priv, params, pub, wgClientAddress)))
	must(dev.Up())

	state, err := dev.IpcGet()
	must(err)
	for _, line := range strings.Split(state, "\n") {
		if strings.HasPrefix(line, "listen_port=") {
			fmt.Println(line)
		}
	}
	_, _ = io.Copy(io.Discard, os.Stdin)
	dev.Close()
}

func startAmneziaWGServer(t *testing.T, tcpPort, udpPort int) int {
	t.Helper()
	k := wgKeys()
	keyHex := func(s string) string {
		b, _ := base64.StdEncoding.DecodeString(s)
		return hex.EncodeToString(b)
	}
	line, err := startChild(t, fmt.Sprintf("%s=%d %d %s %s", awgServerEnv, tcpPort, udpPort,
		keyHex(k.serverPriv), keyHex(k.clientPub)), "listen_port=")
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(line)
	if err != nil {
		t.Fatal(err)
	}
	return port
}

func amneziaConf(port int, private string) string {
	return fmt.Sprintf("[Interface]\nPrivateKey = %s\nAddress = %s/32\nDNS = 192.0.2.53\n%s\n"+
		"[Peer]\nPublicKey = %s\nAllowedIPs = 0.0.0.0/0, ::/0\nEndpoint = 127.0.0.1:%d\nPersistentKeepalive = 25\n",
		private, wgClientAddress, awgParams, wgKeys().serverPub, port)
}

func startUDPEcho(t *testing.T) int {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pc.Close() })
	go func() {
		b := make([]byte, 65535)
		for {
			n, from, err := pc.ReadFrom(b)
			if err != nil {
				return
			}
			_, _ = pc.WriteTo(b[:n], from)
		}
	}()
	return pc.LocalAddr().(*net.UDPAddr).Port
}

// --- every method of this program, as one table ---

type ownMethod struct {
	name string
	// host, tcpPort and udpPort are what the client asks for.
	host             string
	tcpPort, udpPort int
	// bounded is how soon a silent server must be reported. Zero means the
	// engine's own method, which this program does not time.
	bounded time.Duration
	// serve starts a server forwarding to the two loopback ports.
	serve func(t *testing.T, cert serverCert, tcp, udp int) int
	// config is what the user pastes. address is host:port of the server.
	config func(address, pin string, wrong bool) string
	// silent is the transport a mute server listens on.
	silent string
	// noUDP marks a method that carries TCP only.
	noUDP bool
}

func ownMethods() []ownMethod {
	pick := func(wrong bool, good, bad string) string {
		if wrong {
			return bad
		}
		return good
	}
	hostPort := func(address string) (string, int) {
		h, p, _ := net.SplitHostPort(address)
		var n int
		_, _ = fmt.Sscan(p, &n)
		return h, n
	}
	return append([]ownMethod{
		{
			name: "wireguard", host: tunnelledHost, tcpPort: 80, udpPort: 7, silent: "udp",
			serve: func(t *testing.T, _ serverCert, tcp, udp int) int {
				// One server per transport, because the freedom redirect names
				// one port; TCP and UDP are given the same number.
				port := tcp
				if port == 0 {
					port = udp
				}
				return startXrayServer(t, func(p int) string { return serverConfig(wireGuardInbound(p, serverCert{}), port) })
			},
			config: func(address, _ string, wrong bool) string {
				k := wgKeys()
				return fmt.Sprintf("[Interface]\nPrivateKey = %s\nAddress = %s/32\n\n[Peer]\nPublicKey = %s\nAllowedIPs = 0.0.0.0/0\nEndpoint = %s\nPersistentKeepalive = 25\n",
					pick(wrong, k.clientPriv, k.otherPriv), wgClientAddress, k.serverPub, address)
			},
		},
		{
			name: "amneziawg", host: tunnelledHost, tcpPort: 80, udpPort: 7, silent: "udp", bounded: 20 * time.Second,
			serve: func(t *testing.T, _ serverCert, tcp, udp int) int { return startAmneziaWGServer(t, tcp, udp) },
			config: func(address, _ string, wrong bool) string {
				_, port := hostPort(address)
				k := wgKeys()
				host, _ := hostPort(address)
				return strings.Replace(amneziaConf(port, pick(wrong, k.clientPriv, k.otherPriv)), "127.0.0.1", host, 1)
			},
		},
		{
			name: "tuic", host: originHost, tcpPort: 80, udpPort: 7, silent: "udp", bounded: 20 * time.Second,
			serve: func(t *testing.T, cert serverCert, tcp, udp int) int {
				return startTUICServer(t, cert, forwarder{tcp, udp})
			},
			config: func(address, pin string, wrong bool) string {
				return fmt.Sprintf("tuic://%s:%s@%s?pcs=%s", credTUICUUID, pick(wrong, credTUIC, wrongCredential), address, pin)
			},
		},
		{
			name: "anytls", host: originHost, tcpPort: 80, udpPort: 7, silent: "tcp", bounded: 20 * time.Second,
			serve: func(t *testing.T, cert serverCert, tcp, udp int) int {
				return startAnyTLSServer(t, cert, forwarder{tcp, udp})
			},
			config: func(address, pin string, wrong bool) string {
				return fmt.Sprintf("anytls://%s@%s?pcs=%s", pick(wrong, credAnyTLS, wrongCredential), address, pin)
			},
		},
	}, wave2Methods()...)
}

// ownDocument is the appliance's own path from pasted text to engine document,
// with the SOCKS inbound carrying UDP.
func ownDocument(t *testing.T, pasted string, socksPort int) []byte {
	t.Helper()
	l, err := link.Parse(pasted)
	if err != nil {
		t.Fatalf("the config did not parse: %v", err)
	}
	o := xcfg.Defaults()
	o.Link = l
	o.TUN.Disabled = true
	o.SOCKS.Listen, o.SOCKS.Port, o.SOCKS.UDP = "127.0.0.1", uint16(socksPort), true
	o.LogLevel = xcfg.LogInfo
	doc, err := xcfg.Build(o)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func startOwn(t *testing.T, pasted string) (*engine.Engine, string, []byte) {
	t.Helper()
	var e *engine.Engine
	var doc []byte
	port, err := startOnLoopbackPort(t, func(port int) error {
		doc = ownDocument(t, pasted, port)
		e = engine.New()
		return e.Start(context.Background(), doc)
	})
	if err != nil {
		t.Fatalf("the engine did not start: %v", err)
	}
	t.Cleanup(func() { _ = e.Stop() })
	return e, fmt.Sprintf("127.0.0.1:%d", port), doc
}

// socksUDPEcho sends payloads through the SOCKS UDP relay and requires each to
// come back.
func socksUDPEcho(proxy, host string, port int, timeout time.Duration, payloads ...[]byte) error {
	c, err := net.DialTimeout("tcp", proxy, 5*time.Second)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := c.Write([]byte{5, 1, 0}); err != nil {
		return err
	}
	var greet [2]byte
	if _, err := io.ReadFull(c, greet[:]); err != nil {
		return err
	}
	if _, err := c.Write([]byte{5, 3, 0, 1, 0, 0, 0, 0, 0, 0}); err != nil {
		return err
	}
	var reply [10]byte
	if _, err := io.ReadFull(c, reply[:]); err != nil || reply[1] != 0 || reply[3] != 1 {
		return fmt.Errorf("udp associate refused: %v %v", reply, err)
	}
	relay := &net.UDPAddr{IP: net.IP(reply[4:8]), Port: int(binary.BigEndian.Uint16(reply[8:]))}
	u, err := net.DialUDP("udp", nil, relay)
	if err != nil {
		return err
	}
	defer func() { _ = u.Close() }()
	ip := netip.MustParseAddr("192.0.2.10").As4()
	header := []byte{0, 0, 0}
	if _, err := netip.ParseAddr(host); err == nil {
		header = append(append(header, 1), ip[:]...)
	} else {
		header = append(append(header, 3, byte(len(host))), host...)
	}
	header = binary.BigEndian.AppendUint16(header, uint16(port))
	got := make([]byte, 65535)
	for _, p := range payloads {
		if _, err := u.Write(append(append([]byte{}, header...), p...)); err != nil {
			return err
		}
		_ = u.SetReadDeadline(time.Now().Add(timeout))
		n, err := u.Read(got)
		if err != nil {
			return fmt.Errorf("no udp answer: %w", err)
		}
		if !bytes.HasSuffix(got[:n], p) {
			return fmt.Errorf("the udp answer of %d bytes does not end with the %d sent", n, len(p))
		}
	}
	return nil
}

// --- tests ---

func TestNewMethodsCarryTCPAndUDPAndStartAgain(t *testing.T) {
	for _, m := range ownMethods() {
		t.Run(m.name, func(t *testing.T) {
			token := newToken(t, "new-method")
			origin := startEndpoint(t, token)
			cert := makeServerCert(t)
			server := m.serve(t, cert, origin.port, startUDPEcho(t))
			pasted := m.config(fmt.Sprintf("127.0.0.1:%d", server), cert.pinHex, false)
			e, proxy, doc := startOwn(t, pasted)

			get := func() {
				t.Helper()
				body, err := socksGet(proxy, m.host, m.tcpPort, "/", carryTimeout)
				if err != nil || body != token {
					t.Fatalf("tcp did not carry: %q %v\n%v", body, err, e.Logs())
				}
			}
			get()
			if m.name != "wireguard" && !m.noUDP {
				if err := socksUDPEcho(proxy, m.host, m.udpPort, 10*time.Second,
					[]byte("first"), []byte("second"), bytes.Repeat([]byte("x"), 1100)); err != nil {
					t.Fatalf("udp did not carry: %v\n%v", err, e.Logs())
				}
			}
			for i := 0; i < 2; i++ {
				if err := e.Stop(); err != nil {
					t.Fatalf("stop: %v", err)
				}
				if _, err := socksGet(proxy, m.host, m.tcpPort, "/", blockedTimeout); err == nil {
					t.Fatal("a stopped tunnel still carried")
				}
				if err := e.Start(context.Background(), doc); err != nil {
					t.Fatalf("start again: %v", err)
				}
				get()
			}
		})
	}
}

// The engine's wireguard server redirects to one port, so UDP has its own.
func TestWireGuardCarriesUDP(t *testing.T) {
	m := ownMethods()[0]
	server := m.serve(t, serverCert{}, 0, startUDPEcho(t))
	e, proxy, _ := startOwn(t, m.config(fmt.Sprintf("127.0.0.1:%d", server), "", false))
	if err := socksUDPEcho(proxy, m.host, m.udpPort, 10*time.Second, []byte("first"), []byte("second")); err != nil {
		t.Fatalf("udp did not carry: %v\n%v", err, e.Logs())
	}
}

func TestNewMethodsCarryNothingWithAWrongCredential(t *testing.T) {
	for _, m := range ownMethods() {
		t.Run(m.name, func(t *testing.T) {
			token := newToken(t, "wrong")
			origin := startEndpoint(t, token)
			cert := makeServerCert(t)
			server := m.serve(t, cert, origin.port, startUDPEcho(t))
			_, proxy, _ := startOwn(t, m.config(fmt.Sprintf("127.0.0.1:%d", server), cert.pinHex, true))
			if body, err := socksGet(proxy, m.host, m.tcpPort, "/", blockedTimeout); err == nil {
				t.Fatalf("carried %q with the wrong credential", body)
			}
			if n := len(origin.requests()); n != 0 {
				t.Fatalf("the origin served %d requests", n)
			}
		})
	}
}

func TestNewMethodsGiveUpOnASilentServer(t *testing.T) {
	for _, m := range ownMethods() {
		t.Run(m.name, func(t *testing.T) {
			var address string
			if m.silent == "udp" {
				pc, err := net.ListenPacket("udp", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = pc.Close() })
				address = pc.LocalAddr().String()
			} else {
				l, err := net.Listen("tcp", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = l.Close() }) // accepted by the kernel, never answered
				address = l.Addr().String()
			}
			_, proxy, _ := startOwn(t, m.config(address, makeServerCert(t).pinHex, false))
			// The waits run together; the engines were started one at a
			// time, because xray-core sets package variables when it builds.
			t.Parallel()
			wait := m.bounded + 10*time.Second
			start := time.Now()
			if _, err := socksGet(proxy, m.host, m.tcpPort, "/", wait); err == nil {
				t.Fatal("carried through a silent server")
			}
			if m.bounded != 0 && time.Since(start) > m.bounded {
				t.Fatalf("gave up after %s, want within %s", time.Since(start), m.bounded)
			}
			t.Logf("%s gave up after %s", m.name, time.Since(start).Round(time.Millisecond))
		})
	}
}

// rewritingDialer is the engine's system dialer with one change: a
// documentation address stands for the loopback server. A socket opened any
// other way goes to the documentation address and reaches nothing.
type rewritingDialer struct {
	internet.DefaultSystemDialer
	from, to xnet.Destination

	// count wraps each socket to the server, to see that stop closes it.
	count bool

	mu         sync.Mutex
	used, open int
	// elsewhere is every dial that was not to from.
	elsewhere []string
}

type countedConn struct {
	net.Conn
	once sync.Once
	d    *rewritingDialer
}

func (c *countedConn) Close() error {
	c.once.Do(func() {
		c.d.mu.Lock()
		c.d.open--
		c.d.mu.Unlock()
	})
	return c.Conn.Close()
}

func (d *rewritingDialer) Dial(ctx context.Context, src xnet.Address, dest xnet.Destination, sockopt *internet.SocketConfig) (net.Conn, error) {
	toServer := dest.Address == d.from.Address && dest.Port == d.from.Port
	if toServer {
		dest.Address, dest.Port = d.to.Address, d.to.Port
	} else {
		d.mu.Lock()
		d.elsewhere = append(d.elsewhere, dest.NetAddr())
		d.mu.Unlock()
	}
	conn, err := d.DefaultSystemDialer.Dial(ctx, src, dest, sockopt)
	if err != nil || !toServer {
		return conn, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.used++
	// A datagram socket is sent to by address, and the engine's wireguard
	// outbound takes that address from its own configuration and not from
	// this dial, so the documentation address is rewritten on the socket too.
	if udp, ok := conn.(*xnet.PacketConnWrapper); ok {
		conn = &xnet.PacketConnWrapper{
			PacketConn: &redirected{PacketConn: udp.PacketConn, from: netip.MustParseAddrPort(d.from.NetAddr()),
				to: netip.MustParseAddrPort(d.to.NetAddr())},
			Dest: net.UDPAddrFromAddrPort(netip.MustParseAddrPort(d.from.NetAddr())),
		}
	}
	// Not for wireguard: that is the engine's own outbound, which closes its
	// socket in the background and looks at the concrete type.
	if d.count {
		d.open++
		conn = &countedConn{Conn: conn, d: d}
	}
	return conn, nil
}

// redirected is a datagram socket on which from stands for to, both ways.
type redirected struct {
	xnet.PacketConn
	from, to netip.AddrPort
}

func (r *redirected) WriteTo(p []byte, addr net.Addr) (int, error) {
	if udp, ok := addr.(*net.UDPAddr); ok && udp.AddrPort().Addr().Unmap() == r.from.Addr() && udp.Port == int(r.from.Port()) {
		addr = net.UDPAddrFromAddrPort(r.to)
	}
	return r.PacketConn.WriteTo(p, addr)
}

func (r *redirected) ReadFrom(p []byte) (int, net.Addr, error) {
	n, addr, err := r.PacketConn.ReadFrom(p)
	if udp, ok := addr.(*net.UDPAddr); ok && udp.Port == int(r.to.Port()) {
		addr = net.UDPAddrFromAddrPort(r.from)
	}
	return n, addr, err
}

// testDialer is installed once, in TestMain, and hands each dial to whichever
// test is rewriting at the time. xray-core keeps the dialer in a package
// variable, and clients left over from other tests read it while they retry, so
// it cannot be swapped during a run.
type testDialer struct {
	internet.DefaultSystemDialer
	rewriting atomic.Pointer[rewritingDialer]
}

var systemDialer = &testDialer{}

func (d *testDialer) Dial(ctx context.Context, src xnet.Address, dest xnet.Destination, sockopt *internet.SocketConfig) (net.Conn, error) {
	if r := d.rewriting.Load(); r != nil {
		return r.Dial(ctx, src, dest, sockopt)
	}
	return d.DefaultSystemDialer.Dial(ctx, src, dest, sockopt)
}

// Every socket to the server must be opened by the engine's dialer, which is
// what applies the interface, the mark and the pinned address. Not parallel:
// one rewrite is in force at a time.
func TestNewMethodsOpenTheirSocketsThroughTheEngineDialer(t *testing.T) {
	for _, m := range ownMethods() {
		t.Run(m.name, func(t *testing.T) {
			token := newToken(t, "dialer")
			origin := startEndpoint(t, token)
			cert := makeServerCert(t)
			server := m.serve(t, cert, origin.port, startUDPEcho(t))
			d := &rewritingDialer{
				from:  xnet.TCPDestination(xnet.ParseAddress("192.0.2.77"), 443),
				to:    xnet.TCPDestination(xnet.ParseAddress("127.0.0.1"), xnet.Port(server)),
				count: m.name != "wireguard",
			}
			systemDialer.rewriting.Store(d)
			t.Cleanup(func() { systemDialer.rewriting.Store(nil) })

			e, proxy, _ := startOwn(t, m.config("192.0.2.77:443", cert.pinHex, false))
			body, err := socksGet(proxy, m.host, m.tcpPort, "/", carryTimeout)
			if err != nil || body != token {
				t.Fatalf("did not carry through the engine's dialer: %q %v", body, err)
			}
			if err := e.Stop(); err != nil {
				t.Fatal(err)
			}
			d.mu.Lock()
			defer d.mu.Unlock()
			if d.used == 0 {
				t.Fatal("the engine's dialer was never asked for the server")
			}
			if d.open != 0 {
				t.Fatalf("%d socket(s) to the server were still open after stop", d.open)
			}
		})
	}
}

// The smoke subset's loopback case for AmneziaWG, which has no share link and
// so no row in protocolCases; the other three methods have theirs there.
func TestAmneziaWGCarriesOneRequest(t *testing.T) {
	token := newToken(t, "amneziawg")
	origin := startEndpoint(t, token)
	server := startAmneziaWGServer(t, origin.port, startUDPEcho(t))
	_, proxy, _ := startOwn(t, amneziaConf(server, wgKeys().clientPriv))
	if body, err := socksGet(proxy, tunnelledHost, 80, "/", carryTimeout); err != nil || body != token {
		t.Fatalf("did not carry: %q %v", body, err)
	}
}
