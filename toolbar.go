package main

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"time"

	e "github.com/hajimehoshi/ebiten/v2"
	txt "github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Layout and hit testing share the same logical coordinates.
type button struct {
	id         string
	x, y, w, h int
}

func (b button) contains(g *widget) bool { return g.inside(b.x, b.y, b.w, b.h) }
func (b button) fill(dst *e.Image, r float32, c int) {
	round(dst, float32(b.x), float32(b.y), float32(b.w), float32(b.h), r, c)
}

var toolbar = []button{
	{"clock", 207, 15, 158, 40}, {"weather", 371, 15, 158, 40}, {"tank", 535, 15, 158, 40},
	{"saver", 713, 15, 108, 40}, {"preview", 822, 15, 44, 40}, {"language", 876, 15, 114, 40},
	{"minimize", 1001, 15, 40, 40}, {"close", 1049, 15, 40, 40},
}
var powerButton = button{"power", 1008, 255, 65, 41}
var deviceButton = button{"device", 730, 251, 238, 54}
var displayKeys = []string{"main", "pad"}

func (g *widget) selectable() bool {
	n := len(g.choices())
	return n > 1 || n > 0 && g.devices["pad_id"] == nil
}
func (g *widget) canAdjust(k string) bool {
	_, ok := g.devices[k].(int)
	return ok && !g.busy && (k != "pad" || g.devices["power"] != false)
}
func brightnessButtons(i int) [3]button {
	y := 68 + 172*i + 101
	k := displayKeys[i]
	return [3]button{{k + "-", 731, y, 34, 34}, {k, 771, y, 260, 34}, {k + "+", 1037, y, 34, 34}}
}
func brightnessAt(x int) int { return max(1, min(100, 1+((x-781)*99+120)/240)) }
func languageButton(i int) button {
	if i == 0 {
		return button{"auto", 731, 117, 340, 32}
	}
	return button{codes[i], 731 + ((i-1)%2)*174, 155 + (i-1)/2*37, 166, 32}
}
func (g *widget) action() string {
	if g.menu == "saver" {
		return ""
	}
	for _, b := range toolbar {
		if b.contains(g) {
			return b.id
		}
	}
	if g.menu != "" {
		return ""
	}
	if g.inside(20, 12, 177, 46) {
		return "window"
	}
	if runtime.GOOS == "darwin" && g.inside(731, 82, 218, 49) {
		return "displays"
	}
	if g.busy {
		return ""
	}
	if _, ok := g.devices["power"].(bool); ok && powerButton.contains(g) {
		return "power"
	}
	if g.selectable() && deviceButton.contains(g) {
		return "device"
	}
	for i, k := range displayKeys {
		if !g.canAdjust(k) {
			continue
		}
		for _, b := range brightnessButtons(i) {
			if b.contains(g) {
				return b.id
			}
		}
	}
	return ""
}

func glyph(dst *e.Image, id string, x, y float64, c int) {
	stroke := func(a, b, d, f float64) {
		vector.StrokeLine(dst, float32(x+a), float32(y+b), float32(x+d), float32(y+f), 1.75, rgb(c), true)
	}
	circle := func(a, b, r float64) {
		vector.StrokeCircle(dst, float32(x+a), float32(y+b), float32(r), 1.65, rgb(c), true)
	}
	switch id {
	case "clock":
		circle(0, 0, 8)
		stroke(0, -5, 0, 0)
		stroke(0, 0, 4, 2)
	case "weather":
		circle(-3, -3, 4)
		for i := range 5 {
			a := float64(i)*math.Pi/4 + math.Pi
			stroke(-3+6*math.Cos(a), -3+6*math.Sin(a), -3+8*math.Cos(a), -3+8*math.Sin(a))
		}
		dot(dst, x+3, y+3, 6, c)
		dot(dst, x-2, y+5, 4, c)
		dot(dst, x+8, y+5, 4, c)
		line(dst, -2+x, y+6, x+8, y+6, 5, c)
	case "tank":
		for i := -6; i < 7; i++ {
			u := float64(i)
			v := 5 * math.Sin((u+6)*math.Pi/13)
			w := 5 * math.Sin((u+7)*math.Pi/13)
			stroke(u+2, v, u+3, w)
			stroke(u+2, -v, u+3, -w)
		}
		stroke(-4, 0, -9, -5)
		stroke(-4, 0, -9, 5)
		stroke(-9, -5, -9, 5)
		dot(dst, x+5, y-1, 1.15, c)
	case "language":
		circle(0, 0, 8)
		stroke(-8, 0, 8, 0)
		for _, s := range []float64{-1, 1} {
			stroke(0, -8, s*3, -4)
			stroke(s*3, -4, s*3, 4)
			stroke(s*3, 4, 0, 8)
		}
	case "preview":
		for j := range 12 {
			a := float64(j)
			stroke(a-4, -7+a*.6, a-4, 7-a*.6)
		}
	case "saver", "main", "pad":
		stroke(-9, -6, 9, -6)
		stroke(9, -6, 9, 5)
		stroke(9, 5, -9, 5)
		stroke(-9, 5, -9, -6)
		stroke(-5, 8, 5, 8)
		if id == "saver" {
			stroke(-5, 2, -2, -1)
			stroke(-2, -1, 1, 2)
			dot(dst, x+4, y-2, 1.3, c)
		}
	case "minimize", "-":
		stroke(-6, 0, 6, 0)
	case "+":
		stroke(-6, 0, 6, 0)
		stroke(0, -6, 0, 6)
	case "close":
		stroke(-5, -5, 5, 5)
		stroke(-5, 5, 5, -5)
	case "down":
		stroke(-4, -2, 0, 2)
		stroke(0, 2, 4, -2)
	}
}

func (g *widget) drawChrome(dst *e.Image) {
	round(dst, 0, 0, 1110, 419, 25, 0x414451)
	round(dst, 1, 1, 1108, 417, 24, 0x13151e)
	blit(dst, g.brand, 21, 17, 36, 36, 1)
	g.left(dst, g.t["app"], 65, 35, 17, 98, white)
	for i := range 6 {
		dot(dst, 176+float64(i%2)*6, 29+float64(i/2)*6, 1.3, 0x747889)
	}
	hover := g.action()
	round(dst, 713, 15, 153, 40, 12, 0x262b3a)
	line(dst, 821, 23, 821, 47, 1, 0x464959)
	for _, b := range toolbar {
		c := muted
		active := g.Page == b.id || g.menu == b.id
		if g.pressed == b.id && hover == b.id {
			b.fill(dst, 12, 0x514873)
			c = white
		} else if active {
			b.fill(dst, 12, 0xbfb5ff)
			c = 0x201c39
		} else if hover == b.id {
			bg := 0x34394b
			if b.id == "close" {
				bg = 0xb43d54
			}
			b.fill(dst, 12, bg)
			c = white
		} else if b.id == "language" {
			b.fill(dst, 12, 0x262b3a)
		} else if b.id == "preview" {
			c = purple
		}
		cx := float64(b.x + b.w/2)
		if b.id == "close" || b.id == "minimize" || b.id == "preview" {
			glyph(dst, b.id, cx, 35, c)
			continue
		}
		width, _ := txt.Measure(g.t[b.id], g.faceFor(g.t[b.id], 15), 0)
		glyph(dst, b.id, cx-min(width, float64(b.w-48))/2-5, 35, c)
		g.label(dst, g.t[b.id], cx+12, 35, 15, float64(b.w-48), c)
		if b.id == "saver" && g.Saver.Enabled {
			dot(dst, float64(b.x+b.w-8), 23, 3, 0x68dfbb)
		}
	}
	g.controls(dst)
}

func (g *widget) controls(dst *e.Image) {
	hover := g.action()
	for i, k := range displayKeys {
		y := float64(68 + 172*i)
		accent, bg := 0xbfb5ff, 0x393552
		if i == 1 {
			accent, bg = 0x72ddcc, 0x233f43
		}
		round(dst, 713, float32(y), 376, 159, 18, 0x222531)
		if hover == "device" && i == 1 {
			deviceButton.fill(dst, 10, 0x323745)
		}
		round(dst, 733, float32(y+17), 40, 40, 12, bg)
		glyph(dst, k, 753, y+36, accent)
		title := g.t[k]
		name, _ := g.devices[k+"_name"].(string)
		if name == "" {
			name = g.t["absent"]
			if g.devices == nil {
				name = g.t["detecting"]
			} else if i == 1 && g.selectable() {
				name = g.t["select"]
			}
		}
		for h, key := range map[string]string{"I²C 权限不足": "denied", "缺少 i2c-dev": "module", "无 DDC 接口": "noBus", "检查 DDC/CI": "checkDDC", "需安装 ddcutil": "installDDC"} {
			name = strings.ReplaceAll(name, h, g.t[key])
		}
		g.left(dst, title, 786, y+26, 16, 150, white)
		g.left(dst, name, 786, y+49, 13, 157, muted)
		if i == 1 && g.selectable() {
			glyph(dst, "down", 954, y+36, accent)
		}
		if i == 0 && runtime.GOOS == "darwin" {
			g.label(dst, g.t["displays"], 1012, y+36, 14, 114, purple)
		}
		n, ok := g.devices[k].(int)
		if g.drag == k {
			n = g.value
		}
		value := g.t["unavailable"]
		if ok {
			value = fmt.Sprint(n, "%")
		}
		if i == 1 {
			if power, exists := g.devices["power"].(bool); exists {
				track, at := 0x4c5061, 1029.
				if power {
					track, at = 0x238b7f, 1055
				} else {
					ok = false
					value = g.t["off"]
				}
				if g.pressed == "power" {
					track = 0x8870c9
				}
				if hover == "power" {
					powerButton.fill(dst, 13, 0x383e50)
				}
				round(dst, 1015, float32(y+22), 54, 28, 14, track)
				dot(dst, at, y+36, 11, white)
			}
		}
		line(dst, 733, y+70, 1069, y+70, 1, 0x353948)
		g.left(dst, g.t["brightness"], 733, y+87, 13, 175, muted)
		if !ok {
			accent = 0x85899b
		}
		g.right(dst, value, 1069, y+87, 15, 152, accent)
		buttons := brightnessButtons(i)
		cy := y + 118
		for _, j := range []int{0, 2} {
			b := buttons[j]
			shade, ink := 0x323644, white
			if !g.canAdjust(k) {
				shade, ink = 0x292c37, 0x686c7e
			} else if hover == b.id {
				shade, ink = bg, accent
			}
			b.fill(dst, 10, shade)
			glyph(dst, b.id[len(k):], float64(b.x+17), cy, ink)
		}
		round(dst, 781, float32(cy-3), 240, 6, 3, 0x414555)
		if ok {
			x := 781 + 240*float64(max(0, n-1))/99
			line(dst, 781, cy, x, cy, 6, accent)
			dot(dst, x, cy, 9, accent)
			dot(dst, x, cy, 6, white)
		}
	}
}

func (g *widget) languageMenu(dst *e.Image) {
	round(dst, 713, 68, 376, 331, 18, 0x252936)
	g.left(dst, g.t["language"], 733, 93, 17, 193, white)
	g.right(dst, "DeskMate  v"+version, 1069, 93, 13, 143, purple)
	for i, k := range codes {
		b := languageButton(i)
		bg, fg := 0x313543, white
		if g.Language == k {
			bg, fg = purple, 0x17181f
		} else if b.contains(g) {
			bg = 0x44495c
		}
		b.fill(dst, 9, bg)
		s := g.t["auto"]
		if i > 0 {
			s = g.dict[k]["native"]
		}
		g.label(dst, s, float64(b.x+b.w/2), float64(b.y+16), 14, float64(b.w-16), fg)
	}
	stamp := updated
	if d, err := time.Parse(time.RFC3339, updated); err == nil {
		stamp = d.Local().Format("2006-01-02 15:04")
	}
	g.label(dst, g.t["updated"]+"   "+stamp, 901, 366, 13, 333, muted)
}

func deviceRow(i int) button { return button{"deviceRow", 731, 120 + 42*i, 340, 36} }
func (g *widget) deviceMenu(dst *e.Image) {
	round(dst, 713, 68, 376, 331, 18, 0x252936)
	g.left(dst, g.t["select"], 733, 94, 17, 284, white)
	glyph(dst, "close", 1055, 94, muted)
	if n := len(g.choices()); n > 6 {
		round(dst, 1076, 120, 4, 246, 2, 0x44495c)
		round(dst, 1076, 120+float32(246*g.deviceOffset/n), 4, float32(246*6/n), 2, purple)
	}
	for i, d := range g.choices() {
		row := i - g.deviceOffset
		if row < 0 || row >= 6 {
			continue
		}
		b := deviceRow(row)
		c, fg := 0x333746, white
		if g.devices["pad_id"] == d.ID {
			c, fg = purple, 0x17181f
		} else if b.contains(g) {
			c = 0x474b60
		}
		b.fill(dst, 9, c)
		g.label(dst, d.Name, 901, float64(b.y+18), 14, 316, fg)
	}
}

func (g *widget) pointer() {
	action := g.action()
	cursor := e.CursorShapeDefault
	switch {
	case action == "window" || g.drag == "window":
		cursor = e.CursorShapeMove
	case action != "":
		cursor = e.CursorShapePointer
	case g.menu == "language":
		for i := range codes {
			if languageButton(i).contains(g) {
				cursor = e.CursorShapePointer
			}
		}
	case g.menu == "device":
		if g.deviceAt() >= 0 || g.inside(1035, 74, 40, 40) {
			cursor = e.CursorShapePointer
		}
	case g.menu == "saver":
		if g.inside(786, 28, 65, 41) || g.inside(260, 105, 588, 34) || g.inside(260, 173, 588, 34) || g.inside(260, 241, 588, 34) || g.inside(260, 286, 588, 38) || g.inside(260, 348, 588, 39) {
			cursor = e.CursorShapePointer
		}
	case g.Page == "tank" && g.inside(21, 68, 672, 331):
		cursor = e.CursorShapePointer
	case g.Page == "weather" && g.inside(44, 88, 215, 38):
		cursor = e.CursorShapeText
	case g.Page == "weather" && g.inside(264, 88, 145, 38):
		cursor = e.CursorShapePointer
	}
	e.SetCursorShape(cursor)
}

// Sliders and the window move immediately. A toolbar command can be
// cancelled by moving the pointer away before releasing the mouse.
func (g *widget) mouse(pressed, released bool) error {
	if pressed {
		g.pressed = g.action()
		switch g.pressed {
		case "", "window", "main", "pad":
			g.pressed = ""
			return g.click()
		}
	}
	if released && g.pressed != "" {
		id := g.pressed
		g.pressed = ""
		if id == g.action() {
			return g.click()
		}
	}
	return nil
}

func (g *widget) deviceAt() int {
	for i := range g.choices() {
		if row := i - g.deviceOffset; row >= 0 && row < 6 && deviceRow(row).contains(g) {
			return i
		}
	}
	return -1
}
func (g *widget) deviceScroll() {
	_, dy := e.Wheel()
	if dy == 0 {
		return
	}
	step := 1
	if dy > 0 {
		step = -1
	}
	g.deviceOffset = max(0, min(len(g.choices())-6, g.deviceOffset+step))
}
