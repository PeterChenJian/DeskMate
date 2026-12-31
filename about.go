package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"fmt"
	"image/color"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	author     = "PeterChenJian"
	contact    = "peter.chen@30tech.net"
	workID     = "DM-001"
	projectURL = "https://github.com/PeterChenJian/DeskMate"
)

// Include all platform implementations so the fingerprint is independent of
// the build host, target architecture, compiler flags and build timestamp.
//
//go:embed *.go go.mod go.sum scene.kage languages.json VERSION
var sources embed.FS

func sourceFingerprint() string {
	h := sha256.New()
	files, err := sources.ReadDir(".")
	if err != nil {
		panic(err)
	}
	for _, f := range files {
		name := f.Name()
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := sources.ReadFile(name)
		if err != nil {
			panic(err)
		}
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
		fmt.Fprintf(h, "%s\x00%d\x00", name, len(data))
		h.Write(data)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

var fingerprint = sourceFingerprint()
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
		{"workID", workID},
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
	ui.label(fingerprint, 555, 373, 16, 680, 0xbce7df)
}
