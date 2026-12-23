// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import "slices"

// The decision behind the Windows check in detect_windows.go, kept apart from
// the system calls so that it is tested everywhere.

type accessEntry struct {
	kind, flags uint8
	mask        uint32 // of an allow entry
	sid         string // of an allow entry
}

const (
	trustedInstaller = "S-1-5-80-956008885-3418522649-1831038044-1853292631-2271478464"
	localSystem      = "S-1-5-18"
	administrators   = "S-1-5-32-544"
	creatorOwner     = "S-1-3-0"

	allowEntry  = 0
	inheritOnly = 0x08

	// write or add, append or add a folder, delete, change the access list or
	// the owner, generic write and generic all.
	changeRights = 0x2 | 0x4 | 0x10000 | 0x40000 | 0x80000 | 0x40000000 | 0x10000000
	deleteChild  = 0x40 // of a directory
)

var denyEntries = []uint8{1, 6, 10, 12} // plain, object, callback, callback object

// onlyTrustedMayChange reports whether only the system, administrators,
// TrustedInstaller or self can change the object. An owner can always rewrite
// the access list, so the owner has to be one of them too. An entry that is
// neither a plain allow nor a deny is not read here, so it is not trusted.
func onlyTrustedMayChange(owner string, hasList bool, entries []accessEntry, self string, dir bool) bool {
	trustedSID := func(sid string) bool {
		return sid != "" && (sid == localSystem || sid == administrators || sid == trustedInstaller || sid == self)
	}
	if !hasList || !trustedSID(owner) { // no list means everyone may write
		return false
	}
	rights := uint32(changeRights)
	if dir {
		rights |= deleteChild
	}
	for _, e := range entries {
		switch {
		case e.flags&inheritOnly != 0 || slices.Contains(denyEntries, e.kind):
		case e.kind != allowEntry:
			return false
		case e.mask&rights != 0 && e.sid != creatorOwner && !trustedSID(e.sid):
			return false
		}
	}
	return true
}
