// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

//go:build unix

package tor

import (
	"errors"
	"os"
	"syscall"
)

// PrivateDir reports whether dir is a real directory, not a link, that nobody
// but the account running this program can write.
func PrivateDir(dir string) error { return privateDir(dir, os.Geteuid()) }

func privateDir(dir string, owner int) error {
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	switch {
	case !fi.IsDir():
		return errors.New(dir + " is not a directory")
	case !ok || int(st.Uid) != owner:
		return errors.New(dir + " belongs to another account")
	case fi.Mode().Perm()&0o022 != 0:
		return errors.New(dir + " can be written by other accounts")
	}
	return nil
}
