// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	fingerprint = "0123456789ABCDEF0123456789ABCDEF01234567"
	cert        = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	obfs4Line   = "obfs4 192.0.2.7:443 " + fingerprint + " cert=" + cert + " iat-mode=0"
	vanillaLine = "192.0.2.8:9001 " + fingerprint
)

// programs makes a directory holding stand-ins with the given names.
func programs(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	self, err := os.Executable()
	require.NoError(t, err)
	bin, err := os.ReadFile(self)
	require.NoError(t, err)
	for _, n := range names {
		require.NoError(t, os.WriteFile(filepath.Join(dir, exe(n)), bin, 0o755))
	}
	return dir
}

func exe(n string) string {
	if runtime.GOOS == "windows" {
		return n + ".exe"
	}
	return n
}

func config(t *testing.T, bin string, bridges ...string) Config {
	t.Helper()
	if len(bridges) == 0 {
		bridges = []string{obfs4Line}
	}
	return Config{Bridges: bridges, DataDir: filepath.Join(t.TempDir(), "tor data"),
		TorPath: filepath.Join(bin, exe("tor")), TransportPath: filepath.Join(bin, exe("lyrebird")),
		BootstrapTimeout: 20 * time.Second}
}

func TestValidate(t *testing.T) {
	ok := []string{
		obfs4Line, "Bridge " + obfs4Line, vanillaLine, "192.0.2.8:9001", "[2001:db8::1]:443 " + fingerprint,
		"webtunnel [2001:db8::2]:443 " + fingerprint + " url=https://front.example.com/path ver=0.0.1",
		"meek_lite 192.0.2.18:80 " + fingerprint + " url=https://meek.example.com/ front=front.example.net",
	}
	base := Config{DataDir: filepath.Join(t.TempDir(), "d")}
	for _, b := range ok {
		c := base
		c.Bridges = []string{b}
		assert.NoError(t, c.Validate(), b)
	}
	bad := []string{
		"", "obfs4", "host.example.com:443 " + fingerprint, "192.0.2.7 " + fingerprint, "192.0.2.7:0",
		"snowflake 192.0.2.3:80 " + fingerprint, "obfs4 192.0.2.7:443 " + fingerprint,
		"obfs4 192.0.2.7:443 " + fingerprint + " cert=" + cert + "\nExitNodes SECRET",
		obfs4Line + " #SECRET", obfs4Line + ` "SECRET`, obfs4Line + " \\", obfs4Line + " proxy=socks5://192.0.2.1:1",
		"webtunnel [2001:db8::2]:443 " + fingerprint,
		"192.0.2.8:9001 SECRET",
	}
	for _, b := range bad {
		c := base
		c.Bridges = []string{b}
		err := c.Validate()
		assert.Error(t, err, "%q", b)
		if err != nil {
			assert.NotContains(t, err.Error(), "SECRET")
			assert.NotContains(t, err.Error(), "192.0.2")
		}
	}
	for name, c := range map[string]Config{
		"no bridges":    {DataDir: base.DataDir},
		"no data dir":   {Bridges: []string{vanillaLine}},
		"relative dir":  {Bridges: []string{vanillaLine}, DataDir: "tor"},
		"quoted dir":    {Bridges: []string{vanillaLine}, DataDir: base.DataDir + `"`},
		"relative tor":  {Bridges: []string{vanillaLine}, DataDir: base.DataDir, TorPath: "tor"},
		"relative pt":   {Bridges: []string{vanillaLine}, DataDir: base.DataDir, TransportPath: "lyrebird"},
		"negative wait": {Bridges: []string{vanillaLine}, DataDir: base.DataDir, BootstrapTimeout: -1},
	} {
		assert.Error(t, c.Validate(), name)
	}
}

func noDial(context.Context, string, string) (net.Conn, error) {
	panic("nothing may be dialled")
}

func TestMissingTor(t *testing.T) {
	cfg := config(t, programs(t, "lyrebird"))
	tp, pt := Detect(context.Background(), cfg)
	assert.ErrorIs(t, tp.Err, ErrTorNotInstalled)
	assert.Empty(t, tp.Path)
	assert.NoError(t, pt.Err)
	start := time.Now()
	c, err := New(cfg, noDial)
	assert.ErrorIs(t, err, ErrTorNotInstalled)
	assert.Nil(t, c)
	assert.Less(t, time.Since(start), time.Second)
}

func TestMissingBoth(t *testing.T) {
	cfg := config(t, programs(t))
	tp, pt := Detect(context.Background(), cfg)
	assert.ErrorIs(t, tp.Err, ErrTorNotInstalled)
	assert.ErrorIs(t, pt.Err, ErrTransportNotInstalled)
	_, err := New(cfg, noDial)
	assert.ErrorIs(t, err, ErrTorNotInstalled)
	assert.ErrorIs(t, err, ErrTransportNotInstalled, "both are reported")
}

func TestOnlyFixedLocationsAreSearched(t *testing.T) {
	bin := programs(t, "tor", "lyrebird")
	t.Setenv("PATH", bin)
	tp, pt := Detect(context.Background(), Config{})
	for _, p := range []Program{tp, pt} {
		assert.NotContains(t, p.Path, bin, "PATH was searched")
	}
	for _, path := range locations("tor", "lyrebird", "obfs4proxy") {
		assert.True(t, filepath.IsAbs(path), path)
	}
}

func TestTorWithoutTransport(t *testing.T) {
	bin := programs(t, "tor")
	cfg := config(t, bin)
	tp, pt := Detect(context.Background(), cfg)
	assert.NoError(t, tp.Err)
	assert.Equal(t, "0.0.0-fake", strings.TrimSuffix(tp.Version, "."))
	assert.ErrorIs(t, pt.Err, ErrTransportNotInstalled)
	_, err := New(cfg, noDial)
	assert.ErrorIs(t, err, ErrTransportNotInstalled)
	assert.False(t, errors.Is(err, ErrTorNotInstalled))

	c, err := New(config(t, bin, vanillaLine), noDial)
	require.NoError(t, err, "plain bridges need no transport program")
	require.NoError(t, c.Close())
}

func TestWebtunnelNeedsLyrebird(t *testing.T) {
	bin := programs(t, "tor", "obfs4proxy")
	cfg := config(t, bin, "webtunnel [2001:db8::2]:443 "+fingerprint+" url=https://front.example.com/p")
	cfg.TransportPath = filepath.Join(bin, exe("obfs4proxy"))
	_, err := New(cfg, noDial)
	assert.ErrorIs(t, err, ErrTransportNotInstalled)
	cfg.Bridges = []string{obfs4Line}
	c, err := New(cfg, noDial)
	require.NoError(t, err, "obfs4proxy is enough for obfs4")
	require.NoError(t, c.Close())
}

func TestBothPresent(t *testing.T) {
	cfg := config(t, programs(t, "tor", "lyrebird"))
	tp, pt := Detect(context.Background(), cfg)
	require.NoError(t, tp.Err)
	require.NoError(t, pt.Err)
	assert.Equal(t, "0.0.0-fake", pt.Version)
	assert.NotEmpty(t, tp.Path)
}

func TestWritableProgramRefused(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses Unix permissions")
	}
	for name, spoil := range map[string]func(bin string) string{
		"file writable by others": func(bin string) string {
			require.NoError(t, os.Chmod(filepath.Join(bin, "tor"), 0o757))
			return bin
		},
		"file writable by group": func(bin string) string {
			require.NoError(t, os.Chmod(filepath.Join(bin, "tor"), 0o775))
			return bin
		},
		"directory writable by others": func(bin string) string {
			require.NoError(t, os.Chmod(bin, 0o777))
			return bin
		},
		"link into a writable directory": func(bin string) string {
			safe := t.TempDir()
			require.NoError(t, os.Chmod(bin, 0o777))
			require.NoError(t, os.Symlink(filepath.Join(bin, "tor"), filepath.Join(safe, "tor")))
			require.NoError(t, os.Symlink(filepath.Join(bin, "lyrebird"), filepath.Join(safe, "lyrebird")))
			return safe
		},
	} {
		t.Run(name, func(t *testing.T) {
			bin := spoil(programs(t, "tor", "lyrebird"))
			// A group the test user is in but that is not the superuser's.
			if fi, err := os.Stat(filepath.Join(bin, "tor")); err == nil && name == "file writable by group" && groupID(fi) == 0 {
				t.Skip("files here belong to group 0")
			}
			cfg := config(t, bin)
			tp, _ := Detect(context.Background(), cfg)
			assert.ErrorIs(t, tp.Err, ErrUntrustedProgram)
			assert.Empty(t, tp.Version, "an untrusted program is not run")
			_, err := New(cfg, noDial)
			assert.ErrorIs(t, err, ErrUntrustedProgram)
		})
	}
}

// bridge is what stands at the bridge address: it takes a destination line and
// connects the stream there.
type fakeBridge struct {
	addr  string
	conns atomic.Int32
}

func startBridge(t *testing.T, silent bool) *fakeBridge {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { l.Close() })
	b := &fakeBridge{addr: l.Addr().String()}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			b.conns.Add(1)
			go func() {
				defer c.Close()
				if silent {
					_, _ = io.Copy(io.Discard, c)
					return
				}
				r := bufio.NewReader(c)
				dest, err := r.ReadString('\n')
				if err != nil {
					return
				}
				switch strings.TrimSpace(dest) {
				case "bootstrap":
					_, _ = c.Write([]byte("OK\n"))
				case "echo.invalid:7":
					_, _ = c.Write([]byte("OK\n"))
					_, _ = io.Copy(c, r)
				}
			}()
		}
	}()
	return b
}

// mapDial is the only route to the bridge: the configured address is in a
// documentation range, so a socket opened any other way reaches nothing.
type mapDial struct {
	to    string
	mu    sync.Mutex
	calls []string
}

func (m *mapDial) dial(ctx context.Context, network, address string) (net.Conn, error) {
	m.mu.Lock()
	m.calls = append(m.calls, network+" "+address)
	m.mu.Unlock()
	return (&net.Dialer{}).DialContext(ctx, network, m.to)
}

func (m *mapDial) seen() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.calls...)
}

func echo(t *testing.T, c *Client) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := c.DialContext(ctx, "tcp", "echo.invalid:7")
	require.NoError(t, err)
	defer conn.Close()
	require.NoError(t, conn.SetDeadline(time.Now().Add(10*time.Second)))
	msg := bytes.Repeat([]byte("caspian "), 4096)
	go func() { _, _ = conn.Write(msg) }()
	got := make([]byte, len(msg))
	_, err = io.ReadFull(conn, got)
	require.NoError(t, err)
	assert.True(t, bytes.Equal(msg, got))
}

// gone reports whether the fake tor recorded in dir has exited and been reaped.
func gone(t *testing.T, dir string) bool {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "fake-pid"))
	require.NoError(t, err)
	pid, err := strconv.Atoi(string(b))
	require.NoError(t, err)
	return !processExists(pid)
}

func left() string {
	buf := make([]byte, 1<<21)
	for _, g := range strings.Split(string(buf[:runtime.Stack(buf, true)]), "\n\n") {
		for _, mark := range []string{"tor.(*Client)", "tor.(*process)", "tor.(*loopback)", "os/exec."} {
			if strings.Contains(g, mark) {
				return g
			}
		}
	}
	return ""
}

func TestEchoCloseAndStartAgain(t *testing.T) {
	bin := programs(t, "tor", "lyrebird")
	for _, line := range []string{obfs4Line, vanillaLine} {
		b := startBridge(t, false)
		d := &mapDial{to: b.addr}
		cfg := config(t, bin, line)
		for range 2 {
			c, err := New(cfg, d.dial)
			require.NoError(t, err)
			echo(t, c)
			echo(t, c)
			conn, err := c.DialContext(context.Background(), "tcp", "echo.invalid:7")
			require.NoError(t, err)
			require.NoError(t, c.Close())
			require.NoError(t, c.Close())
			require.NoError(t, conn.SetDeadline(time.Now().Add(5*time.Second)))
			_, err = io.ReadAll(conn)
			var ne net.Error
			assert.False(t, errors.As(err, &ne) && ne.Timeout(), "the stream outlived Close")
			conn.Close()
			assert.True(t, gone(t, cfg.DataDir), "tor still runs")
			assert.NoFileExists(t, filepath.Join(cfg.DataDir, "torrc"), "it holds the proxy password")
			assert.Eventually(t, func() bool { return left() == "" }, 5*time.Second, 50*time.Millisecond, "%s", left())
			_, err = c.DialContext(context.Background(), "tcp", "echo.invalid:7")
			assert.Error(t, err)
		}
		address := strings.Fields(strings.TrimPrefix(line, "obfs4 "))[0]
		require.NotEmpty(t, d.seen())
		for _, call := range d.seen() {
			assert.Equal(t, "tcp "+address, call)
			assert.Contains(t, cfg.Endpoints(), strings.TrimPrefix(call, "tcp "))
		}
	}
}

func TestSilentBridge(t *testing.T) {
	cfg := config(t, programs(t, "tor", "lyrebird"))
	cfg.BootstrapTimeout = 3 * time.Second
	c, err := New(cfg, (&mapDial{to: startBridge(t, true).addr}).dial)
	require.NoError(t, err)
	defer c.Close()
	start := time.Now()
	_, err = c.DialContext(context.Background(), "tcp", "echo.invalid:7")
	require.Error(t, err)
	assert.Less(t, time.Since(start), 6*time.Second)
	assert.NotContains(t, err.Error(), "192.0.2")
	require.NoError(t, c.Close())
	assert.True(t, gone(t, cfg.DataDir))
}

func TestTorExits(t *testing.T) {
	cfg := config(t, programs(t, "tor", "lyrebird"))
	require.NoError(t, os.MkdirAll(cfg.DataDir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(cfg.DataDir, "fake-mode"), []byte("exit"), 0o600))
	d := &mapDial{to: startBridge(t, false).addr}
	c, err := New(cfg, d.dial)
	require.NoError(t, err)
	defer c.Close()
	_, err = c.DialContext(context.Background(), "tcp", "echo.invalid:7")
	require.Error(t, err)
	require.NoError(t, os.Remove(filepath.Join(cfg.DataDir, "fake-mode")))
	echo(t, c) // the next use starts it again
}

func TestTorRemovedAfterNew(t *testing.T) {
	cfg := config(t, programs(t, "tor", "lyrebird"))
	c, err := New(cfg, noDial)
	require.NoError(t, err)
	defer c.Close()
	require.NoError(t, os.Remove(cfg.TorPath))
	_, err = c.DialContext(context.Background(), "tcp", "echo.invalid:7")
	assert.ErrorIs(t, err, ErrTorNotInstalled)
}

func TestNoUDP(t *testing.T) {
	c, err := New(config(t, programs(t, "tor", "lyrebird")), noDial)
	require.NoError(t, err)
	defer c.Close()
	_, err = c.ListenPacket(context.Background())
	assert.ErrorIs(t, err, ErrNoUDP)
	_, err = c.DialContext(context.Background(), "udp", "192.0.2.1:53")
	assert.ErrorIs(t, err, ErrNoUDP)
}

func TestLoopbackProxyNeedsItsPassword(t *testing.T) {
	d := &mapDial{to: startBridge(t, false).addr}
	p, err := newLoopback(d.dial, []string{"192.0.2.7:443"})
	require.NoError(t, err)
	defer p.close()
	assert.True(t, strings.HasPrefix(p.addr, "127.0.0.1:"))
	assert.GreaterOrEqual(t, len(p.pass), 32)
	for name, auth := range map[string][2]string{"none": {}, "wrong password": {p.user, "wrong"}, "wrong user": {"wrong", p.pass}} {
		assert.Error(t, socksConnect(p.addr, auth[0], auth[1], "192.0.2.7:443"), name)
	}
	assert.Empty(t, d.seen())
	assert.NoError(t, socksConnect(p.addr, p.user, p.pass, "192.0.2.7:443"))
	assert.Equal(t, []string{"tcp 192.0.2.7:443"}, d.seen())
	// Nothing outside Endpoints: the caller has no route for it.
	assert.Error(t, socksConnect(p.addr, p.user, p.pass, "192.0.2.99:443"))
	assert.Equal(t, []string{"tcp 192.0.2.7:443"}, d.seen())
	require.NoError(t, p.close())
	assert.Error(t, socksConnect(p.addr, p.user, p.pass, "192.0.2.7:443"))
}
