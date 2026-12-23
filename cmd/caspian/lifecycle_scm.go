// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package main

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// serviceStop is the handshake between a role and the Windows Service Control
// Manager handler. It is here, without a build tag, so that it can be tested
// without a service manager.
type serviceStop struct {
	cancel   context.CancelFunc
	asked    atomic.Bool   // the service manager asked for the stop
	done     chan struct{} // the role has finished after such a request
	returned chan struct{} // the dispatcher has returned
	once     sync.Once
}

func newServiceStop(cancel context.CancelFunc) *serviceStop {
	return &serviceStop{cancel: cancel, done: make(chan struct{}), returned: make(chan struct{})}
}

// request is what the handler calls for a stop or a shutdown.
func (s *serviceStop) request() {
	s.asked.Store(true)
	s.cancel()
}

// finish is called once the role has returned.
//
// After a requested stop it lets the handler report Stopped and waits, at most
// limit, for the dispatcher to return: a process that ends first is recorded as
// "terminated unexpectedly" and the recovery actions start it again.
//
// A role that ended by itself has failed, so done stays open and nothing
// reports Stopped. That keeps the recovery actions, which run only for a
// service that ended without reporting it.
func (s *serviceStop) finish(limit time.Duration) {
	s.once.Do(func() {
		s.cancel()
		if !s.asked.Load() {
			return
		}
		close(s.done)
		select {
		case <-s.returned:
		case <-time.After(limit):
		}
	})
}
