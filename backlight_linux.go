package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

const mutter = "org.gnome.Mutter.DisplayConfig"

func displayConfig() dbus.BusObject {
	c, err := dbus.SessionBus()
	if err != nil {
		return nil
	}
	return c.Object(mutter, "/org/gnome/Mutter/DisplayConfig")
}

func primaryConnector() string {
	if name := os.Getenv("DESKMATE_PRIMARY"); name != "" {
		return name
	}
	obj := displayConfig()
	if obj == nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	call := obj.CallWithContext(ctx, mutter+".GetCurrentState", 0)
	if call.Err != nil || len(call.Body) < 3 {
		return ""
	}
	var logical []struct {
		X, Y       int32
		Scale      float64
		Transform  uint32
		Primary    bool
		Monitors   []struct{ Connector, Vendor, Product, Serial string }
		Properties map[string]dbus.Variant
	}
	if dbus.Store(call.Body[2:3], &logical) == nil {
		for _, l := range logical {
			if l.Primary && len(l.Monitors) > 0 {
				return l.Monitors[0].Connector
			}
		}
	}
	return ""
}

// Use the connector, never the first monitor returned by the compositor.
func compositorBrightness(d display, percent int) error {
	obj := displayConfig()
	if obj == nil {
		return errors.New("no compositor")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var v dbus.Variant
	if err := obj.CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, mutter, "Backlight").Store(&v); err != nil {
		return err
	}
	var state struct {
		Serial  uint32
		Outputs []map[string]dbus.Variant
	}
	if err := v.Store(&state); err != nil {
		return err
	}
	for _, out := range state.Outputs {
		if out["connector"].Value() != d.connector || out["active"].Value() == false {
			continue
		}
		lo, _ := out["min"].Value().(int32)
		hi, _ := out["max"].Value().(int32)
		value, err := rawValue(percent, int(hi))
		if err != nil {
			return err
		}
		return obj.CallWithContext(ctx, mutter+".SetBacklight", 0, state.Serial, d.connector, max(lo, int32(value))).Err
	}
	return errors.New("connector unavailable")
}

func verifyBacklight(dir string, value int, set func() error) error {
	if err := set(); err != nil {
		return err
	}
	for i := 0; i < 12; i++ {
		if n, err := readInt(filepath.Join(dir, "brightness")); err == nil && n == value {
			return nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	return errors.New("brightness readback mismatch")
}

func setBrightness(d display, percent int) error {
	_, maximum, err := brightness(d.dir)
	if err != nil {
		return err
	}
	value, err := rawValue(percent, maximum)
	if err != nil {
		return err
	}
	if d.dir != filepath.Join(root, d.ID) || filepath.Base(d.ID) != d.ID || d.ID == ".." || d.ID == "." || d.ID == "" {
		return errors.New("invalid backlight device")
	}
	path := filepath.Join(d.dir, "brightness")
	data := fmt.Sprintf("%d\n", value)
	var failures []error
	try := func(method string, write func() error) bool {
		if err := verifyBacklight(d.dir, value, write); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", method, err))
			return false
		}
		return true
	}
	if try("sysfs", func() error { return os.WriteFile(path, []byte(data), 0600) }) {
		return nil
	}
	if try("logind", func() error {
		bus, err := dbus.SystemBus()
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		return bus.Object("org.freedesktop.login1", "/org/freedesktop/login1/session/auto").CallWithContext(ctx, "org.freedesktop.login1.Session.SetBrightness", 0, "backlight", d.ID, uint32(value)).Err
	}) {
		return nil
	}
	if d.connector != "" && try("Mutter", func() error { return compositorBrightness(d, percent) }) {
		return nil
	}
	if try("brightnessctl", func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		return exec.CommandContext(ctx, "/usr/bin/brightnessctl", "-c", "backlight", "-d", d.ID, "set", fmt.Sprint(value)).Run()
	}) {
		return nil
	}
	if try("pkexec", func() error {
		cmd := exec.Command("/usr/bin/pkexec", "--disable-internal-agent", "/usr/bin/tee", path)
		cmd.Stdin = strings.NewReader(data)
		return cmd.Run()
	}) {
		return nil
	}
	return errors.Join(failures...)
}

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
