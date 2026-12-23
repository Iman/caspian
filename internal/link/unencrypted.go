// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

import (
	"encoding/json"
	"net/netip"
	"strings"

	"github.com/xtls/xray-core/common/geodata"
)

// Unencrypted reports whether this link reaches a public server with nothing
// hiding what it carries: VLESS or Trojan without TLS, REALITY or VLESS
// encryption, SOCKS without TLS, and ShadowsocksR with the cipher "none". Such
// a config runs; the panel says what it shows the internet provider.
func (l *Link) Unencrypted() bool {
	if l.Security != SecurityNone || !publicHost(l.Address) {
		return false
	}
	switch l.Protocol {
	case "trojan", "socks", protoSSR:
		return true
	case "vless":
		var s struct {
			Encryption string `json:"encryption"`
		}
		if l.outbound != nil && l.outbound.Settings != nil {
			_ = json.Unmarshal(*l.outbound.Settings, &s) // flattenSettings wrote it
		}
		return s.Encryption == "" || s.Encryption == "none"
	}
	return false
}

// publicHost draws the line the engine draws (infra/conf/xray.go,
// requiresTransportSecurity).
func publicHost(host string) bool {
	if a, err := netip.ParseAddr(host); err == nil {
		a = a.Unmap()
		return !a.IsPrivate() && !a.IsLoopback() && !a.IsLinkLocalUnicast()
	}
	return !geodata.GetPrivateDomainMatcher().MatchAny(strings.TrimSuffix(strings.ToLower(host), "."))
}
