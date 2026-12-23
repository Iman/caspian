// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

//go:build unix

package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// The password reset runs as root in a directory that the panel account owns,
// so giving the new file back must never act on the target of a link.
func TestRestoringTheStateOwnerNeverFollowsALink(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "state.json")
	if err := os.WriteFile(state, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Lstat(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := restoreStateOwner(state, fi); err != nil {
		t.Fatalf("a regular file: %v", err)
	}
	for name, plant := range map[string]func() error{
		"a symbolic link": func() error { return os.Symlink(filepath.Join(dir, "other"), state) },
		"a hard link":     func() error { return os.Link(filepath.Join(dir, "other"), state) },
	} {
		if err := os.WriteFile(filepath.Join(dir, "other"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		_ = os.Remove(state)
		if err := plant(); err != nil {
			t.Fatal(err)
		}
		if err := restoreStateOwner(state, fakeOwner{fi}); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

type fakeOwner struct{ fs.FileInfo }

func (f fakeOwner) Sys() any {
	st := *f.FileInfo.Sys().(*syscall.Stat_t)
	return &st
}
