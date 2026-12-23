// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

//go:build unix

package tor

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
)

// locations are the places packages install to. Homebrew files belong to the
// user who installed them: a root service on macOS runs them as that user.
func locations(names ...string) []string {
	dirs := []string{"/usr/bin", "/usr/sbin", "/usr/local/bin", "/usr/local/sbin"}
	if runtime.GOOS == "darwin" {
		dirs = []string{"/opt/local/bin", "/usr/local/bin", "/opt/homebrew/bin"}
	}
	var out []string
	for _, name := range names {
		for _, dir := range dirs {
			out = append(out, filepath.Join(dir, name))
		}
	}
	return out
}

// trusted resolves path and checks who can change the file, or swap it through
// a directory above it. The second result is the account other than the
// superuser that can, which tor must then run as, or 0.
func trusted(path string) (string, uint32, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", 0, err
	}
	linkDir, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return "", 0, err
	}
	var chain []fileFacts
	add := func(p string) (os.FileInfo, error) {
		fi, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		st, ok := fi.Sys().(*syscall.Stat_t)
		if !ok {
			return nil, ErrUntrustedProgram
		}
		chain = append(chain, fileFacts{uid: st.Uid, gid: st.Gid, mode: fi.Mode()})
		return fi, nil
	}
	fi, err := add(resolved)
	if err != nil {
		return "", 0, err
	}
	if !fi.Mode().IsRegular() || fi.Mode()&0o111 == 0 {
		return "", 0, ErrUntrustedProgram
	}
	for _, dir := range []string{filepath.Dir(resolved), linkDir} {
		for {
			if _, err := add(dir); err != nil {
				return "", 0, err
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	owner, ok := ownerOf(chain, os.Geteuid(), runtime.GOOS == "darwin")
	if !ok {
		return "", 0, ErrUntrustedProgram
	}
	return resolved, owner, nil
}

func environment(home string) []string {
	return []string{"HOME=" + home, "PATH=/usr/bin:/bin"}
}

// isolate gives the child its own process group, so that its transport can be
// ended with it, and the account asked for.
func isolate(cmd *exec.Cmd, uid, gid uint32) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if uid != 0 {
		cmd.SysProcAttr.Credential = &syscall.Credential{Uid: uid, Gid: gid}
	}
}

func signalGroup(cmd *exec.Cmd, polite bool) {
	sig := syscall.SIGKILL
	if polite {
		sig = syscall.SIGINT
	}
	if err := syscall.Kill(-cmd.Process.Pid, sig); err != nil && !errors.Is(err, syscall.ESRCH) {
		_ = cmd.Process.Kill()
	}
}

// handOver gives the open file to the account tor runs as. It never goes by
// name: that account can put another file there.
func handOver(f *os.File, uid, gid uint32) error {
	if uid == 0 {
		return nil
	}
	return f.Chown(int(uid), int(gid))
}

// protectDir closes the data directory to others and hands it over, through one
// open handle that cannot be a link. It refuses a directory that another
// account owns.
func protectDir(path string, uid, gid uint32) error {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || !ownDataDir(st.Uid, os.Geteuid(), uid) {
		return errors.New("the directory belongs to another account")
	}
	return errors.Join(f.Chmod(0o700), handOver(f, uid, gid))
}
