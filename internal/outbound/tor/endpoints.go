// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import (
	"net"
	"net/url"
	"slices"
	"strings"
)

// Endpoints returns every host:port DialFunc may be asked for, so that the
// caller can keep them out of the tunnel; the loopback proxy refuses any other.
// For plain and obfs4 bridges that is the address on the line. webtunnel and
// meek_lite ignore that placeholder: webtunnel dials addr= or else the host of
// url=, meek_lite dials front= or else the host of url=. A host that is not
// dialled is left out on purpose: looking it up would give away what fronting
// hides. An invalid config has none.
func (c Config) Endpoints() []string {
	bridges, err := c.bridges()
	if err != nil {
		return nil
	}
	var out []string
	for _, b := range bridges {
		if !slices.Contains(out, b.endpoint) {
			out = append(out, b.endpoint)
		}
	}
	return out
}

// canonical writes an IP address the one way the proxy does.
func canonical(host, port string) string {
	if ip := net.ParseIP(host); ip != nil {
		host = ip.String()
	}
	return net.JoinHostPort(host, port)
}

// endpoint works out what a bridge line makes its transport dial.
func endpoint(transport, address string, args map[string]string) (string, bool) {
	if transport == "" || transport == "obfs4" {
		host, port, err := net.SplitHostPort(address)
		return canonical(host, port), err == nil
	}
	u, err := url.Parse(args["url"])
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", false
	}
	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	}
	switch {
	case transport == "webtunnel" && args["addr"] != "":
		host, port, err := net.SplitHostPort(args["addr"])
		return canonical(host, port), err == nil && host != "" && port != ""
	case transport == "meek_lite" && args["front"] != "":
		// The front replaces both the host and the port of the URL.
		front := args["front"]
		if host, p, err := net.SplitHostPort(front); err == nil {
			return canonical(host, p), host != "" && p != ""
		}
		return canonical(front, port), !strings.ContainsAny(front, ",:/@")
	}
	return canonical(u.Hostname(), port), true
}
