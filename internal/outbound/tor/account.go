// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import "io/fs"

// Which account tor runs as, decided from who can change its files. Kept apart
// from the system calls so that it is tested without being the superuser.

type fileFacts struct {
	uid, gid uint32
	mode     fs.FileMode
}

// adminGroup is macOS's "admin", which Homebrew lets write its folders.
const adminGroup = 80

// ownerOf looks at a program and every directory above it. It returns the one
// account other than the superuser that owns any of them, or 0, and false when
// the program cannot be trusted. Another account's program is accepted only by
// a root service on macOS, which then has to run it as that account.
func ownerOf(chain []fileFacts, euid int, darwin bool) (uint32, bool) {
	var owner uint32
	for _, f := range chain {
		if f.uid == 0 {
			continue
		}
		if owner != 0 && f.uid != owner {
			return 0, false
		}
		owner = f.uid
	}
	if owner != 0 && int(owner) != euid && (euid != 0 || !darwin) {
		return 0, false
	}
	for _, f := range chain {
		// In a sticky directory only the owner can replace a file.
		if f.mode.IsDir() && f.mode&fs.ModeSticky != 0 {
			continue
		}
		// The admin group counts only where nothing will run as root.
		admins := darwin && f.gid == adminGroup && owner != 0
		if f.mode&0o002 != 0 || (f.mode&0o020 != 0 && f.gid != 0 && !admins) {
			return 0, false
		}
	}
	return owner, true
}

// runAccount returns the account to start these programs as, given their
// owners. A root service never runs another account's program as anything but
// that account.
func runAccount(euid int, uid, gid uint32, owners []uint32, primaryGroup func(uint32) (uint32, error)) (uint32, uint32, error) {
	var user uint32
	for _, o := range owners {
		user = max(user, o)
	}
	if euid != 0 || user == 0 {
		return uid, gid, nil
	}
	for _, o := range owners {
		if o != user {
			return 0, 0, ErrUntrustedProgram
		}
	}
	switch uid {
	case user:
		return uid, gid, nil
	case 0:
		if g, err := primaryGroup(user); err == nil && g != 0 {
			return user, g, nil
		}
	}
	return 0, 0, ErrUntrustedProgram
}

// ownDataDir reports whether a directory owned by owner may be used by a tor
// that runs as uid, started by a service running as euid.
func ownDataDir(owner uint32, euid int, uid uint32) bool {
	return int(owner) == euid || (uid != 0 && owner == uid)
}
