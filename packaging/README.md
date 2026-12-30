# DeskMate 安装包

版本号取自项目根目录的 `VERSION`，一次构建中的两个包使用同一更新时间。点击窗口顶部的版本按钮可查看。Linux 命令行也可运行 `deskmate --version`。

## 安装

- Ubuntu 24.04 及以上版本的 amd64 环境可在项目根目录执行 `sudo apt install ./dist/deskmate_1.0.0_amd64.deb`。安装位置为 `/usr/bin/deskmate`。已有的用户级启动项会优先于系统启动项，用户级启动项指向 `~/.local/bin/deskmate`，系统包指向 `/usr/bin/deskmate`。
- macOS 13 及以上版本使用通用 DMG，挂载后将 DeskMate.app 拖到 Applications。Mac 版使用 AppKit 和 WebKit，支持时钟、天气、互动鱼缸、系统显示器设置及部分显示器的亮度控制。亮度接口取决于系统版本和硬件，Mac 版没有独立切断副屏电源的功能。当前构建未经 Apple Developer ID 签名或公证，Gatekeeper 可能阻止运行。尚未进行 Mac 实机验证。

## 重新打包

在项目根目录执行。两个目标均需要 Go、Python 3 和 Pillow。可通过环境变量 `DESKMATE_UPDATED` 指定带时区的 ISO 8601 发布时间，否则使用打包开始时间。

- `python3 packaging/build.py deb` 使用 dpkg-deb，生成 Linux amd64 包。
- `python3 packaging/build.py dmg` 分别编译两个 macOS 架构，并生成通用应用及 HFS+ 映像。首次构建需要下载 [purego](https://github.com/ebitengine/purego) 模块。macOS 主机需要 rsvg-convert、codesign 和 hdiutil。Linux 交叉构建需要 Python Gdk 4、hfsprogs 以及 [libdmg-hfsplus](https://github.com/planetbeing/libdmg-hfsplus) 提供的 hfsplus 和 dmg 命令。
- `python3 packaging/build.py` 一次构建两个目标。运行 `cd dist && sha256sum -c SHA256SUMS` 核对文件。

公开分发时请核实[图片来源与条款](../assets/README.md)，并在 macOS 上进行启动、权限和显示器实机测试，完成签名与公证。
