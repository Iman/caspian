<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/SNI-Spoofing) | [فارسی](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa) | [Русский](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ru) | [中文](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh) | [العربية](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/SNI-Spoofing.tr) | [اردو](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ur)

</div>

<a id="caspian-sni-spoofing-and-tls-splitting-for-dpi-circumvention"></a>
# Caspian 的 SNI 欺骗和 TLS 分片：绕过 DPI

本指南说明 Caspian 的三个可选反 DPI（绕过深度包检测）控制项：伪装服务器名、TCP 分片和 TLS 记录分片。

SNI 是 TLS 问候中的服务器名。此功能在真正的代理数据流之前，额外发送一个带伪装服务器名的问候。您导入的配置中真实的 TLS 或 REALITY 名称保持不变。导入配置中的 `sni` 值不会自动启用欺骗功能。

<a id="set-a-spoof-name"></a>
## 设置伪装名称

1. 在面板中保存您的代理配置。
2. 在仪表板上打开 **Anti-DPI (DPI circumvention)**（反 DPI，绕过深度包检测）。
3. 输入一个域名，例如做本地测试时输入 `cover.example.invalid`。
4. 保存设置。

请使用适合您实际网络的域名。示例域名无法解析。如果 Caspian 已开启，保存后它会用新设置重新连接。要停用欺骗功能，请清空该栏并保存。更换配置会清除伪装名称和两个分片设置。选择列表中的另一项或刷新订阅时，这些设置保留。

<a id="see-what-is-active"></a>
## 查看当前启用的项目

在仪表板上，只要保存了伪装名称或某项分片设置，该部分的标题就显示 “Anti-DPI (DPI circumvention): on”（已开启），否则显示 “: off”（已关闭）。Caspian 处于连接状态时，状态下方有一行列出正在生效的项目：伪装名称、TCP 分片、TLS 记录分片。没有开启任何项目时，或 Caspian 处于关闭状态时，不显示该行。

<a id="independent-tcp-split-and-tls-record-split"></a>
## 独立的 TCP 分片和 TLS 记录分片

打开已保存配置旁边的 **Anti-DPI (DPI circumvention)**：

- **Fake server name**（伪装服务器名）：留空则关闭 SNI 欺骗。
- **TCP split**（TCP 分片）：分两次写入发送首个 TLS 问候，分割位置在 SNI 主机名中部附近。
- **TLS-record split**（TLS 记录分片）：在该位置把 TLS 问候记录分成两部分，不改变握手内容。

三个选项互相独立，可以组合使用，也可以全部关闭。如果没有 SNI 扩展，分片位置在握手类型字段之后。TCP 分片只能尽力而为：分开写入并不能保证在每种操作系统和网络上都形成分开的数据包。TLS 记录分片会改变记录边界，在某些服务器或 CDN 上可能失败。目前两个分片选项都要求使用普通 TLS，协议为 VLESS、VMess 或 Trojan，并使用受支持的 IPv4 TCP 传输方式。REALITY 不启用分片，但仍可单独使用 SNI 欺骗。只分割首个 ClientHello，之后的应用数据照常转发。仅使用分片时，不需要 WinDivert、packet socket 或 BPF 访问权限。如果同时选择了 SNI 欺骗，必须先完成伪装数据包的确认，才会发送真正的问候。问候格式错误、不完整、过大或停滞时，连接会被关闭。Caspian 不会通过重试悄悄去掉已启用的选项。保存设置会使正在工作的隧道重新连接。更换配置会清除这三项选择。

状态文件中的字段是 `spoof_sni`、`tcp_split` 和 `tls_record_split`。升级版本 4 的状态文件时，保留其中的伪装名称，两个分片设置保持关闭。

<a id="state-compatibility"></a>
## 状态文件兼容性

此分支写入的状态文件格式为版本 5。旧版本程序会拒绝读取该文件，以防数据丢失。如果您可能需要退回旧版本，请在升级前备份状态文件。

<a id="limits"></a>
## 限制

本版本支持 IPv4 TCP 上的 VLESS、VMess 和 Trojan，包括 WebSocket、HTTPUpgrade 和 gRPC。不支持 Hysteria2、QUIC、SOCKS、Shadowsocks、XHTTP，也不支持只有 IPv6 地址的服务器。SOCKS 可能协商一个单独的 UDP 端点，这个 TCP 转发器无法覆盖它。Shadowsocks 的原生 UDP（包括隧道中的 DNS 流量）不能使用这个只处理 TCP 的转发器。转发器从检测到的服务器地址中选用第一个可用的 IPv4 地址。如果确认失败，它会关闭连接，不转发真正的数据流。它不会退回到普通连接。

这些控制项也不适用于 WireGuard、AmneziaWG、TUIC 或 AnyTLS，Caspian 会拒绝这样的组合。这些新的连接方式和配置格式包含在 v0.3.0 中。它们同样不适用于 NaiveProxy、ShadowTLS、Mieru、Juicity、Hysteria 1、ShadowsocksR、Tor 和 DNS 隧道。

在 Windows x64 上，SNI 欺骗需要本地安装程序构建中包含的 WinDivert 文件。Windows ARM64 不能使用 SNI 欺骗；仅分片模式不使用数据包后端。在 Linux 上，SNI 欺骗需要 packet socket 权限。在 macOS 上，需要对以太网类型接口上 BPF 设备的访问权限。这些资源由 Caspian 的特权服务持有，服务停止时关闭。

Windows 回环测试证明服务器收到的真实数据流没有被改变。它不能证明欺骗对您的网络运营商的过滤有效。Linux 和 macOS 构建还需要在目标系统上做实际数据包测试。

<a id="credits"></a>
## 致谢

主要的代码来源和构想来自 [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing)，采用 GPL-3.0 许可证。参见[第三方致谢](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md)。

<a id="dpi-bypass-sni-spoofing-and-security"></a>
## 绕过 DPI、SNI 欺骗与安全

<a id="is-caspian-dpi-safe"></a>
### Caspian 能安全应对 DPI 吗？

没有任何通用的抗 DPI 保证。可选的 SNI 欺骗试图影响过滤系统对最初 TCP 流量的读取方式。它不隐藏服务器 IP、流量大小或时间特征，网络运营商仍然可以阻断连接。Caspian 保持真实的 TLS 身份。如果欺骗确认失败，它会拒绝连接，而不是直接发送真实数据流。

<a id="does-caspian-include-goodbyedpi-or-zapret"></a>
### Caspian 是否包含 GoodbyeDPI 或 zapret？

不包含。[GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI) 和 [zapret](https://github.com/bol-van/zapret) 是研究参考，供将来可能采用的策略使用。主要的 SNI 代码和构想来自 [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing)，并保留了 GPL 署名。Caspian 不捆绑上述其他项目，也不声称其作者认可 Caspian。

<a id="does-a-config-with-sni-enable-dpi-bypass-automatically"></a>
### 带有 SNI 的配置会自动启用 DPI 绕过吗？

不会。导入的 SNI 是服务器的真实身份。要启用此模式，请另外设置可选的伪装名称。启用前请阅读 [SNI 设置与限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。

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

Caspian 指南：[安装设置与支持的协议（README，英文）](https://github.com/Iman/caspian/blob/main/README.md) · [用 SNI 欺骗绕过 DPI：设置与限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。

[验证结果和尚未完成的硬件测试](https://github.com/Iman/caspian/blob/main/docs/SNI-VALIDATION.md)。


<!-- English-source-sha256: c69b47fa38339ea49bb6024451b4b21f73e11913ffde7c23fb407e7a4e162c88 -->
