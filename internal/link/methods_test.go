// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/xtls/xray-core/infra/conf"
)

// Synthetic keys: 32 bytes of one letter. None has ever been a working one.
var (
	wgPriv = base64.StdEncoding.EncodeToString([]byte(strings.Repeat("a", 32)))
	wgPub  = base64.StdEncoding.EncodeToString([]byte(strings.Repeat("b", 32)))
	wgPSK  = base64.StdEncoding.EncodeToString([]byte(strings.Repeat("c", 32)))
)

const (
	ownUUID = "11111111-2222-4333-8444-999999999999"
	ownPass = "caspian-test+password"
)

func wgConf(edit ...string) string {
	c := "# a comment\n[Interface]\nPrivateKey = " + wgPriv + "\nAddress = 10.66.0.2/32, fd00::2/128\nDNS = 192.0.2.53\nListenPort = 51820\nMTU = 1380\n\n" +
		"[Peer]\nPublicKey = " + wgPub + "\nPresharedKey = " + wgPSK + "\nAllowedIPs = 0.0.0.0/0, ::/0\nEndpoint = 192.0.2.1:51820 # here\nPersistentKeepalive = 25\n"
	for i := 0; i+1 < len(edit); i += 2 {
		if !strings.Contains(c, edit[i]) {
			panic("nothing to edit: " + edit[i])
		}
		c = strings.Replace(c, edit[i], edit[i+1], 1)
	}
	return c
}

// roundTrip holds a parsed link to what the privileged side does with it: the
// emitted document must parse again to the same description and bytes.
func roundTrip(t *testing.T, raw string) *Link {
	t.Helper()
	l, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	doc, err := l.XrayConfig()
	if err != nil {
		t.Fatal(err)
	}
	again, err := Parse(string(doc))
	if err != nil {
		t.Fatalf("the emitted document did not parse: %v", err)
	}
	second, _ := again.XrayConfig()
	if string(second) != string(doc) || again.Protocol != l.Protocol || again.Address != l.Address {
		t.Fatalf("the document changed on a second pass:\n%s\n%s", doc, second)
	}
	for _, secret := range []string{wgPriv, wgPSK, ownPass, ownUUID} {
		if strings.Contains(l.Redacted(), secret) {
			t.Fatal("Redacted prints a credential")
		}
	}
	return l
}

func check(t *testing.T, l *Link, protocol, address string, port uint16, network string, security Security) {
	t.Helper()
	got := fmt.Sprintf("%s %s %d %s %s", l.Protocol, l.Address, l.Port, l.Network, l.Security)
	want := fmt.Sprintf("%s %s %d %s %s", protocol, address, port, network, security)
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func documentOf(t *testing.T, l *Link) string {
	t.Helper()
	doc, err := l.XrayConfig()
	if err != nil {
		t.Fatal(err)
	}
	return string(doc)
}

func has(t *testing.T, l *Link, parts ...string) {
	t.Helper()
	doc := documentOf(t, l)
	for _, p := range parts {
		if !strings.Contains(doc, p) {
			t.Fatalf("the document lacks %s: %s", p, doc)
		}
	}
}

func TestWireGuardAndAmneziaWGFiles(t *testing.T) {
	l := roundTrip(t, wgConf())
	check(t, l, "wireguard", "192.0.2.1", 51820, "udp", SecurityNoise)
	has(t, l, `"noKernelTun":true`, `"address":["10.66.0.2","fd00::2"]`, `"keepAlive":25`, `"mtu":1380`)
	if strings.Contains(documentOf(t, l), "192.0.2.53") {
		t.Fatal("the file's DNS server reached the document")
	}

	awg := wgConf("MTU = 1380", "Jc = 4\nJmin = 40\nJmax = 70\nS1 = 15\nS2 = 25\nH1 = 11\nH2 = 22\nH3 = 33\nH4 = 44\n"+
		"I1 = <b 0x01>\nI2 = <b 0x02>\nI3 = <b 0x03>\nI4 = <b 0x04>\nI5 = <b 0x05>\nJ1 = <b 0x06>\nJ2 = <b 0x07>\nJ3 = <b 0x08>\nItime = 60",
		"PersistentKeepalive = 25", "PersistentKeepalive = off")
	l = roundTrip(t, "[interface]"+strings.SplitN(awg, "[Interface]", 2)[1])
	check(t, l, "amneziawg", "192.0.2.1", 51820, "udp", SecurityNoise)
	has(t, l, `"jc":4`, `"h4":44`, `"j3":`, `"itime":60`)

	// A domain endpoint and an IPv6 one.
	check(t, roundTrip(t, wgConf("192.0.2.1:51820", "wg.example.invalid:443")), "wireguard", "wg.example.invalid", 443, "udp", SecurityNoise)
	check(t, roundTrip(t, wgConf("192.0.2.1:51820", "[2001:db8::1]:443")), "wireguard", "2001:db8::1", 443, "udp", SecurityNoise)
}

func TestWireGuardFilesThatAreRefused(t *testing.T) {
	second := "PersistentKeepalive = 25\n[Peer]\nPublicKey = " + wgPub + "\nEndpoint = 192.0.2.2:1\nAllowedIPs = 0.0.0.0/0\n"
	awg := func(lines string) []string { return []string{"MTU = 1380", lines} }
	for name, c := range map[string]struct {
		edit []string
		want error
	}{
		"no private key":       {[]string{"PrivateKey = " + wgPriv, ""}, ErrBadKey},
		"short private key":    {[]string{wgPriv, "YWJj"}, ErrBadKey},
		"not a key":            {[]string{wgPriv, "!!!!"}, ErrBadKey},
		"no public key":        {[]string{"PublicKey = " + wgPub, ""}, ErrBadKey},
		"bad preshared key":    {[]string{wgPSK, "YWJj"}, ErrBadKey},
		"two peers":            {[]string{"PersistentKeepalive = 25\n", second}, ErrManyPeers},
		"part of the internet": {[]string{"0.0.0.0/0, ::/0", "10.0.0.0/8"}, ErrNotFullRoute},
		"IPv6 only route":      {[]string{"0.0.0.0/0, ::/0", "::/0"}, ErrNotFullRoute},
		"no allowed ips":       {[]string{"AllowedIPs = 0.0.0.0/0, ::/0", ""}, ErrNotFullRoute},
		"bad allowed ip":       {[]string{"0.0.0.0/0, ::/0", "everything"}, ErrBadSetting},
		"a script":             {[]string{"MTU = 1380", "PostUp = true"}, ErrUnsupportedSetting},
		"a routing table":      {[]string{"MTU = 1380", "Table = off"}, ErrUnsupportedSetting},
		"unknown peer key":     {[]string{"PersistentKeepalive = 25", "Obfuscation = x"}, ErrUnsupportedSetting},
		"unknown section":      {[]string{"[Peer]", "[Other]\n[Peer]"}, ErrUnsupportedSetting},
		"AmneziaWG 2.0":        {awg("S3 = 4"), ErrUnsupportedSetting},
		"two interfaces":       {[]string{"[Peer]", "[Interface]\n[Peer]"}, ErrBadSetting},
		"a bare line":          {[]string{"MTU = 1380", "nonsense"}, ErrBadSetting},
		"mtu not a number":     {[]string{"1380", "big"}, ErrBadSetting},
		"mtu too small":        {[]string{"1380", "10"}, ErrBadSetting},
		"no address":           {[]string{"Address = 10.66.0.2/32, fd00::2/128", ""}, ErrBadSetting},
		"bad address":          {[]string{"10.66.0.2/32", "here"}, ErrBadSetting},
		"no endpoint port":     {[]string{"192.0.2.1:51820", "192.0.2.1"}, ErrBadPort},
		"port out of range":    {[]string{"192.0.2.1:51820", "192.0.2.1:70000"}, ErrBadPort},
		"port zero":            {[]string{"192.0.2.1:51820", "192.0.2.1:0"}, ErrBadPort},
		"bad host":             {[]string{"192.0.2.1:51820", "a b:1"}, ErrBadAddress},
		"jc too large":         {awg("Jc = 500"), ErrBadSetting},
		"jmax under jmin":      {awg("Jc = 1\nJmin = 9\nJmax = 3"), ErrBadSetting},
		"sizes collide":        {awg("S1 = 10\nS2 = 66"), ErrBadSetting},
		"same headers":         {awg("H1 = 9\nH2 = 9"), ErrBadSetting},
		"reserved header":      {awg("H1 = 3"), ErrBadSetting},
		"header range":         {awg("H1 = 100-200"), ErrBadSetting},
		"s2 too large":         {awg("S2 = 2000"), ErrBadSetting},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(wgConf(c.edit...)); !errors.Is(err, c.want) {
				t.Fatalf("got %v, want %v", err, c.want)
			}
		})
	}
}

func TestOwnShareLinks(t *testing.T) {
	l := roundTrip(t, "tuic://"+ownUUID+":"+ownPass+"@tuic.example.invalid:443?congestion_control=bbr&udp_relay_mode=quic&alpn=h3&sni=front.example.invalid&allow_insecure=0&disable_sni=0#T")
	check(t, l, "tuic", "tuic.example.invalid", 443, "udp", SecurityTLS)
	has(t, l, `"password":"`+ownPass+`"`, `"congestionControl":"bbr"`, `"udpRelayMode":"quic"`)
	if l.ServerName != "front.example.invalid" || l.Tag != "T" {
		t.Fatal(l.ServerName, l.Tag)
	}
	// TUIC with no alpn gets h3, and no sni gets the address.
	l = roundTrip(t, "tuic://"+ownUUID+":p@192.0.2.1:443")
	has(t, l, `"alpn":["h3"]`, `"serverName":"192.0.2.1"`)

	l = roundTrip(t, "anytls://"+ownPass+"@192.0.2.1/?sni=a.example.invalid&fp=chrome&type=tcp&security=tls&pcs="+strings.Repeat("ab", 32))
	check(t, l, "anytls", "192.0.2.1", 443, "tcp", SecurityTLS)
	has(t, l, `"password":"`+ownPass+`"`)
	if l.Fingerprint != "chrome" {
		t.Fatal(l.Fingerprint)
	}
	// Insecure is carried as the engine's allowInsecure, which the engine
	// refuses, as for hysteria2 and trojan.
	has(t, roundTrip(t, "anytls://p@192.0.2.1:8443?insecure=1"), `"allowInsecure":true`)

	enc := strings.NewReplacer("+", "%2B", "=", "%3D", "/", "%2F").Replace
	l = roundTrip(t, "wireguard://"+enc(wgPriv)+"@192.0.2.1:2408?publickey="+enc(wgPub)+"&address=10.66.0.2/32,fd00::2/128&mtu=1280&reserved=1,2,3&allowinsecure=1#W?serverDescription=eA==")
	check(t, l, "wireguard", "192.0.2.1", 2408, "udp", SecurityNoise)
	has(t, l, `"reserved":"AQID"`, `"mtu":1280`)
	if l.Tag != "W" {
		t.Fatal(l.Tag)
	}
}

func TestOwnShareLinksThatAreRefused(t *testing.T) {
	enc := strings.NewReplacer("+", "%2B", "=", "%3D", "/", "%2F").Replace
	wg := "wireguard://" + enc(wgPriv) + "@192.0.2.1:2408?address=10.66.0.2&publickey=" + enc(wgPub)
	tuic := "tuic://" + ownUUID + ":p@192.0.2.1:443"
	for raw, want := range map[string]error{
		"anytls://192.0.2.1:443":                  ErrNoLink,
		"anytls://p@192.0.2.1:0":                  ErrBadPort,
		"anytls://@192.0.2.1:443":                 ErrBadSetting,
		"anytls://p@:443":                         ErrBadAddress,
		"anytls://p@192.0.2.1?detour=x":           ErrUnsupportedSetting,
		"anytls://p@192.0.2.1?type=ws":            ErrUnsupportedSetting,
		"anytls://p@192.0.2.1?security=none":      ErrUnsupportedSetting,
		"anytls://p@192.0.2.1?insecure=maybe":     ErrBadSetting,
		"anytls://p@192.0.2.1?sni=a&sni=b":        ErrBadSetting,
		"tuic://" + ownUUID + ":p@192.0.2.1":      ErrBadPort,
		"tuic://nope:p@192.0.2.1:1":               ErrBadUUID,
		"tuic://" + ownUUID + "@192.0.2.1:1":      ErrBadSetting,
		tuic + "?disable_sni=1":                   ErrUnsupportedSetting,
		tuic + "?congestion_control=fast":         ErrUnsupportedSetting,
		tuic + "?udp_relay_mode=other":            ErrUnsupportedSetting,
		tuic + "?fp=chrome":                       ErrUnsupportedSetting,
		"wireguard://k@192.0.2.1?publickey=x":     ErrBadPort,
		wg + "&mtu=x":                             ErrBadSetting,
		wg + "&reserved=1,2,300":                  ErrBadSetting,
		wg + "&reserved=1,2":                      ErrBadSetting,
		wg + "&presharedkey=x":                    ErrUnsupportedSetting,
		strings.Replace(wg, enc(wgPub), "abc", 1): ErrBadKey,
	} {
		if _, err := Parse(raw); !errors.Is(err, want) {
			t.Errorf("%s: got %v, want %v", raw, err, want)
		}
	}
}

// Entries the vendored parser cannot read are numbered after the ones it can,
// and a refused one keeps its number.
func TestMixedListsKeepTheirNumbers(t *testing.T) {
	old := "trojan://p@192.0.2.1:443#one\nvless://" + ownUUID + "@192.0.2.2:443?encryption=none#two"
	list := "tuic://bad:p@192.0.2.3:1#refused\n" + old + "\nanytls://p@192.0.2.4#four\nnot://a-link"
	for name, raw := range map[string]string{
		"plain":  list,
		"base64": base64.StdEncoding.EncodeToString([]byte(list)),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := ParseAll(raw)
			if err != nil {
				t.Fatal(err)
			}
			var seen []string
			for _, e := range got.Entries {
				seen = append(seen, fmt.Sprintf("%d %s", e.Index, e.Tag))
			}
			// Entry 2 is the refused tuic link.
			if strings.Join(seen, ",") != "0 one,1 two,3 four" || got.Dropped != 2 {
				t.Fatalf("got %v, dropped %d", seen, got.Dropped)
			}
			if _, _, err := Select(raw, 2); !errors.Is(err, ErrBadUUID) {
				t.Fatal(err)
			}
		})
	}
	before, _ := ParseAll(old)
	after, _ := ParseAll(list)
	for i, e := range before.Entries {
		if after.Entries[i] != e {
			t.Fatalf("entry %d moved: %+v %+v", i, e, after.Entries[i])
		}
	}
	// Only new links, and a base64 blob of one.
	check(t, roundTrip(t, base64.StdEncoding.EncodeToString([]byte("anytls://p@192.0.2.4:443"))), "anytls", "192.0.2.4", 443, "tcp", SecurityTLS)
}

func clashProfileYAML() string {
	return `proxies:
  - {name: first-tuic, type: tuic, server: 192.0.2.3, port: 443, uuid: ` + ownUUID + `, password: p, ip: 192.0.2.9}
  - {name: old, type: trojan, server: 192.0.2.1, port: 443, password: p}
  - {name: wg, type: wireguard, server: 192.0.2.5, port: 2408, ip: 10.66.0.2, ipv6: "fd00::2", private-key: ` + wgPriv + `,
     public-key: ` + wgPub + `, pre-shared-key: ` + wgPSK + `, reserved: [1, 2, 3], mtu: 1380, udp: true, dns: [192.0.2.53], persistent-keepalive: 25, workers: 2}
  - name: wg-peers
    type: wireguard
    ip: 10.66.0.2
    private-key: ` + wgPriv + `
    peers: [{server: 192.0.2.6, port: 1, public-key: ` + wgPub + `, allowed-ips: ["0.0.0.0/0"], reserved: AQID}]
  - {name: tuic, type: tuic, server: 192.0.2.3, port: 443, uuid: ` + ownUUID + `, password: p, sni: a.example.invalid, alpn: [h3],
     congestion-controller: bbr, udp-relay-mode: native, reduce-rtt: true, fingerprint: ` + strings.Repeat("ab", 32) + `}
  - {name: anytls, type: anytls, server: 192.0.2.4, port: 443, password: p, client-fingerprint: chrome, skip-cert-verify: false, udp: true, idle-session-timeout: 30}
  - {name: chained, type: anytls, server: 192.0.2.4, port: 443, password: p, dialer-proxy: other}
`
}

func TestClashProfileNewTypes(t *testing.T) {
	got, err := ParseAll(clashProfileYAML())
	if err != nil {
		t.Fatal(err)
	}
	var seen []string
	for _, e := range got.Entries {
		seen = append(seen, fmt.Sprintf("%d %s %s %s", e.Index, e.Tag, e.Protocol, e.Address))
	}
	want := []string{
		"0 old trojan 192.0.2.1", // where it was before the others were read
		"2 wg wireguard 192.0.2.5",
		"3 wg-peers wireguard 192.0.2.6",
		"4 tuic tuic 192.0.2.3",
		"5 anytls anytls 192.0.2.4",
	}
	if strings.Join(seen, "\n") != strings.Join(want, "\n") || got.Dropped != 2 {
		t.Fatalf("got %v, dropped %d", seen, got.Dropped)
	}
	// A profile of only new types.
	only := "proxies:\n  - {name: a, type: anytls, server: 192.0.2.4, port: 443, password: p}\n"
	check(t, roundTrip(t, only), "anytls", "192.0.2.4", 443, "tcp", SecurityTLS)

	for name, proxy := range map[string]string{
		"reserved text":    "{type: wireguard, server: 192.0.2.5, port: 1, reserved: '!'}",
		"reserved value":   "{type: wireguard, server: 192.0.2.5, port: 1, reserved: [999]}",
		"reserved kind":    "{type: wireguard, server: 192.0.2.5, port: 1, reserved: 7}",
		"amnezia option":   "{type: wireguard, server: 192.0.2.5, port: 1, ip: 10.0.0.2, private-key: " + wgPriv + ", public-key: " + wgPub + ", amnezia-wg-option: {jc: 1}}",
		"port text":        "{type: tuic, server: 192.0.2.5, port: x}",
		"tuic v4 token":    "{type: tuic, server: 192.0.2.5, port: 1, token: abc}",
		"anytls ech":       "{type: anytls, server: 192.0.2.5, port: 1, password: p, ech-opts: {enable: true}}",
		"flag is not bool": "{type: anytls, server: 192.0.2.5, port: 1, password: p, skip-cert-verify: perhaps}",
		"sni is not text":  "{type: anytls, server: 192.0.2.5, port: 1, password: p, sni: 5}",
		"alpn number":      "{type: anytls, server: 192.0.2.5, port: 1, password: p, alpn: 5}",
		"alpn numbers":     "{type: anytls, server: 192.0.2.5, port: 1, password: p, alpn: [5]}",
	} {
		if l, err := Parse("proxies:\n  - " + proxy + "\n"); err == nil {
			t.Errorf("%s was accepted: %v", name, l)
		}
	}
}

func singBox(outbounds, endpoints string) string {
	return `{"log":{},"route":{"rules":[]},"outbounds":[` + outbounds + `],"endpoints":[` + endpoints + `]}`
}

func TestSingBoxDocuments(t *testing.T) {
	tls := `"tls":{"enabled":true,"server_name":"a.example.invalid","alpn":["h2"],"insecure":false,"utls":{"enabled":true,"fingerprint":"chrome"}}`
	outbounds := strings.Join([]string{
		`{"type":"selector","tag":"s","outbounds":["a"]}`,
		`{"type":"direct","tag":"d"}`,
		`{"type":"vless","tag":"vless","server":"192.0.2.1","server_port":443,"uuid":"` + ownUUID + `","packet_encoding":"xudp",` + tls + `,"transport":{"type":"ws","path":"/p","headers":{"Host":"h.example.invalid"}},"domain_resolver":"x","multiplex":{"enabled":false}}`,
		`{"type":"vless","tag":"reality","server":"192.0.2.1","server_port":443,"uuid":"` + ownUUID + `","flow":"xtls-rprx-vision","tls":{"enabled":true,"server_name":"a.example.invalid","reality":{"enabled":true,"public_key":"` + base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("k", 32))) + `","short_id":"0a"}}}`,
		`{"type":"vmess","tag":"vmess","server":"192.0.2.1","server_port":80,"uuid":"` + ownUUID + `","security":"auto","alter_id":0,"transport":{"type":"httpupgrade","path":"/u","host":"h.example.invalid"}}`,
		`{"type":"trojan","tag":"trojan","server":"2001:db8::1","server_port":443,"password":"` + ownPass + `",` + tls + `,"transport":{"type":"grpc","service_name":"svc"}}`,
		`{"type":"shadowsocks","tag":"ss","server":"192.0.2.1","server_port":8388,"method":"aes-256-gcm","password":"` + ownPass + `"}`,
		`{"type":"socks","tag":"socks","server":"192.0.2.1","server_port":1080,"version":"5","username":"u","password":"p"}`,
		`{"type":"hysteria2","tag":"hy2","server":"192.0.2.1","server_port":443,"password":"` + ownPass + `","up_mbps":10,"obfs":{"type":"salamander","password":"o"},` + tls + `}`,
		`{"type":"tuic","tag":"tuic","server":"192.0.2.1","server_port":443,"uuid":"` + ownUUID + `","password":"p","congestion_control":"bbr","zero_rtt_handshake":true,"tls":{"enabled":true,"alpn":"h3"}}`,
		`{"type":"anytls","tag":"anytls","server":"192.0.2.1","server_port":443,"password":"p","min_idle_session":1,` + tls + `}`,
		`{"type":"wireguard","tag":"wg-old","server":"192.0.2.1","server_port":1,"local_address":["10.66.0.2/32"],"private_key":"` + wgPriv + `","peer_public_key":"` + wgPub + `","reserved":"AQID"}`,
	}, ",")
	endpoint := `{"type":"wireguard","tag":"wg","address":["10.66.0.2/32"],"private_key":"` + wgPriv + `","mtu":1280,"system":false,"peers":[{"address":"192.0.2.7","port":2,"public_key":"` + wgPub + `","allowed_ips":["0.0.0.0/0"],"reserved":[1,2,3],"persistent_keepalive_interval":5}]},` +
		`{"type":"wireguard","tag":"wg-server","address":"10.66.0.2/32","private_key":"` + wgPriv + `","peers":[{"server":"192.0.2.8","server_port":3,"public_key":"` + wgPub + `","allowed_ips":"0.0.0.0/0"}]}`
	raw := singBox(outbounds, endpoint)
	got, err := ParseAll(raw)
	if err != nil {
		t.Fatal(err)
	}
	var seen []string
	for _, e := range got.Entries {
		seen = append(seen, e.Tag+" "+e.Protocol+" "+e.Network+" "+string(e.Security))
	}
	want := []string{
		"vless vless websocket tls", "reality vless tcp reality", "vmess vmess httpupgrade none",
		"trojan trojan grpc tls", "ss shadowsocks tcp none", "socks socks tcp none", "hy2 hysteria hysteria tls",
		"tuic tuic udp tls", "anytls anytls tcp tls", "wg-old wireguard udp noise", "wg wireguard udp noise", "wg-server wireguard udp noise",
	}
	if strings.Join(seen, "\n") != strings.Join(want, "\n") || got.Dropped != 0 {
		t.Fatalf("got\n%s\ndropped %d", strings.Join(seen, "\n"), got.Dropped)
	}
	// A "+" in a password survives.
	for i, part := range map[int]string{3: `"password":"` + ownPass + `"`, 6: `"auth":"` + ownPass + `"`} {
		l, _, err := Select(raw, i)
		if err != nil {
			t.Fatal(err)
		}
		has(t, l, part)
	}
	for i := range want {
		l, _, err := Select(raw, i)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Parse(documentOf(t, l)); err != nil {
			t.Fatalf("entry %d: %v", i, err)
		}
	}
}

func TestSingBoxEntriesThatAreRefused(t *testing.T) {
	base := `"server":"192.0.2.1","server_port":443`
	tls := `"tls":{"enabled":true}`
	wg := `"type":"wireguard","address":["10.66.0.2/32"],"private_key":"` + wgPriv + `"`
	for name, c := range map[string]struct {
		outbound string
		want     error
	}{
		"detour":            {`{"type":"trojan",` + base + `,"password":"p",` + tls + `,"detour":"x"}`, ErrUnsupportedSetting},
		"multiplex":         {`{"type":"trojan",` + base + `,"password":"p",` + tls + `,"multiplex":{"enabled":true}}`, ErrUnsupportedSetting},
		"client cert":       {`{"type":"anytls",` + base + `,"password":"p","tls":{"enabled":true,"certificate_path":"c"}}`, ErrUnsupportedSetting},
		"ech":               {`{"type":"tuic",` + base + `,"tls":{"enabled":true,"ech":{"enabled":true}}}`, ErrUnsupportedSetting},
		"anytls no tls":     {`{"type":"anytls",` + base + `,"password":"p"}`, ErrUnsupportedSetting},
		"anytls no secret":  {`{"type":"anytls",` + base + `,` + tls + `}`, ErrBadSetting},
		"trojan no tls":     {`{"type":"trojan",` + base + `,"password":"p"}`, ErrUnsupportedSetting},
		"vless stray tls":   {`{"type":"vless",` + base + `,"uuid":"u","tls":{"server_name":"x"}}`, ErrUnsupportedSetting},
		"quic transport":    {`{"type":"vless",` + base + `,"uuid":"u","transport":{"type":"quic"}}`, ErrUnsupportedTransport},
		"packet encoding":   {`{"type":"vless",` + base + `,"uuid":"u","packet_encoding":"packetaddr"}`, ErrUnsupportedSetting},
		"socks4":            {`{"type":"socks",` + base + `,"version":"4"}`, ErrUnsupportedSetting},
		"obfs":              {`{"type":"hysteria2",` + base + `,"password":"p",` + tls + `,"obfs":{"type":"other"}}`, ErrUnsupportedSetting},
		"trojan stray tls":  {`{"type":"trojan",` + base + `,"password":"p","tls":{"enabled":false,"insecure":true}}`, ErrUnsupportedSetting},
		"unused list":       {`{"type":"trojan",` + base + `,"password":"p",` + tls + `,"server_ports":["1:2"]}`, ErrUnsupportedSetting},
		"tuic bad uuid":     {`{"type":"tuic",` + base + `,"uuid":"x","password":"p",` + tls + `}`, ErrBadUUID},
		"tuic no address":   {`{"type":"tuic","server_port":1,` + tls + `}`, ErrBadAddress},
		"unknown type":      {`{"type":"shadowtls",` + base + `}`, ErrUnsupportedScheme},
		"no address":        {`{"type":"trojan","password":"p",` + tls + `}`, ErrBadAddress},
		"port is text":      {`{"type":"trojan","server":"192.0.2.1","server_port":"x","password":"p",` + tls + `}`, ErrBadSetting},
		"port fraction":     {`{"type":"tuic","server":"192.0.2.1","server_port":1.5,` + tls + `}`, ErrBadSetting},
		"tls is text":       {`{"type":"anytls",` + base + `,"tls":"yes"}`, ErrBadSetting},
		"unparsable link":   {`{"type":"trojan","server":"a b","server_port":1,"password":"p",` + tls + `}`, ErrBadSetting},
		"wg two peers":      {`{` + wg + `,"peers":[{"address":"192.0.2.1","port":1},{"address":"192.0.2.2","port":1}]}`, ErrManyPeers},
		"wg no route":       {`{` + wg + `,"peers":[{"address":"192.0.2.1","port":1,"public_key":"` + wgPub + `"}]}`, ErrNotFullRoute},
		"wg kernel":         {`{` + wg + `,"system":true,"server":"192.0.2.1","server_port":1}`, ErrUnsupportedSetting},
		"wg reserved text":  {`{` + wg + `,"server":"192.0.2.1","server_port":1,"reserved":"!"}`, ErrBadSetting},
		"wg reserved value": {`{` + wg + `,"server":"192.0.2.1","server_port":1,"reserved":[1.5]}`, ErrBadSetting},
		"wg reserved kind":  {`{` + wg + `,"server":"192.0.2.1","server_port":1,"reserved":true}`, ErrBadSetting},
	} {
		t.Run(name, func(t *testing.T) {
			// A good entry after it keeps its own number.
			raw := singBox(c.outbound+`,{"type":"trojan","tag":"good",`+base+`,"password":"p",`+tls+`}`, "")
			l, _, err := Select(raw, 0)
			if err == nil || c.want != nil && !errors.Is(err, c.want) {
				t.Fatalf("got %v %v, want %v", l, err, c.want)
			}
		})
	}
}

func TestSIP008(t *testing.T) {
	doc := `{"version":1,"bytes_used":1,"bytes_remaining":2,"servers":[
	 {"id":"1","remarks":"good","server":"192.0.2.1","server_port":8388,"password":"` + ownPass + `","method":"aes-256-gcm"},
	 {"remarks":"plugin","server":"192.0.2.2","server_port":8388,"password":"p","method":"aes-256-gcm","plugin":"obfs-local"},
	 {"remarks":"empty plugin","server":"192.0.2.3","server_port":8388,"password":"p","method":"aes-256-gcm","plugin":"","plugin_opts":""}]}`
	got, err := ParseAll(doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Entries) != 2 || got.Entries[0].Tag != "good" || got.Entries[1].Index != 2 || got.Dropped != 1 {
		t.Fatalf("%+v", got)
	}
	l := roundTrip(t, doc)
	check(t, l, "shadowsocks", "192.0.2.1", 8388, "tcp", SecurityNone)
	has(t, l, `"password":"`+ownPass+`"`, `"method":"aes-256-gcm"`)
	if _, err := Parse(`{"version":2,"servers":[{}]}`); !errors.Is(err, ErrNoProxyOutbound) {
		t.Fatal("an unknown version was read as SIP008:", err)
	}
}

// A pasted engine document is held to the same rules as every other input.
func TestPastedEngineDocumentsOfTheNewMethods(t *testing.T) {
	doc := func(protocol, settings, rest string) string {
		return `{"outbounds":[{"protocol":"` + protocol + `","settings":` + settings + rest + `}]}`
	}
	tls := `,"streamSettings":{"security":"tls","tlsSettings":{}}`
	anytls := `{"address":"192.0.2.1","port":1,"password":"p"}`
	wg := `{"secretKey":"` + wgPriv + `","address":["10.66.0.2"],"peers":[{"publicKey":"` + wgPub + `","endpoint":"192.0.2.1:1"}]}`
	l := roundTrip(t, doc("wireguard", wg, ""))
	has(t, l, `"allowedIPs":["0.0.0.0/0","::/0"]`, `"noKernelTun":true`)
	roundTrip(t, doc("anytls", anytls, `,"streamSettings":{"network":"raw","security":"tls"}`))
	for name, c := range map[string]struct {
		raw  string
		want error
	}{
		"wireguard with stream": {doc("wireguard", wg, tls), ErrUnsupportedSetting},
		"tuic without tls":      {doc("tuic", `{"address":"192.0.2.1","port":1,"uuid":"`+ownUUID+`","password":"p"}`, ""), ErrUnsupportedSetting},
		"tuic no port":          {doc("tuic", `{"address":"192.0.2.1"}`, tls), ErrBadPort},
		"wireguard with junk":   {doc("wireguard", strings.Replace(wg, `{"secretKey"`, `{"jc":1,"secretKey"`, 1), ""), ErrUnsupportedSetting},
		"unknown key":           {doc("anytls", `{"address":"192.0.2.1","port":1,"password":"p","detour":"x"}`, tls), ErrUnsupportedSetting},
		"unknown tuic key":      {doc("tuic", `{"detour":"x"}`, tls), ErrUnsupportedSetting},
		"no settings":           {`{"outbounds":[{"protocol":"anytls"}]}`, ErrBadSetting},
		"no tls":                {doc("anytls", anytls, ""), ErrUnsupportedSetting},
		"over websocket":        {doc("anytls", anytls, `,"streamSettings":{"network":"ws","security":"tls"}`), ErrUnsupportedSetting},
		"client certificate":    {doc("anytls", anytls, `,"streamSettings":{"security":"tls","tlsSettings":{"certificates":[{}]}}`), ErrUnsupportedSetting},
		"mux":                   {doc("anytls", anytls, tls+`,"mux":{"enabled":true}`), ErrUnsupportedSetting},
		"chain":                 {doc("anytls", anytls, tls+`,"proxySettings":{"tag":"direct"}`), ErrChainedOutbound},
	} {
		if _, err := Parse(c.raw); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
	}
	// A server chosen before these methods were understood is still chosen.
	both := `{"outbounds":[{"protocol":"wireguard","settings":` + wg + `},{"protocol":"trojan","settings":{"address":"192.0.2.2","port":1,"password":"p"}}]}`
	check(t, roundTrip(t, both), "trojan", "192.0.2.2", 1, "tcp", SecurityTLS)
	tagged := strings.Replace(both, `{"protocol":"wireguard"`, `{"tag":"proxy","protocol":"wireguard"`, 1)
	check(t, roundTrip(t, tagged), "wireguard", "192.0.2.1", 1, "udp", SecurityNoise)
}

func TestOnlyCommentsAreNotAWireGuardFile(t *testing.T) {
	if isWireGuardConf("# notes\n; more\n") {
		t.Fatal("comments read as a WireGuard file")
	}
	// Two outbounds of the newer methods and no other: the first is taken.
	two := `{"outbounds":[{"protocol":"anytls","settings":{"address":"192.0.2.1","port":1,"password":"p"},"streamSettings":{"security":"tls"}},{"protocol":"anytls","settings":{}}]}`
	check(t, roundTrip(t, two), "anytls", "192.0.2.1", 1, "tcp", SecurityTLS)
}

func TestOutboundOfRefusesWhatTheEngineCannotHold(t *testing.T) {
	if _, err := outboundOf("x", func() {}, nil); !errors.Is(err, ErrBadSetting) {
		t.Fatal(err)
	}
	if err := (&Link{Protocol: protoAnyTLS, outbound: &conf.OutboundDetourConfig{TargetStrategy: "ForceIP"}}).fillOwn(); !errors.Is(err, ErrUnsupportedSetting) {
		t.Fatal(err)
	}
}

// The smoke subset's case for each method and format added after the vendored
// parser: one text that is accepted and one that is refused.
func TestEachNewInputHasAnAcceptedAndARefusedCase(t *testing.T) {
	anytls := "anytls://p@192.0.2.1:443"
	tuic := "tuic://" + ownUUID + ":p@192.0.2.1:443"
	sb := singBox(`{"type":"trojan","server":"192.0.2.1","server_port":443,"password":"p","tls":{"enabled":true}}`, "")
	sip := `{"version":1,"servers":[{"server":"192.0.2.1","server_port":8388,"password":"p","method":"aes-256-gcm"}]}`
	for name, c := range map[string]struct {
		accepted, refused, protocol string
		want                        error
	}{
		"wireguard": {wgConf(), wgConf("0.0.0.0/0, ::/0", "10.0.0.0/8"), "wireguard", ErrNotFullRoute},
		"amneziawg": {wgConf("MTU = 1380", "Jc = 2\nJmin = 1\nJmax = 2"), wgConf("MTU = 1380", "S3 = 1"), "amneziawg", ErrUnsupportedSetting},
		"tuic":      {tuic, tuic + "?disable_sni=1", "tuic", ErrUnsupportedSetting},
		"anytls":    {anytls, "anytls://p@192.0.2.1:0", "anytls", ErrBadPort},
		"sing-box":  {sb, strings.Replace(sb, `"password":"p"`, `"password":"p","detour":"x"`, 1), "trojan", ErrUnsupportedSetting},
		"SIP008":    {sip, strings.Replace(sip, `"password"`, `"plugin":"x","password"`, 1), "shadowsocks", ErrUnsupportedSetting},
	} {
		t.Run(name, func(t *testing.T) {
			l, err := Parse(c.accepted)
			if err != nil || l.Protocol != c.protocol {
				t.Fatalf("accepted case: %v %v", l, err)
			}
			if _, err := Parse(c.refused); !errors.Is(err, c.want) {
				t.Fatalf("refused case: got %v, want %v", err, c.want)
			}
		})
	}
}
