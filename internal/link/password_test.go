// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

// passwordOf reads the trojan password or the hysteria2 auth back out of the
// document the engine is given.
func passwordOf(t *testing.T, l *Link) string {
	t.Helper()
	var d struct {
		Outbounds []struct {
			Settings       struct{ Password string }
			StreamSettings struct {
				HysteriaSettings struct{ Auth string }
			}
		}
	}
	if err := json.Unmarshal([]byte(documentOf(t, l)), &d); err != nil {
		t.Fatal(err)
	}
	return d.Outbounds[0].Settings.Password + d.Outbounds[0].StreamSettings.HysteriaSettings.Auth
}

// The vendored parser decodes a trojan or hysteria2 password a second time, so
// a "+" came out as a space however it had been written.
func TestPastedLinkPasswordsKeepTheirPlus(t *testing.T) {
	for written, want := range map[string]string{
		"a+b":       "a+b",
		"a%2Bb":     "a+b",
		"a%20b":     "a b",
		"a%25b":     "a%b",
		"a%252Bb":   "a%2Bb",
		"a%2541%2B": "a%41+",
		"a:b+c":     "a:b+c",
	} {
		for _, scheme := range []string{"trojan", "hysteria2", "hy2"} {
			raw := scheme + "://" + written + "@" + fakeHost + ":443#n"
			for name, text := range map[string]string{
				"one link":    raw,
				"second line": "vless://" + fakeUUID + "@192.0.2.5:443?security=tls#a\n" + raw,
				"base64 list": base64.StdEncoding.EncodeToString([]byte(raw)),
				"mixed list":  "anytls://pw@192.0.2.6:443\n" + raw,
			} {
				i := 0
				if name == "second line" {
					i = 1
				}
				l, _, err := Select(text, i)
				if err != nil {
					t.Errorf("%s %s %s: %v", scheme, written, name, err)
					continue
				}
				if got := passwordOf(t, l); got != want {
					t.Errorf("%s %s %s: password %q, want %q", scheme, written, name, got, want)
				}
			}
		}
	}
}

// A Clash profile gives the password as it is, so there is nothing to undo.
func TestClashPasswordsAreAsWritten(t *testing.T) {
	for _, kind := range []string{"trojan", "hysteria2"} {
		for _, password := range []string{"a+b", "a%2Bb", "a b", "a%b"} {
			l, err := Parse("proxies:\n  - {name: n, type: " + kind + ", server: 192.0.2.1, port: 443, password: \"" + password + "\"}\n")
			if err != nil {
				t.Fatalf("%s: %v", kind, err)
			}
			if got := passwordOf(t, l); got != password {
				t.Errorf("Clash %s: password %q, want %q", kind, got, password)
			}
		}
	}
}
