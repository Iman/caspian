# Caspian-BYOC

[**Download latest release**](https://github.com/Iman/caspian/releases/latest) | [**Open wiki**](https://github.com/Iman/caspian/wiki/Home)

<div dir="ltr" align="left">

[English](README.md) | [فارسی](README.fa.md) | [Русский](README.ru.md) | [中文](README.zh.md) | [العربية](https://github.com/Iman/caspian/wiki/Home.ar) | [اردو](https://github.com/Iman/caspian/wiki/Home.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Home.tr)

</div>

<div dir="ltr" align="left">

[![ci](https://github.com/Iman/caspian/actions/workflows/ci.yml/badge.svg)](https://github.com/Iman/caspian/actions/workflows/ci.yml) [![release](https://img.shields.io/github/v/release/Iman/caspian?label=release)](https://github.com/Iman/caspian/releases/latest) [![licence AGPL-3.0-or-later](https://img.shields.io/badge/licence-AGPL--3.0--or--later-blue)](LICENSE) [![platform Windows, macOS, Raspberry Pi and Linux](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Raspberry%20Pi%20%7C%20Linux-blue)](https://github.com/Iman/caspian/releases/latest) [![container](https://img.shields.io/badge/ghcr.io-caspian-blue)](https://github.com/Iman/caspian/pkgs/container/caspian) [![CodeQL](https://github.com/Iman/caspian/actions/workflows/codeql.yml/badge.svg)](https://github.com/Iman/caspian/actions/workflows/codeql.yml) [![downloads](https://img.shields.io/github/downloads/Iman/caspian/total)](https://github.com/Iman/caspian/releases/latest) [![website](https://img.shields.io/website?url=https%3A%2F%2Fiman.github.io%2Fcaspian%2F)](https://iman.github.io/caspian/) [![Ask DeepWiki](https://img.shields.io/badge/Ask-DeepWiki-blue)](https://deepwiki.com/Iman/caspian)

</div>

Caspian makes one Wi-Fi hotspot for all devices in the home. It is a program for Windows, macOS, Linux, Raspberry Pi and Orange Pi Zero. All devices on the hotspot connect to the internet through your proxy server.

![Your devices join the box's Wi-Fi. The box connects with the config you pasted and tunnels everything to your own server abroad, so your home router and your internet provider see one encrypted connection to one address instead of what you open.](docs/images/flow-en.svg)

## Contents

1. [Description](#description)
2. [Requirements](#requirements)
3. [Connect the hardware](#connect-the-hardware)
4. [Install Caspian](#install-caspian)
5. [Operate Caspian](#operate-caspian)
6. [Connection methods](#connection-methods)
7. [Config formats](#config-formats)
8. [Anti-DPI controls](#anti-dpi-controls)
9. [Limits](#limits)
10. [Test record](#test-record)
11. [Uninstall](#uninstall)
12. [Guides](#guides)
13. [Report a problem](#report-a-problem)
14. [Licence](#licence)
15. [Star history](#star-history)

## Description

You install Caspian on one computer. The other devices do not need a VPN app or a config. You can connect these devices:

- Phones and tablets
- Smart TVs and TV boxes
- Game consoles
- Laptops
- Home appliances that use Wi-Fi

You paste your own config into the Caspian panel. BYOC means "bring your own config". Caspian does not supply configs or servers.

If a config stops working, you replace it in one place. You do not change the other devices.

If the tunnel stops, Caspian blocks the traffic from the hotspot. It does not send this traffic directly to the internet.

The panel is available in English and Persian. Caspian has no accounts and no telemetry. The panel gets data from the internet only when you press Refresh on a saved subscription address.

![The Caspian panel, connected](docs/images/panel-en.png)

This screenshot is from a Raspberry Pi 5 on 3 September 2026. The passphrase, the config name and the server address are replaced. The join code is blurred.

![Caspian Control on Windows](docs/images/caspian-control-windows.png)

![Caspian Control on macOS](docs/images/caspian-control-macos.png)

## Requirements

| System | Version | Processor |
|---|---|---|
| Windows | Windows 10 version 2004 or later, Windows 11 | x64, ARM64 |
| macOS | 13 or later | Intel, Apple silicon |
| Linux and Raspberry Pi | systemd 240 or later | x86-64, ARM64, ARMv7, ARMv6 |

You also need:

- An internet connection
- A Wi-Fi adapter that can make a hotspot
- A config from your provider

The minimum memory and processor speed are not measured.

For Windows 7, use a Linux virtual machine. Read [Caspian on Windows 7](docs/WINDOWS-7.md) ([فارسی](docs/WINDOWS-7.fa.md)). This procedure is not tested on a Windows 7 computer.

## Connect the hardware

Connect the computer to your router with an Ethernet cable. Use the built-in Wi-Fi for the hotspot. This arrangement is the best start for most computers.

In the diagram, [1] is your router, [2] is the Caspian computer and [3] is your device.

```text
A  [1] --ETH--> [2] --built-in Wi-Fi--> [3]
B  [1] --ETH--> [2] --USB Wi-Fi-------> [3]
C  [1] --Wi-Fi A--> [2] --Wi-Fi B----> [3]
D  [1] --Wi-Fi--> [2: one radio] --Wi-Fi--> [3]
```

| Arrangement | Linux and Raspberry Pi | macOS |
|---|---|---|
| A. Ethernet in, built-in Wi-Fi out | Supported, if the driver can make a hotspot | Supported |
| B. Ethernet in, USB Wi-Fi out | Supported, if the driver has access point (AP) support | Not supported |
| C. Two Wi-Fi adapters | Supported, if adapter B has AP support | Not supported with USB Wi-Fi |
| D. One Wi-Fi adapter for both | Supported, if the driver can do both at the same time | Not supported |

On Windows, the Wi-Fi adapter must support Mobile Hotspot.

A Wi-Fi adapter that can join a network cannot always make a hotspot. On Linux, `caspian check` shows if the adapter can do this.

## Install Caspian

### Windows and macOS

1. Open the [latest release](https://github.com/Iman/caspian/releases/latest).
2. Download the file for your system.
3. Compare the checksum of the file with `SHA256SUMS`.
4. Obey the steps in the guide for [Windows](https://github.com/Iman/caspian/wiki/Install-Windows) or [macOS](https://github.com/Iman/caspian/wiki/Install-macOS).

### Linux and Raspberry Pi

1. Run this command:

       sudo /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Iman/caspian/main/install.sh)"

2. Write down the panel address and the first password that the installer shows.

To build the Windows app from the source code, read the [Windows build instructions](docs/WINDOWS-BUILD.md).

## Operate Caspian

1. Open the panel address in a browser.
2. Sign in with the panel password.
3. Paste your config.
4. If the config has more than one server, select a server.
5. Press the switch.
6. Connect each device to the Caspian Wi-Fi. Use the password or the QR code that the panel shows.

If the connection does not start, read the message in the panel. Then read the [troubleshooting guide](https://github.com/Iman/caspian/wiki/Troubleshooting).

## Connection methods

Caspian supports 18 connection methods.

NOTE: The methods in the second table are new in v0.3.0.

### Methods in v0.2.14

| Method | What to paste | UDP |
|---|---|---|
| VLESS | `vless://` | Yes |
| VMess | `vmess://` | Yes |
| Trojan | `trojan://` | Yes |
| Shadowsocks | `ss://` | Yes |
| SOCKS | `socks://` | Yes |
| Hysteria2 | `hysteria2://`, `hy2://` | Yes |

### New methods

| Method | What to paste | UDP |
|---|---|---|
| WireGuard | `.conf` file, `wireguard://` | Yes |
| AmneziaWG | `.conf` file | Yes |
| TUIC v5 | `tuic://` | Yes |
| AnyTLS | `anytls://` | Yes |
| Mieru | `mierus://`, `mieru://` | Yes |
| Juicity | `juicity://` | Yes |
| Hysteria 1 | `hysteria://`, JSON client config | Yes |
| ShadowsocksR | `ssr://` | Yes |
| NaiveProxy | <code>naive+https://</code>, NaiveProxy `config.json` | No |
| ShadowTLS | sing-box or Clash config | No |
| Tor with bridges | Bridge lines, one on each line | No |
| DNS tunnel | JSON object, shown in the [protocol guide](https://github.com/Iman/caspian/wiki/Protocols-and-Transports) | No |

"Yes" in the UDP column means that the method can carry UDP. Your server must also permit it.

VLESS, VMess and Trojan can use these transports: raw (tcp), ws, grpc, httpupgrade, xhttp and mkcp. Some combinations of method, transport and security do not work. The [protocol guide](https://github.com/Iman/caspian/wiki/Protocols-and-Transports) gives the full list.

## Config formats

You can paste these formats:

- One link, or a list of links
- Base64 subscription content
- Clash and Clash.Meta YAML
- Xray JSON, one config or a list of configs
- sing-box JSON
- SIP008

Caspian takes only the servers from a config. It does not use the routing rules or the DNS settings.

If Caspian cannot use a config, the panel shows the reason.

CAUTION: Do not use `ss://` links that need a plugin. Caspian ignores the `plugin=` parameter and does not show a message.

You can save a subscription address in the panel. When you press Refresh, Caspian gets the new list through the tunnel.

## Anti-DPI controls

Deep packet inspection (DPI) reads the start of a connection. A network uses the result to block the connection. Caspian has three optional controls:

| Control | Function |
|---|---|
| Decoy server name (SNI spoofing) | Sends a TLS greeting with a different server name before the real connection |
| TCP split | Sends the first TLS greeting in two parts |
| TLS-record split | Divides the TLS greeting into two records |

You can use the controls together or separately. They operate with VLESS, VMess and Trojan on IPv4 over TCP. The two split controls need plain TLS. The controls do not operate with a config without encryption. The controls do not change the certificate checks.

The result is different on each network. Tests on one computer show that the data stays correct. They do not show that the controls get past a provider's filter. Read [SNI setup and limits](docs/SNI.md).

## Limits

- The Caspian computer must stay on.
- Only devices on the Caspian Wi-Fi use the proxy server.
- NaiveProxy, ShadowTLS, Tor and DNS tunnel do not carry UDP. Caspian blocks UDP with these methods. Some calls and games do not work.
- Tor is not included. You must install it. The panel shows the steps.
- Mieru needs the correct time on the Caspian computer.
- ShadowsocksR uses old encryption that gives weak protection. Its cipher `none` does not encrypt data.
- The NaiveProxy client in Caspian does not use Chromium code. It is easier to identify than the original client.
- At start, Caspian does not do a server check for methods that use UDP to the server.
- A network can block any of these methods.
- On Windows, if the Caspian service crashes, the hotspot stops and the computer uses its own internet connection again. The protection is for joined devices.

CAUTION: Do not use a config without encryption if you can get a TLS or REALITY config. Without encryption, your internet provider can see the addresses that you visit. It can also copy the login in the config. The panel shows a warning for these configs.

## Test record

| Test | Methods | Result |
|---|---|---|
| Real phone on a real hotspot, exit address recorded | VLESS with REALITY, WebSocket, HTTPUpgrade and XHTTP | Passed |
| Automated test through a local test server | All 18 methods | Passed |
| Real server on the internet, from Linux, tunnel device off, 23 December 2026: web traffic, and UDP where the method carries it | All new methods except DNS tunnel. Tor with an obfs4 bridge only | Passed |
| Real phone on a hotspot, Windows 11, 23 December 2026 | VLESS with REALITY, TUIC v5 | Passed |
| Real phone on a hotspot, Raspberry Pi 5, internet and hotspot on the built-in Wi-Fi at 2.4 GHz, 23 December 2026 | VLESS with REALITY | Passed |
| Real phone on a real hotspot | All other methods | Not done |

The automated Tor test uses a substitute program in place of Tor.

Not tested: the DNS tunnel on a real server; the other new methods through a hotspot; a commercial provider; webtunnel and meek_lite bridges; speed; Caspian on a computer that also runs Docker; the macOS hotspot with this version.

The [protocol guide](https://github.com/Iman/caspian/wiki/Protocols-and-Transports) gives the details for each method. The [v0.2.14 README](https://github.com/Iman/caspian/blob/v0.2.14/README.md) keeps the full test records from August and September 2026.

To do the tests, read [Development and testing](https://github.com/Iman/caspian/wiki/Development-and-Testing). For the design and the network diagrams, read [Architecture](https://github.com/Iman/caspian/wiki/Architecture).

## Uninstall

These steps are for Linux and Raspberry Pi. For other systems, read the installation guide.

1. Run this command:

       sudo /usr/local/bin/caspian-uninstall

2. When the uninstaller asks about `/var/lib/caspian`, select if you want to keep the saved config.

The uninstaller restores the network settings and removes the Caspian files. It does not remove `hostapd`, `dnsmasq` or other packages.

| Option | Function |
|---|---|
| `--dry-run` | Shows each action and changes nothing |
| `--purge -y` | Also erases the saved config and the `caspian` account, without questions |
| `--force` | Removes the software when the network settings cannot be restored |

If you use `--force`, restart the computer after the uninstaller stops.

If the uninstaller is not on the computer, run this command:

    sudo /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Iman/caspian/main/uninstall.sh)"

## Guides

<div dir="ltr" align="left">

| Topic | English | فارسی | Русский | 中文 | العربية | اردو | Türkçe |
|---|---|---|---|---|---|---|---|
| Getting started | [English](https://github.com/Iman/caspian/wiki/Getting-Started) | [فارسی](https://github.com/Iman/caspian/wiki/Getting-Started.fa) | [Русский](https://github.com/Iman/caspian/wiki/Getting-Started.ru) | [中文](https://github.com/Iman/caspian/wiki/Getting-Started.zh) | [العربية](https://github.com/Iman/caspian/wiki/Getting-Started.ar) | [اردو](https://github.com/Iman/caspian/wiki/Getting-Started.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Getting-Started.tr) |
| Installation | [English](https://github.com/Iman/caspian/wiki/Installation) | [فارسی](https://github.com/Iman/caspian/wiki/Installation.fa) | [Русский](https://github.com/Iman/caspian/wiki/Installation.ru) | [中文](https://github.com/Iman/caspian/wiki/Installation.zh) | [العربية](https://github.com/Iman/caspian/wiki/Installation.ar) | [اردو](https://github.com/Iman/caspian/wiki/Installation.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Installation.tr) |
| Install on Linux and Raspberry Pi | [English](https://github.com/Iman/caspian/wiki/Install-Linux) | [فارسی](https://github.com/Iman/caspian/wiki/Install-Linux.fa) | [Русский](https://github.com/Iman/caspian/wiki/Install-Linux.ru) | [中文](https://github.com/Iman/caspian/wiki/Install-Linux.zh) | [العربية](https://github.com/Iman/caspian/wiki/Install-Linux.ar) | [اردو](https://github.com/Iman/caspian/wiki/Install-Linux.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Install-Linux.tr) |
| Install on macOS | [English](https://github.com/Iman/caspian/wiki/Install-macOS) | [فارسی](https://github.com/Iman/caspian/wiki/Install-macOS.fa) | [Русский](https://github.com/Iman/caspian/wiki/Install-macOS.ru) | [中文](https://github.com/Iman/caspian/wiki/Install-macOS.zh) | [العربية](https://github.com/Iman/caspian/wiki/Install-macOS.ar) | [اردو](https://github.com/Iman/caspian/wiki/Install-macOS.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Install-macOS.tr) |
| Install on Windows | [English](https://github.com/Iman/caspian/wiki/Install-Windows) | [فارسی](https://github.com/Iman/caspian/wiki/Install-Windows.fa) | [Русский](https://github.com/Iman/caspian/wiki/Install-Windows.ru) | [中文](https://github.com/Iman/caspian/wiki/Install-Windows.zh) | [العربية](https://github.com/Iman/caspian/wiki/Install-Windows.ar) | [اردو](https://github.com/Iman/caspian/wiki/Install-Windows.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Install-Windows.tr) |
| Protocols and transports | [English](https://github.com/Iman/caspian/wiki/Protocols-and-Transports) | [فارسی](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa) | [Русский](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru) | [中文](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh) | [العربية](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ar) | [اردو](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.tr) |
| Architecture and data flow | [English](https://github.com/Iman/caspian/wiki/Architecture) | [فارسی](https://github.com/Iman/caspian/wiki/Architecture.fa) | [Русский](https://github.com/Iman/caspian/wiki/Architecture.ru) | [中文](https://github.com/Iman/caspian/wiki/Architecture.zh) | [العربية](https://github.com/Iman/caspian/wiki/Architecture.ar) | [اردو](https://github.com/Iman/caspian/wiki/Architecture.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Architecture.tr) |
| Panel and configuration | [English](https://github.com/Iman/caspian/wiki/Panel-and-Configuration) | [فارسی](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.fa) | [Русский](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ru) | [中文](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.zh) | [العربية](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ar) | [اردو](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.tr) |
| Security and privacy | [English](https://github.com/Iman/caspian/wiki/Security-and-Privacy) | [فارسی](https://github.com/Iman/caspian/wiki/Security-and-Privacy.fa) | [Русский](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ru) | [中文](https://github.com/Iman/caspian/wiki/Security-and-Privacy.zh) | [العربية](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ar) | [اردو](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Security-and-Privacy.tr) |
| Development and testing | [English](https://github.com/Iman/caspian/wiki/Development-and-Testing) | [فارسی](https://github.com/Iman/caspian/wiki/Development-and-Testing.fa) | [Русский](https://github.com/Iman/caspian/wiki/Development-and-Testing.ru) | [中文](https://github.com/Iman/caspian/wiki/Development-and-Testing.zh) | [العربية](https://github.com/Iman/caspian/wiki/Development-and-Testing.ar) | [اردو](https://github.com/Iman/caspian/wiki/Development-and-Testing.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Development-and-Testing.tr) |
| Troubleshooting and known defects | [English](https://github.com/Iman/caspian/wiki/Troubleshooting) | [فارسی](https://github.com/Iman/caspian/wiki/Troubleshooting.fa) | [Русский](https://github.com/Iman/caspian/wiki/Troubleshooting.ru) | [中文](https://github.com/Iman/caspian/wiki/Troubleshooting.zh) | [العربية](https://github.com/Iman/caspian/wiki/Troubleshooting.ar) | [اردو](https://github.com/Iman/caspian/wiki/Troubleshooting.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Troubleshooting.tr) |
| Releases and maintenance | [English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) |
| Licence and credits | [English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr) |
| Documentation map | [English](https://github.com/Iman/caspian/wiki/Documentation-Map) | [فارسی](https://github.com/Iman/caspian/wiki/Documentation-Map.fa) | [Русский](https://github.com/Iman/caspian/wiki/Documentation-Map.ru) | [中文](https://github.com/Iman/caspian/wiki/Documentation-Map.zh) | [العربية](https://github.com/Iman/caspian/wiki/Documentation-Map.ar) | [اردو](https://github.com/Iman/caspian/wiki/Documentation-Map.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Documentation-Map.tr) |
| Translations | [English](https://github.com/Iman/caspian/wiki/Translations) | [فارسی](https://github.com/Iman/caspian/wiki/Translations.fa) | [Русский](https://github.com/Iman/caspian/wiki/Translations.ru) | [中文](https://github.com/Iman/caspian/wiki/Translations.zh) | [العربية](https://github.com/Iman/caspian/wiki/Translations.ar) | [اردو](https://github.com/Iman/caspian/wiki/Translations.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Translations.tr) |
| Page template | [English](https://github.com/Iman/caspian/wiki/Page-Template) | [فارسی](https://github.com/Iman/caspian/wiki/Page-Template.fa) | [Русский](https://github.com/Iman/caspian/wiki/Page-Template.ru) | [中文](https://github.com/Iman/caspian/wiki/Page-Template.zh) | [العربية](https://github.com/Iman/caspian/wiki/Page-Template.ar) | [اردو](https://github.com/Iman/caspian/wiki/Page-Template.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Page-Template.tr) |

</div>

## Report a problem

Open a [problem report](https://github.com/Iman/caspian/issues/new?template=bug_report.yml). Give the name of the method and the error message.

CAUTION: Do not send your config, your passwords or your server address. A report is public.

## Licence

AGPL-3.0-or-later. [LICENSE](LICENSE) | [NOTICE](NOTICE) | [English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr)

<!-- SNI upstream credits -->

SNI spoofing credits: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0), with WinDivert (LGPL-3.0) on Windows x64.

Credits for the added connection methods:

- WireGuard: [wireguard-go](https://github.com/WireGuard/wireguard-go) (MIT)
- AmneziaWG: [amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go) (MIT)
- TUIC v5, Hysteria 1: [sing-quic](https://github.com/sagernet/sing-quic), [sing](https://github.com/sagernet/sing) (GPL-3.0-or-later)
- AnyTLS: [sing-anytls](https://github.com/anytls/sing-anytls) (GPL-3.0-or-later)
- ShadowTLS: [sing-shadowtls](https://github.com/sagernet/sing-shadowtls), [sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks) (GPL-3.0-or-later)
- Mieru: [mieru](https://github.com/enfein/mieru) (GPL-3.0-or-later)
- ShadowsocksR: [mihomo](https://github.com/MetaCubeX/mihomo) (GPL-3.0)
- DNS (dnstt, VayDNS): [VayDNS](https://github.com/net2share/vaydns) (CC0-1.0)
- Juicity: parts adapted from [juicity](https://github.com/juicity/juicity) and [daeuniverse/outbound](https://github.com/daeuniverse/outbound) (AGPL-3.0)
- NaiveProxy: Caspian code, written from the public [naiveproxy](https://github.com/klzgrad/naiveproxy) description
- Tor: not included. You install it.

[Third-party licences, source versions, and credits](docs/THIRD-PARTY.md).

## Star history

<a href="https://www.star-history.com/#iman/caspian&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=iman%2Fcaspian&type=date&theme=dark&legend=top-left">
    <img alt="Star history chart of Caspian" src="https://api.star-history.com/chart?repos=iman%2Fcaspian&type=date&legend=top-left">
  </picture>
</a>
