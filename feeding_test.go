package main

import (
	"math"
	"testing"
)

func TestSchoolSeparationDuringFeeding(t *testing.T) {
	for trial := range 10 {
		g := widget{fish: seededSchool(uint64(trial))}
		var maxover float64
		for i := range 1200 {
			if i%120 == 0 {
				for k := range 5 {
					g.food = append(g.food, pellet{float64(50 + (trial*61+i)%570 + k*4), float64(60 + i%180), float64(11 + k)})
				}
			}
			g.swim(float64(i)/40, .025)
			for j, f := range g.fish {
				w, h := f.bounds()
				for _, o := range g.fish[:j] {
					u, v := o.bounds()
					maxover = max(maxover, min(w+u-math.Abs(f.x-o.x), h+v-math.Abs(f.y-o.y)))
				}
			}
		}
		if maxover > 1e-6 {
			t.Error(maxover)
		}
	}
}
func TestMouthContact(t *testing.T) {
	for _, f := range school() {
		for _, yaw := range []float64{-1.57, -.3, 0, .43, 1.57} {
			f.yaw = yaw
			f.pitch = .27
			x, y := f.mouth()
			g := widget{fish: []fish{f}, food: []pellet{{x, y + 8, 15}}}
			g.bite()
			if len(g.food) != 1 {
				t.Fatalf("%s ate without contact", f.species)
			}
			g.food[0].y = y
			g.bite()
			if len(g.food) != 0 || g.fish[0].chew <= 0 {
				t.Fatal(f.species)
			}
		}
	}
}
func TestOnlyOneFishGetsPellet(t *testing.T) {
	f := school()[0]
	x, y := f.mouth()
	g := widget{fish: []fish{f, f}, food: []pellet{{x, y, 15}}}
	g.bite()
	if (g.fish[0].chew > 0) == (g.fish[1].chew > 0) {
		t.Fatal("expected a single bite")
	}
}
