// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package dnstunnel

import (
	"net"
	"net/url"
)

// Endpoints returns every host:port DialFunc may be asked for, so that the
// caller can keep them out of the tunnel: the resolver, and nothing else. An
// invalid config has none.
func (c Config) Endpoints() []string {
	if c.Validate() != nil {
		return nil
	}
	if c.Transport != TransportDoH {
		return []string{c.Resolver}
	}
	u, err := url.Parse(c.Resolver)
	if err != nil {
		return nil
	}
	return []string{dohAddress(u)}
}

// dohAddress is what is dialled for a DoH URL.
func dohAddress(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = "443"
	}
	return net.JoinHostPort(u.Hostname(), port)
}
