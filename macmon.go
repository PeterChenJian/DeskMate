package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Resolve only a helper inside the application bundle, never a sibling
// of an arbitrary binary launched with go run.
func bundledMonitor(exe string) string {
	dir := filepath.Dir(exe)
	contents := filepath.Dir(dir)
	if filepath.Base(dir) != "MacOS" || filepath.Base(contents) != "Contents" || filepath.Ext(filepath.Dir(contents)) != ".app" {
		return ""
	}
	return filepath.Join(contents, "Helpers", "macmon")
}

func macTemperatures(ctx context.Context, bins []string) (cpu, gpu int) {
	seen := map[string]bool{}
	for _, bin := range bins {
		if bin == "" || ctx.Err() != nil {
			continue
		}
		path, err := exec.LookPath(bin)
		if err != nil {
			continue
		}
		real, err := filepath.EvalSymlinks(path)
		if err != nil || seen[real] {
			continue
		}
		seen[real] = true
		sampleCtx, cancel := context.WithTimeout(ctx, 1800*time.Millisecond)
		b, err := exec.CommandContext(sampleCtx, path, "pipe", "-s", "1", "-i", "500").Output()
		cancel()
		var sample struct {
			Temp struct {
				CPU float64 `json:"cpu_temp_avg"`
				GPU float64 `json:"gpu_temp_avg"`
			} `json:"temp"`
		}
		if err != nil || json.Unmarshal(b, &sample) != nil {
			continue
		}
		if cpu == 0 {
			cpu = temperature(sample.Temp.CPU)
		}
		if gpu == 0 && sample.Temp.GPU > 10 {
			gpu = temperature(sample.Temp.GPU)
		}
		if cpu != 0 && gpu != 0 {
			break
		}
	}
	return
}

// M1 can expose invalid Tg* SMC keys alongside usable GPU MTR HID events.
type gpuSamples struct {
	sum   float64
	count int
}

func (s *gpuSamples) add(v float64) {
	if v > 10 && v <= 150 {
		s.sum += v
		s.count++
	}
}
func (s gpuSamples) average() int {
	if s.count == 0 {
		return 0
	}
	return temperature(s.sum / float64(s.count))
}
func gpuSensor(name string) bool {
	return strings.HasPrefix(strings.TrimSpace(name), "GPU MTR Temp Sensor")
}
func diagnosticGPU(data []byte) int {
	var samples gpuSamples
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		name, reading, ok := bytes.Cut(line, []byte(":"))
		if !ok || !gpuSensor(string(name)) {
			continue
		}
		if n, err := strconv.ParseFloat(string(bytes.TrimSpace(reading)), 64); err == nil {
			samples.add(n)
		}
	}
	return samples.average()
}

// The widget serializes sampling. Limit expensive diagnostic calls to
// once per 20 seconds, and never cache the diagnostic report itself.
type gpuReader struct {
	last  time.Time
	value int
}

func (r *gpuReader) resolve(ctx context.Context, reported int, native func() int, helper string) int {
	if reported > 0 {
		return reported
	}
	if v := native(); v > 0 {
		return v
	}
	if helper == "" {
		return 0
	}
	if time.Since(r.last) < 20*time.Second {
		return r.value
	}
	if ctx.Err() != nil {
		return 0
	}
	cmd := exec.CommandContext(ctx, helper, "debug")
	cmd.WaitDelay = 200 * time.Millisecond
	data, err := cmd.Output()
	r.value = 0
	if err == nil {
		r.value = diagnosticGPU(data)
	}
	r.last = time.Now()
	return r.value
}
