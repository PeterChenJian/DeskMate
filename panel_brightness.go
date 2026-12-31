package main

import (
	"fmt"
	"math"
	"time"
)

// A successful DisplayServices call can precede the backlight transition.
// Confirm the requested level with two samples before refreshing the UI.
func applyPanelBrightness(target int, readLevel func() (float64, bool), setLevel func() int32, fallback func(), wait func(time.Duration)) error {
	var actual float64
	var valid bool
	settled := func() bool {
		matches := 0
		for _, delay := range []time.Duration{50, 80, 140, 200} {
			wait(delay * time.Millisecond)
			actual, valid = readLevel()
			if valid && math.Abs(actual*100-float64(target)) <= 1 {
				matches++
				if matches == 2 {
					return true
				}
			} else {
				matches = 0
			}
		}
		return false
	}
	status := setLevel()
	if status == 0 && settled() {
		return nil
	}
	if fallback != nil {
		fallback()
		if settled() {
			return nil
		}
	}
	if !valid {
		return fmt.Errorf("cannot verify built-in brightness (DisplayServices status %d)", status)
	}
	return fmt.Errorf("built-in display reported %.1f%% after requesting %d%% (DisplayServices status %d)", actual*100, target, status)
}

// Limit in-flight writes to one. The final commit waits for the last
// preview so a late slider event cannot undo the released position.
type panelPreview struct {
	pending chan struct{}
	last    time.Time
	value   int
}

var previewPanel func(string, int)

func (p *panelPreview) update(now time.Time, id string, value int) {
	if previewPanel == nil || id == "" || value == p.value || now.Sub(p.last) < 65*time.Millisecond {
		return
	}
	if p.pending != nil {
		select {
		case <-p.pending:
		default:
			return
		}
	}
	done := make(chan struct{})
	p.pending, p.last, p.value = done, now, value
	go func(write func(string, int)) { defer close(done); write(id, value) }(previewPanel)
}
