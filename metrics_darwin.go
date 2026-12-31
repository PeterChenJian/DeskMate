package main

import (
	"context"
	"encoding/json"
	"os/exec"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

func prepareSensorCommand(*exec.Cmd) {}

func readMetrics(ctx context.Context) metrics {
	var m metrics
	// Homebrew paths are not normally in Finder's PATH.
	for _, bin := range []string{"/opt/homebrew/bin/macmon", "/usr/local/bin/macmon", "macmon"} {
		path, err := exec.LookPath(bin)
		if err != nil {
			continue
		}
		b, err := exec.CommandContext(ctx, path, "pipe", "-s", "1", "-i", "500").Output()
		var sample struct {
			Temp struct {
				CPU float64 `json:"cpu_temp_avg"`
				GPU float64 `json:"gpu_temp_avg"`
			} `json:"temp"`
		}
		if err == nil && json.Unmarshal(b, &sample) == nil {
			m.cpu = temperature(sample.Temp.CPU)
			m.gpu = temperature(sample.Temp.GPU)
		}
		break
	}
	total, err := unix.SysctlUint64("hw.memsize")
	if err != nil {
		return m
	}
	out, err := exec.CommandContext(ctx, "/usr/bin/vm_stat").Output()
	if err != nil {
		return m
	}
	pages := map[string]uint64{}
	for _, line := range strings.Split(string(out), "\n") {
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		n, err := strconv.ParseUint(strings.TrimSuffix(strings.TrimSpace(val), "."), 10, 64)
		if err == nil {
			pages[key] = n
		}
	}
	anon, a := pages["Anonymous pages"]
	wired, b := pages["Pages wired down"]
	compressed, c := pages["Pages occupied by compressor"]
	used := (anon + wired + compressed) * uint64(unix.Getpagesize())
	if a && b && c && used <= total {
		m.used, m.total = used, total
	}
	return m
}
