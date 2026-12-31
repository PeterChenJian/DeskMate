package main

import (
	"context"
	"testing"
)

func TestSensorSelection(t *testing.T) {
	dir := t.TempDir()
	for file, value := range map[string]string{
		"hwmon0/name": "nvme", "hwmon0/temp1_input": "99000",
		"hwmon1/name": "coretemp", "hwmon1/temp1_input": "51500", "hwmon1/temp1_label": "Package id 0", "hwmon1/temp2_label": "Core 1", "hwmon1/temp2_input": "65000",
		"hwmon2/name": "amdgpu", "hwmon2/temp1_input": "46000", "hwmon2/temp1_label": "edge", "hwmon2/temp2_label": "junction", "hwmon2/temp2_input": "89000",
	} {
		fixture(t, dir+"/"+file, value)
	}
	if cpu, gpu := linuxTemperatures(dir); cpu != 52 || gpu != 46 {
		t.Fatal(cpu, gpu)
	}
	if cpu, gpu := linuxTemperatures(t.TempDir()); cpu != 0 || gpu != 0 {
		t.Fatal("missing sensors")
	}
}
func TestMemory(t *testing.T) {
	var m metrics
	m.used, m.total = linuxMemory("MemTotal: 8000 kB\nMemFree: 1 kB\nMemAvailable: 6000 kB\n")
	if m.memoryPercent() != 25 || m.total != 8000*1024 {
		t.Fatal(m)
	}
	m.used, m.total = linuxMemory("MemTotal: 8000 kB\n")
	if m.memoryPercent() != -1 {
		t.Fatal("missing MemAvailable")
	}
}
func TestNvidiaTemperature(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if nvidiaTemperature(context.Background()) != 0 {
		t.Fatal("missing nvidia-smi")
	}
}
func TestOnlyExternalDisplay(t *testing.T) {
	drm := t.TempDir()
	fixture(t, drm+"/card0-HDMI-A-1/status", "connected")
	s := discover(t.TempDir(), drm, "", "")
	if s.main.Name != "HDMI-1" || s.pad.ID != "" || len(s.choices) != 0 {
		t.Fatal(s)
	}
}
