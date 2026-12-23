// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package panel

import (
	"net/url"
	"strings"
	"testing"
)

// Each thing that can be wrong with a tor install has words of its own, with
// steps for the operating system the box runs.
func TestTorProblemsSayWhatToDoOnEachSystem(t *testing.T) {
	steps := map[string]map[Fault]string{
		"linux":   {FaultTorMissing: "apt install tor obfs4proxy", FaultTorTransportMissing: "apt install obfs4proxy"},
		"darwin":  {FaultTorMissing: "brew install tor obfs4proxy", FaultTorTransportMissing: "brew install obfs4proxy"},
		"windows": {FaultTorMissing: `C:\Program Files\Tor\tor\tor.exe`, FaultTorTransportMissing: `pluggable_transports\lyrebird.exe`},
	}
	for goos, faults := range steps {
		for fault, step := range faults {
			p := torProblem(fault, goos)
			if p.Headline != fault.Key() || p.Stage != StageNone {
				t.Errorf("%s %s: %+v", goos, fault, p)
			}
			for _, lang := range []Lang{LangEN, LangFA} {
				if got := T(lang, p.Advice); !strings.Contains(got, step) {
					t.Errorf("%s %s %s: %q lacks %q", goos, fault, lang, got, step)
				}
			}
		}
		if p := torProblem(FaultTorUntrusted, goos); p.Advice != MsgTorUntrustedAdvice {
			t.Errorf("%s untrusted: %+v", goos, p)
		}
	}
	if StartProblem(FaultTorMissing).Advice == "" {
		t.Error("the start fault carries no steps")
	}
}

// Only a Tor config says that a start can take minutes.
func TestOnlyATorConfigCarriesTheStartNote(t *testing.T) {
	for raw, want := range map[string]bool{
		"192.0.2.8:9001": true,
		"anytls://not-a-real-password@a.example.invalid:443": false,
	} {
		h := newHarness(t)
		h.setup(testPassword)
		h.useEnglish()
		h.postForm("/config", url.Values{"csrf": {h.tokenOn("/")}, "config": {raw}})
		_, body := h.get("/")
		if got := strings.Contains(body, T(LangEN, MsgTorStartNote)); got != want {
			t.Errorf("%s: note shown is %v, want %v", raw, got, want)
		}
	}
}
