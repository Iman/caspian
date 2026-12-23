// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package hysteria1

import (
	"context"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"encoding/json"
	"path/filepath"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const quietEnv = "CASPIAN_QUIET_CHILD"

// TestWritesNothing runs the client alone in a child process, with the server
// and the destinations here, so that whatever reaches file descriptors 1 and 2
// comes from the client side.
func TestWritesNothing(t *testing.T) {
	if os.Getenv(quietEnv) != "" {
		quietChild(t, strings.Split(os.Getenv(quietEnv), " "))
		os.Exit(0) // before the test framework prints its own result
	}
	pki := newPKI(t)
	caFile := filepath.Join(t.TempDir(), "pki.json")
	data, err := json.Marshal([][]byte{pki.caPEM, pki.certPEM})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(caFile, data, 0o600))
	port, _ := startServer(t, pki, serverOptions{})
	obfs, _ := startServer(t, pki, serverOptions{obfs: testObfs})
	args := []string{caFile, strconv.Itoa(port), strconv.Itoa(obfs)}
	silent, err := net.ListenPacket("udp4", "127.0.0.1:0")
	require.NoError(t, err)
	defer silent.Close()
	silentTCP, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	defer silentTCP.Close()
	args = append(args, tcpEcho(t), udpEcho(t).String(),
		strconv.Itoa(silent.LocalAddr().(*net.UDPAddr).Port), strconv.Itoa(silentTCP.Addr().(*net.TCPAddr).Port))

	cmd := exec.Command(os.Args[0], "-test.run=^TestWritesNothing$")
	cmd.Env = append(os.Environ(), quietEnv+"="+strings.Join(args, " "))
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", out)
	assert.Empty(t, string(out))
}

// attempt connects, carries what it can and closes. Failure is expected for
// some of the configurations, so only the output matters.
func attempt(t *testing.T, cfg Config, tcp string, udp *net.UDPAddr) (carried bool) {
	t.Helper()
	c, err := New(cfg, (&redirect{}).dial)
	require.NoError(t, err)
	defer c.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	buf := make([]byte, 64)
	if conn, err := c.DialContext(ctx, "tcp", tcp); err == nil {
		_ = conn.SetDeadline(time.Now().Add(time.Second))
		_, _ = conn.Write([]byte("x"))
		_, err = conn.Read(buf)
		carried = err == nil
		_ = conn.Close()
	}
	if pc, err := c.ListenPacket(ctx, "192.0.2.1:53"); err == nil {
		_ = pc.SetDeadline(time.Now().Add(time.Second))
		_, _ = pc.WriteTo([]byte("x"), udp)
		_, _, _ = pc.ReadFrom(buf)
		_ = pc.Close()
	}
	return carried
}

func quietChild(t *testing.T, args []string) {
	n := len(args)
	tcp := args[n-4]
	udp, err := net.ResolveUDPAddr("udp", args[n-3])
	require.NoError(t, err)
	silentUDP, _ := strconv.Atoi(args[n-2])
	silentTCP, _ := strconv.Atoi(args[n-1])
	_ = silentTCP
	var pems [][]byte
	data, err := os.ReadFile(args[0])
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &pems))
	pki := testPKI{caPEM: pems[0], certPEM: pems[1]}
	port, _ := strconv.Atoi(args[1])
	obfs, _ := strconv.Atoi(args[2])
	require.True(t, attempt(t, config(port, pki), tcp, udp))
	good := config(obfs, pki)
	good.Obfs = testObfs
	require.True(t, attempt(t, good, tcp, udp))
	wrong := config(port, pki)
	wrong.Auth = "wrong-value"
	require.False(t, attempt(t, wrong, tcp, udp))
	require.False(t, attempt(t, config(silentUDP, pki), tcp, udp))
	require.False(t, attempt(t, config(1, pki), tcp, udp))
}
