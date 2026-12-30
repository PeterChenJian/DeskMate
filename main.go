package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type power string

const (
	on  power = "0"
	off power = "4"
)

func readPower(path string) (power, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("无法读取副屏电源状态。\n%w", err)
	}
	state := power(strings.TrimSpace(string(data)))
	if state != on && state != off {
		return "", fmt.Errorf("无法识别副屏电源状态 %q，已停止操作。", state)
	}
	return state, nil
}

func setPower(powerPath string, target power) error {
	if target != on && target != off {
		return errors.New("无效的电源设置")
	}
	// Only the fixed sysfs write needs administrator privileges.
	value := string(target) + "\n"
	err := os.WriteFile(powerPath, []byte(value), 0600)
	if errors.Is(err, os.ErrPermission) {
		cmd := exec.Command("/usr/bin/pkexec", "--disable-internal-agent", "/usr/bin/tee", powerPath)
		cmd.Stdin = strings.NewReader(value)
		cmd.Stderr = os.Stderr
		err = cmd.Run()
		if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 126 {
			return errors.New("已取消授权")
		}
	}
	if err != nil {
		return fmt.Errorf("无法设置副屏电源。请检查系统授权和设备权限。\n%w", err)
	}
	state, err := readPower(powerPath)
	if err != nil {
		return err
	}
	if state != target {
		return errors.New("副屏电源状态未按预期改变，请检查驱动。")
	}
	return nil
}

const root = "/sys/class/backlight"

func readInt(path string) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(b)))
}

func brightness(dir string) (int, int, error) {
	maximum, err := readInt(filepath.Join(dir, "max_brightness"))
	if err != nil || maximum <= 0 {
		return 0, 0, errors.New("无法读取亮度范围")
	}
	current, err := readInt(filepath.Join(dir, "brightness"))
	if err != nil || current < 0 || current > maximum {
		return 0, 0, errors.New("无法读取屏幕亮度")
	}
	return int(math.Round(100 * float64(current) / float64(maximum))), maximum, nil
}

func rawValue(percent, maximum int) (int, error) {
	if percent < 1 || percent > 100 || maximum <= 0 {
		return 0, errors.New("亮度应在 1% 到 100% 之间")
	}
	value := int(math.Round(float64(percent) * float64(maximum) / 100))
	if value < 1 {
		value = 1
	}
	return value, nil
}

func setBrightness(d display, percent int) error {
	device := d.ID
	_, maximum, err := brightness(d.dir)
	if err != nil {
		return err
	}
	value, err := rawValue(percent, maximum)
	if err != nil {
		return err
	}
	// logind limits brightness changes to the active local session.
	cmd := exec.Command("/usr/bin/busctl", "--timeout=3s", "call", "org.freedesktop.login1",
		"/org/freedesktop/login1/session/auto", "org.freedesktop.login1.Session",
		"SetBrightness", "ssu", "backlight", device, strconv.Itoa(value))
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintln(os.Stderr, string(out), err)
		return errors.New("调整亮度失败，请检查当前桌面会话权限")
	}
	return nil
}

//go:embed languages.json
var translations string

//go:embed ui.py
var ui string

//go:embed scenes.py
var scenes string

//go:embed assets/*.jpg assets/*.png
var photos embed.FS

//go:embed VERSION
var version string

// Packaged builds use the release timestamp. Local builds use the binary mtime.
var updated string

func main() {
	version = strings.TrimSpace(version)
	if updated == "" {
		if path, err := os.Executable(); err == nil {
			if stat, err := os.Stat(path); err == nil {
				updated = stat.ModTime().Format(time.RFC3339)
			}
		}
	}
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Printf("DeskMate %s  更新时间 %s\n", version, updated)
		return
	}
	// Serve only the embedded photos, on demand, to the GTK renderer.
	if len(os.Args) == 3 && os.Args[1] == "photo" {
		data, err := photos.ReadFile("assets/" + os.Args[2])
		if err != nil {
			os.Exit(1)
		}
		if _, err = os.Stdout.Write(data); err != nil {
			os.Exit(1)
		}
		return
	}
	if (len(os.Args) == 3 || len(os.Args) == 4) && os.Args[1] == "weather" {
		lang := "en"
		if len(os.Args) == 4 {
			lang = os.Args[3]
		}
		data, err := forecast(os.Args[2], lang)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		json.NewEncoder(os.Stdout).Encode(data)
		return
	}
	if len(os.Args) > 1 {
		var err error
		selected := os.Getenv("DESKMATE_PAD")
		screens := discover(root, "/sys/class/drm", os.Getenv("DESKMATE_PRIMARY"), selected)
		switch {
		case len(os.Args) == 4 && os.Args[1] == "set":
			key := os.Args[2]
			target := screens.pad
			if key == "main" {
				target = screens.main
			}
			if key != "main" && key != "pad" && key != "power" {
				err = errors.New("未知屏幕")
			} else if expected := os.Getenv("DESKMATE_TARGET"); expected != "" && expected != target.ID {
				err = errors.New("显示器已变更，请重新选择")
			} else {
				err = target.change(key, os.Args[3])
			}
		case len(os.Args) == 2 && os.Args[1] == "status":
		default:
			os.Exit(2)
		}
		state := screens.snapshot()
		if err != nil {
			state["error"] = err.Error()
		}
		json.NewEncoder(os.Stdout).Encode(state)
		if err != nil {
			os.Exit(1)
		}
		return
	}
	path, err := os.Executable()
	if err != nil {
		panic(err)
	}
	// Reload the renderer after a language change, keeping the Go launcher alive.
	for {
		cmd := exec.Command("/usr/bin/python3", "-I", "-c", "languages = "+translations+"\n"+scenes+"\n"+ui, path)
		cmd.Env = append(os.Environ(), "DESKMATE_VERSION="+version, "DESKMATE_UPDATED="+updated)
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 42 {
				continue
			}
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
}
