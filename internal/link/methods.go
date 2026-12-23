// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

import (
	"encoding/hex"
	"encoding/json"
	"net"
	"net/netip"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/xtls/xray-core/infra/conf"
)

// Four methods that the vendored share parser does not know. WireGuard is in
// the engine itself; the other three are outbounds of this program
// (internal/methods). Every import path (share link, WireGuard file, Clash,
// sing-box, pasted engine JSON) writes the settings types below, and fillOwn
// validates them, so there is one place that says what is accepted.
const (
	protoWireGuard = "wireguard"
	protoAmneziaWG = "amneziawg"
	protoTUIC      = "tuic"
	protoAnyTLS    = "anytls"
)

func isOwnProtocol(p string) bool {
	switch p {
	case protoWireGuard, protoAmneziaWG, protoTUIC, protoAnyTLS,
		protoShadowTLS, protoNaive, protoMieru, protoJuicity, protoHysteria1,
		protoDNSTunnel, protoSSR, protoTor:
		return true
	}
	return false
}

// SecurityNoise is WireGuard's and AmneziaWG's own encryption.
const SecurityNoise Security = "noise"

// SecurityOwn is a method's own encryption, without TLS to the server: mieru,
// ShadowsocksR, the DNS tunnel and Tor.
const SecurityOwn Security = "own"

// WireGuardSettings is the settings object of a wireguard or amneziawg
// outbound. The keys are the engine's own (infra/conf/wireguard.go); the
// AmneziaWG parameters are the names its configuration files use.
type WireGuardSettings struct {
	SecretKey      string          `json:"secretKey"`
	Address        []string        `json:"address"`
	Peers          []WireGuardPeer `json:"peers"`
	MTU            int             `json:"mtu,omitempty"`
	Workers        int             `json:"workers,omitempty"`
	Reserved       []byte          `json:"reserved,omitempty"`
	DomainStrategy string          `json:"domainStrategy,omitempty"`
	// NoKernelTun is always written true. Without it the engine creates a
	// kernel tunnel device with its own routing rules on a Linux machine that
	// has CAP_NET_ADMIN, beside the ones this program owns.
	NoKernelTun bool `json:"noKernelTun"`

	AmneziaWG
}

// WireGuardPeer is the one peer of a WireGuard or AmneziaWG profile.
type WireGuardPeer struct {
	PublicKey    string `json:"publicKey"`
	PreSharedKey string `json:"preSharedKey,omitempty"`
	Endpoint     string `json:"endpoint"`
	KeepAlive    uint32 `json:"keepAlive,omitempty"`
	// No omitempty: an empty list must stay an empty list, because an absent
	// one means "everything" to the engine.
	AllowedIPs []string `json:"allowedIPs"`
}

// AmneziaWG holds the obfuscation parameters amneziawg-go v1.0.4 understands.
type AmneziaWG struct {
	Jc    int    `json:"jc,omitempty"`
	Jmin  int    `json:"jmin,omitempty"`
	Jmax  int    `json:"jmax,omitempty"`
	S1    int    `json:"s1,omitempty"`
	S2    int    `json:"s2,omitempty"`
	H1    uint32 `json:"h1,omitempty"`
	H2    uint32 `json:"h2,omitempty"`
	H3    uint32 `json:"h3,omitempty"`
	H4    uint32 `json:"h4,omitempty"`
	I1    string `json:"i1,omitempty"`
	I2    string `json:"i2,omitempty"`
	I3    string `json:"i3,omitempty"`
	I4    string `json:"i4,omitempty"`
	I5    string `json:"i5,omitempty"`
	J1    string `json:"j1,omitempty"`
	J2    string `json:"j2,omitempty"`
	J3    string `json:"j3,omitempty"`
	ITime int64  `json:"itime,omitempty"`
}

// TUICSettings is the settings object of a tuic outbound.
type TUICSettings struct {
	Address           string `json:"address"`
	Port              uint16 `json:"port"`
	UUID              string `json:"uuid"`
	Password          string `json:"password"`
	CongestionControl string `json:"congestionControl,omitempty"`
	UDPRelayMode      string `json:"udpRelayMode,omitempty"`
}

// AnyTLSSettings is the settings object of an anytls outbound.
type AnyTLSSettings struct {
	Address  string `json:"address"`
	Port     uint16 `json:"port"`
	Password string `json:"password"`
}

// outboundOf builds the engine's outbound structure from a protocol name, a
// settings value and, for the TLS methods, a stream object.
func outboundOf(protocol string, settings, stream any) (conf.OutboundDetourConfig, error) {
	doc := map[string]any{"protocol": protocol, "settings": settings}
	if stream != nil {
		doc["streamSettings"] = stream
	}
	var ob conf.OutboundDetourConfig
	raw, err := json.Marshal(doc)
	if err == nil {
		err = json.Unmarshal(raw, &ob)
	}
	if err != nil {
		return conf.OutboundDetourConfig{}, ErrBadSetting
	}
	return ob, nil
}

// strictDecode refuses any key the type does not name.
func strictDecode(raw *json.RawMessage, into any) error {
	if raw == nil {
		return ErrBadSetting
	}
	dec := json.NewDecoder(strings.NewReader(string(*raw)))
	dec.DisallowUnknownFields()
	if dec.Decode(into) != nil {
		return ErrUnsupportedSetting
	}
	return nil
}

// fillOwn validates one of this program's outbounds, writes its settings back in
// canonical form and sets the display fields.
func (l *Link) fillOwn() error {
	ob := l.outbound
	if ob.MuxSettings != nil && ob.MuxSettings.Enabled || ob.TargetStrategy != "" {
		return ErrUnsupportedSetting
	}
	switch l.Protocol {
	case protoWireGuard, protoAmneziaWG, protoTUIC, protoAnyTLS:
	default:
		return l.fillWave2()
	}
	var settings any
	var err error
	switch l.Protocol {
	case protoWireGuard, protoAmneziaWG:
		settings, err = l.fillWireGuard()
	case protoTUIC:
		var s TUICSettings
		if err = strictDecode(ob.Settings, &s); err == nil {
			err = l.fillTUIC(&s)
		}
		settings = s
	default:
		var s AnyTLSSettings
		if err = strictDecode(ob.Settings, &s); err == nil {
			err = l.fillAnyTLS(&s)
		}
		settings = s
	}
	if err != nil {
		return err
	}
	raw, _ := json.Marshal(settings) // strings and numbers only
	msg := json.RawMessage(raw)
	ob.Settings = &msg
	return nil
}

var hostNameRE = regexp.MustCompile(`^[A-Za-z0-9_]([A-Za-z0-9_.\-]*[A-Za-z0-9_.])?$`)

// server checks and records the address and port.
func (l *Link) server(address string, port uint16) error {
	if _, err := netip.ParseAddr(address); err != nil && !hostNameRE.MatchString(address) {
		return ErrBadAddress
	}
	if port == 0 {
		return ErrBadPort
	}
	l.Address, l.Port = address, port
	return nil
}

func splitEndpoint(endpoint string) (string, uint16, error) {
	host, port, err := net.SplitHostPort(endpoint)
	if err != nil {
		return "", 0, ErrBadPort
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil {
		return "", 0, ErrBadPort
	}
	return host, uint16(n), nil
}

// wireGuardKey accepts what the engine accepts and requires 32 bytes of it.
func wireGuardKey(s string) error {
	h, err := conf.ParseWireGuardKey(s)
	if err != nil {
		return ErrBadKey
	}
	if b, err := hex.DecodeString(h); err != nil || len(b) != 32 {
		return ErrBadKey
	}
	return nil
}

func (l *Link) fillWireGuard() (any, error) {
	ob := l.outbound
	if ob.StreamSetting != nil && !reflect.DeepEqual(*ob.StreamSetting, conf.StreamConfig{}) {
		return nil, ErrUnsupportedSetting
	}
	var s WireGuardSettings
	if err := strictDecode(ob.Settings, &s); err != nil {
		return nil, err
	}
	switch {
	case len(s.Peers) > 1:
		return nil, ErrManyPeers
	case len(s.Peers) == 0 || len(s.Address) == 0:
		return nil, ErrBadSetting
	case len(s.Reserved) != 0 && len(s.Reserved) != 3,
		s.MTU != 0 && (s.MTU < 576 || s.MTU > 9000):
		return nil, ErrBadSetting
	}
	if err := wireGuardKey(s.SecretKey); err != nil {
		return nil, err
	}
	for i, a := range s.Address {
		// The interface address. A prefix length has no meaning inside the
		// tunnel and the engine refuses any but /32 and /128.
		host, _, _ := strings.Cut(strings.TrimSpace(a), "/")
		addr, err := netip.ParseAddr(host)
		if err != nil {
			return nil, ErrBadSetting
		}
		s.Address[i] = addr.String()
	}
	p := &s.Peers[0]
	if err := wireGuardKey(p.PublicKey); err != nil {
		return nil, err
	}
	if p.PreSharedKey != "" {
		if err := wireGuardKey(p.PreSharedKey); err != nil {
			return nil, err
		}
	}
	host, port, err := splitEndpoint(p.Endpoint)
	if err != nil {
		return nil, err
	}
	if err := l.server(host, port); err != nil {
		return nil, err
	}
	if p.AllowedIPs == nil {
		p.AllowedIPs = []string{"0.0.0.0/0", "::/0"}
	}
	full := false
	for _, a := range p.AllowedIPs {
		prefix, err := netip.ParsePrefix(a)
		if err != nil {
			return nil, ErrBadSetting
		}
		full = full || (prefix.Bits() == 0 && prefix.Addr().Is4())
	}
	// This box sends everything through the server. A profile that routes only
	// part of the internet would drop the rest, so it is refused.
	if !full {
		return nil, ErrNotFullRoute
	}
	if l.Protocol == protoWireGuard && s.AmneziaWG != (AmneziaWG{}) {
		return nil, ErrUnsupportedSetting
	}
	if err := s.AmneziaWG.check(); err != nil {
		return nil, err
	}
	// The engine no longer has either; both concerned its own name lookups.
	s.Workers, s.DomainStrategy = 0, ""
	s.NoKernelTun = true
	l.Network, l.Security = "udp", SecurityNoise
	return s, nil
}

// check mirrors the rules amneziawg-go v1.0.4 applies when the device is
// configured (device/device.go, handlePostConfig), so that they are reported
// at import rather than at the first connection.
func (a AmneziaWG) check() error {
	if a.Jc < 0 || a.Jc > 128 || a.Jmin < 0 || a.Jmax < a.Jmin || a.Jmax > 1280 ||
		a.S1 < 0 || a.S1 > 1280 || a.S2 < 0 || a.S2 > 1280 || a.ITime < 0 {
		return ErrBadSetting
	}
	// An initiation is 148 bytes and a response 92; the padded sizes are how
	// the receiver tells them apart.
	if (a.S1 != 0 || a.S2 != 0) && 148+a.S1 == 92+a.S2 {
		return ErrBadSetting
	}
	var seen []uint32
	for i, h := range []uint32{a.H1, a.H2, a.H3, a.H4} {
		def := uint32(i + 1)
		if h == 0 {
			h = def
		}
		// The library reads 1 to 4 as "the default", whichever was written.
		if h <= 4 && h != def || slices.Contains(seen, h) {
			return ErrBadSetting
		}
		seen = append(seen, h)
	}
	for _, s := range []string{a.I1, a.I2, a.I3, a.I4, a.I5, a.J1, a.J2, a.J3} {
		if strings.ContainsAny(s, "\r\n") {
			return ErrBadSetting
		}
	}
	return nil
}

// requireTLS refuses a stream that is anything but TLS over plain TCP with the
// settings these two methods can honour.
func (l *Link) requireTLS(allowFingerprint bool) error {
	ss := l.outbound.StreamSetting
	if ss == nil || ss.Security != string(SecurityTLS) {
		return ErrUnsupportedSetting
	}
	rest := *ss
	rest.Security, rest.TLSSettings = "", nil
	if rest.Network != nil && (*rest.Network == "tcp" || *rest.Network == "raw") {
		rest.Network = nil
	}
	if !reflect.DeepEqual(rest, conf.StreamConfig{}) {
		return ErrUnsupportedSetting
	}
	l.fillMissingServerName()
	t := *ss.TLSSettings
	t.ServerName, t.ALPN, t.AllowInsecure, t.PinnedPeerCertSha256 = "", nil, false, ""
	if allowFingerprint {
		t.Fingerprint = ""
	}
	if !reflect.DeepEqual(t, conf.TLSConfig{}) {
		return ErrUnsupportedSetting
	}
	l.Security, l.ServerName, l.Fingerprint = SecurityTLS, ss.TLSSettings.ServerName, ss.TLSSettings.Fingerprint
	return nil
}

func (l *Link) fillTUIC(s *TUICSettings) error {
	if err := l.server(s.Address, s.Port); err != nil {
		return err
	}
	if !validUUID(s.UUID) {
		return ErrBadUUID
	}
	switch {
	case s.Password == "":
		return ErrBadSetting
	case !slices.Contains([]string{"", "cubic", "new_reno", "bbr"}, s.CongestionControl),
		!slices.Contains([]string{"", "native", "quic"}, s.UDPRelayMode):
		return ErrUnsupportedSetting
	}
	l.Network = "udp"
	if err := l.requireTLS(false); err != nil {
		return err
	}
	// QUIC needs an ALPN and TUIC servers expect h3 unless told otherwise.
	if tls := l.outbound.StreamSetting.TLSSettings; tls.ALPN == nil || len(*tls.ALPN) == 0 {
		h3 := conf.StringList{"h3"}
		tls.ALPN = &h3
	}
	return nil
}

func (l *Link) fillAnyTLS(s *AnyTLSSettings) error {
	if err := l.server(s.Address, s.Port); err != nil {
		return err
	}
	if s.Password == "" {
		return ErrBadSetting
	}
	l.Network = "tcp"
	return l.requireTLS(true)
}
