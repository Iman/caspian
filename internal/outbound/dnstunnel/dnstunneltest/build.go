// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

// Package dnstunneltest builds the public DNS tunnel servers, for tests.
package dnstunneltest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Build compiles a server from source into dir and returns its path. kind is
// "dnstt" for the ordinary upstream server, or "vaydns" for the fork's own.
func Build(dir, kind string) (string, error) {
	path := filepath.Join(dir, kind+"-server")
	if runtime.GOOS == "windows" {
		path += ".exe"
	}
	var cmd *exec.Cmd
	if kind == "dnstt" {
		cmd = exec.Command("go", "install", "www.bamsoftware.com/git/dnstt.git/dnstt-server@v1.20260501.0")
		cmd.Env = append(os.Environ(), "GOBIN="+dir, "GOFLAGS=")
	} else {
		// Its go.mod has a replace line, so "go install pkg@version" refuses
		// it, and its server needs modules Caspian does not. Build it from a
		// throwaway module instead.
		mod := "module vaydnsrig\n\ngo 1.27\n\nrequire github.com/net2share/vaydns v0.2.8\n"
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o600); err != nil {
			return "", err
		}
		cmd = exec.Command("go", "build", "-mod=mod", "-o", path, "github.com/net2share/vaydns/vaydns-server")
		cmd.Dir, cmd.Env = dir, append(os.Environ(), "GOFLAGS=", "GOWORK=off")
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("%w: %s", err, out)
	}
	return path, nil
}
