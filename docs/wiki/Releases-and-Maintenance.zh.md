<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur)

</div>

<a id="releases-and-maintenance"></a>
# 发布与维护

[Caspian Wiki](https://github.com/Iman/caspian/wiki/Home.zh)

下载校验、更新和现有的卸载步骤，请参阅安装指南。打包和发布自动化脚本仍保存在代码库中。

版本 v0.3.1：在 Windows 上，Caspian 会先关闭热点，再删除自己的防火墙规则；已不存在的网络适配器所留下的记录会自行清除。Windows 安装程序可以在不提问的情况下完成安装，之后 Caspian Control 会提示生成面板密码。每个安装包都包含所有内置组件的许可证文本，在 Linux 上可用 `caspian licenses` 打印这些文本。

版本 v0.3.0 新增十二种连接方式：WireGuard、AmneziaWG、TUIC v5、AnyTLS、NaiveProxy、ShadowTLS、Mieru、Juicity、Hysteria 1、ShadowsocksR、使用网桥的 Tor 和 DNS 隧道。它还能读取 sing-box JSON 和 SIP008。

版本 v0.2.14 将隧道测试端口冲突的重试次数限制为五次。它增加了回归测试，并将主 CI 使用的 actions 更新到 Node.js 24。[Pull request #12](https://github.com/Iman/caspian/pull/12) 包含这些更改。

每个版本标签都会启动发布流程。该流程先运行构建检查，然后构建 Linux 程序文件以及 Windows 和 macOS 安装程序。它将这些文件和 `SHA256SUMS` 保存在名为 `release-<tag>` 的 Actions 产物中。

维护者下载该产物，核对其校验和与版本号。维护者用自己的 GitHub 账户把全部文件上传到一个草稿版本，然后发布。发布后，GitHub 锁定该标签和附件文件。

带后缀的标签（例如 `v1.2.3-rc.1`）必须作为预发布版本。预发布版本不得取代最新的稳定版本。

- [release.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/release.yml)
- [package.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/package.yml)

<!-- Caspian guide navigation -->

Caspian 指南：[安装设置与支持的协议](https://github.com/Iman/caspian/wiki/Home.zh) · [用 SNI 欺骗绕过 DPI：设置与限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。


<!-- English-source-sha256: 388d05ff550895c3c364d4f02872d429ca03191be3574a3a512884e32121cc2e -->
