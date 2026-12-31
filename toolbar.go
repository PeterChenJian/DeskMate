package main

import (
	"fmt"
	"math"
	"runtime"
	"strings"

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
func (b button) fill(ui canvas, r float32, c int) {
	ui.round(float32(b.x), float32(b.y), float32(b.w), float32(b.h), r, c)
}

var toolbar = []button{
	{"clock", 207, 15, 158, 40}, {"weather", 371, 15, 158, 40}, {"tank", 535, 15, 158, 40},
	{"saver", 713, 15, 136, 40}, {"preview", 850, 15, 46, 40}, {"language", 906, 15, 183, 40},
}
var powerButton = button{"power", 1008, 176, 65, 41}
var deviceButton = button{"device", 726, 175, 202, 44}
var displayKeys = []string{"main", "pad"}

func (g *widget) hasPad() bool {
	id, _ := g.devices["pad_id"].(string)
	return id != "" || len(g.choices()) > 0
}
func (g *widget) selectable() bool {
	n := len(g.choices())
	return n > 1 || n > 0 && g.devices["pad_id"] == nil
}
func (g *widget) canAdjust(k string) bool {
	_, ok := g.devices[k].(int)
	return ok && (g.steps.key == "" || g.steps.key == k) && !g.busy && (k != "pad" || g.devices["power"] != false)
}
func (g *widget) canStep(k string) bool {
	return g.canAdjust(k) || (previewPanel != nil && g.busy && g.brightnessKey == k)
}
func (g *widget) brightnessButtons(i int) [3]button {
	y := 68 + 103*i + 51
	if i == 0 && !g.hasPad() {
		y = 68 + 92
	}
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
	if g.menu == "about" {
		return ""
	}
	if g.menu == "language" && aboutButton.contains(g) {
		return "about"
	}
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
	if g.inside(18, 12, 164, 46) {
		return "about"
	}
	if runtime.GOOS == "darwin" && g.inside(731, 76, 195, 40) {
		return "displays"
	}
	if g.busy {
		for i, k := range displayKeys {
			if g.canStep(k) {
				for _, b := range g.brightnessButtons(i) {
					if b.id != k && b.contains(g) {
						return b.id
					}
				}
			}
		}
		return ""
	}
	if _, ok := g.devices["power"].(bool); ok && g.steps.key == "" && g.hasPad() && powerButton.contains(g) {
		return "power"
	}
	if g.steps.key == "" && g.selectable() && deviceButton.contains(g) {
		return "device"
	}
	for i, k := range displayKeys {
		if (i == 1 && !g.hasPad()) || !g.canAdjust(k) {
			continue
		}
		for _, b := range g.brightnessButtons(i) {
			if b.contains(g) {
				return b.id
			}
		}
	}
	return ""
}

func glyph(ui canvas, id string, x, y float64, c int) {
	stroke := func(a, b, d, f float64) {
		k := float32(ui.scale)
		vector.StrokeLine(ui.dst, float32(x+a)*k, float32(y+b)*k, float32(x+d)*k, float32(y+f)*k, 1.75*k, rgb(c), true)
	}
	circle := func(a, b, r float64) {
		k := float32(ui.scale)
		vector.StrokeCircle(ui.dst, float32(x+a)*k, float32(y+b)*k, float32(r)*k, 1.65*k, rgb(c), true)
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
		ui.dot(x+3, y+3, 6, c)
		ui.dot(x-2, y+5, 4, c)
		ui.dot(x+8, y+5, 4, c)
		ui.line(-2+x, y+6, x+8, y+6, 5, c)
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
		ui.dot(x+5, y-1, 1.15, c)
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
			ui.dot(x+4, y-2, 1.3, c)
		}
	case "-":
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

func (g *widget) drawChrome(ui canvas) {
	ui.dst.Fill(rgb(0x13151e))
	ui.blit(g.brand, 21, 17, 36, 36, 1)
	ui.left(g.t["app"], 65, 35, 17, 98, white)
	hover := g.action()
	ui.round(713, 15, 183, 40, 12, 0x262b3a)
	ui.line(849, 23, 849, 47, 1, 0x464959)
	for _, b := range toolbar {
		c := muted
		active := g.Page == b.id || g.menu == b.id
		if g.pressed == b.id && hover == b.id {
			b.fill(ui, 12, 0x514873)
			c = white
		} else if active {
			b.fill(ui, 12, 0xbfb5ff)
			c = 0x201c39
		} else if hover == b.id {
			b.fill(ui, 12, 0x34394b)
			c = white
		} else if b.id == "language" {
			b.fill(ui, 12, 0x262b3a)
		} else if b.id == "preview" {
			c = purple
		}
		cx := float64(b.x + b.w/2)
		if b.id == "preview" {
			glyph(ui, b.id, cx, 35, c)
			continue
		}
		width, _ := txt.Measure(g.t[b.id], g.faceFor(g.t[b.id], 15), 0)
		glyph(ui, b.id, cx-min(width, float64(b.w-48))/2-5, 35, c)
		ui.label(g.t[b.id], cx+12, 35, 15, float64(b.w-48), c)
		if b.id == "saver" && g.Saver.Enabled {
			ui.dot(float64(b.x+b.w-8), 23, 3, 0x68dfbb)
		}
	}
	g.controls(ui)
}

func (g *widget) controls(ui canvas) {
	hover := g.action()
	for i, k := range displayKeys {
		if i == 1 && !g.hasPad() {
			break
		}
		y := float64(68 + 103*i)
		height, header := float32(95), y+26
		if !g.hasPad() {
			height, header = 147, y+35
		}
		accent, bg := 0xbfb5ff, 0x393552
		if i == 1 {
			accent, bg = 0x72ddcc, 0x233f43
		}
		ui.round(713, float32(y), 376, height, 18, 0x222531)
		if hover == "device" && i == 1 {
			deviceButton.fill(ui, 10, 0x323745)
		}
		ui.round(731, float32(header-16), 32, 32, 10, bg)
		glyph(ui, k, 747, header, accent)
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
		ui.left(title, 774, header-8, 14, 140, white)
		ui.left(name, 774, header+10, 12, 133, muted)
		if i == 1 && g.selectable() {
			glyph(ui, "down", 918, header, accent)
		}
		if i == 0 && runtime.GOOS == "darwin" {
			ui.label(g.t["displays"], 960, header, 12, 90, purple)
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
					powerButton.fill(ui, 13, 0x383e50)
				}
				ui.round(1015, float32(header-14), 54, 28, 14, track)
				ui.dot(at, header, 11, white)
			}
		}
		if !ok {
			accent = 0x999eaf
		}
		if !g.hasPad() {
			ui.line(733, y+63, 1069, y+63, 1, 0x353948)
			ui.left(g.t["brightness"], 733, y+81, 13, 175, muted)
			ui.right(value, 1069, y+81, 16, 148, accent)
		} else {
			right := 1069.
			if i == 1 && g.devices["power"] != nil {
				right = 1000
			}
			ui.right(value, right, header, 16, 65, accent)
		}
		buttons := g.brightnessButtons(i)
		cy := float64(buttons[0].y + 17)
		for _, j := range []int{0, 2} {
			b := buttons[j]
			shade, ink := 0x323644, white
			if !g.canStep(k) {
				shade, ink = 0x292c37, 0x686c7e
			} else if hover == b.id {
				shade, ink = bg, accent
			}
			b.fill(ui, 10, shade)
			glyph(ui, b.id[len(k):], float64(b.x+17), cy, ink)
		}
		ui.round(781, float32(cy-3), 240, 6, 3, 0x414555)
		if ok {
			x := 781 + 240*float64(max(0, n-1))/99
			ui.line(781, cy, x, cy, 6, accent)
			ui.dot(x, cy, 9, accent)
			ui.dot(x, cy, 6, white)
		}
	}
	g.gauges(ui)
}

func (g *widget) languageMenu(ui canvas) {
	ui.round(713, 68, 376, 331, 18, 0x252936)
	ui.left(g.t["language"], 733, 93, 17, 193, white)
	ui.right("DeskMate  v"+version, 1069, 93, 13, 143, purple)
	for i, k := range codes {
		b := languageButton(i)
		bg, fg := 0x313543, white
		if g.Language == k {
			bg, fg = purple, 0x17181f
		} else if b.contains(g) {
			bg = 0x44495c
		}
		b.fill(ui, 9, bg)
		s := g.t["auto"]
		if i > 0 {
			s = g.dict[k]["native"]
		}
		ui.label(s, float64(b.x+b.w/2), float64(b.y+16), 14, float64(b.w-16), fg)
	}
	bg := 0x39374f
	if aboutButton.contains(g) {
		bg = 0x514873
	}
	aboutButton.fill(ui, 10, bg)
	ui.label(g.t["about"], 901, 366, 15, 314, purple)
}

func deviceRow(i int) button { return button{"deviceRow", 731, 120 + 42*i, 340, 36} }
func (g *widget) deviceMenu(ui canvas) {
	ui.round(713, 68, 376, 331, 18, 0x252936)
	ui.left(g.t["select"], 733, 94, 17, 284, white)
	glyph(ui, "close", 1055, 94, muted)
	if n := len(g.choices()); n > 6 {
		ui.round(1076, 120, 4, 246, 2, 0x44495c)
		ui.round(1076, 120+float32(246*g.deviceOffset/n), 4, float32(246*6/n), 2, purple)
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
		b.fill(ui, 9, c)
		ui.label(d.Name, 901, float64(b.y+18), 14, 316, fg)
	}
}

func (g *widget) pointer() {
	action := g.action()
	cursor := e.CursorShapeDefault
	switch {
	case action != "":
		cursor = e.CursorShapePointer
	case g.menu == "about":
		if aboutClose.contains(g) {
			cursor = e.CursorShapePointer
		}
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

// Sliders move immediately. A toolbar command can be
// cancelled by moving the pointer away before releasing the mouse.
func (g *widget) mouse(pressed, released bool) error {
	if pressed {
		g.pressed = g.action()
		if previewPanel != nil {
			switch g.pressed {
			case "main+", "main-", "pad+", "pad-":
				g.pressed = ""
				return g.click()
			}
		}
		switch g.pressed {
		case "", "main", "pad":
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
