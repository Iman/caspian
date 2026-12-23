// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

import (
	"testing"

	"caspianbyoc.org/caspian/internal/engine"
)

func TestUnencryptedNamesTheConfigsAnyoneCanRead(t *testing.T) {
	vless := "vless://" + fakeUUID + "@"
	for name, c := range map[string]struct {
		raw  string
		want bool
	}{
		"vless by address":      {vless + "192.0.2.1:443?security=none&encryption=none", true},
		"vless by name":         {vless + "proxy.example.com:443?type=ws", true},
		"vless on the LAN":      {vless + "10.0.0.1:443?security=none", false},
		"vless to a local name": {vless + "nas.local:443?security=none", false},
		"vless with TLS":        {vless + "192.0.2.1:443?security=tls", false},
		"vless with REALITY":    {vlessRealityLink(), false},
		"trojan is given TLS":   {"trojan://p@192.0.2.1:443?security=none", false},
		"socks":                 {"socks://dXNlcjpwdw==@192.0.2.1:1080", true},
		"socks on the LAN":      {"socks://dXNlcjpwdw==@192.168.1.2:1080", false},
		"ssr with no cipher":    {ssrURI("192.0.2.1:8388:origin:none:plain:"+b64url("p"), ""), true},
		"ssr with a cipher":     {goodSSR(), false},
		"shadowsocks":           {"ss://YWVzLTI1Ni1nY206cHc=@192.0.2.1:443", false},
		"a tunnel of its own":   {"192.0.2.8:9001", false},
		"a pasted trojan":       {`{"outbounds":[{"protocol":"trojan","settings":{"address":"192.0.2.1","port":443,"password":"p"}}]}`, false},
	} {
		if got := mustParse(t, c.raw).Unencrypted(); got != c.want {
			t.Errorf("%s: unencrypted is %v, want %v", name, got, c.want)
		}
	}
}

// What the panel warns about, the engine still takes.
func TestAnUnencryptedConfigIsAcceptedByTheEngine(t *testing.T) {
	for _, raw := range []string{
		"vless://" + fakeUUID + "@192.0.2.1:443?security=none",
		"vless://" + fakeUUID + "@proxy.example.com:443?type=ws&path=%2Fx",
	} {
		doc, err := mustParse(t, raw).XrayConfig()
		if err != nil {
			t.Fatal(err)
		}
		if err := engine.Validate(doc); err != nil {
			t.Fatalf("%v", err)
		}
	}
}
