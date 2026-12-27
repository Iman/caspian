# Caspian-BYOC

[**下载最新版本**](https://github.com/Iman/caspian/releases/latest) | [**打开 Wiki**](https://github.com/Iman/caspian/wiki/Home.zh)

<div dir="ltr" align="left">

[English](README.md) | [فارسی](README.fa.md) | [Русский](README.ru.md) | [中文](README.zh.md) | [العربية](https://github.com/Iman/caspian/wiki/Home.ar) | [اردو](https://github.com/Iman/caspian/wiki/Home.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Home.tr)

</div>

<div dir="ltr" align="left">

[![ci](https://github.com/Iman/caspian/actions/workflows/ci.yml/badge.svg)](https://github.com/Iman/caspian/actions/workflows/ci.yml) [![release](https://img.shields.io/github/v/release/Iman/caspian?label=release)](https://github.com/Iman/caspian/releases/latest) [![licence AGPL-3.0-or-later](https://img.shields.io/badge/licence-AGPL--3.0--or--later-blue)](LICENSE) [![platform Windows, macOS, Raspberry Pi and Linux](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Raspberry%20Pi%20%7C%20Linux-blue)](https://github.com/Iman/caspian/releases/latest) [![container](https://img.shields.io/badge/ghcr.io-caspian-blue)](https://github.com/Iman/caspian/pkgs/container/caspian) [![CodeQL](https://github.com/Iman/caspian/actions/workflows/codeql.yml/badge.svg)](https://github.com/Iman/caspian/actions/workflows/codeql.yml) [![downloads](https://img.shields.io/github/downloads/Iman/caspian/total)](https://github.com/Iman/caspian/releases/latest) [![website](https://img.shields.io/website?url=https%3A%2F%2Fiman.github.io%2Fcaspian%2F)](https://iman.github.io/caspian/) [![Ask DeepWiki](https://img.shields.io/badge/Ask-DeepWiki-blue)](https://deepwiki.com/Iman/caspian)

</div>

Caspian 为家中所有设备提供一个 Wi-Fi 热点。它是适用于 Windows、macOS、Linux、Raspberry Pi 和 Orange Pi Zero 的程序。热点上的所有设备都通过您的代理服务器连接互联网。

![您的设备连接到盒子的 Wi-Fi。盒子用您粘贴的配置建立连接，把所有流量隧道转发到您自己在境外的服务器，于是家里的路由器和您的网络运营商只看到一条通往一个地址的加密连接，而看不到您打开了什么。](docs/images/flow-zh.svg)

## 目录

1. [产品说明](#产品说明)
2. [系统要求](#系统要求)
3. [连接硬件](#连接硬件)
4. [安装 Caspian](#安装-caspian)
5. [使用 Caspian](#使用-caspian)
6. [连接方式](#连接方式)
7. [配置格式](#配置格式)
8. [反 DPI 控制项](#反-dpi-控制项)
9. [使用限制](#使用限制)
10. [测试记录](#测试记录)
11. [卸载](#卸载)
12. [指南](#指南)
13. [报告问题](#报告问题)
14. [许可证](#许可证)
15. [Star 历史](#star-历史)

## 产品说明

您在一台计算机上安装 Caspian。其他设备不需要 VPN 应用或配置。可以连接以下设备：

- 手机和平板电脑
- 智能电视和电视盒子
- 游戏主机
- 笔记本电脑
- 使用 Wi-Fi 的家用电器

您将自己的配置粘贴到 Caspian 面板中。BYOC 表示“自带配置”。Caspian 不提供配置或服务器。

如果某个配置不再可用，您只需在一处更换它。其他设备无需改动。

如果隧道停止，Caspian 会阻断来自热点的流量。它不会将这些流量直接发送到互联网。

面板提供英语和波斯语。Caspian 没有账号，也没有遥测。只有当您对已保存的订阅地址按下刷新（Refresh）时，面板才从互联网获取数据。

![Caspian 面板，已连接](docs/images/panel-en.png)

此截图于 2026-09-03 取自一台 Raspberry Pi 5。图中为英文版面板。网络密码、配置名称和服务器地址已替换。加入二维码已打码。

![Windows 上的 Caspian Control](docs/images/caspian-control-windows.png)

![macOS 上的 Caspian Control](docs/images/caspian-control-macos.png)

## 系统要求

| 系统 | 版本 | 处理器 |
|---|---|---|
| Windows | Windows 10 版本 2004 或更高版本，Windows 11 | x64、ARM64 |
| macOS | 13 或更高版本 | Intel、Apple 芯片 |
| Linux 和 Raspberry Pi | systemd 240 或更高版本 | x86-64、ARM64、ARMv7、ARMv6 |

您还需要：

- 互联网连接
- 能够建立热点的 Wi-Fi 适配器
- 服务提供方给您的配置

最低内存和处理器速度尚未测定。

对于 Windows 7，请使用 Linux 虚拟机。请阅读 [在 Windows 7 上使用 Caspian（English）](docs/WINDOWS-7.md)（[فارسی](docs/WINDOWS-7.fa.md)）。此步骤未在 Windows 7 计算机上测试过。

## 连接硬件

用以太网线将计算机连接到路由器。用内置 Wi-Fi 建立热点。对大多数计算机来说，这种接法是最好的起点。

图中 [1] 是您的路由器，[2] 是 Caspian 计算机，[3] 是您的设备。

```text
A  [1] --ETH--> [2] --built-in Wi-Fi--> [3]
B  [1] --ETH--> [2] --USB Wi-Fi-------> [3]
C  [1] --Wi-Fi A--> [2] --Wi-Fi B----> [3]
D  [1] --Wi-Fi--> [2: one radio] --Wi-Fi--> [3]
```

| 接法 | Linux 和 Raspberry Pi | macOS |
|---|---|---|
| A. 以太网接入，内置 Wi-Fi 输出 | 支持，前提是驱动能够建立热点 | 支持 |
| B. 以太网接入，USB Wi-Fi 输出 | 支持，前提是驱动支持接入点（AP）模式 | 不支持 |
| C. 两个 Wi-Fi 适配器 | 支持，前提是适配器 B 支持 AP 模式 | 使用 USB Wi-Fi 时不支持 |
| D. 一个 Wi-Fi 适配器兼做两者 | 支持，前提是驱动能够同时完成两项 | 不支持 |

在 Windows 上，Wi-Fi 适配器必须支持移动热点（Mobile Hotspot）。

能够加入网络的 Wi-Fi 适配器不一定能建立热点。在 Linux 上，`caspian check` 会显示适配器能否做到。

## 安装 Caspian

### Windows 和 macOS

1. 打开[最新版本](https://github.com/Iman/caspian/releases/latest)。
2. 下载适用于您系统的文件。
3. 将该文件的校验和与 `SHA256SUMS` 进行比对。
4. 按照 [Windows](https://github.com/Iman/caspian/wiki/Install-Windows.zh) 或 [macOS](https://github.com/Iman/caspian/wiki/Install-macOS.zh) 指南中的步骤操作。

### Linux 和 Raspberry Pi

1. 运行以下命令：

       sudo /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Iman/caspian/main/install.sh)"

2. 记下安装程序显示的面板地址和初始密码。

要从源代码构建 Windows 应用，请阅读 [Windows 构建说明（English）](docs/WINDOWS-BUILD.md)。

## 使用 Caspian

1. 在浏览器中打开面板地址。
2. 用面板密码登录。
3. 粘贴您的配置。
4. 如果配置中有多个服务器，请选择一个服务器。
5. 按下开关。
6. 将每台设备连接到 Caspian 的 Wi-Fi。使用面板显示的密码或二维码。

如果连接没有建立，请阅读面板中的提示信息。然后阅读[故障排查指南](https://github.com/Iman/caspian/wiki/Troubleshooting.zh)。

## 连接方式

Caspian 支持 18 种连接方式。

注：第二个表中的连接方式是 v0.3.0 新增的。

### v0.2.14 中的连接方式

| 方式 | 粘贴内容 | UDP |
|---|---|---|
| VLESS | `vless://` | 是 |
| VMess | `vmess://` | 是 |
| Trojan | `trojan://` | 是 |
| Shadowsocks | `ss://` | 是 |
| SOCKS | `socks://` | 是 |
| Hysteria2 | `hysteria2://`、`hy2://` | 是 |

### 新增的连接方式

| 方式 | 粘贴内容 | UDP |
|---|---|---|
| WireGuard | `.conf` 文件、`wireguard://` | 是 |
| AmneziaWG | `.conf` 文件 | 是 |
| TUIC v5 | `tuic://` | 是 |
| AnyTLS | `anytls://` | 是 |
| Mieru | `mierus://`、`mieru://` | 是 |
| Juicity | `juicity://` | 是 |
| Hysteria 1 | `hysteria://`、JSON 客户端配置 | 是 |
| ShadowsocksR | `ssr://` | 是 |
| NaiveProxy | `naive+https://`、NaiveProxy 的 `config.json` | 否 |
| ShadowTLS | sing-box 或 Clash 配置 | 否 |
| 使用网桥的 Tor | 网桥行，每行一条 | 否 |
| DNS 隧道 | JSON 对象，见[协议指南](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh) | 否 |

UDP 列中的“是”表示该方式能够承载 UDP。您的服务器也必须允许。

VLESS、VMess 和 Trojan 可以使用以下传输方式：raw (tcp)、ws、grpc、httpupgrade、xhttp 和 mkcp。方式、传输和安全层的某些组合无法工作。完整列表见[协议指南](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh)。

## 配置格式

可以粘贴以下格式：

- 一个链接，或链接列表
- Base64 订阅内容
- Clash 和 Clash.Meta YAML
- Xray JSON，单个配置或配置列表
- sing-box JSON
- SIP008

Caspian 只从配置中提取服务器。它不使用路由规则或 DNS 设置。

如果 Caspian 无法使用某个配置，面板会显示原因。

注意：不要使用需要插件的 `ss://` 链接。Caspian 会忽略 `plugin=` 参数，并且不显示任何提示。

您可以在面板中保存订阅地址。按下刷新（Refresh）时，Caspian 通过隧道获取新列表。

## 反 DPI 控制项

深度包检测（DPI）读取连接的起始部分。网络根据结果阻断连接。Caspian 提供三个可选控制项：

| 控制项 | 功能 |
|---|---|
| 伪装服务器名（SNI 欺骗） | 在真正的连接之前，发送一个带有不同服务器名的 TLS 问候 |
| TCP 分片 | 将首个 TLS 问候分两部分发送 |
| TLS 记录分片 | 将 TLS 问候拆分为两个记录 |

这些控制项可以组合使用，也可以单独使用。它们适用于经 IPv4 上的 TCP 连接的 VLESS、VMess 和 Trojan。两个分片控制项需要普通 TLS。这些控制项不适用于未加密的配置。这些控制项不改变证书校验。

每个网络上的结果各不相同。在一台计算机上的测试表明数据保持正确。这些测试不能表明控制项能通过运营商的过滤。请阅读 [SNI 设置与限制（English）](docs/SNI.md)。

## 使用限制

- Caspian 计算机必须保持开机。
- 只有连接到 Caspian Wi-Fi 的设备使用代理服务器。
- NaiveProxy、ShadowTLS、Tor 和 DNS 隧道不承载 UDP。使用这些方式时，Caspian 阻断 UDP。部分通话和游戏无法使用。
- 程序不包含 Tor。您必须自行安装。面板会显示步骤。
- Mieru 要求 Caspian 计算机的时间正确。
- ShadowsocksR 使用旧式加密，保护能力弱。它的 `none` 加密方式不加密数据。
- Caspian 中的 NaiveProxy 客户端不使用 Chromium 代码。它比原版客户端更容易被识别。
- 对于以 UDP 连接服务器的方式，Caspian 在启动时不做服务器检查。
- 网络可能阻断其中任何一种方式。
- 在 Windows 上，如果 Caspian 服务崩溃，热点会停止，计算机重新使用它自己的互联网连接。保护针对已连接的设备。

注意：如果能够获得 TLS 或 REALITY 配置，就不要使用未加密的配置。没有加密时，您的网络运营商可以看到您访问的地址。它还可以复制配置中的登录信息。面板会对这类配置显示警告。

## 测试记录

| 测试 | 连接方式 | 结果 |
|---|---|---|
| 真实手机连接真实热点，记录出口地址 | 使用 REALITY、WebSocket、HTTPUpgrade 和 XHTTP 的 VLESS | 通过 |
| 经本地测试服务器的自动化测试 | 全部 18 种方式 | 通过 |
| 互联网上的真实服务器，从 Linux 测试，隧道设备关闭，2026 年 12 月 23 日：网页流量，以及支持 UDP 的方式的 UDP | 除 DNS 隧道外的所有新方式。Tor 仅用 obfs4 网桥 | 通过 |
| 真实手机连接热点，Windows 11，2026 年 12 月 23 日 | 使用 REALITY 的 VLESS、TUIC v5 | 通过 |
| 真实手机连接热点，Raspberry Pi 5，互联网和热点都使用内置 Wi-Fi 2.4 GHz，2026 年 12 月 23 日 | 使用 REALITY 的 VLESS | 通过 |
| 真实手机连接真实热点 | 所有其他方式 | 未进行 |

Tor 的自动化测试使用一个替代程序代替 Tor。

未测试：真实服务器上的 DNS 隧道；其他新方式经热点使用；商业服务商；webtunnel 和 meek_lite 网桥；速度；在同时运行 Docker 的计算机上使用 Caspian；本版本的 macOS 热点。

每种方式的详细信息见[协议指南](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh)。[v0.2.14 的 README](https://github.com/Iman/caspian/blob/v0.2.14/README.zh.md) 保留了 2026 年 8 月和 9 月的完整测试记录。

要运行测试，请阅读[开发与测试](https://github.com/Iman/caspian/wiki/Development-and-Testing.zh)。设计和网络图见[架构](https://github.com/Iman/caspian/wiki/Architecture.zh)。

## 卸载

以下步骤适用于 Linux 和 Raspberry Pi。其他系统请阅读安装指南。

1. 运行以下命令：

       sudo /usr/local/bin/caspian-uninstall

2. 当卸载程序询问 `/var/lib/caspian` 时，选择是否保留已保存的配置。

卸载程序会恢复网络设置并删除 Caspian 文件。它不删除 `hostapd`、`dnsmasq` 或其他软件包。

| 选项 | 功能 |
|---|---|
| `--dry-run` | 显示每个操作，不做任何更改 |
| `--purge -y` | 同时清除已保存的配置和 `caspian` 账户，不进行询问 |
| `--force` | 在网络设置无法恢复时删除软件 |

如果使用了 `--force`，请在卸载程序停止后重启计算机。

如果计算机上没有卸载程序，请运行以下命令：

    sudo /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Iman/caspian/main/uninstall.sh)"

## 指南

<div dir="ltr" align="left">

| 主题 | English | فارسی | Русский | 中文 | العربية | اردو | Türkçe |
|---|---|---|---|---|---|---|---|
| 开始使用 | [English](https://github.com/Iman/caspian/wiki/Getting-Started) | [فارسی](https://github.com/Iman/caspian/wiki/Getting-Started.fa) | [Русский](https://github.com/Iman/caspian/wiki/Getting-Started.ru) | [中文](https://github.com/Iman/caspian/wiki/Getting-Started.zh) | [العربية](https://github.com/Iman/caspian/wiki/Getting-Started.ar) | [اردو](https://github.com/Iman/caspian/wiki/Getting-Started.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Getting-Started.tr) |
| 安装 | [English](https://github.com/Iman/caspian/wiki/Installation) | [فارسی](https://github.com/Iman/caspian/wiki/Installation.fa) | [Русский](https://github.com/Iman/caspian/wiki/Installation.ru) | [中文](https://github.com/Iman/caspian/wiki/Installation.zh) | [العربية](https://github.com/Iman/caspian/wiki/Installation.ar) | [اردو](https://github.com/Iman/caspian/wiki/Installation.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Installation.tr) |
| 在 Linux 和 Raspberry Pi 上安装 | [English](https://github.com/Iman/caspian/wiki/Install-Linux) | [فارسی](https://github.com/Iman/caspian/wiki/Install-Linux.fa) | [Русский](https://github.com/Iman/caspian/wiki/Install-Linux.ru) | [中文](https://github.com/Iman/caspian/wiki/Install-Linux.zh) | [العربية](https://github.com/Iman/caspian/wiki/Install-Linux.ar) | [اردو](https://github.com/Iman/caspian/wiki/Install-Linux.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Install-Linux.tr) |
| 在 macOS 上安装 | [English](https://github.com/Iman/caspian/wiki/Install-macOS) | [فارسی](https://github.com/Iman/caspian/wiki/Install-macOS.fa) | [Русский](https://github.com/Iman/caspian/wiki/Install-macOS.ru) | [中文](https://github.com/Iman/caspian/wiki/Install-macOS.zh) | [العربية](https://github.com/Iman/caspian/wiki/Install-macOS.ar) | [اردو](https://github.com/Iman/caspian/wiki/Install-macOS.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Install-macOS.tr) |
| 在 Windows 上安装 | [English](https://github.com/Iman/caspian/wiki/Install-Windows) | [فارسی](https://github.com/Iman/caspian/wiki/Install-Windows.fa) | [Русский](https://github.com/Iman/caspian/wiki/Install-Windows.ru) | [中文](https://github.com/Iman/caspian/wiki/Install-Windows.zh) | [العربية](https://github.com/Iman/caspian/wiki/Install-Windows.ar) | [اردو](https://github.com/Iman/caspian/wiki/Install-Windows.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Install-Windows.tr) |
| 协议与传输 | [English](https://github.com/Iman/caspian/wiki/Protocols-and-Transports) | [فارسی](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa) | [Русский](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru) | [中文](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh) | [العربية](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ar) | [اردو](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.tr) |
| 架构与数据流 | [English](https://github.com/Iman/caspian/wiki/Architecture) | [فارسی](https://github.com/Iman/caspian/wiki/Architecture.fa) | [Русский](https://github.com/Iman/caspian/wiki/Architecture.ru) | [中文](https://github.com/Iman/caspian/wiki/Architecture.zh) | [العربية](https://github.com/Iman/caspian/wiki/Architecture.ar) | [اردو](https://github.com/Iman/caspian/wiki/Architecture.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Architecture.tr) |
| 面板与配置 | [English](https://github.com/Iman/caspian/wiki/Panel-and-Configuration) | [فارسی](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.fa) | [Русский](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ru) | [中文](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.zh) | [العربية](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ar) | [اردو](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.tr) |
| 安全与隐私 | [English](https://github.com/Iman/caspian/wiki/Security-and-Privacy) | [فارسی](https://github.com/Iman/caspian/wiki/Security-and-Privacy.fa) | [Русский](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ru) | [中文](https://github.com/Iman/caspian/wiki/Security-and-Privacy.zh) | [العربية](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ar) | [اردو](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Security-and-Privacy.tr) |
| 开发与测试 | [English](https://github.com/Iman/caspian/wiki/Development-and-Testing) | [فارسی](https://github.com/Iman/caspian/wiki/Development-and-Testing.fa) | [Русский](https://github.com/Iman/caspian/wiki/Development-and-Testing.ru) | [中文](https://github.com/Iman/caspian/wiki/Development-and-Testing.zh) | [العربية](https://github.com/Iman/caspian/wiki/Development-and-Testing.ar) | [اردو](https://github.com/Iman/caspian/wiki/Development-and-Testing.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Development-and-Testing.tr) |
| 故障排查与已知缺陷 | [English](https://github.com/Iman/caspian/wiki/Troubleshooting) | [فارسی](https://github.com/Iman/caspian/wiki/Troubleshooting.fa) | [Русский](https://github.com/Iman/caspian/wiki/Troubleshooting.ru) | [中文](https://github.com/Iman/caspian/wiki/Troubleshooting.zh) | [العربية](https://github.com/Iman/caspian/wiki/Troubleshooting.ar) | [اردو](https://github.com/Iman/caspian/wiki/Troubleshooting.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Troubleshooting.tr) |
| 发布与维护 | [English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) |
| 许可证与致谢 | [English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr) |
| 文档索引 | [English](https://github.com/Iman/caspian/wiki/Documentation-Map) | [فارسی](https://github.com/Iman/caspian/wiki/Documentation-Map.fa) | [Русский](https://github.com/Iman/caspian/wiki/Documentation-Map.ru) | [中文](https://github.com/Iman/caspian/wiki/Documentation-Map.zh) | [العربية](https://github.com/Iman/caspian/wiki/Documentation-Map.ar) | [اردو](https://github.com/Iman/caspian/wiki/Documentation-Map.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Documentation-Map.tr) |
| 翻译 | [English](https://github.com/Iman/caspian/wiki/Translations) | [فارسی](https://github.com/Iman/caspian/wiki/Translations.fa) | [Русский](https://github.com/Iman/caspian/wiki/Translations.ru) | [中文](https://github.com/Iman/caspian/wiki/Translations.zh) | [العربية](https://github.com/Iman/caspian/wiki/Translations.ar) | [اردو](https://github.com/Iman/caspian/wiki/Translations.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Translations.tr) |
| 页面模板 | [English](https://github.com/Iman/caspian/wiki/Page-Template) | [فارسی](https://github.com/Iman/caspian/wiki/Page-Template.fa) | [Русский](https://github.com/Iman/caspian/wiki/Page-Template.ru) | [中文](https://github.com/Iman/caspian/wiki/Page-Template.zh) | [العربية](https://github.com/Iman/caspian/wiki/Page-Template.ar) | [اردو](https://github.com/Iman/caspian/wiki/Page-Template.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Page-Template.tr) |

</div>

## 报告问题

提交[问题报告](https://github.com/Iman/caspian/issues/new?template=bug_report.yml)。写明连接方式的名称和错误信息。

注意：不要发送您的配置、密码或服务器地址。报告是公开的。

## 许可证

AGPL-3.0-or-later. [LICENSE](LICENSE) | [NOTICE](NOTICE) | [English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr)

<!-- SNI upstream credits -->

SNI 欺骗致谢：[patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing)（GPL-3.0），在 Windows x64 上另使用 WinDivert（LGPL-3.0）。

新增连接方式的致谢：

- WireGuard：[wireguard-go](https://github.com/WireGuard/wireguard-go)（MIT）
- AmneziaWG：[amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go)（MIT）
- TUIC v5, Hysteria 1：[sing-quic](https://github.com/sagernet/sing-quic), [sing](https://github.com/sagernet/sing)（GPL-3.0-or-later）
- AnyTLS：[sing-anytls](https://github.com/anytls/sing-anytls)（GPL-3.0-or-later）
- ShadowTLS：[sing-shadowtls](https://github.com/sagernet/sing-shadowtls), [sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks)（GPL-3.0-or-later）
- Mieru：[mieru](https://github.com/enfein/mieru)（GPL-3.0-or-later）
- ShadowsocksR：[mihomo](https://github.com/MetaCubeX/mihomo)（GPL-3.0）
- DNS (dnstt, VayDNS)：[VayDNS](https://github.com/net2share/vaydns)（CC0-1.0）
- Juicity：部分代码改编自 [juicity](https://github.com/juicity/juicity) 和 [daeuniverse/outbound](https://github.com/daeuniverse/outbound)（AGPL-3.0）
- NaiveProxy：Caspian 自己的代码，依据 [naiveproxy](https://github.com/klzgrad/naiveproxy) 的公开说明编写
- Tor：不包含在内，需要您自行安装。

[第三方许可证、源码版本和致谢](docs/THIRD-PARTY.md)。

## Star 历史

<a href="https://www.star-history.com/#iman/caspian&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=iman%2Fcaspian&type=date&theme=dark&legend=top-left">
    <img alt="Caspian 的 GitHub Star 历史图" src="https://api.star-history.com/chart?repos=iman%2Fcaspian&type=date&legend=top-left">
  </picture>
</a>
