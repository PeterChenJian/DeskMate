package main

import (
	"math"
	"math/rand/v2"
)

// A fish holds a course for several seconds, changing its pace and target
// inside that leg. Sample only at decision points, never once per frame.
type swimPlan struct {
	rng                          *rand.Rand
	course, turnIn, changeIn     float64
	pace, targetY, targetZ, bank float64
}

func (f *fish) planSwim(dt float64) {
	p := &f.plan
	if p.rng == nil {
		p.rng = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}
	r := p.rng.Float64
	if p.course == 0 {
		p.course = math.Copysign(1, f.yaw)
		p.turnIn = 5 + 10*r()
	}
	p.turnIn -= dt
	p.changeIn -= dt
	margin := max(36., f.width*.54) + 28
	if p.turnIn <= 0 || (p.course < 0 && f.x < margin) || (p.course > 0 && f.x > 672-margin) {
		p.course = -p.course
		p.turnIn = 8 + 10*r()
		p.changeIn = 0
	}
	if p.changeIn > 0 {
		return
	}
	// Larger bodies cruise longer and change elevation more gradually.
	span := 1.0
	if f.species == "arowana" {
		span = 1.6
	}
	p.changeIn = (1.6 + 2.8*r()) * span
	p.targetY = max(52, min(233, f.depth+(r()-.5)*96/span))
	p.targetZ = .12 + .76*r()
	p.bank = (r() - .5) * .44
	p.pace = .66 + .49*r()
	roll := r()
	switch {
	case roll < .18:
		p.pace = .18 + .24*r()
		p.changeIn = (.65 + 1.1*r()) * span
	case roll > .82:
		p.pace = 1.12 + .38*r()/span
		p.changeIn = (.65 + .78*r()) * span
	}
}

// Slow down before a predicted crossing. Actual contact is still resolved
// by separate after every movement step, including while chasing food.
func (f *fish) yieldTo(o fish) float64 {
	ahead := (o.x - f.x) * f.plan.course
	if ahead <= 0 {
		return 1
	}
	w, h := f.bounds()
	u, v := o.bounds()
	closing := (f.vx - o.vx) * f.plan.course
	if closing <= 0 {
		return 1
	}
	clearance := ahead - w - u
	vertical := math.Abs(o.y - f.y + .4*(o.vy-f.vy))
	return 1 - .7*(1-smooth(0, 12+.65*closing, clearance))*(1-smooth(h+v, h+v+14, vertical))
}
