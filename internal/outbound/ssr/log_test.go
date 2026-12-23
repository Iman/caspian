// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package ssr

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"testing"
	"time"

	mihomolog "github.com/metacubex/mihomo/log"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var coverageLine = regexp.MustCompile(`(?m)^coverage: .*\n`)

// The libraries log through logrus, which writes to a file handle taken at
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
	cfg := goodConfig()
	cfg.Obfs, cfg.ConnectTimeout = "tls1.2_ticket_auth", time.Second
	c, err := New(cfg, (&mapDial{to: silentServer(t)}).dial)
	require.NoError(t, err)
	_, err = c.DialContext(context.Background(), "tcp", "192.0.2.1:80")
	require.Error(t, err)
	require.NoError(t, c.Close())
	// No failure path in this version of the SSR layers logs once the config
	// is valid, so say something the two ways they do.
	mihomolog.Warnln("synthetic line from the library")
	logrus.Error("synthetic line from the library")
	time.Sleep(100 * time.Millisecond)
}
