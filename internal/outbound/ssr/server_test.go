// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package ssr

import (
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The full matrix runs against the public Python server (shadowsocksrr,
// Apache-2.0), which is not vendored. Point CASPIAN_SSR_SERVER_DIR at a
// checkout. CASPIAN_SSR_PYTHON, CASPIAN_SSR_LIBCRYPTO and
// CASPIAN_SSR_LIBSODIUM override the interpreter and the two C libraries.
//
// launcher makes that 2022 code run on a current interpreter.
const launcher = `
import collections, collections.abc, ctypes.util, os, runpy, sys
for name in ('MutableMapping', 'Mapping', 'Callable', 'Iterable'):
    setattr(collections, name, getattr(collections.abc, name))
found = ctypes.util.find_library
def find(name):
    env = {'crypto': 'CASPIAN_SSR_LIBCRYPTO', 'sodium': 'CASPIAN_SSR_LIBSODIUM'}.get(name)
    return os.environ.get(env or '', '') or found(name)
ctypes.util.find_library = find
root = sys.argv[1]
sys.path[:0] = [root, os.path.join(root, 'shadowsocks')]
sys.argv = [os.path.join(root, 'shadowsocks', 'server.py')] + sys.argv[2:]
runpy.run_path(sys.argv[0], run_name='__main__')
`

// freeAddr finds a port free for both TCP and UDP: the server binds both, and
// only logs it when the second fails.
func freeAddr(t *testing.T) string {
	t.Helper()
	for range 50 {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		pc, err := net.ListenPacket("udp", l.Addr().String())
		l.Close()
		if err == nil {
			pc.Close()
			return l.Addr().String()
		}
	}
	t.Fatal("no port free for TCP and UDP")
	return ""
}

func startPythonServer(t *testing.T, method, protocol, obfs, protocolParam string) string {
	t.Helper()
	root := os.Getenv("CASPIAN_SSR_SERVER_DIR")
	python := os.Getenv("CASPIAN_SSR_PYTHON")
	if python == "" {
		python = "python3"
	}
	addr := freeAddr(t)
	_, port, err := net.SplitHostPort(addr)
	require.NoError(t, err)
	n, err := strconv.Atoi(port)
	require.NoError(t, err)
	dir := t.TempDir()
	conf, err := json.Marshal(map[string]any{
		"server": "127.0.0.1", "server_port": n, "password": secret, "method": method,
		"protocol": protocol, "protocol_param": protocolParam, "obfs": obfs, "obfs_param": "",
		"timeout": 60, "udp_timeout": 60, "forbidden_ip": "", "redirect": "", "fast_open": false,
	})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "config.json"), conf, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "launcher.py"), []byte(launcher), 0o600))
	// auth_chain and rc4-md5 need RC4, which OpenSSL 3 keeps in its legacy
	// provider.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "openssl.cnf"), []byte("openssl_conf = init\n[init]\nproviders = providers\n[providers]\ndefault = active\nlegacy = active\n[active]\nactivate = 1\n"), 0o600))
	logFile, err := os.Create(filepath.Join(dir, "log"))
	require.NoError(t, err)
	cmd := exec.Command(python, "-I", "-B", filepath.Join(dir, "launcher.py"), root, "-c", filepath.Join(dir, "config.json"))
	cmd.Stdout, cmd.Stderr, cmd.Dir = logFile, logFile, dir
	cmd.Env = append(os.Environ(), "OPENSSL_CONF="+filepath.Join(dir, "openssl.cnf"))
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		logFile.Close()
		if t.Failed() {
			out, _ := os.ReadFile(logFile.Name())
			if len(out) > 3000 {
				out = out[len(out)-3000:]
			}
			t.Logf("server log:\n%s", out)
		}
	})
	require.Eventually(t, func() bool {
		c, err := net.Dial("tcp", addr)
		if err != nil {
			return false
		}
		c.Close()
		return true
	}, 5*time.Second, 50*time.Millisecond, "server did not listen")
	return addr
}

func TestPythonServer(t *testing.T) {
	if os.Getenv("CASPIAN_SSR_SERVER_DIR") == "" {
		t.Skip("set CASPIAN_SSR_SERVER_DIR to a shadowsocksr checkout")
	}
	e := startEchoes(t)
	type combo struct{ method, protocol, obfs, param string }
	var all []combo
	for _, p := range []string{"origin", "auth_sha1_v4", "auth_aes128_md5", "auth_aes128_sha1", "auth_chain_a", "auth_chain_b"} {
		for _, o := range []string{"plain", "http_simple", "http_post", "random_head", "tls1.2_ticket_auth"} {
			all = append(all, combo{"aes-128-cfb", p, o, ""})
		}
		if p != "origin" && p != "auth_sha1_v4" {
			all = append(all, combo{"aes-256-ctr", p, "plain", "1234:synthetic-user"})
		}
	}
	for _, m := range []string{"none", "rc4-md5", "aes-128-cfb", "aes-192-cfb", "aes-256-cfb", "aes-128-ctr", "aes-192-ctr", "aes-256-ctr", "chacha20", "chacha20-ietf", "xchacha20"} {
		all = append(all, combo{m, "auth_chain_a", "tls1.2_ticket_auth", ""})
		all = append(all, combo{m, "origin", "plain", ""})
	}
	all = append(all, combo{"aes-128-cfb", "auth_aes128_md5", "tls1.2_ticket_fastauth", ""})
	for _, k := range all {
		t.Run(k.method+"/"+k.protocol+"/"+k.obfs+"/"+k.param, func(t *testing.T) {
			serverObfs := k.obfs
			cfg := goodConfig()
			cfg.Method, cfg.Protocol, cfg.Obfs, cfg.ProtocolParam = k.method, k.protocol, k.obfs, k.param
			serverParam := ""
			if k.param != "" {
				serverParam = "64#" + k.param
			}
			d := &mapDial{to: startPythonServer(t, k.method, k.protocol, serverObfs, serverParam)}
			c := client(t, cfg, d)
			echoTCP(t, c, e.tcp, 100)
			echoTCP(t, c, e.tcp, 32*1024)
			echoUDP(t, c, e.udp)
		})
	}
	t.Run("wrong password", func(t *testing.T) {
		before := e.accepted.Load()
		cfg := goodConfig()
		cfg.Method, cfg.Protocol, cfg.Obfs, cfg.Password = "aes-128-cfb", "auth_aes128_sha1", "plain", "synthetic-wrong"
		c := client(t, cfg, &mapDial{to: startPythonServer(t, "aes-128-cfb", "auth_aes128_sha1", "plain", "")})
		conn, err := c.DialContext(t.Context(), "tcp", e.tcp)
		require.NoError(t, err)
		readFails(t, conn)
		require.Equal(t, before, e.accepted.Load())
	})
}
