package main

import (
	"math"
	"math/rand/v2"
	"testing"
)

func seededSchool(seed uint64) []fish {
	group := school()
	for i := range group {
		group[i].plan.rng = rand.New(rand.NewPCG(seed, uint64(i)))
	}
	return group
}

func TestIndependentSwimPlans(t *testing.T) {
	a, b := seededSchool(3)[0], seededSchool(4)[0]
	a.planSwim(.01)
	b.planSwim(.01)
	if a.plan.pace == b.plan.pace || a.plan.targetY == b.plan.targetY || a.plan.turnIn == b.plan.turnIn {
		t.Fatal("identical routes")
	}
	plan := a.plan
	for range 30 {
		a.planSwim(.01)
	}
	if a.plan.pace != plan.pace || a.plan.targetY != plan.targetY || a.plan.bank != plan.bank {
		t.Fatal("motion target changed mid-stroke")
	}
}

func TestRandomCruisingClearance(t *testing.T) {
	for seed := range 6 {
		g := widget{fish: seededSchool(uint64(seed))}
		for i := range 1800 {
			dt := 1. / 60
			g.advance(float64(i)*dt, dt)
			for j, f := range g.fish {
				w, h := f.bounds()
				for _, other := range g.fish[:j] {
					u, v := other.bounds()
					if w+u-math.Abs(f.x-other.x) > 1e-6 && h+v-math.Abs(f.y-other.y) > 1e-6 {
						t.Fatalf("seed %d frame %d: %s overlaps %s", seed, i, f.species, other.species)
					}
				}
			}
		}
	}
}

func TestGillPlacement(t *testing.T) {
	for _, p := range [][2]float64{{.93, .27}, {.745, .45}, {.84, .56}} {
		if lift, slide, shade := arowanaGill(p[0], p[1], 1); lift != 0 || slide != 0 || shade != 1 {
			t.Fatalf("breathing moved texture outside cover at %v", p)
		}
	}
	for _, p := range [][2]float64{{.852, .3}, {.83, .45}} {
		if lift, _, _ := arowanaGill(p[0], p[1], 1); lift <= 0 {
			t.Fatal("stationary gill cover", p)
		}
	}
	for i := 1; i <= sections; i++ {
		if fishColumn("arowana", i) <= fishColumn("arowana", i-1) {
			t.Fatal("folded mesh", i)
		}
	}
}
