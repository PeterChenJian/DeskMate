package main

import (
	"deskmate/internal/work"
	"embed"
	"image/color"
	"time"

	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	author     = "PeterChenJian"
	contact    = "peter.chen@30tech.net"
	projectURL = "https://github.com/PeterChenJian/DeskMate"
)

// Include all platform implementations so the fingerprint is independent of
// the build host, target architecture, compiler flags and build timestamp.
//
//go:embed *.go internal/work/*.go go.mod go.sum scene.kage languages.json VERSION version.properties
var sources embed.FS

var identity = func() work.Manifest {
	m, err := work.Compute(sources)
	if err != nil {
		panic(err)
	}
	return m
}()

var aboutButton = button{"about", 731, 348, 340, 36}
var aboutClose = button{"close", 877, 29, 38, 38}

func (g *widget) drawAbout(ui canvas) {
	vector.FillRect(ui.dst, 0, 0, float32(ui.dst.Bounds().Dx()), float32(ui.dst.Bounds().Dy()), color.NRGBA{0, 0, 0, 165}, false)
	ui.round(176, 14, 758, 391, 23, 0x44465a)
	ui.round(177, 15, 756, 389, 22, 0x1d1f2c)
	ui.blit(g.brand, 201, 31, 34, 34, 1)
	ui.left(g.t["about"], 249, 48, 21, 270, white)
	ui.right(projectURL, 860, 48, 13, 326, purple)
	if aboutClose.contains(g) {
		aboutClose.fill(ui, 10, 0x414459)
	}
	glyph(ui, "close", 896, 48, muted)
	stamp := updated
	if d, err := time.Parse(time.RFC3339, updated); err == nil {
		stamp = d.Local().Format("2006-01-02 15:04 MST")
	}
	rows := [][2]string{
		{"author", author},
		{"description", g.t["summary"]},
		{"version", "v" + version},
		{"updated", stamp},
		{"email", contact},
		{"copyright", "© 2026 " + author + "  ·  " + g.t["terms"]},
		{"workID", identity.WorkID},
		{"fingerprint", "SHA-256"},
	}
	for i, row := range rows {
		y := 96 + float64(i*35)
		ui.line(202, y-18, 907, y-18, 1, 0x323445)
		ui.left(g.t[row[0]], 205, y, 14, 154, muted)
		ink := white
		if i == 0 || i == 4 || i == 7 {
			ink = purple
		}
		ui.left(row[1], 375, y, 16, 530, ink)
	}
	ui.round(201, 357, 707, 32, 8, 0x131521)
	ui.label(identity.SourceSHA256[:16], 555, 373, 18, 680, 0xbce7df)
}
