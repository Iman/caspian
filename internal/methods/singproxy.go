// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package methods

// TUIC v5 (github.com/sagernet/sing-quic) and AnyTLS
// (github.com/anytls/sing-anytls). Both libraries send a destination name to
// the server, so nothing is looked up here.

import (
	"context"
	gotls "crypto/tls"
	"encoding/json"
	"net"
	"os"
	"time"

	anytls "github.com/anytls/sing-anytls"
	"github.com/sagernet/sing-quic/tuic"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	aTLS "github.com/sagernet/sing/common/tls"
	"github.com/sagernet/sing/common/uot"
	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/common/uuid"
	"github.com/xtls/xray-core/infra/conf"
	xtls "github.com/xtls/xray-core/transport/internet/tls"
)

func socksaddr(d xnet.Destination) M.Socksaddr {
	host := ""
	if d.Address.Family().IsDomain() {
		host = d.Address.Domain()
	} else {
		host = d.Address.IP().String()
	}
	return M.ParseSocksaddrHostPort(host, d.Port.Value())
}

// streamPackets is a net.PacketConn from either library.
type streamPackets struct{ net.PacketConn }

func (s streamPackets) ReadFrom(p []byte) (int, xnet.Destination, error) {
	n, addr, err := s.PacketConn.ReadFrom(p)
	if err != nil {
		return 0, xnet.Destination{}, err
	}
	from := M.SocksaddrFromNet(addr)
	return n, xnet.UDPDestination(xnet.ParseAddress(from.AddrString()), xnet.Port(from.Port)), nil
}

func (s streamPackets) WriteTo(p []byte, d xnet.Destination) error {
	_, err := s.PacketConn.WriteTo(p, socksaddr(d))
	return err
}

// --- TUIC ---

type tuicTunnel struct{ client *tuic.Client }

func parseTUIC(o outbound) (*method, error) {
	var s struct {
		UUID              string `json:"uuid"`
		Password          string `json:"password"`
		CongestionControl string `json:"congestionControl"`
		UDPRelayMode      string `json:"udpRelayMode"`
	}
	var stream struct {
		TLS *conf.TLSConfig `json:"tlsSettings"`
	}
	if json.Unmarshal(o.Settings, &s) != nil || json.Unmarshal(o.StreamSettings, &stream) != nil || stream.TLS == nil {
		return nil, errConfig
	}
	id, err := uuid.ParseString(s.UUID)
	if err != nil {
		return nil, errConfig
	}
	// Build applies the engine's own rules, allowInsecure's removal among
	// them, so a TUIC profile is verified exactly as a trojan link is.
	built, err := stream.TLS.Build()
	if err != nil {
		return nil, err
	}
	config, ok := built.(*xtls.Config)
	if !ok || config.ServerName == "" {
		return nil, errConfig
	}
	return &method{protocol: "tuic", start: func(h *Handler) (tunnel, error) {
		client, err := tuic.NewClient(tuic.ClientOptions{
			Context:           h.ctx,
			Dialer:            sockets{h},
			ServerAddress:     socksaddr(xnet.UDPDestination(h.server, h.port)),
			TLSConfig:         clientTLS{config.GetTLSConfig()},
			UUID:              [16]byte(id),
			Password:          s.Password,
			CongestionControl: s.CongestionControl,
			UDPStream:         s.UDPRelayMode == "quic",
		})
		if err != nil {
			return nil, errConfig
		}
		return tuicTunnel{client}, nil
	}}, nil
}

func (t tuicTunnel) DialTCP(ctx context.Context, dest xnet.Destination) (net.Conn, error) {
	conn, err := t.client.DialConn(ctx, socksaddr(dest))
	if err != nil {
		return nil, err
	}
	// The library sends the request with the first write. A destination that
	// speaks first would otherwise wait for ever.
	if _, err := conn.Write(nil); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}

func (t tuicTunnel) ListenPacket(ctx context.Context, _ xnet.Destination) (packetConn, error) {
	conn, err := t.client.ListenPacket(ctx)
	if err != nil {
		return nil, err
	}
	return streamPackets{conn}, nil
}

func (t tuicTunnel) Close() error { return t.client.CloseWithError(os.ErrClosed) }

// sockets is the dialer sing-quic is given. It opens nothing itself.
type sockets struct{ h *Handler }

func (s sockets) DialContext(ctx context.Context, _ string, _ M.Socksaddr) (net.Conn, error) {
	return s.h.open(ctx, s.h.serverDest(xnet.Network_UDP))
}

func (s sockets) ListenPacket(context.Context, M.Socksaddr) (net.PacketConn, error) {
	return nil, os.ErrInvalid
}

// clientTLS hands sing-quic the engine's *tls.Config, which QUIC uses as is.
type clientTLS struct{ c *gotls.Config }

func (t clientTLS) ServerName() string                  { return t.c.ServerName }
func (t clientTLS) SetServerName(n string)              { t.c.ServerName = n }
func (t clientTLS) NextProtos() []string                { return t.c.NextProtos }
func (t clientTLS) SetNextProtos(p []string)            { t.c.NextProtos = p }
func (t clientTLS) HandshakeTimeout() time.Duration     { return 0 }
func (t clientTLS) SetHandshakeTimeout(time.Duration)   {}
func (t clientTLS) STDConfig() (*aTLS.STDConfig, error) { return t.c, nil }
func (t clientTLS) Client(c net.Conn) (aTLS.Conn, error) {
	return gotls.Client(c, t.c), nil
}
func (t clientTLS) Clone() aTLS.Config { return clientTLS{t.c.Clone()} }

// --- AnyTLS ---

type anyTLSTunnel struct{ client *anytls.Client }

func parseAnyTLS(o outbound) (*method, error) {
	var s struct {
		Password string `json:"password"`
	}
	var stream struct {
		Security string `json:"security"`
	}
	// Without TLS the password and every destination would be in the clear.
	if json.Unmarshal(o.Settings, &s) != nil || json.Unmarshal(o.StreamSettings, &stream) != nil ||
		s.Password == "" || stream.Security != "tls" {
		return nil, errConfig
	}
	return &method{protocol: "anytls", start: func(h *Handler) (tunnel, error) {
		client, err := anytls.NewClient(h.ctx, anytls.ClientConfig{
			Password: s.Password,
			Logger:   logger.NOP(),
			// The engine's dialer does the TLS handshake, from the stream
			// settings of this outbound.
			DialOut: func(context.Context) (net.Conn, error) {
				ctx, cancel := context.WithTimeout(h.ctx, dialTimeout)
				defer cancel()
				return h.open(ctx, h.serverDest(xnet.Network_TCP))
			},
		})
		if err != nil {
			return nil, errConfig
		}
		return anyTLSTunnel{client}, nil
	}}, nil
}

func (t anyTLSTunnel) DialTCP(ctx context.Context, dest xnet.Destination) (net.Conn, error) {
	return t.client.CreateProxy(ctx, socksaddr(dest))
}

// ListenPacket carries UDP as UDP-over-TCP version 2, which is what AnyTLS
// servers implement.
func (t anyTLSTunnel) ListenPacket(ctx context.Context, dest xnet.Destination) (packetConn, error) {
	stream, err := t.client.CreateProxy(ctx, uot.RequestDestination(uot.Version))
	if err != nil {
		return nil, err
	}
	conn, err := (&uot.Client{Version: uot.Version}).DialConn(stream, false, socksaddr(dest))
	if err != nil {
		_ = stream.Close()
		return nil, err
	}
	return streamPackets{conn}, nil
}

func (t anyTLSTunnel) Close() error { return t.client.Close() }
