// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package dnstunnel

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEndpoints(t *testing.T) {
	for _, tc := range []struct{ transport, resolver, want string }{
		{TransportUDP, "192.0.2.53:53", "192.0.2.53:53"},
		{TransportUDP, "resolver.example:5353", "resolver.example:5353"},
		{TransportDoT, "[2001:db8::53]:853", "[2001:db8::53]:853"},
		{TransportDoH, "https://dns.example.net/dns-query", "dns.example.net:443"},
		{TransportDoH, "https://dns.example.net:8443/q", "dns.example.net:8443"},
		{TransportDoH, "https://[2001:db8::53]/q", "[2001:db8::53]:443"},
	} {
		c := goodConfig()
		c.Transport, c.Resolver = tc.transport, tc.resolver
		assert.Equal(t, []string{tc.want}, c.Endpoints(), tc.resolver)
	}
	bad := goodConfig()
	bad.Resolver = "no-port"
	assert.Empty(t, bad.Endpoints())
}
