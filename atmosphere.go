package main

import (
	"fmt"
	"math"
	"time"

	e "github.com/hajimehoshi/ebiten/v2"
)

func condition(code int) string {
	switch {
	case code >= 95:
		return "storm"
	case code >= 71 && code <= 77 || code == 85 || code == 86:
		return "snow"
	case code >= 51:
		return "rain"
	case code >= 45:
		return "fog"
	case code == 3:
		return "cloud"
	case code == 2:
		return "partly"
	default:
		return "clear"
	}
}
func daylight(local time.Time, rise, set string, day bool) string {
	a, err := time.Parse("2006-01-02T15:04", rise)
	b, err2 := time.Parse("2006-01-02T15:04", set)
	minutes := func(d time.Time) int { return d.Hour()*60 + d.Minute() }
	if err == nil && err2 == nil && b.After(a) {
		n, start, end := minutes(local), minutes(a), minutes(b)
		switch {
		case n < start || n >= end:
			return "night"
		case n-start <= 60:
			return "morning"
		case end-n <= 60:
			return "dusk"
		}
		return "day"
	}
	if day {
		return "day"
	}
	return "night"
}
func (g *widget) scene(dst *e.Image) {
	t := g.lastTick.Sub(g.started).Seconds()
	opt := &e.DrawRectShaderOptions{}
	opt.Images[0] = g.panel
	opt.GeoM.Translate(21, 68)
	u := map[string]any{"Time": float32(t)}
	opt.Uniforms = u
	g.panel.Clear()
	if g.Page == "tank" {
		g.aquarium(t)
		u["Tank"] = float32(1)
		dst.DrawRectShader(672, 331, g.shader, opt)
		round(dst, 32, 78, 115, 34, 14, 0x102e43)
		g.label(dst, "+ "+g.t["feed"], 89, 95, 15, 104, white)
		return
	}
	c, ok := g.weather["current"].(conditions)
	local := g.lastTick
	if g.zone != nil {
		local = local.In(g.zone)
	}
	rise, _ := g.weather["sunrise"].(string)
	set, _ := g.weather["sunset"].(string)
	phase := daylight(local, rise, set, c.Day == 1)
	kind := "cloud"
	if ok {
		kind = condition(*c.Code)
	}
	photo := kind
	if kind == "clear" {
		photo = "day"
	}
	if phase == "night" {
		if kind == "clear" || kind == "partly" {
			photo = "night"
		} else {
			u["Night"] = float32(1)
		}
	} else if phase != "day" {
		if kind == "clear" || kind == "partly" {
			photo = "twilight"
		} else {
			u["Dusk"] = float32(1)
		}
	}
	blit(g.panel, g.pic(photo+".jpg"), -14+12*math.Sin(t*.1), -6, 702, 343, 1)
	wind := min(45, c.Wind)
	x := math.Mod(t*(7+wind*.5), 672)
	opacity := .35
	if kind == "fog" {
		opacity = .68
	} else if kind == "clear" {
		opacity = .13
	}
	for _, offset := range []float64{x, x - 672} {
		blit(g.panel, g.pic("mist.png"), offset, 0, 672, 181, opacity)
	}
	u["Wind"] = float32(wind)
	if kind == "rain" || kind == "storm" {
		u["Rain"] = float32(1)
	}
	if kind == "snow" {
		u["Snow"] = float32(1)
	}
	if kind == "storm" && math.Mod(t, 10) < .8 {
		u["Flash"] = float32(.48 * math.Sin(math.Mod(t, 10)*3.926))
	}
	dst.DrawRectShader(672, 331, g.shader, opt)
	round(dst, 44, 88, 215, 38, 12, 0x23304b)
	round(dst, 264, 88, 145, 38, 12, 0x23304b)
	city := g.input.TextForRendering()
	if g.input.IsFocused() {
		a, b := g.input.Selection()
		if a != b {
			round(dst, 49, 92, 205, 30, 9, 0x584c88)
		} else if a <= len(city) {
			city = city[:a] + "|" + city[a:]
		}
	}
	g.label(dst, city, 151, 107, 16, 197, white)
	g.label(dst, g.t["search"], 336, 107, 16, 134, white)
	source := "Open-Meteo"
	if ok && !g.failed {
		g.label(dst, fmt.Sprintf("%.0f°C", *c.Temperature), 149, 222, 75, 204, white)
		g.label(dst, g.t[kind], 348, 224, 22, 187, white)
		g.label(dst, fmt.Sprintf("%s %d%%    %s %.0f km/h", g.t["humidity"], c.Humidity, g.t["wind"], c.Wind), 243, 335, 19, 390, white)
		source = fmt.Sprintf("%s  ·  %s %s  ·  %s  ·  Open-Meteo", g.weather["city"], g.t["local"], local.Format("15:04"), g.t[phase])
	}
	if g.loading {
		source = g.t["loading"]
	} else if g.failed {
		source = g.t["failed"]
	}
	g.label(dst, source, 243, 367, 14, 390, white)
}
