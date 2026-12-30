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

// Keep the same vertex budget but place extra columns along the
// arowana's operculum. Sampling and projection must use the same grid.
func fishColumn(species string, i int) float64 {
	if species == "arowana" {
		if i < 24 {
			return .8 * float64(i) / 24
		}
		if i < 36 {
			return .8 + .1*float64(i-24)/12
		}
	}
	return float64(i) / sections
}

// The trailing edge runs from the hinge behind the eye down to the
// pectoral fin. Bend just the cover, leaving the skull and scales still.
func arowanaGill(u, v, opening float64) (lift, slide, shade float64) {
	if u < .805 || u > .906 || v < .19 || v > .53 {
		return 0, 0, 1
	}
	arc := math.Max(0, (.49-v)/.29)
	edge := anatomyBySpecies["arowana"].gill + .044*math.Pow(arc, 1.42)
	d := u - edge
	motion := opening * smooth(.19, .32, v) * (1 - smooth(.46, .53, v))
	flap := motion * smooth(-.015, .002, d) * (1 - smooth(.002, .047, d))
	slit := motion * math.Exp(-math.Pow((d+.006)/.008, 2))
	return .017 * flap, .006 * flap, 1 - .67*slit + .12*flap
}

func outline(img image.Image, species string) contour {
	var c contour
	b := img.Bounds()
	for i := range c {
		x := b.Min.X + min(b.Dx()-1, int(float64(b.Dx())*fishColumn(species, i)))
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
	a := anatomyBySpecies[f.species]
	jaw, gill := f.respiration()
	const stride = rows + 1
	img := g.sprite(f.species)
	profile := g.outlines[f.species]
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
		u := fishColumn(f.species, i)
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
				if f.species == "arowana" && i == sections {
					edge.top, edge.bottom = .17, .23
				}
				if u > .22 && edge.bottom > edge.top {
					v = edge.top + v*(edge.bottom-edge.top)
				}
				// Flex the lower jaw and flare the gill cover behind the eye.
				jawWeight := smooth(a.lip-.105, a.lip, u) * smooth(a.height-.012, a.height+.055, v)
				lipY := (v-.5)*h/w + .034*jaw*jawWeight
				if f.species == "arowana" {
					// Keep the eye on the skull. Open the lip seam in texture space
					// so both flanks, the barbel and the jaw share the head projection.
					seam := a.height + .28*(a.lip-u)
					weight := smooth(.91, .945, u) * smooth(seam-.006, seam+.008, v) * (1 - smooth(.234, .266, v))
					lipY = (v-.5)*h/w + .009*jaw*weight
				}
				var lift, slide, shade float64
				if f.species == "arowana" {
					lift, slide, shade = arowanaGill(u, v, gill)
				} else {
					seam := u - a.gill + .038*math.Sin(v*math.Pi)
					flap := gill * math.Exp(-seam*seam*470) * (1 - smooth(.09, .29, math.Abs(v-.5)))
					lift, slide, shade = .033*flap, .023*flap, 1-.56*flap*math.Exp(-seam*seam*2200)
				}
				skin += normal * lift
				x := (axial-slide)*level - lipY*pitch
				z := x*front + (bend+skin)*side
				scale := length * (1 + .11*z)
				dx := (x*side - (bend+skin)*front) * scale
				dy := (lipY*level + axial*pitch + .036*sweep + .018*skin*math.Sin(t+u)) * scale
				// Moving highlights follow the upper flank. Distant fish lose warm
				// colors first as more water separates them from the front glass.
				shine := math.Exp(-math.Pow((v-.32+.075*math.Sin(7*u+t*2))*7, 2))
				l := .65 + .32*curve + .28*shine - .18*v + .09*math.Sin(13*u+f.x*.045-t*1.72)
				l *= shade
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
	if f.species != "arowana" {
		g.lips(f, jaw)
	}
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

// Buccal intake precedes the outward motion of the operculum.
func (f fish) respiration() (jaw, gill float64) {
	intake := .5 + .5*math.Sin(f.breath)
	pump := .5 + .5*math.Sin(f.breath-1.6)
	jaw = .12 + .42*intake + .52*f.gape
	if f.chew > 0 {
		jaw = .12 + .88*smooth(.06, .28, f.chew)
	}
	return min(1, jaw), .1 + .9*pump
}

func (g *tankView) lips(f fish, jaw float64) {
	mx, my := f.mouth()
	x, y := mx*g.sx, my*g.sy
	size := g.scale * f.length()
	direction := math.Sin(f.yaw)
	dx := direction * size * .056
	gap := jaw * size * .032
	dy := size * .056 * math.Sin(f.pitch)
	// A dark cavity opens between the upper and lower lip.
	line(g.dst, x-dx, y-dy, x, y, gap+.35*g.scale, 0x231317)
	line(g.dst, x-dx, y-dy, x, y+gap*.56, max(.55*g.scale, size*.009), 0x93563f)
	line(g.dst, x-dx*.76, y-dy*.76-gap*.32, x, y-gap*.48, max(.35*g.scale, size*.006), 0xd3aa7a)
}

func (g *tankView) grain(p pellet) {
	if g.grainMask == nil {
		m := image.NewRGBA(image.Rect(0, 0, 64, 64))
		for y := range 64 {
			for x := range 64 {
				u, v := (float64(x)-31.5)/32, (float64(y)-31.5)/32
				if u*u+v*v >= 1 {
					continue
				}
				z := math.Sqrt(1 - u*u - v*v)
				diffuse := max(0., -.43*u-.68*v+.59*z)
				spec := math.Pow(max(0., -.3*u-.39*v+.87*z), 24)
				noise := .92 + .08*math.Sin(float64(37*x+19*y+x*y))
				m.SetRGBA(x, y, color.RGBA{R: uint8(min(255., (88+161*diffuse+60*spec)*noise)), G: uint8((37 + 105*diffuse + 99*spec) * noise), B: uint8((11 + 34*diffuse + 80*spec) * noise), A: 255})
			}
		}
		g.grainMask = e.NewImageFromImage(m)
	}
	r := foodRadius * g.scale
	x, y := p.x*g.sx, p.y*g.sy
	blit(g.dst, g.shadowMask(), x-3*r, 279*g.sy, 6*r, 2*r, .16+.52*smooth(180, 265, p.y))
	blit(g.dst, g.grainMask, x-r, y-r, 2*r, 2*r, 1)
}
