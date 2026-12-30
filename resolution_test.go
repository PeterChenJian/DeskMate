package main

import (
	"image"
	"testing"
)

func TestSaverScale(t *testing.T) {
	var g widget
	g.saver.scale = 2
	if w, h := g.Layout(2160, 1350); w != 1110 || h != 419 {
		t.Fatal(w, h)
	}
	g.saver.child = true
	for _, tc := range []struct {
		scale float64
		w, h  int
	}{{0, 2160, 1350}, {1.5, 3240, 2025}, {2, 4320, 2700}} {
		g.saver.scale = tc.scale
		if w, h := g.Layout(2160, 1350); w != tc.w || h != tc.h {
			t.Fatal(tc, w, h)
		}
	}
}

func TestSaverPhotos(t *testing.T) {
	for _, name := range []string{"day", "twilight", "night", "partly", "cloud", "fog", "snow", "rain", "storm", "aquarium"} {
		f, err := photos.Open("assets/hd/" + name + ".jpg")
		if err != nil {
			t.Fatal(err)
		}
		c, _, err := image.DecodeConfig(f)
		f.Close()
		if err != nil || c.Width < 3840 || c.Height < 2000 {
			t.Fatal(name, c, err)
		}
	}
}
