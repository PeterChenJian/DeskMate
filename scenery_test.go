package main

import (
	"math"
	"testing"
	"time"
)

func TestWeatherRotation(t *testing.T) {
	for _, kind := range []string{"clear", "partly", "cloud", "rain", "snow", "storm", "fog"} {
		for _, l := range []illumination{{day: 1}, {night: 1}, {night: .4, dawn: .6}, {day: .7, dusk: .3}} {
			seen := map[string]bool{}
			for i := range 110 {
				layers := backgrounds(kind, time.Unix(int64(i), 0).UTC(), l)
				if len(layers) == 0 || math.Abs(layers[0].alpha-1) > 1e-6 {
					t.Fatalf("%s uncovered frame %v", kind, layers)
				}
				for _, layer := range layers {
					if !seen[layer.photo] {
						for _, base := range []string{"assets/", "assets/hd/"} {
							f, err := photos.Open(base + layer.photo + ".jpg")
							if err != nil {
								t.Fatal(err)
							}
							f.Close()
						}
					}
					seen[layer.photo] = true
				}
			}
			if len(seen) < 2 {
				t.Fatalf("%s didn't change scenes", kind)
			}
		}
	}
}
func TestLocalMidnightExposure(t *testing.T) {
	midnight := time.Date(2026, 12, 31, 0, 0, 0, 0, time.FixedZone("Shanghai", 8*3600))
	l := illumination{night: 1}
	if nightExposure(midnight, l) >= .35 || nightExposure(midnight, l) >= nightExposure(midnight.Add(-4*time.Hour), l) || nightExposure(midnight, illumination{day: 1}) != 1 {
		t.Fatal("night exposure")
	}
}
