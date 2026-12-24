// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

// Command gen-licences writes THIRD-PARTY-LICENSES.txt from the modules linked
// into ./cmd/caspian on every released platform, and from the parts outside Go
// listed below. Run it from the repository root:
//
//	go run ./scripts/gen-licences
//
// The file is committed because the binary embeds it. main_test.go fails when
// the committed file differs from what this program writes.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const outName = "THIRD-PARTY-LICENSES.txt"

var platforms = []string{
	"linux/amd64", "linux/arm64", "linux/arm",
	"windows/amd64", "windows/arm64",
	"darwin/amd64", "darwin/arm64",
}

type module struct {
	version, dir string
	// files are the licence, copyright and NOTICE files, as paths.
	files map[string]bool
	// copyrights are the lines found in the headers of the linked sources.
	copyrights map[string]bool
}

// component is something shipped that is not a Go module.
type component struct {
	name, version, licence, source string
	// copyright is for a component whose text files do not name the holder.
	copyright string
	// files are relative to the repository root.
	files []string
	// pkg, when set, is the linked package that carries adapted code.
	pkg  string
	note string
}

var (
	licenceFile   = regexp.MustCompile(`(?i)^(licen[cs]e|copying|copyright|notice|patents)`)
	copyrightLine = regexp.MustCompile(`Copyright\s*(\([cC]\)|©)?\s*[0-9]|Copyright\s*(\([cC]\)|©)`)
	noticeLine    = regexp.MustCompile(`^    ([a-z0-9.-]+\.[a-z]+/\S+)\s+(\S.*)$`)
)

func main() {
	log.SetFlags(0)
	root, err := repositoryRoot()
	if err == nil {
		var text string
		if text, _, err = generate(root); err == nil {
			err = os.WriteFile(filepath.Join(root, outName), []byte(text), 0o644)
		}
	}
	if err != nil {
		log.Fatal(err)
	}
}

func repositoryRoot() (string, error) {
	out, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil {
		return "", err
	}
	return filepath.Dir(strings.TrimSpace(string(out))), nil
}

// linked lists the modules and packages of ./cmd/caspian over all platforms.
func linked(root string) (map[string]*module, map[string]bool, error) {
	mods, pkgs := map[string]*module{}, map[string]bool{}
	for _, p := range platforms {
		goos, goarch, _ := strings.Cut(p, "/")
		cmd := exec.Command("go", "list", "-mod=readonly", "-deps",
			"-json=ImportPath,Dir,Module,GoFiles,CgoFiles,SFiles", "./cmd/caspian")
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=0", "GOWORK=off")
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, nil, fmt.Errorf("go list for %s: %w", p, err)
		}
		dec := json.NewDecoder(strings.NewReader(string(out)))
		for {
			var pkg struct {
				ImportPath, Dir           string
				GoFiles, CgoFiles, SFiles []string
				Module                    *struct {
					Path, Version, Dir string
					Main               bool
				}
			}
			if err := dec.Decode(&pkg); errors.Is(err, io.EOF) {
				break
			} else if err != nil {
				return nil, nil, err
			}
			pkgs[pkg.ImportPath] = true
			if pkg.Module == nil || pkg.Module.Main {
				continue
			}
			m := mods[pkg.Module.Path]
			if m == nil {
				m = &module{version: pkg.Module.Version, dir: pkg.Module.Dir,
					files: map[string]bool{}, copyrights: map[string]bool{}}
				mods[pkg.Module.Path] = m
			}
			// The package's directory and every one above it, up to the module.
			for dir := pkg.Dir; strings.HasPrefix(dir, m.dir); dir = filepath.Dir(dir) {
				entries, err := os.ReadDir(dir)
				if err != nil {
					return nil, nil, err
				}
				for _, e := range entries {
					if !e.IsDir() && licenceFile.MatchString(e.Name()) && !strings.HasSuffix(e.Name(), ".go") {
						m.files[filepath.Join(dir, e.Name())] = true
					}
				}
			}
			for _, name := range slices.Concat(pkg.GoFiles, pkg.CgoFiles, pkg.SFiles) {
				if err := headerCopyrights(filepath.Join(pkg.Dir, name), m.copyrights); err != nil {
					return nil, nil, err
				}
			}
		}
	}
	return mods, pkgs, nil
}

// headerCopyrights collects the copyright lines above the package clause.
func headerCopyrights(path string, into map[string]bool) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	s.Buffer(nil, 1<<20)
	for n := 0; n < 40 && s.Scan(); n++ {
		line := s.Text()
		if strings.HasPrefix(line, "package ") || strings.HasPrefix(line, "TEXT ") {
			break
		}
		if copyrightLine.MatchString(line) {
			into[strings.TrimSpace(strings.TrimLeft(line, "/*# \t"))] = true
		}
	}
	return s.Err()
}

// noticeModules reads the module list of NOTICE: module path to licence name.
func noticeModules(notice string) (map[string]string, error) {
	_, rest, ok := strings.Cut(notice, "\nEVERY MODULE LINKED INTO THE BINARY\n")
	list, _, ok2 := strings.Cut(rest, "\nGO RUNTIME AND STANDARD LIBRARY\n")
	if !ok || !ok2 {
		return nil, errors.New("NOTICE: the module list was not found between its two headings")
	}
	out := map[string]string{}
	for _, line := range strings.Split(list, "\n") {
		if m := noticeLine.FindStringSubmatch(line); m != nil {
			out[m[1]] = m[2]
		}
	}
	return out, nil
}

// differences names what is linked and not listed, and listed and not linked.
func differences[V any](where string, mods map[string]*module, listed map[string]V) error {
	var bad []string
	for path := range mods {
		if _, ok := listed[path]; !ok {
			bad = append(bad, path+" is linked but missing from "+where)
		}
	}
	for path := range listed {
		if _, ok := mods[path]; !ok {
			bad = append(bad, path+" is listed in "+where+" but no longer linked")
		}
	}
	if len(bad) == 0 {
		return nil
	}
	slices.Sort(bad)
	return errors.New(strings.Join(bad, "\n"))
}

// match returns the first group of pattern in the file.
func match(root, file, pattern string) (string, error) {
	b, err := os.ReadFile(filepath.Join(root, file))
	if err != nil {
		return "", err
	}
	m := regexp.MustCompile(pattern).FindSubmatch(b)
	if m == nil {
		return "", fmt.Errorf("%s: nothing matches %s", file, pattern)
	}
	return string(m[1]), nil
}

func components(root string) ([]component, error) {
	const installer = "packaging/windows/installer/build-installer.ps1"
	const controlProject = "tools/caspian-control/caspian-control.csproj"
	wintun, err1 := match(root, installer, `wintun-([0-9.]+)\.zip`)
	divert, err2 := match(root, installer, `WinDivert-([0-9.]+-A)\.zip`)
	service, err3 := match(root, controlProject, `"System\.ServiceProcess\.ServiceController" Version="([^"]+)"`)
	dotnet, err4 := match(root, controlProject, `<TargetFramework>net([0-9.]+)-windows`)
	winSDK, err5 := match(root, "tools/caspian-tethering/caspian-tethering.csproj", `<TargetFramework>net[0-9.]+-windows([0-9.]+)<`)
	goVersion, err6 := match(root, "go.mod", `(?m)^go ([0-9.]+)$`)
	if err := errors.Join(err1, err2, err3, err4, err5, err6); err != nil {
		return nil, err
	}
	// A new NuGet package in a shipped program needs an entry below.
	for _, project := range []string{controlProject, "tools/caspian-tethering/caspian-tethering.csproj"} {
		b, err := os.ReadFile(filepath.Join(root, project))
		if err != nil {
			return nil, err
		}
		for _, m := range regexp.MustCompile(`PackageReference Include="([^"]+)"`).FindAllStringSubmatch(string(b), -1) {
			if m[1] != "System.ServiceProcess.ServiceController" {
				return nil, fmt.Errorf("%s: package %s has no licence entry", project, m[1])
			}
		}
	}
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return nil, err
	}
	goLicence := filepath.Join(strings.TrimSpace(string(goroot)), "LICENSE")

	return []component{
		{name: "Go runtime and standard library", version: goVersion, licence: "BSD-3-Clause",
			source: "https://go.dev/", files: []string{goLicence}},
		{name: "libXray share-link parser (third_party/libxray-share)", version: "v26.3.27", licence: "MIT",
			source: "https://github.com/XTLS/libXray", files: []string{"third_party/libxray-share/LICENSE"}},
		{name: "SNI-Spoofing, adapted in internal/snispoof", version: "13b78cf7e073f38d9cadcff542faf4a00b0a6de2",
			licence: "GPL-3.0", source: "https://github.com/patterniha/SNI-Spoofing",
			files: []string{"third_party/sni-spoofing/README.md", "third_party/sni-spoofing/LICENSE.txt"}},
		{name: "juicity, parts adapted in internal/outbound/juicity", version: "v0.5.0", licence: "AGPL-3.0-only",
			source: "https://github.com/juicity/juicity", copyright: "Copyright (c) 2023 juicity",
			note: "The AGPL version 3 text is in the LICENSE file that accompanies this one."},
		{name: "daeuniverse/outbound, parts adapted in internal/outbound/juicity", version: "c607702d1c85",
			licence: "AGPL-3.0-only", source: "https://github.com/daeuniverse/outbound",
			copyright: "Copyright (c) 2022-2024 daeuniverse Organization",
			note:      "The AGPL version 3 text is in the LICENSE file that accompanies this one."},
		{name: "go-mc CFB8, copied into xray-core", version: "539b4a3a7f030332eb58b8a946116ae7907630d2", licence: "MIT",
			source: "https://github.com/Tnze/go-mc", files: []string{"third_party/go-mc/LICENSE"},
			pkg: "github.com/xtls/xray-core/transport/internet/finalmask/xmc"},
		{name: "Leopard, ported into klauspost/reedsolomon", version: "no version recorded", licence: "BSD-3-Clause",
			source: "https://github.com/catid/leopard", files: []string{"third_party/leopard/LICENSE"},
			pkg: "github.com/klauspost/reedsolomon"},
		{name: "WinDivert (Windows x64)", version: divert, licence: "LGPL-3.0",
			source: "https://github.com/basil00/WinDivert", files: []string{"third_party/windivert/LICENSE.txt"}},
		{name: "Wintun prebuilt wintun.dll (Windows)", version: wintun, licence: "Prebuilt Binaries License",
			source: "https://www.wintun.net/", copyright: "WireGuard LLC",
			files: []string{"third_party/wintun/PREBUILT-BINARIES-LICENSE.txt"}},
		{name: ".NET runtime and Windows Forms, inside the two Windows helper programs", version: dotnet,
			licence: "MIT; some files are under the .NET Library License", source: "https://github.com/dotnet/runtime",
			note: "Which files are under which licence:\nhttps://github.com/dotnet/core/blob/main/license-information-windows.md",
			files: []string{"third_party/dotnet/MIT-LICENSE.txt", "third_party/dotnet/LICENSE.txt",
				"third_party/dotnet/ThirdPartyNotices.txt"}},
		{name: "System.ServiceProcess.ServiceController, inside CaspianControl.exe", version: service, licence: "MIT",
			source: "https://www.nuget.org/packages/System.ServiceProcess.ServiceController",
			files:  []string{"third_party/dotnet/System.ServiceProcess.ServiceController-LICENSE.txt"}},
		{name: "Windows SDK .NET projection (Microsoft.Windows.SDK.NET.dll, WinRT.Runtime.dll), inside caspian-tethering.exe",
			version: winSDK, licence: "Microsoft Windows SDK licence terms", copyright: "Microsoft Corporation",
			source: "https://www.nuget.org/packages/Microsoft.Windows.SDK.NET.Ref",
			note: "Terms: https://aka.ms/WinSDKLicenseURL\n" +
				"Redistribution list: https://learn.microsoft.com/legal/windows-sdk/redist"},
		{name: "Inno Setup, the Windows Setup program itself", version: "6", licence: "Inno Setup License",
			source: "https://jrsoftware.org/", files: []string{"third_party/innosetup/LICENSE.txt"}},
	}, nil
}

// texts numbers each distinct text once.
type texts struct {
	number map[string]int
	all    []string
}

func (t *texts) add(path string) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	s := strings.Trim(strings.ReplaceAll(string(b), "\r\n", "\n"), "\ufeff\n")
	if n, ok := t.number[s]; ok {
		return n, nil
	}
	t.all = append(t.all, s)
	t.number[s] = len(t.all)
	return len(t.all), nil
}

// generate returns the file's content and the linked modules.
func generate(root string) (string, map[string]*module, error) {
	mods, pkgs, err := linked(root)
	if err != nil {
		return "", nil, err
	}
	notice, err := os.ReadFile(filepath.Join(root, "NOTICE"))
	if err != nil {
		return "", nil, err
	}
	names, err := noticeModules(strings.ReplaceAll(string(notice), "\r\n", "\n"))
	if err != nil {
		return "", nil, err
	}
	if err := differences("NOTICE", mods, names); err != nil {
		return "", nil, err
	}
	other, err := components(root)
	if err != nil {
		return "", nil, err
	}

	var b strings.Builder
	t := &texts{number: map[string]int{}}
	b.WriteString("THIRD-PARTY LICENCES\n\n" +
		"Generated by scripts/gen-licences. Do not edit.\n\n" +
		"Caspian's own licence is in LICENSE, with its terms in NOTICE. Each component\n" +
		"below keeps its own licence. The numbers point to the texts in part 3. Some\n" +
		"components serve one platform only. Where a text is a short GPL grant, the full\n" +
		"GNU GPL version 3 text is the one listed for SNI-Spoofing.\n\n" +
		"PART 1. COMPONENTS OUTSIDE THE GO MODULE LIST\n")
	for _, c := range other {
		if c.pkg != "" && !pkgs[c.pkg] {
			return "", nil, fmt.Errorf("%s is listed but %s is no longer linked", c.name, c.pkg)
		}
		fmt.Fprintf(&b, "\n%s\n  Version: %s\n  Licence: %s\n  Source: %s\n", c.name, c.version, c.licence, c.source)
		if c.copyright != "" {
			fmt.Fprintf(&b, "  %s\n", c.copyright)
		}
		if c.note != "" {
			fmt.Fprintf(&b, "  %s\n", strings.ReplaceAll(c.note, "\n", "\n  "))
		}
		for _, f := range c.files {
			path := f
			if !filepath.IsAbs(path) {
				path = filepath.Join(root, f)
			}
			n, err := t.add(path)
			if err != nil {
				return "", nil, err
			}
			fmt.Fprintf(&b, "  Text %d: %s\n", n, filepath.Base(f))
		}
	}

	b.WriteString("\nPART 2. GO MODULES LINKED INTO THE PROGRAM\n")
	for _, path := range sorted(mods) {
		m := mods[path]
		if len(m.files) == 0 {
			return "", nil, fmt.Errorf("%s has no licence file", path)
		}
		fmt.Fprintf(&b, "\nModule: %s\n  Version: %s\n  Licence: %s\n  Source: https://pkg.go.dev/mod/%s@%s\n",
			path, m.version, names[path], path, m.version)
		for _, line := range sorted(m.copyrights) {
			fmt.Fprintf(&b, "  %s\n", line)
		}
		for _, file := range sorted(m.files) {
			n, err := t.add(file)
			if err != nil {
				return "", nil, err
			}
			rel, err := filepath.Rel(m.dir, file)
			if err != nil {
				return "", nil, err
			}
			fmt.Fprintf(&b, "  Text %d: %s\n", n, filepath.ToSlash(rel))
		}
	}

	b.WriteString("\nPART 3. TEXTS\n")
	for i, s := range t.all {
		fmt.Fprintf(&b, "\n----------------------------------------------------------------------\nText %d\n"+
			"----------------------------------------------------------------------\n\n%s\n", i+1, s)
	}
	return b.String(), mods, nil
}

func sorted[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
