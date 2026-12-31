package main

import (
	e "github.com/hajimehoshi/ebiten/v2"
	txt "github.com/hajimehoshi/ebiten/v2/text/v2"
)

// UI geometry and hit testing use points. Rasterize directly into the
// backing pixels, leaving the clock and full-screen scenes in their own units.
type canvas struct {
	dst      *e.Image
	renderer *renderer
	scale    float64
}

func (g *renderer) canvas(dst *e.Image) canvas {
	return canvas{dst, g, float64(dst.Bounds().Dx()) / 1110}
}
func (u canvas) round(x, y, w, h, r float32, c int) {
	k := float32(u.scale)
	round(u.dst, x*k, y*k, w*k, h*k, r*k, c)
}
func (u canvas) dot(x, y, r float64, c int) { k := u.scale; dot(u.dst, x*k, y*k, r*k, c) }
func (u canvas) line(x, y, a, b, w float64, c int) {
	k := u.scale
	line(u.dst, x*k, y*k, a*k, b*k, w*k, c)
}
func (u canvas) blit(img *e.Image, x, y, w, h, alpha float64) {
	k := u.scale
	blit(u.dst, img, x*k, y*k, w*k, h*k, alpha)
}
func (u canvas) text(s string, x, y, size, limit float64, c int, align txt.Align) {
	k := u.scale
	u.renderer.textAt(u.dst, s, x*k, y*k, size*k, limit*k, c, align)
}
func (u canvas) label(s string, x, y, size, limit float64, c int) {
	u.text(s, x, y, size, limit, c, txt.AlignCenter)
}
func (u canvas) left(s string, x, y, size, limit float64, c int) {
	u.text(s, x, y, size, limit, c, txt.AlignStart)
}
func (u canvas) right(s string, x, y, size, limit float64, c int) {
	u.text(s, x, y, size, limit, c, txt.AlignEnd)
}
