// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package mieru

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	mlog "github.com/enfein/mieru/v3/pkg/log"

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
	var args []string
	for _, tr := range []string{"TCP", "UDP"} {
		port, _ := startServer(t, tr)
		args = append(args, strconv.Itoa(port))
	}
	silent, err := net.ListenPacket("udp4", "127.0.0.1:0")
	require.NoError(t, err)
	defer silent.Close()
	silentTCP, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	defer silentTCP.Close()
	args = append(args, tcpEcho(t), udpEcho(t).String(),
		strconv.Itoa(silent.LocalAddr().(*net.UDPAddr).Port), strconv.Itoa(silentTCP.Addr().(*net.TCPAddr).Port))

	cmd := exec.Command(os.Args[0], "-test.run=^TestWritesNothing$")
	// mieru v3.41.0 has data races of its own: its trace logging, which this
	// test turns on, and closing a UDP underlay while another call dials.
	// Under -race the reports go to files, so that the child's output is the
	// client's alone, and only a race wholly inside mieru is let through.
	races := filepath.Join(t.TempDir(), "race")
	cmd.Env = append(os.Environ(), quietEnv+"="+strings.Join(args, " "), "GORACE=log_path="+races+" exitcode=0")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", out)
	assert.Empty(t, string(out))
	reports, err := filepath.Glob(races + ".*")
	require.NoError(t, err)
	for _, name := range reports {
		raw, err := os.ReadFile(name)
		require.NoError(t, err)
		for _, report := range strings.Split(string(raw), "WARNING: DATA RACE")[1:] {
			assert.True(t, insideMieru(report), "a data race that reaches this code:\n%s", report)
		}
	}
}

// insideMieru reports whether both accesses of a race report are made by the
// library: each of the report's first two stacks reaches a mieru frame before
// any of this module's.
func insideMieru(report string) bool {
	stacks := strings.Split(strings.TrimSpace(report), "\n\n")
	if len(stacks) < 2 {
		return false
	}
	for _, stack := range stacks[:2] {
		library := strings.Index(stack, "github.com/enfein/mieru/")
		own := strings.Index(stack, "caspianbyoc.org/")
		if library < 0 || own >= 0 && own < library {
			return false
		}
	}
	return true
}

func TestOnlyARaceInsideMieruIsLetThrough(t *testing.T) {
	const theirs = "Write at 1:\n  github.com/enfein/mieru/v3/a()\n  caspianbyoc.org/caspian/b()"
	const ours = "Previous read at 1:\n  caspianbyoc.org/caspian/b()\n  github.com/enfein/mieru/v3/a()"
	assert.True(t, insideMieru(theirs+"\n\n"+theirs+"\n\nGoroutine 1"))
	assert.False(t, insideMieru(theirs+"\n\n"+ours))
	assert.False(t, insideMieru(ours+"\n\n"+theirs))
	assert.False(t, insideMieru(theirs))
}

// attempt connects, carries what it can and closes. Failure is expected for
// some of the configurations, so only the output matters.
func attempt(t *testing.T, cfg Config, tcp string, udp *net.UDPAddr) (carried bool) {
	t.Helper()
	c, err := New(cfg, (&redirect{}).dial)
	require.NoError(t, err)
	defer c.Close()
	// The library's own silencing is one formatter, which other users of the
	// library can replace. Ours must not depend on it.
	mlog.SetFormatter(&mlog.CliFormatter{})
	mlog.SetLevel("TRACE")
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
	if pc, err := c.ListenPacket(ctx); err == nil {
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
	for i, tr := range []string{"TCP", "UDP"} {
		port, _ := strconv.Atoi(args[i])
		require.True(t, attempt(t, config(port, tr), tcp, udp))
		wrong := config(port, tr)
		wrong.Password = "not-the-password"
		require.False(t, attempt(t, wrong, tcp, udp))
		silent := silentUDP
		if tr == "TCP" {
			silent = silentTCP
		}
		require.False(t, attempt(t, config(silent, tr), tcp, udp))
		require.False(t, attempt(t, config(1, tr), tcp, udp)) // nothing listens
	}
}
