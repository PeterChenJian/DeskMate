package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMacmonFallback(t *testing.T) {
	dir := t.TempDir()
	a := bundledMonitor(filepath.Join(dir, "Desk Mate.app/Contents/MacOS/DeskMate"))
	if a != filepath.Join(dir, "Desk Mate.app/Contents/Helpers/macmon") || bundledMonitor("/tmp/test") != "" {
		t.Fatal(a)
	}
	if err := os.MkdirAll(filepath.Dir(a), 0755); err != nil {
		t.Fatal(err)
	}
	b := filepath.Join(dir, "second")
	for path, line := range map[string]string{a: `{"temp":{"cpu_temp_avg":43.73614,"gpu_temp_avg":null}}`, b: `{"temp":{"cpu_temp_avg":50,"gpu_temp_avg":36.95167}}`} {
		if err := os.WriteFile(path, []byte("#!/bin/sh\necho '"+line+"'\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if c, g := macTemperatures(context.Background(), []string{a, b}); c != 44 || g != 37 {
		t.Fatal(c, g)
	}
	if c, g := macTemperatures(context.Background(), []string{a}); c != 44 || g != 0 {
		t.Fatal(c, g)
	}
}

func TestM1GPU(t *testing.T) {
	data := []byte("Tg1b=00.0  Tg4b=00.0  Tp5z=55.2\n   GPU MTR Temp Sensor1:  30.00\n   GPU MTR Temp Sensor4:  30.00\n")
	if got := diagnosticGPU(data); got != 30 {
		t.Fatal(got)
	}
	data = []byte("GPU MTR Temp Sensor1: 39.25\neACC MTR Temp Sensor1: 99\nGPU MTR Temp Sensor4: 42.75\nGPU MTR Temp Sensor2: 0\nGPU MTR Temp Sensor3: NaN\n")
	if got := diagnosticGPU(data); got != 41 {
		t.Fatal(got)
	}
	var reader gpuReader
	ctx := context.Background()
	if reader.resolve(ctx, 50, func() int { t.Fatal("valid GPU overwritten"); return 0 }, "") != 50 {
		t.Fatal("SMC")
	}
	if reader.resolve(ctx, 0, func() int { return 32 }, "") != 32 {
		t.Fatal("HID")
	}
	path := filepath.Join(t.TempDir(), "macmon")
	script := "#!/bin/sh\nif [ \"$1\" = pipe ]; then echo '{\"temp\":{\"cpu_temp_avg\":44.2,\"gpu_temp_avg\":null}}'; else echo 'GPU MTR Temp Sensor1: 30.00'; fi\n"
	if err := os.WriteFile(path, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	c, g := macTemperatures(ctx, []string{path})
	if c != 44 || reader.resolve(ctx, g, func() int { return 0 }, path) != 30 {
		t.Fatal("missing GPU fallback", c, g)
	}
}

func TestGPUFallbackCache(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "macmon")
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho 'GPU MTR Temp Sensor1: 48.00'\n"), 0755); err != nil {
		t.Fatal(err)
	}
	var reader gpuReader
	unavailable := func() int { return 0 }
	if n := reader.resolve(ctx, 0, unavailable, path); n != 48 {
		t.Fatal(n)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if n := reader.resolve(ctx, 0, unavailable, path); n != 48 {
		t.Fatal("diagnostic reread too soon", n)
	}
	if n := reader.resolve(ctx, 0, func() int { return 56 }, path); n != 56 {
		t.Fatal("cached diagnostic masked live HID", n)
	}
	reader.last = reader.last.Add(-21 * time.Second)
	if n := reader.resolve(ctx, 0, unavailable, path); n != 0 {
		t.Fatal("expired reading reused", n)
	}
}
