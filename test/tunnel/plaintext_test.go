// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tunnel

// VLESS and Trojan to a public server without TLS or REALITY, which xray-core's
// loader refuses and internal/engine loads all the same (plaintext.go there).
// The server's documentation address stands for the loopback server, so a dial
// to anything else, the loader's placeholder among them, reaches nothing and is
// recorded.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"testing"

	"caspianbyoc.org/caspian/internal/engine"
	"caspianbyoc.org/caspian/internal/link"
	"caspianbyoc.org/caspian/internal/xcfg"

	xnet "github.com/xtls/xray-core/common/net"
)

const plainServerName = "proxy.example.com"

// plainClient builds the appliance's document for a link to address. No import
// path makes a Trojan without TLS (link.requireTLSForTrojan), so for Trojan the
// TLS the importer added is taken out of the finished document.
func plainClient(t *testing.T, protocol, network, address string, socksPort int) []byte {
	t.Helper()
	secret := credVLess
	if protocol == "trojan" {
		secret = credTrojan
	}
	q := "security=none&type=" + network
	if protocol == "vless" {
		q += "&encryption=none"
	}
	if network == "ws" {
		q += "&path=%2Fcaspian-ws"
	}
	l, err := link.Parse(fmt.Sprintf("%s://%s@%s:443?%s#plain", protocol, secret, address, q))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := l.Unencrypted(), protocol == "vless"; got != want {
		t.Fatalf("%s: unencrypted is %v", protocol, got)
	}
	o := xcfg.Defaults()
	o.Link = l
	o.TUN.Disabled = true
	o.SOCKS.Listen, o.SOCKS.Port = "127.0.0.1", uint16(socksPort)
	if address == plainServerName {
		o.PinnedServer = []netip.Addr{netip.MustParseAddr("192.0.2.77")}
	}
	doc, err := xcfg.Build(o)
	if err != nil {
		t.Fatal(err)
	}
	if protocol != "trojan" {
		return doc
	}
	var d map[string]any
	if err := json.Unmarshal(doc, &d); err != nil {
		t.Fatal(err)
	}
	stream := d["outbounds"].([]any)[0].(map[string]any)["streamSettings"].(map[string]any)
	delete(stream, "security")
	delete(stream, "tlsSettings")
	doc, err = json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestUnencryptedPublicServersCarryTraffic(t *testing.T) {
	for _, protocol := range []string{"vless", "trojan"} {
		for _, network := range []string{"raw", "ws"} {
			for _, address := range []string{"192.0.2.77", plainServerName} {
				t.Run(protocol+" "+network+" "+address, func(t *testing.T) {
					token := newToken(t, "plain")
					origin := startEndpoint(t, token)
					server := startXrayServer(t, func(port int) string {
						settings := fmt.Sprintf(`{"clients":[{"id":%q}],"decryption":"none"}`, credVLess)
						if protocol == "trojan" {
							settings = fmt.Sprintf(`{"clients":[{"password":%q}]}`, credTrojan)
						}
						stream := ""
						if network == "ws" {
							stream = `,"streamSettings":{"network":"ws","wsSettings":{"path":"/caspian-ws"}}`
						}
						return serverConfig(fmt.Sprintf(`{"tag":"in","listen":"127.0.0.1","port":%d,"protocol":%q,"settings":%s%s}`,
							port, protocol, settings, stream), origin.port)
					})
					d := &rewritingDialer{
						from: xnet.TCPDestination(xnet.ParseAddress("192.0.2.77"), 443),
						to:   xnet.TCPDestination(xnet.ParseAddress("127.0.0.1"), xnet.Port(server)),
					}
					systemDialer.rewriting.Store(d)
					t.Cleanup(func() { systemDialer.rewriting.Store(nil) })

					e := engine.New()
					port, err := startOnLoopbackPort(t, func(port int) error {
						return e.Start(context.Background(), plainClient(t, protocol, network, address, port))
					})
					if err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() { _ = e.Stop() })
					body, err := socksGet(fmt.Sprintf("127.0.0.1:%d", port), originHost, 80, "/", carryTimeout)
					if err != nil || body != token {
						t.Fatalf("did not carry: %q %v\n%v", body, err, e.Logs())
					}
					d.mu.Lock()
					defer d.mu.Unlock()
					// The test server is in this process and reaches its origin
					// through the same dialer; nothing else may be dialled.
					fromServer := fmt.Sprintf("127.0.0.1:%d", origin.port)
					for _, dialled := range d.elsewhere {
						if dialled != fromServer {
							t.Fatalf("a dial went to %s", dialled)
						}
					}
					if d.used == 0 {
						t.Fatal("the server's own address was never dialled")
					}
				})
			}
		}
	}
}
