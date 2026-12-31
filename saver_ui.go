package main

import (
	"fmt"

	"image/color"
	"math"
	"time"

	e "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (g *widget) saverClick() {
	hit := g.inside
	s := &g.Saver
	switch {
	case hit(786, 28, 65, 41):
		s.Enabled = !s.Enabled
	case hit(260, 105, 588, 34):
		s.Minutes = delays[(g.x-260)/98]
	case hit(260, 173, 588, 34):
		s.Scene = scenes[(g.x-260)/147]
	case hit(260, 241, 588, 34):
		s.Target = targets[(g.x-260)/196]
	case hit(260, 286, 588, 38):
		s.Drift = !s.Drift
	case hit(260, 348, 280, 39):
		g.launchSaver()
		return
	case hit(564, 348, 284, 39) || !hit(238, 14, 634, 390):
		g.menu = ""
		return
	default:
		return
	}
	g.saver.failureUntil = time.Time{}
	g.save()
}

func (g *widget) drawSaverSettings(ui canvas) {
	vector.FillRect(ui.dst, 0, 0, float32(ui.dst.Bounds().Dx()), float32(ui.dst.Bounds().Dy()), color.NRGBA{0, 0, 0, 153}, false)
	ui.round(238, 14, 634, 390, 22, 0x22232d)
	toggle := func(y float64, on bool) {
		c, x := 0x515362, 805.
		if on {
			c = 0x9074ef
			x = 831
		}
		ui.round(792, float32(y)-13, 52, 26, 13, c)
		ui.dot(x, y, 10, white)
	}
	ui.label(g.t["saver"], 481, 48, 21, 332, white)
	ui.label(g.t["automatic"], 725, 48, 14, 119, muted)
	toggle(48, g.Saver.Enabled)
	row := func(y int, title string, options []string, selected string) {
		ui.label(g.t[title], 554, float64(y-17), 14, 568, muted)
		w := 588 / len(options)
		for i, key := range options {
			x := 260 + i*w
			bg, fg := 0x323340, white
			if selected == key {
				bg, fg = purple, 0x1d1b32
			} else if g.inside(x, y, w, 34) {
				bg = 0x49495d
			}
			ui.round(float32(x+2), float32(y), float32(w-4), 34, 11, bg)
			text := g.t[key]
			if text == "" {
				text = key
			}
			ui.label(text, float64(x+w/2), float64(y+17), 15, float64(w-14), fg)
		}
	}
	var minutes []string
	for _, n := range delays {
		minutes = append(minutes, fmt.Sprint(n))
	}
	row(105, "delay", minutes, fmt.Sprint(g.Saver.Minutes))
	row(173, "scene", scenes, g.Saver.Scene)
	row(241, "screen", targets, g.Saver.Target)
	ui.label(g.t["drift"], 528, 304, 15, 497, white)
	toggle(304, g.Saver.Drift)
	hint := g.t["dismiss"]
	c := muted
	switch {
	case len(g.Saver.screens(len(e.AppendMonitors(nil)))) == 0:
		hint = g.t["absent"]
		c = 0xffb388
	case time.Now().Before(g.saver.failureUntil):
		hint = g.t["displayError"]
		c = 0xffb388
	case g.saver.unavailable:
		hint = g.t["noIdle"]
		c = 0xffb388
	}
	ui.label(hint, 555, 332, 13, 572, c)
	ui.round(260, 348, 280, 39, 13, 0x413858)
	ui.round(564, 348, 284, 39, 13, purple)
	ui.label(g.t["preview"], 400, 367, 16, 263, purple)
	ui.label(g.t["done"], 706, 367, 16, 267, 0x211c39)
}

func clockRect(w, h, elapsed float64, drift bool) (x, y, width, height float64) {
	width = min(850, w*.52, h*1.1)
	height = width * 331 / 672
	x = (w - width) / 2
	y = (h - height) / 2
	if drift {
		x += min(12, w*.008) * math.Sin(elapsed*.019)
		y += min(9, h*.009) * math.Sin(elapsed*.027)
	}
	return
}

func (g *widget) drawView(dst *e.Image) {
	if g.Page != "clock" {
		g.scene(dst)
		return
	}
	dst.Fill(color.Black)
	// Render the same two flip cards without the tabs or display controls.
	g.clock()
	scale := max(1, g.saver.scale)
	x, y, w, h := clockRect(float64(dst.Bounds().Dx())/scale, float64(dst.Bounds().Dy())/scale, time.Since(g.started).Seconds(), g.Saver.Drift)
	blit(dst, g.dial, x*scale, y*scale, w*scale, h*scale, 1)
}

func (g *widget) weatherCaption(dst *e.Image, c conditions, ok bool, kind, phase string, local time.Time) {
	w, h := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	scale := min(w/790, h/510, 2.4)
	x, y := w*.5, h*.65
	if !ok || g.failed {
		status := g.t["loading"]
		if g.failed {
			status = g.t["failed"]
		}
		g.label(dst, status, x, y, 25*scale, w*.86, white)
		return
	}
	lines := []struct {
		text         string
		offset, size float64
	}{
		{fmt.Sprintf("%s   ·   %s   ·   %s", g.weather["city"], local.Format("15:04"), g.t[phase]), -93, 23},
		{fmt.Sprintf("%.0f°C  %s", *c.Temperature, g.t[kind]), -26, 65},
		{fmt.Sprintf("%s %d%%    %s %.0f km/h", g.t["humidity"], c.Humidity, g.t["wind"], c.Wind), 40, 22},
		{"Open-Meteo", 79, 14},
	}
	for _, line := range lines {
		at := y + line.offset*scale
		g.label(dst, line.text, x+1, at+2, line.size*scale, w*.87, 0x142232)
		g.label(dst, line.text, x, at, line.size*scale, w*.87, white)
	}
}
