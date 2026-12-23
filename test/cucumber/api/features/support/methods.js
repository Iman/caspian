// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh
//
// One pasted text for each method and format added in the first wave, and the
// ones that must be refused. Every host is under .invalid and every key is 32
// bytes of one letter. The same file exists in the other suite, which shares
// nothing with this one.

'use strict';

const KEY = Buffer.from('k'.repeat(32)).toString('base64');
const UUID = '11111111-2222-4333-8444-555555555555';
const HOST = 'a.example.invalid';

function wireGuard(extra = '') {
  return '[Interface]\nPrivateKey = ' + KEY + '\nAddress = 10.66.0.2/32\n' + extra +
    '\n[Peer]\nPublicKey = ' + KEY + '\nAllowedIPs = 0.0.0.0/0\nEndpoint = ' + HOST + ':51820\n';
}

const SING_BOX = JSON.stringify({
  outbounds: [{ type: 'trojan', server: HOST, server_port: 443, password: 'not-a-real-password', tls: { enabled: true } }],
});
const SIP008 = JSON.stringify({
  version: 1,
  servers: [{ server: HOST, server_port: 8388, method: 'aes-256-gcm', password: 'not-a-real-password' }],
});

const PASTES = {
  'a WireGuard file': wireGuard(),
  'an AmneziaWG file': wireGuard('Jc = 4\nJmin = 40\nJmax = 70\n'),
  'a TUIC link': 'tuic://' + UUID + ':not-a-real-password@' + HOST + ':443',
  'an AnyTLS link': 'anytls://not-a-real-password@' + HOST + ':443',
  'a sing-box document': SING_BOX,
  'a SIP008 document': SIP008,
  'a WireGuard file with two peers': wireGuard() + '[Peer]\nPublicKey = ' + KEY + '\nAllowedIPs = 0.0.0.0/0\nEndpoint = b.example.invalid:1\n',
  'a WireGuard file with a truncated key': wireGuard().replace(KEY, KEY.slice(0, 20)),
  'a chained sing-box server': SING_BOX.replace('"server_port":443', '"server_port":443,"detour":"x"'),
  'a SIP008 server with a plugin': SIP008.replace('"server_port"', '"plugin":"obfs-local","server_port"'),
};

const b64url = (s) => Buffer.from(s).toString('base64url');
const SHADOWTLS = JSON.stringify({
  outbounds: [
    { type: 'shadowsocks', detour: 'st', method: 'aes-128-gcm', password: 'not-a-real-password' },
    { type: 'shadowtls', tag: 'st', server: HOST, server_port: 443, version: 3, password: 'not-a-real-password',
      tls: { enabled: true, server_name: 'www.example.com' } },
  ],
});
const HYSTERIA = 'hysteria://' + HOST + ':36712?auth=not-a-real-password&upmbps=10&downmbps=50';
const BRIDGES = 'obfs4 192.0.2.7:443 cert=aGVsbG8 iat-mode=0\nBridge 192.0.2.8:9001\n';
const DNS_TUNNEL = JSON.stringify({
  dnstunnel: { domain: 't.example.com', publicKey: '1'.repeat(64), transport: 'doh', resolver: 'https://' + HOST + '/dns-query' },
});

Object.assign(PASTES, {
  'a ShadowTLS sing-box pair': SHADOWTLS,
  'a NaiveProxy link': 'naive+https://user:not-a-real-password@' + HOST + ':443',
  'a mieru link': 'mierus://user:not-a-real-password@' + HOST + '?profile=p&port=2000&protocol=TCP',
  'a Juicity link': 'juicity://' + UUID + ':not-a-real-password@' + HOST + ':443',
  'a Hysteria 1 link': HYSTERIA,
  'a ShadowsocksR link': 'ssr://' + b64url(HOST + ':8388:origin:aes-256-cfb:plain:' + b64url('not-a-real-password')),
  'two Tor bridge lines': BRIDGES,
  'a DNS tunnel object': DNS_TUNNEL,
  'a ShadowTLS version 1 pair': SHADOWTLS.replace('"version":3', '"version":1'),
  'a NaiveProxy link without a password': 'naive+https://user@' + HOST + ':443',
  'a mieru link with an unknown setting': 'mierus://user:p@' + HOST + '?profile=p&port=2000&protocol=TCP&detour=x',
  'a Juicity link with a broken id': 'juicity://1111111:p@' + HOST + ':443',
  'a Hysteria 1 faketcp link': HYSTERIA + '&protocol=faketcp',
  'a ShadowsocksR link with an unknown cipher': 'ssr://' + b64url(HOST + ':8388:origin:aes-256-gcm:plain:' + b64url('p')),
  'a snowflake bridge line': 'snowflake 192.0.2.3:80 0123456789012345678901234567890123456789',
  'a DNS tunnel object without a key': DNS_TUNNEL.replace('1'.repeat(64), ''),
});

Object.assign(PASTES, {
  'an unencrypted VLESS link': 'vless://' + UUID + '@192.0.2.1:443?security=none&type=ws&encryption=none',
  'a VLESS link with TLS': 'vless://' + UUID + '@' + HOST + ':443?security=tls&type=ws&encryption=none',
});

// A kind learnt later between two that were always read. It is numbered after
// them, so the second radio is still the trojan server.
const MIXED = [
  'vless://' + UUID + '@' + HOST + ':443?security=tls&type=raw#alpha',
  'anytls://not-a-real-password@c.example.invalid:443#later',
  'trojan://not-a-real-password@b.example.invalid:443?security=tls&type=raw#beta',
].join('\n');

module.exports = { PASTES, MIXED };
