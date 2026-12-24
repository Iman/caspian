// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

// Package caspian carries the licence files, so that every binary does.
package caspian

import _ "embed"

//go:embed LICENSE
var License string

//go:embed NOTICE
var Notice string

// ThirdPartyLicenses is generated: go run ./scripts/gen-licences
//
//go:embed THIRD-PARTY-LICENSES.txt
var ThirdPartyLicenses string
