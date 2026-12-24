// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestLicenceListsMatchTheLinkedModules fails when a module is linked and not
// credited, or credited and no longer linked, and when the committed file is
// out of date.
func TestLicenceListsMatchTheLinkedModules(t *testing.T) {
	root, err := repositoryRoot()
	if err != nil {
		t.Fatal(err)
	}
	// generate compares NOTICE with the linked modules first.
	want, mods, err := generate(root)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, outName))
	if err != nil {
		t.Fatal(err)
	}
	got := strings.ReplaceAll(string(b), "\r\n", "\n")

	listed := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^Module: (\S+)$`).FindAllStringSubmatch(got, -1) {
		listed[m[1]] = true
	}
	if err := differences(outName, mods, listed); err != nil {
		t.Error(err)
	}
	if got != want {
		t.Errorf("%s is out of date. Run: go run ./scripts/gen-licences", outName)
	}
}
