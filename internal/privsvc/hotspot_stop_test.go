// SPDX-License-Identifier: AGPL-3.0-or-later

package privsvc

import (
	"context"
	"errors"
	"net/netip"
	"slices"
	"testing"
	"time"

	"caspianbyoc.org/caspian/internal/hotspot"
	"caspianbyoc.org/caspian/internal/netcfg"
)

// scriptedAP is an access point whose Stop can fail or hang. It records how
// many commands the machine had run at each Stop, so their order can be read.
type scriptedAP struct {
	stopErr     error
	hang        bool
	machine     *netcfg.RecordingRunner
	stopsBefore []int
}

func (a *scriptedAP) Start(context.Context, hotspot.Plan) (hotspot.Status, error) {
	return hotspot.Status{Running: true}, nil
}

func (a *scriptedAP) Stop(ctx context.Context) error {
	a.stopsBefore = append(a.stopsBefore, len(a.machine.Commands()))
	if a.hang {
		<-ctx.Done()
		return ctx.Err()
	}
	return a.stopErr
}

func (a *scriptedAP) Status(context.Context, string) (hotspot.Status, error) {
	return hotspot.Status{}, nil
}

var errHotspotBusy = errors.New("hotspot: mobile hotspot: stopping: StopTetheringAsync: Unknown")

// windowsStarted is a service with a whole Windows start applied to a recorded
// machine.
func windowsStarted(t *testing.T) (*world, *scriptedAP, *netcfg.Applier) {
	t.Helper()
	r := &netcfg.RecordingRunner{Platform: netcfg.PlatformWindows, Responses: map[string]netcfg.Result{}}
	r.Responses["iphlpapi adapters"] = netcfg.Result{Stdout: `{"adapters":[
 {"alias":"Ethernet","index":5,"type":"ethernet","up":true,"prefixes":["198.51.100.23/24"],"forwarding":false},
 {"alias":"Wi-Fi","index":7,"type":"wifi","up":true,"prefixes":[],"forwarding":false}
],"defaults":[{"alias":"Ethernet","gateway":"198.51.100.1","metric":25,"family":4,"up":true}]}`}
	ap := &scriptedAP{machine: r}
	be := netcfg.BackendFor(netcfg.PlatformWindows)
	w := newWorld(t, func(w *world) {
		w.cfg.Runner = r
		w.cfg.AccessPoint = ap
		w.cfg.Backend = be
	})

	facts, err := be.Detect(context.Background(), r, nil)
	if err != nil {
		t.Fatal(err)
	}
	o := netcfg.DefaultOptions()
	o.Platform = netcfg.PlatformWindows
	o.HotspotSubnet = netcfg.WindowsHotspotSubnet
	plan, err := netcfg.PlanNetwork(facts, []netip.Addr{netip.MustParseAddr("203.0.113.10")}, o)
	if err != nil {
		t.Fatal(err)
	}
	applier, err := netcfg.NewApplier(r, w.cfg.JournalPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = applier.Close() })
	steps := append(plan.PreEngineSteps(facts.Sysctl), plan.PostEngineSteps(facts.Sysctl)...)
	if _, err := applier.Apply(context.Background(), steps); err != nil {
		t.Fatal(err)
	}
	return w, ap, applier
}

func (a *scriptedAP) ran(line string) bool { return slices.Contains(a.machine.Lines(), line) }

func journalEmpty(t *testing.T, w *world) bool {
	t.Helper()
	left, err := netcfg.LoadJournal(w.cfg.JournalPath)
	if err != nil {
		t.Fatal(err)
	}
	return len(left) == 0
}

func TestWindowsStopTurnsTheHotspotOffBeforeTheFiltersGo(t *testing.T) {
	w, ap, applier := windowsStarted(t)
	w.svc.setApplier(applier)
	if err := w.svc.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	flush := slices.Index(ap.machine.Lines(), "wfp flush")
	if flush < 0 || len(ap.stopsBefore) == 0 || ap.stopsBefore[0] > flush || !journalEmpty(t, w) {
		t.Errorf("stops at %v, flush at %d", ap.stopsBefore, flush)
	}
}

func TestWindowsStopKeepsTheFiltersWhileTheHotspotIsOn(t *testing.T) {
	w, ap, applier := windowsStarted(t)
	ap.stopErr = errHotspotBusy
	w.svc.setApplier(applier)
	if err := w.svc.Stop(context.Background()); err == nil {
		t.Fatal("a stop that left the hotspot on reported success")
	}
	if ap.ran("wfp flush") {
		t.Error("the forwarding filters were removed while the hotspot was on")
	}
	if !ap.ran("wfp dns-clear") {
		t.Error("the DNS filters were left on this computer")
	}
}

// Off again, or the next start or service start, retries what was kept.
func TestWindowsKeptFiltersAreRemovedByALaterAttempt(t *testing.T) {
	for name, again := range map[string]func(*Service) error{
		"off again": func(s *Service) error { return s.Stop(context.Background()) },
		"replay": func(s *Service) error {
			_, err := s.ReplayJournal(context.Background())
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			w, ap, applier := windowsStarted(t)
			ap.stopErr = errHotspotBusy
			w.svc.setApplier(applier)
			_ = w.svc.Stop(context.Background())
			ap.stopErr = nil
			if err := again(w.svc); err != nil {
				t.Fatal(err)
			}
			if !ap.ran("wfp flush") || !journalEmpty(t, w) {
				t.Errorf("the kept filters were not removed: %v", ap.machine.Lines())
			}
		})
	}
}

func TestWindowsReplayTurnsTheHotspotOffBeforeTheFiltersGo(t *testing.T) {
	w, ap, applier := windowsStarted(t)
	_ = applier.Close()
	if _, err := w.svc.ReplayJournal(context.Background()); err != nil {
		t.Fatal(err)
	}
	flush := slices.Index(ap.machine.Lines(), "wfp flush")
	if flush < 0 {
		t.Fatal("the filters were never removed")
	}
	if len(ap.stopsBefore) == 0 || ap.stopsBefore[0] > flush {
		t.Error("the filters were removed without first turning the hotspot off")
	}
}

func TestWindowsReplayKeepsTheFiltersWhileTheHotspotIsOn(t *testing.T) {
	w, ap, applier := windowsStarted(t)
	ap.stopErr = errHotspotBusy
	_ = applier.Close()
	if _, err := w.svc.ReplayJournal(context.Background()); err != nil {
		t.Fatal(err)
	}
	if ap.ran("wfp flush") || !ap.ran("wfp dns-clear") {
		t.Errorf("want the DNS filters off and the forwarding filters kept: %v", ap.machine.Lines())
	}
}

func TestWindowsReplayDoesNotWaitForAHungHotspotHelper(t *testing.T) {
	old := hotspotStopLimit
	hotspotStopLimit = 20 * time.Millisecond
	t.Cleanup(func() { hotspotStopLimit = old })

	w, ap, applier := windowsStarted(t)
	ap.hang = true
	_ = applier.Close()
	// The caller's own deadline is far longer than the limit under test.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	began := time.Now()
	if _, err := w.svc.ReplayJournal(ctx); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(began); took > 2*time.Second {
		t.Errorf("the replay waited %s for the helper", took)
	}
	if ap.ran("wfp flush") || !ap.ran("wfp dns-clear") {
		t.Errorf("on a timeout the forwarding filters stay: %v", ap.machine.Lines())
	}
}

// Linux and macOS remove their ruleset as before, whatever the hotspot does.
func TestOtherPlatformsDoNotTieTheRulesetToTheHotspot(t *testing.T) {
	for _, pl := range []netcfg.Platform{netcfg.PlatformLinux, netcfg.PlatformDarwin} {
		ap := &scriptedAP{stopErr: errHotspotBusy, machine: netcfg.NewRecordingRunner()}
		ap.machine.Platform = pl
		w := newWorld(t, func(w *world) {
			w.cfg.Runner = ap.machine
			w.cfg.AccessPoint = ap
			w.cfg.Backend = netcfg.BackendFor(pl)
		})
		step := netcfg.Step{Op: netcfg.OpNft,
			Do:   netcfg.Command{Path: netcfg.BinNft, Args: []string{"-f", "-"}, Stdin: "load"},
			Undo: netcfg.Command{Path: netcfg.BinNft, Args: []string{"-f", "-"}, Stdin: "remove"}}
		if pl == netcfg.PlatformDarwin {
			step = netcfg.Step{Op: netcfg.OpPf,
				Do:   netcfg.Command{Path: netcfg.BinPfctl, Args: []string{"-a", "x", "-f", "-"}},
				Undo: netcfg.Command{Path: netcfg.BinPfctl, Args: []string{"-a", "x", "-F", "all"}}}
		}
		applier, err := netcfg.NewApplier(ap.machine, w.cfg.JournalPath)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := applier.Apply(context.Background(), []netcfg.Step{step}); err != nil {
			t.Fatal(err)
		}
		_ = applier.Close()

		// Off with nothing running does not replay here, as before.
		before := len(ap.machine.Commands())
		ap.stopErr = nil
		if err := w.svc.Stop(context.Background()); err != nil {
			t.Fatal(err)
		}
		if len(ap.machine.Commands()) != before || journalEmpty(t, w) {
			t.Errorf("%s: off with nothing running replayed the journal", pl)
		}
		ap.stopErr, ap.stopsBefore = errHotspotBusy, nil
		if _, err := w.svc.ReplayJournal(context.Background()); err != nil {
			t.Fatal(err)
		}
		if len(ap.stopsBefore) != 0 || !journalEmpty(t, w) {
			t.Errorf("%s: a replay stopped the hotspot %d times or kept the ruleset", pl, len(ap.stopsBefore))
		}
	}
}
