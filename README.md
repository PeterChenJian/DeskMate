# DeskMate · 桌面伴侣

**English** · [简体中文](README.zh-CN.md) · [Releases](https://github.com/PeterChenJian/DeskMate/releases) · [Install](#install) · [Release notes](docs/v2.1.7.md)

**DeskMate v2.1.7** runs on Windows 10/11 x64, macOS and Linux. It is built with Go and Ebitengine. It keeps your v2 settings when upgrading.

DeskMate puts a flip clock, local weather and a small aquarium beside your display controls. Keep it on a second screen to adjust brightness, check the forecast or feed the fish without switching windows.

![DeskMate on Linux showing a golden arowana and six smaller tropical fish species and two display controls](docs/screenshots/en/tank.png)

Fish keep their distance and eat only when a pellet meets their mouth. Click anywhere in the water to drop food there, or use **＋ Feed** to feed the fish from the center. A golden arowana cruises above the smaller fish and turns toward the food.

Use the system title bar to move, minimize or close DeskMate. On macOS, the standard window controls sit at the top left. Click a scene or press **1**, **2** or **3** to switch between Clock, Weather and Aquarium. Drag a brightness slider or use **−** and **+** for five percentage point steps. The secondary display’s power switch remains available when its brightness controls are off on supported devices.

## Screen saver

Use **▶** to start a preview immediately, or open **Saver** in the top bar to configure it. Enable **Auto start**, choose a delay and select a screen. Choose **Current tab** or a specific scene. **Preview** works even with automatic activation off. To return to the widget, move your mouse or press any key.

![Screen saver preferences](docs/screenshots/en/saver.png)

Keep DeskMate running. The system’s lock and sleep timers still apply. Automatic activation depends on desktop idle detection, including GNOME Mutter, X11, Windows or macOS. A centered clock on black can shift slightly to reduce burn-in. Weather and the aquarium fill the screen.

The aquarium follows your computer's clock. Weather follows the selected city. The same lighting applies to the widget and the screen saver. These simulated scenes show sunrise, noon, sunset and night from left to right.

![Four times of day in the aquarium and weather scenes](docs/screenshots/lighting.jpg)

## Weather and clock

### Weather

Search by city name or pinyin. Scenes change every 36 seconds with a six-second fade. Light follows the selected city’s sunrise and sunset, with darker skies and dimmer moving clouds and precipitation around midnight. DeskMate refreshes conditions every 15 minutes while the tab is open. The photographs illustrate conditions and may show another location.

![An evening in the weather view with Shanghai temperature, humidity and wind speed](docs/screenshots/en/weather.png)

### Flip clock

Cyan and magenta accents frame the clock on black. Only the hour and minute cards flip. Seconds update quietly beside the date. Click the app icon to see the version and build time.

![A 24-hour flip clock with seconds below the cards](docs/screenshots/en/clock.png)

## Language

DeskMate follows your system language and falls back to English. Click **Language** in the top bar to choose English, Simplified Chinese, Traditional Chinese, Japanese, Korean, Spanish, French, German, Brazilian Portuguese or Russian. Your choice is saved. Select **System default** to follow your computer again.

![Language settings and build information](docs/screenshots/en/language.png)

## Hardware gauges

Starting with v2.1.5, the right panel shows GPU temperature, CPU temperature and physical memory usage. Hover over the memory gauge to see used and total GiB. If only one display is detected, the gauges expand. A connected display with its backlight off keeps its power switch.

![Single-display layout simulated on Linux](docs/screenshots/en/single.png)

A dash means no sensor reading was available. Linux uses hwmon and can query NVIDIA GPUs with `nvidia-smi`. Windows reads temperatures from a running LibreHardwareMonitor or OpenHardwareMonitor and can use `nvidia-smi` for NVIDIA GPUs. On Apple Silicon, the DMG includes [macmon 0.13.0](https://github.com/vladkens/macmon/releases/tag/v0.13.0). If the GPU reading is missing, DeskMate checks IOHID temperature sensors independently. No Homebrew installation is required. Intel Macs do not use this helper. Memory usage is available without a temperature provider.

## Install

Upgrading from beta? The DEB replaces the preview package. For a user install, run `./install.sh` to replace the preview launcher. The app reuses your v2 settings. On macOS, move the older DeskMate Preview app out of Applications after installing DeskMate.

The screenshots above show the Linux build.

| Platform | Package | Display controls |
| --- | --- | --- |
| Windows 10/11 x64 | [Setup EXE](https://github.com/PeterChenJian/DeskMate/releases/download/v2.1.7/DeskMate-2.1.7-windows-x64-setup.exe) · [Portable ZIP](https://github.com/PeterChenJian/DeskMate/releases/download/v2.1.7/DeskMate-2.1.7-windows-x64-portable.zip) | Laptop panel brightness via WMI and compatible external displays via DDC/CI |
| Linux x86-64, X11 or XWayland | [deskmate_2.1.7_amd64.deb](https://github.com/PeterChenJian/DeskMate/releases/download/v2.1.7/deskmate_2.1.7_amd64.deb) | Independent brightness and secondary power where supported |
| macOS 13+, Apple Silicon and Intel | [DeskMate-2.1.7-universal.dmg](https://github.com/PeterChenJian/DeskMate/releases/download/v2.1.7/DeskMate-2.1.7-universal.dmg) | Brightness on compatible displays and a shortcut to Display Settings |

[Download the release and checksums](https://github.com/PeterChenJian/DeskMate/releases/tag/v2.1.7)

**Windows 10/11 x64** — Run the setup EXE to install for the current user or extract the ZIP and open `DeskMate.exe`. The builds are unsigned and SmartScreen may show a warning. Both use `%APPDATA%\deskmate\widget-v2.json`. Keep DeskMate running for the idle screensaver. Windows lock and sleep settings still apply.

Enable DDC/CI on your external monitor. Unavailable controls stay disabled. A monitor that stops responding to DDC/CI in standby may need its physical power button to wake up.

**Ubuntu 24.04 or later** — In the download directory, run the following command and search for **DeskMate** in Applications.

```sh
sudo apt install ./deskmate_2.1.7_amd64.deb
```

**macOS** — Open the disk image and drag DeskMate into Applications. This build has no Apple Developer ID signature or notarization. Gatekeeper may block it. CPU and GPU readings were confirmed on an M1 MacBook Air during testing. For built-in displays, DeskMate previews brightness while dragging and checks the system value after release. If the setting does not hold, use System Settings → Displays.

## Set up a second display on Linux

- **Laptop panels** — DeskMate detects Linux backlight devices, including ASUS ScreenPad. Brightness uses systemd-logind. The secondary power switch may request authentication. Turning off the backlight preserves the desktop layout.
- **External monitors** — Enable DDC/CI in the monitor menu, install `ddcutil` and check access with `ddcutil detect`. Brightness uses VCP 10 and power uses D6. Some sleeping monitors require their physical power button to wake up.
- **Multiple displays** — Use the dropdown on the **Secondary** card to select a secondary display. Unavailable controls are disabled. The clock, weather and aquarium also work on single-screen computers.

## Build from source on Ubuntu

Run these commands from the repository root with Go 1.25 or newer. The user install copies the app to `~/.local/bin/deskmate` and registers a desktop launcher. Moving the source directory afterward is safe.

```sh
sudo apt install fonts-dejavu-core fonts-noto-cjk pkexec systemd ddcutil
go test ./...
./install.sh
```

Use `~/.local/bin/deskmate status` to inspect detected displays and `~/.local/bin/deskmate --version` to check the build. See the [packaging guide](packaging/README.md) for Windows, DEB and DMG builds.

## Data and credits

The Linux app saves the last city, tab and language preference in `~/.config/deskmate/widget-v2.json`. Weather requests send the city name and the matching coordinates to [Open-Meteo](https://open-meteo.com/). Shanghai is the initial city. The clock and aquarium run offline. See [image sources and terms](assets/README.md) for photography credits.

**Search keywords** — multilingual desktop widget, screensaver, screen saver, aquarium screensaver, flip clock screensaver, weather screensaver, 屏保, 屏幕保护程序, dual monitor brightness, ASUS ZenBook Duo, ScreenPad, DDC/CI, Windows 11, Windows 10, Linux backlight, GNOME Wayland, Ebitengine, Go, flip clock, animated weather, virtual aquarium, golden arowana.

## Attribution and license

**DeskMate** © 2026 [PeterChenJian](https://github.com/PeterChenJian/DeskMate). The [DeskMate Non-Commercial License](LICENSE) permits personal non-commercial use and modification. Even personal forks must keep the original author, project name, copyright and repository URL in the README, license and About page. Mark derivative versions and describe the changes. Commercial use requires prior written permission from [peter.chen@30tech.net](mailto:peter.chen@30tech.net). Third-party licenses still apply.

Click the app icon or choose **Language → About DeskMate**. From v2.1.3 onward, the full work ID comes from [version.properties](version.properties) and stays fixed across builds, platforms and versions. It is an internal identifier with no official registration status. About shows the first 16 hexadecimal characters of the source SHA-256. Run `deskmate --fingerprint` for the full digest.

[Source manifest](source-fingerprint.json) · [Verification instructions](packaging/README.md#source-fingerprint). Use the release’s `SHA256SUMS` to verify downloads separately.
