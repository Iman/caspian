// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh
//
// Package quiet stops the third-party libraries behind the outbound methods
// from writing anything. Import it for its effect from each package that links
// one of them.
package quiet

import (
	"io"

	// Its init points the shared logrus logger at standard output at debug
	// level. Importing it here makes that run before the line below.
	_ "github.com/metacubex/mihomo/log"
	"github.com/sirupsen/logrus"
)

func init() { logrus.SetOutput(io.Discard) }
