// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package link

import (
	"errors"
	"fmt"
)

// The errors in this package are written to be shown to a non-technical user
// and to be safe to write to a log file.
//
// Why they never carry the offending value: the material this package handles
// is exactly the material that must not be logged, and the layers below format
// it into their errors. Read in the source rather than assumed:
//
//   - github.com/xtls/xray-core/infra/conf/transport_internet.go:944 formats
//     `invalid "password": ` with the REALITY public key, and :958 formats
//     `invalid "mldsa65Verify": ` with the post-quantum key. These reach a
//     caller of Build.
//   - third_party/libxray-share/parse_share.go:169 formats "unsupported
//     shadowsocks link password: %s" with the DECODED userinfo, and :290 does
//     the same for socks. Today these do not reach a caller, because
//     parsePlainShareLines drops every per-line error at parse_share.go:102-103
//     and :107-109 and reports only "no valid outbound found". That is a property of the
//     vendored code as it stands, not a promise, and it is one edit away from
//     changing.
//   - what does reach a caller from the parser is a base64 or YAML error that
//     quotes the start of the pasted text.
//
// So this package never wraps an error raised below it. It classifies the
// failure and states it in its own words. That loses some diagnostic detail on
// purpose; the alternative is a panel that prints the user's key when they
// mistype it.
var (
	ErrUDPOverTCP = errors.New("this engine cannot carry Shadowsocks UDP over TCP")
	ErrLegacyHop  = errors.New("this profile uses the old QUIC hopping format. Import a Hysteria2 link with its port range instead")
	ErrScript     = errors.New("this box does not accept scripts in proxy settings")

	// ErrEmpty means nothing usable was pasted.
	//
	// This has to be checked here rather than relied on from below: the
	// vendored parser returns (config with zero outbounds, nil error) for
	// empty input. Measured 2026-08-30, and the path is
	// ConvertShareLinksToXrayJson -> tryParseEncodedOrClash ->
	// tryToParseClashYaml, where yaml.Unmarshal of "" into ClashYaml
	// succeeds with no proxies (third_party/libxray-share/clash_meta.go:134-152).
	ErrEmpty = errors.New("nothing was pasted")

	// ErrUnsupportedScheme means the link type is not one this box can use.
	ErrUnsupportedScheme = errors.New("this kind of link is not supported")

	// ErrNoLink means the text was not empty but held no usable link.
	ErrNoLink = errors.New("nothing in the pasted text was a proxy link this box understands")

	// ErrBadUUID means the user id is not a well-formed UUID. See validate.go
	// for why this must be checked here and cannot be left to the engine.
	ErrBadUUID = errors.New("the id in this link is not a valid UUID")

	// ErrBadAddress means the server address was missing or unusable.
	ErrBadAddress = errors.New("the link has no server address")

	// ErrBadPort means the server port was missing or zero.
	ErrBadPort = errors.New("the link has no usable server port")

	// ErrBadReality means a REALITY parameter is present but malformed.
	ErrBadReality = errors.New("a REALITY setting in this link is malformed")

	// ErrUnsupportedTransport means the transport named by the link is one the
	// engine no longer carries.
	ErrUnsupportedTransport = errors.New("this link uses a transport the engine no longer supports")

	// ErrNoProxyOutbound means a pasted xray JSON config has no outbound in a
	// protocol this box can use as its proxy. Its other outbounds (freedom,
	// blackhole, dns) are not proxies, and a config whose "proxy" is a
	// freedom outbound sends traffic straight out rather than to a server.
	ErrNoProxyOutbound = errors.New("the pasted config has no proxy server this box can use")

	// ErrChainedOutbound means the proxy outbound in a pasted xray JSON config
	// dials through another outbound, by sockopt.dialerProxy or
	// proxySettings.tag. This box carries exactly one outbound from what was
	// pasted, and the tag it points at would otherwise resolve against this
	// box's own outbounds. See xrayjson.go, checkChain.
	ErrChainedOutbound = errors.New("the proxy in this config is chained through another outbound, which this box does not carry; " +
		"put a fragment setting in the proxy's own streamSettings.finalmask instead")

	// ErrManyServers means a vnext or servers list names more than one server,
	// or one server with more than one user. The engine refuses that shape
	// itself (infra/conf/vless.go:260-269 and the same check in vmess.go,
	// trojan.go, shadowsocks.go and socks.go); this says so before it gets
	// there, in words that name no value.
	ErrManyServers = errors.New("the proxy in this config lists more than one server or user; this box uses exactly one")

	// ErrBadKey means a WireGuard key is missing or is not 32 bytes.
	ErrBadKey = errors.New("a WireGuard key in this config is missing or is not a valid key")

	// ErrManyPeers means a WireGuard profile names more than one peer.
	ErrManyPeers = errors.New("this WireGuard config lists more than one peer; this box uses exactly one")

	// ErrNotFullRoute means a WireGuard profile routes only part of the
	// internet through the server.
	ErrNotFullRoute = errors.New("this WireGuard config does not send all traffic through the server")

	// ErrUnsupportedSetting means the config asks for something this box
	// would have to drop, which would change how or where it connects.
	ErrUnsupportedSetting = errors.New("this config uses a setting this box does not support")

	// ErrBadSetting means a value is missing or has the wrong shape.
	ErrBadSetting = errors.New("a setting in this config is missing or malformed")

	// ErrSnowflake means a Tor bridge line names the Snowflake transport,
	// which the Tor method here does not run.
	ErrSnowflake = fmt.Errorf("%w: Caspian does not support Snowflake bridges; use an obfs4, webtunnel, meek_lite or plain bridge", ErrBadSetting)
)
