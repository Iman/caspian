<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur)

</div>

<a id="releases-and-maintenance"></a>
# 发布和维护



[Caspian维基](https://github.com/Iman/caspian/wiki/Home.zh)

使用安装指南进行下载验证、更新和可用的删除过程。打包和发布自动化保留在存储库中。



v0.3.0 版本增加十二种连接方式：WireGuard、AmneziaWG、TUIC v5、AnyTLS、NaiveProxy、ShadowTLS、Mieru、Juicity、Hysteria 1、ShadowsocksR、使用网桥的 Tor 和 DNS 隧道。它还能读取 sing-box JSON 和 SIP008。

v0.2.14 将隧道测试中端口冲突时的启动尝试限制为最多五次。此版本增加回归测试，并将主 CI 操作更新为基于 Node.js 24 的版本。这些更改见[拉取请求 #12](https://github.com/Iman/caspian/pull/12)。

每个版本标签都会启动发布工作流。工作流先运行构建门禁检查，再构建 Linux 二进制文件以及 Windows 和 macOS 安装程序。它将这些文件和 `SHA256SUMS` 保存为名为 `release-<tag>` 的 Actions 构建产物。

维护者下载构建产物，并验证校验和与版本。然后，维护者通过自己的 GitHub 账户将所有文件上传到发布草稿，再发布该版本。发布后，GitHub 会锁定标签和发布文件。

带后缀的标签（例如 `v1.2.3-rc.1`）必须作为预发布版本发布。预发布版本不得替换最新的稳定版本。

- [release.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/release.yml)
- [package.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/package.yml)



<!-- Caspian guide navigation -->

Caspian指南：[设置和支持的协议](https://github.com/Iman/caspian/wiki/Home.zh)·[用于 DPI 规避的 SNI 欺骗：设置和限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。


<!-- English-source-sha256: 086208cb00e1b83de9af7f1b5a74a77af2b90466de7d2d2fb65132f9b2343f29 -->
