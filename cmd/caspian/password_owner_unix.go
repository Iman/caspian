// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build unix

package main

import (
	"errors"
	"io/fs"
	"os"
	"syscall"
)

// restoreStateOwner runs as root in a directory the panel account owns, so it
// changes the owner of a plain file through its own handle and of nothing else.
func restoreStateOwner(path string, fi fs.FileInfo) error {
	st := fi.Sys().(*syscall.Stat_t)
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	now, err := f.Stat()
	if err != nil {
		return err
	}
	if s, ok := now.Sys().(*syscall.Stat_t); !ok || !now.Mode().IsRegular() || s.Nlink != 1 {
		return errors.New("the panel state is not a plain file")
	}
	return f.Chown(int(st.Uid), int(st.Gid))
}
