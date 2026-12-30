package main

import (
	"math"
	"testing"
	"time"
)

func TestCycle(t *testing.T) {
	for _, limits := range [][2]float64{{390, 1110}, {90, 1390}, {700, 740}, {10, 1430}} {
		previous := cycle(1439.99, limits[0], limits[1], 105)
		for i := range 14400 {
			l := cycle(float64(i)/10, limits[0], limits[1], 105)
			if math.Abs(l.day+l.night+l.dawn+l.dusk-1) > 1e-8 || math.Abs(previous.night-l.night) > .02 || math.Abs(previous.day-l.day) > .02 {
				t.Fatal(i, l, previous)
			}
			previous = l
		}
	}
}

func TestIndependentTimeZones(t *testing.T) {
	local := time.Date(2026, 12, 30, 18, 30, 0, 0, time.FixedZone("local", 8*3600))
	if aquariumLight(local).dusk != 1 {
		t.Fatal("expected evening lamp")
	}
	city := local.In(time.FixedZone("city", -4*3600))
	if weatherLight(city, "2026-12-30T06:30", "2026-12-30T17:10", true).dawn != 1 {
		t.Fatal("city sunrise")
	}
	if weatherLight(city, "", "", false).night != 1 || weatherLight(city, "", "", true).day != 1 {
		t.Fatal("polar fallback")
	}
	if aquariumLight(local.Add(5*time.Hour)).night != 1 || aquariumLight(local.Add(-6*time.Hour)).day != 1 {
		t.Fatal("night/day lamp")
	}
}
