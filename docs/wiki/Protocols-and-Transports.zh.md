<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Protocols-and-Transports) | [فارسی](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa) | [Русский](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru) | [中文](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh) | [العربية](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.tr) | [اردو](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ur)

</div>

<a id="protocols-and-transports"></a>
# 协议与传输

[Caspian Wiki](https://github.com/Iman/caspian/wiki/Home.zh)

> 本指南的内容取自原有的 README。其中的测量结果保留原来的日期。这次移动文档不代表进行了新的测试。
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="what-you-can-paste-and-what-it-will-refuse"></a>
## 可以粘贴的内容和会被拒绝的内容

配置由您自己提供。下表列出 Caspian 接受的内容，依据的是实际执行接收检查的代码，而不是愿望清单。每一行都用 `internal/link` 和固定版本的引擎实测过。

| | 可以使用 | 会被拒绝 |
|---|---|---|
| 分享链接 | `vless://` `vmess://` `ss://` `socks://` `trojan://` `hysteria2://` `hy2://` `tuic://` `anytls://` `wireguard://` `naive+https://` `mierus://` `mieru://` `juicity://` `hysteria://` `ssr://` | `naive+quic://` `snell://` `ssh://` |
| 粘贴的文档 | Clash 和 Clash.Meta YAML，完整的 xray JSON 配置或由它们组成的 JSON 数组（v2rayN 或 v2rayNG 的 “Custom” 配置、为 xray 提供的 BPB 订阅），每行一个链接的链接列表，base64 订阅内容，sing-box JSON，SIP008，WireGuard / AmneziaWG `.conf` | 订阅网址，经 base64 包装的 Clash 文档，代理经由另一个出站拨号的 xray JSON 配置，第一行是注释的文本 |
| 传输方式 | `raw`（也写作 `tcp`）、`ws`、`grpc`、`httpupgrade`、`xhttp`（也写作 `splithttp`）、`kcp` 和 `mkcp` | `h2`、`h3`、`http`、`quic`、`gun` |
| 安全层 | `none`、`tls`、`reality` | `xtls`（旧式）、`allowInsecure` |
| VLESS flow | `xtls-rprx-vision`、`xtls-rprx-vision-udp443`，或不设置 | 其他任何值 |

拒绝栏中的 `h2` 和 `h3` 是传输方式的名称。HTTP/2 和 HTTP/3 本身是支持的：使用 `type=xhttp` 和 `security=tls`，由 TLS ALPN 决定使用哪一个。参见 [HTTP/2 和 HTTP/3 受支持，但写法不同](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#http2-and-http3-are-carried-under-a-different-name)。

有六点容易让人意外，因此写在正文中，而不是放在脚注里：

列表中的每一项都可以选用。粘贴四十个服务器后，面板会列出它们供您选择。在您选择之前，使用第一个。`ss://` 和 `socks://` 的用户信息必须采用 base64 形式，直接写成 `method:password@host` 会被拒绝。REALITY 只能在 `raw`、`xhttp` 和 `grpc` 上使用，因此与 WebSocket 搭配时，引擎在粘贴时就会拒绝，而不是等到以后才失败。这里的 `security=` 必须使用小写，尽管引擎本身不区分大小写。大写的 `TLS` 会被当作 `none` 反馈给您。`ss://` 链接中的 `plugin=` 参数会被忽略，并且不显示任何提示。粘贴到配置框中的订阅网址会被拒绝，因为该框只接收配置。订阅网址应填入旁边的订阅地址栏。只有当您按下按钮时，Caspian 才通过隧道获取它。

完整的 xray JSON 配置只读取其中的代理服务器，其他内容不读取。每个对象是列表中的一项，以它的 remarks 字段命名。从每个对象中提取标记为 proxy 的出站；如果没有，则提取第一个代理协议出站。它的流设置按原样保留，包括 finalmask、套接字选项、TCP HTTP 头以及 TLS 指纹、ALPN 和服务器名。配置中的入站、路由、DNS、策略和其他出站会被忽略，因为这些由 Caspian 自行决定。不含代理服务器的配置会被拒绝，例如代理项为 freedom 出站的 BPB 条目。通过 dialer proxy 或代理设置经另一个出站串联的代理也会被拒绝。请改为在代理自身的 finalmask 中设置分片，BPB 本身就是这样写的。

完整情况见[协议和传输](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#protocols-and-transports)，其中说明哪些组合实际传输过数据，哪些在真实硬件上做过端到端验证并记录了出口地址。解析器接受、能传输数据、端到端验证是三种不同的结论，本项目不会把它们混为一谈。

<a id="new-methods-and-formats"></a>
## 新的连接方式和配置格式

这些新的连接方式和配置格式包含在 v0.3.0 中。

WireGuard、AmneziaWG、TUIC v5 和 AnyTLS 可以粘贴并运行。sing-box JSON 和 SIP008 也可以。Clash 配置文件中也可以包含 `wireguard`、`tuic` 和 `anytls` 代理。在列表中，新类型的链接编号排在旧类型之后，因此已保存的选择仍指向原来的服务器。

这四种都承载 TCP 和 UDP。`test/tunnel` 中的自动化测试通过用公开库搭建的服务器发送流量。如果某项设置会改变连接方式或连接目标，而 Caspian 无法执行它，该配置会被拒绝，而不是悄悄丢弃这项设置。

<a id="wireguard"></a>
### WireGuard

可以粘贴 WireGuard `.conf` 文件、`wireguard://` 链接、sing-box 的 `wireguard` endpoint 或 Clash 的 `wireguard` 代理。

```
[Interface]
PrivateKey = CLIENT_PRIVATE_KEY
Address = 10.66.0.2/32

[Peer]
PublicKey = SERVER_PUBLIC_KEY
AllowedIPs = 0.0.0.0/0
Endpoint = 192.0.2.1:51820
```

以下情况会被拒绝：多于一个 peer；`AllowedIPs` 中没有 `0.0.0.0/0`；密钥缺失或错误；`PostUp`、`Table`、`FwMark` 等执行命令或更改路由的行。`DNS` 行会被忽略，因为 DNS 由 Caspian 决定。服务器经 UDP 连接，因此阻断 UDP 的网络也会阻断它。

<a id="amneziawg"></a>
### AmneziaWG

粘贴带有 AmneziaWG 参数行的 `.conf` 文件。Caspian 读取 `Jc`、`Jmin`、`Jmax`、`S1`、`S2`、`H1` 至 `H4`、`I1` 至 `I5`、`J1` 至 `J3` 和 `Itime`。

```
[Interface]
PrivateKey = CLIENT_PRIVATE_KEY
Address = 10.66.0.2/32
Jc = 4
Jmin = 40
Jmax = 70
S1 = 15
S2 = 25
H1 = 1111
H2 = 2222
H3 = 3333
H4 = 4444

[Peer]
PublicKey = SERVER_PUBLIC_KEY
AllowedIPs = 0.0.0.0/0
Endpoint = 192.0.2.1:51820
```

以下情况会被拒绝：较新的设置项 `S3`、`S4` 和报头范围，以及所有在 WireGuard 中会被拒绝的内容。服务器经 UDP 连接。

<a id="tuic-v5"></a>
### TUIC v5

可以粘贴 `tuic://` 链接、sing-box 的 `tuic` 出站或 Clash 的 `tuic` 代理。

```
tuic://11111111-2222-4333-8444-555555555555:PASSWORD@192.0.2.1:443?alpn=h3&congestion_control=bbr&sni=example.com
```

读取的链接参数为 `congestion_control`、`udp_relay_mode`、`alpn`、`sni`、`allow_insecure` 和 `pcs`。其他参数会被拒绝，`disable_sni` 和版本 4 的 `token` 也会被拒绝。证书会被校验，引擎拒绝 `allow_insecure=1`。服务器经 UDP 连接。

<a id="anytls"></a>
### AnyTLS

可以粘贴 `anytls://` 链接、sing-box 的 `anytls` 出站或 Clash 的 `anytls` 代理。

```
anytls://PASSWORD@192.0.2.1:443/?sni=example.com
```

读取的链接参数为 `sni`、`insecure`、`alpn`、`fp` 和 `pcs`。必须使用 TCP 上的 TLS，引擎拒绝 `insecure=1`。服务器经 TCP 连接。UDP 在该连接内部传输，因此服务器必须支持 UDP over TCP 版本 2。

<a id="sing-box-json-and-sip008"></a>
### sing-box JSON 和 SIP008

从 sing-box 文档中只提取服务器，即出站和 WireGuard endpoint。它的路由、DNS 和分组设置会被忽略。`detour`、多路复用、客户端证书或未知的混淆方式会被拒绝。从 SIP008 文档中提取每个服务器，需要插件的服务器会被拒绝。

```json
{"outbounds":[{"type":"tuic","server":"192.0.2.1","server_port":443,
  "uuid":"11111111-2222-4333-8444-555555555555","password":"PASSWORD",
  "tls":{"enabled":true,"server_name":"example.com"}}]}
```

```json
{"version":1,"servers":[{"server":"192.0.2.1","server_port":8388,
  "method":"aes-256-gcm","password":"PASSWORD"}]}
```

<a id="limits"></a>
### 限制

SNI 欺骗不适用于上述任何一种方式。面板通过建立 TCP 连接来检查服务器是否响应。对于经 UDP 连接的服务器（WireGuard、AmneziaWG、TUIC v5、Juicity、Hysteria 1、Hysteria2 和使用 UDP 的 Mieru），以及 DNS 隧道和 Tor，面板不做此项检查。因此，这类服务器停机时，启动时不会报告。

<a id="eight-further-methods"></a>
### 另外八种连接方式

另外还可以粘贴并运行八种连接方式：NaiveProxy、ShadowTLS、Mieru、Juicity、Hysteria 1、ShadowsocksR、使用网桥的 Tor 和 DNS 隧道。它们的测试情况见[测试状态](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#test-status)。

| 连接方式 | 粘贴内容 |
|---|---|
| NaiveProxy | `naive+https://` 链接、naiveproxy 的 `config.json`，或 sing-box `naive` |
| ShadowTLS | 带有指向 `shadowtls` 的 `detour` 的 sing-box `shadowsocks`，或带 `shadow-tls` 的 Clash `ss` |
| Mieru | `mierus://` 或 `mieru://` 链接，或 Clash `mieru` |
| Juicity | `juicity://` 链接 |
| Hysteria 1 | `hysteria://` 链接、JSON 客户端配置，或 Clash 或 sing-box 的 `hysteria` |
| ShadowsocksR | `ssr://` 链接或 Clash `ssr` |
| Tor | 网桥行，每行一条：`obfs4`、`webtunnel`、`meek_lite` 或普通网桥。多行算作一项 |
| DNS 隧道 | 一个 JSON 对象，见下文 |

无论是 dnstt 还是 VayDNS，DNS 隧道都没有标准的分享链接，因此 Caspian 采用自己定义的 JSON 对象。`transport` 为 `udp`、`dot` 或 `doh`。`resolver` 为 `host:port`；使用 `doh` 时为 `https` 地址。`username` 和 `password` 是可选项，用于隧道服务器后面的 SOCKS5 代理。将 `vaydns` 设为 `true` 表示使用 VayDNS 线路格式。Caspian 让发往解析器的流量走隧道之外的路由。

```json
{"dnstunnel":{"domain":"t.example.com","publicKey":"SERVER_PUBLIC_KEY_64_HEX",
  "transport":"doh","resolver":"https://doh.example.com/dns-query"}}
```

Tor 必须由您自行安装。Caspian 不附带 Tor，也不下载 Tor。ShadowTLS、NaiveProxy、DNS 隧道和 Tor 不承载 UDP。Mieru 要求时钟准确。ShadowsocksR 不提供现代水准的保护，它的 `none` 加密方式不加密任何数据。此处的 NaiveProxy 不使用 Chromium，更容易被识别。`juicity-server` 会把 UDP 数据包截断为 2048 字节。

使用 ShadowTLS、NaiveProxy、DNS 隧道和 Tor 时，您设备发出的 UDP 会被丢弃，绝不直接发送。域名查询仍然有效，因为 Caspian 通过代理用 TCP 向解析器查询。关闭了 UDP 的 Hysteria 1 或 ShadowsocksR 服务器会导致域名查询失败，因为使用这两种方式时，Caspian 用 UDP 向解析器查询。

以下内容会被拒绝：Hysteria 1 的 `faketcp` 和 `wechat-video`；`snowflake` 网桥以及任何带 `proxy=` 或 `targets=` 的网桥行；ShadowTLS 版本 1；关闭证书校验的配置文件。

请在开启开关之前安装 Tor：在 Debian、Ubuntu 和 Raspberry Pi OS 上运行 `apt install tor obfs4proxy`（从 Tor Project 软件源安装）；在 Fedora 上运行 `dnf install tor obfs4`；在 macOS 上运行 `brew install tor obfs4proxy` 或 `sudo port install tor`；在 Windows 上将 Tor Expert Bundle 解压到 `C:\Program Files\Tor`。MacPorts 没有 `obfs4proxy`，因此在该环境下只有普通网桥可用。`webtunnel` 网桥需要 `lyrebird`。如果缺少任何组件，面板会显示安装步骤。Tor 启动最长可能需要三分钟。

<a id="test-status"></a>
## 测试状态

以下是 2026 年 12 月 23 日的状态。

- 除 DNS 隧道外的所有新连接方式，都在关闭隧道设备的情况下，从 Linux 通过了与互联网上一台真实服务器的测试。网页流量通过；支持 UDP 的方式，UDP 流量也通过。
- Tor 仅用 `obfs4` 网桥做过测试。
- 一部手机在 Windows 11 上通过热点使用过 VLESS REALITY 和 TUIC。
- 一部手机在 Raspberry Pi 5 上通过热点使用过 VLESS REALITY，当时互联网连接和热点都使用内置 Wi-Fi 2.4 GHz。

未测试：

- 真实服务器上的 DNS 隧道。
- 其他新连接方式经热点使用。
- 商业服务商。
- `webtunnel` 和 `meek_lite` 网桥。
- 速度。
- 在同时运行 Docker 的计算机上使用 Caspian。
- 本版本的 macOS 热点。

在 Windows 上，如果 Caspian 服务崩溃，热点会停止，计算机重新使用它自己的互联网连接。

<a id="protocols-and-transports-1"></a>
## 协议和传输

一个分享链接包含三个独立的部分，分开理解会更清楚：代理协议、承载协议的传输方式，以及包在传输方式外面的加密层。带 TLS 的 WebSocket 上的 VLESS 链接，和带 REALITY 的纯 TCP 上的 VLESS 链接，是同一种协议经两条不同路径到达同一类服务器。它们出现故障的方式不同。

代理协议就是上面列出的链接类型。本文档的示例大多使用 VLESS，因为 REALITY 就是为它设计的。Caspian 中没有任何部分是专门针对它的。解析器生成一份描述，`internal/xcfg` 围绕它组装引擎配置文件，其余部分并不知道正在承载哪种协议。

传输方式来自 xray-core，在收录的解析器中命名如下：

- `tcp`，也写作 `raw`
- `ws`，即 WebSocket
- `httpupgrade`
- `xhttp`，即以前称为 SplitHTTP 的协议。两种写法都能解析
- `grpc`
- `kcp` 和 `mkcp`，即 mKCP

`h2`、`http`、`h3` 和 `quic` 不在该列表中。本项目固定使用的引擎版本已经删除了它们，因此要求使用它们的链接会被拒绝，而不会传输数据。`internal/link` 中的 `TestRemovedTransportsAreRefusedWithASentence` 保证这种拒绝行为不变。

拒绝提示是否清楚，取决于配置的输入途径。指定这些传输方式的 Clash 文档会得到一句关于传输方式的说明。而在分享链接的 `type=` 参数中指定同一传输方式时，只会得到通用提示 “nothing in the pasted text was a proxy link this box understands”（粘贴的文本中没有 Caspian 能识别的代理链接）。这个提示没有错，但帮助不大。`TestRemovedTransportInAURIIsReportedLessWell` 记录了这一差异，使它成为已知的不足，而不是意外。

<a id="http2-and-http3-are-carried-under-a-different-name"></a>
### HTTP/2 和 HTTP/3 受支持，但写法不同

`type=h2` 或 `type=quic` 被拒绝，并不表示 Caspian 不支持这些协议，只是写法改变了。XHTTP 取代了两者，它根据 TLS ALPN 而不是传输方式名称来选择 HTTP 版本：

| 您需要的 | 写法 |
|---|---|
| HTTP/3（即 QUIC） | `type=xhttp`，加上 `security=tls`、`alpn=h3` 和 `mode=stream-one` |
| HTTP/2 | `type=xhttp`，加上 `security=tls` 和任何不是单独 `h3` 的 ALPN |
| 不使用 XHTTP 的 QUIC | `hysteria2://` 链接，其底层是 QUIC，需要 `alpn=h3` |

这些键值原样传给引擎：`internal/xcfg` 把出站当作不解析的 JSON 传递，从不解码，因此 `alpn`、`mode`、`xmux` 和 QUIC 调优参数与粘贴时完全一致。

有四个细节决定您得到的是 h3，还是在没有提示的情况下得到别的版本：

`alpn` 必须只有一个值，且该值必须是 `h3`。写成 `alpn=h3,h2` 会得到 HTTP/2，并且没有任何警告，因为引擎把任何长度不是一的列表都视为请求版本 2。只要存在 REALITY，就强制使用 HTTP/2，因此 REALITY 和 h3 不能同时使用；两者搭配时得到的是 h2，而不是错误。`mode` 必须明确设置，因为默认值会解析为 `packet-up`，而不是引擎指定用来替代 QUIC 的 `stream-one`。用于上下行分离的 `downloadSettings` 不能与 `mode: stream-one` 同时使用，该组合需要 `stream-up`。

有一处用词冲突需要说明，因为它看起来自相矛盾：`type=h3` 会被拒绝，而 `alpn=h3` 是必需的。它们是不同的字段。前者指一种已经不存在的传输方式，后者指在 TLS 内部协商的协议。

Caspian 接受并校验这些配置。但它们尚未从本项目向真实服务器做过实测，因此请把这些行理解为引擎具备的能力，而不是本项目亲眼验证过可用。

安全层可以是 `reality`、`tls` 或 `none`。

并非每种组合都同样实用。REALITY 通常搭配纯 TCP，因为它的原理是借用真实网站的 TLS 握手，再套一层 TLS 就失去了意义。WebSocket、HTTPUpgrade 和 XHTTP 的目的是让检查连接的一方看到普通的网页流量。它们通常搭配 TLS，原因与普通网站使用 TLS 相同。使用 `security=none` 的 WebSocket 需要特别慎重。它在线路上是明文，只有当别处已经提供加密时才合理，例如服务器前面有终结 TLS 的 CDN。

<a id="three-different-claims-kept-apart"></a>
### 三种不同的结论，分开说明

下面的区分是本文档中最重要的内容。请先看列标题，再看各行。

| 结论 | 依据 | 说明什么 |
|---|---|---|
| 解析器接受 | `internal/link`，以及已提交的基准（golden）引擎配置文件 | 生成的文件是稳定的。没有发起任何连接 |
| 能传输数据 | `test/tunnel`，回环地址上的真实 xray-core 服务器 | 流量通过了该协议。没有出口 IP，没有整机环境，没有互联网 |
| 端到端验证通过 | `test/hardware`，热点上的真实手机 | 真实流量离开了 Caspian 设备，出口地址被记录并确认 |

<a id="what-has-carried-bytes-through-a-real-server"></a>
### 哪些组合通过真实服务器传输过数据

这部分由 `test/tunnel` 完成。解析器接受的每种链接类型，都与一个真实的 xray-core 实例做端到端测试。该实例由本模块自身的依赖构建，并用 `internal/engine` 所用的同一个加载器加载。客户端一侧是未经修改的产品代码路径：先是 `link.Parse`，然后是 `xcfg.Build`，最后是 `engine.Engine.Start`。没有任何手写的配置。

| 协议 | 传输方式 | 安全层 | 能否传输 HTTP 请求 |
|---|---|---|---|
| VLESS | tcp (raw) | 无 | 能 |
| VMess | tcp (raw) | 无 | 能 |
| Shadowsocks, aes-256-gcm | tcp (raw) | 无 | 能 |
| SOCKS | tcp (raw) | 无 | 能 |
| Trojan | tcp (raw) | TLS，按摘要校验证书 | 能 |
| Hysteria2，以及别名 `hy2` | QUIC | TLS，按摘要校验证书 | 能 |
| NaiveProxy | HTTP/2 | TLS | 能 |
| ShadowTLS v3 | tcp (raw) | TLS + Shadowsocks | 能 |
| Mieru | tcp (raw) | Mieru | 能 |
| Juicity | QUIC | TLS | 能 |
| Hysteria 1 | QUIC | TLS | 能 |
| ShadowsocksR | tcp (raw) | aes-256-ctr | 能 |
| DNS 隧道 (dnstt) | DNS / UDP | Noise | 能 |
| Tor | tcp (raw) | Tor | 能 |
| TUIC v5 | QUIC | TLS，按摘要校验证书 | 能 |
| AnyTLS | tcp (raw) | TLS，按摘要校验证书 | 能 |
| WireGuard | UDP | WireGuard | 能 |
| AmneziaWG | UDP | AmneziaWG | 能 |

有四项对照措施防止绕过隧道的请求通过测试。这四项都实际执行，而不只是文字声明。第一，客户端从不知道源站在哪里，只拿到一个 `.invalid` 域名和一个诱饵服务的端口。该域名无法解析；如果机器上的某个解析器仍然应答了它，测试套件会明确报告。第二，源站检查请求的目标地址，而不只是检查请求是否到达。第三，诱饵服务统计自己收到的请求次数，经隧道的请求不得使次数增加。第四，`TestEveryCarriageProofCanFail` 和 `TestTheProofRejectsARequestThatDidNotGoThroughTheTunnel` 使这些对照措施成为证据，而不只是设想。

每一行只能按字面范围理解。一行只覆盖其各列写明的传输方式和安全层。没有任何一行测试 REALITY，因为它的服务端需要一个真实的握手目标。Shadowsocks 只测了 aes-256-gcm，因为 2022 系列加密走另一条代码路径。从 VLESS 到 Hysteria2 的六行只传输 TCP 请求，UDP associate 处于关闭状态。所有测试都在回环地址上进行，因此没有记录出口 IP，也无法记录。

最后四行是较新增加的，与上一段的说明有所不同。TUIC、WireGuard 和 AmneziaWG 经 UDP 连接服务器，这四种都还用 UDP 数据报做过测试。TUIC 和 AnyTLS 使用由它们各自的库搭建的服务器，而不是 xray-core。

TUIC v5 上面的八行更新。Mieru、Juicity、Hysteria 1 和 ShadowsocksR 也用 UDP 数据报做过测试。DNS 隧道一行使用公开的 `dnstt` 服务器。Tor 一行用替代程序代替 `tor`，因此这项自动化测试中没有运行真正的 Tor。

`TestEveryProtocolTheParserAcceptsIsDrivenEndToEnd` 从 `internal/link` 的源代码中读取受支持的链接类型列表，因此新增一种类型而不在这里增加一行是不可能的。

<a id="what-has-actually-been-proven-on-hardware"></a>
### 在硬件上实际验证过什么

下表列出记录了出口 IP 的真实流量经过的组合。它不是解析器接受的范围，也不是回环测试覆盖的范围。

| 协议 | 传输方式 | 安全层 | 是否端到端验证通过 |
|---|---|---|---|
| VLESS | tcp (raw) | REALITY | 是，在三台不同的服务器上 |
| VLESS | ws (WebSocket) | 无，另加 VLESS Encryption | 是 |
| VLESS | ws (WebSocket) | TLS | 是，经 CDN |
| VLESS | httpupgrade | TLS | 是，经 CDN |
| VLESS | xhttp | TLS | 是 |
| VLESS | tcp (raw) | REALITY | 是，在 Windows 11 和 Raspberry Pi 5 上使用手机测试；出口在计算机上核对，2026 年 12 月 23 日 |
| TUIC v5 | QUIC | TLS | 是，在 Windows 11 热点上使用手机测试；出口为该服务器，2026 年 12 月 23 日 |
| VMess、Trojan、Shadowsocks、SOCKS、Hysteria2、AnyTLS、WireGuard、AmneziaWG、NaiveProxy、ShadowTLS、Mieru、Juicity、Hysteria 1、ShadowsocksR、Tor、DNS | 任意 | 任意 | 否 |

上述各项（标注日期的两行除外）都是在连接热点的真实手机上操作真实浏览器验证的。出口地址从两个独立来源记录，并与配置中指定的服务器核对一致。测试使用了三台不同的服务器，每台返回不同的地址，因此重复的或缓存的读数不会被误认为隧道工作正常。

日期为 2026 年 12 月 23 日的两行来自后来用一台服务器做的测试，上一段的说明不适用于它们。对于 Windows 11 上的 TUIC，手机上的 IP 查询页面和计算机上的检查都显示为该服务器。对于 Windows 11 和 Raspberry Pi 5 上带 REALITY 的 VLESS，出口地址在运行 Caspian 的计算机上核对，手机通过热点工作正常。

某一行未经验证，并不是说它无法工作，而是说还没有人看到数据包从另一端出来。这是两回事，本项目只把后者视为证据。每种传输方式生成的引擎配置文件都以基准文件的形式固定保存，因此组装方式的任何改变都会显示为差异。这只能证明文件稳定，不能说明该传输方式能否连通。

<a id="why-a-row-with-no-transport-security-is-still-encrypted"></a>
### 为什么没有传输层安全的行仍然是加密的

上表中的 `security` 列指包在传输方式外面的那一层。其中的 `none` 不表示“没有加密”，而是表示没有 TLS 也没有 REALITY。这一点必须说清楚：理解成没有加密会引起恐慌，理解得过于乐观则更糟。

VLESS 本身不带加密。它是一种无状态协议，要求由下层提供保密性，下层通常是 REALITY 或 TLS。一个使用 `security=none`、且没有任何其他措施的 WebSocket VLESS 链接，在线路上确实是明文。这样即使出口地址验证通过，路径上的任何一方也能读取每个数据包。

使该行安全的是 VLESS Encryption，它通过链接中的 `encryption=` 参数指定。这是一种混合密钥交换，将用于抵抗量子计算的 ML-KEM-768 与 X25519 结合，在 VLESS 层本身实现，而不是在它下面的层实现。因此流量是加密的，而且所用的加密是按以下目标设计的：即使攻击者今天记录流量、将来拥有量子计算机，仍然保持安全。同时带有 `encryption=none` 和 `security=none` 的链接两者都没有，也没有其他措施为它加密。

没有加密的配置也能运行，包括：连接公网服务器且不使用 TLS、REALITY 或 VLESS Encryption 的 VLESS，连接公网服务器的 SOCKS，以及加密方式为 `none` 的 ShadowsocksR。面板会发出警告：您的网络运营商可以看到您访问的网站名称和地址，可以复制配置中的登录信息，还可以读取任何非 HTTPS 的页面。请向提供方索取 TLS 或 REALITY 配置。对于没有加密的配置，SNI 欺骗和 TLS 分片会被拒绝。

这不是 Noise 协议框架（noiseprotocol.org）。Caspian、收录的分享链接解析器和引擎中，没有任何部分为这一行实现 Noise。xray-core 配置中出现的 “noise” 一词指的是另一回事：用随机字节填充流量以改变它在线路上的形态。那是混淆，不是握手。为这一行提供保密性的是 VLESS Encryption。名称很重要，因为两者提供的保证不同。

以下结论来自 2026 年 8 月 30 日的实测，而不是推测。本软件包不会逐个字段重建出站配置，而是把解析器生成的内容重新序列化，协议设置作为不解析的数据块一起传递。因此该参数能够保留下来。也正因为如此，即使它不再保留，也不会有任何东西报错：没有字段缺失，没有类型改变，没有其他测试会发现，而隧道会在所有检查仍然通过的情况下以明文传输用户流量。`internal/link` 中的 `TestVLESSEncryptionSurvivesIntoTheEngineDocument` 就是防护测试。在保留它之前，已经确认过它在出现这种静默降级时会失败。

<a id="a-certificate-name-that-did-not-match-and-the-client-side-fix"></a>
### 证书名称不匹配和客户端的解决办法

有一个结果值得记录，因为这是 Caspian 正确地拒绝掩盖的一种故障。有两个配置指向服务器自身的地址，但携带的是它前面 CDN 的 TLS 名称。引擎报告：

    transport/internet/httpupgrade: failed to dial request ...
      tls: failed to verify certificate: x509: certificate is valid for
      <the apex>, not <the cdn subdomain>

这是证书确实与请求的名称不匹配，拒绝它正是应有的行为。如果接受它，任何持有任意证书的一方都可以终结这条隧道。

原因和解决办法都在客户端一侧，服务器不需要任何更改。分享链接带有两个名称，人们以为它们必须一致，其实不必：

    sni   the name TLS validates the certificate against
    host  the name the server routes the request on, an HTTP header

出错的链接在两处都填了 CDN 的名称。经 CDN 时可以工作，因为 CDN 持有该名称的证书。直接指向源站时则不行，因为源站只持有主域名的证书。请把 `sni` 设为证书实际包含的名称，`host` 保留为服务器用来路由的名称：

    sni=example.com          host=cdn.example.com

以下结果于 2026 年 8 月 30 日实测。两个此前出现上述证书错误的链接，做了这一处修改后都连接成功。出口地址从两个独立来源记录，并与各自的服务器核对一致；同一次运行中，DNS 泄漏检查和隧道中断时阻断流量的检查也通过了。

因此，如果某种传输方式只在直接指向源站时失败，请先把 `sni` 与源站证书的使用者可选名称（SAN）进行比对，再怀疑传输方式本身。`openssl s_client -connect <address>:443 -servername <name>` 会显示服务器实际出示的证书。

<a id="the-panel-takes-a-pasted-link-and-not-an-image"></a>
### 面板接收粘贴的链接，不接收图片

设计文档第 5.2 节描述了拖入二维码图片的功能，但该功能**尚未实现**。`internal/panel/qr` 只是编码器，`internal/panel` 中没有任何处理程序读取文件上传。面板生成的二维码是供手机扫描加入热点用的。[`internal/panel/view.go`](https://github.com/Iman/caspian/blob/main/internal/panel/view.go) 用 `qr.Encode` 和 `qr.WiFiJoin` 生成它，因此不涉及任何图像库或远程服务。

[English: HTTP/2, HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports#http2-and-http3-are-carried-under-a-different-name) | [English](https://github.com/Iman/caspian/wiki/Protocols-and-Transports#protocols-and-transports) | [فارسی: HTTP/2, HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#http2-and-http3-are-carried-under-a-different-name) | [فارسی](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#protocols-and-transports) | [Русский: HTTP/2, HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru#http2-and-http3-are-carried-under-a-different-name) | [Русский](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru#protocols-and-transports) | [中文: HTTP/2, HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#http2-and-http3-are-carried-under-a-different-name) | [中文](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#protocols-and-transports)

<!-- Caspian guide navigation -->

Caspian 指南：[安装设置与支持的协议](https://github.com/Iman/caspian/wiki/Home.zh) · [用 SNI 欺骗绕过 DPI：设置与限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。


<!-- English-source-sha256: 5733355af3ab7936493ea5cf33e5354889499939f0d24fbb108c3982a6de291f -->
