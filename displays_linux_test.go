package main

import (
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T, path, value string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(value), 0644); err != nil {
		t.Fatal(err)
	}
}
func addBacklight(t *testing.T, base, name string) {
	t.Helper()
	fixture(t, filepath.Join(base, name, "brightness"), "50")
	fixture(t, filepath.Join(base, name, "max_brightness"), "200")
}
func TestLaptopDiscovery(t *testing.T) {
	for _, name := range []string{"intel_backlight", "amdgpu_bl1", "nvidia_0", "acpi_video0"} {
		dir := t.TempDir()
		addBacklight(t, dir, name)
		if s := discover(dir, "", "", ""); s.main.ID != name || s.pad.ID != "" {
			t.Fatal(s)
		}
		addBacklight(t, dir, "asus_screenpad")
		fixture(t, filepath.Join(dir, "asus_screenpad/bl_power"), "4")
		data := discover(dir, "", "", "").snapshot()
		if data["main_id"] != name || data["power"] != false || data["main"] != 25 {
			t.Fatal(data)
		}
	}
}
func TestSecondPanel(t *testing.T) {
	dir := t.TempDir()
	for _, id := range []string{"card0-eDP-1", "card0-eDP-2"} {
		path := filepath.Join(t.TempDir(), id, "light")
		addBacklight(t, filepath.Dir(path), "light")
		if err := os.Symlink(path, filepath.Join(dir, id+"-light")); err != nil {
			t.Fatal(err)
		}
	}
	screens := discover(dir, "", "eDP-2", "")
	if screens.pad.connector != "eDP-1" {
		t.Fatal(screens)
	}
	data := screens.snapshot()
	if _, ok := data["power"]; ok || data["pad"] != 25 {
		t.Fatal(data)
	}
}
func TestExternal(t *testing.T) {
	base := t.TempDir()
	drm := t.TempDir()
	addBacklight(t, base, "amdgpu_bl0")
	for _, name := range []string{"card0-HDMI-A-1", "card0-DP-2"} {
		fixture(t, filepath.Join(drm, name, "status"), "connected\n")
		if err := os.MkdirAll(filepath.Join(drm, name, "i2c-7"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("i2c-7", filepath.Join(drm, name, "ddc")); err != nil {
			t.Fatal(err)
		}
	}
	if s := discover(base, drm, "eDP-1", ""); s.pad.ID != "" || len(s.choices) != 2 {
		t.Fatal(s)
	}
	id := "card0-HDMI-A-1:7"
	if s := discover(base, drm, "eDP-1", id); s.pad.bus != "7" || s.pad.Name != "HDMI-1" {
		t.Fatal(s)
	}
	if s := discover(base, drm, "HDMI-1", id); s.pad.ID != "" || s.main.ID != id {
		t.Fatal(s)
	}
	fixture(t, filepath.Join(drm, "card0-HDMI-A-1/status"), "disconnected")
	if s := discover(base, drm, "eDP-1", id); s.pad.ID != "" {
		t.Fatal(s)
	}
	if s := discover(base, drm, "eDP-1", ""); s.pad.Name != "DP-2" {
		t.Fatal(s)
	}
}
func TestDDC(t *testing.T) {
	for _, test := range []struct {
		line, code string
		v, m       int
	}{
		{"VCP 10 C 60 120", "10", 60, 120}, {"VCP D6 SNC x01", "D6", 1, 5},
		{"VCP D6 SNC x04", "D6", 4, 5}, {"VCP D6 CNC x00 x00 x00 x04", "D6", 4, 5},
		{"VCP 10 C 40 0", "10", 0, 0}, {"VCP D6 ERR", "D6", 0, 0},
	} {
		v, m, err := parseVCP(test.line, test.code)
		if v != test.v || m != test.m || (err != nil) != (test.m == 0) {
			t.Fatal(test, v, m, err)
		}
	}
}

func TestDDCCommands(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "ddcutil")
	fixture(t, script, `#!/bin/sh
[ "$1 $2 $3" = "--bus 7 --terse" ] || exit 2
case "$4 $5" in
"getvcp D6") echo 'VCP D6 SNC x01';;
"getvcp 10") if [ -f "$TEST_LOG" ]; then echo 'VCP 10 C 40 80'; else echo 'VCP 10 C 20 80'; fi;;
"setvcp D6"|"setvcp 10") echo "$5 $6" >> "$TEST_LOG";;
*) exit 3;;
esac
`)
	if err := os.Chmod(script, 0755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "calls")
	t.Setenv("TEST_LOG", log)
	t.Setenv("PATH", dir)
	d := display{ID: "card0-DP-2:7", bus: "7"}
	data := map[string]any{}
	d.status(data, "pad")
	if data["pad"] != 25 || data["power"] != true {
		t.Fatal(data)
	}
	for _, args := range [][2]string{{"pad", "50"}, {"power", "4"}, {"power", "0"}} {
		if err := d.change(args[0], args[1]); err != nil {
			t.Fatal(err)
		}
	}
	out, err := os.ReadFile(log)
	if err != nil || string(out) != "10 40\nD6 4\nD6 1\n" {
		t.Fatal(string(out), err)
	}
}

func TestDDCChildBus(t *testing.T) {
	dir := t.TempDir()
	fixture(t, filepath.Join(dir, "card0-DP-3", "status"), "connected")
	fixture(t, filepath.Join(dir, "card0-DP-3", "i2c-8", "name"), "AUX")
	if discover("", dir, "DP-3", "").main.bus != "8" {
		t.Fatal("missing child bus")
	}
	fixture(t, filepath.Join(dir, "card0-DP-3", "i2c-9", "name"), "AUX")
	if discover("", dir, "DP-3", "").main.bus != "" {
		t.Fatal("ambiguous bus")
	}
}

func TestDDCPermissionsAndUnsupportedPower(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "ddcutil")
	fixture(t, script, `#!/bin/sh
if [ "$DENIED" = 1 ]; then echo "EACCES" >&2; exit 1; fi
if [ "$5" = "D6" ]; then exit 1; fi
echo 'VCP 0x10 C 60 120'
`)
	os.Chmod(script, 0755)
	t.Setenv("PATH", dir)
	d := display{ID: "card0-DP-3:12", Name: "DP-3", bus: "12"}
	data := map[string]any{}
	d.status(data, "pad")
	if data["pad"] != 50 || data["power"] != nil {
		t.Fatal(data)
	}
	t.Setenv("DENIED", "1")
	data = map[string]any{}
	d.status(data, "pad")
	if data["pad"] != nil || data["pad_name"] != "DP-3 · I²C 权限不足" {
		t.Fatal(data)
	}
}
