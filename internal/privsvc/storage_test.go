// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package privsvc

import (
	"context"
	"errors"
	"os"
	"testing"

	"caspianbyoc.org/caspian/internal/panel"
)

// A service whose own directory cannot be trusted reads nothing from it,
// changes nothing on the machine, and says why.
func TestAnUntrustedServiceDirectoryIsNeitherReadNorUsed(t *testing.T) {
	w := newWorld(t, func(w *world) {
		w.cfg.CheckStorage = func() error { return errors.New("another account can write to it") }
	})
	line := `{"seq":1,"phase":"begin","op":"route","do":{"path":"ip","args":["route","add","x"]},"undo":{"path":"ip","args":["route","del","x"]}}` + "\n"
	if err := os.WriteFile(w.cfg.JournalPath, []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	s := w.svc

	if _, err := s.ReplayJournal(context.Background()); panel.FaultOf(err) != panel.FaultUnsafeFolder {
		t.Errorf("replay: fault %q, err %v", panel.FaultOf(err), err)
	}
	if err := s.Start(context.Background(), startRequest(t)); panel.FaultOf(err) != panel.FaultUnsafeFolder {
		t.Errorf("start: fault %q, err %v", panel.FaultOf(err), err)
	}
	if b, err := os.ReadFile(w.cfg.JournalPath); err != nil || string(b) != line {
		t.Errorf("the journal was rewritten: %q %v", b, err)
	}
}
