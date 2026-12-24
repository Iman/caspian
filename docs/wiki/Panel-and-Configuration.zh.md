<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Panel-and-Configuration) | [فارسی](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.fa) | [Русский](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ru) | [中文](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.zh) | [العربية](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.tr) | [اردو](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ur)

</div>

<a id="panel-and-configuration"></a>
# 面板与配置

[Caspian Wiki](https://github.com/Iman/caspian/wiki/Home.zh)

如果浏览器没有保存过语言选择，面板以英语打开。使用页面顶部的语言菜单，然后选择 **Apply**（应用），即可切换为波斯语或切换回英语。该选择保存在此浏览器中，登录页面和帮助页面也使用它。语言菜单不依赖 JavaScript。在窄屏幕上，页眉和导航会自动换行以适应宽度。

> 本指南的内容取自原有的 README。其中的测量结果保留原来的日期。这次移动文档不代表进行了新的测试。
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="the-controls-and-which-one-to-press"></a>
## 控制按钮及其使用时机

面板上有三个控制按钮，用于改变设备当前的工作状态。其中两个会使连接热点的设备断网，但它们的作用不同。本节专门说明两者的区别。此前这一区别只写在源代码里，而手持手机的用户看不到源代码。

```mermaid
stateDiagram-v2
    [*] --> Off
    Off --> Running: POST /power on=1
    Running --> Off: POST /power on=0
    Running --> TrafficCut: POST /cut cut=1
    TrafficCut --> Running: POST /cut cut=0
    Running --> Running: POST /recover
    TrafficCut --> Off: the machine restarts
    Running --> Off: the machine restarts

    note right of Off
        The privileged service replays the
        journal at startup and starts nothing.
    end note
    note right of TrafficCut
        Hotspot up. Devices joined.
        Panel reachable. Nothing forwarded.
    end note
```

<a id="the-switch-post-power"></a>
### 总开关 `POST /power`

开关用于开启和关闭整个 Caspian。关闭时会调用特权服务中的 `Stop`，它按顺序完成五项操作：

1. 停止引擎
2. 停止接入点及其配套的 DHCP 和 DNS 服务
3. 删除为这两项生成的配置文件
4. 如果无线模块是由 Caspian 解除屏蔽的，则重新屏蔽它
5. 按更改日志执行撤销操作

参见 [`internal/privsvc/start.go`](https://github.com/Iman/caspian/blob/main/internal/privsvc/start.go) 中的 `stopLocked`，以及 [`internal/hotspot/supervisor.go`](https://github.com/Iman/caspian/blob/main/internal/hotspot/supervisor.go) 中的 `Supervisor.Stop`。

最需要注意的是第二项。Wi-Fi 网络会消失。所有已连接的设备都会掉线，包括按下按钮的人手中的手机。

<a id="the-cut-post-cut"></a>
### 流量切断 `POST /cut`

流量切断（面板按钮 **Cut client traffic**，即“切断客户端流量”）只停止运行 Caspian 的设备为已连接设备转发的流量。它把一套 nftables 规则集替换为另一套。参见 [`internal/privsvc/cut.go`](https://github.com/Iman/caspian/blob/main/internal/privsvc/cut.go) 中的 `setForward`，以及 [`internal/netcfg/nftables.go`](https://github.com/Iman/caspian/blob/main/internal/netcfg/nftables.go) 中的 `RulesetFor`。

两套规则集只有 forward 链不同。`TestForwardCut_DiffersFromNormalOnlyInTheForwardChain` 逐行比较 input、output、prerouting 和 postrouting 链，以此保证这一点。在切断状态的规则集中，forward 链不放行任何流量。它包含一条带有原因说明的显式丢弃规则。这样，查看当前规则集的维护人员能看到流量停止的原因，而不只是发现缺少规则：

    iifname "wlan0" drop comment "client traffic cut by the user"

input 链保持不变。因此，运行 Caspian 的设备继续在热点接口上响应 67 端口的 DHCP、客户端 DNS 端口的 DNS 查询和面板端口的访问。引擎没有停止，接入点也没有停止。设备保持连接，保留地址租约，仍能打开面板。测试：`TestForwardCut_StopsClientsAndKeepsThePanelReachable`。

<a id="why-the-difference-decides-which-one-you-can-press-from-a-phone"></a>
### 为什么这一区别决定了手机上能按哪个按钮

默认情况下，面板只在热点地址上提供服务。在运行 Caspian 的设备所在的网络上提供面板，需要用户自行开启，出厂默认是关闭的。参见 [`internal/panel/listen.go`](https://github.com/Iman/caspian/blob/main/internal/panel/listen.go) 中的 `BindAddrs`，以及 [`internal/state/state.go`](https://github.com/Iman/caspian/blob/main/internal/state/state.go) 中的 `PanelOnLAN`。

因此，如果用户唯一的设备是连接热点的手机，他可以用这部手机撤销流量切断。但他无法用这部手机撤销关闭开关，因为关闭开关时，他访问面板所用的网络已经消失。所以，流量切断是紧急停止按钮，使用它的人不会因此失去对面板的访问。撤销切断时不需要重新连接 Wi-Fi，因为设备所连接的网络一直都在。

当流量必须立即停止、并且您打算稍后恢复时，请使用流量切断。它立即生效，不要求确认。生效期间，页面会清楚地显示这一状态。当您使用完毕，或者希望把 Wi-Fi 适配器交还给原来的网络时，请使用开关。不要在连接热点的手机上把开关当作紧急停止按钮。

还有两点。页面上的说明很短，容易被忽略。第一，当 Caspian 未在运行时，切断操作会被拒绝，并给出专门的说明，而不是显示未知错误。此时没有转发可以停止。而且，加载一套指向不存在的热点接口的规则集，会改动一台本应保持原状的机器：关闭状态下必须始终保证机器保持原样。参见 `errNotRunning` 和故障代码 `not-running`。第二，切断状态只保存在内存中，不写入任何文件，因此重新启动机器后该状态消失。这是有意的设计：不明白网络为何中断的用户，拔掉电源即可恢复。重新启动不会自动开启 Caspian。特权服务在启动时按更改日志执行撤销操作，不启动任何功能。参见 [`cmd/caspian/serve_priv.go`](https://github.com/Iman/caspian/blob/main/cmd/caspian/serve_priv.go)。因此，重新启动会清除切断状态并使 Caspian 保持关闭。只有按下开关之后，流量才会恢复。

<a id="the-recovery-control-post-recover"></a>
### 恢复按钮 `POST /recover`

第三个按钮用于在不重启、不使用终端的情况下解决卡住的状态（面板按钮 **Put it back and start again**，即“还原并重新启动”）。它停止全部功能，按更改日志撤销 Caspian 对接口、路由和防火墙规则所做的每一项更改，然后用保存的设置重新启动。`Service.Recover` 就是先执行 `recoverToCleanMachine`，再执行开关所用的同一个 `Start`。因此恢复功能不是另一套可能出现偏差的启动实现。

增加这个按钮，是因为一次实测中遇到的问题。2026 年 8 月 30 日，Caspian 多次进入只有通过 SSH 登录才能清除的状态：启动失败时创建的接口没有删除；接口地址被意外清除；启动失败后更改日志中仍残留记录。这些问题都可以按已经记录的内容执行撤销来恢复，但当时无法从面板操作。

该按钮有意不重启机器，也不重启任何 systemd 服务单元，因此面板进程和 SSH 会话始终保持运行。它会停止接入点并重新启动。因此，连接热点的设备会先掉线，热点恢复后重新连接。

<!-- Caspian guide navigation -->

Caspian 指南：[安装设置与支持的协议](https://github.com/Iman/caspian/wiki/Home.zh) · [用 SNI 欺骗绕过 DPI：设置与限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。


<!-- English-source-sha256: a8e4593b041147f8a67533ec5f1eb75b6017a32cf457d4ea6151af7a8232382b -->
