// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

import (
	"errors"
	"strings"
	"testing"

	mierupb "github.com/enfein/mieru/v3/pkg/appctl/appctlpb"
	"google.golang.org/protobuf/proto"
)

// The smaller paths of the eight importers: the other spellings that are
// accepted, and each way a value can be broken.

func singBoxOne(body string) string { return singBox(body, "") }

func TestWave2OtherSpellingsAreAccepted(t *testing.T) {
	plain := "192.0.2.1:8388:origin:none:plain:" + b64url("p")
	for name, c := range map[string]struct {
		raw  string
		want []string
	}{
		"ssr without a query":       {"ssr://" + b64url(plain), nil},
		"ssr with zero udpport":     {ssrURI(plain, "udpport=0&uot=0"), nil},
		"mieru one unnamed profile": {mieruURI(func(c *mierupb.ClientConfig) { c.ActiveProfile = nil }), nil},
		"mieru by address": {mieruURI(func(c *mierupb.ClientConfig) {
			s := c.Profiles[0].Servers[0]
			s.DomainName, s.IpAddress = nil, proto.String("192.0.2.1")
		}), []string{`"address":"192.0.2.1"`}},
		"mieru multiplexing": {mieruURI(func(c *mierupb.ClientConfig) {
			c.Profiles[0].Multiplexing = &mierupb.MultiplexingConfig{Level: mierupb.MultiplexingLevel_MULTIPLEXING_LOW.Enum()}
		}), []string{"MULTIPLEXING_LOW"}},
		"mieru Clash single port":      {clashOne("type: mieru, server: 192.0.2.1, port: 2000, transport: TCP, username: u, password: p"), []string{`"port":2000`}},
		"hysteria JSON up and down":    {`{"server":"192.0.2.1:20000-30000","up":"5","down":"6 mbps","auth_str":"a"}`, []string{`"ports":"20000-30000"`, `"upMbps":5`, `"downMbps":6`}},
		"hysteria sing-box up":         {singBoxOne(`{"type":"hysteria","server":"192.0.2.1","server_port":1,"up":"5 Mbps","down":"6 Mbps","tls":{"enabled":true}}`), []string{`"upMbps":5`, `"downMbps":6`}},
		"hysteria Clash speeds":        {clashOne("type: hysteria, server: 192.0.2.1, port: 1, up-speed: 7, down-speed: 8, alpn: [h3]"), []string{`"upMbps":7`, `"downMbps":8`, `"alpn":"h3"`}},
		"hysteria empty rate replaced": {clashOne("type: hysteria, server: 192.0.2.1, port: 1, up: \"\", up-speed: 7, down: 9"), []string{`"upMbps":7`}},
	} {
		t.Run(name, func(t *testing.T) {
			has(t, roundTrip(t, c.raw), c.want...)
		})
	}
	if l, err := Parse("192.0.2.8:9001"); err != nil || len(l.TorBridges()) != 1 {
		t.Fatalf("the bridge lines are not read back: %v", err)
	}
	if l, err := Parse("naive+https://u:p@192.0.2.1"); err != nil || l.TorBridges() != nil {
		t.Fatalf("a link that is not Tor has bridges: %v", err)
	}
}

func TestWave2EveryBrokenValueIsRefused(t *testing.T) {
	plain := "192.0.2.1:8388:origin:none:plain:" + b64url("p")
	mr := "mierus://u:p@192.0.2.1?port=2000&protocol=TCP"
	hy := "hysteria://192.0.2.1:1?upmbps=1&downmbps=1"
	box := func(extra string) string {
		return singBoxOne(`{"type":"hysteria","server":"192.0.2.1","server_port":1,"up_mbps":1,"down_mbps":1` + extra + `}`)
	}
	pair := func(a, b string) string { return strings.Replace(singBoxShadowTLSDocument("", ""), a, b, 1) }
	for name, raw := range map[string]string{
		"ssr not base64":           "ssr://!!!",
		"ssr port not a number":    "ssr://" + b64url("192.0.2.1:x:origin:none:plain:"+b64url("p")),
		"ssr password not base64":  "ssr://" + b64url("192.0.2.1:1:origin:none:plain:!!!"),
		"ssr query unreadable":     ssrURI(plain, "a=%zz"),
		"ssr parameter twice":      ssrURI(plain, "group=YQ&group=YQ"),
		"ssr parameter not base64": ssrURI(plain, "remarks=!!!"),
		"ssr udp port":             ssrURI(plain, "udpport=53"),
		"naive parameter twice":    "naive+https://u:p@192.0.2.1?padding=a&padding=b",
		"naive bad port":           "naive+https://u:p@192.0.2.1:0",
		"naive with a path":        "naive+https://u:p@192.0.2.1/x",
		"naive bad escape":         "naive+https://u:p@%zz",
		"juicity parameter twice":  "juicity://" + ownUUID + ":p@192.0.2.1:1?sni=a&sni=b",
		"juicity without a user":   "juicity://192.0.2.1:1",
		"hysteria parameter twice": hy + "&peer=a&peer=b",
		"hysteria without a port":  "hysteria://192.0.2.1?upmbps=1&downmbps=1",
		"hysteria with a user":     "hysteria://u@192.0.2.1:1?upmbps=1&downmbps=1",
		"hysteria rate unit":       "hysteria://192.0.2.1:1?upmbps=1+Kbps&downmbps=1",
		"mierus with a port":       "mierus://u:p@192.0.2.1:5?port=2000&protocol=TCP",
		"mierus parameter twice":   mr + "&mtu=1400&mtu=1400",
		"mierus bad mtu":           mr + "&mtu=big",
		"mierus bad range":         "mierus://u:p@192.0.2.1?port=a-b&protocol=TCP",
		"mieru not base64":         "mieru://!!!",
		"mieru no such profile": mieruURI(func(c *mierupb.ClientConfig) {
			c.ActiveProfile = nil
			c.Profiles = append(c.Profiles, c.Profiles[0])
			c.Profiles[0].ProfileName = proto.String("a")
		}),
		"mieru traffic pattern in a profile": mieruURI(func(c *mierupb.ClientConfig) { c.Profiles[0].TrafficPattern = &mierupb.TrafficPattern{} }),
		"mieru early handshake in a profile": mieruURI(func(c *mierupb.ClientConfig) {
			c.Profiles[0].HandshakeMode = mierupb.HandshakeMode_HANDSHAKE_NO_WAIT.Enum()
		}),
		"hysteria JSON without a port":     `{"server":"192.0.2.1","up_mbps":1,"down_mbps":1}`,
		"hysteria JSON two passwords":      `{"server":"192.0.2.1:1","up_mbps":1,"down_mbps":1,"auth":"YQ==","auth_str":"a"}`,
		"hysteria sing-box hop":            box(`,"hop_interval":"1500ms","tls":{"enabled":true}`),
		"hysteria sing-box without TLS":    box(""),
		"hysteria sing-box two ALPN":       box(`,"tls":{"enabled":true,"alpn":["a","b"]}`),
		"hysteria sing-box unknown key":    box(`,"detour":"x","tls":{"enabled":true}`),
		"hysteria Clash two ALPN":          clashOne("type: hysteria, server: 192.0.2.1, port: 1, up: 1, down: 1, alpn: [a, b]"),
		"hysteria Clash unknown key":       clashOne("type: hysteria, server: 192.0.2.1, port: 1, up: 1, down: 1, ech-opts: {enable: true}"),
		"shadowtls inner over udp":         pair(`"method":"aes-128-gcm"`, `"method":"aes-128-gcm","network":"udp"`),
		"shadowtls sing-box version 1":     pair(`"version":3,`, ""),
		"shadowtls sing-box other browser": pair(`"server_name":"www.example.com"`, `"server_name":"www.example.com","utls":{"enabled":true,"fingerprint":"firefox"}`),
		"shadowtls Clash other browser":    strings.Replace(clashShadow(""), "client-fingerprint: chrome", "client-fingerprint: safari", 1),
		"mieru Clash port and range":       clashOne("type: mieru, server: 192.0.2.1, port: 1, port-range: 2-3, transport: TCP, username: u, password: p"),
		"mieru Clash unknown key":          clashOne("type: mieru, server: 192.0.2.1, port: 1, transport: TCP, username: u, password: p, traffic-pattern: x"),
		"ssr Clash unknown key":            clashOne("type: ssr, server: 192.0.2.1, port: 1, cipher: none, password: p, protocol: origin, obfs: plain, plugin: x"),
		"tor with a zone":                  "obfs4 [fe80::1%eth0]:443 " + w2Cert,
		"tor endpoint with a bad host":     "webtunnel 192.0.2.3:443 url=https://a%20b/",
		"tor endpoint with port zero":      "webtunnel 192.0.2.3:443 url=https://a.example.com:0/",
		"dns tunnel to a bad host":         dnsJSON("a b:53", "udp", ""),
	} {
		t.Run(name, func(t *testing.T) {
			if l, err := Parse(raw); err == nil {
				t.Fatalf("accepted as %s", l.Redacted())
			}
		})
	}
	if _, err := Parse(`{"outbounds":[{"protocol":"tor","settings":{"bridges":[]}}]}`); !errors.Is(err, ErrBadSetting) {
		t.Fatalf("no bridges: %v", err)
	}
}
