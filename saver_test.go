package main

import (
	"encoding/json"
	"math"
	"slices"
	"testing"
	"time"
)

func TestUpgradeAndPersist(t *testing.T) {
	p := prefs{Saver: saverSettings{Drift: true}}
	if err := json.Unmarshal([]byte(`{"Page":"tank","City":"上海","Language":"zh-CN"}`), &p); err != nil {
		t.Fatal(err)
	}
	p.Saver.normalize()
	if p.Page != "tank" || p.City != "上海" || p.Language != "zh-CN" || p.Saver != (saverSettings{false, 5, "follow", "main", true}) {
		t.Fatal(p)
	}
	p.Saver = saverSettings{true, 30, "weather", "all", false}
	raw, _ := json.Marshal(p)
	var other prefs
	if err := json.Unmarshal(raw, &other); err != nil || other != p {
		t.Fatal(err, other)
	}
}
func TestIdleThresholdAndLock(t *testing.T) {
	for _, n := range delays {
		s := saverSettings{Enabled: true, Minutes: n}
		threshold := time.Duration(n) * time.Minute
		if s.due(idleSample{threshold - time.Millisecond, true, false}) || s.due(idleSample{threshold, false, false}) || s.due(idleSample{threshold, true, true}) || !s.due(idleSample{threshold, true, false}) {
			t.Fatal(n)
		}
		s.Enabled = false
		if s.due(idleSample{threshold, true, false}) {
			t.Fatal("disabled")
		}
	}
}
func TestSaverScreens(t *testing.T) {
	for _, tc := range []struct {
		target string
		count  int
		ids    []int
	}{
		{"main", 2, []int{0}}, {"all", 3, []int{0, 1, 2}}, {"pad", 1, nil}, {"pad", 3, []int{1}}, {"all", 0, nil},
	} {
		s := saverSettings{Target: tc.target}
		if !slices.Equal(s.screens(tc.count), tc.ids) {
			t.Fatal(tc)
		}
	}
}
func TestClockCentered(t *testing.T) {
	for _, size := range [][2]float64{{1920, 1080}, {1280, 720}, {1080, 1920}, {3840, 1100}} {
		w, h := size[0], size[1]
		x, y, cw, ch := clockRect(w, h, 60, false)
		if x <= 0 || y <= 0 || math.Abs(x+cw/2-w/2) > .01 || math.Abs(y+ch/2-h/2) > .01 {
			t.Fatal(size)
		}
		u, v, _, _ := clockRect(w, h, 60, true)
		if u == x || v == y || math.Abs(x-u) > 12 || math.Abs(y-v) > 9 {
			t.Fatal(u, v)
		}
	}
}
