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
	// The live slider (including a button burst) may already have applied
	// this value. Avoid restarting the transition with an identical write.
	if before, ok := readLevel(); ok && math.Abs(before*100-float64(target)) <= .5 {
		wait(80 * time.Millisecond)
		if after, ok := readLevel(); ok && math.Abs(after*100-float64(target)) <= .5 {
			return nil
		}
	}
	status := setLevel()
	if settled() {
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

// Treat a burst of button taps as a single slider gesture. Keep the target
// independent of intermediate system readings until the user stops tapping.
type panelSteps struct {
	key          string
	from, target int
	started      time.Time
}

func (g *widget) startSteps(key string, from, target int, now time.Time) {
	if previewPanel == nil || g.devices[key+"_builtin"] != true {
		g.request(key, fmt.Sprint(target))
		return
	}
	if g.steps.key == key {
		from = g.steps.from
		if g.preview.pending != nil {
			from = g.preview.value
		}
	}
	g.steps = panelSteps{key, from, target, now}
	g.advanceSteps(now)
}

func (g *widget) advanceSteps(now time.Time) {
	s := g.steps
	if s.key == "" {
		return
	}
	elapsed := now.Sub(s.started)
	id, _ := g.devices[s.key+"_id"].(string)
	value := s.target
	if elapsed < 70*time.Millisecond {
		value = s.from + (s.target-s.from)/2
	}
	g.preview.update(now, id, value)
	if elapsed >= 260*time.Millisecond {
		g.steps = panelSteps{}
		g.request(s.key, fmt.Sprint(s.target))
	}
}

// Use the same user-brightness source as the UI snapshot. CoreDisplay
// can lag behind DisplayServices, so use it only if the latter is unavailable.
func verifyPanelLevel(level float64, valid bool, core float64) (float64, bool) {
	if valid {
		return level, true
	}
	return core, core >= 0 && core <= 1
}
