// SPDX-License-Identifier: AGPL-3.0-or-later

package tunnel

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/transport/internet/reality"
)

// REALITY has its own local TLS target. Only the authenticated tunnel server
// knows the test origin, which carry checks using a fresh request token.
func TestRealityLoopback(t *testing.T) {
	cover := httptest.NewUnstartedServer(http.NotFoundHandler())
	cover.Config.ErrorLog = log.New(io.Discard, "", 0)
	cover.EnableHTTP2 = true
	cover.TLS = &tls.Config{MinVersion: tls.VersionTLS13}
	cover.StartTLS()
	t.Cleanup(cover.Close)
	for _, network := range []string{"tcp", "xhttp"} {
		t.Run(network, func(t *testing.T) {
			key, err := ecdh.X25519().GenerateKey(rand.Reader)
			if err != nil {
				t.Fatal(err)
			}
			var id [8]byte
			if _, err := rand.Read(id[:]); err != nil {
				t.Fatal(err)
			}
			sid := hex.EncodeToString(id[:])
			p := protocolCase{
				name: "vless reality " + network, scheme: "vless", secret: credVLess, wrongSecret: wrongUUID,
				inbound: func(port int, _ serverCert) string {
					return fmt.Sprintf(`{"listen":"127.0.0.1","port":%d,"protocol":"vless","settings":{"clients":[{"id":%q}],"decryption":"none"},"streamSettings":{"network":%q,"security":"reality","realitySettings":{"target":%q,"serverNames":["example.invalid"],"privateKey":%q,"shortIds":[%q]}}}`, port, credVLess, network, cover.Listener.Addr().String(), base64.RawURLEncoding.EncodeToString(key.Bytes()), sid)
				},
				shareLink: func(port int, secret, _ string) string {
					return fmt.Sprintf("vless://%s@127.0.0.1:%d?encryption=none&type=%s&security=reality&sni=example.invalid&fp=chrome&pbk=%s&sid=%s", secret, port, network, base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()), sid)
				},
			}
			if err := carry(t, p, attempt{startTunnel: true}); err != nil {
				t.Fatalf("REALITY traffic failed: %v", err)
			}
			if err := carry(t, p, attempt{startTunnel: true, clientSecret: p.wrongSecret, expectRejection: true, timeout: blockedTimeout}); err != nil {
				t.Fatalf("wrong client identity check: %v", err)
			}
		})
	}
}

// Wait for the first handshake byte so this tests cancellation during setup.
func TestRealityCancelledSetup(t *testing.T) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	client, peer := net.Pipe()
	defer client.Close()
	defer peer.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := reality.UClient(client, &reality.Config{Fingerprint: "chrome", PublicKey: key.PublicKey().Bytes(), ServerName: "example.invalid"}, ctx, xnet.TCPDestination(xnet.LocalHostIP, 443))
		done <- err
	}()
	peer.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, err := peer.Read(make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("unexpected handshake result: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("handshake still blocked after cancellation")
	}
}
