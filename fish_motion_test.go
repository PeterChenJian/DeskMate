package main

import (
	"math"
	"testing"
)

func TestSwimmingTurns(t *testing.T) {
	for _, fps := range []float64{20, 40, 60} {
		g := widget{fish: seededSchool(uint64(fps))}
		dt := 1 / fps
		turns := make([]int, len(g.fish))
		for step := range int(90 * fps) {
			before := append([]fish(nil), g.fish...)
			g.swim(float64(step)*dt, dt)
			for i, f := range g.fish {
				prev := before[i]
				if math.Abs(prev.yaw-f.yaw) > 3.401*dt || math.Abs(prev.z-f.z) > .4*dt || f.z < 0 || f.z > 1 || math.IsNaN(f.pitch) {
					t.Fatalf("discontinuous movement at %.0f fps: %+v -> %+v", fps, prev, f)
				}
				if math.Signbit(prev.yaw) != math.Signbit(f.yaw) {
					turns[i]++
				}
			}
		}
		for i, n := range turns {
			if n < 2 || n > 16 {
				t.Errorf("%s turned %d times at %.0f fps", g.fish[i].species, n, fps)
			}
		}
	}
}
