// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package engine

import (
	"errors"

	xserial "github.com/xtls/xray-core/common/serial"
	"github.com/xtls/xray-core/transport/internet/reality"
	"github.com/xtls/xray-core/transport/internet/tls"
	"github.com/xtls/xray-core/transport/internet/xdrive"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// internal/link refuses a pasted config that names a file on this computer.
// This is the same rule applied to what the engine's own loader made of the
// document, wherever in it a transport or security config sits.

var errLocalFile = errors.New("a config must not name a file on this computer")

func namesLocalFile(m proto.Message) bool {
	switch c := m.(type) {
	case *xserial.TypedMessage:
		inner, err := c.GetInstance()
		// What cannot be opened cannot be checked.
		return err != nil || namesLocalFile(inner)
	case *tls.Config:
		if c.MasterKeyLog != "" && c.MasterKeyLog != "none" {
			return true
		}
	case *reality.Config:
		if c.MasterKeyLog != "" && c.MasterKeyLog != "none" {
			return true
		}
	case *tls.Certificate:
		if c.CertificatePath != "" || c.KeyPath != "" {
			return true
		}
	case *xdrive.Config:
		if c.Service == "local" {
			return true
		}
	}
	found := false
	m.ProtoReflect().Range(func(f protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		switch {
		case f.IsMap():
			if f.MapValue().Kind() == protoreflect.MessageKind {
				v.Map().Range(func(_ protoreflect.MapKey, v protoreflect.Value) bool {
					found = found || namesLocalFile(v.Message().Interface())
					return !found
				})
			}
		case f.Kind() != protoreflect.MessageKind:
		case f.IsList():
			for i := 0; i < v.List().Len() && !found; i++ {
				found = namesLocalFile(v.List().Get(i).Message().Interface())
			}
		default:
			found = namesLocalFile(v.Message().Interface())
		}
		return !found
	})
	return found
}
