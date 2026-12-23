// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Program is what was found out about one program.
type Program struct {
	Path    string // empty when not found
	Version string // empty when it could not be read
	Err     error  // nil, a not-installed error, or ErrUntrustedProgram

	owner uint32 // the account it must run as when it is not the system's
}

var versionPattern = regexp.MustCompile(`\d+(\.\d+)+(-[0-9A-Za-z.]+)?`)

// Detect looks for tor and for the transport program, and reads their versions.
// It reports each separately, whatever the bridges need. A program that other
// users can change is reported and never run.
func Detect(ctx context.Context, c Config) (torProgram, transport Program) {
	torProgram = locate(c.TorPath, locations("tor"), ErrTorNotInstalled)
	transport = locate(c.TransportPath, locations("lyrebird", "obfs4proxy"), ErrTransportNotInstalled)
	torProgram.Version = version(ctx, c, torProgram, "--version")
	transport.Version = version(ctx, c, transport, "-version")
	return torProgram, transport
}

// locate takes the override, or else the first of the fixed locations that
// exists and can be trusted. PATH is never searched.
func locate(override string, fixed []string, missing error) Program {
	if override != "" {
		fixed = []string{override}
	}
	refused := Program{Err: missing}
	for _, path := range fixed {
		if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		resolved, owner, err := trusted(path)
		if err == nil {
			return Program{Path: resolved, owner: owner}
		}
		refused = Program{Path: path, Err: ErrUntrustedProgram}
	}
	return refused
}

func version(ctx context.Context, c Config, p Program, flag string) string {
	if p.Err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, p.Path, flag)
	cmd.Env, cmd.WaitDelay = environment(""), time.Second
	uid, gid, err := runAccount(os.Geteuid(), c.UID, c.GID, []uint32{p.owner}, primaryGroup)
	if err != nil {
		return ""
	}
	isolate(cmd, uid, gid)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return ""
	}
	first, _, _ := strings.Cut(string(out), "\n")
	return versionPattern.FindString(first)
}

func primaryGroup(uid uint32) (uint32, error) {
	u, err := user.LookupId(strconv.FormatUint(uint64(uid), 10))
	if err != nil {
		return 0, err
	}
	gid, err := strconv.ParseUint(u.Gid, 10, 32)
	return uint32(gid), err
}

// installed is what to start and the account to start it as.
type installed struct {
	tor, transport string
	uid, gid       uint32
}

// programs returns what to run for these bridges, or what is missing.
func (c Config) programs(bridges []bridge) (installed, error) {
	t := locate(c.TorPath, locations("tor"), ErrTorNotInstalled)
	needed, lyrebird := false, false
	for _, b := range bridges {
		needed = needed || b.transport != ""
		lyrebird = lyrebird || b.transport == "webtunnel"
	}
	owners := []uint32{t.owner}
	var p Program
	if needed {
		p = locate(c.TransportPath, locations("lyrebird", "obfs4proxy"), ErrTransportNotInstalled)
		// obfs4proxy, lyrebird's predecessor, has no webtunnel.
		if p.Err == nil && lyrebird && strings.Contains(filepath.Base(p.Path), "obfs4proxy") {
			p = Program{Err: ErrTransportNotInstalled}
		}
		owners = append(owners, p.owner)
	}
	if err := errors.Join(t.Err, p.Err); err != nil {
		return installed{}, err
	}
	uid, gid, err := runAccount(os.Geteuid(), c.UID, c.GID, owners, primaryGroup)
	if err != nil {
		return installed{}, err
	}
	return installed{tor: t.Path, transport: p.Path, uid: uid, gid: gid}, nil
}
