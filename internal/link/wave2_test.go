// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

import (
	"encoding/base64"
	"errors"
	"reflect"
	"strings"
	"testing"

	mierupb "github.com/enfein/mieru/v3/pkg/appctl/appctlpb"
	"google.golang.org/protobuf/proto"
)

const (
	w2Host   = "proxy.example.invalid"
	w2Pin    = "1111111111111111111111111111111111111111111111111111111111111111"
	w2Cert   = "cert=aGVsbG8 iat-mode=0"
	w2Finger = "0123456789012345678901234567890123456789"
)

func b64url(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }

func ssrURI(head, query string) string {
	return "ssr://" + b64url(head+"/?"+query)
}

func goodSSR() string {
	return ssrURI("192.0.2.1:8388:auth_aes128_md5:aes-256-cfb:tls1.2_ticket_auth:"+b64url(ownPass),
		"obfsparam="+b64url("cdn.example.com")+"&protoparam="+b64url("1:two")+"&remarks="+b64url("my ssr")+"&group="+b64url("g"))
}

func mieruURI(edit func(*mierupb.ClientConfig)) string {
	c := &mierupb.ClientConfig{
		ActiveProfile: proto.String("main"),
		Socks5Port:    proto.Int32(1080),
		Profiles: []*mierupb.ClientProfile{{
			ProfileName: proto.String("main"),
			User:        &mierupb.User{Name: proto.String("user"), Password: proto.String(ownPass)},
			Servers: []*mierupb.ServerEndpoint{{
				DomainName: proto.String(w2Host),
				PortBindings: []*mierupb.PortBinding{
					{PortRange: proto.String("2000-2010"), Protocol: mierupb.TransportProtocol_UDP.Enum()},
					{Port: proto.Int32(2027), Protocol: mierupb.TransportProtocol_TCP.Enum()},
				},
			}},
		}},
	}
	if edit != nil {
		edit(c)
	}
	raw, err := proto.Marshal(c)
	if err != nil {
		panic(err)
	}
	return "mieru://" + base64.StdEncoding.EncodeToString(raw)
}

func dnsJSON(resolver, transport, extra string) string {
	return `{"dnstunnel":{"domain":"t.example.com","publicKey":"` + w2Pin + `","transport":"` + transport +
		`","resolver":"` + resolver + `"` + extra + `}}`
}

func singBoxShadowTLSDocument(outer, inner string) string {
	return singBox(`{"type":"shadowsocks","tag":"a","detour":"st","method":"aes-128-gcm","password":"`+ownPass+`"`+inner+`},`+
		`{"type":"shadowtls","tag":"st","server":"192.0.2.1","server_port":443,"version":3,"password":"`+ownPass+`",`+
		`"tls":{"enabled":true,"server_name":"www.example.com"`+outer+`}}`, "")
}

func clashShadow(opts string) string {
	return "proxies:\n  - {name: st, type: ss, server: 192.0.2.1, port: 443, cipher: aes-128-gcm, password: \"" + ownPass +
		"\", plugin: shadow-tls, client-fingerprint: chrome, plugin-opts: {host: www.example.com, password: \"" + ownPass + "\"" + opts + "}}\n"
}

func clashOne(entry string) string { return "proxies:\n  - {name: one, " + entry + "}\n" }

var torLines = "# bridges from a friend\n" +
	"obfs4 192.0.2.7:443 " + w2Finger + " " + w2Cert + "\n" +
	"Bridge 192.0.2.8:9001 " + w2Finger + "\n" +
	"webtunnel [2001:db8::1]:443 " + w2Finger + " url=https://front.example.com/path\n"

func TestWave2MethodsAreAccepted(t *testing.T) {
	st := func(l *Link) { check(t, l, "shadowtls", "192.0.2.1", 443, "tcp", SecurityTLS) }
	nv := func(l *Link) { check(t, l, "naive", w2Host, 443, "tcp", SecurityTLS) }
	h1 := func(l *Link) { check(t, l, "hysteria1", w2Host, 36712, "udp", SecurityTLS) }
	for name, c := range map[string]struct {
		raw  string
		want func(*Link)
		has  []string
	}{
		"naive link": {"naive+https://user:caspian-test%2Bpassword@" + w2Host + "?padding=true#n", nv,
			[]string{`"username":"user"`, `"password":"` + ownPass + `"`}},
		"naive config.json": {`{"listen":"socks://127.0.0.1:1080","proxy":"https://user:pw@` + w2Host + `","log":""}`, nv, nil},
		"naive sing-box": {singBox(`{"type":"naive","tag":"n","server":"`+w2Host+`","server_port":443,"username":"u","password":"p","tls":{"enabled":true,"server_name":"sni.example.com"}}`, ""), nv,
			[]string{`"serverName":"sni.example.com"`}},
		"shadowtls sing-box":              {singBoxShadowTLSDocument("", ""), st, []string{`"version":3`, `"serverName":"www.example.com"`}},
		"shadowtls Clash":                 {clashShadow(", version: 3"), st, []string{`"version":3`}},
		"shadowtls Clash default version": {clashShadow(""), st, []string{`"version":2`}},
		"mierus link": {"mierus://user:pw@" + w2Host + "?profile=p&mtu=1400&multiplexing=MULTIPLEXING_LOW&port=2000-2010&protocol=UDP&port=2027&protocol=TCP",
			func(l *Link) { check(t, l, "mieru", w2Host, 2027, "tcp", SecurityOwn) },
			[]string{`"endPort":2010,"port":2000,"transport":"UDP"`, `"mtu":1400`, `"multiplexing":"MULTIPLEXING_LOW"`}},
		"mieru link": {mieruURI(nil), func(l *Link) { check(t, l, "mieru", w2Host, 2027, "tcp", SecurityOwn) },
			[]string{`"endPort":2010`}},
		"mieru Clash": {clashOne("type: mieru, server: " + w2Host + ", port-range: 2000-2010, transport: UDP, username: u, password: p, udp: true"),
			func(l *Link) { check(t, l, "mieru", w2Host, 2000, "udp", SecurityOwn) }, nil},
		"juicity link": {"juicity://" + ownUUID + ":pw@" + w2Host + ":443?congestion_control=bbr&sni=sni.example.com&allow_insecure=0&pinned_certchain_sha256=" + w2Pin,
			func(l *Link) { check(t, l, "juicity", w2Host, 443, "udp", SecurityTLS) },
			[]string{`"sni":"sni.example.com"`, `"pinnedCertChainSha256"`, `"congestionControl":"bbr"`}},
		"hysteria link": {"hysteria://" + w2Host + ":36712?protocol=udp&auth=a&peer=sni.example.com&upmbps=10&downmbps=50&alpn=h3&obfs=xplus&obfsParam=o#h",
			h1, []string{`"auth":"a"`, `"obfs":"o"`, `"sni":"sni.example.com"`, `"upMbps":10`, `"downMbps":50`, `"alpn":"h3"`}},
		"hysteria client JSON": {`{"server":"` + w2Host + `:36712","protocol":"udp","up_mbps":10,"down":"50 Mbps","auth":"` +
			base64.StdEncoding.EncodeToString([]byte("secret")) + `","obfs":"o","socks5":{"listen":"127.0.0.1:1080"}}`,
			h1, []string{`"auth":"secret"`, `"downMbps":50`}},
		"hysteria Clash": {clashOne("type: hysteria, server: " + w2Host + ", port: 36712, ports: \"2000-3000\", auth-str: a, up: \"10 Mbps\", down: 50, sni: s.example.com, hop-interval: 10"),
			h1, []string{`"ports":"2000-3000"`, `"hopInterval":10`}},
		"hysteria sing-box": {singBox(`{"type":"hysteria","tag":"h","server":"`+w2Host+`","server_port":36712,"up_mbps":10,"down_mbps":50,"auth_str":"a","server_ports":["2000:3000"],"hop_interval":"10s","tls":{"enabled":true,"server_name":"s.example.com","alpn":["h3"]}}`, ""),
			h1, []string{`"ports":"2000-3000"`, `"alpn":"h3"`}},
		"ssr link": {goodSSR(), func(l *Link) { check(t, l, "ssr", "192.0.2.1", 8388, "tcp", SecurityOwn) },
			[]string{`"protocolParam":"1:two"`, `"obfsParam":"cdn.example.com"`}},
		"ssr Clash": {clashOne("type: ssr, server: 192.0.2.1, port: 8388, cipher: none, password: p, protocol: origin, obfs: plain, udp: true"),
			func(l *Link) { check(t, l, "ssr", "192.0.2.1", 8388, "tcp", SecurityNone) }, nil},
		"tor bridge lines": {torLines, func(l *Link) { check(t, l, "tor", "192.0.2.7", 443, "tcp", SecurityOwn) }, nil},
		"one plain bridge": {"192.0.2.8:9001", func(l *Link) { check(t, l, "tor", "192.0.2.8", 9001, "tcp", SecurityOwn) }, nil},
		"dns tunnel over UDP": {dnsJSON("192.0.2.53:53", "udp", ""),
			func(l *Link) { check(t, l, "dnstunnel", "192.0.2.53", 53, "udp", SecurityOwn) }, nil},
		"dns tunnel over DoH": {dnsJSON("https://doh.example.com/dns-query", "doh", `,"username":"u","password":"p","vaydns":true`),
			func(l *Link) { check(t, l, "dnstunnel", "doh.example.com", 443, "doh", SecurityOwn) }, []string{`"vaydns":true`}},
	} {
		t.Run(name, func(t *testing.T) {
			l := roundTrip(t, c.raw)
			c.want(l)
			has(t, l, c.has...)
		})
	}
}

func TestWave2MethodsThatAreRefused(t *testing.T) {
	nv := "naive+https://user:pw@" + w2Host + ":443"
	hy := "hysteria://" + w2Host + ":36712?upmbps=10&downmbps=50"
	jc := "juicity://" + ownUUID + ":pw@" + w2Host + ":443"
	mr := "mierus://user:pw@" + w2Host + "?profile=p&port=2000&protocol=TCP"
	for name, c := range map[string]struct {
		raw  string
		want error
	}{
		"naive without a password":    {"naive+https://user@" + w2Host, ErrBadSetting},
		"naive without a user":        {"naive+https://" + w2Host, ErrBadSetting},
		"naive unknown parameter":     {nv + "?extra-headers=x", ErrUnsupportedSetting},
		"naive over QUIC JSON":        {`{"proxy":"quic://user:pw@` + w2Host + `"}`, ErrUnsupportedSetting},
		"naive unknown JSON key":      {`{"proxy":"https://user:pw@` + w2Host + `","host-resolver-rules":"MAP x"}`, ErrUnsupportedSetting},
		"naive sing-box QUIC":         {singBox(`{"type":"naive","tag":"n","server":"`+w2Host+`","server_port":443,"username":"u","password":"p","quic":true,"tls":{"enabled":true}}`, ""), ErrUnsupportedSetting},
		"shadowtls version 1":         {clashShadow(", version: 1"), ErrUnsupportedSetting},
		"shadowtls skips verify":      {clashShadow(", skip-cert-verify: true"), ErrUnsupportedSetting},
		"shadowtls insecure sing-box": {singBoxShadowTLSDocument(`,"insecure":true`, ""), ErrUnsupportedSetting},
		"shadowtls multiplex":         {singBoxShadowTLSDocument("", `,"multiplex":{"enabled":true}`), ErrUnsupportedSetting},
		"mieru without a port":        {"mierus://user:pw@" + w2Host + "?profile=p", ErrBadSetting},
		"mieru unknown transport":     {strings.Replace(mr, "protocol=TCP", "protocol=SCTP", 1), ErrBadSetting},
		"mieru early handshake":       {mr + "&handshake-mode=HANDSHAKE_NO_WAIT", ErrUnsupportedSetting},
		"mieru traffic pattern":       {mr + "&traffic-pattern=CAE%3D", ErrUnsupportedSetting},
		"mieru two servers": {mieruURI(func(c *mierupb.ClientConfig) {
			c.Profiles[0].Servers = append(c.Profiles[0].Servers, c.Profiles[0].Servers[0])
		}), ErrManyServers},
		"mieru not protobuf":             {"mieru://AAAA////", ErrBadSetting},
		"juicity bad id":                 {"juicity://not-a-uuid:pw@" + w2Host + ":443", ErrBadSetting},
		"juicity without a port":         {"juicity://" + ownUUID + ":pw@" + w2Host, ErrBadPort},
		"juicity unknown parameter":      {jc + "?zero_rtt=1", ErrUnsupportedSetting},
		"juicity bad pin":                {jc + "?pinned_certchain_sha256=zz", ErrBadSetting},
		"hysteria without speeds":        {"hysteria://" + w2Host + ":36712", ErrBadSetting},
		"hysteria faketcp":               {hy + "&protocol=faketcp", ErrUnsupportedSetting},
		"hysteria wechat-video":          {hy + "&protocol=wechat-video", ErrUnsupportedSetting},
		"hysteria other obfs":            {hy + "&obfs=salamander&obfsParam=x", ErrUnsupportedSetting},
		"hysteria unknown parameter":     {hy + "&mport=1-2", ErrUnsupportedSetting},
		"hysteria JSON certificate file": {`{"server":"` + w2Host + `:443","up_mbps":1,"down_mbps":1,"ca":"/etc/ca.pem"}`, ErrUnsupportedSetting},
		"hysteria Clash fingerprint":     {clashOne("type: hysteria, server: " + w2Host + ", port: 443, up: 1, down: 1, fingerprint: " + w2Pin), ErrUnsupportedSetting},
		"ssr unknown cipher":             {ssrURI("192.0.2.1:8388:origin:aes-256-gcm:plain:"+b64url("p"), ""), ErrBadSetting},
		"ssr unknown parameter":          {ssrURI("192.0.2.1:8388:origin:none:plain:"+b64url("p"), "extra="+b64url("x")), ErrUnsupportedSetting},
		"ssr too short":                  {"ssr://" + b64url("192.0.2.1:8388:origin"), ErrBadSetting},
		"tor snowflake":                  {"snowflake 192.0.2.3:80 " + w2Finger, ErrBadSetting},
		"tor proxy argument":             {"obfs4 192.0.2.7:443 " + w2Cert + " proxy=socks5://192.0.2.9:1", ErrBadSetting},
		"tor targets argument":           {"meek_lite 192.0.2.7:443 url=https://a.example.com/ targets=b.example.com", ErrBadSetting},
		"tor one bad line of two":        {"192.0.2.8:9001\nobfs4 192.0.2.7:443", ErrBadSetting},
		"dns tunnel unknown key":         {dnsJSON("192.0.2.53:53", "udp", `,"listen":"x"`), ErrUnsupportedSetting},
		"dns tunnel bad resolver":        {dnsJSON("192.0.2.53", "udp", ""), ErrBadSetting},
		"dns tunnel unknown transport":   {dnsJSON("192.0.2.53:53", "tcp", ""), ErrBadSetting},
		"tor programs from pasted text":  {`{"outbounds":[{"protocol":"tor","settings":{"bridges":["192.0.2.8:9001"],"torPath":"/tmp/x"}}]}`, ErrUnsupportedSetting},
		"tor account from pasted text":   {`{"outbounds":[{"protocol":"tor","settings":{"bridges":["192.0.2.8:9001"],"uid":1}}]}`, ErrUnsupportedSetting},
		"stream settings":                {`{"outbounds":[{"protocol":"ssr","settings":{},"streamSettings":{"network":"ws"}}]}`, ErrUnsupportedSetting},
	} {
		t.Run(name, func(t *testing.T) {
			l, err := Parse(c.raw)
			if err == nil {
				t.Fatalf("accepted as %s", l.Redacted())
			}
			if !errors.Is(err, c.want) {
				t.Fatalf("got %v, want %v", err, c.want)
			}
			if strings.Contains(err.Error(), ownPass) || strings.Contains(err.Error(), w2Host) {
				t.Fatalf("the message quotes the input: %v", err)
			}
		})
	}
}

// The hosts that have to be routed outside the tunnel, and what carries UDP.
func TestWave2HostsAndUDP(t *testing.T) {
	for name, c := range map[string]struct {
		raw   string
		hosts []string
		udp   bool
	}{
		"tor":       {torLines, []string{"192.0.2.7", "192.0.2.8", "front.example.com"}, false},
		"dnstunnel": {dnsJSON("https://doh.example.com/dns-query", "doh", ""), []string{"doh.example.com"}, false},
		"naive":     {"naive+https://u:p@" + w2Host, []string{w2Host}, false},
		"shadowtls": {clashShadow(""), []string{"192.0.2.1"}, false},
		"juicity":   {"juicity://" + ownUUID + ":pw@" + w2Host + ":443", []string{w2Host}, true},
		"ssr":       {goodSSR(), []string{"192.0.2.1"}, true},
	} {
		l, err := Parse(c.raw)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(l.ServerHosts(), c.hosts) || l.CarriesUDP() != c.udp {
			t.Errorf("%s: hosts %v udp %v", name, l.ServerHosts(), l.CarriesUDP())
		}
	}
}

// The smoke subset's case: one paste of each method that is accepted and one
// that is not.
func TestEachClientMethodHasAnAcceptedAndARefusedCase(t *testing.T) {
	nv := "naive+https://u:p@" + w2Host
	for name, c := range map[string]struct{ good, bad string }{
		"shadowtls": {clashShadow(""), clashShadow(", version: 1")},
		"naive":     {nv, "naive+https://" + w2Host},
		"mieru":     {mieruURI(nil), "mieru://AAAA////"},
		"juicity":   {"juicity://" + ownUUID + ":p@" + w2Host + ":443", "juicity://x:p@" + w2Host + ":443"},
		"hysteria1": {"hysteria://" + w2Host + ":1?upmbps=1&downmbps=1", "hysteria://" + w2Host + ":1"},
		"dnstunnel": {dnsJSON("192.0.2.53:53", "udp", ""), dnsJSON("192.0.2.53", "udp", "")},
		"ssr":       {goodSSR(), "ssr://AAAA"},
		"tor":       {torLines, "snowflake 192.0.2.3:80"},
	} {
		if l, err := Parse(c.good); err != nil || l.Protocol != name {
			t.Errorf("%s: %v", name, err)
		}
		if _, err := Parse(c.bad); err == nil {
			t.Errorf("%s: the broken paste was accepted", name)
		}
	}
}

// Several bridge lines are one entry, and a base64 list may hold the new links
// beside the old ones, numbered after them.
func TestWave2Lists(t *testing.T) {
	list, err := ParseAll(torLines)
	if err != nil || len(list.Entries) != 1 {
		t.Fatalf("bridge lines: %+v %v", list, err)
	}
	mixed := goodSSR() + "\nvless://" + fakeUUID + "@192.0.2.5:443?security=tls#old\n" + mieruURI(nil)
	list, err = ParseAll(base64.StdEncoding.EncodeToString([]byte(mixed)))
	if err != nil || len(list.Entries) != 3 {
		t.Fatalf("mixed: %+v %v", list, err)
	}
	got := []string{list.Entries[0].Protocol, list.Entries[1].Protocol, list.Entries[2].Protocol}
	if !reflect.DeepEqual(got, []string{"vless", "ssr", "mieru"}) || list.Entries[1].Tag != "my ssr" {
		t.Fatalf("order or name: %v %q", got, list.Entries[1].Tag)
	}
	// Alone, a shadowtls outbound is not a server this box can use.
	if _, err := Parse(singBox(`{"type":"shadowtls","tag":"st","server":"192.0.2.1","server_port":443}`, "")); !errors.Is(err, ErrUnsupportedScheme) {
		t.Fatalf("a lone shadowtls: %v", err)
	}
}

// A Snowflake bridge is named as such, not reported as a broken paste.
func TestSnowflakeBridgeIsNamedInTheRefusal(t *testing.T) {
	line := "snowflake 192.0.2.3:80 " + w2Finger
	for name, raw := range map[string]string{
		"one line":          line,
		"with Bridge":       "Bridge " + line,
		"beside others":     torLines + line,
		"tor settings JSON": `{"outbounds":[{"protocol":"tor","settings":{"bridges":["` + line + `"]}}]}`,
	} {
		_, err := Parse(raw)
		if !errors.Is(err, ErrSnowflake) || !errors.Is(err, ErrBadSetting) {
			t.Errorf("%s: got %v", name, err)
			continue
		}
		if strings.Contains(err.Error(), "192.0.2.") || strings.Contains(err.Error(), w2Finger) {
			t.Errorf("%s: the message quotes the input: %v", name, err)
		}
	}
}
