package main

import "math"

// Measurements in texture coordinates, from the tail and dorsal edge.
type anatomy struct{ lip, height, aspect, gill float64 }

var anatomyBySpecies = map[string]anatomy{
	"arowana":   {.945, .233, .41, .78},
	"yellow":    {.985, .70, .629, .76},
	"tang":      {.985, .61, .385, .74},
	"gramma":    {.98, .54, .414, .71},
	"chromis":   {.984, .50, .346, .73},
	"butterfly": {.985, .55, .793, .69},
	"clownfish": {.985, .55, .461, .77},
}

func (f fish) length() float64 { return f.width * (.72 + .35*f.z) }

// The same projection places the animated lips and tests food contact.
func (f fish) mouth() (float64, float64) {
	a := anatomyBySpecies[f.species]
	s, c := math.Sincos(f.pitch)
	x, y := a.lip-.5, (a.height-.5)*a.aspect
	axial := x*c - y*s
	scale := f.length() * (1 + .11*axial*math.Cos(f.yaw))
	return f.x + axial*math.Sin(f.yaw)*scale, f.y + (y*c+x*s)*scale
}

func (f fish) target(food []pellet) (pellet, float64) {
	mx, my := f.mouth()
	var best pellet
	dist := math.Inf(1)
	for _, p := range food {
		d := math.Hypot(p.x-mx, p.y-my)
		if d < dist {
			best, dist = p, d
		}
	}
	return best, dist
}

const foodRadius = 3.25

func (g *widget) bite() {
	for j := len(g.food) - 1; j >= 0; j-- {
		p := g.food[j]
		nearest, distance := -1, math.Inf(1)
		for i, f := range g.fish {
			mx, my := f.mouth()
			d := math.Hypot(mx-p.x, my-p.y)
			if f.chew <= 0 && d <= foodRadius+min(2.4, f.length()*.018) && d < distance {
				nearest, distance = i, d
			}
		}
		if nearest >= 0 {
			g.fish[nearest].chew = .28
			g.food = append(g.food[:j], g.food[j+1:]...)
		}
	}
}

// Projected half extents include the tail, pitch and body thickness in a turn.
func (f fish) bounds() (float64, float64) {
	l := f.length()
	h := anatomyBySpecies[f.species].aspect
	s, c := math.Sincos(f.pitch)
	return l*(.52*math.Abs(math.Sin(f.yaw))+.18*math.Abs(math.Cos(f.yaw))+.5*h*math.Abs(s)) + 1, l*(.5*h*c+.5*math.Abs(s)+.026) + 1
}

func (f *fish) confine() {
	w, h := f.bounds()
	x := max(f.width*.5, w)
	f.x = max(x, min(672-x, f.x))
	f.y = max(39, h, min(250, 289-h, f.y))
}

// Resolve the shallowest penetration first. A fish already lining up a
// bite yields less space. Iterate because a correction can touch a neighbor.
func (g *widget) separate() {
	for pass := 0; pass < 60; pass++ {
		maxPush := 0.
		for i := range g.fish {
			a := &g.fish[i]
			a.confine()
			w, h := a.bounds()
			for j := 0; j < i; j++ {
				b := &g.fish[j]
				u, v := b.bounds()
				dx, dy := a.x-b.x, a.y-b.y
				px, py := w+u-math.Abs(dx), h+v-math.Abs(dy)
				if px <= 0 || py <= 0 {
					continue
				}
				maxPush = max(maxPush, min(px, py))
				share := .5
				if pass < 8 && a.priority != b.priority {
					if a.priority > b.priority {
						share = .005
					} else {
						share = .995
					}
				}
				if px < py {
					push := math.Copysign(px+.05, dx)
					a.x += share * push
					b.x -= (1 - share) * push
					if dx*(a.vx-b.vx) < 0 && a.priority == b.priority {
						a.vx, b.vx = (a.vx+b.vx)*.5, (a.vx+b.vx)*.5
					}
				} else {
					push := math.Copysign(py+.05, dy)
					a.y += share * push
					b.y -= (1 - share) * push
					if dy*(a.vy-b.vy) < 0 && a.priority == b.priority {
						a.vy, b.vy = (a.vy+b.vy)*.5, (a.vy+b.vy)*.5
					}
				}
				a.confine()
				b.confine()
			}
		}
		if maxPush < .01 {
			return
		}
	}

	// In a corner a stack of fish may have no remaining vertical room.
	// Slide the trapped body to the nearest free edge of its neighbors.
	for i := range g.fish {
		f := &g.fish[i]
		w, h := f.bounds()
		xs, ys := []float64{f.x}, []float64{f.y}
		for j, o := range g.fish {
			if j == i {
				continue
			}
			u, v := o.bounds()
			xs = append(xs, o.x-w-u-.1, o.x+w+u+.1)
			ys = append(ys, o.y-h-v-.1, o.y+h+v+.1)
		}
		best := math.Inf(1)
		choice := *f
		for _, x := range xs {
			for _, y := range ys {
				c := *f
				c.x = x
				c.y = y
				c.confine()
				d := math.Hypot(c.x-f.x, c.y-f.y)
				if d >= best {
					continue
				}
				free := true
				for j, o := range g.fish {
					if j == i {
						continue
					}
					u, v := o.bounds()
					if math.Abs(o.x-c.x) < w+u && math.Abs(o.y-c.y) < h+v {
						free = false
						break
					}
				}
				if free {
					choice = c
					best = d
				}
			}
			if best == 0 {
				break
			}
		}
		*f = choice
	}
}

// A short intake pulls a nearby grain through the last few millimeters.
// Movement alone never removes it. Only bite can consume a pellet.
func (g *widget) intake(dt float64) {
	for i := range g.food {
		p := &g.food[i]
		nearest := 17.
		var dx, dy float64
		for _, f := range g.fish {
			if !f.hunting || f.gape < .3 {
				continue
			}
			x, y := f.mouth()
			d := math.Hypot(p.x-x, p.y-y)
			if d < nearest {
				nearest, dx, dy = d, x-p.x, y-p.y
			}
		}
		fraction := 1 - math.Exp(-dt*13*(1-smooth(8, 17, nearest)))
		p.x += dx * fraction
		p.y += dy * fraction
	}
}
