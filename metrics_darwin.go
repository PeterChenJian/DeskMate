package main

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

func prepareSensorCommand(*exec.Cmd) {}

var gpuFallback gpuReader

func readMetrics(ctx context.Context) metrics {
	var m metrics
	if runtime.GOARCH == "arm64" {
		exe, _ := os.Executable()
		sensorCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		m.cpu, m.gpu = macTemperatures(sensorCtx, []string{bundledMonitor(exe), "/opt/homebrew/bin/macmon", "/usr/local/bin/macmon", "macmon"})
		m.gpu = gpuFallback.resolve(sensorCtx, m.gpu, hidGPU, bundledMonitor(exe))
		cancel()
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
