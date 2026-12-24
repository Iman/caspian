<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Architecture) | [فارسی](https://github.com/Iman/caspian/wiki/Architecture.fa) | [Русский](https://github.com/Iman/caspian/wiki/Architecture.ru) | [中文](https://github.com/Iman/caspian/wiki/Architecture.zh) | [العربية](https://github.com/Iman/caspian/wiki/Architecture.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Architecture.tr) | [اردو](https://github.com/Iman/caspian/wiki/Architecture.ur)

</div>

<a id="architecture-and-data-flow"></a>
# 架构与数据流

[Caspian Wiki](https://github.com/Iman/caspian/wiki/Home.zh)

> 本指南的内容取自原有的 README。其中的测量结果保留原来的日期。这次移动文档不代表进行了新的测试。
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="architecture"></a>
## 架构

<a id="two-processes-one-binary"></a>
### 两个进程，一个程序文件

同一个程序文件以两种角色运行，由子命令选择。这样划分，是为了让解析用户输入、提供 HTTP 服务的部分出现故障时，不会波及持有 root 权限的部分。[`docs/LAYOUT.md`](https://github.com/Iman/caspian/blob/main/docs/LAYOUT.md) 的 “Two processes, one binary” 一节对此有固定的说明。

```mermaid
flowchart LR
    subgraph device["A device joined to the hotspot"]
        BR["Browser<br/>port 8088 on the hotspot address"]
    end

    subgraph panelproc["caspian serve --panel, runs as the caspian account"]
        PANEL["internal/panel<br/>routes, sessions, wording, rendering"]
        STATE["internal/state<br/>the only writer of state.json"]
        LINK1["internal/link<br/>parse the pasted share link"]
        ENG1["internal/engine<br/>Validate only, opens no socket"]
    end

    subgraph privproc["caspian serve --privileged, runs as root"]
        SVC["internal/privsvc<br/>Service.Start, Stop, Cut, Restore, Recover"]
        XCFG["internal/xcfg<br/>compose the engine document"]
        NETCFG["internal/netcfg<br/>routes, nftables, the teardown journal"]
        HOT["internal/hotspot<br/>hostapd and dnsmasq"]
        ENG2["internal/engine<br/>xray-core, in this process"]
    end

    BR --> PANEL
    PANEL --> STATE
    PANEL --> LINK1
    PANEL --> ENG1
    PANEL -->|"/run/caspian/priv.sock<br/>0660 root:caspian"| SVC
    SVC --> XCFG
    SVC --> NETCFG
    SVC --> HOT
    SVC --> ENG2
```

[`cmd/caspian/main.go`](https://github.com/Iman/caspian/blob/main/cmd/caspian/main.go) 在它自己的用法说明中列出这两种角色：

    caspian serve --privileged     root: routes, firewall, access point, engine
    caspian serve --panel          the caspian user: the web panel, nothing privileged

<a id="the-socket-and-why-the-vocabulary-is-closed"></a>
### 套接字，以及指令集合为什么是封闭的

[`internal/panel/priv.go`](https://github.com/Iman/caspian/blob/main/internal/panel/priv.go) 写明了整个划分所依据的规则：“A privileged helper that takes a path and an argument list from its client is not a boundary; it is a way to run anything as root.”（接受客户端传来的路径和参数列表的特权辅助程序不构成边界；它只是一种以 root 身份运行任何东西的途径。）其中的分号是原文的。这句话照原样引用，因为对规则的转述并不是规则本身。

因此，面板无法表达“运行这个”。它只能指定八种操作之一，每种操作的含义由特权一侧决定。`panel.Actions` 就是这个封闭集合。如果接口增加了某个方法而列表中没有对应的名称，`TestActionVocabularyMatchesTheInterface` 会失败。

| 操作 | 特权一侧执行的内容 | 是否改变机器 |
|---|---|---|
| `detect` | 报告网络接口、无线模块的限制和选定的子网 | 否 |
| `status` | 报告引擎阶段、热点状态，以及流量是否被切断 | 否 |
| `start` | 启动隧道和热点 | 是 |
| `stop` | 关闭二者，并按更改日志执行撤销操作 | 是 |
| `recover` | 停止，按日志执行撤销，然后用同一请求重新启动 | 是 |
| `engine-log` | 返回引擎最近的日志行（已隐去敏感内容） | 否 |
| `cut` | 丢弃转发的客户端流量，其他功能保持运行 | 是 |
| `restore` | 恢复转发的客户端流量 | 是 |

一个请求、一个响应、一个连接。一条消息由 4 字节大端序长度和相应字节数的 JSON 组成。在分配内存或解析之前，先将长度与 `maxFrameBytes` 比较，因此超大消息的代价只是读取四个字节并拒绝。未知的 JSON 字段会被拒绝，而不是忽略。每个请求都检查 `protocolVersion`。因此，当某一版本的面板与另一版本的特权服务通信时，会得到一个指明原因的拒绝，而不是某个字段被悄悄解码为零值。

在失败路径上，返回的内容只有一个词：来自一个封闭集合的 `panel.Fault`，或来自另一个封闭集合的 `privsvc.Refusal`。引擎自身的错误文本包含用户的密钥内容，因此只在特权一侧记录日志，然后丢弃。响应中没有任何字段可以携带它。

<a id="who-owns-which-package"></a>
### 各软件包的职责

```mermaid
flowchart TB
    LINK["internal/link<br/>share link in, one outbound out.<br/>Carries no credential in an exported field"]
    XCFG["internal/xcfg<br/>everything around the outbound:<br/>TUN inbound, SOCKS, local DNS, routing"]
    ENGINE["internal/engine<br/>starts and stops xray-core.<br/>Redacts every line on the way in"]
    NETCFG["internal/netcfg<br/>plans the machine, generates the ruleset,<br/>journals the inverse of every change"]
    HOTSPOT["internal/hotspot<br/>renders and supervises hostapd and dnsmasq.<br/>Detects no interface, queries no radio"]
    STATE["internal/state<br/>state.json, atomically, 0600"]
    PANEL["internal/panel<br/>the web interface and the fault vocabulary"]
    PRIVSVC["internal/privsvc<br/>the order of the steps, and the readbacks"]

    PANEL --> LINK
    PANEL --> STATE
    PRIVSVC --> LINK
    PRIVSVC --> XCFG
    PRIVSVC --> NETCFG
    PRIVSVC --> HOTSPOT
    PRIVSVC --> ENGINE
    LINK --> XCFG
    XCFG --> ENGINE
```

`internal/privsvc` 用 `internal/link` 重新解析 `StartRequest.ConfigJSON`，而不是相信面板已经解析过。它还把上网接口与本机自己的默认路由核对，把热点接口与本机自己的 `iw list` 输出核对，把信道与无线模块报告的可用信道核对。

<a id="where-state-lives-and-who-writes-it"></a>
### 状态保存在哪里，由谁写入

两个写入者，两个文件，没有共用文件。任何一个进程都不写另一个进程的文件，因此不需要锁，也不存在更新丢失的问题。[`docs/LAYOUT.md`](https://github.com/Iman/caspian/blob/main/docs/LAYOUT.md) 的 “Who writes what” 一节记录了这一决定，以及它所推翻的早期草案。

```mermaid
flowchart TB
    subgraph panelowns["Written only by caspian serve --panel"]
        SJ["/var/lib/caspian/state.json<br/>0600 caspian. Holds the pasted config<br/>and the hotspot passphrase"]
    end

    subgraph privowns["Written only by caspian serve --privileged"]
        JN["/var/lib/caspian-service/netcfg.journal<br/>0600 root. The inverse of every change,<br/>written before the change"]
        HC["/run/caspian/hostapd.conf<br/>0600 root, tmpfs, rewritten every start"]
        DC["/run/caspian/dnsmasq.conf<br/>0600 root, tmpfs, rewritten every start"]
    end

    subgraph nofile["Held in memory and written to no file"]
        CUT["the cut"]
        EVT["the panel's event list"]
        RING["the engine log ring"]
    end
```

特权一侧完全不读取状态文件。它需要的一切都包含在启动请求中。`TestPrivsvcReadsNoStateFile` 扫描该软件包自身的源代码，一旦发现读取状态文件就会失败。仅靠一条注释做不到这一点。

路径、权限和属主的完整表格见 [`docs/LAYOUT.md`](https://github.com/Iman/caspian/blob/main/docs/LAYOUT.md)。端口也固定在那里：热点上的客户端 DNS 用 53，回环地址上引擎的 DNS 监听用 5354，面板用 8088，回环地址上用于诊断的 SOCKS 入站用 10808。

<a id="how-data-flows"></a>
## 数据如何流动

<a id="a-pasted-share-link-becomes-a-running-tunnel"></a>
### 粘贴的分享链接如何变成运行中的隧道

[`internal/panel/handlers.go`](https://github.com/Iman/caspian/blob/main/internal/panel/handlers.go) 中的 `startNow` 记录了执行顺序，正是这一顺序区分了三种配置故障。在状态 1 和状态 2 都通过之前，不会改动机器上的任何东西。

```mermaid
sequenceDiagram
    autonumber
    participant U as The person at the panel
    participant PA as internal/panel
    participant LK as internal/link
    participant EN as internal/engine
    participant PS as internal/privsvc, root
    participant NC as internal/netcfg
    participant HS as internal/hotspot

    U->>PA: POST /power, on=1
    PA->>LK: link.Parse of the stored text
    Note over LK: State 1. It did not parse.<br/>The user has to fix the text.
    LK-->>PA: a Link that holds no credential in any exported field
    PA->>LK: Link.XrayConfig
    LK-->>PA: one outbound, tagged proxy, nulls removed
    PA->>EN: engine.Validate
    Note over EN: State 2. Read, and unusable as written.<br/>No socket opens. Nothing is dialled.
    PA->>PS: StartRequest over priv.sock
    PS->>PS: clock floor, re-parse, validate against this machine
    PS->>NC: Detect, then PlanNetwork
    PS->>PS: xcfg.Build, then engine.Validate again
    PS->>NC: Apply PreEngineSteps. The firewall is first.
    PS->>NC: AssertHotspotInterfaceReleased
    PS->>EN: Engine.Start. The tunnel device appears here.
    PS->>NC: Apply PostEngineSteps. Each needs the tunnel or engine listener.
    PS->>HS: Supervisor.Start: hostapd, then dnsmasq
    PS->>NC: AssertHotspotIsAccessPoint
    PS->>PS: probe the server
    Note over PS: State 3. The link was fine and the<br/>server did not answer. No rollback:<br/>the box is fully configured and blocking.
    PS-->>PA: nil, or one panel.Fault
```

该流程中有三个细节至关重要。

引擎配置文件分两部分组装，原因各不相同。`internal/link` 只生成出站部分。`internal/xcfg` 生成它周围的所有内容：接收客户端流量的 TUN 入站、用于诊断和临时 macOS 系统代理的回环 SOCKS 入站、本地 DNS 监听、解析器策略和路由规则。这些内容都不取自调用方发送的任何数据。

启动过程中途失败时，会完全撤销。更改日志中已经有每一项更改的撤销操作，它在更改到达内核之前就已写入磁盘。启动失败后，机器保持启动前的原状。

服务器没有响应，并不表示设备只完成了一半配置。每项更改都已成功，防火墙已经生效，由于隧道不传输任何数据，转发的客户端流量处于阻断状态。因此只报告故障，不撤销任何内容。

<a id="the-network-path-of-a-client-packet"></a>
### 客户端数据包的网络路径

```mermaid
flowchart TB
    DEV["A joined device<br/>address from dnsmasq"] --> IF["The hotspot interface"]
    IF --> PRE["nft chain prerouting, type nat<br/>DNS on port 53 is redirected here"]
    PRE --> ROUTE{"Routing decision<br/>ip rule from the hotspot subnet<br/>lookup table 8410"}
    ROUTE -->|"tunnel route present"| TOTUN["oif is the tunnel device<br/>default route in table 8410"]
    ROUTE -->|"tunnel route withdrawn"| TOUP["oif is the uplink"]
    TOTUN --> FW1["nft chain forward, policy drop"]
    TOUP --> FW2["nft chain forward, policy drop"]
    FW1 -->|"iifname hotspot oifname tunnel<br/>ip saddr the hotspot subnet, accept"| POST["nft chain postrouting<br/>deliberately empty, no masquerade"]
    FW2 -->|"iifname hotspot oifname uplink, drop<br/>the leak block, first rule in the chain"| DROP["dropped"]
    POST --> TUN["The tunnel device<br/>a userspace netstack in the engine"]
    TUN --> OB["the outbound tagged proxy"]
    OB --> UP["The uplink<br/>a pinned host route to the server"]
    UP --> SRV["Your server"]
```

防泄漏阻断规则只指明热点接口和上网接口。它不会因隧道消失而失效，因为它不提隧道。所有放行客户端流量的规则都指明隧道，因此隧道消失后这些规则不再匹配，默认策略丢弃全部流量。

所有接口都按名称匹配，从不按索引匹配。索引在规则集加载时解析，因此按索引指定隧道的规则集在隧道未启动时无法加载，而那正是它必须生效的时候。

postrouting 链有意留空。向上网接口做 masquerade（地址伪装），这一行规则就足以在无提示的情况下把 Caspian 变成一台普通路由器。

<a id="what-the-tunnel-disappearing-does-to-that-path"></a>
### 隧道消失后这条路径会怎样

```mermaid
flowchart TB
    GONE["The tunnel stops carrying traffic"] --> Q{"Does the device still exist?"}
    Q -->|"device removed"| WD["The kernel withdraws every route through it"]
    WD --> FB["Client traffic falls back to the main table<br/>and heads for the uplink"]
    FB --> LB["The leak block matches: iifname hotspot oifname uplink, drop"]
    Q -->|"device persists with nothing servicing it"| ENTER["Traffic enters the tunnel device"]
    ENTER --> NOWHERE["Nothing reads it. It goes no further."]
    LB --> SAFE["No client traffic leaves"]
    NOWHERE --> SAFE
```

实际走哪一个分支尚无定论。[`internal/netcfg/testdata/PROVENANCE.md`](https://github.com/Iman/caspian/blob/main/internal/netcfg/testdata/PROVENANCE.md) 记录了 2026 年 8 月 30 日在目标机器上的一次观察：在服务关闭的情况下，`xray0` 仍出现在 NetworkManager 的设备列表中，状态为 `connected (externally)`。本项目没有查明原因，而且引擎并非本项目的代码。两个分支都不会泄漏，也都不依赖于知道实际走哪一个。这就是阻断规则只指明热点接口和上网接口的原因。

<a id="the-dns-path-which-is-not-the-traffic-path"></a>
### DNS 路径，它与流量路径不同

这是人们容易弄错的地方。客户端的 DNS 查询不只是被放行，而是被接管。

```mermaid
flowchart TB
    ASK["A joined device asks whatever resolver it was told to use,<br/>or one hardcoded into it, on port 53"]
    ASK --> RD["nft prerouting on the hotspot:<br/>udp dport 53 and tcp dport 53 redirect to :53<br/>The destination address is rewritten to this box"]
    RD --> DM["dnsmasq, bound to the hotspot interface<br/>/run/caspian/dnsmasq.conf"]
    DM -->|"its only permitted upstream is a loopback address"| LD["the engine's DNS listener<br/>127.0.0.1:5354, inbound tag local-dns-in"]
    LD --> R1["rule ruleTagLocalDNS<br/>inboundTag local-dns-in, outbound dns-out"]
    R1 --> APP["the engine's DNS app<br/>resolvers from internal/xcfg/resolvers.go"]
    APP --> R2["rule ruleTagResolvers<br/>inboundTag resolver-in, outbound proxy.<br/>Above the private-address rule"]
    R2 --> OB["the outbound tagged proxy"]
    OB --> EXIT["the resolver chain, reached from the far end of the tunnel"]
```

这条链路有四个特性，每个特性都有保证它的手段。

重定向会改写目的地址，因此写死了解析器地址的设备由这里应答，而不能连到它指定的那台解析器。场景：“a client cannot reach a resolver of its own choosing”（客户端无法访问自己选择的解析器）。

DHCP 应答只指明本机一次，不指明任何其他解析器。这一点值得单独设一个场景，因为出错时无法察觉：重定向反正会改写数据包，线路上看不出任何异常。场景：“the box offers itself as the resolver and never names another”（设备只把自己作为解析器，从不指明其他解析器）。

`internal/hotspot` 拒绝任何不是回环地址的 dnsmasq 上游。非回环目标意味着每个客户端查询的每个域名都在隧道之外离开本机。在该地址应答的是引擎的监听端口；如果两边的端口不一致，`TestLocalDNSDefaultMatchesTheHotspotUpstream` 会失败。[`docs/LAYOUT.md`](https://github.com/Iman/caspian/blob/main/docs/LAYOUT.md) 称这一对设置是会悄无声息出故障的一对：如果二者不一致，所有已连接设备都无法解析域名，而热点和隧道看起来都正常。

把解析器自身查询送入隧道的规则，排在让私有地址直连的规则之上。因此，位于私有地址的解析器仍经隧道访问，而不是在本地网络上访问。`TestLocalDNSQueriesCannotFallOutToTheUplink` 和 `TestPrivateRangesRouteDirect` 分别保证这两方面。

解析器链本身由三个司法辖区的三家运营方组成：Quad9 的过滤服务、Cloudflare 的 FAMILY 版本和 CleanBrowsing Security。[`internal/xcfg/resolvers.go`](https://github.com/Iman/caspian/blob/main/internal/xcfg/resolvers.go) 记录了选择每一家的理由，以及同一运营方的哪个几乎相同的地址是有意不用的。任何默认设置中都没有 Google 解析器，`TestNoGoogleAnywhereInGeneratedConfigs` 扫描每个生成的配置文件来检查这一点。

其他端口也做了处理，其中有一种无法处理：

```mermaid
flowchart LR
    DOT["DNS over TLS<br/>tcp 853"] --> REJ["reject with tcp reset,<br/>so the device falls back to port 53"]
    DOQ["DNS over QUIC<br/>udp 853"] --> DRP["drop"]
    DOH["DNS over HTTPS<br/>port 443"] --> CAR["carried through the tunnel like any HTTPS.<br/>Not a leak. Not visible to anything here."]
```

<!-- Caspian guide navigation -->

Caspian 指南：[安装设置与支持的协议](https://github.com/Iman/caspian/wiki/Home.zh) · [用 SNI 欺骗绕过 DPI：设置与限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。


<!-- English-source-sha256: 6a4d740f24a08d243a4a2c7eb298f002975b2536e04ba23a779d3ec4542b77d3 -->
