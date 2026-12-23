<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Getting-Started) | [فارسی](https://github.com/Iman/caspian/wiki/Getting-Started.fa) | [Русский](https://github.com/Iman/caspian/wiki/Getting-Started.ru) | [中文](https://github.com/Iman/caspian/wiki/Getting-Started.zh) | [العربية](https://github.com/Iman/caspian/wiki/Getting-Started.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Getting-Started.tr) | [اردو](https://github.com/Iman/caspian/wiki/Getting-Started.ur)

</div>

# Getting started



[For connection diagrams, cable-first setup, service restarts, and common errors, read the home-user troubleshooting guide.](https://github.com/Iman/caspian/wiki/Troubleshooting)

[Caspian wiki](https://github.com/Iman/caspian/wiki/Home)

> This guide comes from the existing README. Its measurements retain their original dates; this documentation move does not report a new test run.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

## What it is for

The audience is somebody who was given a working config by a person they trust,
and who wants the devices in the room to work. They will not open a terminal,
read a log, or edit a file. After the install, every action happens in the
panel. See [`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md), sections 5.1 and 5.2.

The engine is xray-core v26.11.9 (Go module version `v1.260327.1-0.20261109052709-676eaf66f8f0`), linked into the binary rather than
downloaded. The share-link parser is the MIT `share` package from XTLS/libXray,
vendored at tag v26.3.27 under `third_party/libxray-share/` with its own licence
kept beside it.

`supportedSchemes` in [`internal/link/link.go`](https://github.com/Iman/caspian/blob/main/internal/link/link.go) accepts sixteen schemes: `vless`,
including REALITY, plus `vmess`, `trojan`, `ss`, `socks`, `hysteria2`, `hy2`,
`naive+https`, `mierus`, `mieru`, `juicity`, `hysteria`, `ssr`, `tuic`, `anytls` and `wireguard`. Anything else, including `snell`, is refused by
name. WireGuard and AmneziaWG `.conf` files, sing-box JSON and SIP008 go in the
same box.

The new methods and formats are in v0.3.0.

Eight further methods can be pasted and run: NaiveProxy, ShadowTLS, Mieru, Juicity, Hysteria 1, ShadowsocksR, Tor with bridges and a DNS tunnel. The new methods, except the DNS tunnel, passed a test with a real server on 23 December 2026. Most of them are not tested through a hotspot. See [Test status](https://github.com/Iman/caspian/wiki/Protocols-and-Transports#test-status). Tor must be installed by you; Caspian ships none and downloads none. ShadowTLS, NaiveProxy, the DNS tunnel and Tor carry no UDP. Mieru needs a correct clock. ShadowsocksR gives no modern protection, and its cipher `none` encrypts nothing. NaiveProxy here is not Chromium and is easier to recognise. `juicity-server` cuts UDP packets to 2048 bytes.

A config with no encryption also runs: VLESS to a public server without TLS, REALITY or VLESS Encryption, SOCKS to a public server, and ShadowsocksR with the cipher `none`. The panel warns that the internet provider can see the names and addresses of the sites visited, can copy the login in the config, and can read any page that is not HTTPS. Ask for a TLS or REALITY config. Fake SNI and TLS splitting are refused for such a config.

## What it needs

Connecting needs Windows 10 version 2004 (build 19041) or later. On an older
Windows, back to version 1607, Caspian installs and the panel opens and says
what that version cannot do. Current releases include Windows 10 version 2004 (build 19041) or later and
Windows 11 on x64 and ARM64, macOS 13 or later on Intel and Apple Silicon, and
Linux on x86_64, ARM64, ARMv7 and ARMv6. Android and iOS
are not gateway hosts; phones and tablets join the Caspian Wi-Fi as clients.

[`internal/netcfg/testdata/PROVENANCE.md`](https://github.com/Iman/caspian/blob/main/internal/netcfg/testdata/PROVENANCE.md) records the machine this has been
developed and measured against: a Raspberry Pi 5 Model B Rev 1.0, Debian 13
(trixie), kernel 6.18.34+rpt-rpi-2712 aarch64, nftables 1.1.3, iw 6.9,
iproute2 6.15.0, brcmfmac on phy0, NetworkManager rendered by netplan.

[`install.sh`](https://github.com/Iman/caspian/blob/main/install.sh) refuses, before it touches the machine, anything that is not Linux
on x86_64, aarch64, armv7l or armv6l, with systemd 240 or newer, run as root.
Each refusal names what it found.

The Linux and Raspberry Pi backend uses one of the arrangements below, or one built-in radio for both the internet and the hotspot. See [`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md), section 4.7. The current
macOS backend uses wired Ethernet for the internet connection and built-in
Wi-Fi for the hotspot. Windows uses a Wi-Fi adapter that supports Mobile
Hotspot.

```mermaid
flowchart LR
    subgraph modea["Mode A, measured"]
        A1["Ethernet<br/>brings the internet in"] --- A2["Built-in WiFi<br/>becomes the hotspot"]
    end
    subgraph modeb["Mode B, never run on real hardware"]
        B1["Built-in WiFi<br/>brings the internet in"] --- B2["USB adapter reporting AP support<br/>becomes the hotspot"]
    end
```

Mode B has never been run. `PROVENANCE.md` records that the target has exactly
one radio and no USB device attached, so every mode B fixture in the tree is
authored rather than captured.

One radio for both works only when the radio and its driver allow it. On 23 December 2026 a Raspberry Pi 5 ran the internet connection and the hotspot on its one built-in radio, on one channel, and a phone used the hotspot.

**In the measurement of 30 August 2026, bringing the hotspot up cost the box
its own WiFi.** The `brcmfmac` driver refuses `iw phy phy0 interface add ap0 type __ap`
with `Input/output error (-5)`, even though `iw list` advertises the
combination. So the appliance falls back to taking over `wlan0`: it releases the
interface from NetworkManager, strips the address it holds on the house network,
and retypes it. Both the refusal and the successful takeover sequence are
measured and recorded in `PROVENANCE.md`. The panel and the log say what that
costs before it happens. Test: `TestTheTakeoverSaysWhatItCost`. The result of 23 December 2026 differs from this one. The reason is not established.

Creating a second interface stays the first choice, because when it works it
costs the user nothing. The fallback is reached only after the first choice has
been tried and refused, and the first plan is torn down completely before the
second is applied.



<!-- SNI upstream credits -->

SNI spoofing credits: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0), with WinDivert (LGPL-3.0) on Windows x64.
[Third-party licenses, source versions, and credits](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md).

<!-- Caspian guide navigation -->

Caspian guides: [setup and supported protocols](https://github.com/Iman/caspian/wiki/Home) · [SNI spoofing for DPI circumvention: setup and limits](https://github.com/Iman/caspian/wiki/SNI-Spoofing).
