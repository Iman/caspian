// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// locations are under Program Files, which only administrators can write: the
// Tor Expert Bundle unpacked into "Program Files\Tor".
func locations(names ...string) []string {
	root, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return nil
	}
	var out []string
	for _, name := range names {
		for _, dir := range []string{`Tor`, `Tor\tor`} {
			if name != "tor" {
				dir += `\pluggable_transports`
			}
			out = append(out, filepath.Join(root, dir, name+".exe"))
		}
	}
	return out
}

// trusted resolves path and checks the owner and access list of the file and of
// its directories. The second result is the account it must run as; Windows has
// none to switch to.
func trusted(path string) (string, uint32, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", 0, err
	}
	fi, err := os.Stat(resolved)
	if err != nil || !fi.Mode().IsRegular() {
		return "", 0, ErrUntrustedProgram
	}
	if !safeObject(resolved, false) || !safeObject(filepath.Dir(resolved), true) || !safeObject(filepath.Dir(path), true) {
		return "", 0, ErrUntrustedProgram
	}
	return resolved, 0, nil
}

// PrivateDir reports whether dir is a real directory, not a link or a
// junction, that only the system, administrators or this account can change.
func PrivateDir(dir string) error {
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if fi.Mode().Type() != os.ModeDir {
		return errors.New(dir + " is not a directory")
	}
	if !safeObject(dir, true) {
		return errors.New(dir + " can be changed by other accounts")
	}
	return nil
}

// safeObject reads the security descriptor for onlyTrustedMayChange.
func safeObject(path string, dir bool) bool {
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return false
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		return false
	}
	acl, _, err := sd.DACL()
	if err != nil || acl == nil {
		return false
	}
	entries := make([]accessEntry, 0, acl.AceCount)
	for i := range uint32(acl.AceCount) {
		var ace *windows.ACCESS_ALLOWED_ACE
		if windows.GetAce(acl, i, &ace) != nil {
			return false
		}
		e := accessEntry{kind: ace.Header.AceType, flags: ace.Header.AceFlags}
		if e.kind == allowEntry { // other layouts put the SID elsewhere
			e.mask, e.sid = uint32(ace.Mask), (*windows.SID)(unsafe.Pointer(&ace.SidStart)).String()
		}
		entries = append(entries, e)
	}
	var self string
	if user, err := windows.GetCurrentProcessToken().GetTokenUser(); err == nil {
		self = user.User.Sid.String()
	}
	return onlyTrustedMayChange(owner.String(), true, entries, self, dir)
}

func environment(home string) []string {
	return []string{"HOME=" + home, "SystemRoot=" + os.Getenv("SystemRoot")}
}

// isolate keeps the child from opening a console window. It runs as the
// service's account: another one would need that account's token.
func isolate(cmd *exec.Cmd, _, _ uint32) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

// signalGroup ends tor. Its transport exits when the standard input tor held
// open for it closes.
func signalGroup(cmd *exec.Cmd, _ bool) { _ = cmd.Process.Kill() }

func handOver(*os.File, uint32, uint32) error { return nil }

// protectDir has nothing to add here: the directory inherits the access list
// of the service's own folder.
func protectDir(string, uint32, uint32) error { return nil }
