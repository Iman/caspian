// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

//go:build unix

package tor

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// otherGroup is a group this process may give a file to, other than the one a
// new file gets.
func otherGroup(t *testing.T, not uint32) uint32 {
	t.Helper()
	groups, err := os.Getgroups()
	require.NoError(t, err)
	for _, g := range groups {
		if uint32(g) != not && g != 0 {
			return uint32(g)
		}
	}
	t.Skip("this account has one group only")
	return 0
}

// The directory belongs to the account tor runs as, which could put a hard
// link to another file under the name between writing and handing over.
func TestOwnershipGoesThroughTheOpenFile(t *testing.T) {
	dir := t.TempDir()
	victim := filepath.Join(dir, "victim")
	require.NoError(t, os.WriteFile(victim, nil, 0o600))
	fi, err := os.Stat(victim)
	require.NoError(t, err)
	before := groupID(fi)
	uid, gid := uint32(os.Getuid()), otherGroup(t, before)

	path := filepath.Join(dir, "torrc")
	require.NoError(t, writeNew(path, "x", uid, gid))
	fi, err = os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, gid, groupID(fi), "the new file is handed over")

	beforeHandOver = func(path string) {
		require.NoError(t, os.Remove(path))
		require.NoError(t, os.Link(victim, path))
	}
	defer func() { beforeHandOver = func(string) {} }()
	require.NoError(t, writeNew(path, "x", uid, gid))
	fi, err = os.Stat(victim)
	require.NoError(t, err)
	assert.Equal(t, before, groupID(fi), "the linked file was given away")
}
