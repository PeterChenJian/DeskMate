package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestVerifyBrightness(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "brightness")
	fixture(t, file, "10")
	if verifyBacklight(dir, 40, func() error { return nil }) == nil {
		t.Fatal("ignored write accepted")
	}
	if verifyBacklight(dir, 10, func() error { return errors.New("denied") }) == nil {
		t.Fatal("failed write accepted")
	}
	if err := verifyBacklight(dir, 40, func() error { return os.WriteFile(file, []byte("40"), 0600) }); err != nil {
		t.Fatal(err)
	}
}
