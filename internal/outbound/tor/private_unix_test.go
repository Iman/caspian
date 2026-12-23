// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

//go:build unix

package tor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOnlyADirectoryThatNobodyElseCanWriteIsPrivate(t *testing.T) {
	root := t.TempDir()
	dir := func(name string, mode os.FileMode) string {
		p := filepath.Join(root, name)
		if err := os.Mkdir(p, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(p, mode); err != nil {
			t.Fatal(err)
		}
		return p
	}
	good := dir("good", 0o700)
	if err := PrivateDir(good); err != nil {
		t.Errorf("a 0700 directory of this account: %v", err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(good, link); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, p := range map[string]string{
		"a link":                     link,
		"a file":                     file,
		"missing":                    filepath.Join(root, "missing"),
		"a group-writable directory": dir("group", 0o770),
		"a world-writable directory": dir("world", 0o702),
	} {
		if PrivateDir(p) == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if privateDir(good, os.Geteuid()+1) == nil {
		t.Error("a directory owned by another account was accepted")
	}
}
