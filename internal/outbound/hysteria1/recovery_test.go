// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package hysteria1

import (
	"io"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRecoversFromADeadConnection silences the connection in use and dials once
// a second until something is carried again. It takes as long as the QUIC idle
// timeout, so it is skipped with -short.
func TestRecoversFromADeadConnection(t *testing.T) {
	if testing.Short() {
		t.Skip("waits for the idle timeout")
	}
	pki := newPKI(t)
	if os.Getenv("CASPIAN_HYSTERIA1_SERVER") != "" {
		startServer = officialServer
		defer func() { startServer = libraryServer }()
	}
	port, _ := startServer(t, pki, serverOptions{})
	cfg := config(port, pki)
	r := &redirect{}
	c, err := New(cfg, r.dial)
	require.NoError(t, err)
	defer c.Close()
	echo := tcpEcho(t)
	carries := func() bool {
		conn, err := c.DialContext(ctxFor(t, time.Second), "tcp", echo)
		if err != nil {
			return false
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(time.Second))
		if _, err := conn.Write([]byte("x")); err != nil {
			return false
		}
		_, err = io.ReadFull(conn, make([]byte, 1))
		return err == nil
	}
	require.True(t, carries())

	r.mute()
	silenced := time.Now()
	for !carries() {
		require.Less(t, time.Since(silenced), 60*time.Second, "never recovered")
		time.Sleep(time.Second)
	}
	calls, _ := r.counts()
	r.mu.Lock()
	redialled := r.last.Sub(silenced)
	r.mu.Unlock()
	t.Logf("new socket after %.1fs, carried again after %.1fs, %d sockets opened", redialled.Seconds(), time.Since(silenced).Seconds(), calls)
	assert.Less(t, time.Since(silenced), 35*time.Second)
}
