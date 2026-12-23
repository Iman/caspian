// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package engine

import (
	"encoding/base64"
	"strings"
	"testing"
)

// Synthetic: 32 bytes of one letter.
var methodsKey = base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))

func methodsDoc(protocol, settings, stream string) []byte {
	if stream != "" {
		stream = `,"streamSettings":` + stream
	}
	return []byte(`{"outbounds":[{"tag":"proxy","protocol":"` + protocol + `","settings":` + settings + stream + `}]}`)
}

func TestValidateOfTheOutboundsTheLoaderDoesNotKnow(t *testing.T) {
	const tls = `{"security":"tls","tlsSettings":{"serverName":"a.example.invalid"}}`
	tuic := `{"address":"192.0.2.1","port":443,"uuid":"11111111-2222-4333-8444-555555555555","password":"p"}`
	anytls := `{"address":"192.0.2.1","port":443,"password":"p"}`
	awg := `{"secretKey":"` + methodsKey + `","address":["10.66.0.2"],"jc":4,"jmin":1,"jmax":2,"i1":"<b 0x01>",` +
		`"peers":[{"publicKey":"` + methodsKey + `","preSharedKey":"` + methodsKey + `","endpoint":"192.0.2.1:1","keepAlive":5,"allowedIPs":["0.0.0.0/0"]}]}`
	for name, doc := range map[string][]byte{
		"tuic": methodsDoc("tuic", tuic, tls), "anytls": methodsDoc("anytls", anytls, tls), "amneziawg": methodsDoc("amneziawg", awg, ""),
	} {
		if err := Validate(doc); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, doc := range map[string][]byte{
		"tuic without tls":       methodsDoc("tuic", tuic, ""),
		"tuic bad uuid":          methodsDoc("tuic", `{"address":"192.0.2.1","port":443,"uuid":"`+strings.Repeat("z", 40)+`"}`, tls),
		"tuic no address":        methodsDoc("tuic", `{"uuid":"11111111-2222-4333-8444-555555555555"}`, tls),
		"anytls without tls":     methodsDoc("anytls", anytls, ""),
		"anytls no password":     methodsDoc("anytls", `{}`, tls),
		"amneziawg bad key":      methodsDoc("amneziawg", strings.Replace(awg, methodsKey, "abc", 1), ""),
		"amneziawg line break":   methodsDoc("amneziawg", strings.Replace(awg, `<b 0x01>`, `<b 0x01>\njc=9`, 1), ""),
		"amneziawg bad junk":     methodsDoc("amneziawg", strings.Replace(awg, `<b 0x01>`, `<nonsense>`, 1), ""),
		"amneziawg two peers":    methodsDoc("amneziawg", `{"peers":[{},{}]}`, ""),
		"amneziawg bad address":  methodsDoc("amneziawg", strings.Replace(awg, "10.66.0.2", "here", 1), ""),
		"amneziawg bad endpoint": methodsDoc("amneziawg", strings.Replace(awg, "192.0.2.1:1", "192.0.2.1", 1), ""),
	} {
		if err := Validate(doc); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// allowInsecure is refused for these exactly as for trojan and hysteria2.
func TestValidateRefusesAllowInsecureOnTheNewerMethods(t *testing.T) {
	const tls = `{"security":"tls","tlsSettings":{"allowInsecure":true}}`
	for protocol, settings := range map[string]string{
		"tuic":   `{"address":"192.0.2.1","port":443,"uuid":"11111111-2222-4333-8444-555555555555","password":"p"}`,
		"anytls": `{"address":"192.0.2.1","port":443,"password":"p"}`,
	} {
		err := Validate(methodsDoc(protocol, settings, tls))
		if ReasonOf(err) != ReasonInsecureRemoved {
			t.Errorf("%s: %v", protocol, err)
		}
	}
}

func TestRedactWireGuardKeys(t *testing.T) {
	// A standard base64 key with "+" and "/" has no run long enough for the
	// shape rule, so it is caught by its name.
	key := "ab+cd/ef+gh/ij+kl/mn+op/qr+st/uv+wx/yz+01/2="
	for _, line := range []string{
		"invalid UAPI line private_key=" + key,
		"preshared_key = " + key,
		`{"secretKey": "` + key + `"}`,
		`{"preSharedKey": "` + key + `"}`,
	} {
		if got := Redact(line); strings.Contains(got, "cd/ef") {
			t.Errorf("not redacted: %s", got)
		}
	}
}
