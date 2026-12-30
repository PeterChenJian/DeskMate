# 桌面伴侣 · DeskMate

[English](README.md) · **简体中文** · [安装](#安装) · [更新记录](docs/v1.0.0.md)

把桌面伴侣放在副屏上，左侧可以切换翻页时钟、当地天气和互动鱼缸，右侧随时调节屏幕亮度。只有一块屏幕时，左侧三个组件也能正常使用。

![桌面伴侣 Linux 版，左侧是热带鱼和雪球虾，右侧是双屏控制](docs/screenshots/tank.png)

打开 **鱼缸**，点击水中任意位置就能投喂，也可以点 **＋ 投喂** 从水面中央撒下饲料。六种热带鱼会追逐饲料，雪球虾沿碎石觅食，水草和灯光随水波摆动。

## 天气和时钟

### 动态天气

输入城市名或拼音查询。天气页每 15 分钟更新一次，背景随当地日出、日落、云量和降水变化。照片用于表现天气状况，并非查询地点的实时影像。

![上海阴天的天气页，显示当地时间、气温、湿度和风速](docs/screenshots/weather.png)

### 翻页时钟

仅时、分翻页，秒数在日期旁以小字更新。点击顶部版本号可查看更新时间。

![24 小时制翻页时钟，秒数显示在右下角](docs/screenshots/clock.png)

## 切换语言

点击右上角 **版本号 → 语言 / Language**，可选择简体中文、繁体中文、英语、日语、韩语、西班牙语、法语、德语、巴西葡萄牙语或俄语。应用会记住选择。默认跟随系统，未匹配时使用英语。

## 安装

在仓库的 [Releases](https://github.com/PeterChenJian/DeskMate/releases/latest) 页面下载对应的安装包。每次发布附带 `SHA256SUMS` 校验文件。以上截图来自 Linux 版。

| 平台 | 安装包 | 屏幕控制 |
| --- | --- | --- |
| Linux x86-64，GTK 4.12 及以上 | `deskmate_1.0.0_amd64.deb` | 按硬件能力调节双屏亮度和副屏电源 |
| macOS 13 及以上，支持 Apple Silicon 和 Intel | `DeskMate-1.0.0-universal.dmg` | 兼容屏幕的亮度控制和系统显示器设置入口 |

**Ubuntu 24.04 及以上** 可在下载目录执行以下命令，安装后在「显示应用」中搜索「桌面伴侣」或「DeskMate」。

```sh
sudo apt install ./deskmate_1.0.0_amd64.deb
```

**macOS** 打开磁盘映像，将 DeskMate 拖入「应用程序」。当前版本未进行 Apple Developer ID 签名和公证，系统可能阻止运行。磁盘映像已在 Linux 下检查，尚未通过 Mac 实机验证。独立副屏电源开关目前仅在 Linux 版提供。

## Linux 副屏设置

- **笔记本内屏**　自动识别 Linux 背光设备，包括 ASUS ScreenPad。亮度由 systemd-logind 调节。切换副屏电源时可能弹出授权窗口。关背光后桌面布局不变。
- **外接显示器**　在显示器菜单里打开 DDC/CI，安装 `ddcutil` 后用 `ddcutil detect` 检查访问权限。亮度和电源分别使用 VCP 10 和 D6。部分显示器休眠后需要按实体电源键唤醒。
- **多块屏幕**　在「副屏」卡片的下拉菜单中选择设备。无法使用的控制项会自动禁用。

## 在 Ubuntu 上从源码构建

在项目根目录运行以下命令，使用 Go 1.20 或更高版本。用户安装脚本会将程序复制到 `~/.local/bin/deskmate` 并注册启动项。之后可以移动源码目录。

```sh
sudo apt install golang-go python3-gi python3-cairo python3-pil gir1.2-gtk-4.0 pkexec systemd
go test ./...
python3 -B -m unittest discover
go build -o deskmate .
./install.sh
```

运行 `./deskmate status` 可检查屏幕识别结果，`./deskmate --version` 可查看版本及更新时间。制作 DEB 和 DMG 请参考[打包说明](packaging/README.md)。

## 数据和素材

Linux 版将上次使用的城市、页面和语言偏好保存在 `~/.config/deskmate/widget.json`。天气查询会向 [Open-Meteo](https://open-meteo.com/) 发送城市名称和匹配到的坐标，默认城市为上海。时钟和鱼缸可以离线使用。摄影素材详见[图片来源与许可链接](assets/README.md)。

**搜索关键词**　桌面组件、双屏亮度调节、副屏电源开关、华硕灵耀双屏、ZenBook Duo、ScreenPad、外接显示器、DDC/CI、Linux 背光、GNOME Wayland、GTK4、Go、翻页时钟、动态天气、桌面鱼缸、雪球虾。
