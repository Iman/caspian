// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package panel

import (
	"net/url"
	"strings"
	"testing"
)

// An unencrypted config is stored, and the page says what it shows the
// internet provider, in the reader's language. An encrypted one says nothing.
func TestAnUnencryptedConfigIsStoredWithAWarning(t *testing.T) {
	const id = "11111111-2222-4333-8444-555555555555"
	for raw, warned := range map[string]bool{
		"vless://" + id + "@192.0.2.1:443?security=none":     true,
		"vless://" + id + "@a.example.com:443?type=ws":       true,
		"socks://dXNlcjpwdw==@192.0.2.1:1080":                true,
		"vless://" + id + "@192.0.2.1:443?security=tls":      false,
		"trojan://not-a-real-password@a.example.com:443":     false,
		"vless://" + id + "@10.0.0.1:443?security=none":      false,
		"anytls://not-a-real-password@a.example.invalid:443": false,
	} {
		h := newHarness(t)
		h.setup(testPassword)
		h.useEnglish()
		h.postForm("/config", url.Values{"csrf": {h.tokenOn("/")}, "config": {raw}})
		if !h.store.Proxy().IsConfigured() {
			t.Fatalf("%s was not stored", raw)
		}
		for _, lang := range []Lang{LangEN, LangFA} {
			_, body := h.get("/?lang=" + string(lang))
			if got := strings.Contains(body, T(lang, MsgUnencryptedNote)); got != warned {
				t.Errorf("%s in %s: warning shown is %v, want %v", raw, lang, got, warned)
			}
		}
	}
}

// The DPI controls rewrite a TLS handshake, so they are refused beside such a
// config, and the refusal says so.
func TestDPIControlsAreRefusedForAnUnencryptedConfig(t *testing.T) {
	h := newHarness(t)
	h.setup(testPassword)
	h.useEnglish()
	h.postForm("/config", url.Values{"csrf": {h.tokenOn("/")}, "config": {"vless://11111111-2222-4333-8444-555555555555@192.0.2.1:443?security=none"}})
	h.postForm("/sni", url.Values{"csrf": {h.tokenOn("/")}, "spoof_sni": {"cover.example.com"}})
	_, body := h.get("/")
	if !strings.Contains(body, T(LangEN, MsgSNISpoofUnsupported)) {
		t.Error("no refusal on the page")
	}
	if h.store.Proxy().SpoofSNI.Reveal() != "" {
		t.Error("the name was saved")
	}
}
