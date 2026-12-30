package main

import (
	"image"
	"math"
	"math/rand/v2"

	e "github.com/hajimehoshi/ebiten/v2"
)

type fish struct {
	species                                  string
	x, y, width, speed, depth, vx, vy, phase float64
}
type pellet struct{ x, y, speed float64 }

func school() []fish {
	var school []fish
	for i, name := range []string{"chromis", "chromis", "gramma", "clownfish", "yellow", "tang", "butterfly", "clownfish"} {
		depth := []float64{95, 116, 218, 147, 153, 183, 199, 98}[i]
		vx := []float64{58, 56, 50, 41, -33, -42, 30, -46}[i]
		school = append(school, fish{name, []float64{160, 219, 402, 92, 347, 542, 221, 475}[i], depth, []float64{49, 43, 61, 70, 71, 90, 74, 63}[i], math.Abs(vx), depth, vx, 0, float64(i * 2)})
	}
	return append(school, fish{species: "arowana", x: 346, y: 70, depth: 70, width: 184, speed: 39, vx: 39})
}
func (g *widget) feed(x, y float64) {
	for range 5 {
		g.food = append(g.food, pellet{max(34, min(638, x+rand.Float64()*52-26)), max(18, min(252, y+rand.Float64()*26-20)), 12 + rand.Float64()*12})
	}
	if len(g.food) > 35 {
		g.food = g.food[len(g.food)-35:]
	}
}
func (g *widget) swim(t, dt float64) {
	remaining := g.food[:0]
	for _, p := range g.food {
		p.y += p.speed * dt
		if p.y < 270 {
			remaining = append(remaining, p)
		}
	}
	g.food = remaining
	for i := range g.fish {
		f := &g.fish[i]
		vx := math.Copysign(f.speed, f.vx)
		vy := f.depth + 22*math.Sin(t*.74+float64(i)) - f.y
		margin := max(47., f.width*.54)
		if f.x < margin+18 {
			vx = 68
		} else if f.x > 672-margin-18 {
			vx = -68
		}
		if len(g.food) > 0 {
			best, distance := 0, math.Inf(1)
			for j, p := range g.food {
				if d := math.Hypot(p.x-f.x, p.y-f.y); d < distance {
					distance = d
					best = j
				}
			}
			dx, dy := g.food[best].x-f.x, g.food[best].y-f.y
			vx, vy = dx*122/max(1, distance), dy*122/max(1, distance)
			if distance < f.width*.42+4 && dx*f.vx >= 0 {
				g.food = append(g.food[:best], g.food[best+1:]...)
			}
		}
		for j, o := range g.fish {
			if i == j {
				continue
			}
			gap := .47 * (f.width + o.width)
			if d := math.Hypot(f.x-o.x, 1.65*(f.y-o.y)); d < gap {
				vy += math.Copysign((1-d/gap)*76, f.y-o.y)
			}
		}
		steering := 6.
		if f.species == "arowana" {
			steering = 3.1
			vx = max(-94, min(94, vx))
			vy = max(-48, min(48, vy))
		}
		blend := 1 - math.Exp(-steering*dt)
		f.vx += (vx - f.vx) * blend
		f.vy += (vy - f.vy) * blend
		f.x = max(margin, min(672-margin, f.x+f.vx*dt))
		f.y = max(39, min(250, f.y+f.vy*dt))
		if f.species == "arowana" {
			f.y = max(51, min(228, f.y))
			f.phase += dt * (2.6 + math.Hypot(f.vx, f.vy)*.026)
		} else {
			f.phase += dt * (8 + math.Hypot(f.vx, f.vy)*.031)
		}
	}
}
func (g *widget) drawFish(f fish, t float64) {
	img := g.pic(f.species + ".png")
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if f.species == "arowana" {
		g.arowana(img, f, t)
		return
	}
	joint := w / 5
	// The tail pivots independently at the narrowest part of the body.
	for _, tail := range []bool{false, true} {
		var o e.DrawImageOptions
		r := image.Rect(joint, 0, w, h)
		if tail {
			r = image.Rect(0, 0, joint+1, h)
			o.GeoM.Translate(-float64(joint), -float64(h)/2)
			o.GeoM.Scale(.86+.14*math.Cos(f.phase), 1)
			o.GeoM.Rotate(.11 * math.Sin(f.phase))
		} else {
			o.GeoM.Translate(0, -float64(h)/2)
		}
		o.GeoM.Translate(float64(joint)-float64(w)/2, 0)
		o.GeoM.Scale(min(1, .19+math.Abs(f.vx)/42), 1)
		o.GeoM.Rotate(f.vy * .0038)
		scale := f.width / float64(w)
		o.GeoM.Scale(math.Copysign(scale, f.vx), scale)
		o.GeoM.Translate(f.x, f.y+1.8*math.Sin(t*3+f.depth))
		o.Filter = e.FilterLinear
		g.panel.DrawImage(img.SubImage(r).(*e.Image), &o)
	}
}
func wave(x, t float64) float64 { return math.Sin(t*1.65-x*.018) + .36*math.Sin(t*2.7+x*.031) }
func (g *widget) plant(name string, x, y, h, t float64) {
	img := g.pic(name + ".png")
	var o e.DrawImageOptions
	o.GeoM.Scale(h*.9/float64(img.Bounds().Dx()), h/float64(img.Bounds().Dy()))
	o.GeoM.Translate(-h*.45, -h)
	o.GeoM.Skew(-.087*wave(x, t), 0)
	o.GeoM.Translate(x, y)
	o.Filter = e.FilterLinear
	g.panel.DrawImage(img, &o)
}
func (g *widget) aquarium(t float64) {
	p := g.panel
	blit(p, g.pic("aquarium.jpg"), 0, 0, 672, 331, 1)
	for i, name := range []string{"grass", "fern", "grass", "fern", "grass", "coral", "grass", "fern"} {
		g.plant(name, []float64{28, 68, 274, 324, 408, 440, 629, 658}[i], 280, []float64{180, 102, 115, 78, 127, 97, 156, 121}[i], t)
	}
	line(p, 660, 0, 660, 215, 3, 0x486778)
	line(p, 660, 215, 634, 263, 3, 0x486778)
	round(p, 612, 258, 32, 28, 5, 0x172734)
	round(p, 614, 260, 28, 6, 3, 0x3a5361)
	line(p, 595, 266, 614, 266, 5, 0x344954)
	dot(p, 637, 263, 1.6, 0x5fffe1)
	for i := range 44 {
		h := math.Mod(t*float64(58+i%6*5)+float64(i)*41.3, 255)
		x := 600 + 6*wave(float64(i*82), t) + .048*h*math.Sin(t+float64(i))
		r := 1 + float64(i%5)*.49
		ball(p, x, 266-h, r, 0xcbf2ff, 5)
		dot(p, x-.4*r, 266-h-.45*r, .48, white)
	}
	blit(p, g.pic("caustics.png"), -60+32*wave(4, t), 258, 802, 82, .35)
	blit(p, g.pic("caustics.png"), -60+28*wave(9, t), 5, 802, 17, .4)
	for _, f := range g.fish {
		g.drawFish(f, t)
	}
	for i, name := range []string{"fern", "coral", "grass", "fern", "coral", "grass", "fern", "coral"} {
		g.plant(name, []float64{18, 71, 108, 221, 259, 382, 479, 532}[i], 299, []float64{84, 92, 44, 68, 54, 39, 62, 64}[i], t)
	}
	for _, f := range g.food {
		dot(p, f.x, f.y, 3.1, 0x914521)
		dot(p, f.x-.5, f.y-.6, 2, 0xffc36f)
	}
}

// Project a travelling wave along the spine. The tail sweeps farther
// than the head, and the body foreshortens gradually during a turn.
func (g *widget) arowana(img *e.Image, f fish, t float64) {
	const sections = 30
	var vs [2 * (sections + 1)]e.Vertex
	var indices [6 * sections]uint32
	w, h := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	dir := math.Copysign(1, f.vx)
	turn := min(1, math.Abs(f.vx)/f.speed)
	turn = .18 + .82*math.Sin(turn*math.Pi/2)
	pitch := math.Atan2(f.vy, max(45., math.Abs(f.vx))) * .44
	for i := 0; i <= sections; i++ {
		u := float64(i) / sections
		tail := (1 - u) * (1 - u)
		wave := math.Sin(f.phase + 5*u)
		x := (u-.5)*f.width*turn + tail*wave*6
		y := tail*wave*4.8 + 1.6*math.Sin(1.8*t)
		light := float32(.96 + .04*math.Sin(8*u-1.6*t))
		for side := range 2 {
			v := float64(side)
			dy := y + (v-.5)*f.width*h/w*(.96+.04*wave*tail)
			vs[2*i+side] = e.Vertex{
				DstX: float32(f.x + dir*(x*math.Cos(pitch)-dy*math.Sin(pitch))),
				DstY: float32(f.y + x*math.Sin(pitch) + dy*math.Cos(pitch)),
				SrcX: float32(u * w), SrcY: float32(v * h),
				ColorR: light, ColorG: light, ColorB: light, ColorA: 1,
			}
		}
		if i < sections {
			k := uint32(2 * i)
			copy(indices[i*6:], []uint32{k, k + 1, k + 2, k + 2, k + 1, k + 3})
		}
	}
	g.panel.DrawTriangles32(vs[:], indices[:], img, &e.DrawTrianglesOptions{Filter: e.FilterLinear})
}
