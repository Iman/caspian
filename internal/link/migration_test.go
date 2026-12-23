// SPDX-License-Identifier: AGPL-3.0-or-later

package link

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"caspianbyoc.org/caspian/internal/engine"
	"caspianbyoc.org/caspian/internal/state"
	"github.com/xtls/xray-core/infra/conf"
)

// The selected index is stored against the original paste. Keep the same
// endpoints across upgrades, including gaps for refused JSON outbounds.
func TestSavedSelectionAcrossEngineUpgrade(t *testing.T) {
	lines := hostedLink("trojan", hostA, "first") + "\nunknown://ignored\n" + hostedLink("vless", hostB, "chosen")
	raw := customConfig("chosen", strings.ReplaceAll(bpbProxy("trojan"), fakeHost, hostB))
	for _, c := range []struct {
		name, raw string
		selected  int
	}{
		{"bad hop before selection", "hy2://dummy@example.invalid:443?ports=99999\n" + lines, 2},
		{"lines", lines, 1}, {"base64", base64.StdEncoding.EncodeToString([]byte(lines)), 1},
		{"array", "[" + customConfig("ignored", freedomOut) + "," + raw + "]", 1},
		{"clash", fmt.Sprintf("proxies:\n  - {name: ignored, type: unknown}\n  - {name: first, type: ss, server: %s, port: 443, cipher: aes-256-gcm, password: dummy, udp-over-tcp: true}\n  - {name: chosen, type: trojan, server: %s, port: 443, password: dummy}\n", hostA, hostB), 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir() + "/state"
			store, err := state.Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			if err := store.Update(func(st *state.State) error {
				st.Proxy.Raw = state.Secret(c.raw)
				st.Proxy.Selected = c.selected
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			reopened, err := state.Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			profile := reopened.Proxy()
			l, clamped, err := Select(profile.Raw.Reveal(), profile.Selected)
			if err != nil || clamped || l.Tag != "chosen" || l.Address != hostB {
				t.Fatalf("saved selection changed or disappeared (clamp %t, error %v)", clamped, err)
			}
		})
	}
}

func TestUnsupportedProfileOptionsAreRefused(t *testing.T) {
	for _, ob := range []string{
		`{"protocol":"shadowsocks","settings":{"address":"example.invalid","port":443,"uot":true}}`,
		`{"protocol":"shadowsocks","settings":{"servers":[{"address":"example.invalid","port":443,"uot":true}]}}`,
		`{"protocol":"trojan","settings":{"address":"example.invalid","port":443},"streamSettings":{"finalmask":{"udp":[{"type":"noise","settings":{"script":"private-marker"}}]}}}`,
		`{"protocol":"trojan","settings":{"address":"example.invalid","port":443},"streamSettings":{"finalmask":{"quicParams":{"udpHop":{"port":"443-445"}}}}}`,
	} {
		if _, err := Parse(customConfig("refused", ob)); err == nil || strings.Contains(err.Error(), "private-marker") {
			t.Error("unsupported setting lost or exposed")
		}
	}
}

func TestOriginalVLESSDestinationSecurity(t *testing.T) {
	for _, tc := range []struct {
		name, addr, security string
		accept               bool
	}{
		// xray-core 26.11 refuses this one; internal/engine loads it, as
		// earlier releases ran it, and the panel warns. See Unencrypted.
		{"clear public", "192.0.2.1", "none", true},
		{"clear private", "10.0.0.1", "none", true},
		{"TLS public", "192.0.2.1", "tls", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := mustParse(t, "vless://"+fakeUUID+"@"+tc.addr+":443?encryption=none&security="+tc.security)
			doc, err := l.XrayConfig()
			if err != nil {
				t.Fatal(err)
			}
			if (engine.Validate(doc) == nil) != tc.accept {
				t.Fatal("unexpected engine transport policy")
			}
		})
	}
}

func TestRefusalKeepsItsSlot(t *testing.T) {
	next := hostedLink("trojan", hostB, "chosen")
	mask := `{"udp":[{"type":"noise","settings":{"script":"private-marker"}}]}`
	old := `{"quicParams":{"udpHop":{"port":"443-445"}}}`
	for _, tc := range []struct {
		name, raw string
		want      error
	}{
		{"bad hop", "hy2://dummy@example.invalid:443?ports=99999\n" + next, ErrBadPort},
		{"script", "vless://" + fakeUUID + "@example.invalid:443?fm=" + url.QueryEscape(mask) + "\n" + next, ErrScript},
		{"old hop", "vless://" + fakeUUID + "@example.invalid:443?fm=" + url.QueryEscape(old) + "\n" + next, ErrLegacyHop},
		{"nested script", "vless://" + fakeUUID + "@example.invalid:443?type=xhttp&extra=" + url.QueryEscape(`{"downloadSettings":{"finalmask":`+mask+`}}`) + "\n" + next, ErrScript},
		{"Clash UDP over TCP", fmt.Sprintf("proxies:\n  - {name: old, type: ss, server: %s, port: 443, cipher: aes-256-gcm, password: dummy, udp-over-tcp: true}\n  - {name: chosen, type: trojan, server: %s, port: 443, password: dummy}\n", hostA, hostB), ErrUDPOverTCP},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := Select(tc.raw, 0); !errors.Is(err, tc.want) {
				t.Errorf("first entry should be refused, got %v", err)
			}
			if l, clamp, err := Select(tc.raw, 1); err != nil || clamp || l.Address != hostB || l.Tag != "chosen" {
				t.Error("next entry shifted")
			}
		})
	}
}

func TestRealityRejectsUnknownFingerprint(t *testing.T) {
	l := mustParse(t, strings.Replace(vlessRealityLink(), "fp=chrome", "fp=unsupported-test", 1))
	doc, err := l.XrayConfig()
	if err != nil {
		t.Fatal(err)
	}
	if engine.Validate(doc) == nil {
		t.Fatal("unsupported REALITY fingerprint accepted")
	}
}

func TestHoppingPortValidation(t *testing.T) {
	for _, ports := range []string{"0", "500-400", "65536", "env:TEST_PORT", "invalid"} {
		if _, err := Parse("hy2://dummy@example.invalid:443?ports=" + url.QueryEscape(ports)); !errors.Is(err, ErrBadPort) {
			t.Error("invalid hopping range accepted")
		}
	}
	l := mustParse(t, "hy2://dummy@example.invalid:443?ports=443,500-510&hop-interval=15&obfs=salamander&obfs-password=test")
	doc, err := l.XrayConfig()
	if err != nil || engine.Validate(doc) != nil {
		t.Error("valid hopping profile did not build")
	}
	for _, settings := range []string{`[]`, `{"remotePorts":0}`, `{"remotePorts":65536}`} {
		ob := `{"protocol":"trojan","settings":{"address":"example.invalid","port":443},"streamSettings":{"finalmask":{"udp":[{"type":"udphop","settings":` + settings + `}]}}}`
		if _, err := Parse(customConfig("refused", ob)); !errors.Is(err, ErrBadPort) {
			t.Error("malformed mask accepted")
		}
	}
	// A local-only hop has no remote port range.
	mustParse(t, customConfig("local", `{"protocol":"trojan","settings":{"address":"example.invalid","port":443},"streamSettings":{"finalmask":{"udp":[{"type":"udphop","settings":{"mode":"intervalLocal"}}]}}}`))
}

func TestStreamOptionBoundaries(t *testing.T) {
	// A typed outbound may reach fill without a raw JSON document.
	ob := &conf.OutboundDetourConfig{StreamSetting: &conf.StreamConfig{SocketSettings: &conf.SocketConfig{DialerProxy: "direct"}}}
	if !errors.Is(checkChain(ob), ErrChainedOutbound) {
		t.Fatal("typed outbound can use an appliance route")
	}
	mustParse(t, customConfig("header", `{"protocol":"trojan","settings":{"address":"example.invalid","port":443},"streamSettings":{"network":"ws","wsSettings":{"headers":{"Script":"ordinary"}}}}`))
	for _, ob := range []string{
		`{"protocol":"shadowsocks","settings":{"port":"bad"}}`,
		`{"protocol":"trojan","streamSettings":{"network":12}}`,
		`{"protocol":"shadowsocks","settings":{"uot":"bad"}}`,
	} {
		if _, err := Parse(customConfig("bad", ob)); !errors.Is(err, ErrNoLink) {
			t.Error("malformed settings accepted")
		}
	}
}

func TestNestedStreamRestrictions(t *testing.T) {
	for _, tc := range []struct {
		stream string
		want   error
	}{
		{`"streamSettings":{"network":"xhttp","xhttpSettings":{"extra":{"downloadSettings":{"sockopt":{"dialerProxy":"direct"}}}}}`, ErrChainedOutbound},
		{`"streamSettings":{"network":"splithttp","splithttpSettings":{"downloadSettings":{"sockopt":{"dialerProxy":"direct"}}}}`, ErrChainedOutbound},
		{`"streamSettings":{"finalmask":{"udp":[{"type":"noise","settings":{"script":"private-marker"}}]}},"streamSettings":{"network":"tcp"}`, ErrScript},
	} {
		ob := `{"protocol":"trojan","settings":{"address":"example.invalid","port":443},` + tc.stream + `}`
		if _, err := Parse(customConfig("refused", ob)); !errors.Is(err, tc.want) {
			t.Errorf("expected %v, got %v", tc.want, err)
		}
	}
}
