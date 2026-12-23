// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

// Eight methods that are outbounds of this program, each on a client package
// under internal/outbound, whose settings types every import path writes.

import (
	"encoding/json"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/xtls/xray-core/infra/conf"

	"caspianbyoc.org/caspian/internal/outbound"
)

const (
	protoShadowTLS = "shadowtls"
	protoNaive     = "naive"
	protoMieru     = "mieru"
	protoJuicity   = "juicity"
	protoHysteria1 = "hysteria1"
	protoDNSTunnel = "dnstunnel"
	protoSSR       = "ssr"
	protoTor       = "tor"
)

// CarriesUDP reports whether the method can carry datagrams. One that cannot
// has its UDP dropped, never sent another way, and asks its resolvers over TCP.
func (l *Link) CarriesUDP() bool {
	switch l.Protocol {
	case protoShadowTLS, protoNaive, protoDNSTunnel, protoTor:
		return false
	}
	return true
}

// ServerHosts is every host the engine may dial for this link. Each one has to
// be resolved and routed outside the tunnel before the tunnel is up. It is one
// host except for Tor, which dials every bridge or front.
func (l *Link) ServerHosts() []string {
	if len(l.Hosts) != 0 {
		return slices.Clone(l.Hosts)
	}
	return []string{l.Address}
}

// TorBridges is the bridge lines of a Tor link, and nil for any other.
func (l *Link) TorBridges() []string {
	if l.Protocol != protoTor || l.outbound == nil || l.outbound.Settings == nil {
		return nil
	}
	var s outbound.TorSettings
	_ = json.Unmarshal(*l.outbound.Settings, &s) // fillWave2 wrote it
	return s.Bridges
}

// checkDataDir stands in for the real data directory where only the bridge
// lines are being checked.
var checkDataDir = filepath.Join(os.TempDir(), "caspian-tor-check")

// wave2 decodes one settings object and asks its client package whether it
// takes it.
func wave2[T any](ob *conf.OutboundDetourConfig, s *T, config func(T) interface{ Validate() error }) error {
	if err := strictDecode(ob.Settings, s); err != nil {
		return err
	}
	if config(*s).Validate() != nil {
		return ErrBadSetting
	}
	return nil
}

// fillWave2 validates one of the eight outbounds, writes its settings back in
// canonical form and sets the display fields.
func (l *Link) fillWave2() error {
	ob := l.outbound
	if ob.StreamSetting != nil && !reflect.DeepEqual(*ob.StreamSetting, conf.StreamConfig{}) {
		return ErrUnsupportedSetting
	}
	ob.StreamSetting = nil
	var settings any
	var err error
	switch l.Protocol {
	case protoShadowTLS:
		var s outbound.ShadowTLSSettings
		if err = l.server(addressOf(ob)); err == nil {
			err = wave2(ob, &s, func(s outbound.ShadowTLSSettings) interface{ Validate() error } { return s.Config() })
		}
		l.Network, l.Security, l.ServerName, settings = "tcp", SecurityTLS, s.ServerName, s
	case protoNaive:
		var s outbound.NaiveSettings
		if err = l.server(addressOf(ob)); err == nil {
			err = wave2(ob, &s, func(s outbound.NaiveSettings) interface{ Validate() error } { return s.Config() })
		}
		l.Network, l.Security, settings = "tcp", SecurityTLS, s
		if l.ServerName = s.ServerName; l.ServerName == "" {
			l.ServerName = l.Address
		}
	case protoMieru:
		var s outbound.MieruSettings
		if err = wave2(ob, &s, func(s outbound.MieruSettings) interface{ Validate() error } { return s.Config() }); err == nil {
			// The first TCP binding is the one a probe can dial.
			first := s.PortBindings[0]
			l.Network = "udp"
			for _, b := range s.PortBindings {
				if strings.EqualFold(b.Transport, "TCP") {
					first, l.Network = b, "tcp"
					break
				}
			}
			err = l.server(s.Address, uint16(first.Port))
		}
		l.Security, settings = SecurityOwn, s
	case protoJuicity:
		var s outbound.JuicitySettings
		if err = l.server(addressOf(ob)); err == nil {
			err = wave2(ob, &s, func(s outbound.JuicitySettings) interface{ Validate() error } { return s.Config() })
		}
		if err == nil && !validUUID(s.UUID) {
			err = ErrBadUUID
		}
		l.Network, l.Security, settings = "udp", SecurityTLS, s
		if l.ServerName = s.SNI; l.ServerName == "" {
			l.ServerName = l.Address
		}
	case protoHysteria1:
		var s outbound.Hysteria1Settings
		if err = wave2(ob, &s, func(s outbound.Hysteria1Settings) interface{ Validate() error } { return s.Config() }); err == nil {
			port := s.Port
			if port == 0 {
				first, _, _ := strings.Cut(s.Ports, ",")
				first, _, _ = strings.Cut(first, "-")
				n, _ := strconv.ParseUint(strings.TrimSpace(first), 10, 16)
				port = uint16(n)
			}
			err = l.server(s.Address, port)
		}
		l.Network, l.Security, settings = "udp", SecurityTLS, s
		if l.ServerName = s.SNI; l.ServerName == "" {
			l.ServerName = l.Address
		}
	case protoDNSTunnel:
		var s outbound.DNSTunnelSettings
		if err = wave2(ob, &s, func(s outbound.DNSTunnelSettings) interface{ Validate() error } { return s.Config() }); err == nil {
			// The resolver is what is dialled; the tunnel domain never is.
			err = l.endpoints(s.Config().Endpoints())
		}
		l.Network, l.Security, settings = s.Transport, SecurityOwn, s
	case protoSSR:
		var s outbound.SSRSettings
		if err = l.server(addressOf(ob)); err == nil {
			err = wave2(ob, &s, func(s outbound.SSRSettings) interface{ Validate() error } { return s.Config() })
		}
		l.Network, l.Security, settings = "tcp", SecurityOwn, s
		if strings.EqualFold(s.Method, "none") || strings.EqualFold(s.Method, "dummy") {
			l.Security = SecurityNone
		}
	default:
		var s outbound.TorSettings
		if err = wave2(ob, &s, func(s outbound.TorSettings) interface{ Validate() error } { return s.Config(checkDataDir) }); err == nil {
			err = l.endpoints(s.Config(checkDataDir).Endpoints())
		}
		if err != nil && hasSnowflake(s.Bridges) {
			err = ErrSnowflake
		}
		l.Network, l.Security, settings = "tcp", SecurityOwn, s
	}
	if err != nil {
		return err
	}
	raw, _ := json.Marshal(settings) // strings, numbers and booleans only
	msg := json.RawMessage(raw)
	ob.Settings = &msg
	return nil
}

// hasSnowflake reports whether a bridge line names the Snowflake transport.
func hasSnowflake(lines []string) bool {
	for _, line := range lines {
		f := strings.Fields(line)
		if len(f) > 1 && strings.EqualFold(f[0], "bridge") {
			f = f[1:]
		}
		if len(f) > 0 && f[0] == "snowflake" {
			return true
		}
	}
	return false
}

// addressOf reads the server before the settings are checked, so that a
// missing address or port is named as that.
func addressOf(ob *conf.OutboundDetourConfig) (string, uint16) {
	var s struct {
		Address string `json:"address"`
		Port    uint16 `json:"port"`
	}
	if ob.Settings != nil {
		_ = json.Unmarshal(*ob.Settings, &s)
	}
	return s.Address, s.Port
}

// endpoints records every host:port a method dials. One that cannot be listed
// has no route outside the tunnel, so it is refused.
func (l *Link) endpoints(list []string) error {
	if len(list) == 0 {
		return ErrBadAddress
	}
	var hosts []string
	for i, e := range list {
		host, port, err := splitEndpoint(e)
		if err != nil {
			return err
		}
		var one Link
		if err := one.server(host, port); err != nil {
			return err
		}
		if a, err := netip.ParseAddr(host); err == nil && a.Zone() != "" {
			return ErrBadAddress
		}
		if i == 0 {
			l.Address, l.Port = host, port
		}
		if !slices.Contains(hosts, host) {
			hosts = append(hosts, host)
		}
	}
	if len(hosts) > 1 {
		l.Hosts = hosts
	}
	return nil
}
