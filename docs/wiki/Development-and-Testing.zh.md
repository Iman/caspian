<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Development-and-Testing) | [فارسی](https://github.com/Iman/caspian/wiki/Development-and-Testing.fa) | [Русский](https://github.com/Iman/caspian/wiki/Development-and-Testing.ru) | [中文](https://github.com/Iman/caspian/wiki/Development-and-Testing.zh) | [العربية](https://github.com/Iman/caspian/wiki/Development-and-Testing.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Development-and-Testing.tr) | [اردو](https://github.com/Iman/caspian/wiki/Development-and-Testing.ur)

</div>

<a id="development-and-testing"></a>
# 开发与测试

[Caspian Wiki](https://github.com/Iman/caspian/wiki/Home.zh)

> 本指南的内容取自原有的 README。其中的测量结果保留原来的日期。这次移动文档不代表进行了新的测试。
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="running-it"></a>
## 运行方法

构建程序文件，并把它交给安装脚本。这种方法不需要正式发布版本，安装脚本在实际安装和演练时都接受它：

    go build -o /tmp/caspian-linux-arm64 ./cmd/caspian
    sha256sum /tmp/caspian-linux-arm64 | sed 's|/tmp/||' > /tmp/SHA256SUMS

    env CASPIAN_LOCAL_BINARY=/tmp/caspian-linux-arm64 \
        CASPIAN_LOCAL_CHECKSUMS=/tmp/SHA256SUMS \
        bash install.sh --dry-run --yes

去掉 `--dry-run` 即进行实际安装。如果没有设置 `CASPIAN_LOCAL_CHECKSUMS`，安装脚本会明确警告：它正在安装未经校验的程序文件。[`docs/INSTALL.md`](https://github.com/Iman/caspian/blob/main/docs/INSTALL.md) 是完整的操作手册。其中包含一个伪造 `uname` 的测试装置，用于在无法实际安装的机器上逐一检查各种拒绝情况。

该程序有四个子命令：

    caspian serve --privileged     root: routes, firewall, access point, engine
    caspian serve --panel          the caspian user: the web panel, nothing privileged
    caspian check                  report what this box looks like; changes nothing
    caspian version

有意不提供应用配置或操作开关的子命令。命令行工具自己这样说明：“After the installer has run, everything a person does happens in the panel.”（安装脚本运行完成后，用户的所有操作都在面板中进行。）

[`uninstall.sh`](https://github.com/Iman/caspian/blob/main/uninstall.sh) 删除服务单元、程序文件和目录，并按网络更改日志执行撤销操作，使机器恢复原状。在依赖它之前，请阅读[缺陷 D5](https://github.com/Iman/caspian/wiki/Troubleshooting.zh)。

如果另一个进程占用了隧道测试端口，监听程序会换一个新的回环端口重试。启动最多尝试五次。其他启动错误立即失败。[回归测试](https://github.com/Iman/caspian/blob/main/test/tunnel/ports_test.go)覆盖客户端和服务端的端口冲突、恢复后的流量传输、重试次数上限、其他错误，以及对 Windows 绑定错误的识别。

使用 `go test -count=1 -race ./test/tunnel` 运行测试。

<a id="the-rules-this-project-holds-itself-to"></a>
## 本项目对自己的要求

这些不是愿景。每一条都有对应的执行机制，并指明该机制。

**没有从真实流量中记录到出口 IP，就不称任何功能为“可用”。** 见 [`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md) 第 6 节。连接成功不算结果。如果没有记录到出口 IP，硬件测试装置评定为 UNPROVEN（未证实）而不是 PASS（通过），并以状态码 1 退出。

**一句自信的错话比不说更糟。** 读者被告知某事处理正确，就会认为没有什么需要检查。因此，纠正错误后要留下一个测试，而不只是改出一个更好的句子。`TestNothingInTheApplianceWatchesTheUplink` 之所以存在，是因为曾有两份文档声称设备会监视上网接口，并在其变化时重新加载防火墙。

**进程已启动，并不能证明它工作正常。** 在任何程序绑定到热点接口之前，先从内核读回其状态；在服务报告自己正在运行之前，先读回接入点状态。这两项读回是在一次实测事件之后加入的：当时每条命令都返回了成功。

**每个场景都确认过能够失败。** `TestEveryScenarioCanFail` 向每项行为注入一个指名的缺陷，并要求场景变红（失败）。从没有人见过它失败的测试，就像一盏什么都没接的绿灯。

**测试数据的来源写在文件名中。** `capture-pi5-` 是目标机器上真实命令的字节输出，`scenario-` 表示没有人实测过的机器，`golden-` 是本项目自己的输出。读取 `capture-pi5-` 文件的测试是对目标机器作出断言。读取 `scenario-` 文件的测试则不是。

**提交中的凭据会永久存在。** `test/goldenscan` 扫描每个已提交的测试数据文件，查找登记过的哨兵值和形似凭据的内容，并同时检查文件名和文件内容。对于它所识别的每一类秘密，都确认过它能抓到事先埋入的样本。

**覆盖率下限只升不降。** [`scripts/gate.sh`](https://github.com/Iman/caspian/blob/main/scripts/gate.sh) 中的每个数字，都是某个软件包在引入该项的工作完成后实测得到的值，而不是某人期望的目标。没有对应行的软件包不设门槛；没有这一行表示“尚未商定下限”，而不是“该软件包已被覆盖”。

**特权一侧不信任调用方发来的任何内容。** 每个请求的每个字段都与本机自行检测到的信息核对。拒绝结果是封闭集合中的故障代码，从不是一句话，也从不包含调用方发来的值。

**运行 Caspian 的设备不会向互联网请求任何您没有要求的内容。** 没有遥测，不向外回传信息，不上传崩溃报告，不使用网络字体，不下载地理数据文件，任何默认设置中都没有 Google 解析器。

[架构](https://github.com/Iman/caspian/wiki/Architecture.zh) | [面板与配置](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.zh) | [故障排查](https://github.com/Iman/caspian/wiki/Troubleshooting.zh)

<!-- Caspian guide navigation -->

Caspian 指南：[安装设置与支持的协议](https://github.com/Iman/caspian/wiki/Home.zh) · [用 SNI 欺骗绕过 DPI：设置与限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。


<!-- English-source-sha256: d62d998eec33b27840ada6481069b381c06ac5bc739a8302523d58278f5885c9 -->
