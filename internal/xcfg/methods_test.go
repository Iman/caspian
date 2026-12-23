// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package xcfg

import (
	"encoding/base64"
	"errors"
	"net/netip"
	"strings"
	"testing"

	"caspianbyoc.org/caspian/internal/engine"
	"caspianbyoc.org/caspian/internal/methods"
)

// The whole appliance document, with the server pinned as the privileged side
// pins it, is one the engine accepts for each of the newer methods.
func TestNewMethodsBuildADocumentTheEngineAccepts(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))
	conf := "[Interface]\nPrivateKey = " + key + "\nAddress = 10.66.0.2/32\n[Peer]\nPublicKey = " + key +
		"\nAllowedIPs = 0.0.0.0/0\nEndpoint = wg.example.invalid:51820\n"
	for name, raw := range map[string]string{
		"wireguard": conf,
		"amneziawg": strings.Replace(conf, "[Peer]", "Jc = 3\nJmin = 1\nJmax = 2\n[Peer]", 1),
		"tuic":      "tuic://11111111-2222-4333-8444-555555555555:p@wg.example.invalid:443",
		"anytls":    "anytls://p@wg.example.invalid:443",
	} {
		o := Defaults()
		o.Link = mustParse(t, raw)
		o.PinnedServer = []netip.Addr{netip.MustParseAddr("192.0.2.1")}
		doc, err := Build(o)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := engine.Validate(doc); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if name == "wireguard" {
			// The engine would otherwise look names up with Cloudflare.
			compact := strings.Join(strings.Fields(string(doc)), "")
			want := `"remoteDNS":["` + strings.Join(DefaultResolvers(), `","`) + `"]`
			if !strings.Contains(compact, want) {
				t.Errorf("the wireguard outbound does not name this box's resolvers: %s", doc)
			}
		}
		for _, want := range []string{`"protocol": "` + name + `"`, `"domainStrategy": "ForceIP"`, `"full:wg.example.invalid"`} {
			if !strings.Contains(string(doc), want) {
				t.Errorf("%s: the document lacks %s", name, want)
			}
		}
	}
}

// The methods that are clients of their own, and the resolvers behind those
// that carry TCP only.
func TestClientMethodsBuildADocumentTheEngineAccepts(t *testing.T) {
	methods.SetTorDataDir(t.TempDir())
	tcpOnly := map[string]bool{"shadowtls": true, "naive": true, "dnstunnel": true, "tor": true}
	for name, raw := range map[string]string{
		"shadowtls": `{"outbounds":[{"protocol":"shadowtls","settings":{"address":"wg.example.invalid","port":443,"version":3,"password":"p","serverName":"a.example.invalid","method":"aes-128-gcm","key":"k"}}]}`,
		"naive":     "naive+https://u:p@wg.example.invalid",
		"mieru":     "mierus://u:p@wg.example.invalid?port=2000&protocol=TCP",
		"juicity":   "juicity://11111111-2222-4333-8444-555555555555:p@wg.example.invalid:443",
		"hysteria1": "hysteria://wg.example.invalid:443?upmbps=1&downmbps=1",
		"dnstunnel": `{"dnstunnel":{"domain":"t.example.com","publicKey":"1111111111111111111111111111111111111111111111111111111111111111","transport":"dot","resolver":"wg.example.invalid:853"}}`,
		"ssr":       "ssr://d2cuZXhhbXBsZS5pbnZhbGlkOjg4ODg6b3JpZ2luOm5vbmU6cGxhaW46Y0hj",
		"tor":       "webtunnel 192.0.2.3:443 url=https://wg.example.invalid/path",
	} {
		o := Defaults()
		o.Link = mustParse(t, raw)
		o.PinnedServer = []netip.Addr{netip.MustParseAddr("192.0.2.1")}
		doc, err := Build(o)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := engine.Validate(doc); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, want := range []string{`"protocol": "` + name + `"`, `"domainStrategy": "ForceIP"`, `"full:wg.example.invalid"`} {
			if !strings.Contains(string(doc), want) {
				t.Errorf("%s: the document lacks %s: %s", name, want, doc)
			}
		}
		if got := strings.Contains(string(doc), `"tcp://9.9.9.9:53"`); got != tcpOnly[name] {
			t.Errorf("%s: resolvers over TCP is %v, want %v", name, got, tcpOnly[name])
		}
	}
}

// Several hosts each get their own addresses, and one the resolver strategy
// could never use is refused.
func TestPinnedHostsNameEachHostsOwnAddresses(t *testing.T) {
	o := Defaults()
	o.Link = mustParse(t, "webtunnel 192.0.2.3:443 url=https://a.example.invalid/\nmeek_lite 192.0.2.4:80 url=https://x.example.com/ front=B.example.invalid")
	o.PinnedHosts = map[string][]netip.Addr{
		"a.example.invalid": {netip.MustParseAddr("192.0.2.10")},
		"B.example.invalid": {netip.MustParseAddr("192.0.2.11")},
		"192.0.2.3":         {netip.MustParseAddr("192.0.2.3")},
	}
	doc, err := Build(o)
	if err != nil {
		t.Fatal(err)
	}
	compact := strings.Join(strings.Fields(string(doc)), "")
	want := `"hosts":{"full:a.example.invalid":["192.0.2.10"],"full:b.example.invalid":["192.0.2.11"]}`
	if !strings.Contains(compact, want) {
		t.Fatalf("the document lacks %s: %s", want, doc)
	}
	o.PinnedHosts["a.example.invalid"] = []netip.Addr{netip.MustParseAddr("2001:db8::1")}
	o.DNS.Strategy = QueryUseIPv4
	if _, err := Build(o); !errors.Is(err, ErrPinnedServerFamily) {
		t.Fatalf("a host with no usable address: %v", err)
	}
}
