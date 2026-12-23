// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package engine

import (
	"strings"
	"testing"

	"caspianbyoc.org/caspian/internal/methods"
)

var wave2Settings = map[string]string{
	"shadowtls": `{"address":"192.0.2.1","port":443,"version":3,"password":"p","serverName":"a.example.invalid","method":"aes-128-gcm","key":"k"}`,
	"naive":     `{"address":"192.0.2.1","port":443,"username":"u","password":"p"}`,
	"mieru":     `{"address":"192.0.2.1","portBindings":[{"port":2000,"transport":"TCP"}],"username":"u","password":"p"}`,
	"juicity":   `{"address":"192.0.2.1","port":443,"uuid":"11111111-2222-4333-8444-555555555555","password":"p"}`,
	"hysteria1": `{"address":"192.0.2.1","port":443,"upMbps":10,"downMbps":10}`,
	"dnstunnel": `{"domain":"t.example.com","publicKey":"1111111111111111111111111111111111111111111111111111111111111111","transport":"udp","resolver":"192.0.2.53:53"}`,
	"ssr":       `{"address":"192.0.2.1","port":443,"password":"p","method":"none","protocol":"origin","obfs":"plain"}`,
	"tor":       `{"bridges":["192.0.2.1:443"]}`,
}

func TestValidateOfTheClientPackageOutbounds(t *testing.T) {
	methods.SetTorDataDir(t.TempDir())
	for protocol, settings := range wave2Settings {
		if err := Validate(methodsDoc(protocol, settings, "")); err != nil {
			t.Errorf("%s: %v", protocol, err)
		}
		for name, broken := range map[string]string{
			"empty":       `{}`,
			"unknown key": strings.Replace(settings, "{", `{"surprise":1,`, 1),
		} {
			if err := Validate(methodsDoc(protocol, broken, "")); err == nil {
				t.Errorf("%s with %s settings was accepted", protocol, name)
			}
		}
	}
	// Which program runs, and as whom, never comes from a document.
	for _, key := range []string{"torPath", "transportPath", "uid", "gid", "dataDir"} {
		if err := Validate(methodsDoc("tor", `{"bridges":["192.0.2.1:443"],"`+key+`":1}`, "")); err == nil {
			t.Errorf("tor settings with %s were accepted", key)
		}
	}
}

func TestValidateRefusesAllowInsecureOnJuicityAndHysteria1(t *testing.T) {
	for _, protocol := range []string{"juicity", "hysteria1"} {
		err := Validate(methodsDoc(protocol, strings.Replace(wave2Settings[protocol], "{", `{"allowInsecure":true,`, 1), ""))
		if ReasonOf(err) != ReasonInsecureRemoved {
			t.Errorf("%s: %v", protocol, err)
		}
	}
}

func TestRedactTheNewerSecretNames(t *testing.T) {
	for _, name := range []string{"key", "auth", "obfs", "obfsParam", "protocolParam", "username", "password", "uuid", "bridges", "publicKey", "pinnedCertChainSha256"} {
		if got := Redact(`invalid "` + name + `": short-secret`); strings.Contains(got, "short-secret") {
			t.Errorf("%s is not redacted: %s", name, got)
		}
	}
}
