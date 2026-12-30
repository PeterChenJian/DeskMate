package main

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"runtime"
	"strings"
	"time"

	e "github.com/hajimehoshi/ebiten/v2"
	txt "github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"
)

//go:embed icon.png
var icon []byte

//go:embed scene.kage
var shaderCode []byte

type renderer struct {
	grainMask               *e.Image
	outlines                map[string]contour
	fonts                   []*txt.GoTextFaceSource
	cjkLoaded               bool
	chrome                  *e.Image
	cacheKey                string
	revision                int
	pictures                map[string]*e.Image
	panel, card             *e.Image
	shade, dial, floorShade *e.Image
	skies                   map[string]chan *image.RGBA
	shader                  *e.Shader
	wake                    chan time.Duration
	interval                time.Duration
}

const (
	white  = 0xf5f4fe
	purple = 0xc4b8ff
	muted  = 0xaaaab9
)

func (g *renderer) initGraphics() error {
	ic, _, err := image.Decode(bytes.NewReader(icon))
	if err != nil {
		return err
	}
	e.SetWindowIcon([]image.Image{ic})
	g.shader, err = e.NewShader(shaderCode)
	if err != nil {
		return err
	}
	g.pictures = map[string]*e.Image{}
	g.panel = e.NewImage(672, 331)

	font, err := txt.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		return err
	}
	if data, err := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"); err == nil {
		if f, err := txt.NewGoTextFaceSource(bytes.NewReader(data)); err == nil {
			font = f
		}
	}
	g.fonts = append(g.fonts, font)
	g.chrome = e.NewImage(1110, 419)
	return nil
}

// Limit collection parsing to the desired face. Loading every CJK face at
// startup wastes hundreds of MB on devices with large system font collections.
func (g *renderer) loadCJK() {
	if g.cjkLoaded {
		return
	}
	g.cjkLoaded = true
	for _, path := range []string{"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc", "/System/Library/Fonts/PingFang.ttc", "/System/Library/Fonts/AppleSDGothicNeo.ttc", "/System/Library/Fonts/ヒラギノ角ゴシック W3.ttc"} {
		if raw, err := os.ReadFile(path); err == nil {
			if len(raw) >= 24 && string(raw[:4]) == "ttcf" {
				index := 0
				if strings.Contains(path, "Noto") && binary.BigEndian.Uint32(raw[8:]) >= 3 {
					index = 2
				}
				binary.BigEndian.PutUint32(raw[8:], 1)
				copy(raw[12:16], raw[12+4*index:16+4*index])
			}
			if fs, err := txt.NewGoTextFaceSourcesFromCollection(bytes.NewReader(raw)); err == nil && len(fs) > 0 {
				g.fonts = append(g.fonts, fs[0])
			}
		}
	}
}
func (g *renderer) pic(name string) *e.Image {
	if i := g.pictures[name]; i != nil {
		return i
	}
	f, err := photos.Open("assets/" + name)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		panic(err)
	}
	id := strings.TrimSuffix(strings.TrimPrefix(name, "hd/"), ".png")
	switch id {
	case "arowana", "chromis", "butterfly", "gramma", "yellow", "tang", "clownfish":
		if g.outlines == nil {
			g.outlines = make(map[string]contour)
		}
		g.outlines[id] = outline(img)
	}
	g.pictures[name] = e.NewImageFromImage(img)
	return g.pictures[name]
}
func rgb(c int) color.NRGBA { return color.NRGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255} }

// Reuse soft-edged masks for recurring shapes instead of tessellating
// hundreds of individual outlines on each aquarium frame.
var masks = make(map[[4]int]*e.Image)

func mask(w, h, r, stroke int) *e.Image {
	key := [4]int{w, h, r, stroke}
	if img := masks[key]; img != nil {
		return img
	}
	m := image.NewAlpha(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			dx := max(0., float64(r-min(x, w-1-x))-.5)
			dy := max(0., float64(r-min(y, h-1-y))-.5)
			edge := float64(r) - math.Hypot(dx, dy)
			if stroke > 0 {
				edge = min(edge, float64(stroke)-edge)
			}
			m.SetAlpha(x, y, color.Alpha{A: uint8(255 * min(1., max(0., edge+.5)))})
		}
	}
	// Alpha images are white masks with premultiplied opacity.
	masks[key] = e.NewImageFromImage(m)
	return masks[key]
}
func round(dst *e.Image, x, y, w, h, r float32, c int) {
	var op e.DrawImageOptions
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(rgb(c))
	dst.DrawImage(mask(int(w), int(h), int(r), 0), &op)
}
func ball(dst *e.Image, x, y, r float64, c int, stroke int) {
	var op e.DrawImageOptions
	op.GeoM.Scale(r/16, r/16)
	op.GeoM.Translate(x-r, y-r)
	op.ColorScale.ScaleWithColor(rgb(c))
	op.Filter = e.FilterLinear
	if stroke > 0 {
		op.ColorScale.ScaleAlpha(.65)
	}
	dst.DrawImage(mask(32, 32, 16, stroke), &op)
}
func dot(dst *e.Image, x, y, r float64, c int) { ball(dst, x, y, r, c, 0) }
func line(dst *e.Image, x, y, u, v, w float64, c int) {
	vector.StrokeLine(dst, float32(x), float32(y), float32(u), float32(v), float32(w), rgb(c), false)
}
func (g *renderer) label(dst *e.Image, s string, x, y, size, limit float64, c int) {
	if s == "" {
		return
	}
	face := txt.Face(&txt.GoTextFace{Source: g.fonts[0], Size: size})
	if strings.IndexFunc(s, func(r rune) bool { return r > 0x2fff }) >= 0 {
		g.loadCJK()
		faces := []txt.Face{face}
		for _, f := range g.fonts[1:] {
			faces = append(faces, &txt.GoTextFace{Source: f, Size: size})
		}
		if f, err := txt.NewMultiFace(faces...); err == nil {
			face = f
		}
	}
	op := &txt.DrawOptions{}
	op.PrimaryAlign = txt.AlignCenter
	op.SecondaryAlign = txt.AlignCenter
	if width, _ := txt.Measure(s, face, 0); width > limit {
		op.GeoM.Scale(limit/width, limit/width)
	}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(rgb(c))
	txt.Draw(dst, s, face, op)
}
func blit(dst, img *e.Image, x, y, w, h, alpha float64) {
	var o e.DrawImageOptions
	o.GeoM.Scale(w/float64(img.Bounds().Dx()), h/float64(img.Bounds().Dy()))
	o.GeoM.Translate(x, y)
	o.Filter = e.FilterLinear
	o.ColorScale.ScaleAlpha(float32(alpha))
	dst.DrawImage(img, &o)
}

// Render both halves at double density so the split and hinge highlights
// stay aligned even when the desktop uses fractional scaling.
func (g *widget) clock() {
	if g.dial == nil {
		g.dial = e.NewImage(1344, 662)
		g.card = e.NewImage(480, 360)
	}
	dst := g.dial
	dst.Clear()
	p := min(1, time.Since(g.flip).Seconds()/.43)
	for i, x := range []float64{148, 716} {
		s := g.digits[i*2 : i*2+2]
		old := s
		if len(g.prev) == 4 {
			old = g.prev[i*2 : i*2+2]
		}
		half := func(n string, top bool, scale float64) {
			if scale < .001 {
				return
			}
			y := 0
			bg, fg, rim := 0x151625, 0xedfdff, 0x486878
			if !top {
				y = 180
				bg, fg, rim = 0x10111b, 0xc3ebee, 0x4c335d
			}
			g.card.Clear()
			round(g.card, 0, 0, 480, 360, 34, rim)
			round(g.card, 2, 2, 476, 356, 32, bg)
			accent := 0x53f7eb
			if i == 1 {
				accent = 0xff4c98
				if !top {
					fg = 0xffcedf
				}
			}
			for j := range 6 {
				left := float64(32 + 12*j)
				line(g.card, left, 20, left+6, 12, 4, accent)
				line(g.card, 480-left, 340, 474-left, 348, 4, accent)
			}
			line(g.card, 120, 16, 443, 16, 2, 0x313446)
			line(g.card, 37, 344, 360, 344, 2, 0x313446)
			g.label(g.card, n, 244, 178, 308, 432, 0x922357)
			g.label(g.card, n, 236, 174, 308, 432, 0x067586)
			g.label(g.card, n, 240, 175, 308, 432, fg)
			img := g.card.SubImage(image.Rect(0, y, 480, y+180)).(*e.Image)
			var op e.DrawImageOptions
			flare := .048 * math.Sin(scale*math.Pi)
			op.GeoM.Scale(1+flare, scale)
			op.GeoM.Translate(-240*flare, 0)
			op.GeoM.Translate(x, 304+float64(y-180)*scale)
			b := float32(.38 + .62*scale)
			op.ColorScale.Scale(b, b, b, 1)
			op.Filter = e.FilterLinear
			dst.DrawImage(img, &op)
		}
		half(s, true, 1)
		if p < 1 && old != s {
			half(old, false, 1)
			if p < .5 {
				half(old, true, math.Cos(math.Pi*p))
			} else {
				half(s, false, -math.Cos(math.Pi*p))
			}
		} else {
			half(s, false, 1)
		}
		line(dst, x, 304, x+480, 304, 4, 0x060607)
		for _, dx := range []float32{8, 462} {
			left := float32(x) + dx
			round(dst, left, 287, 10, 34, 4, 0x09090a)
			round(dst, left+2, 290, 6, 28, 2, 0x505054)
			round(dst, left+2, 293, 6, 5, 1, 0x828388)
		}
	}
	for _, y := range []float64{266, 342} {
		dot(dst, 672, y, 9, 0x66ecf9)
	}
	now := g.lastTick
	days := strings.Fields(g.t["weekdays"])
	g.label(dst, now.Format("2006-01-02")+"    "+days[(now.Weekday()+6)%7], 368, 549, 33, 440, 0xbcbcc3)
	g.label(dst, now.Format("05")+" "+g.t["seconds"], 1116, 549, 33, 160, 0xff70ac)
}

func (g *widget) DrawFinalScreen(screen e.FinalScreen, offscreen *e.Image, geo e.GeoM) {
	e.DefaultDrawFinalScreen(screen, offscreen, geo)
	if g.saver.child || g.Page != "clock" || g.menu != "" || g.dial == nil {
		return
	}
	var op e.DrawImageOptions
	op.GeoM.Scale(.5, .5)
	op.GeoM.Translate(21, 68)
	op.GeoM.Concat(geo)
	op.Filter = e.FilterLinear
	screen.DrawImage(g.dial, &op)
}

func sun(dst *e.Image, x, y, r float64) {
	ball(dst, x, y, r, white, 5)
	for i := range 8 {
		a := float64(i) * math.Pi / 4
		u, v := math.Cos(a), math.Sin(a)
		line(dst, x+u*(r+2), y+v*(r+2), x+u*(r+5), y+v*(r+5), 1.4, muted)
	}
}
func (g *widget) controls(dst *e.Image) {
	for i, k := range []string{"main", "pad"} {
		y := float64(68 + 172*i)
		round(dst, 713, float32(y), 376, 159, 18, 0x252630)
		bg, fg := 0x413958, purple
		if i == 1 {
			bg, fg = 0x503735, 0xffad88
		}
		round(dst, 733, float32(y)+21, 40, 40, 12, bg)
		round(dst, 742, float32(y)+33, 22, 15, 3, fg)
		round(dst, 744, float32(y)+35, 18, 11, 2, bg)
		line(dst, 747, y+51, 759, y+51, 2, fg)
		title := g.t[k]
		if i == 1 && (len(g.choices()) > 1 || (len(g.choices()) > 0 && g.devices["pad_id"] == nil)) {
			line(dst, 912, y+31, 916, y+35, 1.8, purple)
			line(dst, 916, y+35, 920, y+31, 1.8, purple)
		}
		g.label(dst, title, 847, y+33, 17, 134, white)
		name, _ := g.devices[k+"_name"].(string)
		if name == "" {
			name = g.t["absent"]
			if g.devices == nil {
				name = g.t["detecting"]
			} else if i == 1 && (len(g.choices()) > 1 || (len(g.choices()) > 0 && g.devices["pad_id"] == nil)) {
				name = g.t["select"]
			}
		}
		for h, key := range map[string]string{"I²C 权限不足": "denied", "缺少 i2c-dev": "module", "无 DDC 接口": "noBus", "检查 DDC/CI": "checkDDC", "需安装 ddcutil": "installDDC"} {
			name = strings.ReplaceAll(name, h, g.t[key])
		}
		g.label(dst, name, 847, y+56, 13, 137, muted)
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
				track := 0x515362
				at := 1036.
				if power {
					track = 0x9176fa
					at += 27
				} else {
					ok = false
					value = g.t["off"]
				}
				round(dst, 1022, float32(y)+27, 55, 28, 14, track)
				dot(dst, at, y+41, 11, white)
			}
		}
		g.label(dst, value, 969, y+41, 18, 94, purple)
		y += 118
		sun(dst, 740, y, 4)
		sun(dst, 1062, y, 7)
		round(dst, 774, float32(y)-4, 260, 8, 4, 0x494958)
		x := 774.
		c := 0x656675
		if ok {
			x += 260 * float64(max(0, n-1)) / 99
			c = 0xa897ff
			line(dst, 774, y, x, y, 8, c)
		}
		dot(dst, x, y, 11, c)
		dot(dst, x, y, 8, white)
	}
}
func (g *widget) drawChrome(dst *e.Image) {
	round(dst, 0, 0, 1110, 419, 25, 0x3e3d49)
	round(dst, 1, 1, 1108, 417, 24, 0x17181f)
	round(dst, 21, 16, 672, 40, 20, 0x252630)
	for i, page := range []string{"clock", "weather", "tank"} {
		x := 24 + i*224
		c := muted
		if page == g.Page {
			round(dst, float32(x), 19, 218, 34, 17, purple)
			c = 0x201c39
		} else if g.inside(x, 19, 218, 34) {
			round(dst, float32(x), 19, 218, 34, 17, 0x373743)
		}
		g.label(dst, g.t[page], float64(x+109), 36, 15, 205, c)
	}
	for i := range 6 {
		dot(dst, 719+float64(i%2)*6, 30+float64(i/2)*6, 1.4, muted)
	}
	if runtime.GOOS == "darwin" {
		g.label(dst, g.t["app"], 757, 36, 14, 55, white)
		g.label(dst, g.t["displays"], 820, 36, 13, 59, purple)
	} else {
		g.label(dst, g.t["app"], 784, 36, 16, 103, white)
	}
	round(dst, 852, 19, 74, 34, 14, 0x423858)
	g.label(dst, g.t["saver"], 889, 36, 14, 65, purple)
	round(dst, 930, 19, 121, 34, 14, 0x333440)
	g.label(dst, "v"+version, 990, 36, 14, 108, white)
	dot(dst, 1076, 36, 16, 0x333440)
	line(dst, 1072, 32, 1080, 40, 1.6, white)
	line(dst, 1080, 32, 1072, 40, 1.6, white)
	g.controls(dst)
}
func (g *widget) Draw(dst *e.Image) {
	if g.saver.child {
		g.drawView(dst)
		return
	}
	hover := -1
	if g.inside(21, 16, 672, 40) {
		hover = (g.x - 21) / 224
	}
	key := fmt.Sprint(g.Page, g.locale, g.drag, hover, g.value, g.revision)
	if key != g.cacheKey {
		g.chrome.Clear()
		g.drawChrome(g.chrome)
		g.cacheKey = key
	}
	dst.DrawImage(g.chrome, nil)
	if g.Page == "clock" {
		round(dst, 21, 68, 672, 331, 18, 0x000000)
		g.clock()
		if g.menu != "" {
			blit(dst, g.dial, 21, 68, 672, 331, 1)
		}
	} else {
		g.scene(dst)
	}
	if g.menu == "saver" {
		g.drawSaverSettings(dst)
	} else if g.menu == "language" {
		round(dst, 786, 54, 300, 345, 15, 0x373847)
		g.label(dst, g.t["updated"]+"  "+strings.ReplaceAll(updated, "T", " "), 936, 69, 12, 285, muted)
		g.label(dst, g.t["language"], 936, 93, 15, 276, white)
		for i, k := range codes {
			s := g.t["auto"]
			if i > 0 {
				s = g.dict[k]["native"]
			}
			y := 106 + i*26
			c := white
			if g.Language == k {
				round(dst, 792, float32(y), 288, 26, 10, purple)
				c = 0x17181f
			} else if g.inside(792, y, 288, 26) {
				round(dst, 792, float32(y), 288, 26, 10, 0x555669)
			}
			g.label(dst, s, 936, float64(y+13), 14, 275, c)
		}
	} else if g.menu == "device" {
		for i, d := range g.choices() {
			y := 151 + i*28
			round(dst, 729, float32(y), 350, 28, 7, 0x454553)
			g.label(dst, d.Name, 904, float64(y+14), 15, 330, white)
		}
	}
	if time.Now().Before(g.errorUntil) {
		round(dst, 715, 362, 370, 36, 12, 0x503735)
		g.label(dst, g.t["displayError"], 900, 380, 14, 350, white)
	}
}
