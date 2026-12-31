package main

import (
	"errors"
	"testing"
	"time"
)

func TestPanelBrightness(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		values                  []float64
		status                  int32
		wantFallback, wantError bool
	}{
		{"delayed", []float64{.8, .7, .5, .5}, 0, false, false},
		{"ignored", []float64{.8, .8, .8, .8, .8, .5, .5}, 0, true, false},
		{"reverted", []float64{.5, .8, .8, .8, .8}, 0, true, true},
		{"rejected", []float64{.7, .7, .7, .7, .7, .5, .5}, -1, true, false},
		{"late preview", []float64{.6, .5, .5}, -1, false, false},
		{"unreadable", []float64{-1}, 0, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index := 0
			fallback := false
			err := applyPanelBrightness(50, func() (float64, bool) {
				v := tc.values[min(index, len(tc.values)-1)]
				index++
				return v, v >= 0
			}, func() int32 { return tc.status }, func() { fallback = true }, func(time.Duration) {})
			if fallback != tc.wantFallback || (err != nil) != tc.wantError {
				t.Fatalf("fallback=%t, err=%v", fallback, err)
			}
		})
	}
}

func TestPreviewCoalescesWrites(t *testing.T) {
	old := previewPanel
	defer func() { previewPanel = old }()
	gate := make(chan struct{})
	previewPanel = func(_ string, _ int) { <-gate }
	var p panelPreview
	now := time.Now()
	p.update(now, "1", 50)
	first := p.pending
	if first == nil {
		t.Fatal("preview not scheduled")
	}
	p.update(now.Add(time.Second), "1", 70)
	if first != p.pending {
		t.Fatal("concurrent write")
	}
	close(gate)
	<-first
	p.update(now.Add(time.Second), "1", 70)
	if p.pending == first || p.value != 70 {
		t.Fatal("new preview dropped")
	}
	<-p.pending
}

func TestMacBrightnessButtons(t *testing.T) {
	oldPreview, oldDetect := previewPanel, detectScreens
	defer func() { previewPanel, detectScreens = oldPreview, oldDetect }()
	detectScreens = func(string) screens { return screens{} }
	writes := make(chan int, 128)
	previewPanel = func(id string, value int) {
		if id != "42" {
			t.Errorf("wrong display %q", id)
		}
		writes <- value
	}
	g := widget{devices: map[string]any{"main_id": "42", "main": 50, "main_builtin": true}, hardware: make(chan result, 2)}
	tap := func(index, want int) {
		t.Helper()
		b := g.brightnessButtons(0)[index]
		g.x, g.y = b.x+17, b.y+17
		if err := g.mouse(true, false); err != nil || g.devices["main"] != want {
			t.Fatalf("press: %v %v", g.devices, err)
		}
		if err := g.mouse(false, true); err != nil || g.devices["main"] != want {
			t.Fatalf("release: %v %v", g.devices, err)
		}
	}
	flush := func(want int) {
		t.Helper()
		if g.busy || g.steps.target != want {
			t.Fatalf("premature commit or wrong target: %+v", g.steps)
		}
		start := g.steps.started
		if g.preview.pending != nil {
			<-g.preview.pending
		}
		g.advanceSteps(start.Add(120 * time.Millisecond))
		<-g.preview.pending
		if g.busy || g.preview.value != want {
			t.Fatalf("preview %d want %d", g.preview.value, want)
		}
		g.advanceSteps(start.Add(300 * time.Millisecond))
		select {
		case <-g.hardware:
		case <-time.After(time.Second):
			t.Fatal("no hardware request")
		}
		last := 0
		for len(writes) > 0 {
			last = <-writes
		}
		if last != want || !g.busy || g.steps.key != "" {
			t.Fatalf("wrote %d, want %d", last, want)
		}
	}
	report := func(value int) {
		g.finishHardware(result{data: map[string]any{"main_id": "42", "main": value, "main_builtin": true}}, time.Now())
	}
	for i := 0; i < 10; i++ {
		tap(2, 55)
		tap(2, 60)
		tap(2, 65)
		tap(0, 60)
		flush(60)
		tap(0, 55)
		tap(0, 50)
		report(60)
		flush(50)
		report(50)
	}
	tap(2, 55)
	b := g.brightnessButtons(0)[1]
	g.x, g.y = b.x+20, b.y+17
	if err := g.mouse(true, false); err != nil || g.drag != "main" || g.steps.key != "" {
		t.Fatal("slider did not take over")
	}
	<-g.preview.pending
	g.drag = ""
	g.preview = panelPreview{}
	tap(0, 50)
	flush(50)
	tap(2, 55)
	g.finishHardware(result{data: map[string]any{"main_id": "73", "main": 80}}, time.Now())
	if g.busy || g.steps.key != "" || g.devices["main"] != 80 {
		t.Fatal("queued write followed a display change")
	}
}

func TestPanelReadbackDisagreement(t *testing.T) {
	for _, core := range []float64{.6, .505, -1, 0, 1.2} {
		read := func() (float64, bool) { return verifyPanelLevel(.5, true, core) }
		err := applyPanelBrightness(50, read, func() int32 { t.Fatal("duplicate write"); return -1 }, func() { t.Fatal("unnecessary fallback") }, func(time.Duration) {})
		if err != nil {
			t.Fatal(err)
		}
	}
	if v, ok := verifyPanelLevel(0, false, .5); !ok || v != .5 {
		t.Fatal("missing DisplayServices reading")
	}
	if _, ok := verifyPanelLevel(0, false, -1); ok {
		t.Fatal("invalid readings accepted")
	}
}

func TestPanelFailureMessage(t *testing.T) {
	data := map[string]any{"main_builtin": true, "main_id": "42", "main": 50}
	g := widget{brightnessKey: "main", devices: data}
	now := time.Now()
	g.finishHardware(result{data: data, err: errors.New("stale readback")}, now)
	if !g.brightnessFailure || !g.errorUntil.After(now) {
		t.Fatal("wrong message for brightness failure")
	}
	g.brightnessKey = "main"
	g.finishHardware(result{data: data}, now)
	if g.errorUntil.After(now) {
		t.Fatal("stale warning after success")
	}
}
