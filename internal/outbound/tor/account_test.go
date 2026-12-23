// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOwnerOfProgram(t *testing.T) {
	file := func(uid, gid uint32, mode fs.FileMode) fileFacts { return fileFacts{uid: uid, gid: gid, mode: mode} }
	dir := func(uid, gid uint32, mode fs.FileMode) fileFacts {
		return fileFacts{uid: uid, gid: gid, mode: mode | fs.ModeDir}
	}
	root := dir(0, 0, 0o755)
	// Homebrew: the installing user owns it, and admin may write the folders.
	brew := []fileFacts{file(501, 80, 0o555), dir(501, 80, 0o775), root}
	for _, tc := range []struct {
		name   string
		chain  []fileFacts
		euid   int
		darwin bool
		owner  uint32
		ok     bool
	}{
		{"system install", []fileFacts{file(0, 0, 0o755), root}, 0, false, 0, true},
		{"homebrew, root service", brew, 0, true, 501, true},
		{"homebrew, its own user", brew, 501, true, 501, true},
		{"homebrew, another user", brew, 502, true, 0, false},
		{"same layout on linux", brew, 0, false, 0, false},
		{"root file in a user folder", []fileFacts{file(0, 0, 0o755), dir(501, 80, 0o755), root}, 0, true, 501, true},
		{"two owners", []fileFacts{file(501, 80, 0o755), dir(502, 80, 0o755), root}, 0, true, 0, false},
		{"world writable", []fileFacts{file(501, 80, 0o757), root}, 0, true, 0, false},
		{"another group writes", []fileFacts{file(501, 20, 0o775), root}, 0, true, 0, false},
		{"admin writes a root program", []fileFacts{file(0, 0, 0o755), dir(0, 80, 0o775), root}, 0, true, 0, false},
		{"sticky temporary folder", []fileFacts{file(501, 0, 0o755), dir(0, 0, 0o777|fs.ModeSticky)}, 501, false, 501, true},
	} {
		owner, ok := ownerOf(tc.chain, tc.euid, tc.darwin)
		assert.Equal(t, tc.ok, ok, tc.name)
		assert.Equal(t, tc.owner, owner, tc.name)
	}
}

func TestRunAccount(t *testing.T) {
	group := func(uid uint32) (uint32, error) {
		if uid == 999 {
			return 0, errors.New("no such user")
		}
		return 20, nil
	}
	for _, tc := range []struct {
		name             string
		euid             int
		uid, gid         uint32
		owners           []uint32
		wantUID, wantGID uint32
		ok               bool
	}{
		{"system programs stay as configured", 0, 0, 0, []uint32{0, 0}, 0, 0, true},
		{"system programs, account set", 0, 70, 70, []uint32{0, 0}, 70, 70, true},
		{"user programs run as that user", 0, 0, 0, []uint32{501, 501}, 501, 20, true},
		{"tor alone", 0, 0, 0, []uint32{501}, 501, 20, true},
		{"operator names the same user", 0, 501, 80, []uint32{501}, 501, 80, true},
		{"operator names another user", 0, 70, 70, []uint32{501}, 0, 0, false},
		{"owners differ", 0, 0, 0, []uint32{501, 502}, 0, 0, false},
		{"one is the system's", 0, 0, 0, []uint32{0, 501}, 0, 0, false},
		{"unknown account", 0, 0, 0, []uint32{999}, 0, 0, false},
		{"not the superuser", 501, 0, 0, []uint32{0, 501}, 0, 0, true},
	} {
		uid, gid, err := runAccount(tc.euid, tc.uid, tc.gid, tc.owners, group)
		assert.Equal(t, tc.ok, err == nil, tc.name)
		if err != nil {
			assert.ErrorIs(t, err, ErrUntrustedProgram, tc.name)
		}
		assert.Equal(t, [2]uint32{tc.wantUID, tc.wantGID}, [2]uint32{uid, gid}, tc.name)
	}
}

// A root tor must not be started in a directory another account controls.
func TestDataDirectoryOwner(t *testing.T) {
	assert.True(t, ownDataDir(0, 0, 0))
	assert.True(t, ownDataDir(0, 0, 501), "made by the service, about to be handed over")
	assert.True(t, ownDataDir(501, 0, 501))
	assert.False(t, ownDataDir(501, 0, 0), "tor would run as root in a user's directory")
	assert.False(t, ownDataDir(502, 0, 501))
	assert.True(t, ownDataDir(501, 501, 0))
}
