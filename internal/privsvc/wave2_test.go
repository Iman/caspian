// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package privsvc

import (
	"context"
	"errors"
	"net/netip"
	"path/filepath"
	"slices"
	"testing"

	"caspianbyoc.org/caspian/internal/outbound/tor"
	"caspianbyoc.org/caspian/internal/panel"
)

const (
	linkTorThreeHosts = "obfs4 203.0.113.7:443 cert=aGVsbG8 iat-mode=0\n" +
		"webtunnel 192.0.2.3:443 url=https://front.example.com/path\n" +
		"meek_lite 192.0.2.4:80 url=https://meek.example.com/ front=cdn.example.com\n"
	linkDNSTunnel = `{"dnstunnel":{"domain":"t.example.com","publicKey":"1111111111111111111111111111111111111111111111111111111111111111","transport":"udp","resolver":"203.0.113.53:53"}}`
)

func torIsThere(w *world) { w.cfg.CheckTor = func(tor.Config) error { return nil } }

// A TCP connection to the server's address says something only where the
// method reaches that server over TCP. Over UDP it gives "the server did not
// answer" for a server that is fine, and a resolver or a bridge is not the
// proxy at all.
func TestOnlyATCPServerIsProbed(t *testing.T) {
	uuid := "11111111-2222-4333-8444-555555555555"
	key := "YWFhYWFhYWFhYWFhYWFhYWFhYWFhYWFhYWFhYWFhYWE="
	for name, c := range map[string]struct {
		link   string
		probed bool
	}{
		"reality":    {realityShareLink(), true},
		"hysteria2":  {"hysteria2://pw@203.0.113.7:443?sni=example.com", false},
		"hy2":        {"hy2://pw@203.0.113.7:443?sni=example.com", false},
		"wireguard":  {"wireguard://" + "YWFhYWFhYWFhYWFhYWFhYWFhYWFhYWFhYWFhYWFhYWE%3D" + "@203.0.113.7:51820?publickey=" + key + "&address=10.66.0.2", false},
		"tuic":       {"tuic://" + uuid + ":pw@203.0.113.7:443", false},
		"juicity":    {"juicity://" + uuid + ":pw@203.0.113.7:443", false},
		"hysteria1":  {"hysteria://203.0.113.7:443?upmbps=10&downmbps=10", false},
		"mieru UDP":  {"mierus://u:pw@203.0.113.7?port=2000&protocol=UDP", false},
		"mieru TCP":  {"mierus://u:pw@203.0.113.7?port=2000&protocol=TCP", true},
		"dns tunnel": {linkDNSTunnel, false},
		"tor":        {linkTorThreeHosts, false},
		"naive":      {"naive+https://u:pw@203.0.113.7", true},
		"anytls":     {"anytls://pw@203.0.113.7:443", true},
		"ssr":        {"ssr://MjAzLjAuMTEzLjc6ODM4ODpvcmlnaW46bm9uZTpwbGFpbjpjSGM", true},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, torIsThere, func(w *world) { w.reach.err = errSilentServer })
			err := w.svc.Start(context.Background(), requestFor(t, c.link))
			if c.probed {
				if got := panel.FaultOf(err); got != panel.FaultServerNoAnswer {
					t.Fatalf("fault %q, want a probe that failed", got)
				}
				return
			}
			if err != nil || w.reach.n != 0 {
				t.Fatalf("start: %v after %d probes, want none", err, w.reach.n)
			}
		})
	}
}

// Tor is the user's own install. What is wrong with it is said before anything
// on the machine is changed or looked up.
func TestAToRLinkWithoutAUsableTorChangesNothing(t *testing.T) {
	for want, cause := range map[panel.Fault]error{
		panel.FaultTorMissing:          errors.Join(tor.ErrTorNotInstalled, tor.ErrTransportNotInstalled),
		panel.FaultTorTransportMissing: tor.ErrTransportNotInstalled,
		panel.FaultTorUntrusted:        tor.ErrUntrustedProgram,
	} {
		var asked tor.Config
		w := newWorld(t, func(w *world) {
			w.cfg.CheckTor = func(c tor.Config) error { asked = c; return cause }
		})
		err := w.svc.Start(context.Background(), requestFor(t, linkTorThreeHosts))
		if got := panel.FaultOf(err); got != want {
			t.Fatalf("fault %q, want %q", got, want)
		}
		if w.tl.indexOf("ip route add") >= 0 || w.tl.indexOf("nft") >= 0 || w.resolver.lookups() != 0 || len(w.eng.documents()) != 0 {
			t.Fatalf("the refused start touched the machine: %s", w.tl)
		}
		if asked.DataDir != filepath.Join(filepath.Dir(w.cfg.JournalPath), "tor") || asked.TorPath != "" || asked.UID != 0 {
			t.Fatalf("asked about %+v", asked)
		}
	}
}

// The default look-up is the tor package's own. With no override it searches
// the fixed install locations only, so what it says depends on this machine;
// it must be one of the answers the panel has words for.
func TestTheDefaultTorCheckNamesWhatIsMissing(t *testing.T) {
	err := checkTor(tor.Config{Bridges: []string{"192.0.2.3:443"}, DataDir: t.TempDir()})
	if err != nil && !errors.Is(err, tor.ErrTorNotInstalled) && !errors.Is(err, tor.ErrUntrustedProgram) {
		t.Fatal(err)
	}
}

// resolverByName answers each name with its own address.
type resolverByName map[string]netip.Addr

func (r resolverByName) Resolve(_ context.Context, host string) ([]netip.Addr, error) {
	if a, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{a}, nil
	}
	a, ok := r[host]
	if !ok {
		return nil, errors.New("no such host")
	}
	return []netip.Addr{a}, nil
}

// Every bridge and front gets a host route before the tunnel is up, and the
// engine is told each name's own addresses.
func TestEveryTorHostIsRoutedAndPinned(t *testing.T) {
	names := resolverByName{
		"front.example.com": netip.MustParseAddr("198.51.100.8"),
		"cdn.example.com":   netip.MustParseAddr("198.51.100.9"),
	}
	w := newWorld(t, torIsThere, func(w *world) { w.cfg.Resolver = names })
	got := startAndReadDocument(t, w, requestFor(t, linkTorThreeHosts))

	for _, a := range []string{"203.0.113.7", "198.51.100.8", "198.51.100.9"} {
		if w.tl.indexOf("ip route add "+a+"/32") < 0 {
			t.Errorf("no host route to %s: %s", a, w.tl)
		}
	}
	// meek.example.com is hidden behind its front: it is never looked up.
	if len(got.hosts) != 2 || !slices.Equal(got.hosts["full:front.example.com"], []string{"198.51.100.8"}) ||
		!slices.Equal(got.hosts["full:cdn.example.com"], []string{"198.51.100.9"}) || got.sockoptStrategy != "ForceIP" {
		t.Fatalf("dns.hosts %v, strategy %q", got.hosts, got.sockoptStrategy)
	}
}

// A host that cannot be routed outside the tunnel would be dialled into it.
func TestATorHostThatCannotBeRoutedIsRefused(t *testing.T) {
	for name, resolver := range map[string]resolverByName{
		"one does not resolve": {"front.example.com": netip.MustParseAddr("198.51.100.8")},
		"one is IPv6 only": {
			"front.example.com": netip.MustParseAddr("198.51.100.8"),
			"cdn.example.com":   netip.MustParseAddr("2001:db8::9"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, torIsThere, func(w *world) {
				w.cfg.Resolver = resolver
				w.runner.SetOutput("ip -6 route show default", "")
			})
			if err := w.svc.Start(context.Background(), requestFor(t, linkTorThreeHosts)); err == nil {
				t.Fatal("started with a host that has no route")
			}
			if len(w.eng.documents()) != 0 {
				t.Fatal("the engine was started")
			}
		})
	}
}

// A DNS tunnel dials its resolver, never its domain.
func TestADNSTunnelRoutesItsResolver(t *testing.T) {
	w := newWorld(t, func(w *world) { w.cfg.Resolver = resolverByName{} })
	if err := w.svc.Start(context.Background(), requestFor(t, linkDNSTunnel)); err != nil {
		t.Fatal(err)
	}
	if w.tl.indexOf("ip route add 203.0.113.53/32") < 0 {
		t.Fatalf("no host route to the resolver: %s", w.tl)
	}
}
