package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func prepareSensorCommand(*exec.Cmd) {}

func linuxMemory(data string) (used, total uint64) {
	var available uint64
	found := false
	for _, line := range strings.Split(data, "\n") {
		f := strings.Fields(line)
		if len(f) != 3 || f[2] != "kB" {
			continue
		}
		n, err := strconv.ParseUint(f[1], 10, 64)
		if err != nil {
			continue
		}
		switch f[0] {
		case "MemTotal:":
			total = n * 1024
		case "MemAvailable:":
			available = n * 1024
			found = true
		}
	}
	if !found || available > total {
		return 0, 0
	}
	return total - available, total
}

func sensorText(path string) string {
	data, _ := os.ReadFile(path)
	return strings.TrimSpace(string(data))
}

func linuxTemperatures(root string) (cpu, gpu int) {
	dirs, _ := filepath.Glob(filepath.Join(root, "hwmon*"))
	for _, dir := range dirs {
		var target *int
		switch sensorText(filepath.Join(dir, "name")) {
		case "coretemp", "k10temp", "zenpower", "cpu_thermal", "cpu_thermal_zone", "cpu-thermal":
			target = &cpu
		case "amdgpu", "radeon", "nouveau", "nvidia", "i915", "xe", "gpu_thermal", "gpu-thermal":
			target = &gpu
		default:
			continue
		}
		var primary, other int
		paths, _ := filepath.Glob(filepath.Join(dir, "temp*_input"))
		for _, path := range paths {
			raw, _ := strconv.ParseFloat(sensorText(path), 64)
			n := temperature(raw / 1000)
			label := strings.ToLower(sensorText(strings.TrimSuffix(path, "_input") + "_label"))
			if strings.HasPrefix(label, "package id") || label == "tdie" || label == "edge" || label == "gpu" || label == "gpu core" {
				primary = max(primary, n)
			} else if label == "" || label == "tctl" || strings.HasPrefix(label, "core ") {
				other = max(other, n)
			}
		}
		if primary == 0 {
			primary = other
		}
		*target = max(*target, primary)
	}
	return
}

func readMetrics(ctx context.Context) metrics {
	var m metrics
	m.used, m.total = linuxMemory(sensorText("/proc/meminfo"))
	m.cpu, m.gpu = linuxTemperatures("/sys/class/hwmon")
	if m.gpu == 0 {
		if _, err := os.Stat("/proc/driver/nvidia/gpus"); err == nil {
			m.gpu = nvidiaTemperature(ctx)
		}
	}
	return m
}
