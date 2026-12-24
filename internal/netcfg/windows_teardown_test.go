// SPDX-License-Identifier: AGPL-3.0-or-later

package netcfg

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// appliedWindows applies a whole Windows start and returns the recorder and
// the journal path, with the applier still open.
func appliedWindows(t *testing.T) (*Applier, *RecordingRunner, *Plan, string) {
	t.Helper()
	p, f := winPlan(t, winInventory)
	r := winRunner(winInventory)
	journal := filepath.Join(t.TempDir(), "netcfg.journal")
	ap, err := newTestApplier(t, r, journal)
	if err != nil {
		t.Fatal(err)
	}
	steps := append(p.PreEngineSteps(f.Sysctl), p.PostEngineSteps(f.Sysctl)...)
	if _, err := ap.Apply(context.Background(), steps); err != nil {
		t.Fatal(err)
	}
	return ap, r, p, journal
}

func inverseLines(rep Report) []string {
	var out []string
	for _, res := range rep.Results {
		line := CommandLine(res.Step.Do)
		if res.Step.Do.Path == BinWFP && res.Step.Do.Stdin != "" && strings.Contains(res.Step.Do.Stdin, `"forward":"cut"`) {
			line += " (cut)"
		}
		out = append(out, line)
	}
	return out
}

// The tunnel adapter goes when the service does. A setting on it has nothing left
// to be restored, so a start after a kill must empty the journal.
func TestWindowsRecover_SettingsOnAGoneTunnelAdapterAreNotRetriedForEver(t *testing.T) {
	ap, r, p, journal := appliedWindows(t)
	if err := ap.Close(); err != nil {
		t.Fatal(err)
	}
	// What the runner reports for ERROR_NOT_FOUND (exec_windows.go, classify).
	gone := errors.New("netcfg: iphlpapi exited 1: GetIpInterfaceEntry xray0: not in table")
	for _, k := range []string{
		"iphlpapi iface set " + p.Tun + " metric auto",
		"iphlpapi dns clear " + p.Tun,
	} {
		r.SetError(k, gone)
	}
	if _, err := Recover(context.Background(), r, journal, RemoveForwardBlock); err != nil {
		t.Fatal(err)
	}
	left, err := LoadJournal(journal)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range left {
		t.Errorf("stays in the journal for good: %s", CommandLine(e.Undo))
	}
}

// Characterisation: the order of the Windows inverses, for a stop and for a
// start after a kill, and what each single failure leaves. A failed inverse
// does not by itself keep the filters.
func TestWindowsTeardown_OrderAndSingleFailures(t *testing.T) {
	want := []string{
		"wfp dns-clear",
		"iphlpapi dns clear xray0",
		"iphlpapi route delete 0.0.0.0/0 dev xray0 metric 0",
		"iphlpapi iface set xray0 metric auto",
		"", // the tunnel address, filled in from the plan
		"wfp load (cut)",
		"iphlpapi route delete 203.0.113.10/32 dev Ethernet via 198.51.100.1 metric 1",
		"wfp flush",
	}
	for _, kill := range []bool{false, true} {
		for fail := -1; fail < len(want); fail++ {
			ap, r, p, journal := appliedWindows(t)
			want[4] = "iphlpapi addr delete " + p.TunAddr.String() + "/30 dev xray0"
			if fail >= 0 {
				key := strings.TrimSuffix(want[fail], " (cut)")
				if strings.HasSuffix(want[fail], " (cut)") {
					key = RunnerKey(p.CutStep().Do)
				}
				r.SetError(key, errors.New("Access is denied."))
			}
			var rep Report
			var err error
			if kill {
				_ = ap.Close()
				rep, err = Recover(context.Background(), r, journal, RemoveForwardBlock)
			} else {
				rep, err = ap.Teardown(context.Background())
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := inverseLines(rep); !slices.Equal(got, want) {
				t.Fatalf("kill=%v fail=%d order:\n%s", kill, fail, strings.Join(got, "\n"))
			}
			left, _ := LoadJournal(journal)
			wantLeft := 0
			if fail >= 0 {
				wantLeft = 1
			}
			if len(left) != wantLeft || rep.Failed != wantLeft {
				t.Fatalf("kill=%v fail=%d left %d failed %d", kill, fail, len(left), rep.Failed)
			}
		}
	}
}

// The codes Windows gives, or documents, for an adapter that is not there, put
// into the words the shared rules read. Any other error is left for classify.
// GetIpInterfaceEntry is documented to give 2 and was measured to give 1168 on
// Windows 11, so a call may name more than one code.
func TestWindowsAbsentAdapterCodes(t *testing.T) {
	for _, absent := range [][]syscall.Errno{{87}, {1168, 2}} {
		for _, code := range absent {
			got := windowsAbsent("adapter x", code, absent...)
			if got == nil || !IsNotFound(Result{}, got) {
				t.Errorf("code %d of %v is not read as not found: %v", code, absent, got)
			}
		}
		if got := windowsAbsent("adapter x", syscall.Errno(5), absent...); got != nil {
			t.Errorf("another code must pass through, got %v", got)
		}
	}
}

// Only the tunnel adapter's settings may be dropped when the adapter has gone.
func TestWindowsSettingsAreOnlyOnTheTunnelAdapter(t *testing.T) {
	p, f := winPlan(t, winInventory)
	for _, s := range append(p.PreEngineSteps(f.Sysctl), p.PostEngineSteps(f.Sysctl)...) {
		a := s.Do.Args
		if s.Do.Path == BinIPHelper && (a[0] == "iface" || a[0] == "dns") && a[2] != p.Tun {
			t.Errorf("a setting on %q would be dropped when not found: %s", a[2], s.Do)
		}
	}
}

// failsFirst fails one command a number of times and then lets it through.
type failsFirst struct {
	Runner
	line  string
	times int
}

func (f *failsFirst) Run(ctx context.Context, c Command) (Result, error) {
	if CommandLine(c) == f.line && f.times > 0 {
		f.times--
		_, _ = f.Runner.Run(ctx, c)
		return Result{}, errors.New("The transaction was aborted.")
	}
	return f.Runner.Run(ctx, c)
}

// While the forwarding filters are kept, the DNS filters, which act on this
// computer itself, get a second attempt.
func TestWindowsKeptFiltersStillGetASecondDNSAttempt(t *testing.T) {
	for _, times := range []int{1, 2} {
		ap, r, _, journal := appliedWindows(t)
		_ = ap.Close()
		before := len(r.Lines())
		flaky := &failsFirst{Runner: r, line: "wfp dns-clear", times: times}
		rep, err := Recover(context.Background(), flaky, journal, KeepForwardBlock)
		if err != nil {
			t.Fatal(err)
		}
		lines := r.Lines()[before:]
		n := 0
		for _, l := range lines {
			if l == "wfp dns-clear" {
				n++
			}
		}
		if n != 2 || slices.Contains(lines, "wfp flush") {
			t.Fatalf("times=%d: dns-clear ran %d times; %v", times, n, lines)
		}
		left, _ := LoadJournal(journal)
		var got []string
		for _, e := range left {
			got = append(got, CommandLine(e.Undo))
		}
		want := []string{"wfp flush"}
		if times == 2 {
			want = append(want, "wfp dns-clear")
		}
		if !slices.Equal(got, want) || rep.Failed != times-1 {
			t.Errorf("times=%d: left %v, failed %d", times, got, rep.Failed)
		}
	}
}
