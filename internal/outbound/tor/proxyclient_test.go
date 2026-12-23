// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import "golang.org/x/net/proxy"

func socksConnect(server, user, pass, dest string) error {
	var auth *proxy.Auth
	if user != "" {
		auth = &proxy.Auth{User: user, Password: pass}
	}
	d, err := proxy.SOCKS5("tcp", server, auth, proxy.Direct)
	if err != nil {
		return err
	}
	c, err := d.Dial("tcp", dest)
	if err != nil {
		return err
	}
	return c.Close()
}
