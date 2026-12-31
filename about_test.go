package main

import (
	"deskmate/internal/work"
	"encoding/hex"
	"os"
	"testing"
)

func TestAbout(t *testing.T) {
	g := widget{prefs: prefs{Page: "tank"}}
	tap := func(x, y int) {
		g.x, g.y = x, y
		if err := g.mouse(true, false); err != nil {
			t.Fatal(err)
		}
		if err := g.mouse(false, true); err != nil {
			t.Fatal(err)
		}
	}
	tap(38, 35)
	if g.menu != "about" {
		t.Fatal("logo did not open About")
	}
	tap(400, 200)
	if g.menu != "about" {
		t.Fatal("click inside closed About")
	}
	tap(896, 48)
	if g.menu != "" {
		t.Fatal("close button")
	}
	tap(929, 35)
	tap(901, 366)
	if g.menu != "about" {
		t.Fatal("language menu did not open About")
	}
	tap(80, 169)
	if g.menu != "" || len(g.food) != 0 {
		t.Fatal("outside click reached aquarium")
	}
}
func TestFingerprint(t *testing.T) {
	disk, err := work.Compute(os.DirFS("."))
	if err != nil {
		t.Fatal(err)
	}
	if b, err := hex.DecodeString(identity.SourceSHA256); err != nil || len(b) != 32 || disk.SourceSHA256 != identity.SourceSHA256 || identity.WorkID != disk.WorkID {
		t.Fatal("invalid source fingerprint")
	}
}
