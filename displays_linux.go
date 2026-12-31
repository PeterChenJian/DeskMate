package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var drmConnector = regexp.MustCompile("^card[0-9]+-(.+)$")
var i2c = regexp.MustCompile("^i2c-([0-9]+)$")

func normalized(s string) string { return strings.Replace(s, "HDMI-A-", "HDMI-", 1) }

func discover(base, drm, primary, selected string) screens {
	primary = normalized(primary)
	var result screens
	var native, external []display
	used := map[string]bool{}
	entries, _ := os.ReadDir(base)
	for _, entry := range entries {
		name := entry.Name()
		dir := filepath.Join(base, name)
		if _, _, err := brightness(dir); err != nil {
			continue
		}
		d := display{ID: name, Name: name, dir: dir}
		real, _ := filepath.EvalSymlinks(dir)
		for _, part := range strings.Split(real, "/") {
			if match := drmConnector.FindStringSubmatch(part); match != nil {
				d.connector = normalized(match[1])
				used[part] = true
			}
		}
		if name == "asus_screenpad" {
			d.Name = "ASUS ScreenPad"
			result.choices = append(result.choices, d)
		} else {
			if d.connector != "" {
				d.Name = d.connector
			}
			native = append(native, d)
		}
	}
	connected := 0
	ports, _ := os.ReadDir(drm)
	for _, p := range ports {
		match := drmConnector.FindStringSubmatch(p.Name())
		if match == nil || used[p.Name()] {
			continue
		}
		path := filepath.Join(drm, p.Name())
		status, _ := os.ReadFile(filepath.Join(path, "status"))
		if strings.TrimSpace(string(status)) != "connected" {
			continue
		}
		connected++
		port := normalized(match[1])
		if strings.HasPrefix(port, "eDP") || strings.HasPrefix(port, "LVDS") || strings.HasPrefix(port, "DSI") {
			continue
		}
		d := display{ID: p.Name(), Name: port, connector: port, hint: "无 DDC 接口"}
		if bus := connectorBus(path); bus != "" {
			d.bus = bus
			d.ID += ":" + bus
			d.hint = ""
		}
		external = append(external, d)
	}
	all := append(native, external...)
	// Prefer the desktop's primary connector, then a native laptop panel.
	for _, d := range all {
		if primary != "" && d.connector == primary {
			result.main = d
			break
		}
	}
	if result.main.ID == "" && len(native) > 0 {
		result.main = native[0]
		for _, d := range native {
			if d.connector != "" || strings.HasPrefix(d.ID, "intel_backlight") || strings.HasPrefix(d.ID, "amdgpu_bl") {
				result.main = d
				break
			}
		}
	}
	// A desktop with just one connected output has no secondary display,
	// even when the compositor does not report a primary connector.
	if result.main.ID == "" && primary == "" && connected == 1 && len(external) == 1 && len(result.choices) == 0 {
		result.main = external[0]
	}
	// Without connector information, do not silently assign a desktop monitor
	// to the secondary power switch. An explicit selection is still possible.
	for _, d := range all {
		if d.ID == result.main.ID || (d.connector != "" && (d.connector == result.main.connector || d.connector == primary)) {
			continue
		}
		if d.dir != "" && d.connector == "" && len(native) > 1 {
			continue
		} // likely ACPI alias
		result.choices = append(result.choices, d)
	}
	for _, d := range result.choices {
		if d.ID == selected || (selected == "" && (d.ID == "asus_screenpad" ||
			(len(result.choices) == 1 && result.main.ID != "" && (primary != "" || result.main.dir != "")))) {
			result.pad = d
			break
		}
	}
	return result
}

// Some drivers expose the adapter as a child, without a ddc symlink.
// Do not guess across connectors or choose arbitrarily among multiple buses.
func connectorBus(path string) string {
	if target, err := filepath.EvalSymlinks(filepath.Join(path, "ddc")); err == nil {
		if m := i2c.FindStringSubmatch(filepath.Base(target)); m != nil {
			return m[1]
		}
	}
	entries, _ := os.ReadDir(path)
	bus := ""
	for _, entry := range entries {
		if m := i2c.FindStringSubmatch(entry.Name()); m != nil {
			if bus != "" {
				return ""
			}
			bus = m[1]
		}
	}
	return bus
}

func parseVCP(output, code string) (int, int, error) {
	for _, line := range strings.Split(output, "\n") {
		f := strings.Fields(line)
		if len(f) < 4 || f[0] != "VCP" || !strings.EqualFold(strings.TrimPrefix(strings.ToLower(f[1]), "0x"), code) {
			continue
		}
		if code == "10" && f[2] == "C" && len(f) >= 5 {
			v, e := strconv.Atoi(f[3])
			m, e2 := strconv.Atoi(f[4])
			if e == nil && e2 == nil && m > 0 && v >= 0 && v <= m {
				return v, m, nil
			}
		}
		if code == "D6" && (f[2] == "SNC" || f[2] == "CNC" || f[2] == "C") {
			s := f[3]
			if f[2] == "CNC" {
				s = f[len(f)-1]
			}
			v, e := strconv.ParseInt(strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "x"), 16, 16)
			if e == nil && v >= 1 && v <= 5 {
				return int(v), 5, nil
			}
		}
	}
	return 0, 0, errors.New("显示器未返回有效的 DDC/CI 数据")
}

func (d display) ddc(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ddcutil", append([]string{"--bus", d.bus, "--terse"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("DDC/CI i2c-%s: %w %s", d.bus, err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}
func (d display) readVCP(code string) (int, int, error) {
	out, err := d.ddc("getvcp", code)
	if err != nil {
		return 0, 0, err
	}
	return parseVCP(out, code)
}
func (d display) change(key, arg string) error {
	if d.ID == "" || d.hint != "" {
		return errors.New("没有可用的目标屏幕")
	}
	if key == "power" {
		if arg != "0" && arg != "4" {
			return errors.New("无效的电源设置")
		}
		if d.dir != "" {
			path := filepath.Join(d.dir, "bl_power")
			if _, err := readPower(path); err != nil {
				return err
			}
			return setPower(path, power(arg))
		}
		if arg == "0" {
			arg = "1"
		}
		_, err := d.ddc("setvcp", "D6", arg)
		return err
	}
	if key == "pad" && d.dir != "" {
		if state, err := readPower(filepath.Join(d.dir, "bl_power")); err == nil && state == off {
			return errors.New("请先开启副屏")
		}
	}
	percent, err := strconv.Atoi(arg)
	if err != nil {
		return errors.New("亮度设置无效")
	}
	if d.dir != "" {
		return setBrightness(d, percent)
	}
	_, max, err := d.readVCP("10")
	if err != nil {
		return err
	}
	value, err := rawValue(percent, max)
	if err != nil {
		return err
	}
	return d.writeDDC(value)
}

func (d display) writeDDC(value int) error {
	_, err := d.ddc("setvcp", "10", strconv.Itoa(value))
	if err != nil {
		return err
	}
	for _, wait := range []time.Duration{120, 300, 600} {
		time.Sleep(wait * time.Millisecond)
		n, _, err := d.readVCP("10")
		if err == nil && n == value {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return fmt.Errorf("DDC/CI i2c-%s: brightness %d not applied", d.bus, value)
}

func (d display) status(result map[string]any, key string) {
	if d.ID == "" {
		return
	}
	result[key+"_id"] = d.ID
	result[key+"_name"] = d.Name
	if d.dir != "" {
		if n, _, err := brightness(d.dir); err == nil {
			result[key] = n
		}
		if key == "pad" {
			if state, err := readPower(filepath.Join(d.dir, "bl_power")); err == nil {
				result["power"] = state == on
			}
		}
		return
	}
	hint := d.hint
	if d.bus != "" {
		if _, err := exec.LookPath("ddcutil"); err != nil {
			hint = "需安装 ddcutil"
		} else {
			// A monitor may support brightness without supporting the power VCP.
			if v, m, err := d.readVCP("10"); err == nil {
				result[key] = (v*100 + m/2) / m
			} else {
				result[key+"_diagnostic"] = err.Error()
				hint = "检查 DDC/CI"
				if strings.Contains(err.Error(), "EACCES") || strings.Contains(err.Error(), "Permission denied") {
					hint = "I²C 权限不足"
				} else if _, stat := os.Stat("/dev/i2c-" + d.bus); os.IsNotExist(stat) {
					hint = "缺少 i2c-dev"
				}
			}
			if key == "pad" && hint != "I²C 权限不足" && hint != "缺少 i2c-dev" {
				if v, _, err := d.readVCP("D6"); err == nil {
					result["power"] = v == 1
				}
			}
		}
	}
	if hint != "" {
		result[key+"_name"] = fmt.Sprintf("%s · %s", d.Name, hint)
	}
}

func (s screens) snapshot() map[string]any {
	result := map[string]any{"choices": s.choices}
	s.main.status(result, "main")
	s.pad.status(result, "pad")
	return result
}

func monitors(selected string) screens {
	return discover(root, "/sys/class/drm", primaryConnector(), selected)
}
