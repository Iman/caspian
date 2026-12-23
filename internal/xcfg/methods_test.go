// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package xcfg

import (
	"encoding/base64"
	"net/netip"
	"strings"
	"testing"

	"caspianbyoc.org/caspian/internal/engine"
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
