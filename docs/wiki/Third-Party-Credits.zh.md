<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Third-Party-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Third-Party-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Third-Party-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Third-Party-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Third-Party-Credits.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Third-Party-Credits.tr) | [اردو](https://github.com/Iman/caspian/wiki/Third-Party-Credits.ur)

</div>

<a id="third-party-code-and-credits"></a>
# 第三方代码与致谢

[NOTICE](https://github.com/Iman/caspian/blob/main/NOTICE) 列出了 Caspian 链接的库和分发的文件。每个上游组件保留其自身的许可证。Caspian 的 AGPL 条款不取代这些上游声明。

<a id="sni-spoofing"></a>
## SNI 欺骗

主要的代码和构想来自 **[patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing)**。Caspian 审阅了提交 `13b78cf7e073f38d9cadcff542faf4a00b0a6de2`。`internal/snispoof` 参考了其中的 ClientHello 模板和握手算法。Caspian 所做的修改增加了 Go 集成、校验、连接归属管理、资源限制、回退和测试。

派生的源文件保留 GPL-3.0-only 声明。完整的[上游 GPL 许可证](https://github.com/Iman/caspian/blob/main/third_party/sni-spoofing/LICENSE.txt)和[署名说明](https://github.com/Iman/caspian/blob/main/third_party/sni-spoofing/README.md)保留在代码库中。GPLv3 第 13 条允许与 AGPLv3 代码组合，各部分保留各自的条款。分发者必须保留声明、标明修改，并依照适用的许可证提供对应的源代码。致谢并不表示上游作者认可本项目。

Windows x64 使用 Basil (basil00) 及贡献者开发的 **[WinDivert](https://github.com/basil00/WinDivert/tree/v2.2.2)**。Caspian 从其双重许可中选择 LGPL-3.0。安装程序包含未经修改的驱动和 DLL、完整的许可证集合、署名说明以及 v2.2.2 的源代码压缩包。参见 [WinDivert 分发详情](https://github.com/Iman/caspian/blob/main/third_party/windivert/README.md)。Windows ARM64 不包含 WinDivert，不能使用此 SNI 功能。

<a id="ideas-and-acknowledgements"></a>
## 构想与致谢

以下项目为 Caspian 的 SNI 功能提供了构想和实现对比参考，Caspian 在此向其作者和贡献者致谢。Caspian 不捆绑它们的代码和可执行文件。

| 项目 | 审阅的版本 | 许可证与用途 |
| --- | --- | --- |
| [selfishblackberry177/sni-spoof](https://github.com/selfishblackberry177/sni-spoof) | `a0d68c6627e0898cf13176e322420743f69d894f` | 未找到许可证文件；仅作对比参考 |
| [ValdikSS/GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI) | `f593a276f9ec753889f80208c6a7c5cf455df94a` | Apache-2.0；策略参考 |
| [bol-van/zapret](https://github.com/bol-van/zapret) | `87e058624c72863db53bdaf7fb6f16576dddb6ab` | MIT；策略和诊断参考 |
| [Floxu1/UAC-SNI-Spoofer-Android](https://github.com/Floxu1/UAC-SNI-Spoofer-Android) | `c68e350f5f9e9cff308c289db261d7c5d034efa2` | 未找到应用的顶层许可证；仅参考构想 |
| [therealaleph/sni-spoofing-rust](https://github.com/therealaleph/sni-spoofing-rust) | `d2956025c31d96f0f0a341af4f1a8eda204857c7` | 声明为 MIT；其中 GPL 模板的来源有待澄清；未复制任何代码 |

<a id="other-distributed-components"></a>
## 其他分发的组件

[分享链接解析器](https://github.com/Iman/caspian/blob/main/third_party/libxray-share/LICENSE)保留其 MIT 许可证。Windows 安装程序还包含官方 Wintun 二进制文件和独立部署的 .NET 辅助程序。它们的声明保存在 [third_party](https://github.com/Iman/caspian/blob/main/third_party) 下，并随应用一起安装。Go 的 Wintun 绑定库是 Windows 上的一个 MIT 运行时依赖项。

v0.3.0 新增的连接方式使用以下来源。[完整列表](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md)给出了每一项的版本和版权信息。

- WireGuard：[wireguard-go](https://github.com/WireGuard/wireguard-go)（MIT）
- AmneziaWG：[amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go)（MIT）
- TUIC v5、Hysteria 1：[sing-quic](https://github.com/sagernet/sing-quic)、[sing](https://github.com/sagernet/sing)（GPL-3.0-or-later）
- AnyTLS：[sing-anytls](https://github.com/anytls/sing-anytls)（GPL-3.0-or-later）
- ShadowTLS：[sing-shadowtls](https://github.com/sagernet/sing-shadowtls)、[sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks)（GPL-3.0-or-later）
- Mieru：[mieru](https://github.com/enfein/mieru)（GPL-3.0-or-later）
- ShadowsocksR：[mihomo](https://github.com/MetaCubeX/mihomo)（GPL-3.0）
- DNS (dnstt, VayDNS)：[VayDNS](https://github.com/net2share/vaydns)（CC0-1.0）
- Juicity：部分代码改编自 [juicity](https://github.com/juicity/juicity) 和 [daeuniverse/outbound](https://github.com/daeuniverse/outbound)（AGPL-3.0）
- NaiveProxy：Caspian 自己的代码，依据 [naiveproxy](https://github.com/klzgrad/naiveproxy) 的公开说明编写
- Tor：不包含在内，需要您自行安装。

<!-- Caspian guide navigation -->

Caspian 指南：[安装设置与支持的协议](https://github.com/Iman/caspian/wiki/Home.zh) · [用 SNI 欺骗绕过 DPI：设置与限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。


<!-- English-source-sha256: e0ffa8423ab28bef91c85065291feb03af19adac9e0cbc0472ee3331c835151a -->
