// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"unicode"
)

// The rule under test: a pasted config must not name a file on this computer,
// make the engine listen, or hide such a setting behind the spelling of a key.

const (
	testRealityKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	testInlineCert = `{"usage":"verify","certificate":["-----BEGIN CERTIFICATE-----","AAAA","-----END CERTIFICATE-----"]}`
)

// keySpellings are the ways one JSON key can be written and still be read as
// that key by encoding/json.
func keySpellings(key string) map[string]string {
	mixed := []rune(key)
	for i := range mixed {
		if i%2 == 0 {
			mixed[i] = unicode.ToUpper(mixed[i])
		}
	}
	m := map[string]string{
		"plain":   key,
		"lower":   strings.ToLower(key),
		"upper":   strings.ToUpper(key),
		"mixed":   string(mixed),
		"escaped": fmt.Sprintf(`\u%04x`, key[0]) + key[1:],
	}
	if i := strings.IndexAny(key, "sS"); i >= 0 {
		m["long s"] = key[:i] + "\u017f" + key[i+1:]
		m["escaped long s"] = key[:i] + `\u017f` + key[i+1:]
	}
	if i := strings.IndexAny(key, "kK"); i >= 0 {
		m["kelvin"] = key[:i] + "\u212a" + key[i+1:]
	}
	return m
}

// localSetting is one setting the box refuses, at one depth. stream takes the
// member (`"key":value`) and returns the streamSettings object holding it.
type localSetting struct {
	name, key, value string
	stream           func(member string) string
}

func tlsStream(member string) string {
	return `{"network":"tcp","security":"tls","tlsSettings":{"serverName":"example.invalid",` + member + `}}`
}

func realityStream(member string) string {
	return `{"network":"tcp","security":"reality","realitySettings":{"serverName":"example.invalid","publicKey":"` +
		testRealityKey + `","fingerprint":"chrome",` + member + `}}`
}

// download wraps a stream as the download leg of an XHTTP stream, either
// directly or through "extra".
func download(extra bool, inner string) string {
	leg := `"downloadSettings":{"address":"192.0.2.11","port":443,` + strings.TrimPrefix(inner, "{")
	if extra {
		leg = `"extra":{` + leg + `}`
	}
	return `{"network":"xhttp","security":"tls","tlsSettings":{"serverName":"example.invalid"},"xhttpSettings":{"path":"/",` + leg + `}}`
}

func realmStream(member string) string {
	return `{"network":"hysteria","security":"tls","finalmask":{"udp":[{"type":"realm","settings":{` +
		`"url":"realm://token@192.0.2.12/id","stunServers":["192.0.2.13:3478"],"tlsConfig":{` + member + `}}}]}}`
}

func xdnsStream(member string) string {
	return `{"network":"kcp","finalmask":{"udp":[{"type":"xdns","settings":{"resolvers":[{"addrs":["192.0.2.14"],"tlsConfig":{` +
		member + `}}]}}]}}`
}

func localSettings() []localSetting {
	keylog, cert := `"/nonexistent/key.log"`, `"/nonexistent/file.pem"`
	wrapCert := func(inner func(string) string) func(string) string {
		return func(m string) string { return inner(`"certificates":[{` + m + `}]`) }
	}
	return []localSetting{
		{"tls", "masterKeyLog", keylog, tlsStream},
		{"reality", "masterKeyLog", keylog, realityStream},
		{"download", "masterKeyLog", keylog, func(m string) string { return download(false, tlsStream(m)) }},
		{"extra download", "masterKeyLog", keylog, func(m string) string { return download(true, tlsStream(m)) }},
		{"extra download reality", "masterKeyLog", keylog, func(m string) string { return download(true, realityStream(m)) }},
		{"extra twice", "masterKeyLog", keylog, func(m string) string { return download(true, download(true, tlsStream(m))) }},
		{"realm", "masterKeyLog", keylog, realmStream},
		{"xdns", "masterKeyLog", keylog, xdnsStream},
		{"tls", "certificateFile", cert, wrapCert(tlsStream)},
		{"tls", "keyFile", cert, wrapCert(tlsStream)},
		{"extra download", "certificateFile", cert, wrapCert(func(m string) string { return download(true, tlsStream(m)) })},
		{"extra download", "keyFile", cert, wrapCert(func(m string) string { return download(true, tlsStream(m)) })},
		{"realm", "certificateFile", cert, wrapCert(realmStream)},
		{"xdrive", "service", `"local"`, func(m string) string {
			return `{"network":"xdrive","xdriveSettings":{"remoteFolder":"/nonexistent/dir",` + m + `}}`
		}},
		{"xdrive in download", "service", `"local"`, func(m string) string {
			return download(true, `{"network":"xdrive","xdriveSettings":{"remoteFolder":"/nonexistent/dir",`+m+`}}`)
		}},
		{"port mapping", "enabled", `true`, func(m string) string {
			return strings.Replace(realmStream(`"serverName":"example.invalid"`), `"tlsConfig":`, `"portMapping":{`+m+`},"tlsConfig":`, 1)
		}},
		{"filter", "blockedSourceIPs", `["ext:some.dat:code"]`, func(m string) string {
			return `{"network":"tcp","finalmask":{"tcp":[{"type":"filter","settings":{` + m + `}}]}}`
		}},
		{"filter", "allowedSourceIPs", `["!ext-ip:some.dat:code"]`, func(m string) string {
			return `{"network":"tcp","finalmask":{"tcp":[{"type":"filter","settings":{` + m + `}}]}}`
		}},
	}
}

func vlessOutbound(settings, stream string) string {
	if settings == "" {
		settings = `{"address":"192.0.2.10","port":443,"id":"` + fakeUUID + `","encryption":"none"}`
	}
	return `{"tag":"proxy","protocol":"vless","settings":` + settings + `,"streamSettings":` + stream + `}`
}

// jsonPaths is every import path that takes a full JSON outbound.
func jsonPaths(outbound string) map[string]string {
	doc := customConfig("x", outbound)
	return map[string]string{"object": doc, "array": "[" + doc + "]"}
}

// linkPaths puts the "extra" or "fm" member of a stream into share links.
func linkPaths(param, value string) map[string]string {
	q := url.Values{"type": {"xhttp"}, "security": {"tls"}, "sni": {"example.invalid"}, "path": {"/"}, param: {value}}
	if param == "fm" {
		q.Set("type", "tcp")
	}
	vless := "vless://" + fakeUUID + "@192.0.2.10:443?encryption=none&" + q.Encode()
	return map[string]string{
		"vless":  vless,
		"vmess":  "vmess://" + fakeUUID + "@192.0.2.10:443?" + q.Encode(),
		"trojan": "trojan://" + fakePassword + "@192.0.2.10:443?" + q.Encode(),
		"base64": base64.StdEncoding.EncodeToString([]byte(vless)),
	}
}

func refused(t *testing.T, raw string) {
	t.Helper()
	l, err := Parse(raw)
	if err == nil {
		b, _ := l.XrayConfig()
		t.Errorf("accepted; engine document: %s", b)
		return
	}
	if strings.Contains(err.Error(), "nonexistent") {
		t.Errorf("the error quotes the pasted text: %v", err)
	}
}

func TestPastedJSONMustNotNameLocalThings(t *testing.T) {
	for _, s := range localSettings() {
		for spelling, key := range keySpellings(s.key) {
			member := `"` + key + `":` + s.value
			for path, raw := range jsonPaths(vlessOutbound("", s.stream(member))) {
				t.Run(s.name+"/"+s.key+"/"+spelling+"/"+path, func(t *testing.T) { refused(t, raw) })
			}
		}
	}
}

// A repeated key must not hide the value behind it.
func TestPastedJSONDuplicateKeysAreAllChecked(t *testing.T) {
	for name, stream := range map[string]string{
		"harmless last":     tlsStream(`"masterKeyLog":"/nonexistent/a","masterKeyLog":""`),
		"harmless first":    tlsStream(`"masterKeyLog":"none","MasterKeyLog":"/nonexistent/a"`),
		"repeated settings": `{"security":"tls","tlsSettings":{"masterKeyLog":"/nonexistent/a"},"tlsSettings":{"serverName":"example.invalid"}}`,
		"repeated service":  `{"network":"xdrive","xdriveSettings":{"service":"local","service":"s3"}}`,
		"non-ASCII key":     tlsStream(`"ſomething":"x"`),
	} {
		t.Run(name, func(t *testing.T) { refused(t, customConfig("x", vlessOutbound("", stream))) })
	}
}

func TestPastedJSONMustNotOpenAReverseTunnel(t *testing.T) {
	flat := `{"address":"192.0.2.10","port":443,"id":"` + fakeUUID + `","encryption":"none",%s:{"tag":"in"}}`
	vnext := `{"vnext":[{"address":"192.0.2.10","port":443,"users":[{"id":"` + fakeUUID + `","encryption":"none",%s:{"tag":"in"}}]}]}`
	for spelling, key := range keySpellings("reverse") {
		for form, settings := range map[string]string{"flat": flat, "vnext": vnext} {
			t.Run(form+"/"+spelling, func(t *testing.T) {
				refused(t, customConfig("x", vlessOutbound(strings.Replace(settings, "%s", `"`+key+`"`, 1), tlsStream(`"alpn":["h2"]`))))
			})
		}
	}
}

func TestShareLinkParametersMustNotNameLocalThings(t *testing.T) {
	key := func(k string) string { return `"` + k + `":"/nonexistent/key.log"` }
	for spelling, k := range keySpellings("masterKeyLog") {
		extra := `{"downloadSettings":{"address":"192.0.2.11","port":443,` + strings.TrimPrefix(tlsStream(key(k)), "{") + `}`
		for path, raw := range linkPaths("extra", extra) {
			t.Run("extra/"+spelling+"/"+path, func(t *testing.T) { refused(t, raw) })
		}
		fm := `{"udp":[{"type":"realm","settings":{"url":"realm://token@192.0.2.12/id","stunServers":["192.0.2.13:3478"],"tlsConfig":{` + key(k) + `}}}]}`
		for path, raw := range linkPaths("fm", fm) {
			t.Run("fm/"+spelling+"/"+path, func(t *testing.T) { refused(t, raw) })
		}
	}
}

// Empty values mean nothing, panels write them, and certificates given inline
// are not files.
func TestPastedConfigKeepsHarmlessValues(t *testing.T) {
	for name, stream := range map[string]string{
		"empty tls":     tlsStream(`"masterKeyLog":"","certificates":[]`),
		"none":          tlsStream(`"masterKeyLog":"none"`),
		"null":          tlsStream(`"masterKeyLog":null`),
		"empty reality": realityStream(`"masterKeyLog":""`),
		"inline cert":   tlsStream(`"certificates":[` + strings.Replace(testInlineCert, `{`, `{"certificateFile":"","keyFile":"",`, 1) + `]`),
		"header names":  `{"network":"ws","security":"tls","wsSettings":{"headers":{"reverse":"a","keyFile":""}}}`,
		"geoip filter":  `{"network":"tcp","finalmask":{"tcp":[{"type":"filter","settings":{"blockedSourceIPs":["192.0.2.0/24"]}}]}}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(customConfig("x", vlessOutbound("", stream))); err != nil {
				t.Errorf("refused: %v", err)
			}
		})
	}
	t.Run("link extra", func(t *testing.T) {
		extra := `{"downloadSettings":{"address":"192.0.2.11","port":443,` + strings.TrimPrefix(tlsStream(`"masterKeyLog":""`), "{") + `}`
		if _, err := Parse(linkPaths("extra", extra)["vless"]); err != nil {
			t.Errorf("refused: %v", err)
		}
	})
}

func TestLocalSettingError(t *testing.T) {
	_, err := Parse(customConfig("x", vlessOutbound("", tlsStream(`"masterKeyLog":"/nonexistent/a"`))))
	if !errors.Is(err, ErrUnsupportedSetting) {
		t.Errorf("err = %v, want ErrUnsupportedSetting", err)
	}
}
