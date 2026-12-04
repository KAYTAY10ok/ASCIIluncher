package art

import (
	"math"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/render"
)

// Logo is a flat logo extruded into a thin slab that can spin around the
// vertical axis, rendered by ray marching each character's sub-samples.
type Logo struct {
	r     *Raster
	depth float64 // half thickness, in logo half-widths
}

// Pose describes the logo for one frame.
type Pose struct {
	Angle  float64 // rotation around the vertical axis, radians (0 = facing)
	Scale  float64 // 1 = fills its box
	Bright float64 // colour multiplier (1 = normal)
	Shine  float64 // position of a diagonal glint across the face; <= -2 disables
	Glow   float64 // strength of the dotted halo around the silhouette
}

// NewLogo prepares a logo for rendering.
func NewLogo(r *Raster) *Logo {
	return &Logo{r: r, depth: 0.085}
}

var (
	lightDir = norm3(-0.38, -0.52, 0.76) // from the upper left, in front
	halfVec  = norm3(lightDir[0], lightDir[1], lightDir[2]+1)
)

func norm3(x, y, z float64) [3]float64 {
	l := math.Sqrt(x*x + y*y + z*z)
	return [3]float64{x / l, y / l, z / l}
}

// alpha samples the logo mask at object coordinates u,v in [-1,1].
func (l *Logo) alpha(u, v float64) (float64, [3]float64) {
	x := (u + 1) * 0.5 * float64(l.r.W)
	y := (v + 1) * 0.5 * float64(l.r.H)
	return l.r.Bilinear(x, y)
}

// Render draws the logo centred on (cx, cy) (cells) into g. halfW and halfH
// are the box half-size in columns and rows.
func (l *Logo) Render(g *render.Grid, cx, cy, halfW, halfH float64, p Pose) {
	scale := p.Scale
	if scale <= 0.01 {
		return
	}
	cosA, sinA := math.Cos(p.Angle), math.Sin(p.Angle)
	d := l.depth
	x0 := int(math.Floor(cx - halfW*scale - 1))
	x1 := int(math.Ceil(cx + halfW*scale + 1))
	y0 := int(math.Floor(cy - halfH*scale - 1))
	y1 := int(math.Ceil(cy + halfH*scale + 1))
	var cov [render.Subs]float64
	for gy := y0; gy <= y1; gy++ {
		if gy < 0 || gy >= g.H {
			continue
		}
		for gx := x0; gx <= x1; gx++ {
			if gx < 0 || gx >= g.W {
				continue
			}
			var hits int
			var shadeSum, rs, gs, bs float64
			for sy := 0; sy < render.SubY; sy++ {
				for sx := 0; sx < render.SubX; sx++ {
					X := (float64(gx) + (float64(sx)+0.5)/render.SubX - cx) / (halfW * scale)
					Y := (float64(gy) + (float64(sy)+0.5)/render.SubY - cy) / (halfH * scale)
					hit, shade, col := l.trace(X, Y, cosA, sinA, d, p.Shine)
					i := sy*render.SubX + sx
					if !hit {
						cov[i] = 0
						continue
					}
					cov[i] = 1
					hits++
					shadeSum += shade
					rs += col[0]
					gs += col[1]
					bs += col[2]
				}
			}
			if hits == 0 {
				continue
			}
			n := float64(hits)
			ch := render.PickChar(&cov, shadeSum/n)
			if ch == 0 {
				continue
			}
			b := p.Bright
			if b == 0 {
				b = 1
			}
			c := render.RGB{R: unit8(rs / n * b), G: unit8(gs / n * b), B: unit8(bs / n * b)}
			g.Set(gx, gy, ch, c)
		}
	}
	if p.Glow > 0 {
		l.halo(g, x0, y0, x1, y1, p.Glow)
	}
}

// trace follows the view ray through (X, Y) (object units, orthographic,
// looking down -z) and returns the lit colour of the first surface hit.
func (l *Logo) trace(X, Y, c, s, d, shine float64) (bool, float64, [3]float64) {
	if Y < -1 || Y > 1 {
		return false, 0, [3]float64{}
	}
	// object coords along the ray: u = X c - t s ; z = X s + t c
	lo, hi := math.Inf(-1), math.Inf(1)
	if math.Abs(c) > 1e-6 {
		a, b := (-d-X*s)/c, (d-X*s)/c
		lo, hi = math.Min(a, b), math.Max(a, b)
	} else if math.Abs(X*s) > d {
		return false, 0, [3]float64{}
	}
	if math.Abs(s) > 1e-6 {
		a, b := (X*c-1)/s, (X*c+1)/s
		lo, hi = math.Max(lo, math.Min(a, b)), math.Min(hi, math.Max(a, b))
	} else if math.Abs(X*c) > 1 {
		return false, 0, [3]float64{}
	}
	if !(lo <= hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) {
		return false, 0, [3]float64{}
	}
	du := math.Abs((hi - lo) * s)
	steps := int(du*float64(l.r.W)*0.5) + 1
	if steps > 96 {
		steps = 96
	}
	prev := hi
	for k := 0; k <= steps; k++ {
		t := hi - (hi-lo)*float64(k)/float64(steps)
		u := X*c - t*s
		a, col := l.alpha(u, Y)
		if a < 0.5 {
			prev = t
			continue
		}
		if k == 0 {
			// Entered through a flat face (front or back).
			z := X*s + t*c
			sign := 1.0
			if z < 0 {
				sign = -1
			}
			n := [3]float64{sign * s, 0, sign * c}
			sh, out := l.shadeFace(n, col, u, Y, shine)
			return true, sh, out
		}
		// Side wall: refine the crossing, then light with the mask gradient.
		tin, tout := t, prev
		for it := 0; it < 5; it++ {
			mid := (tin + tout) / 2
			if am, _ := l.alpha(X*c-mid*s, Y); am >= 0.5 {
				tin = mid
			} else {
				tout = mid
			}
		}
		u = X*c - tin*s
		e := 1.5 / float64(l.r.W)
		ax1, _ := l.alpha(u+e, Y)
		ax0, _ := l.alpha(u-e, Y)
		ay1, _ := l.alpha(u, Y+e)
		ay0, _ := l.alpha(u, Y-e)
		gx, gy := ax0-ax1, ay0-ay1 // outward = towards decreasing alpha
		gl := math.Hypot(gx, gy)
		if gl < 1e-9 {
			gx, gl = 1, 1
		}
		nx, ny := gx/gl, gy/gl
		n := [3]float64{nx * c, ny, -nx * s}
		_, col = l.alpha(u, Y)
		sh, lit := shade(n, 0.5, 0.45)
		return true, sh * 0.8, [3]float64{col[0] * lit, col[1] * lit, col[2] * lit}
	}
	return false, 0, [3]float64{}
}

func (l *Logo) shadeFace(n [3]float64, col [3]float64, u, v, shine float64) (float64, [3]float64) {
	sh, lit := shade(n, 1, 0.35)
	out := [3]float64{col[0] * lit, col[1] * lit, col[2] * lit}
	if shine > -2 {
		dist := math.Abs((u+v)*0.5 - shine)
		if dist < 0.16 {
			k := (1 - dist/0.16)
			k = k * k * 0.75
			for i := range out {
				out[i] += (1 - out[i]) * k
			}
			sh += (1 - sh) * k
		}
	}
	return sh, out
}

// shade returns a ramp position and a colour multiplier for normal n.
func shade(n [3]float64, albedo, ambient float64) (float64, float64) {
	diff := math.Max(0, n[0]*lightDir[0]+n[1]*lightDir[1]+n[2]*lightDir[2])
	spec := math.Pow(math.Max(0, n[0]*halfVec[0]+n[1]*halfVec[1]+n[2]*halfVec[2]), 28)
	lit := albedo * (ambient + (1-ambient)*diff*1.05)
	lit += spec * 0.55
	sh := 0.25 + 0.75*math.Min(1, ambient*0.6+diff*0.85+spec)
	return math.Min(1, sh), lit
}

// halo sprinkles faint dots around the silhouette.
func (l *Logo) halo(g *render.Grid, x0, y0, x1, y1 int, strength float64) {
	type pt struct {
		x, y int
		c    render.RGB
	}
	var add []pt
	for y := y0 - 1; y <= y1+1; y++ {
		for x := x0 - 1; x <= x1+1; x++ {
			c := g.At(x, y)
			if c == nil || c.Ch != 0 {
				continue
			}
			var near *render.Cell
			best := 99
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					n := g.At(x+dx, y+dy)
					if n != nil && n.Ch != 0 && n.Ch != '.' {
						dd := dx*dx + 4*dy*dy
						if dd < best {
							best, near = dd, n
						}
					}
				}
			}
			if near == nil {
				continue
			}
			f := strength * 0.42 / (1 + 0.35*float64(best))
			add = append(add, pt{x, y, near.FG.Scale(f)})
		}
	}
	for _, p := range add {
		g.Set(p.x, p.y, '.', p.c)
	}
}

func unit8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return uint8(v*255 + 0.5)
}
