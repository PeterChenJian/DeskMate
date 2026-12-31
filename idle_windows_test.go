package main

import "testing"

func TestWindowsIdle(t *testing.T) {
	if sample := systemIdle(); !sample.ok || sample.duration < 0 {
		t.Fatalf("invalid last-input sample %+v", sample)
	}
}

func TestWindowsMissingDisplay(t *testing.T) {
	for _, key := range []string{"main", "pad", "power"} {
		if err := (display{}).change(key, "4"); err == nil {
			t.Errorf("%s accepted a missing display", key)
		}
	}
}
