<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Troubleshooting) | [فارسی](https://github.com/Iman/caspian/wiki/Troubleshooting.fa) | [Русский](https://github.com/Iman/caspian/wiki/Troubleshooting.ru) | [中文](https://github.com/Iman/caspian/wiki/Troubleshooting.zh) | [العربية](https://github.com/Iman/caspian/wiki/Troubleshooting.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Troubleshooting.tr) | [اردو](https://github.com/Iman/caspian/wiki/Troubleshooting.ur)

</div>

<a id="troubleshooting-for-home-users"></a>
# 家庭用户故障排查

建议先这样连接：用以太网线把路由器连接到运行 Caspian 的计算机。用该计算机的内置 Wi-Fi 建立热点。在 Linux 上，也可以使用兼容的 USB Wi-Fi 适配器。这样，互联网连接和热点使用不同的适配器。这是推荐的入门接法，但不是经过测量的速度保证。

<a id="wi-fi-country-is-not-set"></a>
## 未设置 Wi-Fi 国家/地区

默认使用自动检测。除非 Caspian 无法检测，否则请将 **Country**（国家/地区）留空。如果看到 “Wi-Fi country is not set”（未设置 Wi-Fi 国家/地区），请选择 **Set Wi-Fi country**（设置 Wi-Fi 国家/地区）打开 **Advanced settings**（高级设置）。输入计算机所在国家或地区的两个字母代码，保存，然后重新开启 Caspian。保存的选择在服务重新启动后仍然有效。要恢复自动检测，请清空该栏并保存。Caspian 不会默认采用 IR，也不会根据面板语言或代理服务器来选择国家。

如果您安装的版本没有显示 Country 栏，说明这一恢复功能属于 issue #3 的更新内容。请记录您的 Caspian 和 Linux 版本、适配器接法，以及在更新后的面板中选择 Country 是否解决问题。请不要发送私人配置或完整日志。即使有人报告手动执行 iw 命令有效，也不能证明应用必须更改系统的无线设置。本次更改不包括自动执行 iw reg set。

<a id="choose-your-connection"></a>
## 选择连接方法

在下面的示意图中，[1] 是您的上网路由器，[2] 是运行 Caspian 的计算机，[3] 是您的手机或其他设备。ETH 表示以太网线。USB 以太网适配器用于接入互联网。USB Wi-Fi 适配器用于建立无线连接。两者的作用不同。

```text
A  [1] --ETH--> [2] --built-in Wi-Fi--> [3]
B  [1] --ETH--> [2] --USB Wi-Fi-------> [3]
C  [1] --Wi-Fi A--> [2] --Wi-Fi B----> [3]
D  [1] --Wi-Fi--> [2: one radio] --Wi-Fi--> [3]
```

| Caspian 的上网方式 | 供设备连接的热点 | Linux / Raspberry Pi | macOS |
|---|---|---|---|
| A. 以太网 | 内置 Wi-Fi | 支持，前提是驱动能够建立热点 | 支持的接法 |
| B. 以太网 | 外接 USB Wi-Fi | 需要支持接入点（AP）模式的 Linux 驱动 | Caspian 不支持将其用作热点 |
| C. Wi-Fi 适配器 A | 另一个 Wi-Fi 适配器 B | 适配器 B 需要支持 AP 模式 | 不支持外接 USB Wi-Fi 热点 |
| D. Wi-Fi | 同一个 Wi-Fi 无线模块 | 有条件支持：驱动必须允许同时作为客户端和接入点，两者可能共用信道 | 内置无线模块不支持 |

这是当前程序能够配置或会拒绝的接法。它们不代表每一种适配器、系统更新或笔记本电脑都经过认证。能够加入家庭网络的 Wi-Fi 适配器，不一定能建立热点。Linux 的 USB 接法只经过模拟测试。现有的实机记录不能证明每种 USB 适配器都能使用。在 macOS 上，请按文档所述使用以太网和内置 Wi-Fi。插入 USB Wi-Fi 适配器并不能解除这一限制。

当用同一个 Wi-Fi 适配器同时上网和建立热点时，两者使用同一个信道。某些 5 GHz 信道不允许建立热点。在 Linux 和 Raspberry Pi 上，Caspian 会提示这一点，并且不启动热点。请任选一种办法：用网线连接互联网，并让本计算机断开该 Wi-Fi 网络；让本计算机改为连接 2.4 GHz 的 Wi-Fi 网络；或者增加第二个能够建立热点的 Wi-Fi 适配器。并非每个 USB 适配器都能做到。

<a id="connect-first-then-start"></a>
## 先连接，再启动

1. 请在运行 Caspian 的计算机上操作，不要只用连接热点的手机操作。停止热点会使该手机掉线。

2. 保持 Caspian 处于关闭状态。用以太网线连接路由器上可用的 LAN 口和计算机。在打开应用之前，先插好 USB 以太网适配器或受支持的 USB Wi-Fi 适配器。

3. 检查计算机的网络设置：以太网必须显示已连接。如果 Wi-Fi 也处于连接状态，能打开网页并不能证明网线可以上网。请断开家庭 Wi-Fi 网络后再检查一次。无线功能本身保持开启，供热点使用。

4. 在 Caspian 仍然关闭的情况下，打开一个平时在此网络上能正常访问的网站。如果打不开，请先解决网线、路由器连接或网络登录认证问题。Caspian 需要现成的互联网连接。

5. 打开 Caspian 及其网页面板。如果面板服务正在运行，在该计算机上使用地址 http://127.0.0.1:8088/。在手机上，这个地址指向手机本身，而不是运行 Caspian 的计算机。

6. 检查面板中选择的上网连接和热点适配器。先使用自动选择。如果 Caspian 选错了连接，请把上网连接选为以太网，把热点适配器选为您要用的 Wi-Fi 适配器。USB 适配器的名称各不相同，不要照抄他人指南中的接口名称。

7. 保存您的代理配置以及热点名称和密码。如果有设备找不到 5 GHz 网络，请先使用 2.4 GHz 频段。请填写您实际所在的国家或地区代码。如无特别原因，信道保持自动。

8. 按下开关开启 Caspian 一次，然后等待结果。Caspian Control 显示 **Ready**（就绪）表示后台服务有响应。隧道和热点的状态请查看网页面板。用一部手机连接新的 Wi-Fi 网络，然后打开一个网站测试。

<a id="if-you-changed-a-cable-or-adapter"></a>
## 更换网线或适配器之后

停止 Caspian，完成连接更改，重复上述上网检查，然后再启动。关闭浏览器或控制窗口不一定会停止后台服务。反复点击无法使不支持的适配器正常工作。

在 Mac 上，打开 Caspian Control，选择 **Advanced options**（高级选项），再选择 **Restart services**（重新启动服务）。等待操作完成后重新打开面板。如果 Caspian 处于关闭状态，请开启它。重新启动会中断已连接设备的网络，并可能使面板关闭。已保存的代理和热点设置保持不变。

对于使用标准 systemd 安装脚本安装的 Linux，下面的命令会重新启动两个 Caspian 服务。请在运行 Caspian 的计算机上，通过本地终端或热点停止后仍能保持的其他连接执行。此命令不适用于 macOS、Windows 或没有 systemd 的容器。

```bash
sudo systemctl restart caspian.service caspian-panel.service
```

命令完成后，重新打开面板，必要时开启 Caspian。如果某个服务仍然失败，请保留错误信息，用于下面的问题报告。避免反复重新启动。不要为了让错误消失而删除配置或关闭防火墙。网页面板中的 **Advanced**（高级）> **Put it back and start again**（还原并重新启动）会尝试用保存的设置恢复网络。它与重新启动服务不同，设备可能会掉线。

<a id="find-the-symptom"></a>
## 按症状查找

| 现象 | 接下来检查什么 |
|---|---|
| 启动 Caspian 之前就无法上网 | 换一根网线或换一个路由器 LAN 口。确认操作系统显示以太网已连接。在 Caspian 关闭时完成网络要求的登录认证。 |
| 唯一的 Wi-Fi 适配器已被占用 | 在 Linux 上，使用以太网，或另加一个支持 AP 模式的适配器。用单个无线模块实现 Wi-Fi 转 Wi-Fi 需要驱动支持，并可能共用一个信道。在 macOS 上，用以太网接入，用内置 Wi-Fi 建立热点。 |
| 没有能建立热点的适配器 / 找不到适配器 | 能连接 Wi-Fi 不代表支持 AP 模式。在 Linux 上，检查适配器的 Linux 驱动和 AP 能力。在 Mac 上，外接 USB Wi-Fi 适配器不能用作 Caspian 的热点。 |
| 适配器忙，或热点无法启动 | 停止 Caspian。让准备用作热点的适配器断开它连接的其他网络，但不要断开上网用的适配器。停止您开启的其他热点。在 Caspian 关闭时检查是否有冲突的 VPN，然后重试。 |
| 手机找不到热点 | 确认网页面板显示热点正在运行。靠近一些，尝试 2.4 GHz，并检查国家/地区设置。当信道被固定时，它跟随上网 Wi-Fi 的信道，仅更改热点信道无法改变它。 |
| 手机能看到 Wi-Fi 但无法连接 | 使用热点密码，不是面板密码。改名或改密码之后，先让手机忘记原来保存的 Wi-Fi，再重新连接。如果手机一直停在获取地址，请重新启动 Caspian 一次；如果问题再次出现，请报告错误。 |
| 手机已连接，但网页打不开 | 检查是否处于流量切断状态（**Traffic cut**）；如果您本想放行流量，请恢复。阅读隧道错误信息。检查计算机的日期和时间。配置能被读取，但其中的服务器可能已经不可用，请询问提供方它是否仍然有效。测试时暂时关闭手机的移动数据，以免测到别的连接。 |
| Caspian Control 显示 Ready，但网页面板为红色 | Ready 只确认后台服务有响应。网页面板报告隧道和热点的状态。请记下它显示的准确信息，不要反复重新安装。 |
| 停止或重新启动后面板打不开 | 服务运行后，在运行 Caspian 的计算机上通过 http://127.0.0.1:8088/ 重新连接。热点停止时，手机就失去了通往面板的网络路径。局域网访问默认关闭。 |
| 睡眠、拔掉扩展坞或换网络后出现故障 | 唤醒计算机，重新连接网线和适配器，在 Caspian 关闭时确认能上网，然后再启动。当其他设备依赖其热点时，请让主机保持唤醒。 |
| macOS 阻止应用运行 | 按 macOS 安装指南操作。“开发者无法验证”的警告和指明恶意软件名称的检测结果需要区别处理。不要绕过指出木马或其他恶意软件的警告。 |

<a id="check-the-configuration-format"></a>
## 检查配置格式

Caspian 接受 VLESS、VMess、Shadowsocks、SOCKS、Trojan 和 Hysteria2 链接（包括别名 hy2）。它还接受受支持的 Clash/Clash.Meta YAML、完整的 Xray JSON 配置（单个配置，或由多个配置组成的 JSON 数组，例如为 xray 提供的 BPB 订阅）、链接列表和 base64 订阅内容。它使用您在列表中选择的那一项。订阅地址可以保存在配置旁边，按下按钮时通过隧道刷新。请向提供方索取实际受支持的配置，而不是账户密码或网页链接。

它还接受 TUIC、AnyTLS 和 WireGuard 链接，WireGuard 和 AmneziaWG 的 `.conf` 文件，sing-box JSON 和 SIP008。这些新的连接方式和配置格式包含在 v0.3.0 中。

支持的传输方式名称包括 raw/tcp、ws、grpc、httpupgrade、xhttp/splithttp 和 kcp/mkcp。协议、传输方式和安全层设置必须相互兼容，并非每种组合都能工作。不要为了通过检查而给不支持的协议改名。限制和测试依据见协议指南。

<a id="messages-about-the-new-methods"></a>
## 新连接方式的提示信息

这些新的连接方式和配置格式包含在 v0.3.0 中。

| 面板提示的情况 | 处理方法 |
|---|---|
| WireGuard 配置列出了多个服务器 | 索取只有一个 `[Peer]` 的配置 |
| 只有部分互联网流量经过服务器 | `AllowedIPs` 必须包含 `0.0.0.0/0` |
| WireGuard 密钥缺失或不完整 | 重新复制整个文件 |
| 某项设置不受支持 | 索取更简单的配置，不带链式代理、插件或额外混淆 |
| 缺少内容或格式不正确 | 索取一份新的配置 |
| 使用经 UDP 连接的服务器时，开关打开了，但什么都加载不出来 | 启动时不检查这类服务器，因此服务器停机不会报告。请询问提供方服务器是否正常 |
| 未安装 Tor 或网桥所需的程序 | 按面板中的步骤操作，然后重新开启 |
| 找到了 Tor，但其他用户可以修改该程序 | 按常规方法重新安装 |
| Tor 配置已开启，但网页还打不开 | 等待 Tor 启动，最长三分钟 |

另外还可以粘贴并运行八种连接方式：NaiveProxy、ShadowTLS、Mieru、Juicity、Hysteria 1、ShadowsocksR、使用网桥的 Tor 和 DNS 隧道。除 DNS 隧道外，这些新方式已于 2026 年 12 月 23 日通过真实服务器测试。其中大多数尚未经热点测试。参见[测试状态](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#test-status)。Tor 必须由您自行安装。Caspian 不附带 Tor，也不下载 Tor。ShadowTLS、NaiveProxy、DNS 隧道和 Tor 不承载 UDP。Mieru 要求时钟准确。ShadowsocksR 不提供现代水准的保护，它的 `none` 加密方式不加密任何数据。此处的 NaiveProxy 不使用 Chromium，更容易被识别。`juicity-server` 会把 UDP 数据包截断为 2048 字节。

没有加密的配置也能运行，包括：连接公网服务器且不使用 TLS、REALITY 或 VLESS Encryption 的 VLESS，连接公网服务器的 SOCKS，以及加密方式为 `none` 的 ShadowsocksR。面板会发出警告：您的网络运营商可以看到您访问的网站名称和地址，可以复制配置中的登录信息，还可以读取任何非 HTTPS 的页面。请向提供方索取 TLS 或 REALITY 配置。对于没有加密的配置，SNI 欺骗和 TLS 分片会被拒绝。

<a id="ask-for-help-without-sharing-secrets"></a>
## 求助时不要泄露秘密信息

请使用问题报告表单，并告诉我们：Caspian 版本，操作系统或发行版及其版本，接法是以太网转 Wi-Fi 还是 Wi-Fi 转 Wi-Fi，每个适配器是内置还是外接，启动前能否上网，完整准确的错误信息，以及已经尝试过的步骤。如果您知道适配器的芯片组或驱动名称，也请提供。不要附上序列号。

不要发布代理链接、订阅内容、配置文件、密码、密钥、二维码、公网 IP 地址、家庭 Wi-Fi 名称、MAC/BSSID 地址、含个人信息的主机名，也不要发布未经检查的日志或截图。只复制简短的错误信息，并删除其中的标识信息。不要为了获得支持而把面板暴露到互联网，也不要在路由器上做端口转发。

<a id="known-limitations-and-evidence"></a>
## 已知限制与依据

缺陷记录中列出了安全和恢复方面的不足。本页的排查步骤并不能消除这些缺陷。例如，当其他程序删除了防火墙规则集时，Caspian 没有定期检查并恢复它的机制。请避免同时运行另一个网络共享工具。下面的拓扑测试用受控的输入验证配置规划和拒绝逻辑，并不是在您的硬件上进行的实测。

- [安装](https://github.com/Iman/caspian/wiki/Installation.zh)
- [协议详情](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh)
- [报告问题](https://github.com/Iman/caspian/issues/new?template=bug_report.yml)
- [已知缺陷](https://github.com/Iman/caspian/blob/main/docs/DEFECTS.md)
- [代码与测试依据](https://github.com/Iman/caspian/blob/main/internal/netcfg/plan_test.go)
- [macOS：以太网 / Wi-Fi](https://support.apple.com/en-ie/guide/mac-help/mchlp1540/mac)

<!-- Caspian guide navigation -->

Caspian 指南：[安装设置与支持的协议](https://github.com/Iman/caspian/wiki/Home.zh) · [用 SNI 欺骗绕过 DPI：设置与限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。


<!-- English-source-sha256: 0979ed507516e49c93182cd06142cfce340c973a53995b1231a1dd914ef7672f -->
