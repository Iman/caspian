// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

import (
	"strconv"
	"strings"

	"github.com/xtls/xray-core/infra/conf"
)

// A WireGuard configuration file, as wg-quick(8) reads it, with the extra
// [Interface] keys AmneziaWG adds. A file is one entry.
//
// DNS is ignored: this box decides how names are resolved (internal/xcfg).
// ListenPort is ignored: the engine opens the socket. Every other key that is
// not read here (Table, PostUp, FwMark and the rest) changes routing or runs a
// command, and the file is refused.

// isWireGuardConf reports whether the first line that says anything is a
// WireGuard section header.
func isWireGuardConf(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}
		return strings.EqualFold(line, "[interface]") || strings.EqualFold(line, "[peer]")
	}
	return false
}

func parseWireGuardConf(text string) (conf.OutboundDetourConfig, error) {
	var (
		none             conf.OutboundDetourConfig
		s                WireGuardSettings
		section          string
		interfaces       int
		protocol         = protoWireGuard
		bad, unsupported bool
	)
	number := func(v string) uint32 {
		n, err := strconv.ParseUint(v, 10, 32)
		bad = bad || err != nil
		return uint32(n)
	}
	// An int that wraps would be negative, which the range checks refuse.
	integer := func(v string) int { return int(int32(number(v))) }
	list := func(v string) []string {
		return strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' })
	}
	for _, line := range strings.Split(text, "\n") {
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		if line == "" || line[0] == ';' {
			continue
		}
		if line[0] == '[' {
			section = strings.ToLower(line)
			switch section {
			case "[interface]":
				interfaces++
			case "[peer]":
				s.Peers = append(s.Peers, WireGuardPeer{AllowedIPs: []string{}})
			default:
				unsupported = true
			}
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			bad = true
			continue
		}
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		if section == "[peer]" {
			p := &s.Peers[len(s.Peers)-1]
			switch key {
			case "publickey":
				p.PublicKey = value
			case "presharedkey":
				p.PreSharedKey = value
			case "endpoint":
				p.Endpoint = value
			case "allowedips":
				p.AllowedIPs = append(p.AllowedIPs, list(value)...)
			case "persistentkeepalive":
				if value != "off" {
					p.KeepAlive = number(value)
				}
			default:
				unsupported = true
			}
			continue
		}
		a := &s.AmneziaWG
		before := *a
		switch key {
		case "privatekey":
			s.SecretKey = value
		case "address":
			s.Address = append(s.Address, list(value)...)
		case "mtu":
			s.MTU = integer(value)
		case "dns", "listenport":
		case "jc":
			a.Jc = integer(value)
		case "jmin":
			a.Jmin = integer(value)
		case "jmax":
			a.Jmax = integer(value)
		case "s1":
			a.S1 = integer(value)
		case "s2":
			a.S2 = integer(value)
		case "h1":
			a.H1 = number(value)
		case "h2":
			a.H2 = number(value)
		case "h3":
			a.H3 = number(value)
		case "h4":
			a.H4 = number(value)
		case "i1":
			a.I1 = value
		case "i2":
			a.I2 = value
		case "i3":
			a.I3 = value
		case "i4":
			a.I4 = value
		case "i5":
			a.I5 = value
		case "j1":
			a.J1 = value
		case "j2":
			a.J2 = value
		case "j3":
			a.J3 = value
		case "itime":
			a.ITime = int64(integer(value))
		default:
			unsupported = true
		}
		if *a != before {
			protocol = protoAmneziaWG
		}
	}
	switch {
	case unsupported:
		return none, ErrUnsupportedSetting
	case bad || interfaces != 1:
		return none, ErrBadSetting
	}
	return outboundOf(protocol, s, nil)
}
