// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package dnstunnel

import (
	"context"
	"net"
	"os"
	"os/exec"
	"regexp"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var coverageLine = regexp.MustCompile(`(?m)^coverage: .*\n`)

// The DNS library logs through logrus, which writes to a file handle taken at
// start-up, so only a second process can show what reaches stdout and stderr.
func TestLibrariesLogNothing(t *testing.T) {
	if os.Getenv("CASPIAN_LOG_CHILD") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestLibrariesLogNothing$")
		cmd.Env = append(os.Environ(), "CASPIAN_LOG_CHILD=1")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)
		// Under -cover the test binary adds one line of its own.
		assert.Equal(t, "PASS\n", coverageLine.ReplaceAllString(string(out), ""))
		return
	}
	// A resolver that answers with a message the library cannot parse, which
	// it reports in its log.
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	defer pc.Close()
	var answered atomic.Int32
	go func() {
		buf := make([]byte, 4096)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil || n < 12 {
				return
			}
			_, _ = pc.WriteTo([]byte{buf[0], buf[1], 0x81, 0x80, 0, 9, 0, 0, 0, 0, 0, 0}, from)
			answered.Add(1)
		}
	}()
	cfg := goodConfig()
	cfg.ConnectTimeout = 2 * time.Second
	c, err := New(cfg, (&mapDial{to: pc.LocalAddr().String()}).dial)
	require.NoError(t, err)
	_, err = c.DialContext(context.Background(), "tcp", "echo.invalid:7")
	require.Error(t, err)
	require.NoError(t, c.Close())
	require.Positive(t, answered.Load())
}
