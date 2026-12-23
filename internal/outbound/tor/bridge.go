// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import (
	"errors"
	"net/netip"
	"regexp"
	"strings"
)

type bridge struct {
	transport string // "" for a plain bridge
	line      string // as written to the torrc
	endpoint  string // what is dialled for it
}

var (
	fingerprintPattern = regexp.MustCompile(`^\$?[0-9A-Fa-f]{40}$`)
	argumentPattern    = regexp.MustCompile(`^[A-Za-z0-9_-]+=[A-Za-z0-9+/=._~:,;?&%!*()\[\]@-]*$`)
	// Arguments without which the transport cannot connect.
	required = map[string][]string{"obfs4": {"cert", "iat-mode"}, "meek_lite": {"url"}, "webtunnel": {"url"}}
)

func (c Config) bridges() ([]bridge, error) {
	if len(c.Bridges) == 0 {
		return nil, errors.New("tor: no bridge lines")
	}
	out := make([]bridge, 0, len(c.Bridges))
	for _, line := range c.Bridges {
		b, ok := parseBridge(line)
		if !ok {
			return nil, errors.New("tor: a bridge line is not a plain, obfs4, meek_lite or webtunnel bridge")
		}
		out = append(out, b)
	}
	return out, nil
}

// parseBridge accepts only what it can name, because the line goes into the
// torrc: a newline there would be a new option.
func parseBridge(line string) (bridge, bool) {
	if strings.ContainsAny(line, "\r\n\x00\"'#\\") {
		return bridge{}, false
	}
	f := strings.Fields(line)
	if len(f) > 0 && strings.EqualFold(f[0], "bridge") {
		f = f[1:]
	}
	var b bridge
	if len(f) > 0 && required[f[0]] != nil {
		b.transport, f = f[0], f[1:]
	}
	if len(f) == 0 {
		return bridge{}, false
	}
	if a, err := netip.ParseAddrPort(f[0]); err != nil || a.Port() == 0 {
		return bridge{}, false
	}
	b.line = f[0]
	args := f[1:]
	if len(args) > 0 && fingerprintPattern.MatchString(args[0]) {
		args = args[1:]
	}
	if b.transport == "" && len(args) > 0 {
		return bridge{}, false
	}
	values := map[string]string{}
	for _, a := range args {
		key, value, _ := strings.Cut(a, "=")
		_, twice := values[key]
		// "proxy" would send the transport somewhere else than Socks5Proxy,
		// and "targets" names further hosts for meek_lite.
		if !argumentPattern.MatchString(a) || twice || key == "proxy" || key == "targets" {
			return bridge{}, false
		}
		values[key] = value
	}
	for _, need := range required[b.transport] {
		if _, found := values[need]; !found {
			return bridge{}, false
		}
	}
	var ok bool
	if b.endpoint, ok = endpoint(b.transport, f[0], values); !ok {
		return bridge{}, false
	}
	b.line = strings.Join(f, " ")
	if b.transport != "" {
		b.line = b.transport + " " + b.line
	}
	return b, true
}
