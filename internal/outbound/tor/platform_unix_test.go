// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

//go:build unix

package tor

import (
	"os"
	"syscall"
)

func processExists(pid int) bool { return syscall.Kill(pid, 0) == nil }

func groupID(fi os.FileInfo) uint32 { return fi.Sys().(*syscall.Stat_t).Gid }
