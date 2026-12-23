// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

// The import paths of the eight methods in wave2.go. Each writes that file's
// settings types; fillWave2 validates them.
//
//	naive+https  https://github.com/klzgrad/naiveproxy (config.json "proxy")
//	mierus       https://github.com/enfein/mieru (pkg/appctl/url.go)
//	mieru        the same file: base64 of its ClientConfig
//	juicity      https://github.com/juicity/juicity (cmd/server/gen_link.go)
//	hysteria     https://v1.hysteria.network/docs/uri-scheme/
//	ssr          https://github.com/shadowsocksr-backup/shadowsocks-rss/wiki/SSR-QRcode-scheme
//
// ShadowTLS has no share link and neither has a DNS tunnel. A parameter or key
// that is not read here is refused rather than dropped.

import (
	"encoding/base64"
	"encoding/json"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"caspianbyoc.org/caspian/internal/outbound"
	mierupb "github.com/enfein/mieru/v3/pkg/appctl/appctlpb"
	"github.com/xtls/xray-core/infra/conf"
	"google.golang.org/protobuf/proto"
)

var wave2Schemes = []string{"naive+https://", "mierus://", "mieru://", "juicity://", "hysteria://", "ssr://"}

// anyBase64 reads standard or URL-safe base64, padded or not.
func anyBase64(s string) (string, error) {
	s = strings.NewReplacer("-", "+", "_", "/").Replace(strings.TrimRight(strings.TrimSpace(s), "="))
	b, err := base64.RawStdEncoding.DecodeString(s)
	if err != nil {
		return "", ErrBadSetting
	}
	return string(b), nil
}

// linkQuery reads a query in which every parameter appears once.
func linkQuery(u *url.URL) (*fields, error) {
	q := map[string]any{}
	for k, v := range u.Query() {
		if len(v) != 1 {
			return nil, ErrBadSetting
		}
		q[k] = v[0]
	}
	return newFields(q), nil
}

// parseWave2Link reads one link of a wave2Schemes scheme.
func parseWave2Link(line string) (name string, ob conf.OutboundDetourConfig, err error) {
	scheme, rest, _ := strings.Cut(line, "://")
	switch scheme = strings.ToLower(scheme); scheme {
	case "ssr":
		return ssrLink(rest)
	case "mieru":
		rest, name, _ = strings.Cut(rest, "#")
		name2, ob, err := mieruConfigLink(rest)
		if name == "" {
			name = name2
		}
		return name, ob, err
	}
	u, uerr := url.Parse(line)
	if uerr != nil {
		return "", ob, ErrNoLink
	}
	name = u.Fragment
	switch scheme {
	case "naive+https":
		ob, err = naiveLink(u)
	case "mierus":
		ob, err = mieruSimpleLink(u)
	case "juicity":
		ob, err = juicityLink(u)
	default:
		ob, err = hysteria1Link(u)
	}
	return name, ob, err
}

func naiveLink(u *url.URL) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	f, err := linkQuery(u)
	if err != nil {
		return none, err
	}
	// The client always offers padding and takes the server's answer.
	f.ignore("padding")
	port, err := linkPort(u, 443)
	if err != nil {
		return none, err
	}
	if u.User == nil || (u.Path != "" && u.Path != "/") {
		return none, ErrBadSetting
	}
	if err := f.done(); err != nil {
		return none, err
	}
	password, _ := u.User.Password()
	return outboundOf(protoNaive, outbound.NaiveSettings{Address: u.Hostname(), Port: port,
		Username: u.User.Username(), Password: password}, nil)
}

func juicityLink(u *url.URL) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	f, err := linkQuery(u)
	if err != nil {
		return none, err
	}
	port, err := linkPort(u, 0)
	if err != nil {
		return none, err
	}
	if u.User == nil {
		return none, ErrBadSetting
	}
	password, _ := u.User.Password()
	s := outbound.JuicitySettings{Address: u.Hostname(), Port: port, UUID: u.User.Username(), Password: password,
		CongestionControl:     f.str("congestion_control"),
		SNI:                   f.str("sni"),
		AllowInsecure:         linkFlag(f, "insecure", "allow_insecure", "allowInsecure"),
		PinnedCertChainSHA256: f.str("pinned_certchain_sha256"),
	}
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoJuicity, s, nil)
}

// mbps reads a rate as a number of megabits per second, with or without the
// unit. Any other unit is refused.
func mbps(f *fields, v any) int {
	switch n := v.(type) {
	case nil:
		return 0
	case int:
		return n
	case float64:
		if n == float64(int(n)) {
			return int(n)
		}
	case string:
		s := strings.TrimSpace(n)
		if s == "" {
			return 0
		}
		if number, unit, _ := strings.Cut(s, " "); unit == "" || strings.EqualFold(strings.TrimSpace(unit), "mbps") {
			if i, err := strconv.Atoi(number); err == nil {
				return i
			}
		}
	}
	f.fail(ErrBadSetting)
	return 0
}

// hysteriaTransport refuses the two transports the client does not carry.
func hysteriaTransport(f *fields, v string) string {
	if v != "" && v != "udp" {
		f.fail(ErrUnsupportedSetting)
	}
	return ""
}

func hysteria1Link(u *url.URL) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	f, err := linkQuery(u)
	if err != nil {
		return none, err
	}
	port, err := linkPort(u, 0)
	if err != nil {
		return none, err
	}
	if u.User != nil {
		return none, ErrBadSetting
	}
	s := outbound.Hysteria1Settings{Address: u.Hostname(), Port: port,
		Auth:          f.str("auth"),
		SNI:           f.str("peer"),
		ALPN:          f.str("alpn"),
		AllowInsecure: linkFlag(f, "insecure"),
		UpMbps:        mbps(f, f.take("upmbps")),
		DownMbps:      mbps(f, f.take("downmbps")),
	}
	hysteriaTransport(f, f.str("protocol"))
	switch obfs, key := f.str("obfs"), f.str("obfsParam"); {
	case obfs == "" && key == "":
	case obfs == "xplus" && key != "":
		s.Obfs = key
	default:
		f.fail(ErrUnsupportedSetting)
	}
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoHysteria1, s, nil)
}

func ssrLink(body string) (string, conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	text, err := anyBase64(body)
	if err != nil {
		return "", none, err
	}
	head, query, _ := strings.Cut(text, "/?")
	// host:port:protocol:method:obfs:password, read from the right because an
	// IPv6 host holds colons of its own.
	parts := strings.Split(head, ":")
	n := len(parts)
	if n < 6 {
		return "", none, ErrBadSetting
	}
	port, err := strconv.ParseUint(parts[n-5], 10, 16)
	if err != nil {
		return "", none, ErrBadPort
	}
	password, err := anyBase64(parts[n-1])
	if err != nil {
		return "", none, err
	}
	s := outbound.SSRSettings{Address: strings.Trim(strings.Join(parts[:n-5], ":"), "[]"), Port: uint16(port),
		Protocol: parts[n-4], Method: parts[n-3], Obfs: parts[n-2], Password: password}
	values, err := url.ParseQuery(query)
	if err != nil {
		return "", none, ErrBadSetting
	}
	name := ""
	for k, v := range values {
		if len(v) != 1 {
			return name, none, ErrBadSetting
		}
		var decoded string
		if decoded, err = anyBase64(strings.ReplaceAll(v[0], " ", "+")); err != nil && v[0] != "0" {
			return name, none, err
		}
		switch k {
		case "obfsparam":
			s.ObfsParam = decoded
		case "protoparam":
			s.ProtocolParam = decoded
		case "remarks":
			name = decoded
		case "group":
		case "udpport", "uot":
			if v[0] != "0" && v[0] != "" {
				return name, none, ErrUnsupportedSetting
			}
		default:
			return name, none, ErrUnsupportedSetting
		}
	}
	ob, err := outboundOf(protoSSR, s, nil)
	return name, ob, err
}

// --- mieru ---

// mieruBinding reads "6666" or "6000-6010".
func mieruBinding(f *fields, ports, transport string) outbound.MieruBinding {
	from, to, ranged := strings.Cut(ports, "-")
	a, err := strconv.Atoi(from)
	b := 0
	if ranged && err == nil {
		b, err = strconv.Atoi(to)
	}
	if err != nil {
		f.fail(ErrBadPort)
	}
	return outbound.MieruBinding{Port: a, EndPort: b, Transport: strings.ToUpper(transport)}
}

// mieruHandshake refuses the one handshake the client has no setting for.
func mieruHandshake(f *fields, v string) {
	if v != "" && v != "HANDSHAKE_DEFAULT" && v != "HANDSHAKE_STANDARD" {
		f.fail(ErrUnsupportedSetting)
	}
}

func mieruSimpleLink(u *url.URL) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	values := u.Query()
	ports, protocols := values["port"], values["protocol"]
	values.Del("port")
	values.Del("protocol")
	u.RawQuery = values.Encode()
	f, err := linkQuery(u)
	if err != nil {
		return none, err
	}
	if u.User == nil || u.Port() != "" || len(ports) != len(protocols) {
		return none, ErrBadSetting
	}
	password, _ := u.User.Password()
	s := outbound.MieruSettings{Address: u.Hostname(), Username: u.User.Username(), Password: password,
		Multiplexing: f.str("multiplexing")}
	for i := range ports {
		s.PortBindings = append(s.PortBindings, mieruBinding(f, ports[i], protocols[i]))
	}
	if v := f.str("mtu"); v != "" {
		if s.MTU, err = strconv.Atoi(v); err != nil {
			f.fail(ErrBadSetting)
		}
	}
	f.ignore("profile") // a name for the profile on the sender's side
	mieruHandshake(f, f.str("handshake-mode"))
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoMieru, s, nil)
}

func mieruConfigLink(body string) (string, conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	text, err := anyBase64(body)
	if err != nil {
		return "", none, err
	}
	var c mierupb.ClientConfig
	if proto.Unmarshal([]byte(text), &c) != nil || len(c.ProtoReflect().GetUnknown()) != 0 {
		return "", none, ErrBadSetting
	}
	// The active profile. The rest of the document is the sender's own
	// listeners and logging.
	var p *mierupb.ClientProfile
	for _, candidate := range c.GetProfiles() {
		if candidate.GetProfileName() == c.GetActiveProfile() {
			p = candidate
		}
	}
	if p == nil && len(c.GetProfiles()) == 1 {
		p = c.GetProfiles()[0]
	}
	if p == nil {
		return "", none, ErrBadSetting
	}
	name := p.GetProfileName()
	if len(p.GetServers()) != 1 {
		return name, none, ErrManyServers
	}
	server := p.GetServers()[0]
	address := server.GetDomainName()
	if address == "" {
		address = server.GetIpAddress()
	}
	if p.TrafficPattern != nil || len(p.ProtoReflect().GetUnknown()) != 0 {
		return name, none, ErrUnsupportedSetting
	}
	if m := p.GetHandshakeMode(); m != mierupb.HandshakeMode_HANDSHAKE_DEFAULT && m != mierupb.HandshakeMode_HANDSHAKE_STANDARD {
		return name, none, ErrUnsupportedSetting
	}
	s := outbound.MieruSettings{Address: address, Username: p.GetUser().GetName(), Password: p.GetUser().GetPassword(),
		MTU: int(p.GetMtu())}
	if p.GetMultiplexing() != nil && p.GetMultiplexing().Level != nil {
		s.Multiplexing = p.GetMultiplexing().GetLevel().String()
	}
	f := newFields(nil)
	for _, b := range server.GetPortBindings() {
		ports := b.GetPortRange()
		if ports == "" {
			ports = strconv.Itoa(int(b.GetPort()))
		}
		s.PortBindings = append(s.PortBindings, mieruBinding(f, ports, b.GetProtocol().String()))
	}
	if err := f.done(); err != nil {
		return name, none, err
	}
	ob, err := outboundOf(protoMieru, s, nil)
	return name, ob, err
}

// --- the JSON objects that are not xray or sing-box documents ---

// readOwnJSON reports whether text is one of three single objects: the DNS
// tunnel's {"dnstunnel": ...}, naiveproxy's config.json and the Hysteria 1
// client config.
func readOwnJSON(text string) (*parsed, bool) {
	var m map[string]any
	if json.Unmarshal([]byte(text), &m) != nil || m["outbounds"] != nil {
		return nil, false
	}
	var build func(*fields) (conf.OutboundDetourConfig, error)
	switch {
	case m["dnstunnel"] != nil:
		build = dnsTunnelJSON
	case isNaiveJSON(m):
		build = naiveJSON
	case isHysteria1JSON(m):
		build = hysteria1JSON
	default:
		return nil, false
	}
	f := newFields(m)
	ob, err := build(f)
	p := &parsed{}
	p.add("", ob, err)
	return p, true
}

func isNaiveJSON(m map[string]any) bool {
	v, ok := m["proxy"].(string)
	return ok && (strings.HasPrefix(v, "https://") || strings.HasPrefix(v, "quic://"))
}

func isHysteria1JSON(m map[string]any) bool {
	_, ok := m["server"].(string)
	return ok && (m["up_mbps"] != nil || m["down_mbps"] != nil || m["up"] != nil || m["down"] != nil)
}

func dnsTunnelJSON(f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	d := f.sub("dnstunnel")
	s := outbound.DNSTunnelSettings{
		Domain: d.str("domain"), PublicKey: d.str("publicKey"), Transport: d.str("transport"),
		Resolver: d.str("resolver"), Username: d.str("username"), Password: d.str("password"),
		VayDNS: d.flag("vaydns"),
	}
	f.fail(d.done())
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoDNSTunnel, s, nil)
}

func naiveJSON(f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	// The local listener and its log are this box's own business.
	f.ignore("listen", "log", "log-net-log", "ssl-key-log-file", "insecure-concurrency")
	u, err := url.Parse(f.str("proxy"))
	if err != nil || u.Scheme != "https" || u.RawQuery != "" {
		return none, ErrUnsupportedSetting
	}
	if err := f.done(); err != nil {
		return none, err
	}
	return naiveLink(u)
}

// hysteriaAuth picks the authentication string: given as text, or as base64.
func hysteriaAuth(f *fields, encoded, plain string) string {
	if encoded == "" {
		return plain
	}
	decoded, err := anyBase64(encoded)
	if err != nil || plain != "" {
		f.fail(ErrBadSetting)
	}
	return decoded
}

func hysteria1JSON(f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	// Local listeners, rule files and client behaviour that changes neither
	// where nor how the connection is made.
	f.ignore("socks5", "http", "relay_tcps", "relay_udps", "relay_tun", "tun", "tproxy_tcp", "tproxy_udp",
		"redirect_tcp", "retry", "retry_interval", "quit_on_disconnect", "handshake_timeout", "idle_timeout",
		"fast_open", "lazy_start", "disable_mtu_discovery", "resolver", "resolve_preference")
	host, ports, err := net.SplitHostPort(f.str("server"))
	if err != nil {
		return none, ErrBadPort
	}
	s := outbound.Hysteria1Settings{Address: host,
		Obfs: f.str("obfs"), SNI: f.str("server_name"), ALPN: f.str("alpn"),
		AllowInsecure:  f.flag("insecure"),
		UpMbps:         mbps(f, f.take("up_mbps")),
		DownMbps:       mbps(f, f.take("down_mbps")),
		RecvWindowConn: uint64(f.num("recv_window_conn", 1<<30)),
		RecvWindow:     uint64(f.num("recv_window", 1<<30)),
		HopInterval:    f.num("hop_interval", 86400),
	}
	if up := mbps(f, f.take("up")); up != 0 {
		s.UpMbps = up
	}
	if down := mbps(f, f.take("down")); down != 0 {
		s.DownMbps = down
	}
	s.Auth = hysteriaAuth(f, f.str("auth"), f.str("auth_str"))
	hysteriaTransport(f, f.str("protocol"))
	if n, err := strconv.ParseUint(ports, 10, 16); err == nil {
		s.Port = uint16(n)
	} else {
		s.Ports = ports
	}
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoHysteria1, s, nil)
}

// --- Tor bridge lines ---

var plainBridge = regexp.MustCompile(`^(\[[0-9A-Fa-f:.]+\]|[0-9.]+):[0-9]+(\s+\$?[0-9A-Fa-f]{40})?$`)

// bridgeLines returns the lines of text when every line that says anything
// looks like a bridge line. Lines the Tor client refuses, snowflake among
// them, count as bridge lines here so that the refusal names them as settings.
func bridgeLines(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if strings.EqualFold(f[0], "bridge") && len(f) > 1 {
			f = f[1:]
		}
		switch f[0] {
		case "obfs4", "webtunnel", "meek_lite", "snowflake":
		default:
			if !plainBridge.MatchString(strings.Join(f, " ")) {
				return nil
			}
		}
		out = append(out, line)
	}
	return out
}

func parseBridges(lines []string) *parsed {
	ob, err := outboundOf(protoTor, outbound.TorSettings{Bridges: lines}, nil)
	p := &parsed{}
	p.add("", ob, err)
	return p
}

// --- sing-box ---

// singBoxNaive reads a naive outbound.
func singBoxNaive(f *fields, host string, port int) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	s := outbound.NaiveSettings{Address: host, Port: uint16(port), Username: f.str("username"), Password: f.str("password")}
	f.ignore("insecure_concurrency", "network")
	t := f.sub("tls")
	if !t.flag("enabled") {
		f.fail(ErrUnsupportedSetting)
	}
	s.ServerName = t.str("server_name")
	f.fail(t.done())
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoNaive, s, nil)
}

// singBoxHysteria reads a hysteria (version 1) outbound.
func singBoxHysteria(f *fields, host string, port int) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	s := outbound.Hysteria1Settings{Address: host, Port: uint16(port),
		Obfs:           f.str("obfs"),
		UpMbps:         mbps(f, f.take("up_mbps")),
		DownMbps:       mbps(f, f.take("down_mbps")),
		RecvWindowConn: uint64(f.num("recv_window_conn", 1<<30)),
		RecvWindow:     uint64(f.num("recv_window", 1<<30)),
	}
	f.ignore("disable_mtu_discovery", "network")
	if up := mbps(f, f.take("up")); up != 0 {
		s.UpMbps = up
	}
	if down := mbps(f, f.take("down")); down != 0 {
		s.DownMbps = down
	}
	s.Auth = hysteriaAuth(f, f.str("auth"), f.str("auth_str"))
	var ranges []string
	for _, r := range f.strs("server_ports") {
		ranges = append(ranges, strings.Replace(r, ":", "-", 1))
	}
	s.Ports = strings.Join(ranges, ",")
	if v := f.str("hop_interval"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d%time.Second != 0 {
			f.fail(ErrBadSetting)
		}
		s.HopInterval = int(d / time.Second)
	}
	t := f.sub("tls")
	if !t.flag("enabled") {
		f.fail(ErrUnsupportedSetting)
	}
	s.SNI = t.str("server_name")
	s.AllowInsecure = t.flag("insecure")
	s.CA = strings.Join(t.strs("certificate"), "\n")
	if alpn := t.strs("alpn"); len(alpn) == 1 {
		s.ALPN = alpn[0]
	} else if len(alpn) > 1 {
		f.fail(ErrUnsupportedSetting)
	}
	f.fail(t.done())
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoHysteria1, s, nil)
}

// singBoxShadowTLS joins a shadowsocks outbound and the shadowtls outbound it
// detours through into the one server the two describe.
func singBoxShadowTLS(f, through *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	// The destination of the outer connection is the shadowtls server, so the
	// inner server and port are not used.
	f.take("server")
	f.take("server_port")
	s := outbound.ShadowTLSSettings{Method: f.str("method"), Key: f.str("password")}
	if v := f.str("network"); v != "" && v != "tcp" {
		f.fail(ErrUnsupportedSetting)
	}
	s.Address = through.str("server")
	s.Port = uint16(through.num("server_port", 65535))
	s.Version = through.num("version", 3)
	s.Password = through.str("password")
	// sing-box reads an absent version as 1, which this box does not speak.
	if s.Version < 2 {
		f.fail(ErrUnsupportedSetting)
	}
	t := through.sub("tls")
	if !t.flag("enabled") || t.flag("insecure") {
		f.fail(ErrUnsupportedSetting)
	}
	s.ServerName = t.str("server_name")
	u := t.sub("utls")
	if u.flag("enabled") {
		if v := u.str("fingerprint"); v != "" && v != "chrome" {
			f.fail(ErrUnsupportedSetting)
		}
	}
	f.fail(u.done())
	f.fail(t.done())
	f.fail(through.done())
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoShadowTLS, s, nil)
}

// --- Clash ---

func clashShadowTLS(f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	s := outbound.ShadowTLSSettings{Address: f.str("server"), Port: uint16(f.num("port", 65535)),
		Method: f.str("cipher"), Key: f.str("password"), Version: 2} // mihomo's default
	f.ignore("plugin")
	if v := f.str("client-fingerprint"); v != "" && v != "chrome" {
		f.fail(ErrUnsupportedSetting)
	}
	o := f.sub("plugin-opts")
	s.ServerName, s.Password = o.str("host"), o.str("password")
	if o.has("version") {
		s.Version = o.num("version", 3)
	}
	// Version 1 has no password, and this box speaks 2 and 3.
	if s.Version < 2 || o.flag("skip-cert-verify") {
		f.fail(ErrUnsupportedSetting)
	}
	f.fail(o.done())
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoShadowTLS, s, nil)
}

func clashMieru(f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	s := outbound.MieruSettings{Address: f.str("server"), Username: f.str("username"), Password: f.str("password"),
		Multiplexing: f.str("multiplexing")}
	ports := f.str("port-range")
	if p := f.num("port", 65535); p != 0 {
		if ports != "" {
			f.fail(ErrBadSetting)
		}
		ports = strconv.Itoa(p)
	}
	s.PortBindings = []outbound.MieruBinding{mieruBinding(f, ports, f.str("transport"))}
	mieruHandshake(f, f.str("handshake-mode"))
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoMieru, s, nil)
}

func clashSSR(f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	s := outbound.SSRSettings{Address: f.str("server"), Port: uint16(f.num("port", 65535)),
		Method: f.str("cipher"), Password: f.str("password"),
		Protocol: f.str("protocol"), ProtocolParam: f.str("protocol-param"),
		Obfs: f.str("obfs"), ObfsParam: f.str("obfs-param")}
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoSSR, s, nil)
}

func clashHysteria(f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	s := outbound.Hysteria1Settings{Address: f.str("server"), Port: uint16(f.num("port", 65535)),
		Ports: f.str("ports"), Obfs: f.str("obfs"), SNI: f.str("sni"),
		AllowInsecure:  f.flag("skip-cert-verify"),
		RecvWindowConn: uint64(f.num("recv-window-conn", 1<<30)),
		RecvWindow:     uint64(f.num("recv-window", 1<<30)),
		HopInterval:    f.num("hop-interval", 86400),
		UpMbps:         mbps(f, f.take("up")),
		DownMbps:       mbps(f, f.take("down")),
	}
	f.ignore("fast-open", "disable-mtu-discovery")
	if up := f.num("up-speed", 100000); up != 0 {
		s.UpMbps = up
	}
	if down := f.num("down-speed", 100000); down != 0 {
		s.DownMbps = down
	}
	s.Auth = hysteriaAuth(f, f.str("auth"), f.str("auth-str"))
	hysteriaTransport(f, f.str("protocol"))
	hysteriaTransport(f, f.str("obfs-protocol"))
	if alpn := f.strs("alpn"); len(alpn) == 1 {
		s.ALPN = alpn[0]
	} else if len(alpn) > 1 {
		f.fail(ErrUnsupportedSetting)
	}
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoHysteria1, s, nil)
}
