// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWindowsAccessList(t *testing.T) {
	const (
		system = "S-1-5-18"
		admins = "S-1-5-32-544"
		users  = "S-1-5-32-545"
		self   = "S-1-5-21-1-2-3-1001"
		read   = 0x001200a9
	)
	allow := func(sid string, mask uint32) accessEntry { return accessEntry{sid: sid, mask: mask} }
	base := []accessEntry{allow(system, 0x001f01ff), allow(admins, 0x001f01ff), allow(users, read)}
	with := func(e ...accessEntry) []accessEntry { return append(append([]accessEntry(nil), base...), e...) }
	for _, tc := range []struct {
		name    string
		owner   string
		entries []accessEntry
		dir     bool
		want    bool
	}{
		{"program files", admins, base, false, true},
		{"trusted installer owns", trustedInstaller, base, true, true},
		{"own user", self, with(allow(self, 0x001f01ff)), false, true},
		{"users may write", admins, with(allow(users, 0x2)), false, false},
		{"users may append", admins, with(allow(users, 0x4)), false, false},
		{"users may change the list", admins, with(allow(users, 0x40000)), false, false},
		{"owned by a user", users, base, false, false},
		{"no owner", "", base, false, false},
		{"delete child on a directory", admins, with(allow(users, 0x40)), true, false},
		{"that bit on a file", admins, with(allow(users, 0x40)), false, true},
		{"inherit only", admins, with(accessEntry{flags: 0x08, sid: users, mask: 0x10000000}), true, true},
		{"deny", admins, with(accessEntry{kind: 1, sid: users, mask: 0x2}), false, true},
		{"object deny", admins, with(accessEntry{kind: 6}), false, true},
		{"callback deny", admins, with(accessEntry{kind: 10}), false, true},
		{"callback object deny", admins, with(accessEntry{kind: 12}), false, true},
		{"object allow", admins, with(accessEntry{kind: 5}), false, false},
		{"callback allow", admins, with(accessEntry{kind: 9}), false, false},
		{"callback object allow", admins, with(accessEntry{kind: 11}), false, false},
		{"unknown type", admins, with(accessEntry{kind: 200}), false, false},
	} {
		assert.Equal(t, tc.want, onlyTrustedMayChange(tc.owner, true, tc.entries, self, tc.dir), tc.name)
	}
	assert.False(t, onlyTrustedMayChange(admins, false, nil, self, false), "no list means everyone")
}
