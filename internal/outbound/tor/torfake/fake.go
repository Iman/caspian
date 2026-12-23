// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

// Package torfake stands in for tor and lyrebird: a test binary copied under
// either name calls Main from its TestMain.
package torfake

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/proxy"
)

// Main runs as tor or a transport when the binary is named like one, and
// reports whether it did.
func Main() bool {
	switch strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe") {
	case "tor":
		Tor()
	case "lyrebird", "obfs4proxy":
		if len(os.Args) > 1 {
			fmt.Println(filepath.Base(os.Args[0]) + " 0.0.0-fake")
		}
	default:
		return false
	}
	return true
}

// Tor does what the package relies on: reads the torrc, reaches its bridge
// only through Socks5Proxy, reports bootstrap, and serves SOCKS. A client
// stream is one more bridge connection that names its destination first.
func Tor() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("Tor version 0.0.0-fake.")
		return
	}
	rc := map[string][]string{}
	for i, a := range os.Args {
		if a != "-f" {
			continue
		}
		b, err := os.ReadFile(os.Args[i+1])
		if err != nil {
			os.Exit(1)
		}
		for _, line := range strings.Split(string(b), "\n") {
			k, v, _ := strings.Cut(line, " ")
			rc[k] = append(rc[k], strings.Trim(v, `"`))
		}
	}
	one := func(k string) string {
		if len(rc[k]) == 0 {
			return ""
		}
		return rc[k][0]
	}
	data := one("DataDirectory")
	mode, _ := os.ReadFile(filepath.Join(data, "fake-mode"))
	_ = os.WriteFile(filepath.Join(data, "fake-pid"), []byte(strconv.Itoa(os.Getpid())), 0o600)
	// A plugin child, as tor has, so that Close can be checked to end it.
	if plugin := strings.Fields(one("ClientTransportPlugin")); len(plugin) == 3 {
		if _, err := os.Stat(plugin[2]); err != nil {
			fmt.Println("[warn] no such plugin")
			os.Exit(1)
		}
	}
	if string(mode) == "exit" {
		os.Exit(1)
	}
	auth := &proxy.Auth{User: one("Socks5ProxyUsername"), Password: one("Socks5ProxyPassword")}
	up, err := proxy.SOCKS5("tcp", one("Socks5Proxy"), auth, proxy.Direct)
	if err != nil {
		os.Exit(1)
	}
	fields := strings.Fields(one("Bridge"))
	bridge := fields[0]
	if !strings.Contains(bridge, ":") {
		bridge = fields[1]
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		os.Exit(1)
	}
	fmt.Printf("Dec 23 00:00:00.000 [notice] Opened Socks listener connection (ready) on %s\n", l.Addr())
	fmt.Println("Dec 23 00:00:00.000 [notice] Bootstrapped 5% (conn): Connecting to a relay")
	through := func(dest string) (net.Conn, error) {
		c, err := up.Dial("tcp", bridge)
		if err != nil {
			return nil, err
		}
		_ = c.SetDeadline(time.Now().Add(20 * time.Second))
		fmt.Fprintf(c, "%s\n", dest)
		ok := make([]byte, 3)
		if _, err := io.ReadFull(c, ok); err != nil || string(ok) != "OK\n" {
			c.Close()
			return nil, fmt.Errorf("bridge")
		}
		_ = c.SetDeadline(time.Time{})
		return c, nil
	}
	if c, err := through("bootstrap"); err == nil {
		c.Close()
		fmt.Println("Dec 23 00:00:00.000 [notice] Bootstrapped 100% (done): Done")
	}
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go fakeSocks(c, through)
	}
}

func fakeSocks(c net.Conn, through func(string) (net.Conn, error)) {
	defer c.Close()
	r := bufio.NewReader(c)
	read := func(n int) []byte {
		b := make([]byte, n)
		if _, err := io.ReadFull(r, b); err != nil {
			return nil
		}
		return b
	}
	h := read(2)
	if h == nil || read(int(h[1])) == nil {
		return
	}
	_, _ = c.Write([]byte{5, 0})
	req := read(4)
	if req == nil {
		return
	}
	var host []byte
	switch req[3] {
	case 1: // IPv4
		if ip := read(4); ip != nil {
			host = []byte(net.IP(ip).String())
		}
	case 3: // a name
		if n := read(1); n != nil {
			host = read(int(n[0]))
		}
	}
	port := read(2)
	if host == nil || port == nil {
		return
	}
	up, err := through(net.JoinHostPort(string(host), strconv.Itoa(int(binary.BigEndian.Uint16(port)))))
	if err != nil {
		_, _ = c.Write([]byte{5, 1, 0, 1, 0, 0, 0, 0, 0, 0})
		return
	}
	defer up.Close()
	_, _ = c.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
	go func() { _, _ = io.Copy(up, r); up.Close() }()
	_, _ = io.Copy(c, up)
}
