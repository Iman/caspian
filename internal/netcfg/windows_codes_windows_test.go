// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build windows && (amd64 || arm64)

package netcfg

import (
	"errors"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Reads only: it needs no elevation and changes nothing. It shows what this
// Windows answers for an adapter that is not there.
func TestWindowsCodesForAMissingAdapter(t *testing.T) {
	name, err := windows.UTF16PtrFromString("caspian-no-such-adapter")
	if err != nil {
		t.Fatal(err)
	}
	var luid netLUID
	err = call(procConvertInterfaceAliasToLuid, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&luid)))
	report(t, "ConvertInterfaceAliasToLuid", err, windows.ERROR_INVALID_PARAMETER)

	var row mibIPInterfaceRow
	row.Family = afInet
	row.InterfaceLUID = netLUID(uint64(131)<<48 | uint64(0x00fffffe)<<24) // held by no adapter
	err = call(procGetIpInterfaceEntry, uintptr(unsafe.Pointer(&row)))
	// Microsoft documents ERROR_FILE_NOT_FOUND. Windows 11 answers this one.
	report(t, "GetIpInterfaceEntry", err, windows.ERROR_NOT_FOUND)
}

func report(t *testing.T, what string, got error, want windows.Errno) {
	t.Helper()
	var code windows.Errno
	errors.As(got, &code)
	t.Logf("%s: code %d, %v", what, uint32(code), got)
	if code != want {
		t.Errorf("%s: code %d, want %d", what, uint32(code), uint32(want))
	}
}
