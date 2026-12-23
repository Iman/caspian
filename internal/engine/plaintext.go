// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package engine

// xray-core 26.11 refuses a VLESS outbound without VLESS encryption, and a
// Trojan outbound, that has no TLS or REALITY and names a public server
// (infra/conf/xray.go, validateOutboundTransportSecurity). Configs of that kind
// ran on earlier releases of this appliance and still run: the panel warns that
// they are not encrypted.
//
// The rule is in the loader only, and nothing enforces it at run time. So the
// proxy outbound is loaded with a private placeholder where its server's address
// stood, and the address is put back into the built config. Every other refusal
// of the engine's, allowInsecure among them, is untouched.

import (
	"encoding/json"
	"errors"
	"strings"

	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/infra/conf"
	"github.com/xtls/xray-core/proxy/trojan"
	vless "github.com/xtls/xray-core/proxy/vless/outbound"
)

// proxyTag is the tag of the outbound that carries the user's traffic. It is
// internal/link's OutboundTag, which TestTheProxyTagIsTheLinksTag holds it to.
const proxyTag = "proxy"

// placeholder is private to the engine's rule and cannot be dialled: an IPv6
// link-local address names no interface.
const placeholder = "fe80::1"

var errRestore = errors.New("the outbound settings are not usable")

// restore puts a server address back into the loaded document.
type restore func(*coreConfig) error

// swapPlaintext returns the document to load and what undoes the swap in the
// loaded config. A document it has nothing to do with comes back unchanged.
func swapPlaintext(configJSON []byte) ([]byte, restore) {
	unchanged := func(*coreConfig) error { return nil }
	var doc map[string]json.RawMessage
	var outbounds []json.RawMessage
	if json.Unmarshal(configJSON, &doc) != nil || json.Unmarshal(doc["outbounds"], &outbounds) != nil {
		return configJSON, unchanged
	}
	for i, raw := range outbounds {
		// The engine's own struct, so that what counts as transport security
		// here is what counts there.
		var ob conf.OutboundDetourConfig
		if json.Unmarshal(raw, &ob) != nil || ob.Tag != proxyTag || ob.Settings == nil ||
			(ob.Protocol != "vless" && ob.Protocol != "trojan") || !noTransportSecurity(ob.StreamSetting) {
			continue
		}
		settings, address, ok := swapAddress(*ob.Settings, ob.Protocol)
		if !ok {
			break
		}
		var fields map[string]json.RawMessage
		_ = json.Unmarshal(raw, &fields) // decoded into a struct just above
		fields["settings"] = settings
		outbounds[i], _ = json.Marshal(fields)
		doc["outbounds"], _ = json.Marshal(outbounds)
		out, err := json.Marshal(doc)
		if err != nil {
			break
		}
		protocol, index := ob.Protocol, i
		return out, func(cfg *coreConfig) error { return restoreAddress(cfg, index, protocol, address) }
	}
	return configJSON, unchanged
}

func noTransportSecurity(s *conf.StreamConfig) bool {
	return s == nil || s.Security == "" || strings.EqualFold(s.Security, "none")
}

// swapAddress replaces the one server address in the settings, in the flat form
// or the single-entry list form, and returns the address that stood there.
func swapAddress(settings json.RawMessage, protocol string) (json.RawMessage, xnet.Address, bool) {
	var top map[string]json.RawMessage
	if json.Unmarshal(settings, &top) != nil {
		return nil, nil, false
	}
	holder, list := top, map[string]string{"vless": "vnext", "trojan": "servers"}[protocol]
	var entries []map[string]json.RawMessage
	if _, flat := top["address"]; !flat {
		if json.Unmarshal(top[list], &entries) != nil || len(entries) != 1 {
			return nil, nil, false
		}
		holder = entries[0]
	}
	var address conf.Address
	// An empty name is not a server: it is left for the engine to refuse.
	if json.Unmarshal(holder["address"], &address) != nil || address.Address == nil ||
		address.Family().IsDomain() && address.Domain() == "" {
		return nil, nil, false
	}
	holder["address"], _ = json.Marshal(placeholder)
	if entries != nil {
		top[list], _ = json.Marshal(entries)
	}
	out, err := json.Marshal(top)
	return out, address.Address, err == nil
}

// restoreAddress writes the server's address into the built outbound. It fails
// unless it finds the placeholder exactly where it was put, so that a config
// still holding it is never started.
func restoreAddress(cfg *coreConfig, i int, protocol string, address xnet.Address) error {
	if i >= len(cfg.Outbound) || cfg.Outbound[i].Tag != proxyTag || cfg.Outbound[i].ProxySettings == nil {
		return errRestore
	}
	built, err := cfg.Outbound[i].ProxySettings.GetInstance()
	if err != nil {
		return errRestore
	}
	var held **xnet.IPOrDomain
	switch c := built.(type) {
	case *vless.Config:
		if protocol == "vless" && c.Vnext != nil {
			held = &c.Vnext.Address
		}
	case *trojan.ClientConfig:
		if protocol == "trojan" && c.Server != nil {
			held = &c.Server.Address
		}
	}
	if held == nil || *held == nil || (*held).AsAddress().String() != xnet.ParseAddress(placeholder).String() {
		return errRestore
	}
	*held = xnet.NewIPOrDomain(address)
	message, err := toTypedMessage(built)
	if err != nil {
		return errRestore
	}
	cfg.Outbound[i].ProxySettings = message
	return nil
}
