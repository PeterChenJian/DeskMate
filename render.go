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
	"path/filepath"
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
	brand                   *e.Image
	grainMask               *e.Image
	outlines                map[string]contour
	fonts                   []*txt.GoTextFaceSource
	cjkLoaded               bool
	cjkIndex                int
	density                 int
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
	g.brand = e.NewImageFromImage(ic)
	g.shader, err = e.NewShader(shaderCode)
	if err != nil {
		return err
	}
	g.pictures = map[string]*e.Image{}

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

	return nil
}

var bundledCJK string

func cjkFace(locale string) int {
	switch locale {
	case "ja":
		return 0
	case "ko":
		return 1
	case "zh-TW":
		return 3
	default:
		return 2
	}
}

// Limit collection parsing to the desired face. Loading every CJK face at
// startup wastes hundreds of MB on devices with large system font collections.
func (g *renderer) loadCJK() {
	if g.cjkLoaded {
		return
	}
	g.cjkLoaded = true
	if bundledCJK != "" && g.addFont([]byte(bundledCJK), g.cjkIndex) {
		return
	}
	paths := []string{"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc", "/System/Library/Fonts/PingFang.ttc", "/System/Library/Fonts/AppleSDGothicNeo.ttc", "/System/Library/Fonts/ヒラギノ角ゴシック W3.ttc"}
	if runtime.GOOS == "windows" {
		paths = nil
		for _, f := range []string{"msyh.ttc", "msjh.ttc", "YuGothM.ttc", "malgun.ttf", "meiryo.ttc"} {
			paths = append(paths, filepath.Join(os.Getenv("WINDIR"), "Fonts", f))
		}
	}

	for _, path := range paths {
		if raw, err := os.ReadFile(path); err == nil {
			index := 0
			if strings.Contains(path, "Noto") {
				index = 2
			}
			g.addFont(raw, index)
		}
	}
}
func (g *renderer) addFont(raw []byte, index int) bool {
	if len(raw) >= 24 && string(raw[:4]) == "ttcf" {
		if index < 0 || index >= int(binary.BigEndian.Uint32(raw[8:])) || index >= (len(raw)-12)/4 {
			return false
		}
		binary.BigEndian.PutUint32(raw[8:], 1)
		copy(raw[12:16], raw[12+4*index:16+4*index])
	}
	if fs, err := txt.NewGoTextFaceSourcesFromCollection(bytes.NewReader(raw)); err == nil && len(fs) > 0 {
		g.fonts = append(g.fonts, fs[0])
		return true
	}
	return false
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
		g.outlines[id] = outline(img, id)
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
	g.textAt(dst, s, x, y, size, limit, c, txt.AlignCenter)
}
func (g *renderer) textAt(dst *e.Image, s string, x, y, size, limit float64, c int, align txt.Align) {
	face := g.faceFor(s, size)
	op := &txt.DrawOptions{}
	op.PrimaryAlign = align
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

// Fit a fixed pair of digit cells to the card. Use the same reference
// for every minute so the baseline and spacing stay put during flips.
func (g *renderer) clockDigits(n string, fg int) {
	face := g.faceFor(n, 356)
	width, _ := txt.Measure("00", face, 0)
	op := &txt.DrawOptions{}
	op.PrimaryAlign = txt.AlignCenter
	op.SecondaryAlign = txt.AlignCenter
	bounds := txt.AppendLazyGlyphs(nil, "0", face, &op.LayoutOptions)[0].ImageBounds
	y := 180 - float64(bounds.Min.Y+bounds.Max.Y)/2
	draw := func(dx, dy float64, ink int) {
		op.GeoM.Reset()
		op.GeoM.Scale(366/width, 1)
		op.GeoM.Translate(240+dx, y+dy)
		op.Filter = e.FilterLinear
		op.ColorScale.Reset()
		op.ColorScale.ScaleWithColor(rgb(ink))
		txt.Draw(g.card, n, face, op)
	}
	draw(3, 2, 0x922357)
	draw(-3, -1, 0x067586)
	draw(0, 0, fg)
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
			g.clockDigits(n, fg)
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
	k := float64(g.density)
	op.GeoM.Scale(.5*k, .5*k)
	op.GeoM.Translate(21*k, 68*k)
	op.GeoM.Concat(geo)
	op.Filter = e.FilterLinear
	screen.DrawImage(g.dial, &op)
}

func (g *widget) Draw(dst *e.Image) {
	if g.saver.child {
		g.drawView(dst)
		return
	}
	ui := g.canvas(dst)
	k := int(ui.scale)
	if g.chrome == nil || g.chrome.Bounds().Size() != dst.Bounds().Size() {
		if g.chrome != nil {
			g.chrome.Deallocate()
			g.panel.Deallocate()
		}
		g.chrome = e.NewImage(1110*k, 419*k)
		g.panel = e.NewImage(672*k, 331*k)
		g.cacheKey = ""
	}
	key := fmt.Sprint(g.Page, g.locale, g.drag, g.menu, g.pressed, g.action(), g.value, g.revision, g.busy, g.Saver.Enabled, g.memoryHover())
	if key != g.cacheKey {
		g.chrome.Clear()
		g.drawChrome(g.canvas(g.chrome))
		g.cacheKey = key
	}
	dst.DrawImage(g.chrome, nil)
	if g.Page == "clock" {
		ui.round(21, 68, 672, 331, 18, 0x000000)
		g.clock()
		if g.menu != "" {
			ui.blit(g.dial, 21, 68, 672, 331, 1)
		}
	} else {
		g.scene(dst)
	}
	if g.menu == "about" {
		g.drawAbout(ui)
	} else if g.menu == "saver" {
		g.drawSaverSettings(ui)
	} else if g.menu == "language" {
		g.languageMenu(ui)
	} else if g.menu == "device" {
		g.deviceMenu(ui)
	}
	if g.menu == "" && time.Now().Before(g.errorUntil) {
		ui.round(715, 204, 370, 36, 12, 0x503735)
		msg := g.t["displayError"]
		if g.brightnessFailure {
			msg = g.t["brightnessUnconfirmed"]
		}
		ui.label(msg, 900, 222, 14, 350, white)
	}
}

func (g *renderer) faceFor(s string, size float64) txt.Face {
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
	return face
}
