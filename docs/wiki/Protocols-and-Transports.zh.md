<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Protocols-and-Transports) | [فارسی](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa) | [Русский](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru) | [中文](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh) | [العربية](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.tr) | [اردو](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ur)

</div>

<a id="protocols-and-transports"></a>
# 协议和传输



[Caspian维基](https://github.com/Iman/caspian/wiki/Home.zh)

> 本指南来自现有的自述文件。其测量结果保留其原始日期；此文档移动不会报告新的测试运行。
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="what-you-can-paste-and-what-it-will-refuse"></a>
## 你可以粘贴什么，它会拒绝什么

你把配置带来。这是盒子接受的内容，取自代码
接受而不是从愿望清单中选择。每一行都根据
`internal/link` 和固定发动机。

|  | 它有效 | 被拒绝了 |
|---|---|---|
| 分享链接 | `vless://` `vmess://` `ss://` `socks://` `trojan://` `hysteria2://` `hy2://` `tuic://` `anytls://` `wireguard://` `naive+https://` `mierus://` `mieru://` `juicity://` `hysteria://` `ssr://` | `naive+quic://` `snell://` `ssh://` |
| 粘贴文档 | Clash 和 Clash.Meta YAML、完整的 xray JSON 配置或由其组成的 JSON 数组（v2rayN 或 v2rayNG 的“Custom”配置、为 xray 提供的 BPB 订阅）、每行一个链接列表、base64 订阅 blob, sing-box JSON, SIP008, WireGuard / AmneziaWG `.conf` | 订阅 URL、base64 包装的 Clash 文档、代理经由另一个 outbound 拨号的 xray JSON 配置、第一行是注释的文本 |
| 交通 | `raw`（也写为 `tcp`）、`ws`、`grpc`、`httpupgrade`、`xhttp`（也写为 `splithttp`）、`kcp` 和`mkcp` | `h2`、`h3`、`http`、`quic`、`gun` |
| 安全 | `none`、`tls`、`reality` | `xtls`（传统类型）、`allowInsecure` |
| VLESS流量 | `xtls-rprx-vision`、`xtls-rprx-vision-udp443` 或无 | 所有其他值 |

该拒绝列中的 `h2` 和 `h3` 是传输名称。 HTTP/2 和 HTTP/3
本身携带：`type=xhttp` 和 `security=tls`，以及 TLS ALPN
决定哪个。参见【HTTP/2和HTTP/3都承载了，在不同的下
名称](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#http2-and-http3-are-carried-under-a-different-name)。

有六件事让人们感到惊讶，所以它们在这里而不是在脚注中：

列表中的每一项都可以使用。粘贴四十台服务器后，面板会全部列出供您选择；在您选择之前使用第一项。 `ss://`和`socks://`需要base64形式 他们的用户信息，简单的 `method:password@host` 拼写是 拒绝了。 REALITY 仅适用于 `raw`、`xhttp` 和 `grpc`，因此将其与 WebSocket 在粘贴时被引擎拒绝，而不是稍后失败。 `security=` 在这里必须是小写，即使引擎本身不是 注意，大写的 `TLS` 将返回给您 `none`。 `plugin=` `ss://` 链路上的参数将被忽略，无需说明。以及订阅 粘贴到配置框中的 URL 被拒绝，因为该框采用配置： 地址放在它旁边的订阅字段中，Caspian 只获取它 当你按下按钮时，穿过隧道。

完整的 xray JSON 配置只读取其中的代理，其他一概不读。每个对象是列表中的一个条目，
以其 remarks 字段命名。从每个对象中取标记为 proxy 的 outbound，否则取第一个使用代理协议的
outbound；其 stream 设置按原样保留，包括 finalmask、套接字选项、TCP 的 HTTP 头以及 TLS
指纹、ALPN 和服务器名。配置中的 inbounds、路由、DNS、policy 和其他 outbounds 会被忽略，
因为这些由盒子自己决定。不含代理服务器的配置会被拒绝，例如代理是 freedom outbound 的
BPB 条目。通过 dialer proxy 或 proxy settings 链接到另一个 outbound 的代理同样会被拒绝：
请把分片放进代理自身的 finalmask，BPB 本来就是这样写的。

完整的图片，包括其中哪些携带了真实字节以及哪些
已被证明在硬件上端到端地捕获了退出地址，正在
[协议和传输](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#protocols-and-transports)。这是三个不同的
声明和这个项目不会让它们变得模糊。

<a id="protocols-and-transports-1"></a>
## 新的方式和格式

新的方式和格式包含在 v0.3.0 中。

可以粘贴并运行 WireGuard、AmneziaWG、TUIC v5 和 AnyTLS，也可以粘贴 sing-box JSON 和 SIP008。Clash 配置中还可以包含 `wireguard`、`tuic` 和 `anytls` 代理。在列表中，新种类的链接排在原有种类之后编号，因此已保存的选择仍指向同一台服务器。

四种方式都传输 TCP 和 UDP。`test/tunnel` 中的自动化测试让流量经过用公开库搭建的服务器。凡是会改变连接方式或连接目标、而本设备无法照做的设置，都会被拒绝，不会被悄悄丢弃。

### WireGuard

粘贴 WireGuard `.conf` 文件、`wireguard://` 链接、sing-box 的 `wireguard` endpoint 或 Clash 的 `wireguard` 代理。

```
[Interface]
PrivateKey = CLIENT_PRIVATE_KEY
Address = 10.66.0.2/32

[Peer]
PublicKey = SERVER_PUBLIC_KEY
AllowedIPs = 0.0.0.0/0
Endpoint = 192.0.2.1:51820
```

会被拒绝：多于一个 peer；不含 `0.0.0.0/0` 的 `AllowedIPs`；缺失或错误的密钥；`PostUp`、`Table`、`FwMark` 以及其他会执行命令或改变路由的行。`DNS` 行会被忽略，因为 DNS 由本设备决定。与服务器之间使用 UDP，屏蔽 UDP 的网络会屏蔽它。

### AmneziaWG

粘贴带有 AmneziaWG 各行的 `.conf` 文件。设备读取 `Jc`、`Jmin`、`Jmax`、`S1`、`S2`、`H1` 到 `H4`、`I1` 到 `I5`、`J1` 到 `J3` 以及 `Itime`。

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

会被拒绝：较新的设置 `S3`、`S4` 和报头范围，以及 WireGuard 中被拒绝的所有内容。与服务器之间使用 UDP。

### TUIC v5

粘贴 `tuic://` 链接、sing-box 的 `tuic` outbound 或 Clash 的 `tuic` 代理。

```
tuic://11111111-2222-4333-8444-555555555555:PASSWORD@192.0.2.1:443?alpn=h3&congestion_control=bbr&sni=example.com
```

链接中读取的参数是 `congestion_control`、`udp_relay_mode`、`alpn`、`sni`、`allow_insecure` 和 `pcs`。其他参数会被拒绝，`disable_sni` 和版本 4 的 `token` 也会被拒绝。证书会被验证，引擎拒绝 `allow_insecure=1`。与服务器之间使用 UDP。

### AnyTLS

粘贴 `anytls://` 链接、sing-box 的 `anytls` outbound 或 Clash 的 `anytls` 代理。

```
anytls://PASSWORD@192.0.2.1:443/?sni=example.com
```

链接中读取的参数是 `sni`、`insecure`、`alpn`、`fp` 和 `pcs`。必须使用基于 TCP 的 TLS，引擎拒绝 `insecure=1`。与服务器之间使用 TCP。UDP 在该连接内部传输，因此服务器必须支持 UDP over TCP 版本 2。

### sing-box JSON 和 SIP008

从 sing-box 文档中只提取服务器：outbound 和 WireGuard endpoint。它的路由、DNS 和分组会被忽略。`detour`、多路复用、客户端证书或未知的混淆方式会被拒绝。SIP008 文档中的每台服务器都会被读取，需要插件的服务器会被拒绝。

```json
{"outbounds":[{"type":"tuic","server":"192.0.2.1","server_port":443,
  "uuid":"11111111-2222-4333-8444-555555555555","password":"PASSWORD",
  "tls":{"enabled":true,"server_name":"example.com"}}]}
```

```json
{"version":1,"servers":[{"server":"192.0.2.1","server_port":8388,
  "method":"aes-256-gcm","password":"PASSWORD"}]}
```

### 限制

SNI 欺骗不适用于以上任何方式。面板通过建立 TCP 连接检查服务器是否应答。对经 UDP 访问的服务器（WireGuard、AmneziaWG、TUIC v5、Juicity、Hysteria 1、Hysteria2 以及基于 UDP 的 Mieru）以及 DNS 隧道和 Tor，不做此检查。因此这类服务器即使已经停机，开启时也不会有任何提示。

### 另外八种方式

另有八种方式可以粘贴并运行：NaiveProxy、ShadowTLS、Mieru、Juicity、Hysteria 1、ShadowsocksR、使用网桥的 Tor 和 DNS 隧道。它们的测试状态见[测试状态](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#test-status)。

| 方式 | 粘贴内容 |
|---|---|
| NaiveProxy | `naive+https://` 链接、naiveproxy 的 `config.json`，或 sing-box `naive` |
| ShadowTLS | 带 `detour` 指向 `shadowtls` 的 sing-box `shadowsocks`，或带 `shadow-tls` 的 Clash `ss` |
| Mieru | `mierus://` 或 `mieru://` 链接，或 Clash `mieru` |
| Juicity | `juicity://` 链接 |
| Hysteria 1 | `hysteria://` 链接、客户端 JSON 配置，或 Clash、sing-box 的 `hysteria` |
| ShadowsocksR | `ssr://` 链接或 Clash `ssr` |
| Tor | 网桥行，每行一个：`obfs4`、`webtunnel`、`meek_lite` 或普通网桥。多行算作一个条目 |
| DNS 隧道 | 一个 JSON 对象，见下文 |

DNS 隧道没有标准分享链接，dnstt 和 VayDNS 都没有，因此 Caspian 接受自定义的 JSON 对象。`transport` 为 `udp`、`dot` 或 `doh`。`resolver` 写作 `host:port`，`doh` 时为 `https` 地址。`username` 和 `password` 可选，用于隧道服务器后面的 SOCKS5 代理。`vaydns` 设为 `true` 时使用 VayDNS 格式。设备让 resolver 走隧道之外的路由。

```json
{"dnstunnel":{"domain":"t.example.com","publicKey":"SERVER_PUBLIC_KEY_64_HEX",
  "transport":"doh","resolver":"https://doh.example.com/dns-query"}}
```

Tor 需要您自行安装，Caspian 不附带也不下载。ShadowTLS、NaiveProxy、DNS 隧道和 Tor 不传输 UDP。Mieru 要求时钟准确。ShadowsocksR 不提供现代意义上的保护，其 `none` 加密方式不加密任何内容。这里的 NaiveProxy 并非 Chromium，更容易被识别。`juicity-server` 会把 UDP 数据包截断到 2048 字节。

使用 ShadowTLS、NaiveProxy、DNS 隧道和 Tor 时，来自您设备的 UDP 会被丢弃，绝不直接发出。域名查询仍然有效，因为设备通过代理以 TCP 询问其解析器。 如果 Hysteria 1 或 ShadowsocksR 服务器关闭了 UDP，域名查询会失败，因为使用这两种方式时设备以 UDP 询问其解析器。

以下会被拒绝：Hysteria 1 的 `faketcp` 和 `wechat-video`；`snowflake` 网桥以及任何带 `proxy=` 或 `targets=` 的网桥行；ShadowTLS 第 1 版；关闭证书校验的配置。

开启前请先安装 Tor：Debian、Ubuntu 和 Raspberry Pi OS 运行 `apt install tor obfs4proxy`（使用 Tor Project 软件源），Fedora 运行 `dnf install tor obfs4`，macOS 运行 `brew install tor obfs4proxy` 或 `sudo port install tor`，Windows 把 Tor Expert Bundle 解压到 `C:\Program Files\Tor`。MacPorts 没有 `obfs4proxy`，因此只能用普通网桥。`webtunnel` 网桥需要 `lyrebird`。缺少组件时面板会显示步骤。Tor 启动最多可能需要三分钟。

<a id="test-status"></a>
## 测试状态

截至 2026 年 12 月 23 日的状态。

- 除 DNS 隧道外的所有新方式，在 Linux 上、隧道设备关闭的情况下，通过了与互联网上一台真实服务器的测试。网页流量通过测试；支持 UDP 的方式，其 UDP 也通过测试。
- Tor 仅用 `obfs4` 网桥测试过。
- 一部手机在 Windows 11 上通过 VLESS REALITY 和 TUIC 使用过热点。
- 一部手机在 Raspberry Pi 5 上通过 VLESS REALITY 使用过热点，互联网和热点都使用内置 Wi-Fi，2.4 GHz。

未测试：

- 真实服务器上的 DNS 隧道。
- 其他新方式经热点使用。
- 商业服务商。
- `webtunnel` 和 `meek_lite` 网桥。
- 速度。
- 在同时运行 Docker 的计算机上使用 Caspian。
- 本版本的 macOS 热点。

在 Windows 上，如果 Caspian 服务崩溃，热点会停止，计算机重新使用它自己的互联网连接。

## 协议和传输

共享链接包含三个独立的内容，它有助于将它们分开：
代理协议、承载它的传输以及封装的加密层
围绕该交通工具。使用 TLS 的 WebSocket 上的 VLESS 链接和 VLESS 链接
通过普通 TCP 与 REALITY 是相同的协议，达到相同的类型
服务器通过两条不同的路线。他们以不同的方式失败。

代理协议是上面列出的方案。 VLESS 是最常见的一种
本文档的示例使用它，因为 REALITY 就是为此而构建的。什么都没有
在设备中是特定于它的。解析器产生一个描述，
`internal/xcfg` 围绕它编写了一个引擎文档，以及盒子的其余部分
不知道它承载的是哪个协议。

传输来自 xray-core，并在供应商的解析器中命名：

- `tcp`，也写作`raw`
- `ws`，用于 WebSocket
- `httpupgrade`
- `xhttp`，该协议以前称为 SplitHTTP。两种拼写都解析
- `grpc`
- `kcp` 和 `mkcp`，用于 mKCP

`h2`、`http`、`h3` 和 `quic` 不在该列表中。此引脚的引擎版本
删除了它们，因此请求链接的链接会被拒绝而不是进行，并且
`internal/link` 中的 `TestRemovedTransportsAreRefusedWithASentence` 认为
拒绝到位。

拒绝读起来的好坏取决于进入的路线。一份命名为“拒绝”的 Clash 文档
得到一个关于交通的句子。 `type=` 参数中的相同传输
在共享链接上，通用的“粘贴文本中没有任何内容是代理”
链接此框理解”，这是正确的但没有帮助。
`TestRemovedTransportInAURIIsReportedLessWell` 引脚不同，所以它是
已知的差距而不是惊喜。

<a id="http2-and-http3-are-carried-under-a-different-name"></a>
### HTTP/2 和 HTTP/3 以不同的名称进行承载

被拒绝 `type=h2` 或 `type=quic` 并不意味着盒子不能说出它们。
这意味着拼写发生了变化。 XHTTP 取代了两者，它选择它的 HTTP
来自 TLS ALPN 而不是来自传输名称的版本：

| 你想要什么 | 写什么 |
|---|---|
| HTTP/3，即 QUIC | `type=xhttp` 与 `security=tls`、`alpn=h3` 和 `mode=stream-one` |
| HTTP/2 | `type=xhttp` 与 `security=tls` 以及任何不完全是 `h3` 的 ALPN |
| QUIC，无 XHTTP | `hysteria2://` 链接，底层是 QUIC，需要 `alpn=h3` |

钥匙完好无损地到达发动机：`internal/xcfg` 将出站作为
不透明的 JSON 并且从不对其进行解码，因此 `alpn`、`mode`、`xmux` 和 QUIC 调整
块到达时与粘贴时完全相同。

四个细节决定你是得到h3还是默默得到别的东西：

`alpn` 必须恰好是一个值，并且该值必须是 `h3`。写作
`alpn=h3,h2` 为您提供 HTTP/2 且没有任何警告，因为引擎需要一个列表
任何其他长度作为版本 2 的请求。REALITY 每当
它存在，所以 REALITY 和 h3 是互斥的，将它们配对得到
你是h2而不是错误。必须显式设置 `mode`，因为
默认解析为 `packet-up` 而不是 `stream-one` 形状引擎
名称作为 QUIC 的替代品。和 `downloadSettings`，用于分割上传和
下载，与`mode: stream-one`一起被拒绝；该组合需要
`stream-up`。

词汇上的一个冲突值得直白地说明，因为它读起来就像
矛盾：`type=h3` 被拒绝，`alpn=h3` 为必填项。他们是
不同的领域。第一个命名了一种不再存在的传输；第二个
命名 TLS 内部协商的协议。

这些配置被盒子接受并验证。他们还没有
从这里开始针对实时服务器进行驱动，因此将该行视为引擎的行
能力，而不是这个项目所观察到的工作。

安全层为`reality`、`tls`或`none`。

并非每种组合都同样有用。 REALITY 通常与普通配对
TCP，因为它的整个方法是借用真实站点的TLS握手，所以
将其包装在另一个 TLS 层中就违背了这一点。 WebSocket、HTTPUpgrade 和
XHTTP 的存在看起来就像普通的 Web 流量一样，用于检查
连接，并且它们通常与 TLS 配对，原因与普通连接相同
网站是。带有 `security=none` 的 WebSocket 是一种需要三思而后行的形状
关于。它是线路上的明文，只有当有其他内容时才有意义
已经提供了加密，例如 CDN 在前面终止 TLS
服务器。

<a id="three-different-claims-kept-apart"></a>
### 三种不同的主张，分开

下面的区别是本文档中最重要的内容。阅读
列标题位于行之前。

| 索赔 | 它依靠什么 | 它的价值是什么 |
|---|---|---|
| 解析器接受它 | `internal/link`，以及承诺的黄金引擎文档 | 文档稳定。没有拨打任何电话 |
| 它携带字节 | `test/tunnel`，一个真正的环回xray核心服务器 | 流量通过协议移动。没有退出IP、没有设备、没有互联网 |
| 端到端已被证明 | `test/hardware`，热点上的真实手机 | 真实流量离开盒子，出口地址被捕获并命名 |

<a id="what-has-carried-bytes-through-a-real-server"></a>
### 什么通过真实服务器携带字节

由 `test/tunnel` 添加。解析器接受的每个方案都是端到端驱动的
针对真实的 xray-core 实例，根据该模块自身的依赖项构建，并且
通过 `internal/engine` 使用的相同加载器加载。客户端是
产品路径，未修改：`link.Parse`，然后 `xcfg.Build`，然后
`engine.Engine.Start`。没有配置是手写的。

| 协议 | 运输 | 安全 | 携带HTTP请求 |
|---|---|---|---|
| VLESS | TCP（原始） | 无 | 是的 |
| 虚拟梅斯 | TCP（原始） | 无 | 是的 |
| Shadowsocks，aes-256-gcm | TCP（原始） | 无 | 是的 |
| 袜子 | TCP（原始） | 无 | 是的 |
| Trojan | TCP（原始） | TLS，由摘要固定 | 是的 |
| Hysteria2 和 `hy2` 别名 | 奎克 | TLS，由摘要固定 | 是的 |
| NaiveProxy | HTTP/2 | TLS | 是的 |
| ShadowTLS v3 | tcp (raw) | TLS + Shadowsocks | 是的 |
| Mieru | tcp (raw) | Mieru | 是的 |
| Juicity | QUIC | TLS | 是的 |
| Hysteria 1 | QUIC | TLS | 是的 |
| ShadowsocksR | tcp (raw) | aes-256-ctr | 是的 |
| DNS 隧道 (dnstt) | DNS / UDP | Noise | 是的 |
| Tor | tcp (raw) | Tor | 是的 |
| TUIC v5 | QUIC | TLS，由摘要固定 | 是的 |
| AnyTLS | TCP（原始） | TLS，由摘要固定 | 是的 |
| WireGuard | UDP | WireGuard | 是的 |
| AmneziaWG | UDP | AmneziaWG | 是的 |

四个控件阻止跳过隧道通过的请求，并且所有四个控件
运行而不是在散文中断言。客户永远不会被告知在哪里
来源是，并被赋予 `.invalid` 名称和诱饵端口。名称
无法解析，如果机器上有解析器，套件会大声说出来
无论如何都会回答它。来源不仅检查请求的处理地点
它到达了。诱饵计算自己的点击次数，隧道请求必须添加
没有。 `TestEveryCarriageProofCanFail` 和
`TestTheProofRejectsARequestThatDidNotGoThroughTheTunnel` 是什么让这些
控制证据而不是意图。

请严格按字面理解每一行。每一行只覆盖其列中写明的传输方式和安全层。没有任何一行测试 REALITY，因为它的服务器端需要一个真实的握手目标。Shadowsocks 只测试了 aes-256-gcm，因为 2022 系列加密算法走另一条代码路径。从 VLESS 到 Hysteria2 的六行只传输一个 TCP 请求，UDP associate 处于关闭状态。全部测试都在本机回环上进行，因此没有记录、也无法记录出口 IP。

最后四行是新增的，与上一段的说明不同。TUIC、WireGuard 和 AmneziaWG 通过 UDP 到达服务器，四种方式也都用 UDP 数据报测试过。TUIC 和 AnyTLS 的测试服务器用各自的库搭建，而不是 xray-core。

TUIC v5 上方的八行是最新增加的。Mieru、Juicity、Hysteria 1 和 ShadowsocksR 也用 UDP 数据报测试过。DNS 隧道一行使用公开的 `dnstt` 服务器。Tor 一行用替身程序代替 `tor`，因此这项自动化测试中不运行真正的 Tor。

`TestEveryProtocolTheParserAcceptsIsDrivenEndToEnd` 读取已接受的方案
列出了 `internal/link` 的源，因此无法添加其他方案
这里没有争论。

<a id="what-has-actually-been-proven-on-hardware"></a>
### 硬件上已经实际证明了什么

下表是捕获出口 IP 时所经过的实际流量。它
不是解析器接受的内容，也不是环回套件携带的内容。

| 协议 | 运输 | 安全 | 经过验证的端到端 |
|---|---|---|---|
| VLESS | TCP（原始） | REALITY | 是的，在三个独立的服务器上 |
| VLESS | ws（WebSocket） | 无，加上 VLESS 加密 | 是的 |
| VLESS | ws（WebSocket） | 传输层安全协议 | 是的，通过 CDN |
| VLESS | http升级 | 传输层安全协议 | 是的，通过 CDN |
| VLESS | xhttp | 传输层安全协议 | 是的 |
| VLESS | tcp (raw) | REALITY | 是，Windows 11 和 Raspberry Pi 5 配手机；出口在计算机上检查，2026 年 12 月 23 日 |
| TUIC v5 | QUIC | TLS | 是，Windows 11 热点配手机；出口为服务器，2026 年 12 月 23 日 |
| VMess、Trojan、Shadowsocks、袜子、Hysteria2、AnyTLS、WireGuard、AmneziaWG, NaiveProxy, ShadowTLS, Mieru, Juicity, Hysteria 1, ShadowsocksR, Tor, DNS | 任何 | 任何 | 不 |

每一个都通过在连接到网络的真实手机上驱动真实的浏览器来证明。
热点。退出地址是从两个独立的来源捕获并匹配的
到服务器的配置名称。使用了三个不同的服务器
每个返回不同的地址，因此不能重复或缓存读取
被误认为是工作隧道。

标注 2026 年 12 月 23 日的两行来自之后用一台服务器进行的测试，上面一段不适用于它们。对于 Windows 11 上的 TUIC，手机上的 IP 检查页面和计算机上的检查都显示了该服务器。对于 Windows 11 和 Raspberry Pi 5 上使用 REALITY 的 VLESS，出口地址在计算机本身上检查，手机经热点正常工作。

未经证实的行并不意味着它已被破坏。这是一个主张
没有人看过从远端发出的数据包，这是另一回事
这是该项目唯一将其视为证据的东西。引擎记录每个
运输产生的信息被固定为黄金文件，因此改变一个人的方式
组成显示为差异。这证明该文件是稳定的并且什么也没说
关于交通是否连接。

<a id="why-a-row-with-no-transport-security-is-still-encrypted"></a>
### 为什么没有传输安全的行仍然被加密

上面的 `security` 列是关于包裹在传输周围的层，并且
`none` 并不意味着“不加密”。这意味着没有 TLS，也没有 REALITY。那
值得精确说明，因为以其他方式阅读会令人震惊
读得太慷慨会更糟。

VLESS 本身不进行加密。这是一个无状态协议，期望
下面的层提供机密性，通常是 REALITY 或
TLS。通过 WebSocket 与 `security=none` 进行 VLESS 链接，仅此而已
线路上的明文，并且每个数据包的退出地址都会被证明
路径上的任何东西都可以读取。

使该行安全的是链接中携带的 VLESS 加密
`encryption=`参数。它是一种混合密钥交换，ML-KEM-768 用于
后量子电阻与 X25519 相结合，应用于 VLESS 层本身
而不是在它下面。所以流量是加密的，加密方式是
旨在防止今天记录它的攻击者的安全的东西
后来有了量子计算机。带有 `encryption=none` AND 的链接
`security=none` 两者都没有，也没有别的东西为它加密。

没有加密的配置也能运行：不带 TLS、REALITY 或 VLESS Encryption 连接公网服务器的 VLESS，连接公网服务器的 SOCKS，以及加密方式为 `none` 的 ShadowsocksR。面板会警告：网络服务商能看到您访问的网站名称和地址，能复制配置中的登录信息，并能读取任何非 HTTPS 的页面。请索取 TLS 或 REALITY 配置。对这类配置，SNI 伪装和 TLS 分片会被拒绝。

这不是噪声协议框架 (noiseprotocol.org)。这里面什么都没有
设备、供应商的共享链接解析器或引擎中实现了噪声。
“噪音”这个词出现在 xray-core 的配置中，表示一些不相关的东西，
用随机字节填充流量以改变其在线上的形状，即
混淆而不是握手。赋予这一行它的东西
机密性是 VLESS 加密，名称很重要，因为两者
提供不同的保证。

2026 年 8 月 30 日测量而非假设。该软件包不会重建
逐个字段出站。它重新序列化解析器生成的内容，并且
协议设置作为一个不透明的斑点运行。这就是为什么参数
幸存下来。这也是为什么如果它停止生存，任何东西都不会损坏：没有领域
会丢失，类型不会改变，其他测试也不会注意到，而
隧道清晰地承载着用户的流量，每张支票仍然是绿色的。
`internal/link` 中的 `TestVLESSEncryptionSurvivesIntoTheEngineDocument` 是
守卫，并且人们看到它在之前的无声降级中失败了
它被保留了。

<a id="a-certificate-name-that-did-not-match-and-the-client-side-fix"></a>
### 证书名称不匹配，以及客户端修复

有一个结果值得记录，因为这是该设备正确的故障
拒绝用纸覆盖。两个配置指向服务器自己的地址
同时在其前面携带 CDN 的 TLS 名称。引擎报告：

```
transport/internet/httpupgrade: failed to dial request ...
  tls: failed to verify certificate: x509: certificate is valid for
  <the apex>, not <the cdn subdomain>
```

该证书与所要求的姓名确实不符，并且
拒绝是你想要的行为。接受它意味着隧道可以
被持有任何证书的任何事物终止。

原因和修复都在客户端，并且没有更改服务器
需要。共享链接带有两个人们认为必须匹配的名称
不是：

```
sni   the name TLS validates the certificate against
host  the name the server routes the request on, an HTTP header
```

失败的链接在两者中都带有 CDN 的名称。通过有效的 CDN，
因为 CDN 拥有它的证书。直指原点吧
不能，因为起源仅持有顶点的证书。将 `sni` 设置为
证书实际携带的名称，并将 `host` 保留为证书的名称
服务器路由：

```
sni=example.com          host=cdn.example.com
```

测量日期：2026 年 8 月 30 日。由于证书错误而失败的两个链接
在那一项更改之后，上面两者都连接了。退出地址捕获自
两个独立的来源并匹配到他们自己的服务器，并且 DNS 泄漏和
在同一运行中通过了失败关闭检查。

因此，如果传输仅在直接指向原点时失败，请比较 `sni`
在您怀疑之前对照原始证书的主体备用名称
运输。 `openssl s_client -connect <address>:443 -servername <name>`
打印服务器实际呈现的内容。

<a id="the-panel-takes-a-pasted-link-and-not-an-image"></a>
### 该面板采用粘贴的链接而不是图像

设计第 5.2 节中描述了删除 QR 图像，并且**不是
已实施**。 `internal/panel/qr`只是一个编码器，没有处理程序
`internal/panel` 读取分段上传。面板生成的二维码是
手机扫描以加入热点的那个。 [`internal/panel/view.go`](https://github.com/Iman/caspian/blob/main/internal/panel/view.go) 构建它
使用 `qr.Encode` 和 `qr.WiFiJoin`，因此没有图像库，也没有远程服务
参与。



[英语：HTTP/2、HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#http2-and-http3-are-carried-under-a-different-name) | [English](https://github.com/Iman/caspian/wiki/Protocols-and-Transports#protocols-and-transports) | [状态：HTTP/2、HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#http2-and-http3-are-carried-under-a-different-name) | [فارسی](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#protocols-and-transports) | [编码：HTTP/2、HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru#http2-and-http3-are-carried-under-a-different-name) | [Русский](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru#protocols-and-transports) | [中文：HTTP/2、HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#http2-and-http3-are-carried-under-a-different-name) | [中文](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#protocols-and-transports)

<!-- Caspian guide navigation -->

Caspian指南：[设置和支持的协议](https://github.com/Iman/caspian/wiki/Home.zh)·[用于 DPI 规避的 SNI 欺骗：设置和限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。


<!-- English-source-sha256: 5733355af3ab7936493ea5cf33e5354889499939f0d24fbb108c3982a6de291f -->
