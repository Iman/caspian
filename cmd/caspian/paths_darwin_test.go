// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

//go:build darwin

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// tor installed by Homebrew is run as the person who installed it, not as
// root, so every directory above its data directory has to let any account
// through. The state directory does not, which is why it is elsewhere.
func TestTheTorDataDirectoryCanBeReachedByAnyAccount(t *testing.T) {
	dir := platformLayout().TorDataDir
	if !filepath.IsAbs(dir) {
		t.Fatalf("no absolute tor data directory: %q", dir)
	}
	resolved, err := filepath.EvalSymlinks(filepath.Dir(dir))
	if err != nil {
		t.Fatal(err)
	}
	for d := resolved; ; d = filepath.Dir(d) {
		fi, err := os.Stat(d)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm()&0o001 == 0 {
			t.Errorf("%s (%v) does not let another account through", d, fi.Mode().Perm())
		}
		if d == filepath.Dir(d) {
			return
		}
	}
}
