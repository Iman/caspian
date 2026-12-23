// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package privsvc

import (
	"context"
	"strings"
	"testing"

	"caspianbyoc.org/caspian/internal/hotspot"
	"caspianbyoc.org/caspian/internal/panel"
)

// The only adapter is joined to a network on a channel no access point may use.
// The start and the panel's detection both say so, and nothing is changed.
func TestAPinOnAChannelThatForbidsAHotspotIsAChannelRefusal(t *testing.T) {
	w := newWorld(t, func(w *world) {
		m := newRecordedMachine(strings.Replace(fixtureIWList,
			"[36] (23.0 dBm)", "[36] (23.0 dBm) (no IR)", 1), fixtureIWRegGet)
		for i := range m.wireless {
			if m.wireless[i].Name == "wlan0" {
				m.wireless[i].Channel = 36
			}
		}
		w.runner = m
		w.cfg.Runner = tracedRunner{inner: m, tl: w.tl}
		hostapdRespondsForMachine(w)
	})

	err := w.svc.Start(context.Background(), startRequest(t))
	if got := faultOf(err); got != panel.FaultChannelRefused {
		t.Fatalf("start: fault = %q (%v), want %q", got, err, panel.FaultChannelRefused)
	}
	if changed := w.mutatingCommands(); len(changed) != 0 {
		t.Fatalf("the refusal came after the machine was changed: %v", changed)
	}

	d, err := w.svc.Detect(context.Background())
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	if d.Fault != panel.FaultChannelRefused {
		t.Fatalf("detection fault = %q, want %q", d.Fault, panel.FaultChannelRefused)
	}
	if d.Channel != 0 || d.HotspotInterface != "" {
		t.Fatalf("detection still proposes hotspot %q on channel %d", d.HotspotInterface, d.Channel)
	}
}

// The second line of defence says the same thing as the first.
func TestTheRadioCheckRefusingAChannelIsAChannelRefusal(t *testing.T) {
	err := hotspot.RadioConstraint{SupportsAP: true, MaxAPs: 1, AllowedChannels: []int{1, 6}}.
		Check(hotspot.APConfig{Channel: 40, CountryCode: "GB"})
	if err == nil {
		t.Fatal("channel 40 was accepted")
	}
	if got := hotspotFault(unitAP, err.Error(), err); got != panel.FaultChannelRefused {
		t.Fatalf("fault = %q, want %q", got, panel.FaultChannelRefused)
	}
}
