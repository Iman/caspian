// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package engine

import (
	"strings"
	"testing"

	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/proxy/trojan"
	vless "github.com/xtls/xray-core/proxy/vless/outbound"
)

const plainID = "11111111-2222-4333-8444-555555555555"

func plainDocument(protocol, address, stream string) []byte {
	settings := map[string]string{
		"vless":  `{"address":"` + address + `","port":443,"id":"` + plainID + `","encryption":"none"}`,
		"trojan": `{"address":"` + address + `","port":443,"password":"p"}`,
	}[protocol]
	if stream != "" {
		stream = `,"streamSettings":` + stream
	}
	return []byte(`{"outbounds":[{"tag":"proxy","protocol":"` + protocol + `","settings":` + settings + stream + `}]}`)
}

// serverOf is the address the built proxy outbound will dial.
func serverOf(t *testing.T, cfg *coreConfig) string {
	t.Helper()
	built, err := cfg.Outbound[0].ProxySettings.GetInstance()
	if err != nil {
		t.Fatal(err)
	}
	switch c := built.(type) {
	case *vless.Config:
		return c.Vnext.Address.AsAddress().String()
	case *trojan.ClientConfig:
		return c.Server.Address.AsAddress().String()
	}
	t.Fatalf("an outbound of type %T", built)
	return ""
}

func TestUnencryptedProxiesLoadWithTheirOwnAddress(t *testing.T) {
	for _, protocol := range []string{"vless", "trojan"} {
		for _, address := range []string{"192.0.2.1", "proxy.example.com", "10.0.0.1", "2001:db8::1"} {
			for _, stream := range []string{"", `{"network":"ws","security":"none"}`, `{"sockopt":{"domainStrategy":"ForceIP"}}`} {
				cfg, err := loadConfig(plainDocument(protocol, address, stream))
				if err != nil {
					t.Fatalf("%s %s %s: %v", protocol, address, stream, err)
				}
				if got := serverOf(t, cfg); got != xnet.ParseAddress(address).String() {
					t.Fatalf("%s: the outbound dials %q, want %q", protocol, got, address)
				}
			}
		}
	}
	// The list form of the same settings.
	list := `{"outbounds":[{"tag":"proxy","protocol":"vless","settings":{"vnext":[{"address":"192.0.2.1","port":443,"users":[{"id":"` + plainID + `","encryption":"none"}]}]}}]}`
	cfg, err := loadConfig([]byte(list))
	if err != nil || serverOf(t, cfg) != "192.0.2.1" {
		t.Fatalf("the list form: %v", err)
	}
}

// Everything else the engine refuses, it still refuses.
func TestOtherRefusalsStand(t *testing.T) {
	other := func(document []byte) []byte {
		return []byte(strings.Replace(string(document), `"tag":"proxy"`, `"tag":"second"`, 1))
	}
	for name, document := range map[string][]byte{
		"allowInsecure":                 plainDocument("trojan", "192.0.2.1", `{"security":"tls","tlsSettings":{"allowInsecure":true}}`),
		"an outbound that is not proxy": other(plainDocument("vless", "192.0.2.1", "")),
		"a bad id":                      []byte(strings.Replace(string(plainDocument("vless", "192.0.2.1", "")), plainID, strings.Repeat("z", 40), 1)),
		"no address":                    plainDocument("vless", "", ""),
		"two servers":                   []byte(`{"outbounds":[{"tag":"proxy","protocol":"trojan","settings":{"servers":[{"address":"192.0.2.1","port":1,"password":"p"},{"address":"192.0.2.2","port":1,"password":"p"}]}}]}`),
	} {
		if err := Validate(document); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// A config that still holds the placeholder is never handed to the engine.
func TestAnAddressThatCannotBeRestoredFailsTheLoad(t *testing.T) {
	_, undo := swapPlaintext(plainDocument("vless", "192.0.2.1", ""))
	elsewhere, err := loadConfig(plainDocument("trojan", "10.0.0.1", `{"security":"tls"}`))
	if err != nil {
		t.Fatal(err)
	}
	untouched, err := loadConfig(plainDocument("vless", "10.0.0.1", `{"security":"tls"}`))
	if err != nil {
		t.Fatal(err)
	}
	for name, cfg := range map[string]*coreConfig{
		"no outbound":                  {},
		"another protocol":             elsewhere,
		"the placeholder is not there": untouched,
	} {
		if undo(cfg) == nil {
			t.Errorf("%s: restored", name)
		}
	}
}
