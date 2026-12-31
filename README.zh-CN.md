# 桌面伴侣 · DeskMate

[English](README.md) · **简体中文** · [版本下载](https://github.com/PeterChenJian/DeskMate/releases) · [安装](#安装) · [更新记录](docs/v2.1.7.md)

**DeskMate v2.1.7** 支持 Windows 10/11 x64、macOS 和 Linux。使用 Go 和 Ebitengine 开发，升级后沿用 v2 设置。

把桌面伴侣放在副屏上，左侧可以切换翻页时钟、当地天气和互动鱼缸，右侧随时调节屏幕亮度。只有一块屏幕时，左侧三个组件也能正常使用。

![桌面伴侣 Linux 版，左侧是热带鱼和金龙鱼，右侧是双屏控制](docs/screenshots/tank.png)

打开 **鱼缸**，点击水中任意位置就能投喂，也可以点 **＋ 投喂** 从水面中央撒下饲料。金龙鱼和六种小型热带鱼随呼吸开合嘴和鳃盖。抢食时鱼群保持间距，饵粒到达鱼嘴才会被吃掉。

通过系统标题栏移动、最小化或关闭窗口。macOS 的红黄绿窗口按钮位于左上角，Windows 和 Linux 沿用系统窗口样式。点击场景或按 **1 / 2 / 3** 切换时钟、天气和鱼缸。拖动滑块调节亮度，或点 **−** 和 **+** 每次调整 5 个百分点。副屏关闭时亮度按钮不可用，仍可使用电源开关重新开启支持的设备。

## 屏保

点击 **▶** 立即预览，或点击顶部 **屏保** 进入设置，开启 **自动启动**，选择闲置时间和屏幕。内容可跟随当前页面，也可固定为时钟、天气或鱼缸。即使关闭自动启动，也能点击 **立即预览**。移动鼠标或按任意键即可返回组件。

![屏保选项](docs/screenshots/saver.png)

请保持程序运行。系统锁屏和休眠设置仍然有效。自动启动依赖 GNOME Mutter、X11、Windows 或 macOS 等系统提供的闲置检测。时钟在纯黑背景上居中显示，可关闭微移。天气和鱼缸全屏显示。

鱼缸按电脑本地时间调整灯光，天气按查询城市的日出日落变化，普通组件和屏保使用相同的光效。下图从左到右模拟清晨、正午、傍晚和夜间。

![鱼缸和天气在四个时段的光线变化](docs/screenshots/lighting.jpg)

## 天气和时钟

### 动态天气

输入城市名或拼音查询。天气页每 15 分钟更新一次，背景随当地日出、日落、云量和降水变化。深夜云层和雨雪随天空调暗。实景每 36 秒轮换一次，最后 6 秒渐变。照片用于表现天气状况，并非查询地点的实时影像。

![上海的天气页，显示当地时间、气温、湿度和风速](docs/screenshots/weather.png)

### 翻页时钟

纯黑底搭配青色与玫红色轮廓，仅时、分翻页，秒数在日期旁以小字更新。点击左上角图标可查看版本和更新时间。

![24 小时制翻页时钟，秒数显示在右下角](docs/screenshots/clock.png)

## 切换语言

点击顶部的 **语言 / Language**，可选择简体中文、繁体中文、英语、日语、韩语、西班牙语、法语、德语、巴西葡萄牙语或俄语。应用会记住选择。默认跟随系统，未匹配时使用英语。

![语言设置与版本信息](docs/screenshots/language.png)

## 硬件仪表

从 v2.1.5 起，右侧仪表依次显示 GPU 温度、CPU 温度和物理内存使用率。将鼠标移到内存表上，可查看已用量和总容量（GiB）。只检测到一块屏幕时，副屏控制区自动隐藏，仪表放大。已连接但背光关闭的副屏仍保留电源开关。

![在 Linux 上模拟单屏布局，隐藏副屏控件后放大仪表](docs/screenshots/single.png)

横线表示暂时读不到传感器数据。Linux 通过 hwmon 获取温度。Windows 可读取运行中的 LibreHardwareMonitor 或 OpenHardwareMonitor。两个平台都可通过 `nvidia-smi` 读取 NVIDIA 显卡温度。Apple Silicon 机型可直接使用 DMG 内置的 [macmon 0.13.0](https://github.com/vladkens/macmon/releases/tag/v0.13.0)，无需另装 Homebrew。GPU 温度缺失时，程序会单独读取 IOHID 温度传感器。Intel Mac 不使用此组件。内存统计无需额外的温度监测工具。

## 安装

从测试版升级时，DEB 会替换已安装的预览包。用户级安装请运行 `./install.sh` 更新启动项。程序会沿用 v2 设置。macOS 用户安装正式版后可将旧的 DeskMate Preview 移出「应用程序」。

[下载正式版及校验文件](https://github.com/PeterChenJian/DeskMate/releases/tag/v2.1.7)

| 平台 | 安装包 | 屏幕控制 |
| --- | --- | --- |
| Windows 10/11 x64 | [安装版 EXE](https://github.com/PeterChenJian/DeskMate/releases/download/v2.1.7/DeskMate-2.1.7-windows-x64-setup.exe) · [免安装 ZIP](https://github.com/PeterChenJian/DeskMate/releases/download/v2.1.7/DeskMate-2.1.7-windows-x64-portable.zip) | 通过 WMI 调节笔记本内屏亮度，通过 DDC/CI 控制兼容的外接屏 |
| Linux x86-64，X11 或 XWayland | [deskmate_2.1.7_amd64.deb](https://github.com/PeterChenJian/DeskMate/releases/download/v2.1.7/deskmate_2.1.7_amd64.deb) | 按硬件能力调节双屏亮度和副屏电源 |
| macOS 13 及以上，支持 Apple Silicon 和 Intel | [DeskMate-2.1.7-universal.dmg](https://github.com/PeterChenJian/DeskMate/releases/download/v2.1.7/DeskMate-2.1.7-universal.dmg) | 兼容屏幕的亮度控制和系统显示器设置入口 |

**Windows 10/11 x64** 运行安装包可为当前用户安装，也可以解压 ZIP 后直接打开 `DeskMate.exe`。安装包和程序均未签名，SmartScreen 可能会提示风险。两者都将设置保存在 `%APPDATA%\deskmate\widget-v2.json`。使用自动屏保时请保持程序运行，Windows 锁屏和休眠设置仍然有效。

请在外接显示器菜单中启用 DDC/CI。硬件不支持的控制项会显示为灰色。部分显示器待机后会停止响应 DDC/CI，需要按显示器上的电源键唤醒。

**Ubuntu 24.04 及以上** 可在下载目录执行以下命令，安装后在「显示应用」中搜索「桌面伴侣」或「DeskMate」。

```sh
sudo apt install ./deskmate_2.1.7_amd64.deb
```

**macOS** 打开磁盘映像，将 DeskMate 拖入「应用程序」。当前版本未进行 Apple Developer ID 签名和公证，系统可能阻止运行。M1 MacBook Air 已在测试版上验证 CPU 和 GPU 温度。拖动内屏亮度滑块时可预览，松手后程序会复核系统亮度。若设置仍无法保持，可通过「系统设置 → 显示器」调整。

## Linux 副屏设置

- **笔记本内屏**　自动识别 Linux 背光设备，包括 ASUS ScreenPad。亮度由 systemd-logind 调节。切换副屏电源时可能弹出授权窗口。关背光后桌面布局不变。
- **外接显示器**　在显示器菜单里打开 DDC/CI，安装 `ddcutil` 后用 `ddcutil detect` 检查访问权限。亮度和电源分别使用 VCP 10 和 D6。部分显示器休眠后需要按实体电源键唤醒。
- **多块屏幕**　在「副屏」卡片的下拉菜单中选择设备。无法使用的控制项会自动禁用。

## 在 Ubuntu 上从源码构建

在项目根目录运行以下命令，使用 Go 1.25 或更高版本。用户安装脚本会将程序复制到 `~/.local/bin/deskmate` 并注册启动项。之后可以移动源码目录。

```sh
sudo apt install fonts-dejavu-core fonts-noto-cjk pkexec systemd ddcutil
go test ./...
./install.sh
```

运行 `~/.local/bin/deskmate status` 可检查屏幕识别结果，`~/.local/bin/deskmate --version` 可查看版本及更新时间。制作 Windows 安装包、DEB 和 DMG 请参考[打包说明](packaging/README.md)。

## 数据和素材

Linux 版将上次使用的城市、页面和语言偏好保存在 `~/.config/deskmate/widget-v2.json`。天气查询会向 [Open-Meteo](https://open-meteo.com/) 发送城市名称和匹配到的坐标，默认城市为上海。时钟和鱼缸可以离线使用。摄影素材详见[图片来源与许可链接](assets/README.md)。

**搜索关键词**　桌面组件、屏保、屏幕保护程序、鱼缸屏保、翻页时钟屏保、天气屏保、screensaver、screen saver、双屏亮度调节、副屏电源开关、华硕灵耀双屏、ZenBook Duo、ScreenPad、外接显示器、DDC/CI、Windows 11、Windows 10、Linux 背光、GNOME Wayland、Ebitengine、Go、翻页时钟、动态天气、桌面鱼缸、金龙鱼。

## 署名与许可

**DeskMate** © 2026 [PeterChenJian](https://github.com/PeterChenJian/DeskMate)。依据[非商业许可协议](LICENSE)，个人可为非商业目的使用和修改本项目。个人非商业二次开发也须在 README、许可证和软件「关于」页面保留原作者署名、项目名称、版权声明及原仓库链接，并明确标注二次开发版本和修改内容。商业使用须事先获得原作者书面授权，请联系 [peter.chen@30tech.net](mailto:peter.chen@30tech.net)。第三方内容适用各自的许可证。

点击左上角图标或选择「语言 → 关于桌面伴侣」。从 v2.1.3 起，完整作品编号以 [version.properties](version.properties) 中的 `app.workId` 为准，跨平台、跨版本固定。此编号由项目内部使用，不代表官方版权登记。关于页面显示源码 SHA-256 的前 16 位，运行 `deskmate --fingerprint` 可查看完整值。

在项目根目录运行 `go run ./cmd/fingerprint` 可复算[源码指纹清单](source-fingerprint.json)。程序按相对路径排序，将指定文本的换行统一为 LF，逐文件计算 SHA-256，再对紧凑 JSON 摘要表计算 SHA-256。编号和指纹均不关联用户或设备，仅作为作品归属的辅助信息。校验下载包请另用发布页的 `SHA256SUMS`。
