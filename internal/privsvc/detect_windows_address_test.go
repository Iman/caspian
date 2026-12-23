// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package privsvc

import (
	"net/netip"
	"testing"
	"time"

	"caspianbyoc.org/caspian/internal/netcfg"
	"caspianbyoc.org/caspian/internal/panel"
)

// On Windows the plan names the physical radio as the hotspot, because Mobile
// Hotspot takes it by that name, while the gateway sits on a virtual adapter.
func TestWindowsPortalOnlyOnTheHotspotGateway(t *testing.T) {
	uplink := netcfg.ParseIfconfig("wlan0: flags=8863<UP> mtu 1500\n\tinet 10.0.0.17 netmask 0xffffff00\n")
	virtual := netcfg.ParseIfconfig("wlan1: flags=8863<UP> mtu 1500\n\tinet 192.168.137.1 netmask 0xffffff00\n")
	p := &netcfg.Plan{Platform: netcfg.PlatformWindows, Hotspot: "wlan0", Uplink: "wlan0",
		HotspotGateway: netip.MustParseAddr("192.168.137.1")}
	got := func(links ...netcfg.Link) string {
		return detectionFrom(netcfg.Facts{Links: links}, p, "", panel.FaultNone, time.Now()).HotspotAddress
	}
	if a := got(uplink...); a != "" {
		t.Fatalf("hotspot down, panel exposed on the uplink address %s", a)
	}
	if a := got(append(uplink, virtual...)...); a != "192.168.137.1" {
		t.Fatalf("hotspot up, panel address = %q", a)
	}
	// Cable uplink, Wi-Fi still joined to another network.
	p.Uplink = "eth0"
	if a := got(uplink...); a != "" {
		t.Fatalf("panel exposed on the other network %s", a)
	}
}
