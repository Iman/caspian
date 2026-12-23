// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

import "reflect"

// fields reads a decoded object (a sing-box outbound, a Clash proxy, a link's
// query) and remembers what it read, so that done can refuse whatever it did
// not. An importer that silently drops a detour or an obfuscation would
// connect differently from what the user pasted.
type fields struct {
	m    map[string]any
	used map[string]bool
	err  error
}

func newFields(m map[string]any) *fields {
	return &fields{m: m, used: map[string]bool{}}
}

func (f *fields) fail(err error) {
	if f.err == nil {
		f.err = err
	}
}

func (f *fields) take(key string) any {
	f.used[key] = true
	return f.m[key]
}

func (f *fields) str(key string) string {
	switch v := f.take(key).(type) {
	case nil:
		return ""
	case string:
		return v
	}
	f.fail(ErrBadSetting)
	return ""
}

// num reads a whole number: JSON gives float64 and YAML gives int.
func (f *fields) num(key string, max int) int {
	n := -1
	switch v := f.take(key).(type) {
	case nil:
		return 0
	case int:
		n = v
	case float64:
		if v == float64(int(v)) {
			n = int(v)
		}
	}
	if n < 0 || n > max {
		f.fail(ErrBadSetting)
		return 0
	}
	return n
}

func (f *fields) flag(key string) bool {
	switch v := f.take(key).(type) {
	case nil:
		return false
	case bool:
		return v
	}
	f.fail(ErrBadSetting)
	return false
}

// strs reads one string or a list of them.
func (f *fields) strs(key string) []string {
	switch v := f.take(key).(type) {
	case nil:
		return nil
	case string:
		return []string{v}
	case []any:
		out := make([]string, 0, len(v))
		for _, e := range v {
			s, ok := e.(string)
			if !ok {
				f.fail(ErrBadSetting)
			}
			out = append(out, s)
		}
		return out
	}
	f.fail(ErrBadSetting)
	return nil
}

// sub reads a nested object. An absent one reads as empty.
func (f *fields) sub(key string) *fields {
	switch v := f.take(key).(type) {
	case nil:
		return newFields(nil)
	case map[string]any:
		return newFields(v)
	}
	f.fail(ErrBadSetting)
	return newFields(nil)
}

func (f *fields) has(key string) bool { return f.m[key] != nil }

// ignore marks keys that change neither security nor routing.
func (f *fields) ignore(keys ...string) {
	for _, k := range keys {
		f.used[k] = true
	}
}

// done reports the first bad value, then any key nothing read that says
// something. An empty value, false, zero and {"enabled": false} say nothing.
func (f *fields) done() error {
	if f.err != nil {
		return f.err
	}
	for k, v := range f.m {
		if !f.used[k] && !unset(v) {
			return ErrUnsupportedSetting
		}
	}
	return nil
}

func unset(v any) bool {
	if m, ok := v.(map[string]any); ok {
		on, has := m["enabled"]
		return len(m) == 0 || has && on == false
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Slice:
		return r.Len() == 0
	}
	return r.IsZero()
}

// tlsProfile is the TLS a tuic or anytls profile asks for.
type tlsProfile struct {
	ServerName  string
	ALPN        []string
	Insecure    bool
	CertSHA256  string
	Fingerprint string
}

// stream writes it as engine stream settings. Insecure is carried as the
// engine's allowInsecure, exactly as a hysteria2 or trojan link carries it, so
// the engine refuses it in the same words.
func (p tlsProfile) stream() map[string]any {
	t := map[string]any{}
	if p.ServerName != "" {
		t["serverName"] = p.ServerName
	}
	if len(p.ALPN) != 0 {
		t["alpn"] = p.ALPN
	}
	if p.Insecure {
		t["allowInsecure"] = true
	}
	if p.CertSHA256 != "" {
		t["pinnedPeerCertSha256"] = p.CertSHA256
	}
	if p.Fingerprint != "" {
		t["fingerprint"] = p.Fingerprint
	}
	return map[string]any{"security": "tls", "tlsSettings": t}
}
