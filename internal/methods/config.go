// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

// Package methods holds the outbounds the engine does not have: AmneziaWG,
// TUIC v5, AnyTLS, ShadowTLS, NaiveProxy, mieru, Juicity, Hysteria 1, a DNS
// tunnel, ShadowsocksR and Tor.
//
// The engine's JSON loader does not know their names, so internal/engine calls
// Extract before loading a document and Install after it. Extract puts a
// blackhole outbound, with the same tag and stream settings, where each of
// these stood; Install replaces that blackhole's settings with a config this
// package registered with the engine. A document that went through only the
// first step would carry nothing, never something elsewhere.
//
// The registered config type is google.protobuf.Struct, so there is no .proto
// file and nothing to generate.
//
// Every socket to the server is opened in one place, Handler.open, through the
// dialer the engine hands to Process. That is what applies the interface, the
// mark and the pinned server address, exactly as for the engine's own
// protocols.
package methods

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/xtls/xray-core/common"
	"github.com/xtls/xray-core/common/serial"
	"github.com/xtls/xray-core/core"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
)

func init() {
	common.Must(common.RegisterConfig((*structpb.Struct)(nil), func(ctx context.Context, cfg any) (any, error) {
		return newHandler(ctx, cfg.(*structpb.Struct))
	}))
}

// errConfig names no value: every value here is a credential or an address.
var errConfig = errors.New("the outbound settings are not usable")

// outbound is one outbound of this package's own, as internal/link wrote it.
type outbound struct {
	Tag            string          `json:"tag"`
	Protocol       string          `json:"protocol"`
	Settings       json.RawMessage `json:"settings"`
	StreamSettings json.RawMessage `json:"streamSettings,omitempty"`
}

// Extracted is what Extract took out of a document.
type Extracted map[int]*structpb.Struct

// Extract returns the document with this package's outbounds replaced by
// blackholes, and what was replaced. A document with none, or one that is not
// plain JSON, comes back unchanged.
func Extract(configJSON []byte) ([]byte, Extracted, error) {
	var doc map[string]json.RawMessage
	var outbounds []json.RawMessage
	if json.Unmarshal(configJSON, &doc) != nil || json.Unmarshal(doc["outbounds"], &outbounds) != nil {
		return configJSON, nil, nil
	}
	found := Extracted{}
	for i, raw := range outbounds {
		var o outbound
		if json.Unmarshal(raw, &o) != nil {
			continue
		}
		switch o.Protocol {
		case "amneziawg", "tuic", "anytls",
			"shadowtls", "naive", "mieru", "juicity", "hysteria1", "dnstunnel", "ssr", "tor":
		default:
			continue
		}
		// Refused here, so that Validate says no before anything is changed
		// on the machine.
		if _, err := parse(o); err != nil {
			return nil, nil, err
		}
		settings, err := structpb.NewStruct(map[string]any{"outbound": string(raw)})
		if err != nil {
			return nil, nil, errConfig
		}
		found[i] = settings
		o.Protocol, o.Settings = "blackhole", json.RawMessage(`{}`)
		// The raw values were decoded from JSON just above.
		outbounds[i], _ = json.Marshal(o)
	}
	if len(found) == 0 {
		return configJSON, nil, nil
	}
	doc["outbounds"], _ = json.Marshal(outbounds)
	out, err := json.Marshal(doc)
	return out, found, err
}

// Install puts this package's configs into the loaded document. The engine's
// loader keeps outbounds in document order.
func (x Extracted) Install(cfg *core.Config) error {
	for i, settings := range x {
		value, err := proto.Marshal(settings)
		if err != nil || i >= len(cfg.Outbound) {
			return errConfig
		}
		cfg.Outbound[i].ProxySettings = &serial.TypedMessage{Type: serial.GetMessageType(settings), Value: value}
	}
	return nil
}
