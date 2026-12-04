package overlay

import (
	"math"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/render"
)

// Glyph atlas: every printable ASCII character rasterised once, as
// coverage masks, then composited by hand each frame (fast, and GDI never
// touches the alpha channel of the window bitmap).
type Atlas struct {
	CW, CH int
	Glyphs [128][]uint8 // coverage masks, CW*CH bytes, indexed by ASCII code
}

// Margins returns the inner padding and the shadow margin, in pixels.
func Margins(scale float64) (pad, shadow int) {
	return int(math.Round(18 * scale)), int(math.Round(22 * scale))
}

func clamp(v float64) float64 { return math.Max(0, math.Min(1, v)) }

// Background pre-computes the panel: a rounded rectangle (anti-aliased
// corners) of the background colour at the chosen opacity, a hairline rim
// like native Windows 11 windows, and a soft shadow underneath. Pixels are
// premultiplied BGRA, as UpdateLayeredWindow expects.
func Background(W, H, shadow int, scale float64, bg render.RGB, alpha float64) []uint32 {
	if alpha <= 0 || alpha > 1 {
		alpha = 0.9
	}
	out := make([]uint32, W*H)
	radius := 12 * scale
	x0, y0 := float64(shadow), float64(shadow)
	x1, y1 := float64(W-shadow), float64(H-shadow)
	sdf := func(px, py float64) float64 {
		qx := math.Max(x0+radius-px, px-(x1-radius))
		qy := math.Max(y0+radius-py, py-(y1-radius))
		return math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - radius
	}
	sigma := float64(shadow) * 0.45
	offY := 4 * scale
	br, bgc, bb := float64(bg.R)/255, float64(bg.G)/255, float64(bg.B)/255
	inside := premul(br, bgc, bb, alpha)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			d := sdf(px, py)
			if d < -2*scale-1 {
				out[y*W+x] = inside // plain panel: skip the edge maths
				continue
			}
			// panel
			cov := clamp(0.5 - d)
			r, g, b, a := br, bgc, bb, alpha*cov
			if d > -1.5*scale && cov > 0 {
				rim := 0.14 + 0.12*(1-py/float64(H)) // brighter towards the top
				r, g, b = mix(r, 1, rim), mix(g, 1, rim), mix(b, 1, rim)
				a = math.Max(a, (0.5+0.5*alpha)*cov)
			}
			// shadow under it
			ds := math.Max(0, sdf(px, py-offY))
			sh := 0.42 * math.Exp(-ds*ds/(2*sigma*sigma))
			if d < 0 {
				sh = 0
			}
			outA := a + sh*(1-a)
			if outA > 0 {
				r, g, b = r*a/outA, g*a/outA, b*a/outA
			}
			out[y*W+x] = premul(r, g, b, outA)
		}
	}
	return out
}

func mix(a, b, t float64) float64 { return a + (b-a)*t }

func premul(r, g, b, a float64) uint32 {
	A := uint32(math.Round(clamp(a) * 255))
	R := uint32(math.Round(clamp(r*a) * 255))
	G := uint32(math.Round(clamp(g*a) * 255))
	B := uint32(math.Round(clamp(b*a) * 255))
	return A<<24 | R<<16 | G<<8 | B
}

// Draw composites every layer's glyphs over the panel, at sub-cell pixel
// positions (that is what makes the hands glide smoothly here).
func Draw(px []uint32, W, H int, f *render.Frame, at *Atlas, origin int) {
	for _, l := range f.Layers {
		g := l.Grid
		lx := origin + int(math.Round(l.X*float64(at.CW)))
		ly := origin + int(math.Round(l.Y*float64(at.CH)))
		for cy := 0; cy < g.H; cy++ {
			oy := ly + cy*at.CH
			if oy+at.CH <= origin || oy >= H-origin {
				continue
			}
			for cx := 0; cx < g.W; cx++ {
				c := g.Cells[cy*g.W+cx]
				if c.Ch < 32 || c.Ch > 126 {
					continue
				}
				gl := at.Glyphs[c.Ch]
				if gl == nil {
					continue
				}
				ox := lx + cx*at.CW
				if ox+at.CW <= origin || ox >= W-origin {
					continue
				}
				fr, fg, fb := uint32(c.FG.R), uint32(c.FG.G), uint32(c.FG.B)
				// edge fade, per pixel column so it stays smooth
				var fade [64]uint32
				faded := l.EdgeFade > 0 && at.CW <= len(fade)
				if faded {
					for x := 0; x < at.CW; x++ {
						cx := float64(ox+x-origin) / float64(at.CW)
						fade[x] = uint32(math.Round(255 * render.EdgeFactor(cx, f.W, l.EdgeFade)))
					}
				}
				for y := 0; y < at.CH; y++ {
					py := oy + y
					if py < origin || py >= H-origin {
						continue
					}
					row := py * W
					for x := 0; x < at.CW; x++ {
						cov := uint32(gl[y*at.CW+x])
						if faded {
							cov = cov * fade[x] / 255
						}
						if cov == 0 {
							continue
						}
						pxX := ox + x
						if pxX < origin || pxX >= W-origin {
							continue
						}
						d := px[row+pxX]
						inv := 255 - cov
						da, dr, dg, db := d>>24, (d>>16)&255, (d>>8)&255, d&255
						na := cov + da*inv/255
						nr := (fr*cov + dr*inv) / 255
						ng := (fg*cov + dg*inv) / 255
						nb := (fb*cov + db*inv) / 255
						px[row+pxX] = na<<24 | nr<<16 | ng<<8 | nb
					}
				}
			}
		}
	}
}
