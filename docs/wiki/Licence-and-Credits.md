<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur)

</div>

# Licence and credits



[Caspian wiki](https://github.com/Iman/caspian/wiki/Home)

> This guide comes from the existing README. Its measurements retain their original dates; this documentation move does not report a new test run.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

## Licence

AGPL-3.0-or-later, with three additional terms under section 7. All three are of
a kind section 7 permits and none restricts what you may do with the software:
preserve the copyright notice, this attribution and a visible reference to the
Caspian project in any user interface; mark your version as changed if you
modify it; and do not use the authors' or the project's names for publicity,
which includes soliciting donations, sponsorship or grants in those names. The
full text is in [`LICENSE`](https://github.com/Iman/caspian/blob/main/LICENSE) and the terms are in [`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE).

That third term restricts the use of NAMES and nothing else. You remain free to
run, study, modify and redistribute the software under the AGPL, for any
purpose including a commercial one. What you may not do is raise money in the
authors' name.

The AGPL rather than the GPL, because this program is normally operated as a
service other people connect to, and section 13 closes the gap the plain GPL
leaves. Not a permissive licence, because the binary statically links
GPL version 3 code: `github.com/enfein/mieru`, `github.com/metacubex/mihomo`, `github.com/sagernet/sing`,
`github.com/sagernet/sing-quic` and `github.com/anytls/sing-anytls`. So the
combined work must be on GPL-family terms, and MIT or Apache-2.0 are not
available for it. The new methods and formats are in v0.3.0.

## Built on

Caspian is a small amount of code around other people's work. The engine is
xray-core, and the share-link parser is XTLS's. Neither project endorses this
one; they are credited because the work is theirs.

| Project | Licence | What it does here |
|---|---|---|
| [xray-core](https://github.com/xtls/xray-core) | MPL-2.0 | The proxy engine, linked in-process rather than run as a separate program |
| [libXray](https://github.com/XTLS/libXray) | MIT | The share-link parser, vendored under `third_party/libxray-share/` |
| [REALITY](https://github.com/xtls/reality) | MPL-2.0 | The TLS camouflage transport |
| [uTLS](https://github.com/refraction-networking/utls) | BSD-3-Clause | TLS fingerprint mimicry |
| [quic-go](https://github.com/apernet/quic-go) | MIT | The QUIC stack Hysteria2 runs on |
| [sing](https://github.com/sagernet/sing), [sing-quic](https://github.com/sagernet/sing-quic), [sing-anytls](https://github.com/anytls/sing-anytls) | GPL-3.0-or-later | TUIC v5, Hysteria 1 and AnyTLS, and the reason this project is copyleft |
| [amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go) | MIT | AmneziaWG |
| [wireguard-go](https://github.com/WireGuard/wireguard-go) | MIT | WireGuard |
| [Go](https://go.dev/) | BSD-3-Clause | The Go runtime and standard library inside the program |
| [quic-go (sagernet)](https://github.com/SagerNet/quic-go) | MIT | The QUIC stack TUIC runs on |
| [mieru](https://github.com/enfein/mieru) | GPL-3.0-or-later | Mieru |
| [mihomo](https://github.com/MetaCubeX/mihomo) | GPL-3.0 | ShadowsocksR |
| [sing-shadowtls](https://github.com/sagernet/sing-shadowtls), [sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks) | GPL-3.0-or-later | ShadowTLS |
| [vaydns](https://github.com/net2share/vaydns) | CC0-1.0 | DNS (dnstt, VayDNS) |
| [kcp-go](https://github.com/xtaci/kcp-go), [smux](https://github.com/xtaci/smux) | MIT | DNS (dnstt, VayDNS) |
| [juicity](https://github.com/juicity/juicity) v0.5.0, Copyright (c) 2023 juicity | AGPL-3.0 | Juicity |
| [daeuniverse/outbound](https://github.com/daeuniverse/outbound) c607702d1c85, Copyright (c) 2022-2024 daeuniverse Organization | AGPL-3.0 | Juicity |
| [netlink](https://github.com/vishvananda/netlink) | Apache-2.0 | Interfaces, addresses and routes |
| [miekg/dns](https://github.com/miekg/dns) | BSD-3-Clause | DNS message handling |
| [gorilla/websocket](https://github.com/gorilla/websocket) | BSD-2-Clause | The WebSocket transport |
| [Wintun](https://www.wintun.net/) | Wintun Prebuilt Binaries License | The signed `wintun.dll` tunnel driver on Windows |
| [.NET runtime and Windows Forms](https://github.com/dotnet/runtime) | MIT; some files .NET Library License | The self-contained Windows helper and tray app runtime |
| `System.ServiceProcess.ServiceController` | MIT | Windows service control from `CaspianControl.exe` |

The Windows installation includes `wintun.dll`. The SNI build also includes WinDivert on Windows x64.
Caspian distributes the official signed Wintun 0.14.1 binary without changes.
Its license is in
[`third_party/wintun/PREBUILT-BINARIES-LICENSE.txt`](https://github.com/Iman/caspian/blob/main/third_party/wintun/PREBUILT-BINARIES-LICENSE.txt) and is copied to
`C:\Program Files\Caspian\WINTUN-LICENSE.txt` during installation.

`caspian-tethering.exe` and `CaspianControl.exe` are self-contained .NET
programs. Their .NET components are inside the executable files, not beside
them as extra DLLs. The .NET license and notices are in `third_party/dotnet/`.
The Mobile Hotspot helper, `caspian-tethering.exe`, is installed
with Caspian and contains `Microsoft.Windows.SDK.NET.dll` and `WinRT.Runtime.dll` from the
Windows SDK projection. Microsoft's terms for these files allow redistribution
as part of a program.

The full licence texts are in `THIRD-PARTY-LICENSES.txt`. Windows installs it with `LICENSE.txt` and `NOTICE.txt` in `C:\Program Files\Caspian`. The macOS disk image holds the same three files, and `Caspian.app` holds them in `Contents/Resources`. On Linux, the installer writes `LICENSE`, `NOTICE` and `THIRD-PARTY-LICENSES.txt` to `/usr/local/share/doc/caspian/`, and `caspian licenses` prints the texts.

The Juicity code that is adapted from other projects, in `internal/outbound/juicity/juicity.go`, is AGPL-3.0-only. The hotspot helper, `caspian-tethering`, has an additional permission under section 7 of the AGPL for `Microsoft.Windows.SDK.NET.dll` and `WinRT.Runtime.dll`, which keep Microsoft's terms.

It also needs `hostapd`, `dnsmasq`, `nftables`, `iw` and `iproute2` on the
machine. Those run as separate programs rather than being linked, so their
licences do not affect this one, but the appliance is nothing without them.

[`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE) carries the full record: every module in the binary, the licence read
from its own licence file, and the compatibility reasoning.



<!-- SNI upstream credits -->

SNI spoofing credits: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0), with WinDivert (LGPL-3.0) on Windows x64.
[Third-party licenses, source versions, and credits](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md).

## SNI idea acknowledgements

Caspian also credits the authors and contributors of these projects for ideas and implementation comparisons that informed its SNI work.
Their code and executables are not bundled.

- [selfishblackberry177/sni-spoof](https://github.com/selfishblackberry177/sni-spoof): Go SNI forwarding comparison.
- [therealaleph/sni-spoofing-rust](https://github.com/therealaleph/sni-spoofing-rust): Rust SNI implementation and feature comparison.
- [bol-van/zapret](https://github.com/bol-van/zapret): DPI circumvention strategies and diagnostics.
- [ValdikSS/GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI): DPI circumvention strategies.
- [Floxu1/UAC-SNI-Spoofer-Android](https://github.com/Floxu1/UAC-SNI-Spoofer-Android): Android SNI integration ideas.

Adapted code retains its upstream license and notices.
Idea acknowledgements do not grant permission to copy code or imply endorsement.
See [third-party credits](https://github.com/Iman/caspian/wiki/Third-Party-Credits) for reviewed versions, licenses, and the scope of use.

<!-- Caspian guide navigation -->

Caspian guides: [setup and supported protocols](https://github.com/Iman/caspian/wiki/Home) · [SNI spoofing for DPI circumvention: setup and limits](https://github.com/Iman/caspian/wiki/SNI-Spoofing).

[WinDivert, Basil (basil00)](https://github.com/basil00/WinDivert/tree/v2.2.2): Windows x64, LGPL-3.0.
