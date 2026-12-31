package main

import (
	"context"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"time"

	e "github.com/hajimehoshi/ebiten/v2"
)

type metrics struct {
	cpu, gpu    int    // Degrees Celsius. Zero means no sensor reading.
	used, total uint64 // Physical memory in bytes.
}

func (m metrics) memoryPercent() int {
	if m.total == 0 || m.used > m.total {
		return -1
	}
	return int(math.Round(100 * float64(m.used) / float64(m.total)))
}

func temperature(n float64) int {
	if n > 0 && n <= 150 {
		return int(math.Round(n))
	}
	return 0
}

func nvidiaTemperature(ctx context.Context) int {
	cmd := exec.CommandContext(ctx, "nvidia-smi", "--query-gpu=temperature.gpu", "--format=csv,noheader,nounits")
	prepareSensorCommand(cmd)
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	var hottest int
	for _, s := range strings.Fields(string(out)) {
		n, _ := strconv.ParseFloat(s, 64)
		hottest = max(hottest, temperature(n))
	}
	return hottest
}

// Only the widget samples hardware. Slow drivers must not block drawing,
// display changes or the next input event.
func (g *widget) pollMetrics(now time.Time) {
	if g.samples != nil {
		select {
		case sample := <-g.samples:
			g.samples = nil
			g.lastSample = now
			if sample != g.stats {
				g.stats = sample
				g.revision++
			}
		default:
		}
		return
	}
	if now.Sub(g.lastSample) < 5*time.Second {
		return
	}
	ch := make(chan metrics, 1)
	g.samples = ch
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		ch <- readMetrics(ctx)
		e.ScheduleFrame()
	}()
}
