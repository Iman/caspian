<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Getting-Started) | [فارسی](https://github.com/Iman/caspian/wiki/Getting-Started.fa) | [Русский](https://github.com/Iman/caspian/wiki/Getting-Started.ru) | [中文](https://github.com/Iman/caspian/wiki/Getting-Started.zh) | [العربية](https://github.com/Iman/caspian/wiki/Getting-Started.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Getting-Started.tr) | [اردو](https://github.com/Iman/caspian/wiki/Getting-Started.ur)

</div>

<a id="getting-started"></a>
# 开始使用

[连接示意图、有线优先的接法、重启服务和常见错误，请阅读家庭用户故障排查指南。](https://github.com/Iman/caspian/wiki/Troubleshooting.zh)

[Caspian Wiki](https://github.com/Iman/caspian/wiki/Home.zh)

> 本指南的内容取自原有的 README。其中的测量结果保留原来的日期。这次移动文档不代表进行了新的测试。
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="what-it-is-for"></a>
## 用途

本程序面向这样的用户：您信任的人给了您一个可用的配置，您希望房间里的设备能够上网。您无需打开终端、阅读日志或编辑文件。安装完成后，所有操作都在面板中进行。参见 [`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md) 的第 5.1 节和第 5.2 节。

引擎是 xray-core v26.11.9（Go 模块版本 `v1.260327.1-0.20261109052709-676eaf66f8f0`）。它已链接到程序文件中，无需另行下载。分享链接解析器是 XTLS/libXray 中采用 MIT 许可证的 `share` 包。它取自标签 v26.3.27，源码收录在 `third_party/libxray-share/` 下，其许可证文件保存在旁边。

[`internal/link/link.go`](https://github.com/Iman/caspian/blob/main/internal/link/link.go) 中的 `supportedSchemes` 接受十六种链接类型：`vless`（包括 REALITY），以及 `vmess`、`trojan`、`ss`、`socks`、`hysteria2`、`hy2`、`naive+https`、`mierus`、`mieru`、`juicity`、`hysteria`、`ssr`、`tuic`、`anytls` 和 `wireguard`。其他任何类型（包括 `snell`）都会被拒绝，并指明其名称。WireGuard 和 AmneziaWG 的 `.conf` 文件、sing-box JSON 和 SIP008 也粘贴到同一个输入框。

这些新的连接方式和配置格式包含在 v0.3.0 中。

另外还可以粘贴并运行八种连接方式：NaiveProxy、ShadowTLS、Mieru、Juicity、Hysteria 1、ShadowsocksR、使用网桥的 Tor 和 DNS 隧道。除 DNS 隧道外，这些新方式已于 2026 年 12 月 23 日通过真实服务器测试。其中大多数尚未经热点测试。参见[测试状态](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#test-status)。Tor 必须由您自行安装。Caspian 不附带 Tor，也不下载 Tor。ShadowTLS、NaiveProxy、DNS 隧道和 Tor 不承载 UDP。Mieru 要求时钟准确。ShadowsocksR 不提供现代水准的保护，它的 `none` 加密方式不加密任何数据。此处的 NaiveProxy 不使用 Chromium，更容易被识别。`juicity-server` 会把 UDP 数据包截断为 2048 字节。

没有加密的配置也能运行，包括：连接公网服务器且不使用 TLS、REALITY 或 VLESS Encryption 的 VLESS，连接公网服务器的 SOCKS，以及加密方式为 `none` 的 ShadowsocksR。面板会发出警告：您的网络运营商可以看到您访问的网站名称和地址，可以复制配置中的登录信息，还可以读取任何非 HTTPS 的页面。请向提供方索取 TLS 或 REALITY 配置。对于没有加密的配置，SNI 欺骗和 TLS 分片会被拒绝。

<a id="what-it-needs"></a>
## 系统要求

要建立连接，需要 Windows 10 版本 2004（内部版本 19041）或更高版本。在更旧的 Windows 上（最早到版本 1607），Caspian 可以安装，面板可以打开，并说明该版本无法完成哪些操作。当前版本支持的系统包括：x64 和 ARM64 上的 Windows 10 版本 2004（内部版本 19041）或更高版本以及 Windows 11，Intel 和 Apple 芯片上的 macOS 13 或更高版本，x86_64、ARM64、ARMv7 和 ARMv6 上的 Linux。Android 和 iOS 设备不能作为网关主机。手机和平板电脑作为客户端连接 Caspian 的 Wi-Fi。

[`internal/netcfg/testdata/PROVENANCE.md`](https://github.com/Iman/caspian/blob/main/internal/netcfg/testdata/PROVENANCE.md) 记录了开发和测量所依据的机器：Raspberry Pi 5 Model B Rev 1.0，Debian 13（trixie），内核 6.18.34+rpt-rpi-2712 aarch64，nftables 1.1.3，iw 6.9，iproute2 6.15.0，phy0 上的 brcmfmac，由 netplan 生成配置的 NetworkManager。

[`install.sh`](https://github.com/Iman/caspian/blob/main/install.sh) 要求系统是 x86_64、aarch64、armv7l 或 armv6l 上的 Linux，带有 systemd 240 或更高版本，并以 root 身份运行。任何一项不符合，它都会在改动机器之前拒绝安装，并说明检测到的内容。

Linux 和 Raspberry Pi 后端使用下面的某一种接法，或者用一个内置无线模块同时连接互联网和建立热点。参见 [`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md) 的第 4.7 节。当前的 macOS 后端用有线以太网连接互联网，用内置 Wi-Fi 建立热点。Windows 使用支持移动热点（Mobile Hotspot）的 Wi-Fi 适配器。

```mermaid
flowchart LR
    subgraph modea["Mode A, measured"]
        A1["Ethernet<br/>brings the internet in"] --- A2["Built-in WiFi<br/>becomes the hotspot"]
    end
    subgraph modeb["Mode B, never run on real hardware"]
        B1["Built-in WiFi<br/>brings the internet in"] --- B2["USB adapter reporting AP support<br/>becomes the hotspot"]
    end
```

模式 B 从未运行过。`PROVENANCE.md` 记录，目标机器只有一个无线模块，没有连接任何 USB 设备。因此，代码库中所有模式 B 的测试数据都是人工编写的，不是实机采集的。

只有当无线模块及其驱动允许时，一个无线模块才能同时完成两项工作。2026 年 12 月 23 日，一台 Raspberry Pi 5 用它唯一的内置无线模块，在同一个信道上同时连接互联网和运行热点，一部手机使用了该热点。

**在 2026 年 8 月 30 日的测量中，开启热点使运行 Caspian 的设备失去了自身的 WiFi 连接。** 尽管 `iw list` 声明支持这种组合，`brcmfmac` 驱动仍然拒绝执行 `iw phy phy0 interface add ap0 type __ap`，并返回 `Input/output error (-5)`。因此，Caspian 改用备用办法，接管 `wlan0`：它让 NetworkManager 释放该接口，清除该接口在家庭网络上的地址，并更改接口类型。驱动的拒绝和成功的接管步骤都经过实测，并记录在 `PROVENANCE.md` 中。面板和日志会在执行前说明这样做的代价。测试：`TestTheTakeoverSaysWhatItCost`。2026 年 12 月 23 日的结果与此不同。原因尚未查明。

创建第二个接口仍然是首选办法，因为它成功时用户不会失去任何东西。只有在首选办法已经尝试并被拒绝后，才使用备用办法。执行第二套方案之前，第一套方案的改动会全部撤除。

<!-- SNI upstream credits -->

SNI 欺骗致谢：[patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing)（GPL-3.0），在 Windows x64 上另使用 WinDivert（LGPL-3.0）。
[第三方许可证、源码版本和致谢](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md)。

<!-- Caspian guide navigation -->

Caspian 指南：[安装设置与支持的协议](https://github.com/Iman/caspian/wiki/Home.zh) · [用 SNI 欺骗绕过 DPI：设置与限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。


<!-- English-source-sha256: bfaada8371e7415d0a69c962e94adadd9f0564bafe265491a8619ac509f909db -->
