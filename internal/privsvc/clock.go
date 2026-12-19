// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package privsvc

import "time"

// DefaultClockFloor is the earliest wall-clock time this build will attempt a
// connection at.
//
// REALITY includes the wall clock in the handshake. On a device without a
// battery clock, a stale time can cause a server to refuse authentication.
// The older date check on allowInsecure in design section 9 no longer applies.
//
// The value is the date this package was written. A clock behind it is a clock
// that was never set: the software did not exist then. It is deliberately not
// derived from the build timestamp, because that is not reproducible and a
// reproducible build is a property this project keeps
// (docs/LAYOUT.md, release artefacts and checksums).
//
// The floor only detects stale clocks. Servers can also reject future times.
var DefaultClockFloor = time.Date(2026, 8, 30, 0, 0, 0, 0, time.UTC)

// clockPlausible reports whether now is late enough to attempt a connection.
func clockPlausible(now, floor time.Time) bool { return !now.Before(floor) }
