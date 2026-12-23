// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package bdd

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"

	"caspianbyoc.org/caspian/internal/panel"
)

// ---------------------------------------------------------------------------
// WireGuard, AmneziaWG, TUIC and AnyTLS, and the sing-box and SIP008 formats.
//
// The claims are about composition: a person pastes one of these, presses the
// switch, and the engine is handed that server by that method; or pastes one
// this box must not use and is told which, in either language, with the
// machine untouched. Like the entry scenarios these keep their own list and
// the same three guards. Every key is 32 bytes of one letter.
// ---------------------------------------------------------------------------

var methodKey = base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))

func wireGuardFile() string {
	return "[Interface]\nPrivateKey = " + methodKey + "\nAddress = 10.66.0.2/32\n\n[Peer]\nPublicKey = " + methodKey +
		"\nAllowedIPs = 0.0.0.0/0\nEndpoint = " + entryHostA + ":51820\n"
}

func amneziaWGFile() string {
	return strings.Replace(wireGuardFile(), "[Peer]", "Jc = 4\nJmin = 40\nJmax = 70\nH1 = 11\nH2 = 22\nH3 = 33\nH4 = 44\n[Peer]", 1)
}

func twoPeerFile() string {
	return wireGuardFile() + "[Peer]\nPublicKey = " + methodKey + "\nAllowedIPs = 0.0.0.0/0\nEndpoint = " + entryHostB + ":51820\n"
}

const (
	tuicPaste   = "tuic://" + fakeUUID + ":not-a-real-password@" + entryHostA + ":443#tuic"
	anyTLSPaste = "anytls://not-a-real-password@" + entryHostA + ":443#anytls"
)

func singBoxDocumentPaste() string {
	return `{"outbounds":[{"type":"direct","tag":"d"},{"type":"trojan","tag":"sb","server":"` + entryHostA +
		`","server_port":443,"password":"not-a-real-password","tls":{"enabled":true}}]}`
}

func sip008Paste() string {
	return `{"version":1,"servers":[{"remarks":"sip","server":"` + entryHostA +
		`","server_port":8388,"method":"aes-256-gcm","password":"not-a-real-password"}]}`
}

// mixedPaste puts a kind this box learnt later between two it always read. The
// later kind is numbered after them, so entry two is still the trojan server.
func mixedPaste() string {
	return strings.Join([]string{
		entryLink("vless", entryHostA, "alpha"),
		"anytls://not-a-real-password@" + entryHostC + ":443#later",
		entryLink("trojan", entryHostB, "beta"),
	}, "\n")
}

// --- Given ---

func (w *World) pasteForTheSwitch(text string) error {
	if err := w.paste(text); err != nil {
		return fmt.Errorf("the text was not accepted: %w", err)
	}
	return nil
}

func aWireGuardFileHasBeenPasted(w *World) error { return w.pasteForTheSwitch(wireGuardFile()) }
func anAmneziaWGFileHasBeenPasted(w *World) error {
	return w.pasteForTheSwitch(amneziaWGFile())
}
func aTUICLinkHasBeenPasted(w *World) error    { return w.pasteForTheSwitch(tuicPaste) }
func anAnyTLSLinkHasBeenPasted(w *World) error { return w.pasteForTheSwitch(anyTLSPaste) }
func aSingBoxDocumentHasBeenPasted(w *World) error {
	return w.pasteForTheSwitch(singBoxDocumentPaste())
}
func aSIP008DocumentHasBeenPasted(w *World) error { return w.pasteForTheSwitch(sip008Paste()) }
func aListMixingOldAndNewKindsHasBeenPasted(w *World) error {
	return w.pasteForTheSwitch(mixedPaste())
}

// --- When ---

// refusedPaste is POST /config with a text this box cannot use.
func (w *World) refusedPaste(text string) {
	if w.defs.dropTheSecondPeer {
		if first := strings.Index(text, "[Peer]"); first >= 0 {
			if second := strings.Index(text[first+1:], "[Peer]"); second >= 0 {
				text = text[:first+1+second]
			}
		}
	}
	if err := w.paste(text); err != nil {
		_ = w.classify(panel.StageParse, err)
	}
}

func theUserPastesAWireGuardFileWithTwoPeers(w *World) error {
	w.refusedPaste(twoPeerFile())
	return nil
}

func theUserPastesAWireGuardFileWithATruncatedKey(w *World) error {
	w.refusedPaste(strings.Replace(wireGuardFile(), methodKey, methodKey[:20], 1))
	return nil
}

func theUserPastesASingBoxDocumentThatChainsItsServer(w *World) error {
	w.refusedPaste(strings.Replace(singBoxDocumentPaste(), `"server_port":443`, `"server_port":443,"detour":"d"`, 1))
	return nil
}

func theUserPastesASIP008ServerThatNeedsAPlugin(w *World) error {
	w.refusedPaste(strings.Replace(sip008Paste(), `"remarks":"sip"`, `"remarks":"sip","plugin":"obfs-local"`, 1))
	return nil
}

func theUserPastesATUICLinkWithABrokenID(w *World) error {
	w.refusedPaste(strings.Replace(tuicPaste, fakeUUID, "1111111", 1))
	return nil
}

func theUserPastesAnAnyTLSLinkWithAnUnknownSetting(w *World) error {
	w.refusedPaste(strings.Replace(anyTLSPaste, "#", "?detour=x#", 1))
	return nil
}

// --- Then ---

func theDocumentUsesWireGuard(w *World) error { return documentNamesOnly(w, entryHostA, "wireguard") }
func theDocumentUsesAmneziaWG(w *World) error { return documentNamesOnly(w, entryHostA, "amneziawg") }
func theDocumentUsesTUIC(w *World) error      { return documentNamesOnly(w, entryHostA, "tuic") }
func theDocumentUsesAnyTLS(w *World) error    { return documentNamesOnly(w, entryHostA, "anytls") }
func theDocumentUsesTrojan(w *World) error    { return documentNamesOnly(w, entryHostA, "trojan") }
func theDocumentUsesShadowsocks(w *World) error {
	return documentNamesOnly(w, entryHostA, "shadowsocks")
}
func theDocumentNamesTheTrojanEntry(w *World) error {
	return documentNamesOnly(w, entryHostB, "trojan")
}

// theRefusalSays requires the panel's own advice for this refusal, present and
// different in English and Persian, and nothing stored.
func (w *World) theRefusalSays(advice panel.Key) error {
	if w.problem.Advice != advice {
		return fmt.Errorf("the advice is %q, want %q", w.problem.Advice, advice)
	}
	en, fa := panel.T(panel.LangEN, advice), panel.T(panel.LangFA, advice)
	if en == "" || fa == "" || en == fa || en == string(advice) || fa == string(advice) {
		return fmt.Errorf("%q is not written in both languages: %q / %q", advice, en, fa)
	}
	if w.store.Proxy().IsConfigured() {
		return errors.New("a refused config was stored")
	}
	return nil
}

func theRefusalIsAboutTheSecondPeer(w *World) error { return w.theRefusalSays(panel.MsgParsePeers) }
func theRefusalIsAboutTheKey(w *World) error        { return w.theRefusalSays(panel.MsgParseKey) }
func theRefusalIsAboutTheSetting(w *World) error    { return w.theRefusalSays(panel.MsgParseSetting) }
func theRefusalIsAboutTheIdentifier(w *World) error { return w.theRefusalSays(panel.MsgParseUUID) }

// --- ShadowTLS, NaiveProxy, mieru, Juicity, Hysteria 1, the DNS tunnel,
// ShadowsocksR and Tor ---

type clientPaste struct {
	protocol, name string
	good, broken   string
	advice         panel.Key
}

func clientPastes() []clientPaste {
	b64 := base64.RawURLEncoding.EncodeToString
	pair := `{"outbounds":[{"type":"shadowsocks","detour":"st","method":"aes-128-gcm","password":"not-a-real-password"},` +
		`{"type":"shadowtls","tag":"st","server":"` + entryHostA + `","server_port":443,"version":3,"password":"not-a-real-password",` +
		`"tls":{"enabled":true,"server_name":"www.example.com"}}]}`
	tunnel := `{"dnstunnel":{"domain":"t.example.com","publicKey":"` + strings.Repeat("1", 64) +
		`","transport":"doh","resolver":"https://` + entryHostA + `/dns-query"}}`
	hysteria := "hysteria://" + entryHostA + ":36712?upmbps=10&downmbps=50"
	return []clientPaste{
		{"shadowtls", "a ShadowTLS pair", pair, strings.Replace(pair, `"version":3`, `"version":1`, 1), panel.MsgParseSetting},
		{"naive", "a NaiveProxy link", "naive+https://user:not-a-real-password@" + entryHostA,
			"naive+https://user@" + entryHostA, panel.MsgParseValue},
		{"mieru", "a mieru link", "mierus://user:not-a-real-password@" + entryHostA + "?port=2000&protocol=TCP",
			"mierus://user:not-a-real-password@" + entryHostA + "?port=2000&protocol=TCP&detour=x", panel.MsgParseSetting},
		{"juicity", "a Juicity link", "juicity://" + fakeUUID + ":not-a-real-password@" + entryHostA + ":443",
			"juicity://1111111:not-a-real-password@" + entryHostA + ":443", panel.MsgParseValue},
		{"hysteria1", "a Hysteria 1 link", hysteria, hysteria + "&protocol=faketcp", panel.MsgParseSetting},
		{"ssr", "a ShadowsocksR link", "ssr://" + b64([]byte(entryHostA+":8388:origin:aes-256-cfb:plain:"+b64([]byte("pw")))),
			"ssr://" + b64([]byte(entryHostA+":8388:origin:aes-256-gcm:plain:"+b64([]byte("pw")))), panel.MsgParseValue},
		{"tor", "Tor bridge lines", "webtunnel 192.0.2.7:443 url=https://" + entryHostA + "/path\n",
			"snowflake 192.0.2.3:80\n", panel.MsgParseSnowflake},
		{"dnstunnel", "a DNS tunnel object", tunnel, strings.Replace(tunnel, strings.Repeat("1", 64), "", 1), panel.MsgParseValue},
	}
}

// theSwitchFindsNoTor models the privileged side's look-up, which comes after
// the text is read and before the machine is looked at. internal/privsvc's own
// tests hold the real order.
func theSwitchFindsNoTor(w *World) error {
	_ = w.classify(panel.StageNone, &panel.FaultError{Fault: panel.FaultTorMissing})
	return nil
}

func thePanelSaysTorIsMissing(w *World) error {
	if w.problem.Headline != panel.MsgTorMissing || w.problem.Advice == "" {
		return fmt.Errorf("the panel says %q / %q", w.problem.Headline, w.problem.Advice)
	}
	for _, lang := range []panel.Lang{panel.LangEN, panel.LangFA} {
		if !strings.Contains(panel.T(lang, w.problem.Advice), "tor") {
			return fmt.Errorf("the advice has no install step: %s", panel.T(lang, w.problem.Advice))
		}
	}
	return nil
}

// --- a config with no encryption ---

const publicAddress = "192.0.2.1"

func unencryptedPaste() string {
	// An address: the engine counts a ".invalid" name as private.
	return "vless://" + fakeUUID + "@" + publicAddress + ":443?security=none&type=ws&path=%2Fx&encryption=none"
}

func thePanelWarnsThatItIsNotEncrypted(w *World) error {
	if w.lnk == nil || !w.lnk.Unencrypted() {
		return errors.New("the box started on this config and nothing marks it as unencrypted")
	}
	for _, lang := range []panel.Lang{panel.LangEN, panel.LangFA} {
		if got := panel.T(lang, panel.MsgUnencryptedNote); got == "" || got == string(panel.MsgUnencryptedNote) {
			return fmt.Errorf("the warning is not written in %s", lang)
		}
	}
	return nil
}

func methodBehaviours() []*scenario {
	connects := func(name string, given, then stepFunc) *scenario {
		return Scenario(name).
			Given(aFreshBox).
			And(given).
			When(theUserPressesConnect).
			Then(theBoxConnects).
			And(theEngineIsRunning).
			And(then).
			BreaksWhen("the engine is handed a different kind of outbound from the one pasted",
				func(d *defects) {
					d.engineCfg = func(b []byte) []byte {
						s := string(b)
						for _, p := range []string{"wireguard", "amneziawg", "tuic", "anytls", "trojan", "shadowsocks",
							"shadowtls", "naive", "mieru", "juicity", "hysteria1", "dnstunnel", "ssr", "tor"} {
							s = strings.Replace(s, `"protocol": "`+p+`"`, `"protocol": "vless"`, 1)
						}
						return []byte(s)
					}
				})
	}
	refused := func(name string, when, then stepFunc) *scenario {
		return Scenario(name).
			Given(aFreshBox).
			When(when).
			Then(then).
			And(theMachineWasNotTouched).
			BreaksWhen("the reason for the refusal is lost on the way to the page",
				func(d *defects) { d.swallowRefusals = true })
	}
	var clients []*scenario
	for _, c := range clientPastes() {
		c := c
		clients = append(clients,
			connects(c.name+" connects the box by that method",
				func(w *World) error { return w.pasteForTheSwitch(c.good) },
				func(w *World) error { return documentNamesOnly(w, entryHostA, c.protocol) }),
			refused(c.name+" that is broken is refused in words",
				func(w *World) error { w.refusedPaste(c.broken); return nil },
				func(w *World) error { return w.theRefusalSays(c.advice) }))
	}
	clients = append(clients, Scenario("a Tor config on a box without tor shows the install note").
		Given(aFreshBox).
		And(func(w *World) error { return w.pasteForTheSwitch("192.0.2.8:9001") }).
		When(theSwitchFindsNoTor).
		Then(thePanelSaysTorIsMissing).
		And(theMachineWasNotTouched).
		BreaksWhen("the reason for the refusal is lost on the way to the page",
			func(d *defects) { d.swallowRefusals = true }))
	clients = append(clients, Scenario("a public VLESS link without TLS connects and is marked unencrypted").
		Given(aFreshBox).
		And(func(w *World) error { return w.pasteForTheSwitch(unencryptedPaste()) }).
		When(theUserPressesConnect).
		Then(theBoxConnects).
		And(theEngineIsRunning).
		And(func(w *World) error { return documentNamesOnly(w, publicAddress, "vless") }).
		And(thePanelWarnsThatItIsNotEncrypted).
		BreaksWhen("the engine is handed a different kind of outbound from the one pasted",
			func(d *defects) {
				d.engineCfg = func(b []byte) []byte {
					return []byte(strings.Replace(string(b), `"protocol": "vless"`, `"protocol": "trojan"`, 1))
				}
			}))
	return append(clients, []*scenario{
		connects("a pasted WireGuard file connects the box by WireGuard", aWireGuardFileHasBeenPasted, theDocumentUsesWireGuard),
		connects("a pasted AmneziaWG file connects the box by AmneziaWG", anAmneziaWGFileHasBeenPasted, theDocumentUsesAmneziaWG),
		connects("a pasted TUIC link connects the box by TUIC", aTUICLinkHasBeenPasted, theDocumentUsesTUIC),
		connects("a pasted AnyTLS link connects the box by AnyTLS", anAnyTLSLinkHasBeenPasted, theDocumentUsesAnyTLS),
		connects("a pasted sing-box document connects the box to its server", aSingBoxDocumentHasBeenPasted, theDocumentUsesTrojan),
		connects("a pasted SIP008 document connects the box to its server", aSIP008DocumentHasBeenPasted, theDocumentUsesShadowsocks),

		Scenario("a list mixing old and new kinds keeps the chosen server").
			Given(aFreshBox).
			And(aListMixingOldAndNewKindsHasBeenPasted).
			When(theUserChoosesEntryTwo).
			And(theUserPressesConnect).
			Then(theChoiceIsAccepted).
			And(theBoxConnects).
			And(theDocumentNamesTheTrojanEntry).
			BreaksWhen("the box starts on entry one whatever the person chose",
				func(d *defects) { d.ignoreTheSelection = true }),

		Scenario("a WireGuard file with two peers is refused rather than cut down").
			Given(aFreshBox).
			When(theUserPastesAWireGuardFileWithTwoPeers).
			Then(theRefusalIsAboutTheSecondPeer).
			And(theMachineWasNotTouched).
			BreaksWhen("the first peer of a file is taken and the rest dropped without a word",
				func(d *defects) { d.dropTheSecondPeer = true }),

		refused("a truncated WireGuard key is refused as a key problem", theUserPastesAWireGuardFileWithATruncatedKey, theRefusalIsAboutTheKey),
		refused("a broken TUIC identifier is refused as an identifier problem", theUserPastesATUICLinkWithABrokenID, theRefusalIsAboutTheIdentifier),
		refused("an AnyTLS link with an unknown setting is refused", theUserPastesAnAnyTLSLinkWithAnUnknownSetting, theRefusalIsAboutTheSetting),
		refused("a chained sing-box server is refused rather than dialled directly", theUserPastesASingBoxDocumentThatChainsItsServer, theRefusalIsAboutTheSetting),
		refused("a SIP008 server that needs a plugin is refused", theUserPastesASIP008ServerThatNeedsAPlugin, theRefusalIsAboutTheSetting),
	}...)
}

func TestMethodBehaviour(t *testing.T) {
	for _, s := range methodBehaviours() {
		s.run(t, defects{})
	}
}

func TestEveryMethodScenarioCanFail(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range methodBehaviours() {
		if seen[s.name] || len(strings.Fields(s.name)) < 5 || s.defect == nil || s.defectName == "" {
			t.Errorf("scenario %q is repeated, is not a sentence or names no defect", s.name)
		}
		seen[s.name] = true
		t.Run(s.name, func(t *testing.T) {
			var d defects
			s.defect(&d)
			w := newWorld(t, d)
			defer w.close()
			if res := s.execute(w); res.ok() {
				t.Errorf("passed with the defect %q injected:\n%s", s.defectName, res.transcript)
			}
		})
	}
}
