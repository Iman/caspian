// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package engine_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/proxy"

	"caspianbyoc.org/caspian/internal/engine"
	"caspianbyoc.org/caspian/internal/link"
	"caspianbyoc.org/caspian/internal/xcfg"
)

// The rule under test: the engine writes, creates and reads no file that a
// config names.

const localID = "11111111-2222-4333-8444-555555555555"

var localKey = base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))

func loopbackPort(t *testing.T) (net.Listener, int) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l, l.Addr().(*net.TCPAddr).Port
}

// silentServer accepts connections and holds them until the test ends.
func silentServer(t *testing.T) (string, chan struct{}) {
	l, port := loopbackPort(t)
	seen := make(chan struct{}, 16)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			t.Cleanup(func() { _ = c.Close() })
			select {
			case seen <- struct{}{}:
			default:
			}
		}
	}()
	return strconv.Itoa(port), seen
}

// pastedConfigs are full configs that each name one path to create.
func pastedConfigs(port, path string) map[string]string {
	p, _ := json.Marshal(path)
	q := string(p)
	outbound := func(settings, stream, rest string) string {
		return `{"outbounds":[{"tag":"proxy","protocol":"vless","settings":{"address":"127.0.0.1","port":` + port +
			`,"id":"` + localID + `",` + settings + `},"streamSettings":` + stream + rest + `}]}`
	}
	plain := `"encryption":"none"`
	tls := `"security":"tls","tlsSettings":{"serverName":"example.invalid","masterKeyLog":` + q + `}`
	reality := `"security":"reality","realitySettings":{"serverName":"example.invalid","fingerprint":"chrome","publicKey":"` +
		localKey + `","masterKeyLog":` + q + `}`
	down := func(extra string) string {
		return `{"network":"xhttp","security":"tls","tlsSettings":{"serverName":"example.invalid"},"xhttpSettings":{"path":"/",` +
			`"mode":"packet-up","extra":{"downloadSettings":{"address":"127.0.0.1","port":` + port + `,` + extra + `}}}}`
	}
	return map[string]string{
		"tls":             outbound(plain, `{"network":"tcp",`+tls+`}`, ""),
		"reality":         outbound(plain, `{"network":"tcp",`+reality+`}`, ""),
		"xhttp":           outbound(plain, `{"network":"xhttp",`+tls+`}`, ""),
		"download":        outbound(plain, down(`"network":"xhttp",`+tls+`,"xhttpSettings":{"path":"/"}`), ""),
		"download long s": outbound(plain, strings.Replace(down(`"network":"xhttp",`+tls+`,"xhttpSettings":{"path":"/"}`), "masterKeyLog", "maſterKeyLog", 1), ""),
		"xdrive local": outbound(`"encryption":"mlkem768x25519plus.native.0rtt.`+localKey+`"`,
			`{"network":"xdrive","xdriveSettings":{"service":"local","remoteFolder":`+q+`}}`, `,"mux":{"enabled":true}`),
	}
}

// startAndUse starts the document and sends one connection through it.
func startAndUse(t *testing.T, doc []byte, socks int, seen chan struct{}, path string) {
	t.Helper()
	e := engine.New()
	if err := e.Start(context.Background(), doc); err != nil {
		t.Logf("engine refused the document: %v", err)
		return
	}
	defer func() { _ = e.Stop() }()
	d, err := proxy.SOCKS5("tcp", "127.0.0.1:"+strconv.Itoa(socks), nil, &net.Dialer{Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	c, err := d.Dial("tcp", "192.0.2.99:80")
	if err == nil {
		defer c.Close()
		_, _ = c.Write([]byte("GET / HTTP/1.1\r\nHost: example.invalid\r\n\r\n"))
	}
	select {
	case <-seen:
	case <-time.After(3 * time.Second):
	}
	for range 20 {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func noFile(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err == nil {
		t.Errorf("the engine created the file the config names")
	}
}

func localSocks(t *testing.T) int {
	l, port := loopbackPort(t)
	_ = l.Close()
	return port
}

// TestPastedConfigCreatesNoFile runs the whole path a paste takes.
func TestPastedConfigCreatesNoFile(t *testing.T) {
	port, seen := silentServer(t)
	for name := range pastedConfigs(port, "") {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "made")
			l, err := link.Parse(pastedConfigs(port, path)[name])
			if err != nil {
				return // refused at the paste
			}
			o := xcfg.Defaults()
			o.Link, o.TUN.Disabled = l, true
			socks := localSocks(t)
			o.SOCKS.Listen, o.SOCKS.Port = "127.0.0.1", uint16(socks)
			doc, err := xcfg.Build(o)
			if err != nil {
				return
			}
			startAndUse(t, doc, socks, seen, path)
			noFile(t, path)
		})
	}
}

// TestEngineCreatesNoFile gives the engine the same settings without
// internal/link in front of it.
func TestEngineCreatesNoFile(t *testing.T) {
	port, seen := silentServer(t)
	for name := range pastedConfigs(port, "") {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "made")
			socks := localSocks(t)
			doc := strings.Replace(pastedConfigs(port, path)[name], `{"outbounds":`,
				`{"inbounds":[{"tag":"in","protocol":"socks","listen":"127.0.0.1","port":`+strconv.Itoa(socks)+
					`,"settings":{"auth":"noauth"}}],"outbounds":`, 1)
			startAndUse(t, []byte(doc), socks, seen, path)
			noFile(t, path)
			if err := engine.Validate([]byte(doc)); err == nil {
				t.Errorf("Validate accepted a document that names a file")
			}
		})
	}
}

// The masks of a stream carry TLS settings of their own.
func TestValidateRefusesAKeyLogInsideAMask(t *testing.T) {
	doc := []byte(`{"outbounds":[{"tag":"proxy","protocol":"vless","settings":{"address":"192.0.2.10","port":443,"id":"` +
		localID + `","encryption":"none"},"streamSettings":{"network":"hysteria","security":"tls","hysteriaSettings":{"version":2},` +
		`"finalmask":{"udp":[{"type":"realm","settings":{"url":"realm://token@192.0.2.12/id","stunServers":["192.0.2.13:3478"],` +
		`"tlsConfig":{"masterKeyLog":"/nonexistent/a"}}}]}}}]}`)
	err := engine.Validate(doc)
	if err == nil || !strings.Contains(err.Error(), "must not name a file") {
		t.Errorf("err = %v", err)
	}
}

// Certificate paths are read when the document is loaded, so they are given
// files that exist.
func TestValidateRefusesCertificatePaths(t *testing.T) {
	file := filepath.Join(t.TempDir(), "pem")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	p, _ := json.Marshal(file)
	q := string(p)
	doc := func(tls string) []byte {
		return []byte(`{"outbounds":[{"tag":"proxy","protocol":"vless","settings":{"address":"192.0.2.10","port":443,"id":"` +
			localID + `","encryption":"none"},"streamSettings":{"security":"tls","tlsSettings":` + tls + `}}]}`)
	}
	for name, tls := range map[string]string{
		"certificate": `{"certificates":[{"usage":"verify","certificateFile":` + q + `}]}`,
		"key":         `{"certificates":[{"certificate":["x"],"keyFile":` + q + `}]}`,
	} {
		if engine.Validate(doc(tls)) == nil {
			t.Errorf("%s path: accepted", name)
		}
	}
	for name, tls := range map[string]string{
		"inline certificate": `{"certificates":[{"usage":"verify","certificate":["x"]}]}`,
		"no key log":         `{"masterKeyLog":"none"}`,
	} {
		if err := engine.Validate(doc(tls)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
