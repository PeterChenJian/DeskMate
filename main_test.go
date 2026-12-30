package main

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestReadPower(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bl_power")
	if _, err := readPower(path); err == nil {
		t.Fatal("missing device should return an error")
	}
	for _, tc := range []struct {
		raw  string
		want power
	}{
		{"0\n", on},
		{"4\n", off},
		{"1", ""},
		{"", ""},
		{"unknown", ""},
	} {
		if err := os.WriteFile(path, []byte(tc.raw), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := readPower(path)
		if got != tc.want || (err != nil) != (tc.want == "") {
			t.Errorf("readPower(%q) = %q, %v", tc.raw, got, err)
		}
	}
}

func TestBrightness(t *testing.T) {
	for _, maximum := range []int{255, 400} {
		dir := t.TempDir()
		write := func(name string, v int) {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(strconv.Itoa(v)), 0600); err != nil {
				t.Fatal(err)
			}
		}
		write("max_brightness", maximum)
		for p := 1; p <= 100; p++ {
			raw, err := rawValue(p, maximum)
			if err != nil || raw < 1 || raw > maximum {
				t.Fatalf("invalid value %d for %d", raw, p)
			}
			write("brightness", raw)
			got, _, err := brightness(dir)
			if err != nil || got != p {
				t.Fatalf("round trip %d -> %d: %v", p, got, err)
			}
		}
		write("max_brightness", 0)
		if _, _, err := brightness(dir); err == nil {
			t.Fatal("zero maximum")
		}
	}
	for _, p := range []int{-1, 0, 101} {
		if _, err := rawValue(p, 400); err == nil {
			t.Fatal(p)
		}
	}
}
