// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import (
	"os"
	"testing"

	"caspianbyoc.org/caspian/internal/outbound/tor/torfake"
)

// TestMain lets a copy of this test binary stand in for tor and lyrebird.
func TestMain(m *testing.M) {
	if !torfake.Main() {
		os.Exit(m.Run())
	}
}
