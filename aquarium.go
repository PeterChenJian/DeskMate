package main

import (
	"math"
	"math/rand/v2"
	"sort"

	e "github.com/hajimehoshi/ebiten/v2"
)

type fish struct {
	priority                                 int
	course, turnAt                           float64
	breath, chew, gape                       float64
	hunting                                  bool
	species                                  string
	x, y, width, speed, depth, vx, vy, phase float64
	yaw, z, pitch, beat                      float64
}
type pellet struct{ x, y, speed float64 }

func school() []fish {
	var school []fish
	for i, name := range []string{"chromis", "chromis", "gramma", "clownfish", "yellow", "tang", "butterfly", "clownfish"} {
		depth := []float64{95, 116, 218, 147, 153, 183, 199, 98}[i]
		vx := []float64{58, 56, 50, 41, -33, -42, 30, -46}[i]
		school = append(school, fish{species: name, x: []float64{160, 219, 402, 92, 347, 542, 221, 475}[i], y: depth, width: []float64{49, 43, 61, 70, 71, 90, 74, 63}[i], speed: math.Abs(vx) * .74, depth: depth, vx: vx * .74, phase: float64(i * 2), yaw: math.Copysign(math.Pi/2, vx), z: []float64{.12, .24, .68, .52, .83, .43, .32, .76}[i]})
	}
	return append(school, fish{species: "arowana", x: 346, y: 70, depth: 70, width: 184, speed: 32, vx: 32, yaw: math.Pi / 2, z: .63})
}
func (g *widget) feed(x, y float64) {
	for range 5 {
		g.food = append(g.food, pellet{max(34, min(638, x+rand.Float64()*40-20)), max(18, min(252, y+rand.Float64()*18-14)), 11 + rand.Float64()*7})
	}
	if len(g.food) > 35 {
		g.food = g.food[len(g.food)-35:]
	}
}
func (g *widget) swim(t, dt float64) {
	steps := max(1, int(math.Ceil(dt*60)))
	for i := range steps {
		g.advance(t-dt+dt*float64(i+1)/float64(steps), dt/float64(steps))
	}
}
func (g *widget) advance(t, dt float64) {
	remaining := g.food[:0]
	for _, p := range g.food {
		p.y += p.speed * dt
		if p.y < 270 {
			remaining = append(remaining, p)
		}
	}
	g.food = remaining
	// Give the closest mouths room to compete. Other fish follow the shoal.
	first, second := -1, -1
	best, next := math.Inf(1), math.Inf(1)
	for i, f := range g.fish {
		if f.chew > 0 {
			continue
		}
		_, d := f.target(g.food)
		if f.hunting {
			d -= 9 * float64(f.priority)
		}
		if d < best {
			second, next = first, best
			first, best = i, d
		} else if d < next {
			second, next = i, d
		}
	}
	for i := range g.fish {
		f := &g.fish[i]
		// Alternate short strokes and long glides. Depth changes independently
		// of vertical position so two fish may pass at different distances.
		seed := float64(i) * 2.399
		cruise := .83 + .24*math.Sin(t*.84+seed) + .18*math.Sin(t*1.86+seed*3)
		if f.course == 0 {
			f.course = math.Copysign(1, f.yaw)
			f.turnAt = t + 6 + float64(i)
		}
		if t >= f.turnAt || (f.x < max(36., f.width*.54)+28 && f.course < 0) || (f.x > 672-max(36., f.width*.54)-28 && f.course > 0) {
			f.course = -f.course
			f.turnAt = t + 10 + float64(i%7)
		}
		vx := f.course * f.speed * cruise
		vy := .73 * (f.depth + 19*math.Sin(t*.52+seed) + 10*math.Sin(.23*t+3*seed) - f.y)
		f.chew = max(0, f.chew-dt)
		f.breath += dt * (4.4 + .22*float64(i) + .016*math.Hypot(f.vx, f.vy))
		p, distance := f.target(g.food)
		f.hunting = i == first || i == second
		f.priority = 0
		if i == first {
			f.priority = 2
		} else if i == second {
			f.priority = 1
		}
		f.gape += ((1 - smooth(5, 27, distance)) - f.gape) * (1 - math.Exp(-16*dt))
		if f.hunting {
			f.course = math.Copysign(1, p.x-f.x)
			mx, my := f.mouth()
			sign := math.Copysign(1, p.x-f.x)
			if sign*f.yaw < 0 {
				vx = sign * 38
			} else {
				vx = sign * min(110, math.Abs(p.x-mx)*4.5)
			}
			vy = max(-95, min(95, (p.y-my)*5+p.speed))
		}
		for j, o := range g.fish {
			if i == j || f.hunting {
				continue
			}
			gap := .82 * (f.width + o.width)
			if d := math.Hypot(f.x-o.x, 1.38*(f.y-o.y)); d < gap {
				vy += math.Copysign((1-d/gap)*79, f.y-o.y)
			}
		}
		// The heading rotates through the viewing axis before horizontal
		// velocity reverses. Larger fish take longer to complete a turn.
		yaw := math.Copysign(math.Pi/2, vx) + .18*math.Sin(.69*t+seed)
		heading := 0.
		if f.hunting {
			yaw = math.Copysign(math.Pi/2, p.x-f.x)
			a := anatomyBySpecies[f.species]
			heading = max(-.58, min(.58, math.Atan2(p.y-f.y, math.Abs(p.x-f.x))-math.Atan2((a.height-.5)*a.aspect, a.lip-.5)))
			mx, _ := f.mouth()
			if math.Abs(yaw-f.yaw) < .4 {
				vx = max(-110, min(110, (p.x-mx)*5))
			}
		}
		turnRate := 3.4
		if f.species == "arowana" {
			turnRate = 2.12
			vx = max(-94, min(94, vx))
		}
		step := turnRate * dt
		f.yaw += max(-step, min(step, yaw-f.yaw))
		turn := math.Cos(f.yaw)
		f.z = max(.04, min(.98, f.z+dt*(.17*turn+.068*math.Sin(t*.65+seed)-.19*(f.z-.4))))
		blend := 1 - math.Exp(-3.4*dt)
		speed := math.Sin(f.yaw) * math.Abs(vx)
		if f.hunting {
			blend = 1 - math.Exp(-9*dt)
			if math.Abs(yaw-f.yaw) < .4 {
				speed = vx
			}
		} else {
			heading = max(-.29, min(.29, .44*math.Atan2(f.vy, max(32, math.Abs(f.vx)))))
		}
		f.vx += (speed - f.vx) * blend
		f.vy += (vy - f.vy) * blend
		f.pitch += (heading - f.pitch) * blend
		f.x += f.vx * dt
		f.y += f.vy * dt
		effort := math.Hypot(f.vx, f.vy) / f.speed
		f.beat += (min(1.35, .24+.63*effort+.55*math.Abs(turn)) - f.beat) * blend
		f.phase += dt * (3.3 + 260/f.width) * (.5 + .55*f.beat)
	}
	g.separate()
	g.intake(dt)
	g.bite()
}

// Keep simulation coordinates independent of display density and aspect ratio.
type tankView struct {
	*widget
	dst           *e.Image
	sx, sy, scale float64
	lamp          e.ColorScale
}

func (g *tankView) sprite(name string) *e.Image {
	if g.saver.child && name != "clownfish" && name != "tang" {
		name = "hd/" + name
	}
	return g.pic(name + ".png")
}
func wave(x, t float64) float64 { return math.Sin(t*1.65-x*.018) + .36*math.Sin(t*2.7+x*.031) }
func (g *tankView) plant(name string, x, y, h, t float64) {
	img := g.sprite(name)
	blit(g.dst, g.shadowMask(), (x-h*.36)*g.sx, (y-h*.12)*g.sy, h*.72*g.sx, h*.19*g.sy, .75)
	const rows = 16
	var vs [2 * (rows + 1)]e.Vertex
	var ix [6 * rows]uint32
	for i := 0; i <= rows; i++ {
		v := float64(i) / rows
		q := 1 - v
		for j := range 2 {
			u := float64(j)
			tex := u
			if math.Sin(x*.72) > 0 {
				tex = 1 - u
			}
			sway := .068 * h * q * q * wave(x+u*46+q*67, t)
			shade := float32(.62 + .42*q + .08*wave(x+u*84, t))
			vs[2*i+j] = e.Vertex{DstX: float32((x + (u-.5)*h*.9 + sway) * g.sx), DstY: float32((y - h*q) * g.sy), SrcX: float32(tex * float64(img.Bounds().Dx())), SrcY: float32(v * float64(img.Bounds().Dy())), ColorR: g.lamp.R() * shade, ColorG: g.lamp.G() * shade, ColorB: g.lamp.B() * shade, ColorA: 1}
		}
		if i < rows {
			quad(ix[i*6:], uint32(i*2), 2)
		}
	}
	g.dst.DrawTriangles32(vs[:], ix[:], img, &e.DrawTrianglesOptions{Filter: e.FilterLinear})
}
func (widget *widget) aquarium(p *e.Image, t float64) {
	a, b := float64(p.Bounds().Dx())/672, float64(p.Bounds().Dy())/331
	k := min(a, b)
	g := tankView{widget: widget, dst: p, sx: a, sy: b, scale: k}
	l := aquariumLight(g.lastTick)
	g.lamp.Scale(float32(.84+.16*l.elevation+.18*l.dusk+.13*l.dawn-.46*l.night), float32(.88+.12*l.elevation-.15*l.dusk-.33*l.night), float32(.95+.05*l.elevation-.41*l.dusk-.21*l.dawn-.14*l.night), 1)
	g.bed(t)
	// Suspended specks catch the light in the rear water column.
	for i := range 106 {
		z := float64(i) * 2.39996
		x := math.Mod(700+z*189+2*t+6*math.Sin(z+t*.33), 688) - 8
		y := math.Mod(z*86+3*t, 258)
		r := k * (.32 + .22*math.Sin(z))
		blit(p, mask(32, 32, 16, 0), x*a, y*b, 2*r, 2*r, (.12+.09*math.Sin(t+z))*(1-l.night*.62))
	}
	for i, name := range []string{"grass", "fern", "grass", "fern", "grass", "moss", "grass", "fern"} {
		g.plant(name, []float64{28, 68, 274, 324, 408, 440, 629, 658}[i], 280, []float64{180, 102, 115, 78, 127, 97, 156, 121}[i], t)
	}
	g.aerate(t)
	blit(p, g.pic("caustics.png"), (-60+32*wave(4, t))*a, 258*b, 802*a, 82*b, .35-.2*l.night)
	blit(p, g.pic("caustics.png"), (-60+28*wave(9, t))*a, 5*b, 802*a, 17*b, .4-.2*l.night)
	// Sort a copy: the simulation uses stable identities for individual rhythms.
	order := append([]fish(nil), g.fish...)
	sort.Slice(order, func(i, j int) bool { return order[i].z < order[j].z })
	for _, f := range order {
		g.shadow(f)
	}
	split := sort.Search(len(order), func(i int) bool { return order[i].z > .45 })
	for _, f := range order[:split] {
		g.drawFish(f, t)
	}
	g.plant("moss", 48, 289, 114, t)
	g.plant("fern", 363, 282, 89, t)
	g.plant("grass", 558, 288, 136, t)
	for _, f := range order[split:] {
		g.drawFish(f, t)
	}
	for i, name := range []string{"fern", "grass", "broad", "fern", "broad", "grass", "fern", "broad"} {
		g.plant(name, []float64{18, 71, 108, 221, 259, 382, 479, 532}[i], []float64{310, 292, 299, 289, 302, 306, 295, 288}[i], []float64{82, 71, 66, 49, 85, 39, 72, 61}[i], t)
	}
	for _, f := range g.food {
		g.grain(f)
	}
}

// Interpolate refraction and moving shafts of light over a sparse mesh.
func (g *tankView) bed(t float64) {
	name := "aquarium.jpg"
	if g.saver.child {
		name = "hd/" + name
	}
	img := g.pic(name)
	const nx, ny = 72, 24
	var vertices [(nx + 1) * (ny + 1)]e.Vertex
	var indices [nx * ny * 6]uint32
	for j := 0; j <= ny; j++ {
		v := float64(j) / ny
		for i := 0; i <= nx; i++ {
			u := float64(i) / nx
			n := j*(nx+1) + i
			ripple := wave(u*672+v*160, t)
			beam := .5 + .5*math.Sin(u*39+v*4+.43*ripple+t*.65)
			gain := float32(.96 + .38*beam*beam*beam*(1-v))
			vertices[n] = e.Vertex{DstX: float32(u * 672 * g.sx), DstY: float32(v * 331 * g.sy),
				SrcX:   float32((u + .001*ripple*math.Sin(u*math.Pi)) * float64(img.Bounds().Dx())),
				SrcY:   float32((v + .002*math.Sin(42*u+t*2)*math.Sin(v*math.Pi)) * float64(img.Bounds().Dy())),
				ColorR: g.lamp.R() * gain, ColorG: g.lamp.G() * gain, ColorB: g.lamp.B() * gain, ColorA: 1}
			if j < ny && i < nx {
				k := uint32(n)
				copy(indices[(j*nx+i)*6:], []uint32{k, k + 1, k + nx + 1, k + 1, k + nx + 1, k + nx + 2})
			}
		}
	}
	g.dst.DrawTriangles32(vertices[:], indices[:], img, &e.DrawTrianglesOptions{Filter: e.FilterLinear})
}
