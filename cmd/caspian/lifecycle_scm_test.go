// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package main

import (
	"testing"
	"time"
)

// fakeDispatcher plays svc.Run: it reports Stopped a moment after the role
// finishes, and only then returns.
func fakeDispatcher(s *serviceStop, reported *bool) {
	go func() {
		<-s.done
		time.Sleep(50 * time.Millisecond)
		*reported = true
		close(s.returned)
	}()
}

func TestServiceStopWaitsUntilStoppedIsReported(t *testing.T) {
	s := newServiceStop(func() {})
	reported := false
	fakeDispatcher(s, &reported)
	s.request()
	s.finish(10 * time.Second)
	select {
	case <-s.returned:
	default:
		t.Fatal("the process would exit before Stopped was reported")
	}
	if !reported {
		t.Fatal("Stopped was not reported")
	}
	s.finish(10 * time.Second) // twice is safe
}

// A role that fails by itself must not report Stopped: Windows restarts only a
// service that ended without it.
func TestServiceStopLeavesRecoveryToAFailedRole(t *testing.T) {
	cancelled := false
	s := newServiceStop(func() { cancelled = true })
	s.finish(10 * time.Second)
	s.finish(10 * time.Second)
	select {
	case <-s.done:
		t.Fatal("Stopped would be reported, and Windows would not restart the service")
	default:
	}
	if !cancelled {
		t.Fatal("the role context was left open")
	}
}

func TestServiceStopIsBoundedWhenTheDispatcherNeverReturns(t *testing.T) {
	s := newServiceStop(func() {})
	s.request()
	start := time.Now()
	s.finish(20 * time.Millisecond)
	if d := time.Since(start); d < 20*time.Millisecond || d > 5*time.Second {
		t.Fatalf("waited %v", d)
	}
}
