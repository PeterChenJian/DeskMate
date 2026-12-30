package main

import (
	"math"
	"time"
)

// All times are wall-clock minutes in the scene's own time zone.
type illumination struct {
	day, night, dawn, dusk, elevation float64
}

func minuteOfDay(t time.Time) float64 {
	return float64(t.Hour()*60+t.Minute()) + float64(t.Second())/60
}
func smooth(a, b, n float64) float64 {
	f := min(1., max(0., (n-a)/(b-a)))
	return f * f * (3 - 2*f)
}
func cycle(now, rise, set, fade float64) illumination {
	// Clamp twilight around midnight and on very short days.
	span := min(fade, (set-rise)/2, (1440-set+rise)/2)
	if span <= 0 {
		return illumination{night: 1}
	}
	mid := (rise + set) / 2
	if now < mid-720 {
		now += 1440
	} else if now > mid+720 {
		now -= 1440
	}
	d := min(now-rise, set-now)
	day := smooth(0, span, d)
	night := 1 - smooth(-span, 0, d)
	light := illumination{day: day, night: night, elevation: max(0., math.Sin(math.Pi*(now-rise)/(set-rise)))}
	if now < mid {
		light.dawn = 1 - day - night
	} else {
		light.dusk = 1 - day - night
	}
	return light
}
func aquariumLight(now time.Time) illumination {
	// A home aquarium follows a local lamp schedule even when offline.
	return cycle(minuteOfDay(now), 6*60+30, 18*60+30, 105)
}
func weatherLight(now time.Time, rise, set string, isDay bool) illumination {
	a, err := time.Parse("2006-01-02T15:04", rise)
	b, err2 := time.Parse("2006-01-02T15:04", set)
	if err == nil && err2 == nil && minuteOfDay(a) < minuteOfDay(b) {
		return cycle(minuteOfDay(now), minuteOfDay(a), minuteOfDay(b), 60)
	}
	// Polar day and polar night can have no sunrise or sunset in the response.
	if isDay {
		return illumination{day: 1, elevation: 1}
	}
	return illumination{night: 1}
}
func (l illumination) apply(u map[string]any) {
	u["Night"] = float32(l.night)
	u["Dawn"] = float32(l.dawn)
	u["Dusk"] = float32(l.dusk)
	u["Elevation"] = float32(l.elevation)
}
