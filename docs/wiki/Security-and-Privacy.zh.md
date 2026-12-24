<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Security-and-Privacy) | [فارسی](https://github.com/Iman/caspian/wiki/Security-and-Privacy.fa) | [Русский](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ru) | [中文](https://github.com/Iman/caspian/wiki/Security-and-Privacy.zh) | [العربية](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Security-and-Privacy.tr) | [اردو](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ur)

</div>

<a id="security-and-privacy"></a>
# 安全与隐私

[Caspian Wiki](https://github.com/Iman/caspian/wiki/Home.zh)

> 本指南的内容取自原有的 README。其中的测量结果保留原来的日期。这次移动文档不代表进行了新的测试。
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="what-it-guarantees"></a>
## 保证的内容

本节的每一项都有依据：`internal/netcfg/testdata/` 中生成的防火墙输出、某个指名的测试，或代码库中记录的实测结果。[`docs/BEHAVIOUR.md`](https://github.com/Iman/caspian/blob/main/docs/BEHAVIOUR.md) 是可读的承诺清单。其中的每个标题都是 `test/bdd/` 中一个场景的名称，每个场景都配有一个对应的注入缺陷。因此，“这个测试确实能发现它声称要发现的问题”本身也是一项测试结果。

<a id="forwarded-client-traffic-fails-closed-and-the-block-does-not-need-the-tunnel"></a>
### 隧道中断时，转发的客户端流量会被阻断，而且阻断不依赖隧道

forward 链的默认策略是 `drop`。其中第一条规则是防泄漏阻断规则，它只指明热点接口和上网接口：

    iifname "wlan0" oifname "eth0" drop comment "fail-closed: client traffic never leaves by the uplink"

所有放行客户端流量的规则都指明隧道设备。因此，隧道消失后，这些规则不再匹配，默认策略丢弃全部流量。阻断规则本身不会因隧道消失而失效，因为它根本不提隧道。所有接口都按名称匹配，从不按索引匹配，因此在没有隧道时规则集也能加载，而这正是最需要它的时候。postrouting 链有意留空。

场景：“with the tunnel gone, nothing lets client traffic out by the uplink”（隧道消失后，任何客户端流量都不能从上网接口流出）。辅助分析测试：`TestWithoutInterfaceRemovesOnlyTheRulesNamingIt`。

<a id="the-kill-switch-covers-the-boxs-own-traffic-too"></a>
### 断网开关也覆盖运行 Caspian 的设备自身的流量

output 链为 `policy drop`，并有一份指名的放行清单。这些放行项是逐一列举目标机器上实际运行的程序得出的，而不是靠抽样观察流量。生成的规则集中，每一项都附有说明其理由的读数：NetworkManager 的 DHCP 客户端套接字、systemd-timesyncd、DNS、回环接口、隧道设备、IPv6 邻居发现，以及代理服务器。代理服务器**按地址**放行，而不是按端口放行，因此使用 UDP 443 端口的传输方式不会在无提示的情况下失效。有一项放行是依据推理而非实测添加的，规则中也注明了这一点：运行 Caspian 的设备在热点上作为 DHCP 服务器作出应答。conntrack 无法覆盖它，因为 DHCP 应答与请求没有相同的元组。

触发试验以及更重要的反向对照记录在 `PROVENANCE.md` 的 “The three provocations, run with the policy loaded” 一节。测试：`TestRestrictedEgress_PermitList`、`TestRestrictedEgress_AcceptsEstablishedBeforeItDropsAnything`、`TestRestrictedEgress_ServerIsPermittedByAddressNotPort`。

这样做的代价写在规则集文件开头，用户不必自己发现：Caspian 开启期间，在这台设备的命令行中执行 apt update 命令会失败。

在 Windows 上，如果 Caspian 服务崩溃，对计算机自身流量的这项保护不再有效：计算机重新使用它自己的互联网连接。2026 年 12 月 23 日实测。

<a id="there-is-an-emergency-cut-that-does-not-take-the-hotspot-with-it"></a>
### 紧急切断功能不会关闭热点

关闭 Caspian 会同时关闭热点，使按下开关的那部手机掉线。因此另有一个单独的控制按钮：它丢弃转发的客户端流量，同时让热点、DHCP、DNS 和面板保持运行。参见 [`internal/privsvc/cut.go`](https://github.com/Iman/caspian/blob/main/internal/privsvc/cut.go) 以及 [`internal/panel/priv.go`](https://github.com/Iman/caspian/blob/main/internal/panel/priv.go) 中的面板操作 `cut`。

切断状态只存在于运行期间，从不写入磁盘，因此拔掉电源即可撤销。测试：`TestCuttingClientTrafficLeavesTheWayBack`、`TestACutIsNeverWrittenDown`、`TestACutDoesNotSurviveARestart`、`TestForwardCut_StopsClientsAndKeepsThePanelReachable`。

各控制按钮及其停止的内容见[面板与配置](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.zh)。

<a id="it-reads-the-interface-back-from-the-kernel-instead-of-trusting-a-process"></a>
### 从内核读回接口状态，而不是仅凭进程判断

进程已经启动，并不能证明它工作正常。这是实际发生过的故障。[`internal/privsvc/readback.go`](https://github.com/Iman/caspian/blob/main/internal/privsvc/readback.go) 的文件开头记录：2026 年 8 月 30 日，服务在日志中称自己正在 `wlan0` 上运行热点，而 `wlan0` 当时仍是家庭网络中的一个客户端。hostapd 进程存在，但其控制套接字没有响应。房间里的一部手机列出了十一个网络，其中没有我们的热点。而 dnsmasq 正在用 DHCPNAK 应答别人局域网上一台陌生人的设备。

在 `netcfg.AssertHotspotInterfaceReleased` 证明热点接口空闲之前，任何程序都不得绑定到它。在 `AssertHotspotIsAccessPoint` 读回一个广播预期名称的接入点之前，任何程序都不报告自己正在运行。测试：`TestNothingBindsToTheHotspotInterfaceUntilItIsProvedFree`、`TestTheServiceDoesNotReportRunningUntilTheAccessPointReadsBackAsOne`、`TestAnAccessPointBroadcastingAnotherNameIsNotOurs`、`TestTheReleaseIsReadBackBeforeAnythingBindsAndTheAccessPointAfter`。

<a id="you-get-your-wifi-back"></a>
### 您的 Wi-Fi 会恢复原状

每一项网络更改在执行**之前**，都会连同它的撤销操作写入 `/var/lib/caspian-service/netcfg.journal`。关闭时按相反顺序执行这些撤销操作。这份更改日志保存在磁盘上而不是内存中，因此进程被杀或断电都不会丢失它。如果运行 Caspian 的设备在更改过程中异常停止，它会先按日志执行撤销，然后才检查机器状态或应用新的更改。

接管 Wi-Fi 接口的过程逐步记入更改日志。正向步骤及其撤销操作已在目标机器上运行过，记录在 `PROVENANCE.md` 的 “The release sequence has been run on the target” 一节。四条命令依次执行，八秒之后，撤销操作使该设备带着原来的地址回到原来的网络。

有一项更改有意不设撤销操作，`TestPlan_InvariantsHoldOnEveryModelledMachine` 保证它是唯一的一项：启用热点接口。退出时关闭无线模块比保持开启更糟，因为机器自身的 Wi-Fi，以及用户正在查看的面板，可能就在它上面。

场景：“turning the switch off returns every change the box made”（关闭开关会撤销 Caspian 所做的每项更改）、“a teardown replayed from the journal of a killed process undoes the same changes”（根据被杀进程的日志执行撤销，可撤销相同的更改）、“a box killed halfway through cleans up before it does anything else”（中途被终止的 Caspian 会先清理，再做其他事情）。测试：`TestJournal_RecordsInverseBeforeTheChange`、`TestTeardown_ReplaysInExactReverseOrder`、`TestRecover_UndoesAJournalLeftByAKilledProcess`、`TestTheTakeoverReleasesTheInterfaceItSaysItWillRelease`。

如果某项撤销操作失败，防火墙自身的撤销操作会被**暂缓**，不予执行。这样，如果运行 Caspian 的设备无法撤销路由更改，它会保留阻断规则。测试：`TestTheFirewallIsNotRemovedWhenAnEarlierInverseFailed`。

<a id="the-pasted-config-never-reaches-a-screen-a-log-or-a-readable-file"></a>
### 粘贴的配置不会出现在屏幕、日志或可读文件中

整个流程产生的全部内容都会检索是否含有粘贴的凭据：

- 每条错误信息和每条显示给用户的消息
- Caspian 的日志行
- 面板对配置的描述
- 为诊断而显示的已保存设置
- 生成的防火墙规则
- 生成的 DHCP 和 DNS 配置
- 引擎自身的日志
- 磁盘上的更改日志
- 从无特权的面板传给特权服务的请求

以上各处都不含凭据。测试还检查凭据确实出现在它必须出现的两个位置，因此不会因为配置丢失而蒙混通过。

场景：“the pasted credential never reaches a screen, a log or a readable file”（粘贴的凭据不会出现在屏幕、日志或可读文件中）、“the hotspot password reaches the access point and nothing else”（热点密码只传给接入点）。测试：`TestPastedConfigNeverAppearsInAResponseOrALog`、`TestFailedConfigPathsDoNotEchoTheInput`、`TestStartRequestRedactsItself`、`TestNoCredentialReachesTheAdvancedView`、`TestTheServerAddressNeverAppearsInADiagnosticLine`。

<a id="the-panel-asks-the-internet-for-nothing-on-its-own"></a>
### 面板不会自行向互联网请求任何内容

浏览器加载的每个样式表、脚本和图标都用 `go:embed` 编入程序文件。参见 [`internal/panel/assets.go`](https://github.com/Iman/caspian/blob/main/internal/panel/assets.go)。面板完全不使用网络字体：样式表的字体列表全部是系统字体，支持波斯语的字体排在前面。

隐私方面的理由是：远程资源会让第三方知道每个打开面板的人的地址。更重要的理由是可用性。隧道中断时面板也必须能够加载，而那正是用户需要它的时候。

这里有两道机制，而不是一道。`TestNoAssetReferencesAnExternalURL` 和 `TestNoRenderedPageReferencesAnExternalURL` 扫描所有资源和每个渲染出的页面，查找绝对网址。`setSecurityHeaders` 发送 `default-src 'none'`，并把列出的每一类来源都设为 `'self'`，因此即使有外部引用通过了测试，浏览器也会拒绝它。除测试代码外，`internal/panel` 中没有任何出站 HTTP 客户端。

Caspian 唯一为获取内容而发出的请求是订阅刷新，由用户按下按钮触发。它在特权部分而不是面板中运行。如果引擎未运行，它在打开任何套接字之前就被拒绝。它经由引擎自身的回环 SOCKS 入站拨号，主机名交给代理处理，不在本地解析。因此，数据和域名查询都不会到达您的网络运营商。没有定时器，开机时不刷新，隧道建立时也不刷新。

生成的配置中也不指定任何 Google 解析器，不使用任何 `geoip:` 或 `geosite:` 规则，因为二者都会让这个只需安装一个经过校验的程序文件的产品重新依赖下载。测试：`TestNoGoogleAnywhereInGeneratedConfigs`、`TestGoogleResolverIsRejectedAtTheSource`。场景：“the box needs no download and asks no Google server anything”（运行 Caspian 的设备无需下载任何内容，也不向任何 Google 服务器发送请求）。

<a id="privilege-is-split"></a>
### 权限分离

`caspian serve --privileged` 以 root 身份运行，负责路由、防火墙、接入点和引擎。它只通过 unix 套接字接收一组数量很少的指定操作，从不接收由用户输入拼成的命令。`caspian serve --panel` 以无特权的 `caspian` 账户运行，只负责网页界面。指令集合和帧格式见[架构](https://github.com/Iman/caspian/wiki/Architecture.zh)。

面板密码用 argon2id 做哈希处理。参见 [`internal/state/password.go`](https://github.com/Iman/caspian/blob/main/internal/state/password.go)。它是这台设备上的本地密码。其他任何地方都没有账户。

<a id="the-clock-is-checked-before-anything-handshakes"></a>
### 在进行任何握手之前检查时钟

Raspberry Pi 没有带电池的时钟，而有两个相互独立的机制依赖系统时间。REALITY 把时间写入握手；xray-core **接受**哪些配置也取决于日期。因此，开机后时钟错误的 Caspian 设备不仅仅是连不上。它还可能接受一个在时钟校正后同一程序会拒绝的配置。

该检查在配置校验之前、任何尝试之前进行。参见 [`internal/privsvc/clock.go`](https://github.com/Iman/caspian/blob/main/internal/privsvc/clock.go)，由 `Service.Start` 作为 `applyLocked` 的第 1 步调用。它报告一个单独的故障类型，使面板不会把原因归到用户的配置上。测试：`TestClockFailureIsNotBlamedOnTheConfig`。

<a id="three-config-failures-are-told-apart"></a>
### 区分三种配置故障

“无法读取该链接”、“读取了链接，但它无法按原样使用”和“链接没有问题，但服务器没有响应”，这三种情况需要用户采取三种不同的做法，其中第三种最常见。首先归咎于配置，会使用户丢掉一个本来没有问题的配置。在读取粘贴的文本之前，不会改动机器上的任何东西。场景：“text that is not a link at all is refused before anything is touched”（根本不是链接的文本，在改动任何东西之前就被拒绝）、“a link the engine will not accept is told apart from one that would not parse”（引擎不接受的链接与无法解析的链接区别处理）、“a link whose server never answers is not blamed on the link”（服务器始终无响应时，不归咎于链接）。

<a id="what-it-does-not-guarantee"></a>
## 不保证的内容

请仔细阅读这一部分。

<a id="dns-over-https-on-port-443-is-carried-not-blocked-and-nothing-here-can-see-it"></a>
### 443 端口上的 DNS over HTTPS 会照常传输，不会被阻断，而且本项目无法看到它

客户端发往 53 端口的 DNS 请求（两种协议都包括）会被重定向到运行 Caspian 的设备，而不只是放行。因此，写死了解析器地址的设备由这里应答，而不能连到它指定的那台解析器。853 端口上的 DNS over TLS 用 TCP reset 拒绝，使设备退回到被重定向的端口。853 端口上的 DNS over QUIC 被丢弃。

443 端口上的 DNS over HTTPS 无法与其他 HTTPS 流量区分，会像其他流量一样经隧道传输。使用它的客户端处于隧道之内，没有泄漏。但它也是不可见的。本项目中的任何部分，包括硬件测试装置，都无法观察到它。这是设计本身的限制。生成的规则集、[`docs/BEHAVIOUR.md`](https://github.com/Iman/caspian/blob/main/docs/BEHAVIOUR.md) 和 DNS 泄漏检查的输出中都说明了这一点，并不只写在这里。

<a id="ipv6-is-blocked-and-the-ipv6-path-is-not-finished"></a>
### IPv6 被阻断，IPv6 通路尚未完成

没有 IPv6 隧道。具有可用 IPv6 通路的设备会优先使用 IPv6 而不是 IPv4，从而完全绕过隧道，因此默认策略是阻断。这由四项措施保证。`netcfg.DefaultOptions` 的默认值是 `IPv6Block`。运行 Caspian 的设备不转发 IPv6。防火墙在两个方向上丢弃热点接口上转发的 IPv6 流量。发往热点的路由器通告也被丢弃，因此客户端无法给自己配置地址。场景：“clients are never offered the IPv6 the tunnel cannot carry”（绝不向客户端提供隧道无法承载的 IPv6）。

`IPv6Forward` 作为一个选项存在，它自身的注释说明不要启用它。引擎的 TUN 入站尚未证明能在目标机器上承载 IPv6。它也有意不在 forward 链中添加任何放行规则：IPv4 的放行规则在两个方向上都指明热点子网，而整个配置方案中没有可指明的 v6 前缀；只匹配两个接口名称的规则会接受客户端填写的任何源地址。`TestRuleset_NoUnconstrainedIPv6AcceptInForward` 守住这一点。

**“阻断”针对的是路由，不是 DNS，这个区别很重要。** 已连接设备发出的 AAAA 查询不会被拦截，也不会返回空结果。它经引擎通过隧道发出，并返回真实的 AAAA 记录，因为引擎配置文件要求 `UseIP`，而 dnsmasq 没有设置 `filter-AAAA`。因此，设备会得到一些它无法到达的 IPv6 地址，然后改用 IPv4。

只要没有任何东西能给客户端分配 v6 地址，这就没有危害。一旦有东西能分配，它首先会变成问题：具有可用 v6 通路的客户端会优先使用 AAAA 应答，并经由 Caspian 不承载的路由出去。写在这里是为了避免意外。`TestAAAAQueriesAreAnsweredAndNotSuppressed` 固定了这两方面的行为，因此任何更改都必须是有意的决定。

**硬件测试装置完全无法评定 IPv6，因此它给出的任何 IPv6 结果都没有意义。** [`test/hardware/README.md`](https://github.com/Iman/caspian/blob/main/test/hardware/README.md) 在 “What this vantage cannot grade: IPv6” 一节中记录：手机只有链路本地地址；手机和 Raspberry Pi 上的 `ip -6 route show default` 输出为空；连接 IPv6 地址时返回 “Network is unreachable”。该局域网上根本没有 IPv6，因此在那里做 IPv6 泄漏检查，即使 Caspian 什么都不做也会通过。本项目的所有硬件测试结果都是 IPv4 结果。在具有可用 IPv6 的网络上运行 Caspian 的人，必须把这当作一个新问题，而不是已经覆盖的问题，并应预期需要自己编写测试，而不只是启用某个现有测试。

<a id="the-boxs-own-traffic-is-outside-the-fail-closed-promise-by-design"></a>
### 运行 Caspian 的设备自身的流量不在阻断承诺范围内，这是设计决定

该承诺针对的是**转发的客户端流量**。运行 Caspian 的设备与您服务器之间的连接必须直接走上网接口，否则根本建立不了隧道。因此，[`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md) 第 7 节把设备自身的流量排除在保证范围之外。

output 链的断网开关缩小了这一范围，但没有完全消除。生成的规则集在文件开头说明了剩余的部分。DNS 是一个缺口：设备上的任何程序仍可通过 53 端口访问网络，而且在隧道建立之前，服务器的主机名在本地网络上以明文解析。两者都不是客户端流量泄漏，断网开关也没有使它们变得更糟。

input 链的默认策略是 `accept`，这同样是设计决定，规则集中也有说明。早期版本曾设为 `drop`，`PROVENANCE.md` 记录了在目标机器上实测时发生的情况。所有新的入站连接都被拒绝，SSH 不再响应，而已经打开的会话继续工作。在没有显示器的机器上，这与死机无法区分。input 链只在热点一侧做限制：已连接的设备只能访问这台设备的 DHCP、DNS、面板和 ICMP echo，其他一概不能访问。

<a id="client-isolation-is-a-rule-not-a-measurement"></a>
### 客户端隔离只是规则，没有经过实测

规则集包含 `iifname "wlan0" oifname "wlan0" drop`。测试检查了这条规则存在。没有检查它是否起作用。

<a id="nothing-in-this-repository-captures-an-exit-ip"></a>
### 代码库中没有任何测试记录出口 IP

`test/tunnel` 通过真实的 xray-core 服务器传输真实数据，但其中的一切都在回环地址上，因此它不记录出口 IP，也无法记录。`test/bdd` 没有网络、没有无线模块、没有 root 权限，也没有隧道设备。它在进程内通过真实的配置加载器运行真实的引擎，因此“引擎接受了此配置并已启动”名副其实，但隧道入站处于关闭状态。

所以，代码库中没有任何测试达到本项目自己判定某功能“可用”的标准。[`docs/BEHAVIOUR.md`](https://github.com/Iman/caspian/blob/main/docs/BEHAVIOUR.md) 末尾有一节 “What this suite does not prove”，列出仍然欠缺的内容。请把它作为测试套件的一部分阅读。

<a id="nothing-re-checks-the-firewall-once-it-is-loaded"></a>
### 防火墙加载后没有任何机制再次检查

参见[缺陷 D1](https://github.com/Iman/caspian/wiki/Troubleshooting.zh)。如果在 Caspian 运行期间有程序清空了该规则表，Caspian 会继续转发，面板继续报告已连接，而且没有任何东西察觉。

<a id="nothing-watches-the-uplink"></a>
### 没有任何机制监视上网接口

因网线拔出或地址租约以不同方式续期而导致的上网路径改变，不会引发任何明显的错误。指向服务器的固定路由仍然存在，但它指向的地址已经不再是出口。Caspian 不会察觉，隧道保持中断，直到有人再次按下开关。

由此损失的是可用性，而不是隐私。客户端流量在此期间一直被阻断，因为 forward 默认策略是 drop，而其中每条放行规则都指明隧道。`netcfg.WatchUplink` 和 `Plan.RederiveForUplink` 存在并且可用，但发布的代码中没有任何地方调用它们。`TestNothingInTheApplianceWatchesTheUplink` 防止相反的说法重新混入文档。那种说法在文档中一直保留到 2026 年 8 月 30 日。

<a id="mode-b-has-never-been-run-on-real-hardware"></a>
### 模式 B 从未在真实硬件上运行过

模式 B 的所有测试数据都是人工编写的。`PROVENANCE.md` 记录，目标机器有一个无线模块，没有 USB 适配器。因此，本产品建议用户购买适配器才能实现的这种接法，只用没有经过实测的数据验证过。

[架构](https://github.com/Iman/caspian/wiki/Architecture.zh) | [面板与配置](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.zh) | [故障排查](https://github.com/Iman/caspian/wiki/Troubleshooting.zh)

<!-- SNI upstream credits -->

SNI 欺骗致谢：[patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing)（GPL-3.0），在 Windows x64 上另使用 WinDivert（LGPL-3.0）。
[第三方许可证、源码版本和致谢](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md)。

<!-- Caspian guide navigation -->

Caspian 指南：[安装设置与支持的协议](https://github.com/Iman/caspian/wiki/Home.zh) · [用 SNI 欺骗绕过 DPI：设置与限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。


<!-- English-source-sha256: 30eb02c2cdc9096e40f363cc35e888fc7ec7f3dbf1391cc06f8d2ed4d425dbe4 -->
