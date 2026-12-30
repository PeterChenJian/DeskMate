package main

import (
	"math"
	"time"
)

// All cycles divide 24 hours, so a change of date does not reset a fade.
var scenery = map[string][]string{
	"clear":         {"day", "ridge", "partly"},
	"partly":        {"partly", "valley", "ridge"},
	"cloud":         {"cloud", "valley", "misty"},
	"fog":           {"fog", "misty", "valley"},
	"rain":          {"rain", "rainfall"},
	"snow":          {"snow", "ice"},
	"storm":         {"storm", "lightning"},
	"twilight":      {"twilight", "sunset"},
	"night":         {"lake", "night", "galaxy"},
	"overcastNight": {"cloud", "fog", "valley"},
	"rainNight":     {"rainy", "rainfall", "rain"},
}

type backdrop struct {
	photo string
	alpha float64
}

func backgrounds(kind string, local time.Time, l illumination) []backdrop {
	seconds := float64(local.Hour()*3600+local.Minute()*60+local.Second()) + float64(local.Nanosecond())/1e9
	slot := int(seconds / 36)
	fade := smooth(30, 36, math.Mod(seconds, 36))
	layers := make([]backdrop, 0, 4)
	add := func(key string, strength float64) {
		if strength <= 0 {
			return
		}
		set := scenery[key]
		// Composite the pair over the previous scene with a combined opacity
		// equal to strength even when twilight and a scene change coincide.
		second := strength * fade
		if second < 1 {
			layers = append(layers, backdrop{set[slot%len(set)], strength * (1 - fade) / (1 - second)})
		}
		if second > 0 {
			layers = append(layers, backdrop{set[(slot+1)%len(set)], second})
		}
	}
	switch kind {
	case "clear", "partly":
		if l.night > 0 {
			if l.night < 1 {
				add("twilight", 1)
			}
			add("night", l.night)
		} else {
			add(kind, 1)
			add("twilight", l.dawn+l.dusk)
		}
	case "rain", "cloud":
		if l.night < 1 {
			add(kind, 1)
		}
		if kind == "rain" {
			add("rainNight", l.night)
		} else {
			add("overcastNight", l.night)
		}
	default:
		add(kind, 1)
	}
	return layers
}

// Darken both the sky and its moving layers in the hours around midnight.
func nightExposure(local time.Time, l illumination) float64 {
	minutes := minuteOfDay(local)
	return 1 - l.night*(.36+.34*(1-smooth(90, 330, math.Min(minutes, 1440-minutes))))
}
