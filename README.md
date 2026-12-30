# DeskMate · 桌面伴侣

**English** · [简体中文](README.zh-CN.md) · [Install](#install) · [Release notes](docs/v1.0.0.md)

DeskMate puts a flip clock, local weather and a small aquarium beside your display controls. Keep it on a second screen to adjust brightness, check the forecast or feed the fish without switching windows.

![DeskMate on Linux showing six species of tropical fish, snowball shrimp and two display controls](docs/screenshots/en/tank.png)

The **Aquarium** tab opens the aquarium. Click anywhere in the water to drop food there, or use **＋ Feed** to feed the fish from the center. Watch the shrimp forage on the gravel as the plants sway with the light.

## Weather and clock

### Weather

Search by city name or pinyin. The backdrop follows local sunrise, sunset, cloud cover and precipitation. DeskMate refreshes conditions every 15 minutes while the tab is open. The photographs illustrate conditions and may show another location.

![An overcast evening in the weather view with Shanghai temperature, humidity and wind speed](docs/screenshots/en/weather.png)

### Flip clock

Only the hour and minute cards flip. Seconds update quietly beside the date. Click the version number in the top bar to see the build time.

![A 24-hour flip clock with seconds below the cards](docs/screenshots/en/clock.png)

## Language

DeskMate follows your system language and falls back to English. Click the **version number → Language** to choose English, Simplified Chinese, Traditional Chinese, Japanese, Korean, Spanish, French, German, Brazilian Portuguese or Russian. Your choice is saved. Select **System default** to follow your computer again.

## Install

The screenshots above show the Linux build.

| Platform | Package | Display controls |
| --- | --- | --- |
| Linux x86-64, GTK 4.12+ | `deskmate_1.0.0_amd64.deb` | Independent brightness and secondary power where supported |
| macOS 13+, Apple Silicon and Intel | `DeskMate-1.0.0-universal.dmg` | Brightness on compatible displays and a shortcut to Display Settings |

Download the package for your system from the repository's [Releases](https://github.com/PeterChenJian/DeskMate/releases/latest) page. The release includes `SHA256SUMS`.

**Ubuntu 24.04 or later** — In the download directory, run the following command and search for **DeskMate** or **桌面伴侣** in Applications.

```sh
sudo apt install ./deskmate_1.0.0_amd64.deb
```

**macOS** — Open the disk image and drag DeskMate into Applications. This build has no Apple Developer ID signature or notarization. Gatekeeper may block it. The disk image has been checked on Linux, but the app has not been tested on a Mac. Independent secondary display power is currently Linux-only.

## Set up a second display on Linux

- **Laptop panels** — DeskMate detects Linux backlight devices, including ASUS ScreenPad. Brightness uses systemd-logind. The secondary power switch may request authentication. Turning off the backlight preserves the desktop layout.
- **External monitors** — Enable DDC/CI in the monitor menu, install `ddcutil` and check access with `ddcutil detect`. Brightness uses VCP 10 and power uses D6. Some sleeping monitors require their physical power button to wake up.
- **Multiple displays** — Use the dropdown on the **Secondary** card to select a secondary display. Unavailable controls are disabled. The clock, weather and aquarium also work on single-screen computers.

## Build from source on Ubuntu

Run these commands from the repository root with Go 1.20 or newer. The user install copies the app to `~/.local/bin/deskmate` and registers a desktop launcher. Moving the source directory afterward is safe.

```sh
sudo apt install golang-go python3-gi python3-cairo python3-pil gir1.2-gtk-4.0 pkexec systemd
go test ./...
python3 -B -m unittest discover
go build -o deskmate .
./install.sh
```

Use `./deskmate status` to inspect detected displays and `./deskmate --version` to check the build. See the [packaging guide](packaging/README.md) for DEB and DMG builds.

## Data and credits

The Linux app saves the last city, tab and language preference in `~/.config/deskmate/widget.json`. Weather requests send the city name and the matching coordinates to [Open-Meteo](https://open-meteo.com/). Shanghai is the initial city. The clock and aquarium run offline. See [image sources and terms](assets/README.md) for photography credits.

**Search keywords** — multilingual desktop widget, dual monitor brightness, ASUS ZenBook Duo, ScreenPad, DDC/CI, Linux backlight, GNOME Wayland, GTK4, Go, flip clock, animated weather, virtual aquarium, snowball shrimp.
