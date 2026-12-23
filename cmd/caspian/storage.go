// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package main

import (
	"log/slog"
	"os"
	"path/filepath"

	"caspianbyoc.org/caspian/internal/outbound/tor"
)

// prepareServiceDir makes the privileged service's own directory if it is
// absent, and refuses one that anything but the privileged account can write.
func prepareServiceDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := restrictServiceDir(dir); err != nil {
		return err
	}
	return tor.PrivateDir(dir)
}

// dropOldJournal removes a journal at the place an earlier version kept it, in
// the panel's state directory. It is never read there, and never followed: a
// link is removed as a link, and a linked state directory is left alone.
func dropOldJournal(stateDir string, log *slog.Logger) {
	if fi, err := os.Lstat(stateDir); err != nil || fi.Mode().Type() != os.ModeDir {
		return
	}
	old := filepath.Join(stateDir, "netcfg.journal")
	if _, err := os.Lstat(old); err != nil {
		return
	}
	if err := os.Remove(old); err != nil {
		log.Warn("an old teardown journal could not be removed; it is not read", "file", old, "error", err.Error())
		return
	}
	log.Warn("removed an old teardown journal without reading it", "file", old)
}
