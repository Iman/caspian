// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// within reports whether path is dir or something below it.
func within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// What the privileged service trusts is kept where only the privileged account
// can write, apart from the panel's state.
func TestThePrivilegedServiceTrustsNothingInThePanelsStateDirectory(t *testing.T) {
	for name, l := range map[string]layoutTable{"linux": linuxLayout(), "this platform": layout} {
		tor := l.TorDataDir
		if tor == "" {
			tor = filepath.Join(filepath.Dir(l.JournalPath), "tor")
		}
		for what, p := range map[string]string{"journal": l.JournalPath, "tor data": tor} {
			if within(p, l.StateDir) {
				t.Errorf("%s: the %s (%s) is inside the panel's state directory %s", name, what, p, l.StateDir)
			}
		}
	}
}

func TestTheLeaseFileIsNotInThePanelsStateDirectory(t *testing.T) {
	lease := hotspotPaths().LeaseFile
	if within(filepath.ToSlash(lease), linuxLayout().StateDir) {
		t.Errorf("the lease file %s, which dnsmasq opens as root, is inside the panel's state directory", lease)
	}
}

func TestAnOldJournalIsRemovedAndNeverFollowed(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	state := t.TempDir()
	old := filepath.Join(state, "netcfg.journal")

	if err := os.WriteFile(old, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dropOldJournal(state, log)
	if _, err := os.Lstat(old); !os.IsNotExist(err) {
		t.Errorf("the old journal is still there: %v", err)
	}

	target := filepath.Join(t.TempDir(), "kept")
	if err := os.WriteFile(target, []byte("keep\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, old); err != nil {
		t.Skip("cannot make a link here:", err)
	}
	dropOldJournal(state, log)
	if _, err := os.Lstat(old); !os.IsNotExist(err) {
		t.Errorf("the link is still there: %v", err)
	}
	if b, err := os.ReadFile(target); err != nil || string(b) != "keep\n" {
		t.Errorf("the target of the link was touched: %q %v", b, err)
	}

	// A state directory that is itself a link is left alone.
	other := t.TempDir()
	if err := os.WriteFile(filepath.Join(other, "netcfg.journal"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "state")
	if err := os.Symlink(other, link); err != nil {
		t.Fatal(err)
	}
	dropOldJournal(link, log)
	if _, err := os.Lstat(filepath.Join(other, "netcfg.journal")); err != nil {
		t.Errorf("a file was removed through a linked state directory: %v", err)
	}
}
