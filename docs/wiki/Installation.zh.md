<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Installation) | [فارسی](https://github.com/Iman/caspian/wiki/Installation.fa) | [Русский](https://github.com/Iman/caspian/wiki/Installation.ru) | [中文](https://github.com/Iman/caspian/wiki/Installation.zh) | [العربية](https://github.com/Iman/caspian/wiki/Installation.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Installation.tr) | [اردو](https://github.com/Iman/caspian/wiki/Installation.ur)

</div>

<a id="installation"></a>
# 安装

[连接示意图、有线优先的接法、重启服务和常见错误，请阅读家庭用户故障排查指南。](https://github.com/Iman/caspian/wiki/Troubleshooting.zh)

CPU 和内存：Caspian 尚未测定最低内存、处理器核心数和主频。资源占用取决于流量大小、代理协议和同时连接数。必须先完成空闲和负载基准测试，才能公布最低要求。

发布的 Linux 二进制文件面向 x86-64、ARM64 和 ARMv6/ARMv7。仅架构兼容并不能说明性能够用。

[Caspian Wiki](https://github.com/Iman/caspian/wiki/Home.zh)

> 本指南的内容取自原有的 README。其中的测量结果保留原来的日期。这次移动文档不代表进行了新的测试。
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="installing"></a>
## 安装步骤

首先选择操作系统。Windows 和 macOS 提供图形安装程序。Linux 和 Raspberry Pi 可以自动安装，可以先检查脚本再安装，也可以从源代码构建。

<a id="windows-10-and-11"></a>
### Windows 10 和 11

安装程序会安装 Caspian 需要的全部组件。您不需要 PowerShell、Go 或 .NET SDK。

<a id="what-you-need"></a>
#### 准备条件

- 一台 x64 或 ARM64 计算机，运行 Windows 10 版本 2004（内部版本 19041）或更高版本，或 Windows 11。安装程序拒绝早于 Windows 10 版本 1607 的系统。版本 1607 是第一个提供移动热点的版本。在版本 1607 至 1909 上，Caspian 可以安装，面板可以打开，但连接会被拒绝，提示信息中会指明版本号。这些版本无法通过隧道发送域名查询，而在域名查询会泄漏或停止解析的状态下，Caspian 不会运行。
- 该计算机上的管理员账户。
- 支持 Windows 移动热点（Mobile Hotspot）的 Wi-Fi 适配器。
- 互联网连接。
- 受支持的代理链接或配置。

<a id="choose-the-correct-download"></a>
#### 选择正确的下载文件

大多数 Intel 和 AMD 计算机使用 x64 安装程序：

- `CaspianSetup-0.3.1-windows-x64.exe`

采用 Snapdragon 或其他 ARM 处理器的 Windows 计算机使用 ARM64 安装程序：

- `CaspianSetup-0.3.1-windows-arm64.exe`

如果您不知道计算机的类型，请打开 **设置**（Settings）。选择 **系统**（System），再选择 **关于**（About）。查看 **系统类型**（System type）一行。

<a id="install-caspian"></a>
#### 安装 Caspian

1. 打开 [Caspian 发布页面](https://github.com/Iman/caspian/releases/latest)。
2. 在最新版本下方展开 **Assets**（文件列表）。
3. 下载正确的 Windows 安装程序。
4. 双击下载的文件。
5. 如果出现 SmartScreen 提示，请选择 **更多信息**（More info）。
6. 确认发布者警告中显示的文件名就是您下载的文件。
7. 选择 **仍要运行**（Run anyway）。
8. 当 Windows 请求管理员权限时，选择 **是**（Yes）。
9. 阅读许可证页面，然后继续。
10. 为 Caspian 网页面板设置一个密码。
11. 再次输入相同的密码。
12. 将此密码保存在安全的地方。

安装向导还提供两个可选项：

- **Create a desktop shortcut**（创建桌面快捷方式）
- **Start Caspian Control when I sign in**（登录时启动 Caspian Control）

这两项默认都不勾选。安装程序总会在 Windows 开始菜单中创建 **Caspian Control** 快捷方式。安装完成后，保持勾选 **Open Caspian Control**（打开 Caspian Control），然后单击 **Finish**（完成）。

在安装程序获得代码签名证书之前，Windows 可能显示 **未知发布者**（Unknown publisher）警告。继续之前，请确认该文件来自 Caspian 官方发布页面。

![Windows 上的 Caspian Control](https://github.com/Iman/caspian/blob/main/docs/images/caspian-control-windows.png)

<a id="silent-installation-for-administrators"></a>
#### 管理员静默安装

以管理员身份在安装程序所在的文件夹中运行此命令。ARM64 计算机请使用 ARM64 版本的文件名。

```powershell
.\CaspianSetup-0.3.1-windows-x64.exe /VERYSILENT /SUPPRESSMSGBOXES /NORESTART
```

安装程序不会提出任何问题。全新安装时会生成一个任何人都看不到的面板密码，首次打开 Caspian Control 时它会提示生成新密码。也可以以管理员身份运行 `caspian reset-password` 生成密码。保留已保存设置的更新也会保留面板密码。退出代码 20 表示服务未能设置成功。

<a id="the-two-caspian-windows"></a>
#### 两个 Caspian 窗口

在 Windows 上，Caspian 有两个不同的控制界面。

| 界面 | 打开位置 | 控制内容 |
|---|---|---|
| **Caspian Control** | 一个小型 Windows 应用和通知区域图标 | 启动、停止或重新启动 Caspian 后台服务 |
| **Caspian 网页面板** | 网页浏览器，地址为 `http://127.0.0.1:8088/` | 设置 Wi-Fi 名称、Wi-Fi 密码、频段和代理连接 |

先使用 **Caspian Control**。等待显示 **Ready**（就绪），然后选择 **Open panel**（打开面板）。网页面板是第二个界面。在网页面板中启动热点和隧道。

Caspian Control 中的 **Ready** 表示两个后台服务有响应。它不表示代理隧道已经连接。当热点和隧道就绪时，网页面板会变为绿色。

<a id="first-start"></a>
#### 首次启动

1. 从 Windows 开始菜单或桌面打开 **Caspian Control**。
2. 当 Windows 请求管理员权限时，选择 **是**（Yes）。
3. 选择 **Start all**（全部启动）。
4. 等待大卡片显示 **Ready**。
5. 选择 **Open panel**。
6. 输入安装时设置的面板密码。
7. 选择 **Sign in**（登录）。
8. 为新的 Wi-Fi 网络输入名称。
9. 输入至少八个字符的 Wi-Fi 密码。
10. 保持选择 **2.4 GHz**，对旧设备的兼容性最好。
11. 粘贴您的代理链接或配置。
12. 按下开关，启动 Caspian。
13. 等待网页面板的状态变为绿色。
14. 将手机或其他设备连接到新的 Wi-Fi 网络。
15. 在该设备上打开一个网站，测试连接。

面板显示每台已连接的设备。Windows 从 `192.168.137.0/24` 网段为这些设备分配地址。Caspian 通过 `xray0` 隧道发送它们的互联网流量。

面板密码和 Wi-Fi 密码是两个不同的密码。面板密码用于打开网页面板。Wi-Fi 密码用于连接手机和其他设备。

<a id="what-the-caspian-control-buttons-do"></a>
#### Caspian Control 按钮的功能

| 按钮 | 结果 |
|---|---|
| **Start all** | 启动 Caspian 的两个后台服务 |
| **Stop all** | 停止两个服务，并保持停止 |
| **Restart all** | 停止两个服务，然后重新启动 |
| **Open panel** | 在浏览器中打开 Caspian 网页面板 |

关闭窗口后，应用仍保留在 Windows 通知区域。通知区域位于时钟旁边。双击 Caspian 图标可重新打开应用。

<a id="what-to-expect"></a>
#### 正常现象

Caspian 需要更改网络路由、防火墙、移动热点和 Wintun 网络适配器，因此 Windows 会请求管理员权限。

当您停止或重新启动热点时，Windows 会断开设备连接。请等待网页面板变为绿色，然后重新连接每台设备。

如果 Caspian Control 显示 **Ready**，但网页面板为红色，请阅读网页面板中的提示信息。网页面板会检测热点和代理隧道。

<a id="developer-requirements"></a>
#### 开发者安装条件

下面的 PowerShell 方法供开发者使用。它从本代码库构建 Caspian，并安装 Windows 服务。

此方法还需要：

- 管理员账户。
- 可用的互联网连接。
- 支持 Windows 移动热点的 Wi-Fi 适配器。
- [Git for Windows](https://git-scm.com/download/win)。
- [Go 1.27 或更高版本](https://go.dev/dl/)。
- [.NET 9 SDK](https://dotnet.microsoft.com/download/dotnet/9.0)。

安装程序和开发者方法都支持 x64 和 ARM64 的 Windows 系统。

<a id="developer-install"></a>
#### 开发者安装步骤

1. 打开 PowerShell。
2. 克隆本代码库。
3. 进入代码库目录。
4. 运行 Windows 安装脚本。

```powershell
git clone https://github.com/Iman/caspian.git
Set-Location caspian
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\packaging\windows\install.ps1
```

5. 当 Windows 请求管理员权限时，单击 **是**（Yes）。
6. 等待构建和服务安装完成。

安装脚本执行以下任务：

- 为当前计算机构建 `caspian.exe`。
- 构建 Windows 移动热点辅助程序。
- 构建托盘应用 `CaspianControl.exe`。
- 当缺少 `wintun.dll` 时下载 Wintun 0.14.1。
- 将 Wintun 压缩包与固定的 SHA-256 值进行比对。
- 将程序安装到 `C:\Program Files\Caspian`。
- 创建 Windows 服务 `caspian` 和 `caspian-panel`。
- 将两个服务设为自动启动。
- 创建 **Caspian Control** 桌面快捷方式。
- 等待本地面板，最长 45 秒。
- 面板有响应后打开 Caspian Control。

使用 `-NoOpen` 可以在安装后不打开托盘应用：

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\packaging\windows\install.ps1 -NoOpen
```

<a id="repair-or-update"></a>
#### 修复或更新

再次运行同一个安装脚本。它会停止服务，替换程序，保留面板的状态数据，然后重新启动服务。

<a id="uninstall"></a>
#### 卸载

在代码库目录中打开管理员 PowerShell。然后运行：

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\packaging\windows\uninstall.ps1
```

卸载脚本会删除 Windows 服务和已安装的程序。如果需要保留本地状态数据，请在运行前阅读脚本内容。

<a id="macos-13-or-later"></a>
### macOS 13 或更高版本

macOS 磁盘映像包含原生应用 **Caspian Control** 和 Caspian 引擎。您不需要 Terminal（终端）、Go、Homebrew 或其他运行环境。您需要管理员账户。当内置 Wi-Fi 用作热点时，还需要有线以太网互联网连接。

<a id="choose-the-correct-download-1"></a>
#### 选择正确的下载文件

- Intel 芯片的 Mac 使用 `Caspian-v0.3.1-macos-amd64.dmg`。
- Apple 芯片（M1 或更新型号）的 Mac 使用 `Caspian-v0.3.1-macos-arm64.dmg`。

如果您不知道 Mac 使用 Intel 处理器还是 Apple 芯片，请打开 **Apple 菜单 → 关于本机**（About This Mac）。

<a id="install-and-approve-the-first-opening"></a>
#### 安装并批准首次打开

v0.3.1 应用带有 ad-hoc 签名，但尚未使用 Apple Developer ID 签名，也未经 Apple 公证。因此 Gatekeeper 会显示 **“Caspian” Not Opened**（未打开“Caspian”），并提示 Apple 无法验证它不含恶意软件。这不是应用崩溃。只有当文件是从 Caspian 官方发布页面下载时，才可以忽略此警告继续打开。

1. 打开[最新的 Caspian 版本](https://github.com/Iman/caspian/releases/latest)，展开 **Assets**。
2. 下载与 Mac 处理器对应的 DMG 文件，然后打开它。
3. 将 `Caspian.app` 拖到 **应用程序**（Applications）文件夹。
4. 打开一次 **应用程序** 中的副本。
5. 当 Gatekeeper 阻止打开时，单击 **完成**（Done）。
6. 打开 **Apple 菜单 → 系统设置 → 隐私与安全性**（System Settings → Privacy & Security）。
7. 滚动到 **安全性**（Security），单击 Caspian 旁边的 **仍要打开**（Open Anyway）。在打开被阻止后，该按钮大约保留一小时。
8. 输入 Mac 登录密码，单击 **好**（OK），然后确认 **打开**（Open）。

macOS 会将此应用记为例外项，以后正常双击即可打开。Apple 在[覆盖安全设置打开应用](https://support.apple.com/guide/mac-help/apple-cant-check-app-for-malicious-software-mchleab3a043/26/mac/26)中说明了同样的步骤。

<a id="if-macos-still-blocks-the-background-service"></a>
#### 如果 macOS 仍然阻止后台服务

批准 `Caspian.app` 之后，已安装的后台程序 `/usr/local/bin/caspian` 仍可能带有隔离标记。此时警告中显示的是小写的 `caspian`，控制窗口可能显示 **Caspian needs attention**（Caspian 需要处理）。

**如果警告指出是木马（Trojan）或报告恶意软件，请不要使用下面的命令。** 请停止安装，并在 [GitHub issue](https://github.com/Iman/caspian/issues) 中报告完整的警告内容、检测名称、版本号和下载地址。恶意软件检测结果需要调查。仅仅因为版本未签名，并不能认定检测是误报。参见 [Apple 对 macOS 安全警告的说明](https://support.apple.com/en-ie/102445)。

只有当警告内容是开发者无法验证或应用未经公证，并且您信任该文件及其来源时，才使用此备用方法。请从 Caspian 官方发布页面下载版本文件，并将 DMG 的校验和与发布的 `SHA256SUMS` 进行比对。校验和一致只能确认文件与发布的文件相同，不能证明它是安全的。

1. 打开 **终端**（Terminal）。
2. 移除已安装的后台程序上的隔离标记：

   ```bash
   sudo xattr -d com.apple.quarantine /usr/local/bin/caspian
   ```

3. 输入 Mac 登录密码。输入时终端不显示密码。
4. 在 Caspian 中选择 **Advanced options → Restart services**（高级选项 → 重新启动服务）。

此命令只移除指定文件的隔离属性。它不对该程序进行扫描、签名或公证。如果终端显示 `No such xattr`，说明该属性本来就不存在。如果服务仍然失败，请报告错误，不要移除其他安全控制。

<a id="let-caspian-set-itself-up-and-save-its-password"></a>
#### 让 Caspian 自动完成设置并保存密码

1. 启动 **Caspian Control**。它会先比较应用内附带的后台服务与已安装的后台服务，然后检查面板。
2. 首次启动时，或 DMG 中包含更新时，设置会自动开始。请在 macOS 授权对话框中输入管理员密码。如果已安装的版本相同，则不会要求输入密码。
3. 等待控制窗口显示 **Caspian is ready**（Caspian 已就绪）。如果取消了授权，**Set up Caspian**（设置 Caspian）或 **Update Caspian**（更新 Caspian）按钮会保留，以便重试。
4. 首次安装时，请保存输出内容中显示的 **first-run panel password**（首次运行面板密码）。**Copy panel password**（复制面板密码）只复制该密码。
5. 单击 **Open panel**，用保存的面板密码登录。
6. 输入 Wi-Fi 名称和密码，粘贴代理配置，然后按下面板中的开关启动 Caspian。

Mac 登录密码、Caspian 面板密码和 Wi-Fi 密码是三个不同的密码。如果丢失了面板密码，请在 Caspian Control 中使用 **Reset password**（重置密码）。此操作需要管理员授权，已保存的代理和热点设置保持不变。关闭控制窗口后，菜单栏图标继续运行。在菜单中选择 **Open Caspian Control** 可重新打开窗口。

在 macOS 上，关闭控制窗口后，Caspian 仍保留在菜单栏中。选择 **Quit Caspian and stop services**（退出 Caspian 并停止服务）会停止热点和后台服务。如果取消了 macOS 授权或停止失败，应用保持打开。下次启动时，Caspian 会在获得管理员授权后启动一次已停止的服务。

<a id="linux-and-raspberry-pi"></a>
### Linux 和 Raspberry Pi

<a id="automated-one-line"></a>
#### 自动安装：一条命令

    sudo /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Iman/caspian/main/install.sh)"

安装程序会识别当前机器的类型，从最新版本下载对应的程序文件。如果下载的文件与发布的校验和不一致，它会拒绝安装。

| `uname -m` | 发布文件 | 典型机器 |
|---|---|---|
| `x86_64` | `caspian-linux-amd64` | 笔记本电脑或迷你主机 |
| `aarch64` | `caspian-linux-arm64` | 运行 64 位系统的 Raspberry Pi 3、4、5 |
| `armv7l` | `caspian-linux-arm` | 运行 32 位系统的 Raspberry Pi 2 和 3 |
| `armv6l` | `caspian-linux-arm` | Raspberry Pi 1、Zero、Zero W |

当无法确定时，安装程序会拒绝安装，而不是猜测。不是 Linux、架构不在上表中、没有 systemd、校验和不一致，这几种情况都会被拒绝，并说明检测到的内容。`armv8l`（64 位内核上的 32 位用户空间）有意不做对应。以前有一个项目在这种情况下猜测架构，把 ARMv7 代码发给了 ARMv6 机器，导致程序首次运行就因非法指令而退出。

在把脚本交给 shell 执行之前，请先阅读脚本。对于这类软件，这条建议不是走形式。该脚本编写时就考虑了供人阅读。

    curl -fsSL https://raw.githubusercontent.com/Iman/caspian/main/install.sh | less

上面的命令只显示脚本内容，不会安装或更新 Caspian。要升级，请再次运行安装命令。安装程序会选择最新的正式版本，并保留您保存的设置。网页面板已包含在程序文件中。`main` 分支上的更改要在某个正式版本包含它们之后才会生效。

要安装指定版本，请替换下面示例中的标签：

    sudo env CASPIAN_VERSION=v0.3.1 /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Iman/caspian/main/install.sh)"

<a id="forgotten-panel-password"></a>
### 忘记面板密码

在运行 Caspian 的计算机上，通过终端或 SSH 会话运行此命令：

```bash
sudo /usr/local/bin/caspian reset-password
```

该命令会显示一个新的面板密码，并重新启动面板。您的代理和 Wi-Fi 设置保持不变。请在登录页面使用新密码。在 Windows 上，请在管理员 PowerShell 窗口中运行 `& "$env:ProgramFiles\Caspian\caspian.exe" reset-password`。重新安装 Caspian 不会重置密码。

<a id="verifying-a-download-yourself"></a>
### 自行校验下载文件

每个版本都附带 `SHA256SUMS` 文件。安装程序会替您校验，您也可以自行校验：

    curl -fsSLO https://github.com/Iman/caspian/releases/latest/download/caspian-linux-arm64
    curl -fsSLO https://github.com/Iman/caspian/releases/latest/download/SHA256SUMS
    sha256sum -c SHA256SUMS --ignore-missing

校验能证明：您拿到的文件就是该版本发布的文件。它不能证明该版本是由谁构建的。程序文件由 GitHub Actions 根据带标签的提交构建，构建流程位于本代码库的 [`.github/workflows/release.yml`](https://github.com/Iman/caspian/blob/main/.github/workflows/release.yml)。因此构建过程可以阅读，但无法独立复现。

<a id="manual-build-it-yourself"></a>
#### 手动安装：自行构建

自动安装方式并不是必需的。从源代码构建需要 Go 1.27 或更高版本，得到的程序功能完全相同。

    git clone https://github.com/Iman/caspian.git
    cd caspian
    go build -trimpath -o caspian ./cmd/caspian
    sudo CASPIAN_LOCAL_BINARY="$PWD/caspian" bash install.sh

`CASPIAN_LOCAL_BINARY` 让安装程序使用您刚构建的文件，而不是下载文件。安装程序的其他操作（创建服务账户、目录、服务单元及其权限）保持不变。

在另一台机器上为 Raspberry Pi 交叉编译：

    GOOS=linux GOARCH=arm64 go build -trimpath -o caspian-linux-arm64 ./cmd/caspian
    GOOS=linux GOARCH=arm GOARM=6 go build -trimpath -o caspian-linux-arm ./cmd/caspian

32 位构建中的 `GOARM=6` 不能省略。`armv6l` 和 `armv7l` 机器安装的是同一个 `arm` 发布文件，因此 ARMv7 构建会使安装它的所有 Pi 1、Zero 和 Zero W 无法运行。发布流程用 `readelf` 检查这一点。如果发布文件的实际架构与标称不符，流程会失败，不会发布该文件。

在信任某个构建之前，请运行检查脚本：

    bash scripts/gate.sh

它执行格式检查、vet、带竞态检测器的全部测试、各软件包的覆盖率下限检查、基准回归测试（golden）、隐私扫描和一组冒烟测试。任何一项失败，它都以非零状态退出。不要用管道传递它的输出：shell 管道报告的是最后一个命令的状态，把它接到 `tail` 会丢掉您需要的结果。

<!-- SNI upstream credits -->

SNI 欺骗致谢：[patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing)（GPL-3.0），在 Windows x64 上另使用 WinDivert（LGPL-3.0）。
[第三方许可证、源码版本和致谢](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md)。

<!-- Caspian guide navigation -->

Caspian 指南：[安装设置与支持的协议](https://github.com/Iman/caspian/wiki/Home.zh) · [用 SNI 欺骗绕过 DPI：设置与限制](https://github.com/Iman/caspian/wiki/SNI-Spoofing.zh)。


<!-- English-source-sha256: 80a355b500e1e51d6fa69c8ef3ebd617c142a0165b53436b8f3abf7f349172ab -->
