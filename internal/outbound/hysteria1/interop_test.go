// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package hysteria1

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

// TestAgainstHysteriaServer runs the scenarios against the official Hysteria 1
// server built from its public v1.3.5 source. It is skipped unless
// CASPIAN_HYSTERIA1_SERVER names that binary.
func TestAgainstHysteriaServer(t *testing.T) {
	binary := os.Getenv("CASPIAN_HYSTERIA1_SERVER")
	if binary == "" {
		t.Skip("CASPIAN_HYSTERIA1_SERVER is not set")
	}
	startServer = officialServer
	defer func() { startServer = libraryServer }()

	for name, scenario := range map[string]func(*testing.T){
		"carries TCP and UDP":              TestCarriesTCPAndUDPThroughDialFunc,
		"fragmented datagram":              TestLargeDatagramIsFragmented,
		"server speaks first and refusal":  TestServerSpeaksFirstAndRefusedDestination,
		"wrong credential and certificate": TestWrongCredentialAndCertificateCarryNothing,
		"insecure and ALPN":                TestInsecureAndALPN,
		"UDP disabled":                     TestUDPDisabledByServer,
		"port hopping":                     TestPortHopping,
		"close and start again":            TestCloseLeavesNothingAndStartsAgain,
	} {
		t.Run(name, scenario)
	}
}

func officialServer(t *testing.T, pki testPKI, o serverOptions) (int, func()) {
	t.Helper()
	binary := os.Getenv("CASPIAN_HYSTERIA1_SERVER")
	dir := t.TempDir()
	probe, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	port := probe.LocalAddr().(*net.UDPAddr).Port
	require.NoError(t, probe.Close())
	config, err := json.Marshal(map[string]any{
		"listen":      "127.0.0.1:" + strconv.Itoa(port),
		"cert":        filepath.Join(dir, "cert.pem"),
		"key":         filepath.Join(dir, "key.pem"),
		"up_mbps":     100,
		"down_mbps":   100,
		"obfs":        o.obfs,
		"alpn":        o.alpn,
		"disable_udp": o.udpDisabled,
		// Without this the server's UDP sockets are wildcard, and can be given a
		// port that another process holds on 127.0.0.1, which takes the replies.
		"bind_outbound": map[string]any{"address": "127.0.0.1"},
		"auth":          map[string]any{"mode": "passwords", "config": []string{testAuth}},
	})
	require.NoError(t, err)
	for name, data := range map[string][]byte{"server.json": config, "cert.pem": pki.certPEM, "key.pem": pki.keyPEM} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), data, 0o600))
	}
	cmd := exec.Command(binary, "server", "--no-check", "-c", filepath.Join(dir, "server.json"))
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
	return port, stop
}
