// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

import (
	"encoding/base64"
	"encoding/json"
	"net"
	"net/url"
	"strconv"
	"strings"

	share "caspianbyoc.org/caspian/third_party/libxray-share"
	"github.com/xtls/xray-core/infra/conf"
	"gopkg.in/yaml.v3"
)

// Three documents that list servers: sing-box JSON
// (https://sing-box.sagernet.org/configuration/), SIP008
// (https://shadowsocks.org/doc/sip008.html) and the wireguard, tuic, anytls,
// mieru, ssr, hysteria and shadow-tls of a Clash profile (https://wiki.metacubex.one/en/config/proxies/),
// which the vendored Clash reader skips.
//
// From each only the servers are taken. Routing, DNS, inbounds and groups are
// this box's own business.

// add appends one entry, refused or not. A refused entry keeps its slot so
// that the numbers of the entries after it do not move.
func (p *parsed) add(name string, ob conf.OutboundDetourConfig, err error) {
	p.outbounds = append(p.outbounds, ob)
	p.names = append(p.names, name)
	p.refused = append(p.refused, err)
}

// shareOutbound hands a link this package composed to the vendored parser, so
// that a server from a JSON document is mapped exactly as the same server
// pasted as a link.
func shareOutbound(u string) (conf.OutboundDetourConfig, error) {
	cfg, err := share.ConvertShareLinksToXrayJson(u)
	if err != nil || len(cfg.OutboundConfigs) != 1 {
		return conf.OutboundDetourConfig{}, ErrBadSetting
	}
	ob := cfg.OutboundConfigs[0]
	clearSendThrough(&ob)
	return ob, nil
}

// composeLink builds scheme://user@host:port?query. The user part is escaped
// so that the parser's QueryUnescape gives it back unchanged, "+" included.
func composeLink(scheme, user, host string, port int, q url.Values) string {
	u := scheme + "://"
	if user != "" {
		u += strings.ReplaceAll(url.QueryEscape(user), "+", "%20") + "@"
	}
	u += net.JoinHostPort(host, strconv.Itoa(port))
	if len(q) != 0 {
		u += "?" + q.Encode()
	}
	return u
}

func set(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

// --- sing-box ---

type singBoxDocument struct {
	Outbounds []map[string]any `json:"outbounds"`
	Endpoints []map[string]any `json:"endpoints"`
}

// readSingBox reports whether text is a sing-box document: one whose outbounds
// or endpoints are described by "type" and none by "protocol", which is the
// engine's own word.
func readSingBox(text string) (*parsed, bool) {
	var d singBoxDocument
	if json.Unmarshal([]byte(text), &d) != nil {
		return nil, false
	}
	all := append(append([]map[string]any{}, d.Outbounds...), d.Endpoints...)
	typed := false
	for _, o := range all {
		if o["protocol"] != nil {
			return nil, false
		}
		_, ok := o["type"].(string)
		typed = typed || ok
	}
	if !typed {
		return nil, false
	}
	p := &parsed{}
	// A shadowsocks outbound that detours through a shadowtls one describes
	// one server with it, so the pair is one entry.
	shadowTLS, joined := map[string]map[string]any{}, map[string]bool{}
	for _, o := range all {
		if tag, ok := o["tag"].(string); ok && o["type"] == "shadowtls" {
			shadowTLS[tag] = o
		}
	}
	for _, o := range all {
		if tag, ok := o["detour"].(string); ok && o["type"] == "shadowsocks" && shadowTLS[tag] != nil {
			joined[tag] = true
		}
	}
	for _, o := range all {
		if tag, ok := o["tag"].(string); ok && o["type"] == "shadowtls" && joined[tag] {
			continue
		}
		f := newFields(o)
		kind := f.str("type")
		switch kind {
		case "direct", "block", "dns", "selector", "urltest":
			continue // not servers
		}
		name := f.str("tag")
		// How sing-box itself resolves and dials; this box does its own.
		f.ignore("domain_resolver", "domain_strategy", "connect_timeout",
			"tcp_fast_open", "tcp_multi_path", "udp_fragment", "udp_timeout")
		var ob conf.OutboundDetourConfig
		var err error
		if tag, _ := o["detour"].(string); kind == "shadowsocks" && shadowTLS[tag] != nil {
			f.ignore("detour", "type", "tag")
			through := newFields(shadowTLS[tag])
			through.ignore("type", "tag", "domain_resolver", "domain_strategy", "connect_timeout",
				"tcp_fast_open", "tcp_multi_path", "udp_fragment", "udp_timeout")
			ob, err = singBoxShadowTLS(f, through)
		} else {
			ob, err = singBoxOutbound(kind, f)
		}
		p.add(name, ob, err)
	}
	return p, true
}

func singBoxOutbound(kind string, f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	if kind == "wireguard" {
		return singBoxWireGuard(f)
	}
	host, port := f.str("server"), f.num("server_port", 65535)
	switch kind {
	case "naive":
		return singBoxNaive(f, host, port)
	case "hysteria":
		return singBoxHysteria(f, host, port)
	}
	q := url.Values{}
	var scheme, user string
	switch kind {
	case "vless":
		scheme, user = "vless", f.str("uuid")
		set(q, "flow", f.str("flow"))
		singBoxPacketEncoding(f)
	case "vmess":
		scheme, user = "vmess", f.str("uuid")
		set(q, "encryption", f.str("security"))
		singBoxPacketEncoding(f)
	case "trojan":
		scheme, user = "trojan", f.str("password")
	case "shadowsocks":
		scheme = "ss"
		user = base64.RawURLEncoding.EncodeToString([]byte(f.str("method") + ":" + f.str("password")))
	case "socks":
		scheme = "socks"
		if v := f.str("version"); v != "" && v != "5" {
			f.fail(ErrUnsupportedSetting)
		}
		if name, pass := f.str("username"), f.str("password"); name != "" || pass != "" {
			user = base64.RawURLEncoding.EncodeToString([]byte(name + ":" + pass))
		}
	case "hysteria2":
		scheme, user = "hysteria2", f.str("password")
		f.ignore("up_mbps", "down_mbps") // a congestion hint
		obfs := f.sub("obfs")
		if t := obfs.str("type"); t != "" {
			if t != "salamander" {
				f.fail(ErrUnsupportedSetting)
			}
			q.Set("obfs", t)
			q.Set("obfs-password", obfs.str("password"))
		}
		f.fail(obfs.done())
	case "tuic":
		s := TUICSettings{
			Address: host, Port: uint16(port),
			UUID: f.str("uuid"), Password: f.str("password"),
			CongestionControl: f.str("congestion_control"),
			UDPRelayMode:      f.str("udp_relay_mode"),
		}
		f.ignore("zero_rtt_handshake", "heartbeat")
		p := singBoxProfile(f)
		if err := f.done(); err != nil {
			return none, err
		}
		return outboundOf(protoTUIC, s, p.stream())
	case "anytls":
		s := AnyTLSSettings{Address: host, Port: uint16(port), Password: f.str("password")}
		f.ignore("idle_session_check_interval", "idle_session_timeout", "min_idle_session")
		p := singBoxProfile(f)
		if err := f.done(); err != nil {
			return none, err
		}
		return outboundOf(protoAnyTLS, s, p.stream())
	default:
		return none, ErrUnsupportedScheme
	}
	switch kind {
	case "vless", "vmess", "trojan", "hysteria2":
		singBoxTLS(f, q, kind)
		if kind != "hysteria2" {
			singBoxTransport(f, q)
		}
	}
	if err := f.done(); err != nil {
		return none, err
	}
	ob, err := shareOutbound(composeLink(scheme, user, host, port, q))
	if err == nil {
		restorePassword(&ob, kind, user)
	}
	return ob, err
}

// restorePassword writes a trojan or hysteria2 password back as it was given.
// The vendored parser reads both with QueryUnescape after url has decoded them
// (third_party/libxray-share/parse_share.go, trojanOutbound and
// hysteriaOutbound), so a "+" comes out as a space however it was escaped.
// Pasted links (list.go) and sing-box documents both come through here.
func restorePassword(ob *conf.OutboundDetourConfig, kind, password string) {
	switch kind {
	case "trojan":
		var s conf.TrojanClientConfig
		_ = json.Unmarshal(*ob.Settings, &s) // the parser marshalled it
		s.Password = password
		raw, _ := json.Marshal(s)
		msg := json.RawMessage(raw)
		ob.Settings = &msg
	case "hysteria2":
		ob.StreamSetting.HysteriaSettings.Auth = password
	}
}

func singBoxPacketEncoding(f *fields) {
	// xudp is what the engine does.
	if v := f.str("packet_encoding"); v != "" && v != "xudp" {
		f.fail(ErrUnsupportedSetting)
	}
}

// singBoxTLS maps the tls object onto the link parameters.
func singBoxTLS(f *fields, q url.Values, kind string) {
	t := f.sub("tls")
	if !t.flag("enabled") {
		// The other three are TLS by definition.
		if kind == "trojan" || kind == "hysteria2" {
			f.fail(ErrUnsupportedSetting)
		}
		f.fail(t.done())
		return
	}
	q.Set("security", "tls")
	set(q, "sni", t.str("server_name"))
	set(q, "alpn", strings.Join(t.strs("alpn"), ","))
	if t.flag("insecure") {
		q.Set("insecure", "1")
	}
	u := t.sub("utls")
	if u.flag("enabled") {
		set(q, "fp", u.str("fingerprint"))
	}
	r := t.sub("reality")
	if r.flag("enabled") {
		q.Set("security", "reality")
		set(q, "pbk", r.str("public_key"))
		set(q, "sid", r.str("short_id"))
	}
	f.fail(u.done())
	f.fail(r.done())
	f.fail(t.done())
}

func singBoxTransport(f *fields, q url.Values) {
	t := f.sub("transport")
	switch kind := t.str("type"); kind {
	case "":
	case "ws":
		q.Set("type", kind)
		set(q, "path", t.str("path"))
		h := t.sub("headers")
		set(q, "host", strings.Join(h.strs("Host"), ""))
		f.fail(h.done())
	case "httpupgrade":
		q.Set("type", kind)
		set(q, "path", t.str("path"))
		set(q, "host", t.str("host"))
	case "grpc":
		q.Set("type", kind)
		set(q, "serviceName", t.str("service_name"))
	default:
		f.fail(ErrUnsupportedTransport)
	}
	f.fail(t.done())
}

func singBoxProfile(f *fields) tlsProfile {
	t := f.sub("tls")
	if !t.flag("enabled") {
		f.fail(ErrUnsupportedSetting)
	}
	p := tlsProfile{
		ServerName: t.str("server_name"),
		ALPN:       t.strs("alpn"),
		Insecure:   t.flag("insecure"),
	}
	u := t.sub("utls")
	if u.flag("enabled") {
		p.Fingerprint = u.str("fingerprint")
	}
	f.fail(u.done())
	f.fail(t.done())
	return p
}

// singBoxWireGuard reads an endpoint (sing-box 1.11 on) or the older outbound.
func singBoxWireGuard(f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	s := WireGuardSettings{
		SecretKey: f.str("private_key"),
		MTU:       f.num("mtu", 65535),
	}
	// Interface names and worker counts are sing-box's own.
	f.ignore("name", "interface_name", "listen_port", "workers")

	peer := func(p *fields, host, port, key string) WireGuardPeer {
		w := WireGuardPeer{
			PublicKey:    p.str(key),
			PreSharedKey: p.str("pre_shared_key"),
			AllowedIPs:   p.strs("allowed_ips"),
			KeepAlive:    uint32(p.num("persistent_keepalive_interval", 65535)),
		}
		if h := p.str(host); h != "" {
			w.Endpoint = net.JoinHostPort(h, strconv.Itoa(p.num(port, 65535)))
		}
		switch v := p.take("reserved").(type) {
		case nil:
		case string:
			b, err := base64.StdEncoding.DecodeString(v)
			if err != nil {
				p.fail(ErrBadSetting)
			}
			s.Reserved = b
		case []any:
			for _, e := range v {
				n, ok := e.(float64)
				if !ok || n < 0 || n > 255 || n != float64(int(n)) {
					p.fail(ErrBadSetting)
				}
				s.Reserved = append(s.Reserved, byte(n))
			}
		default:
			p.fail(ErrBadSetting)
		}
		return w
	}

	if f.has("address") {
		s.Address = f.strs("address")
	} else {
		s.Address = f.strs("local_address")
	}
	if list, ok := f.take("peers").([]any); ok && len(list) > 0 {
		for _, e := range list {
			m, _ := e.(map[string]any)
			p := newFields(m)
			// The endpoint spells these address and port; the old outbound,
			// server and server_port.
			if p.has("server") {
				s.Peers = append(s.Peers, peer(p, "server", "server_port", "public_key"))
			} else {
				s.Peers = append(s.Peers, peer(p, "address", "port", "public_key"))
			}
			f.fail(p.done())
		}
	} else {
		w := peer(f, "server", "server_port", "peer_public_key")
		w.AllowedIPs = []string{"0.0.0.0/0", "::/0"} // the old outbound routes all
		s.Peers = []WireGuardPeer{w}
	}
	if err := f.done(); err != nil {
		return none, err
	}
	for i := range s.Peers {
		if s.Peers[i].AllowedIPs == nil {
			s.Peers[i].AllowedIPs = []string{}
		}
	}
	return outboundOf(protoWireGuard, s, nil)
}

// --- SIP008 ---

type sip008Document struct {
	Version float64          `json:"version"`
	Servers []map[string]any `json:"servers"`
}

func readSIP008(text string) (*parsed, bool) {
	var d sip008Document
	if json.Unmarshal([]byte(text), &d) != nil || d.Version != 1 || len(d.Servers) == 0 {
		return nil, false
	}
	p := &parsed{}
	for _, m := range d.Servers {
		f := newFields(m)
		f.ignore("id")
		name := f.str("remarks")
		host, port := f.str("server"), f.num("server_port", 65535)
		user := base64.RawURLEncoding.EncodeToString([]byte(f.str("method") + ":" + f.str("password")))
		// A plugin changes what is on the wire and this box runs none; a
		// non-empty "plugin" is refused by done.
		err := f.done()
		var ob conf.OutboundDetourConfig
		if err == nil {
			ob, err = shareOutbound(composeLink("ss", user, host, port, nil))
		}
		p.add(name, ob, err)
	}
	return p, true
}

// --- Clash ---

// clashOwn returns the entries of a Clash profile that the vendored reader
// skips. Text that is not such a profile gives none.
func clashOwn(text string) *parsed {
	p := &parsed{}
	var d struct {
		Proxies []map[string]any `yaml:"proxies"`
	}
	if yaml.Unmarshal([]byte(text), &d) != nil {
		return p
	}
	for _, m := range d.Proxies {
		kind, _ := m["type"].(string)
		if kind == "ss" && m["plugin"] == "shadow-tls" {
			kind = "shadow-tls"
		}
		var build func(*fields) (conf.OutboundDetourConfig, error)
		switch kind {
		case "wireguard":
			build = clashWireGuard
		case "tuic":
			build = clashTUIC
		case "anytls":
			build = clashAnyTLS
		case "shadow-tls":
			build = clashShadowTLS
		case "mieru":
			build = clashMieru
		case "ssr":
			build = clashSSR
		case "hysteria":
			build = clashHysteria
		default:
			continue
		}
		f := newFields(m)
		f.ignore("type", "udp", "tfo", "mptcp")
		name := f.str("name")
		ob, err := build(f)
		p.add(name, ob, err)
	}
	return p
}

func clashWireGuard(f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	s := WireGuardSettings{SecretKey: f.str("private-key"), MTU: f.num("mtu", 65535)}
	// DNS is this box's decision; workers is mihomo's own.
	f.ignore("dns", "remote-dns-resolve", "workers")
	for _, k := range []string{"ip", "ipv6"} {
		if a := f.str(k); a != "" {
			s.Address = append(s.Address, a)
		}
	}
	peer := func(p *fields) WireGuardPeer {
		w := WireGuardPeer{
			PublicKey:    p.str("public-key"),
			PreSharedKey: p.str("pre-shared-key"),
			Endpoint:     net.JoinHostPort(p.str("server"), strconv.Itoa(p.num("port", 65535))),
			AllowedIPs:   p.strs("allowed-ips"),
			KeepAlive:    uint32(p.num("persistent-keepalive", 65535)),
		}
		switch v := p.take("reserved").(type) {
		case nil:
		case string:
			b, err := base64.StdEncoding.DecodeString(v)
			if err != nil {
				p.fail(ErrBadSetting)
			}
			s.Reserved = b
		case []any:
			for _, e := range v {
				n, ok := e.(int)
				if !ok || n < 0 || n > 255 {
					p.fail(ErrBadSetting)
				}
				s.Reserved = append(s.Reserved, byte(n))
			}
		default:
			p.fail(ErrBadSetting)
		}
		return w
	}
	if list, ok := f.take("peers").([]any); ok {
		for _, e := range list {
			m, _ := e.(map[string]any)
			p := newFields(m)
			s.Peers = append(s.Peers, peer(p))
			f.fail(p.done())
		}
	} else {
		s.Peers = []WireGuardPeer{peer(f)}
	}
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoWireGuard, s, nil)
}

func clashProfile(f *fields) tlsProfile {
	return tlsProfile{
		ServerName: f.str("sni"),
		ALPN:       f.strs("alpn"),
		Insecure:   f.flag("skip-cert-verify"),
		CertSHA256: f.str("fingerprint"),
	}
}

func clashTUIC(f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	s := TUICSettings{
		Address: f.str("server"), Port: uint16(f.num("port", 65535)),
		UUID: f.str("uuid"), Password: f.str("password"),
		CongestionControl: f.str("congestion-controller"),
		UDPRelayMode:      f.str("udp-relay-mode"),
	}
	// Tuning of mihomo's own client.
	f.ignore("heartbeat-interval", "reduce-rtt", "request-timeout", "fast-open",
		"max-udp-relay-packet-size", "max-open-streams")
	p := clashProfile(f)
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoTUIC, s, p.stream())
}

func clashAnyTLS(f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	s := AnyTLSSettings{Address: f.str("server"), Port: uint16(f.num("port", 65535)), Password: f.str("password")}
	f.ignore("idle-session-check-interval", "idle-session-timeout", "min-idle-session")
	p := clashProfile(f)
	p.Fingerprint = f.str("client-fingerprint")
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoAnyTLS, s, p.stream())
}
