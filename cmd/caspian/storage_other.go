// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

//go:build !windows

package main

// The directory is made with mode 0700, and tor.PrivateDir checks it.
func restrictServiceDir(string) error { return nil }
