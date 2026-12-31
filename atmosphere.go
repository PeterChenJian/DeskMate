package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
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
	ui := g.canvas(dst)
	target := dst
	if !g.saver.child {
		target = g.panel
		target.Clear()
	}
	finish := func() {
		if g.saver.child {
			return
		}
		var opt e.DrawRectShaderOptions
		opt.Images[0] = target
		opt.GeoM.Translate(21*ui.scale, 68*ui.scale)
		dst.DrawRectShader(target.Bounds().Dx(), target.Bounds().Dy(), g.shader, &opt)
	}
	if g.Page == "tank" {
		g.aquarium(target, t)
		finish()
		if !g.saver.child {
			ui.round(32, 78, 115, 34, 14, 0x102e43)
			ui.label("+ "+g.t["feed"], 89, 95, 15, 104, white)
		}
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
	light := weatherLight(local, rise, set, c.Day == 1)
	if !ok {
		light = cycle(minuteOfDay(local), 360, 1080, 60)
	}
	w, h := float64(target.Bounds().Dx()), float64(target.Bounds().Dy())
	night := light.night
	exposure := nightExposure(local, light)
	brightness := (.88 + .12*light.elevation) * exposure
	active := map[string]bool{}
	for _, layer := range backgrounds(kind, local, light) {
		active["hd/"+layer.photo+".jpg"] = true
		img := g.skyPhoto(layer.photo + ".jpg")
		iw, ih := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
		scale := max(w/iw, h/ih) * (1.105 + .016*math.Sin(t*.24))
		var op e.DrawImageOptions
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate((w-iw*scale)/2+w*.041*math.Sin(t*.21), (h-ih*scale)/2+h*.032*math.Cos(t*.17))
		op.Filter = e.FilterLinear
		op.DisableMipmaps = true
		op.ColorScale.Scale(float32(brightness*(1-.38*night+.19*light.dusk+.12*light.dawn)), float32(brightness*(1-.22*night)), float32(brightness*(1-.04*night-.15*light.dusk)), 1)
		op.ColorScale.ScaleAlpha(float32(layer.alpha))
		target.DrawImage(img, &op)
	}
	// Do not retain 4K textures for past conditions during long sessions.
	for key := range g.skies {
		if !active[key] {
			if img := g.pictures[key]; img != nil {
				img.Deallocate()
				delete(g.pictures, key)
			}
			delete(g.skies, key)
		}
	}
	g.skyMotion(target, kind, t, w, h, c.Wind, light, exposure)
	finish()
	if g.saver.child {
		g.weatherCaption(dst, c, ok, kind, phase, local)
		return
	}
	ui.round(44, 88, 215, 38, 12, 0x23304b)
	ui.round(264, 88, 145, 38, 12, 0x23304b)
	city := g.input.TextForRendering()
	if g.input.IsFocused() {
		a, b := g.input.Selection()
		if a != b {
			ui.round(49, 92, 205, 30, 9, 0x584c88)
		} else if a <= len(city) {
			city = city[:a] + "|" + city[a:]
		}
	}
	ui.label(city, 151, 107, 16, 197, white)
	ui.label(g.t["search"], 336, 107, 16, 134, white)
	source := "Open-Meteo"
	if ok && !g.failed {
		ui.label(fmt.Sprintf("%.0f°C", *c.Temperature), 149, 222, 75, 204, white)
		ui.label(g.t[kind], 348, 224, 22, 187, white)
		ui.label(fmt.Sprintf("%s %d%%    %s %.0f km/h", g.t["humidity"], c.Humidity, g.t["wind"], c.Wind), 243, 335, 19, 390, white)
		source = fmt.Sprintf("%s  ·  %s %s  ·  %s  ·  Open-Meteo", g.weather["city"], g.t["local"], local.Format("15:04"), g.t[phase])
	}
	if g.loading {
		source = g.t["loading"]
	} else if g.failed {
		source = g.t["failed"]
	}
	ui.label(source, 243, 367, 14, 390, white)
}

// Two independently drifting banks of vapor also move in clear weather.
func (g *widget) skyMotion(dst *e.Image, kind string, t, w, h, wind float64, l illumination, exposure float64) {
	wind = min(45, max(0, wind))
	density := .68
	if kind == "clear" {
		density = .5
	} else if kind == "fog" {
		density = .9
	}
	for i := range 2 {
		d := float64(i)
		span := w * (1.15 - .3*d)
		x := math.Mod(t*(.024+.018*d+wind*.0009)+d*.43, 1) * span
		y := h * (-.17 + d*.24 + .045*math.Sin(.45*t+d))
		for off := x - span; off < w; off += span {
			img := g.pic("hd/vapor.png")
			var op e.DrawImageOptions
			op.GeoM.Scale(span/float64(img.Bounds().Dx()), h*(.62-.14*d)/float64(img.Bounds().Dy()))
			op.GeoM.Translate(off, y)
			op.Filter = e.FilterLinear
			op.DisableMipmaps = true
			op.ColorScale.Scale(float32(1-.54*l.night), float32(1-.43*l.night-.23*l.dusk), float32(1-.24*l.night-.47*l.dusk), 1)
			op.ColorScale.ScaleAlpha(float32(exposure * density * (1 - .29*d) * (.87 + .13*math.Sin(t*.61+d))))
			dst.DrawImage(img, &op)
		}
	}
	// Batched, deterministic particles. No precipitation calculations on dry days.
	snow := kind == "snow"
	wet := kind == "rain" || kind == "storm" || snow
	if wet || l.night > 0 && (kind == "clear" || kind == "partly") {
		count := 128
		if wet {
			count = 420
		}
		for i := range count {
			seed := float64(i)
			z := math.Mod(seed*.618034, 1)
			x := math.Mod(seed*.37231, 1)
			y := math.Mod(seed*.754877, 1)
			size := min(w, h) * (.0009 + .002*z)
			a := .18 + .48*z
			length, angle := size, 0.
			if wet {
				speed := .57 + .56*z
				if snow {
					speed *= .13
					x += .025 * math.Sin(seed+t*1.6)
				} else {
					length = h * (.013 + .033*z)
					size *= .47
					angle = math.Atan(.1 + wind*.012)
				}
				y = math.Mod(y+t*speed, 1.1) - .05
				x = math.Mod(x+2+t*speed*(.1+wind*.012)*h/w, 1)
			} else {
				y *= .39
				a *= l.night * (.55 + .45*math.Sin(t*(2+z*3)+seed))
			}
			var op e.DrawImageOptions
			op.GeoM.Scale(size/32, length/32)
			op.GeoM.Rotate(-angle)
			op.GeoM.Translate(x*w, y*h)
			op.ColorScale.ScaleAlpha(float32(a * math.Sqrt(exposure)))
			op.Filter = e.FilterLinear
			op.DisableMipmaps = true
			dst.DrawImage(mask(32, 32, 16, 0), &op)
		}
	}
	if l.night > 0 && (kind == "clear" || kind == "partly") {
		// A short, tapered meteor trail crosses a different part of the sky each pass.
		if age := math.Mod(t, 9); age < 1.6 {
			start := .34 + math.Mod(math.Floor(t/9)*.38197, .6)
			for i := range 36 {
				f := float64(i) / 36
				var op e.DrawImageOptions
				op.GeoM.Scale(w*.004/32, h*.0016/32)
				op.GeoM.Rotate(-.48)
				op.GeoM.Translate(w*(start-age*.17+f*.115), h*.03+(age*.17-f*.115)*w*.52)
				op.ColorScale.ScaleAlpha(float32(.87 * math.Sqrt(exposure) * l.night * math.Sin(age*math.Pi/1.6) * (1 - f)))
				op.Filter = e.FilterLinear
				dst.DrawImage(mask(32, 32, 16, 0), &op)
			}
		}
	}
	if kind == "storm" && math.Mod(t, 10) < .8 {
		blit(dst, mask(2, 2, 0, 0), 0, 0, w, h, .28*exposure*math.Sin(math.Mod(t, 10)*3.926))
	}
	// Preserve contrast behind the weather readout.
	if g.shade == nil {
		m := image.NewRGBA(image.Rect(0, 0, 128, 80))
		for y := range 80 {
			for x := range 128 {
				a := .62 * (1 - smooth(20, 117, float64(x)))
				if g.saver.child {
					a = .51 * (1 - smooth(0, 53, math.Hypot(float64(x-64), float64(y-52)*1.6)))
				}
				m.SetRGBA(x, y, color.RGBA{A: uint8(a * 255)})
			}
		}
		g.shade = e.NewImageFromImage(m)
	}
	blit(dst, g.shade, 0, 0, w, h, 1)
}

// Decode large JPEGs away from the render thread. Keep the small embedded copy visible until the upload is ready.
func (g *widget) skyPhoto(name string) *e.Image {
	if !g.saver.child && g.density < 2 {
		return g.pic(name)
	}
	if g.skies == nil {
		g.skies = make(map[string]chan *image.RGBA)
	}
	key := "hd/" + name
	if img := g.pictures[key]; img != nil {
		return img
	}
	ch, ok := g.skies[key]
	if !ok {
		ch = make(chan *image.RGBA, 1)
		g.skies[key] = ch
		go func() {
			f, err := photos.Open("assets/" + key)
			if err != nil {
				return
			}
			defer f.Close()
			src, _, err := image.Decode(f)
			if err != nil {
				return
			}
			rgba := image.NewRGBA(src.Bounds())
			draw.Draw(rgba, rgba.Bounds(), src, image.Point{}, draw.Src)
			ch <- rgba
		}()
	}
	select {
	case rgba := <-ch:
		img := e.NewImageFromImageWithOptions(rgba, &e.NewImageFromImageOptions{Unmanaged: true})
		g.pictures[key] = img
		return img
	default:
		return g.pic(name)
	}
}
