package main

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (g *widget) memoryHover() bool {
	top := 274
	if !g.hasPad() {
		top = 225
	}
	return g.inside(963, top, 112, 399-top)
}

func (g *widget) gauges(ui canvas) {
	top, cy, r := 274., 327., 46.
	if !g.hasPad() {
		top, cy, r = 225, 301, 55
	}
	ui.round(713, float32(top), 376, float32(399-top), 18, 0x222531)
	m := g.stats
	for i, v := range []int{m.gpu, m.cpu, m.memoryPercent()} {
		x := 783. + float64(i)*118
		label := []string{"GPU", "CPU", g.t["memory"]}[i]
		accent := []int{0x64e2d3, 0xbaabff, 0xffbd70}[i]
		text := "—"
		if i == 2 {
			if v >= 0 {
				text = fmt.Sprintf("%d%%", v)
			}
			if m.total > 0 && g.memoryHover() {
				label = fmt.Sprintf("%.1f / %.1f GiB", float64(m.used)/(1<<30), float64(m.total)/(1<<30))
			}
		} else if v > 0 {
			text = fmt.Sprintf("%d°C", v)
		}
		ui.gauge(x, cy, r, v, text, accent)
		ui.label(label, x, cy+r+11, 13, 111, white)
	}
}

// A 240-degree sweep leaves the bottom of the dial clear for the readout.
func (u canvas) gauge(x, y, r float64, value int, text string, accent int) {
	const start = 5 * math.Pi / 6
	const sweep = 4 * math.Pi / 3
	k := float32(u.scale)
	cx, cy := float32(x)*k, float32(y)*k
	vector.FillCircle(u.dst, cx, cy, float32(r)*k, rgb(0x141722), true)
	vector.StrokeCircle(u.dst, cx, cy, float32(r)*k, k, rgb(0x43485d), true)
	arc := func(end float64, c int) {
		var path vector.Path
		path.Arc(cx, cy, float32(r-6)*k, start, float32(end), vector.Clockwise)
		var opts vector.DrawPathOptions
		opts.AntiAlias = true
		opts.ColorScale.ScaleWithColor(rgb(c))
		vector.StrokePath(u.dst, &path, &vector.StrokeOptions{Width: 4 * k, LineJoin: vector.LineJoinRound}, &opts)
	}
	arc(start+sweep, 0x353a4e)
	fraction := min(1., max(0., float64(value)/100))
	angle := start + sweep*fraction
	if value >= 90 {
		accent = 0xff7183
	}
	if fraction > 0 {
		arc(angle, accent)
	}
	radial := func(a, inner, outer, width float64, c int) {
		dx, dy := float32(math.Cos(a))*k, float32(math.Sin(a))*k
		vector.StrokeLine(u.dst, cx+dx*float32(inner), cy+dy*float32(inner), cx+dx*float32(outer), cy+dy*float32(outer), float32(width)*k, rgb(c), true)
	}
	for i := 0; i <= 30; i++ {
		length, width := 3., 1.
		if i%5 == 0 {
			length, width = 6, 1.7
		}
		a := start + sweep*float64(i)/30
		color := 0x666d85
		if a <= angle && value > 0 {
			color = accent
		}
		radial(a, r-11-length, r-11, width, color)
	}
	if text != "—" {
		radial(angle, -4, r-13, 2.4, accent)
		u.dot(x, y, 5, accent)
		u.dot(x, y, 2, white)
	} else {
		accent = muted
	}
	u.label(text, x, y+r*.48, r*.36, r*1.35, accent)
}
