package main

import (
	"image"
	"image/color"
	"math"

	e "github.com/hajimehoshi/ebiten/v2"
)

func quad(out []uint32, k, stride uint32) {
	out[0], out[1], out[2] = k, k+1, k+stride
	out[3], out[4], out[5] = k+1, k+stride+1, k+stride
}

const sections, rows = 40, 16

// Sample the cutout before upload. Both flanks meet along the actual
// dorsal and ventral outlines, including when the fish faces the camera.
type contour [sections + 1]struct{ top, bottom float64 }

func outline(img image.Image) contour {
	var c contour
	b := img.Bounds()
	for i := range c {
		x := b.Min.X + min(b.Dx()-1, b.Dx()*i/sections)
		lo, hi := b.Max.Y, b.Min.Y
		for y := b.Min.Y; y < b.Max.Y; y++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a > 0x8000 {
				lo = min(lo, y)
				hi = max(hi, y+1)
			}
		}
		if hi > lo {
			c[i].top = float64(lo-b.Min.Y) / float64(b.Dy())
			c[i].bottom = float64(hi-b.Min.Y) / float64(b.Dy())
		}
	}
	return c
}

// Each longitudinal section has two rounded flanks. Bending the spine in
// depth changes the silhouette as well as the foreshortening of the tail.
func (g *tankView) drawFish(f fish, t float64) {
	profile := g.outlines[f.species]
	const stride = rows + 1
	img := g.sprite(f.species)
	w, h := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	length := g.scale * f.width * (.72 + .35*f.z)
	side, front := math.Sincos(f.yaw)
	pitch, level := math.Sincos(f.pitch)
	thickness := .108
	if f.species == "arowana" {
		thickness = .081
	}
	var vs [(sections + 1) * stride * 2]e.Vertex
	var ix [sections * rows * 12]uint32
	n := 0
	for i := 0; i <= sections; i++ {
		u := float64(i) / sections
		tail := (1 - u) * (1 - u)
		sweep := math.Sin(f.phase+5.4*u) * tail * f.beat
		bend := .13*sweep + .15*tail*front
		radius := (1 - smooth(.83, .955, u)) * thickness * math.Sqrt(max(0, 1-math.Pow((u-.61)/.39, 2)))
		axial := (u - .5) * (1 - .13*math.Abs(sweep))
		for flank := range 2 {
			if flank == 0 && math.Abs(front) < .34 {
				continue
			}
			normal := math.Copysign(1, side) * float64(2*flank-1)
			base := (2*i + flank) * stride
			for j := 0; j <= rows; j++ {
				v := float64(j) / rows
				curve := math.Sqrt(max(0, 4*v*(1-v)))
				edge := profile[i]
				skin := normal * radius * curve
				if u > .22 && edge.bottom > edge.top {
					v = edge.top + v*(edge.bottom-edge.top)
				}
				x := axial*level - (v-.5)*h/w*pitch
				z := x*front + (bend+skin)*side
				scale := length * (1 + .11*z)
				dx := (x*side - (bend+skin)*front) * scale
				dy := ((v-.5)*h/w*level + axial*pitch + .036*sweep + .018*skin*math.Sin(t+u)) * scale
				// Moving highlights follow the upper flank. Distant fish lose warm
				// colors first as more water separates them from the front glass.
				shine := math.Exp(-math.Pow((v-.32+.075*math.Sin(7*u+t*2))*7, 2))
				l := .65 + .32*curve + .28*shine - .18*v + .09*math.Sin(13*u+f.x*.045-t*1.72)
				if flank == 0 {
					l *= .83
				}
				vs[base+j] = e.Vertex{DstX: float32(f.x*g.sx + dx), DstY: float32(f.y*g.sy + dy), SrcX: float32(u * w), SrcY: float32(v * h),
					ColorR: g.lamp.R() * float32(l*(.64+.47*f.z)), ColorG: g.lamp.G() * float32(l*(.85+.24*f.z)), ColorB: g.lamp.B() * float32(l*1.08), ColorA: 1}
			}
		}
	}
	// Draw sections from tail to nose when approaching the glass.
	for idx := range sections {
		i := idx
		if front < 0 {
			i = sections - 1 - idx
		}
		for flank := range 2 {
			if (math.Abs(front) < .34 || i < sections/5) && flank == 0 {
				continue
			}
			for j := range rows {
				k := (i*2+flank)*stride + j

				quad(ix[n:], uint32(k), stride*2)
				n += 6
			}
		}
	}
	g.dst.DrawTriangles32(vs[:], ix[:n], img, &e.DrawTrianglesOptions{Filter: e.FilterLinear})
}

func (g *tankView) shadowMask() *e.Image {
	if g.floorShade == nil {
		m := image.NewRGBA(image.Rect(0, 0, 96, 32))
		for y := range 32 {
			for x := range 96 {
				d := math.Hypot((float64(x)-48)/48, (float64(y)-16)/16)
				m.SetRGBA(x, y, color.RGBA{A: uint8(200 * (1 - smooth(0, 1, d)))})
			}
		}
		g.floorShade = e.NewImageFromImage(m)
	}
	return g.floorShade
}
func (g *tankView) shadow(f fish) {
	w := f.width * (.62 + .86*math.Abs(math.Sin(f.yaw)))
	blit(g.dst, g.shadowMask(), (f.x-w/2)*g.sx, (255+f.z*44)*g.sy, w*g.sx, 21*g.sy, .12+.46*smooth(110, 250, f.y))
}

func (g *tankView) aerate(t float64) {
	var o e.DrawImageOptions
	img := g.sprite("diffuser")
	o.GeoM.Scale(104*g.sx/float64(img.Bounds().Dx()), 295*g.sy/float64(img.Bounds().Dy()))
	o.GeoM.Translate(561*g.sx, 0)
	o.ColorScale = g.lamp
	o.Filter = e.FilterLinear
	g.dst.DrawImage(img, &o)
	bubble := g.sprite("bubble")
	for i := range 84 {
		seed := float64(i) * 2.39996
		size := .5 + .5*math.Sin(seed*7)
		height := math.Mod(t*(58+size*38)+float64(i)*89.7, 251)
		x := 590 + 12*math.Sin(seed) + .041*height*math.Sin(seed+t*1.3) + 2.4*wave(seed*40, t)
		r := (.47 + size*1.72) * (1 + .25*height/251) * g.scale
		blit(g.dst, bubble, x*g.sx-r, (252-height)*g.sy-r, 2*r, 1.83*r, .92*(1-smooth(228, 251, height)))
	}
}
