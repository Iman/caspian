// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package methods

// ShadowTLS, NaiveProxy, mieru, Juicity, Hysteria 1, the DNS tunnel,
// ShadowsocksR and Tor. Each is a client under internal/outbound that opens no
// socket itself: it is handed Handler.dial, which opens one through
// Handler.open and only to the hosts internal/link listed for routing.

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	xnet "github.com/xtls/xray-core/common/net"

	settings "caspianbyoc.org/caspian/internal/outbound"
	"caspianbyoc.org/caspian/internal/outbound/dnstunnel"
	"caspianbyoc.org/caspian/internal/outbound/hysteria1"
	"caspianbyoc.org/caspian/internal/outbound/juicity"
	"caspianbyoc.org/caspian/internal/outbound/mieru"
	"caspianbyoc.org/caspian/internal/outbound/naive"
	"caspianbyoc.org/caspian/internal/outbound/shadowtls"
	"caspianbyoc.org/caspian/internal/outbound/ssr"
	"caspianbyoc.org/caspian/internal/outbound/tor"
)

// The settings below are never read from a pasted or imported config. The
// operator's program sets the data directory; the rest are for tests.
var (
	torDataDir atomic.Pointer[string]

	// TorPath and TransportPath override where tor and its transport are
	// looked for. Tests point them at stand-ins.
	TorPath, TransportPath string

	// RootCAs replaces the system roots for ShadowTLS and NaiveProxy. Tests
	// set it for their own certificates; nil means the system roots.
	RootCAs *x509.CertPool

	// RootCAPEM is the same for Hysteria 1, whose client takes a certificate
	// as text, and is used only where the profile carries none.
	RootCAPEM []byte
)

// SetTorDataDir says where tor keeps its files.
func SetTorDataDir(dir string) { torDataDir.Store(&dir) }

func torDir() string {
	if p := torDataDir.Load(); p != nil {
		return *p
	}
	return ""
}

// errInsecure is worded as the engine words it for a TLS stream, so that it is
// refused and classified the same way (internal/engine, ReasonOf).
var errInsecure = errors.New(`"allowInsecure" has been removed: certificates are always verified`)

// client is what every package under internal/outbound offers.
type client interface {
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
	Close() error
}

// A client opens UDP in one of two ways. Hysteria 1 names a destination when it
// opens a session; the others name one in each datagram only.
type (
	packetClient interface {
		ListenPacket(ctx context.Context) (net.PacketConn, error)
	}
	sessionClient interface {
		ListenPacket(ctx context.Context, destination string) (net.PacketConn, error)
	}
)

var (
	_ = []packetClient{(*shadowtls.Client)(nil), (*naive.Client)(nil), (*mieru.Client)(nil),
		(*juicity.Client)(nil), (*dnstunnel.Client)(nil), (*ssr.Client)(nil), (*tor.Client)(nil)}
	_ sessionClient = (*hysteria1.Client)(nil)
)

type dialFunc = func(ctx context.Context, network, address string) (net.Conn, error)

// clientTunnel is a client as the handler uses it.
type clientTunnel struct{ client }

func (t clientTunnel) DialTCP(ctx context.Context, dest xnet.Destination) (net.Conn, error) {
	return t.DialContext(ctx, "tcp", dest.NetAddr())
}

func (t clientTunnel) ListenPacket(ctx context.Context, dest xnet.Destination) (packetConn, error) {
	var conn net.PacketConn
	var err error
	if c, ok := t.client.(sessionClient); ok {
		conn, err = c.ListenPacket(ctx, dest.NetAddr())
	} else {
		conn, err = t.client.(packetClient).ListenPacket(ctx)
	}
	if err != nil {
		return nil, err
	}
	return streamPackets{conn}, nil
}

// dial is the DialFunc for a method whose servers are hosts. The context only
// bounds the dial: the socket outlives it.
func (h *Handler) dial(hosts []string) dialFunc {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, errConfig
		}
		p, err := xnet.PortFromString(port)
		if err != nil {
			return nil, errConfig
		}
		to := xnet.ParseAddress(host)
		// A host that was not listed has no route outside the tunnel.
		if !slices.ContainsFunc(hosts, func(h string) bool {
			return strings.EqualFold(xnet.ParseAddress(h).String(), to.String())
		}) {
			return nil, errConfig
		}
		dest := xnet.Destination{Network: xnet.Network_TCP, Address: to, Port: p}
		if strings.HasPrefix(network, "udp") {
			dest.Network = xnet.Network_UDP
		}
		return h.open(ctx, dest)
	}
}

// decode reads settings strictly: what this package would drop it refuses.
func decode(o outbound, into any) error {
	dec := json.NewDecoder(bytes.NewReader(o.Settings))
	dec.DisallowUnknownFields()
	if dec.Decode(into) != nil {
		return errConfig
	}
	return nil
}

// over builds the method for a client package. A config the package would
// refuse is refused here, before anything is changed on the machine.
func over[C interface{ Validate() error }](
	o outbound, config C, timeout time.Duration, hosts []string,
	start func(C, dialFunc) (client, error),
) (*method, error) {
	if config.Validate() != nil || len(hosts) == 0 {
		return nil, errConfig
	}
	return &method{protocol: o.Protocol, timeout: timeout, start: func(h *Handler) (tunnel, error) {
		c, err := start(config, h.dial(hosts))
		if err != nil {
			return nil, err
		}
		return clientTunnel{c}, nil
	}}, nil
}

// built keeps a failed constructor's nil pointer out of the interface.
func built[T client](c T, err error) (client, error) {
	if err != nil {
		return nil, err
	}
	return c, nil
}

func hostsOf(endpoints []string) []string {
	var out []string
	for _, e := range endpoints {
		if host, _, err := net.SplitHostPort(e); err == nil {
			out = append(out, host)
		}
	}
	return out
}

func parseWave2(o outbound) (*method, error) {
	switch o.Protocol {
	case "shadowtls":
		var s settings.ShadowTLSSettings
		if err := decode(o, &s); err != nil {
			return nil, err
		}
		c := s.Config()
		c.RootCAs = RootCAs
		return over(o, c, 0, []string{s.Address}, func(c shadowtls.Config, d dialFunc) (client, error) {
			return built(shadowtls.New(c, d))
		})
	case "naive":
		var s settings.NaiveSettings
		if err := decode(o, &s); err != nil {
			return nil, err
		}
		c := s.Config()
		c.RootCAs = RootCAs
		return over(o, c, 0, []string{s.Address}, func(c naive.Config, d dialFunc) (client, error) {
			return built(naive.New(c, d))
		})
	case "mieru":
		var s settings.MieruSettings
		if err := decode(o, &s); err != nil {
			return nil, err
		}
		return over(o, s.Config(), 0, []string{s.Address}, func(c mieru.Config, d dialFunc) (client, error) {
			return built(mieru.New(c, d))
		})
	case "juicity":
		var s settings.JuicitySettings
		if err := decode(o, &s); err != nil {
			return nil, err
		}
		if s.AllowInsecure {
			return nil, errInsecure
		}
		return over(o, s.Config(), 0, []string{s.Address}, func(c juicity.Config, d dialFunc) (client, error) {
			return built(juicity.New(c, d))
		})
	case "hysteria1":
		var s settings.Hysteria1Settings
		if err := decode(o, &s); err != nil {
			return nil, err
		}
		if s.AllowInsecure {
			return nil, errInsecure
		}
		c := s.Config()
		if len(c.CA) == 0 {
			c.CA = RootCAPEM
		}
		return over(o, c, 0, []string{s.Address}, func(c hysteria1.Config, d dialFunc) (client, error) {
			return built(hysteria1.New(c, d))
		})
	case "dnstunnel":
		var s settings.DNSTunnelSettings
		if err := decode(o, &s); err != nil {
			return nil, err
		}
		c := s.Config()
		// The package gives one connect 30 seconds.
		return over(o, c, 35*time.Second, hostsOf(c.Endpoints()), func(c dnstunnel.Config, d dialFunc) (client, error) {
			return built(dnstunnel.New(c, d))
		})
	case "ssr":
		var s settings.SSRSettings
		if err := decode(o, &s); err != nil {
			return nil, err
		}
		return over(o, s.Config(), 0, []string{s.Address}, func(c ssr.Config, d dialFunc) (client, error) {
			return built(ssr.New(c, d))
		})
	case "tor":
		var s settings.TorSettings
		if err := decode(o, &s); err != nil {
			return nil, err
		}
		// The panel validates a paste in a process that runs no tor and has no
		// data directory; only a start needs the real one.
		dir := torDir()
		if dir == "" {
			dir = filepath.Join(os.TempDir(), "caspian-tor-check")
		}
		c := s.Config(dir)
		c.TorPath, c.TransportPath = TorPath, TransportPath
		// tor may take three minutes to bootstrap, and the first connection
		// waits for it.
		return over(o, c, 3*time.Minute+30*time.Second, hostsOf(c.Endpoints()), func(c tor.Config, d dialFunc) (client, error) {
			if torDir() == "" {
				return nil, errConfig
			}
			return built(tor.New(c, d))
		})
	}
	return nil, errConfig
}
