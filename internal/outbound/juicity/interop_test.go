// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package juicity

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

// TestAgainstJuicityServer runs the scenarios against juicity-server built from
// its public source. It is skipped unless CASPIAN_JUICITY_SERVER names it.
func TestAgainstJuicityServer(t *testing.T) {
	binary := os.Getenv("CASPIAN_JUICITY_SERVER")
	if binary == "" {
		t.Skip("CASPIAN_JUICITY_SERVER is not set")
	}
	scenarios(t, func(t *testing.T, pki testPKI) server { return realServer(t, binary, pki) })
}

func realServer(t *testing.T, binary string, pki testPKI) server {
	t.Helper()
	dir := t.TempDir()
	probe, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	port := probe.LocalAddr().(*net.UDPAddr).Port
	require.NoError(t, probe.Close())
	config, err := json.Marshal(map[string]any{
		"listen":             "127.0.0.1:" + strconv.Itoa(port),
		"users":              map[string]string{testUUID: testPass},
		"certificate":        filepath.Join(dir, "cert.pem"),
		"private_key":        filepath.Join(dir, "key.pem"),
		"congestion_control": "bbr",
		"log_level":          "error",
	})
	require.NoError(t, err)
	for name, data := range map[string][]byte{"server.json": config, "cert.pem": pki.certPEM, "key.pem": pki.keyPEM} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), data, 0o600))
	}
	cmd := exec.Command(binary, "run", "-c", filepath.Join(dir, "server.json"))
	require.NoError(t, cmd.Start())
	done := false
	stop := func() {
		if !done {
			done = true
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}
	t.Cleanup(stop)
	time.Sleep(500 * time.Millisecond)
	return server{port: port, stop: stop}
}
