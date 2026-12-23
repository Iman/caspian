// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

import (
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/xtls/xray-core/infra/conf"
)

// Share links the vendored parser does not read. A scheme is accepted here
// only where its format is publicly described:
//
//	anytls     https://github.com/anytls/anytls-go/blob/main/docs/uri_scheme.md
//	tuic       https://github.com/daeuniverse/dae/discussions/182
//	wireguard  https://docs.incy.cc/en/share-links/
//
// pcs, the certificate digest, and fp are this box's own conventions from the
// hysteria2 and trojan links (third_party/libxray-share/stream.go).
//
// A parameter that is not listed is refused rather than dropped.

var ownSchemes = []string{"tuic://", "anytls://", "wireguard://"}

func ownScheme(line string) bool {
	line = strings.ToLower(strings.TrimSpace(line))
	for _, s := range slices.Concat(ownSchemes, wave2Schemes) {
		if strings.HasPrefix(line, s) {
			return true
		}
	}
	return false
}

// splitOwnLines takes the lines the vendored parser cannot read out of a list
// of links, plain or base64. With none, it returns the text untouched.
func splitOwnLines(text string) (rest string, own []string) {
	plain := strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(plain, "\n")
	found := false
	for _, l := range lines {
		found = found || ownScheme(l)
	}
	if !found {
		if firstLineHasVendoredScheme(plain) {
			return text, nil
		}
		decoded, ok := decodeBase64Like(plain)
		if !ok {
			return text, nil
		}
		lines = strings.Split(strings.ReplaceAll(decoded, "\r\n", "\n"), "\n")
	}
	var others []string
	for _, l := range lines {
		if ownScheme(l) {
			own = append(own, strings.TrimSpace(l))
		} else {
			others = append(others, l)
		}
	}
	if len(own) == 0 {
		return text, nil
	}
	return strings.TrimSpace(strings.Join(others, "\n")), own
}

// parseOwnLink reads one link of an ownSchemes or wave2Schemes scheme.
func parseOwnLink(line string) (name string, ob conf.OutboundDetourConfig, err error) {
	for _, s := range wave2Schemes {
		if strings.HasPrefix(strings.ToLower(line), s) {
			return parseWave2Link(line)
		}
	}
	u, uerr := url.Parse(line)
	if uerr != nil || u.User == nil {
		return "", ob, ErrNoLink
	}
	name = u.Fragment
	scheme := strings.ToLower(u.Scheme)
	q := map[string]any{}
	for k, v := range u.Query() {
		if len(v) != 1 {
			return name, ob, ErrBadSetting
		}
		q[k] = v[0]
	}
	f := newFields(q)
	switch scheme {
	case "anytls":
		ob, err = anyTLSLink(u, f)
	case "tuic":
		ob, err = tuicLink(u, f)
	default:
		name, _, _ = strings.Cut(name, "?")
		ob, err = wireGuardLink(u, f)
	}
	return name, ob, err
}

// linkPort reads the port, using def when the link names none.
func linkPort(u *url.URL, def uint16) (uint16, error) {
	if u.Port() == "" && def != 0 {
		return def, nil
	}
	n, err := strconv.ParseUint(u.Port(), 10, 16)
	if err != nil || n == 0 {
		return 0, ErrBadPort
	}
	return uint16(n), nil
}

// linkFlag reads "1" or "true" under any of the names.
func linkFlag(f *fields, names ...string) bool {
	on := false
	for _, n := range names {
		switch f.str(n) {
		case "", "0", "false":
		case "1", "true":
			on = true
		default:
			f.fail(ErrBadSetting)
		}
	}
	return on
}

func linkTLS(f *fields) tlsProfile {
	p := tlsProfile{
		ServerName: f.str("sni"),
		Insecure:   linkFlag(f, "insecure", "allow_insecure", "allowInsecure"),
		CertSHA256: f.str("pcs"),
	}
	if alpn := f.str("alpn"); alpn != "" {
		p.ALPN = strings.Split(alpn, ",")
	}
	return p
}

func anyTLSLink(u *url.URL, f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	port, err := linkPort(u, 443)
	if err != nil {
		return none, err
	}
	// The whole user part is the password. PathUnescape keeps a "+" a "+".
	// url wrote the string, so it cannot fail to unescape.
	password, _ := url.PathUnescape(u.User.String())
	p := linkTLS(f)
	p.Fingerprint = f.str("fp")
	if t := f.str("type"); t != "" && t != "tcp" {
		f.fail(ErrUnsupportedSetting)
	}
	if s := f.str("security"); s != "" && s != "tls" {
		f.fail(ErrUnsupportedSetting)
	}
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoAnyTLS, AnyTLSSettings{Address: u.Hostname(), Port: port, Password: password}, p.stream())
}

func tuicLink(u *url.URL, f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	port, err := linkPort(u, 0)
	if err != nil {
		return none, err
	}
	password, _ := u.User.Password()
	s := TUICSettings{
		Address: u.Hostname(), Port: port,
		UUID: u.User.Username(), Password: password,
		CongestionControl: f.str("congestion_control"),
		UDPRelayMode:      f.str("udp_relay_mode"),
	}
	p := linkTLS(f)
	if linkFlag(f, "disable_sni") {
		f.fail(ErrUnsupportedSetting)
	}
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoTUIC, s, p.stream())
}

func wireGuardLink(u *url.URL, f *fields) (conf.OutboundDetourConfig, error) {
	var none conf.OutboundDetourConfig
	if _, err := linkPort(u, 0); err != nil {
		return none, err
	}
	s := WireGuardSettings{
		SecretKey: u.User.Username(),
		Peers: []WireGuardPeer{{
			// A "+" that was not percent-encoded reads back as a space.
			PublicKey: strings.ReplaceAll(f.str("publickey"), " ", "+"),
			Endpoint:  net.JoinHostPort(u.Hostname(), u.Port()),
		}},
	}
	if a := f.str("address"); a != "" {
		s.Address = strings.Split(a, ",")
	}
	if m := f.str("mtu"); m != "" {
		n, err := strconv.Atoi(m)
		if err != nil {
			f.fail(ErrBadSetting)
		}
		s.MTU = n
	}
	if r := f.str("reserved"); r != "" {
		for _, part := range strings.Split(r, ",") {
			n, err := strconv.ParseUint(strings.TrimSpace(part), 10, 8)
			if err != nil {
				f.fail(ErrBadSetting)
			}
			s.Reserved = append(s.Reserved, byte(n))
		}
	}
	// Meaningless for WireGuard; the cited description calls it informational.
	f.str("allowinsecure")
	if err := f.done(); err != nil {
		return none, err
	}
	return outboundOf(protoWireGuard, s, nil)
}
