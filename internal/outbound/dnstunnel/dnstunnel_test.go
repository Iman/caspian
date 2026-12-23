// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package dnstunnel

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testKey = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"

func goodConfig() Config {
	return Config{Domain: "t.example.com", PublicKey: testKey, Transport: TransportUDP, Resolver: "192.0.2.53:53", FarEnd: FarEndSOCKS5}
}

func TestValidate(t *testing.T) {
	require.NoError(t, goodConfig().Validate())
	doh := goodConfig()
	doh.Transport, doh.Resolver = TransportDoH, "https://dns.example.net/dns-query"
	require.NoError(t, doh.Validate())
	dot := goodConfig()
	dot.Transport, dot.Resolver = TransportDoT, "dns.example.net:853"
	require.NoError(t, dot.Validate())
	auth := goodConfig()
	auth.Username, auth.Password, auth.VayDNS = "synthetic-user", "synthetic-pass", true
	require.NoError(t, auth.Validate())

	bad := map[string]func(*Config){
		"no domain":             func(c *Config) { c.Domain = "" },
		"empty label":           func(c *Config) { c.Domain = "t..example.com" },
		"domain leaves no room": func(c *Config) { c.Domain = strings.Repeat(strings.Repeat("a", 60)+".", 4) + "com" },
		"no key":                func(c *Config) { c.PublicKey = "" },
		"short key":             func(c *Config) { c.PublicKey = "abcd" },
		"non-hex key":           func(c *Config) { c.PublicKey = strings.Repeat("zz", 32) },
		"no transport":          func(c *Config) { c.Transport = "" },
		"unknown transport":     func(c *Config) { c.Transport = "doq" },
		"no resolver":           func(c *Config) { c.Resolver = "" },
		"resolver no port":      func(c *Config) { c.Resolver = "192.0.2.53" },
		"resolver bad port":     func(c *Config) { c.Resolver = "192.0.2.53:0" },
		"doh over http":         func(c *Config) { c.Transport, c.Resolver = TransportDoH, "http://dns.example.net/q" },
		"doh no host":           func(c *Config) { c.Transport, c.Resolver = TransportDoH, "https:///q" },
		"no far end":            func(c *Config) { c.FarEnd = "" },
		"unsupported far end":   func(c *Config) { c.FarEnd = "ssh" },
		"user without pass":     func(c *Config) { c.Username = "u" },
		"pass without user":     func(c *Config) { c.Password = "p" },
		"long user":             func(c *Config) { c.Username, c.Password = strings.Repeat("u", 256), "p" },
		"negative timeout":      func(c *Config) { c.ConnectTimeout = -time.Second },
	}
	for name, mutate := range bad {
		c := goodConfig()
		mutate(&c)
		assert.Error(t, c.Validate(), name)
		_, err := New(c, directDial)
		assert.Error(t, err, name)
	}
	_, err := New(goodConfig(), nil)
	assert.Error(t, err, "nil dial")
}

func TestErrorsDoNotEchoInput(t *testing.T) {
	c := goodConfig()
	c.Username, c.Password = "SECRETUSER", ""
	c.Resolver = "SECRETHOST"
	c.Domain = "SECRET..domain"
	err := c.Validate()
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "SECRET")
}

func TestNoUDP(t *testing.T) {
	c, err := New(goodConfig(), directDial)
	require.NoError(t, err)
	defer c.Close()
	_, err = c.ListenPacket(context.Background())
	assert.True(t, errors.Is(err, ErrNoUDP), "got %v", err)
	_, err = c.DialContext(context.Background(), "udp", "example.com:53")
	assert.True(t, errors.Is(err, ErrNoUDP), "got %v", err)
}
