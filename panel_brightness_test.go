package main

import (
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
		{"ignored", []float64{.8, .8, .8, .8, .5, .5}, 0, true, false},
		{"reverted", []float64{.5, .8, .8, .8, .8}, 0, true, true},
		{"rejected", []float64{.5, .5}, -1, true, false},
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
