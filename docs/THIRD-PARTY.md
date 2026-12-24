[English](THIRD-PARTY.md) · [فارسی](THIRD-PARTY.fa.md) · [Русский](../README.ru.md) · [中文](../README.zh.md)

# Third-party code and credits

[NOTICE](../NOTICE) lists Caspian's linked libraries and distribution files.
Each upstream component keeps its own license.
Caspian's AGPL terms do not replace those upstream notices.

## SNI spoofing

The primary code and idea come from **[patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing)**.
Caspian reviewed commit `13b78cf7e073f38d9cadcff542faf4a00b0a6de2`.
The ClientHello template and handshake algorithm inform `internal/snispoof`.
Caspian's changes add Go integration, validation, connection ownership, resource limits, rollback, and tests.

The derived source files retain GPL-3.0-only notices.
The complete [upstream GPL license](../third_party/sni-spoofing/LICENSE.txt) and [attribution](../third_party/sni-spoofing/README.md) remain in the repository.
GPLv3 section 13 permits combination with AGPLv3 code while each part retains its own terms.
Distributors must preserve notices, mark changes, and provide corresponding source under the applicable licenses.
Credit does not imply endorsement by the upstream authors.

Windows x64 uses **[WinDivert](https://github.com/basil00/WinDivert/tree/v2.2.2)** by Basil (basil00) and contributors.
Caspian selects LGPL-3.0 from its dual license.
The installer contains the unmodified driver and DLL, complete license bundle, attribution, and source archive for v2.2.2.
See [WinDivert distribution details](../third_party/windivert/README.md).
Windows ARM64 does not include WinDivert and cannot use this SNI feature.

## Ideas and acknowledgements

Caspian also credits the authors and contributors of these projects for ideas and implementation comparisons that informed its SNI work.
Their code and executables are not bundled.

| Project | Reviewed revision | License and use |
| --- | --- | --- |
| [selfishblackberry177/sni-spoof](https://github.com/selfishblackberry177/sni-spoof) | `a0d68c6627e0898cf13176e322420743f69d894f` | No license file found; comparison only |
| [ValdikSS/GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI) | `f593a276f9ec753889f80208c6a7c5cf455df94a` | Apache-2.0; strategy reference |
| [bol-van/zapret](https://github.com/bol-van/zapret) | `87e058624c72863db53bdaf7fb6f16576dddb6ab` | MIT; strategy and diagnostic reference |
| [Floxu1/UAC-SNI-Spoofer-Android](https://github.com/Floxu1/UAC-SNI-Spoofer-Android) | `c68e350f5f9e9cff308c289db261d7c5d034efa2` | No top-level app license found; ideas only |
| [therealaleph/sni-spoofing-rust](https://github.com/therealaleph/sni-spoofing-rust) | `d2956025c31d96f0f0a341af4f1a8eda204857c7` | Declares MIT; GPL template provenance needs clarification; no code copied |


## Connection methods

The methods added in v0.3.0 use these sources.
[NOTICE](../NOTICE) lists every linked module.
The program also contains the Go runtime and standard library (BSD-3-Clause, The Go Authors).

| Method | Source and version | Licence | Copyright |
| --- | --- | --- | --- |
| WireGuard | [wireguard-go](https://github.com/WireGuard/wireguard-go) `v0.0.0-20250521234502-f333402bd9cb`, through Xray-core | MIT | WireGuard LLC |
| AmneziaWG | [amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go) `v1.0.4` | MIT | WireGuard LLC |
| TUIC v5, Hysteria 1 | [sing-quic](https://github.com/sagernet/sing-quic) `v0.7.1`, [sing](https://github.com/sagernet/sing) `v0.9.6` | GPL-3.0-or-later | 2022 nekohasekai |
| TUIC v5, Hysteria 1 | [quic-go (sagernet)](https://github.com/SagerNet/quic-go) `v0.61.0-sing-box-mod.6` | MIT | 2016 quic-go authors, Google |
| AnyTLS | [sing-anytls](https://github.com/anytls/sing-anytls) `v0.0.13` | GPL-3.0-or-later | 2025 anytls |
| ShadowTLS | [sing-shadowtls](https://github.com/sagernet/sing-shadowtls) `v0.2.1`, [sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks) `v0.2.9` | GPL-3.0-or-later | 2022 nekohasekai |
| Mieru | [mieru](https://github.com/enfein/mieru) `v3.41.0` | GPL-3.0-or-later | mieru authors |
| ShadowsocksR | [mihomo](https://github.com/MetaCubeX/mihomo) `v1.19.35` | GPL-3.0 | None named in its licence file |
| DNS (dnstt, VayDNS) | [VayDNS](https://github.com/net2share/vaydns) `v0.2.8`, a fork of dnstt by David Fifield | CC0-1.0 | Public domain dedication |
| DNS (dnstt, VayDNS) | [kcp-go](https://github.com/xtaci/kcp-go) `v5.6.61`, [smux](https://github.com/xtaci/smux) `v1.5.50` | MIT | xtaci |
| DNS (dnstt, VayDNS) | [noise](https://github.com/flynn/noise) `v1.1.0` | BSD-3-Clause | 2015 Prime Directive, Inc. |
| Juicity | Parts adapted from [juicity](https://github.com/juicity/juicity) `v0.5.0`, [daeuniverse/outbound](https://github.com/daeuniverse/outbound) `c607702d1c85` | AGPL-3.0-only | 2023 juicity; 2022-2024 daeuniverse Organization |
| NaiveProxy | Caspian code, from the public [naiveproxy](https://github.com/klzgrad/naiveproxy) description; [uTLS](https://github.com/refraction-networking/utls) | AGPL-3.0-or-later; uTLS BSD-3-Clause | Iman Samizadeh; The Go Authors |
| Tor | Not included. The user installs it. | - | - |

## Other distributed components

The [share-link parser](../third_party/libxray-share/LICENSE) retains its MIT license.
Windows installers also contain official Wintun binaries and self-contained .NET helpers.
Their notices remain under [third_party](../third_party) and are installed beside the application.
The Go Wintun binding is an MIT runtime dependency on Windows.

## Licence texts in each package

[THIRD-PARTY-LICENSES.txt](../THIRD-PARTY-LICENSES.txt) holds the version, source, copyright lines and licence text of every component.

- Windows: `THIRD-PARTY-LICENSES.txt`, `LICENSE.txt` and `NOTICE.txt` in `C:\Program Files\Caspian`.
- macOS: the same three files on the disk image and in `Caspian.app/Contents/Resources`.
- Linux: `THIRD-PARTY-LICENSES.txt`, `LICENSE` and `NOTICE` in `/usr/local/share/doc/caspian/`. `caspian licenses` prints the texts.

The adapted Juicity code, in `internal/outbound/juicity/juicity.go`, is AGPL-3.0-only.
The hotspot helper, `caspian-tethering`, has an additional permission under section 7 of the AGPL for `Microsoft.Windows.SDK.NET.dll` and `WinRT.Runtime.dll`. Those two files keep Microsoft's terms. [NOTICE](../NOTICE) has the text of the permission.

<!-- Caspian guide navigation -->

Caspian guides: [setup and supported protocols](../README.md) · [SNI spoofing for DPI circumvention: setup and limits](SNI.md).
