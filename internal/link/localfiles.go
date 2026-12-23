// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

import (
	"bytes"
	"encoding/json"
	"strings"
)

// A pasted config must not name a file on this computer, or ask the engine to
// accept connections. The engine runs with administrator rights.
//
// The check reads the JSON itself, at every depth, because parts of a stream
// are kept raw and decoded only later by the engine. It reads keys as the
// decoder does: escapes resolved, case ignored, and every repeat of a key.
// A key outside ASCII is refused, because the decoder also folds some such
// letters onto ASCII ones.

// checkLocalUse refuses raw, which must be valid JSON, if it uses this
// computer in one of those ways.
func checkLocalUse(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	return checkLocalValue(dec, "", "")
}

// checkLocalValue reads the next value, found under key in the object that was
// itself under parent. The members of an array count as being under its key.
func checkLocalValue(dec *json.Decoder, parent, key string) error {
	token, err := dec.Token()
	if err != nil {
		return ErrNoLink
	}
	switch v := token.(type) {
	case json.Delim:
		for dec.More() {
			under, name := parent, key
			if v == '{' {
				k, err := dec.Token()
				if err != nil {
					return ErrNoLink
				}
				under, name = key, k.(string)
				if strings.IndexFunc(name, func(r rune) bool { return r > 0x7f }) >= 0 {
					return ErrUnsupportedSetting
				}
			}
			if err := checkLocalValue(dec, under, name); err != nil {
				return err
			}
		}
		if _, err := dec.Token(); err != nil { // the closing bracket
			return ErrNoLink
		}
	case string:
		if namesLocal(parent, key, v) {
			return ErrUnsupportedSetting
		}
	case bool:
		// Asks the router to open a port towards this computer.
		if v && is(parent, "portMapping") && is(key, "enabled") {
			return ErrUnsupportedSetting
		}
	}
	return nil
}

func is(key, name string) bool { return strings.EqualFold(key, name) }

// namesLocal reports whether a text value is one the box refuses. An empty
// value means nothing: panels write empty fields.
func namesLocal(parent, key, value string) bool {
	switch {
	case value == "":
		return false
	case is(key, "masterKeyLog"):
		return value != "none"
	case is(key, "certificateFile"), is(key, "keyFile"):
		return true
	// An xdrive stream that keeps its data in a folder here.
	case is(parent, "xdriveSettings") && is(key, "service"):
		return is(value, "local")
	// A rule list taken from a named data file.
	case is(key, "blockedSourceIPs"), is(key, "allowedSourceIPs"):
		return strings.HasPrefix(strings.TrimLeft(value, "!"), "ext")
	// A reverse tunnel lets the server open connections into this network.
	case is(parent, "reverse") && is(key, "tag"):
		return true
	}
	return false
}
