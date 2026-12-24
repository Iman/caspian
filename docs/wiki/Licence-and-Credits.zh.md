<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur)

</div>

<a id="licence-and-credits"></a>
# 许可证与致谢

[Caspian Wiki](https://github.com/Iman/caspian/wiki/Home.zh)

> 本指南的内容取自原有的 README。其中的测量结果保留原来的日期。这次移动文档不代表进行了新的测试。
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="licence"></a>
## 许可证

本程序采用 AGPL-3.0-or-later 许可证，并依据第 7 条附加三项条款。这三项均属于第 7 条允许的类型，且均不限制您可以对本软件进行的操作：在任何用户界面中保留版权声明、本署名以及对 Caspian 项目的可见引用；如果您修改了本软件，须将您的版本标明为已修改；不得使用作者或项目的名称进行宣传，包括以这些名称募集捐款、赞助或资助。许可证全文见 [`LICENSE`](https://github.com/Iman/caspian/blob/main/LICENSE)，附加条款见 [`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE)。

第三项条款只限制名称的使用，不限制其他任何事项。您仍可依据 AGPL 自由运行、研究、修改和再分发本软件，用于任何目的，包括商业目的。您不得做的是以作者的名义募集资金。

之所以采用 AGPL 而不是 GPL，是因为本程序通常作为供他人连接的服务运行，AGPL 第 13 条填补了普通 GPL 留下的缺口。之所以不采用宽松许可证，是因为程序文件静态链接了 GPL 第 3 版代码：`github.com/enfein/mieru`、`github.com/metacubex/mihomo`、`github.com/sagernet/sing`、`github.com/sagernet/sing-quic` 和 `github.com/anytls/sing-anytls`。因此，组合作品必须按 GPL 系列条款发布，不能采用 MIT 或 Apache-2.0。这些新的连接方式和配置格式包含在 v0.3.0 中。

<a id="built-on"></a>
## 基于的项目

Caspian 是围绕他人成果编写的少量代码。引擎是 xray-core，分享链接解析器来自 XTLS。这两个项目都没有为本项目背书。这里向它们致谢，是因为相关成果属于它们。

| 项目 | 许可证 | 在本程序中的用途 |
|---|---|---|
| [xray-core](https://github.com/xtls/xray-core) | MPL-2.0 | 代理引擎，链接在同一进程中，不作为单独程序运行 |
| [libXray](https://github.com/XTLS/libXray) | MIT | 分享链接解析器，源码收录在 `third_party/libxray-share/` 下 |
| [REALITY](https://github.com/xtls/reality) | MPL-2.0 | TLS 伪装传输 |
| [uTLS](https://github.com/refraction-networking/utls) | BSD-3-Clause | TLS 指纹模拟 |
| [quic-go](https://github.com/apernet/quic-go) | MIT | Hysteria2 所用的 QUIC 协议栈 |
| [sing](https://github.com/sagernet/sing), [sing-quic](https://github.com/sagernet/sing-quic), [sing-anytls](https://github.com/anytls/sing-anytls) | GPL-3.0-or-later | TUIC v5、Hysteria 1 和 AnyTLS，也是本项目采用 copyleft 许可证的原因 |
| [amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go) | MIT | AmneziaWG |
| [wireguard-go](https://github.com/WireGuard/wireguard-go) | MIT | WireGuard |
| [Go](https://go.dev/) | BSD-3-Clause | 程序内部的 Go 运行时和标准库 |
| [quic-go (sagernet)](https://github.com/SagerNet/quic-go) | MIT | TUIC 所用的 QUIC 协议栈 |
| [mieru](https://github.com/enfein/mieru) | GPL-3.0-or-later | Mieru |
| [mihomo](https://github.com/MetaCubeX/mihomo) | GPL-3.0 | ShadowsocksR |
| [sing-shadowtls](https://github.com/sagernet/sing-shadowtls), [sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks) | GPL-3.0-or-later | ShadowTLS |
| [vaydns](https://github.com/net2share/vaydns) | CC0-1.0 | DNS (dnstt, VayDNS) |
| [kcp-go](https://github.com/xtaci/kcp-go), [smux](https://github.com/xtaci/smux) | MIT | DNS (dnstt, VayDNS) |
| [juicity](https://github.com/juicity/juicity) v0.5.0，Copyright (c) 2023 juicity | AGPL-3.0 | Juicity |
| [daeuniverse/outbound](https://github.com/daeuniverse/outbound) c607702d1c85，Copyright (c) 2022-2024 daeuniverse Organization | AGPL-3.0 | Juicity |
| [netlink](https://github.com/vishvananda/netlink) | Apache-2.0 | 网络接口、地址和路由 |
| [miekg/dns](https://github.com/miekg/dns) | BSD-3-Clause | DNS 报文处理 |
| [gorilla/websocket](https://github.com/gorilla/websocket) | BSD-2-Clause | WebSocket 传输 |
| [Wintun](https://www.wintun.net/) | Wintun Prebuilt Binaries License | Windows 上经过签名的 `wintun.dll` 隧道驱动 |
| [.NET 运行时和 Windows Forms](https://github.com/dotnet/runtime) | MIT；部分文件适用 .NET Library License | 独立部署的 Windows 辅助程序和托盘应用的运行时 |
| `System.ServiceProcess.ServiceController` | MIT | `CaspianControl.exe` 中的 Windows 服务控制 |

Windows 安装包中包含 `wintun.dll`。在 Windows x64 上，SNI 构建还包含 WinDivert。Caspian 分发官方签名的 Wintun 0.14.1 二进制文件，未作任何修改。其许可证位于 [`third_party/wintun/PREBUILT-BINARIES-LICENSE.txt`](https://github.com/Iman/caspian/blob/main/third_party/wintun/PREBUILT-BINARIES-LICENSE.txt)，安装时会复制到 `C:\Program Files\Caspian\WINTUN-LICENSE.txt`。

`caspian-tethering.exe` 和 `CaspianControl.exe` 是独立部署的 .NET 程序。它们的 .NET 组件包含在可执行文件内部，而不是作为额外的 DLL 放在旁边。.NET 的许可证和声明位于 `third_party/dotnet/`。移动热点辅助程序 `caspian-tethering.exe` 随 Caspian 一起安装，其中包含来自 Windows SDK 投影的 `Microsoft.Windows.SDK.NET.dll` 和 `WinRT.Runtime.dll`。Microsoft 针对这些文件的条款允许将其作为程序的一部分再分发。

完整的许可证文本在 `THIRD-PARTY-LICENSES.txt` 中。Windows 将它与 `LICENSE.txt`、`NOTICE.txt` 一起安装到 `C:\Program Files\Caspian`。macOS 磁盘映像包含同样的三个文件，`Caspian.app` 则将它们放在 `Contents/Resources` 中。在 Linux 上，安装脚本把 `LICENSE`、`NOTICE` 和 `THIRD-PARTY-LICENSES.txt` 写入 `/usr/local/share/doc/caspian/`，`caspian licenses` 可打印这些文本。

`internal/outbound/juicity/juicity.go` 中改编自其他项目的 Juicity 代码仅按 AGPL-3.0-only 授权。热点辅助程序 `caspian-tethering` 依据 AGPL 第 7 条，对 `Microsoft.Windows.SDK.NET.dll` 和 `WinRT.Runtime.dll` 附有一项额外许可，这两个文件仍适用 Microsoft 的条款。

运行本程序的机器上还需要 `hostapd`、`dnsmasq`、`nftables`、`iw` 和 `iproute2`。它们作为单独的程序运行，并未链接进本程序，因此它们的许可证不影响本程序的许可证；但没有它们，Caspian 无法工作。

[`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE) 载有完整记录：程序文件中的每个模块、从各模块自身许可证文件中读出的许可证，以及兼容性分析。

<!-- SNI upstream credits -->

SNI 欺骗致谢：[patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing)（GPL-3.0），在 Windows x64 上另使用 WinDivert（LGPL-3.0）。
[第三方许可证、源码版本和致谢](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md)。

<a id="sni-idea-acknowledgements"></a>
## SNI 构想致谢

以下项目为 Caspian 的 SNI 功能提供了构想和实现对比参考，Caspian 在此向其作者和贡献者致谢。Caspian 不捆绑它们的代码和可执行文件。

- [selfishblackberry177/sni-spoof](https://github.com/selfishblackberry177/sni-spoof)：Go 语言 SNI 转发实现对比。
- [therealaleph/sni-spoofing-rust](https://github.com/therealaleph/sni-spoofing-rust)：Rust 语言 SNI 实现和功能对比。
- [bol-van/zapret](https://github.com/bol-van/zapret)：DPI 绕过策略和诊断。
- [ValdikSS/GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI)：DPI 绕过策略。
- [Floxu1/UAC-SNI-Spoofer-Android](https://github.com/Floxu1/UAC-SNI-Spoofer-Android)：Android 上的 SNI 集成构想。

经改编的代码保留其上游许可证和声明。构想致谢并不授予复制代码的许可，也不表示对方认可。已审阅的版本、许可证和使用范围见[第三方致谢](https://github.com/Iman/caspian/wiki/Third-Party-Credits.zh)。

<!-- Caspian guide navigation -->

Caspian 指南：[安装设置与支持的协议](https://github.com/Iman/caspian/wiki/Home.zh) · [用 SNI 欺骗绕过 DPI：设置与限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。

[WinDivert, Basil (basil00)](https://github.com/basil00/WinDivert/tree/v2.2.2)：Windows x64，LGPL-3.0。


<!-- English-source-sha256: e0b8888795b2f111168e7ff666d10a0a8e852355f6c8df8d114344aa753f2f75 -->
