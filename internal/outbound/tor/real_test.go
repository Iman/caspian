// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRealTorUsesTheProxy runs a real tor and lyrebird with the network shut
// off, and shows that each bridge kind asks the loopback proxy for its
// connection, so DialFunc carries it. Run the test binary inside a sandbox that
// allows loopback only (on macOS, sandbox-exec), with CASPIAN_TOR_BIN and
// CASPIAN_TOR_TRANSPORT naming the programs and CASPIAN_TOR_OFFLINE=1.
func TestRealTorUsesTheProxy(t *testing.T) {
	if os.Getenv("CASPIAN_TOR_OFFLINE") != "1" {
		t.Skip("set CASPIAN_TOR_OFFLINE=1 and run inside a loopback-only sandbox")
	}
	// Refuse to start tor if a packet could leave.
	if c, err := net.Dial("udp", "192.0.2.1:9"); err == nil {
		_, err = c.Write([]byte{0})
		c.Close()
		require.Error(t, err, "the network is not shut off")
	}
	sink, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer sink.Close()
	go func() {
		for {
			c, err := sink.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				_ = c.SetDeadline(time.Now().Add(3 * time.Second))
				_, _ = io.Copy(io.Discard, c)
			}()
		}
	}()
	raw := make([]byte, 52)
	_, _ = rand.Read(raw)
	realCert := base64.RawStdEncoding.EncodeToString(raw)
	for _, k := range []struct{ name, line, want string }{
		{"plain", "192.0.2.8:9001 " + fingerprint, "tcp 192.0.2.8:9001"},
		{"obfs4", "obfs4 192.0.2.7:443 " + fingerprint + " cert=" + realCert + " iat-mode=0", "tcp 192.0.2.7:443"},
		{"webtunnel", "webtunnel [2001:db8::2]:443 " + fingerprint + " url=https://webtunnel.invalid/path ver=0.0.1", "tcp webtunnel.invalid:443"},
		{"meek_lite", "meek_lite 192.0.2.18:80 " + fingerprint + " url=https://meek.invalid/ front=front.invalid", "tcp front.invalid:443"},
	} {
		t.Run(k.name, func(t *testing.T) {
			cfg := Config{Bridges: []string{k.line}, DataDir: t.TempDir() + "/tor data",
				TorPath: os.Getenv("CASPIAN_TOR_BIN"), TransportPath: os.Getenv("CASPIAN_TOR_TRANSPORT"),
				BootstrapTimeout: 20 * time.Second}
			found, transport := Detect(context.Background(), cfg)
			require.NoError(t, found.Err)
			require.NoError(t, transport.Err)
			t.Logf("tor %s, transport %s", found.Version, transport.Version)
			d := &mapDial{to: sink.Addr().String()}
			c, err := New(cfg, d.dial)
			require.NoError(t, err)
			defer c.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
			defer cancel()
			dialled := make(chan error, 1)
			go func() { _, err := c.DialContext(ctx, "tcp", "echo.invalid:7"); dialled <- err }()
			assert.Eventually(t, func() bool { return len(d.seen()) > 0 }, 20*time.Second, 100*time.Millisecond, "nothing reached the proxy")
			p := c.running
			cancel()
			err = <-dialled
			require.ErrorIs(t, err, ErrBootstrap)
			require.NotEmpty(t, p.socksAddr(), "tor did not report its SOCKS port")
			for _, call := range d.seen() {
				assert.Equal(t, k.want, call)
				assert.Contains(t, cfg.Endpoints(), strings.TrimPrefix(call, "tcp "))
			}
			assert.False(t, strings.Contains(err.Error(), "192.0.2"))
			require.NoError(t, c.Close())
			select {
			case <-p.done:
			default:
				t.Fatal("tor still runs")
			}
		})
	}
}
