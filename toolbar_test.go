package main

import "testing"

func TestToolbarReleaseAndDismiss(t *testing.T) {
	g := widget{prefs: prefs{Page: "tank"}}
	tap := func(x, y int) {
		t.Helper()
		g.x, g.y = x, y
		if err := g.mouse(true, false); err != nil {
			t.Fatal(err)
		}
		if err := g.mouse(false, true); err != nil {
			t.Fatal(err)
		}
	}
	g.x, g.y = 1069, 35
	if err := g.mouse(true, false); err != nil {
		t.Fatal("language action failed on press")
	}
	g.x = 410
	if err := g.mouse(false, true); err != nil || g.Page != "tank" || g.menu != "" {
		t.Fatal("drag across buttons triggered a command")
	}
	tap(928, 36)
	if g.menu != "language" {
		t.Fatal(g.menu)
	}
	tap(330, 210)
	if g.menu != "" || len(g.food) != 0 {
		t.Fatal("outside click reached aquarium")
	}
	tap(935, 35)
	tap(935, 35)
	if g.menu != "" {
		t.Fatal("language button must toggle")
	}
	tap(935, 35)
	tap(285, 36)
	if g.Page != "clock" || g.menu != "" {
		t.Fatal("tab switch from menu")
	}
	tap(757, 34)
	if g.menu != "saver" {
		t.Fatal(g.menu)
	}
	tap(705, 368)
	if g.menu != "" {
		t.Fatal("done did not dismiss settings")
	}
}
func TestBrightnessControls(t *testing.T) {
	g := widget{devices: map[string]any{"pad_id": "external", "power": false, "main": 54, "pad": 74}}
	for _, b := range g.brightnessButtons(1) {
		g.x, g.y = b.x+12, b.y+12
		if g.action() != "" {
			t.Fatal("off display actionable", b)
		}
		g.devices["power"] = true
		if g.action() != b.id {
			t.Fatal("enabled control not actionable", b)
		}
		g.devices["power"] = false
	}
	for x, want := range map[int]int{0: 1, 781: 1, 901: 51, 1021: 100, 1200: 100} {
		if brightnessAt(x) != want {
			t.Fatal(x)
		}
	}
	g.x, g.y = 1032, 196
	if g.action() != "power" {
		t.Fatal("power unavailable")
	}
	g.busy = true
	if g.action() != "" {
		t.Fatal("duplicate power action")
	}
}

func TestSingleMonitorControls(t *testing.T) {
	g := widget{devices: map[string]any{"main_id": "laptop", "main": 53}}
	if g.hasPad() {
		t.Fatal("phantom secondary")
	}
	for _, b := range g.brightnessButtons(0) {
		g.x, g.y = b.x+12, b.y+12
		if g.action() != b.id {
			t.Fatalf("missing single-screen action %s", b.id)
		}
	}
	pad := g.brightnessButtons(1)
	for _, b := range append([]button{deviceButton, powerButton}, pad[:]...) {
		g.x, g.y = b.x+17, b.y+17
		if action := g.action(); action == "device" || action == "power" || action == "pad" || action == "pad+" || action == "pad-" {
			t.Errorf("hidden control active: %s", action)
		}
	}
	g.devices["choices"] = []display{{ID: "HDMI"}}
	if !g.hasPad() || !g.selectable() {
		t.Fatal("cannot select newly connected display")
	}
	g.devices["pad_id"] = "HDMI"
	g.devices["power"] = false
	if !g.hasPad() {
		t.Fatal("cannot wake a powered-off display")
	}
}

func TestNativeWindowToolbar(t *testing.T) {
	g := widget{y: 35}
	for x, want := range map[int]string{42: "about", 110: "about", 780: "saver", 873: "preview", 1021: "language", 1069: "language"} {
		g.x = x
		if got := g.action(); got != want {
			t.Errorf("x=%d got %q want %q", x, got, want)
		}
	}
}
