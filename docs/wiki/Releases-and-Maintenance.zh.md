<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur)

</div>

<a id="releases-and-maintenance"></a>
# 发布与维护

[Caspian Wiki](https://github.com/Iman/caspian/wiki/Home.zh)

下载校验、更新和现有的卸载步骤，请参阅安装指南。打包和发布自动化脚本仍保存在代码库中。

版本 v0.3.0 新增十二种连接方式：WireGuard、AmneziaWG、TUIC v5、AnyTLS、NaiveProxy、ShadowTLS、Mieru、Juicity、Hysteria 1、ShadowsocksR、使用网桥的 Tor 和 DNS 隧道。它还能读取 sing-box JSON 和 SIP008。

版本 v0.2.14 将隧道测试端口冲突的重试次数限制为五次。它增加了回归测试，并将主 CI 使用的 actions 更新到 Node.js 24。[Pull request #12](https://github.com/Iman/caspian/pull/12) 包含这些更改。

每个版本标签都会启动发布流程。该流程先运行构建检查，然后构建 Linux 程序文件以及 Windows 和 macOS 安装程序。它将这些文件和 `SHA256SUMS` 保存在名为 `release-<tag>` 的 Actions 产物中。

维护者下载该产物，核对其校验和与版本号。维护者用自己的 GitHub 账户把全部文件上传到一个草稿版本，然后发布。发布后，GitHub 锁定该标签和附件文件。

带后缀的标签（例如 `v1.2.3-rc.1`）必须作为预发布版本。预发布版本不得取代最新的稳定版本。

- [release.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/release.yml)
- [package.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/package.yml)

<!-- Caspian guide navigation -->

Caspian 指南：[安装设置与支持的协议](https://github.com/Iman/caspian/wiki/Home.zh) · [用 SNI 欺骗绕过 DPI：设置与限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。


<!-- English-source-sha256: 086208cb00e1b83de9af7f1b5a74a77af2b90466de7d2d2fb65132f9b2343f29 -->
