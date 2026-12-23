// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

//go:build windows

package main

import (
	"context"
	"os"
	"os/signal"
	"time"

	"golang.org/x/sys/windows/svc"
)

// serviceContext returns the context a role runs under.
//
// A Windows service receives no signal from the Service Control Manager. It
// receives SERVICE_CONTROL_STOP and SHUTDOWN through a handler registered with
// svc.Run, so when this process was started by the SCM the handler cancels
// the context and the role's own shutdown code runs unchanged. Started from a
// console it behaves as on unix: Ctrl-C cancels.
func serviceContext(role string) (context.Context, context.CancelFunc) {
	isService, err := svc.IsWindowsService()
	if err != nil || !isService {
		return signal.NotifyContext(context.Background(), os.Interrupt)
	}
	ctx, cancel := context.WithCancel(context.Background())
	stop := newServiceStop(cancel)
	go func() {
		// svc.Run returns after the handler's Execute has returned and Stopped
		// has been reported, or at once if it could not reach the dispatcher.
		_ = svc.Run(role, &scmHandler{stop})
		close(stop.returned)
	}()
	return ctx, func() { stop.finish(stoppedReportLimit) }
}

// stoppedReportLimit bounds the wait for Stopped to reach the service manager.
const stoppedReportLimit = 10 * time.Second

type scmHandler struct{ stop *serviceStop }

func (h *scmHandler) Execute(_ []string, r <-chan svc.ChangeRequest, s chan<- svc.Status) (bool, uint32) {
	const accepted = svc.AcceptStop | svc.AcceptShutdown
	s <- svc.Status{State: svc.Running, Accepts: accepted}
	for c := range r {
		switch c.Cmd {
		case svc.Interrogate:
			s <- c.CurrentStatus
		case svc.Stop, svc.Shutdown:
			s <- svc.Status{State: svc.StopPending}
			h.stop.request()
			<-h.stop.done
			// svc.Run reports Stopped when this returns.
			return false, 0
		}
	}
	return false, 0
}
