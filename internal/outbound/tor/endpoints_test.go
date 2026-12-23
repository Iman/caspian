// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEndpoints(t *testing.T) {
	wt := "webtunnel [2001:db8::2]:443 " + fingerprint + " url=https://webtunnel.example.com/path"
	meek := "meek_lite 192.0.2.18:80 " + fingerprint + " url=https://meek.example.com/"
	for _, tc := range []struct {
		name string
		line string
		want []string
	}{
		{"plain", vanillaLine, []string{"192.0.2.8:9001"}},
		{"obfs4", obfs4Line, []string{"192.0.2.7:443"}},
		{"plain v6", "[2001:DB8:0::1]:443", []string{"[2001:db8::1]:443"}},
		{"webtunnel", wt, []string{"webtunnel.example.com:443"}},
		{"webtunnel http port", "webtunnel [2001:db8::2]:443 url=http://webtunnel.example.com:8080/", []string{"webtunnel.example.com:8080"}},
		{"webtunnel addr", wt + " addr=192.0.2.30:8443", []string{"192.0.2.30:8443"}},
		{"meek", meek, []string{"meek.example.com:443"}},
		{"meek front", meek + " front=front.example.net", []string{"front.example.net:443"}},
		{"meek front port", meek + " front=front.example.net:8443", []string{"front.example.net:8443"}},
	} {
		c := Config{Bridges: []string{tc.line}, DataDir: filepath.Join(t.TempDir(), "d")}
		assert.NoError(t, c.Validate(), tc.name)
		assert.Equal(t, tc.want, c.Endpoints(), tc.name)
	}
	all := Config{Bridges: []string{obfs4Line, vanillaLine, obfs4Line}}
	assert.Equal(t, []string{"192.0.2.7:443", "192.0.2.8:9001"}, all.Endpoints(), "each once")
}

// A line whose destination cannot be listed is refused.
func TestUnlistableBridgeRefused(t *testing.T) {
	meek := "meek_lite 192.0.2.18:80 " + fingerprint + " url=https://meek.example.com/"
	for _, line := range []string{
		meek + " url=https://other.example.com/",
		meek + " targets=https://other.example.com/",
		"meek_lite 192.0.2.18:80 url=meek.example.com",
		"meek_lite 192.0.2.18:80 url=ftp://meek.example.com/",
		meek + " front=a.example,b.example",
		"webtunnel [2001:db8::2]:443 url=https://webtunnel.example.com/ addr=nowhere",
		"webtunnel [2001:db8::2]:443 url=https:///path",
		"snowflake 192.0.2.3:80 " + fingerprint,
	} {
		c := Config{Bridges: []string{line}, DataDir: filepath.Join(t.TempDir(), "d")}
		assert.Error(t, c.Validate(), line)
		assert.Empty(t, c.Endpoints(), line)
	}
}
