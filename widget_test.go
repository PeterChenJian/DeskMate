package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"
)

func TestLanguages(t *testing.T) {
	var dict map[string]map[string]string
	if err := json.Unmarshal([]byte(translations), &dict); err != nil {
		t.Fatal(err)
	}
	for _, code := range codes[1:] {
		if localeFor(code) != code || len(strings.Fields(dict[code]["weekdays"])) != 7 {
			t.Fatal(code)
		}
		for key := range dict["en"] {
			if dict[code][key] == "" {
				t.Error(code, key)
			}
		}
	}
	for tag, want := range map[string]string{"zh_HK.UTF-8": "zh-TW", "zh-Hant": "zh-TW", "pt_PT": "pt-BR", "zh_SG": "zh-CN", "fr_CA": "fr", "C": "en"} {
		if localeFor(tag) != want {
			t.Error(tag)
		}
	}
}
func TestWeatherPhases(t *testing.T) {
	for stamp, want := range map[string]string{"06:45": "night", "06:52": "morning", "12:00": "day", "16:59": "dusk", "17:00": "night"} {
		now, _ := time.Parse("15:04", stamp)
		if got := daylight(now, "2026-12-30T06:50", "2026-12-30T17:00", true); got != want {
			t.Error(stamp, got)
		}
	}
	for code, want := range map[int]string{0: "clear", 2: "partly", 3: "cloud", 45: "fog", 65: "rain", 75: "snow", 85: "snow", 95: "storm"} {
		if got := condition(code); got != want {
			t.Error(code, got)
		}
	}
}
func TestAquarium(t *testing.T) {
	g := &widget{fish: school()}
	count := 0
	for _, f := range g.fish {
		if f.species == "arowana" {
			count++
			if f.width < 180 {
				t.Fatal(f.width)
			}
		}
		if _, err := photos.ReadFile("assets/" + f.species + ".png"); err != nil {
			t.Fatal(err)
		}
	}
	if count != 1 {
		t.Fatal(count)
	}
	g.feed(360, 120)
	if len(g.food) != 5 {
		t.Fatal(len(g.food))
	}
	for i := range 320 {
		g.swim(float64(i)/40, .025)
		for _, f := range g.fish {
			if f.x < f.width*.5 || f.x > 672-f.width*.5 || math.IsNaN(f.y) || f.y > 250 || f.y < 39 {
				t.Fatal(f)
			}
		}
	}
	if len(g.food) != 0 {
		t.Fatal("food was not consumed")
	}
	for range 20 {
		g.feed(0, 0)
	}
	if len(g.food) != 35 {
		t.Fatal(len(g.food))
	}
}
func TestArowanaFeeding(t *testing.T) {
	g := &widget{fish: []fish{school()[8]}, food: []pellet{{510, 90, 12}}}
	for i := range 120 {
		g.swim(float64(i)/40, .025)
	}
	if len(g.food) != 0 {
		t.Error("arowana failed to reach food")
	}
}
