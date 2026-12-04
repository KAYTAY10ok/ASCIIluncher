// Package art turns the PNG artwork into ASCII: flat sprites for the hands
// and a ray-marched, extruded, spinning logo.
package art

import (
	"image"
	"image/color"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/render"
)

// Raster is an image converted to float planes, with summed-area tables so
// any rectangle can be averaged in O(1) when sampling cells.
type Raster struct {
	W, H int
	A    []float32 // alpha 0..1
	R    []float32 // straight (un-premultiplied) colour 0..1
	G    []float32
	B    []float32
	// summed-area tables (W+1)*(H+1): alpha, alpha*luma, alpha*r/g/b
	satA, satL, satR, satG, satB []float64
}

// NewRaster converts img. maxSide > 0 downsamples (box filter) so that the
// longest side is at most maxSide pixels.
func NewRaster(img image.Image, maxSide int) *Raster {
	b := img.Bounds()
	sw, sh := b.Dx(), b.Dy()
	f := 1
	if maxSide > 0 {
		for (sw/f > maxSide || sh/f > maxSide) && f < 64 {
			f++
		}
	}
	w, h := sw/f, sh/f
	r := &Raster{W: w, H: h,
		A: make([]float32, w*h), R: make([]float32, w*h), G: make([]float32, w*h), B: make([]float32, w*h)}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var sa, sr, sg, sb float64
			for yy := 0; yy < f; yy++ {
				for xx := 0; xx < f; xx++ {
					c := color.NRGBA64Model.Convert(img.At(b.Min.X+x*f+xx, b.Min.Y+y*f+yy)).(color.NRGBA64)
					a := float64(c.A) / 65535
					sa += a
					sr += a * float64(c.R) / 65535
					sg += a * float64(c.G) / 65535
					sb += a * float64(c.B) / 65535
				}
			}
			i := y*w + x
			n := float64(f * f)
			r.A[i] = float32(sa / n)
			if sa > 0 {
				r.R[i], r.G[i], r.B[i] = float32(sr/sa), float32(sg/sa), float32(sb/sa)
			}
		}
	}
	r.buildSAT()
	return r
}

func (r *Raster) buildSAT() {
	w, h := r.W+1, r.H+1
	r.satA = make([]float64, w*h)
	r.satL = make([]float64, w*h)
	r.satR = make([]float64, w*h)
	r.satG = make([]float64, w*h)
	r.satB = make([]float64, w*h)
	for y := 1; y < h; y++ {
		var ra, rl, rr, rg, rb float64
		for x := 1; x < w; x++ {
			i := (y-1)*r.W + (x - 1)
			a := float64(r.A[i])
			ra += a
			rl += a * (0.2126*float64(r.R[i]) + 0.7152*float64(r.G[i]) + 0.0722*float64(r.B[i]))
			rr += a * float64(r.R[i])
			rg += a * float64(r.G[i])
			rb += a * float64(r.B[i])
			j := y*w + x
			k := (y-1)*w + x
			r.satA[j] = r.satA[k] + ra
			r.satL[j] = r.satL[k] + rl
			r.satR[j] = r.satR[k] + rr
			r.satG[j] = r.satG[k] + rg
			r.satB[j] = r.satB[k] + rb
		}
	}
}

// boxSum integrates a summed-area table over [x0,x1)x[y0,y1) with
// fractional edges handled by bilinear interpolation of the table.
func (r *Raster) boxSum(sat []float64, x0, y0, x1, y1 float64) float64 {
	return r.satAt(sat, x1, y1) - r.satAt(sat, x0, y1) - r.satAt(sat, x1, y0) + r.satAt(sat, x0, y0)
}

func (r *Raster) satAt(sat []float64, x, y float64) float64 {
	if x <= 0 || y <= 0 {
		return 0
	}
	if x > float64(r.W) {
		x = float64(r.W)
	}
	if y > float64(r.H) {
		y = float64(r.H)
	}
	w := r.W + 1
	ix, iy := int(x), int(y)
	fx, fy := x-float64(ix), y-float64(iy)
	ix1, iy1 := ix+1, iy+1
	if ix1 > r.W {
		ix1 = r.W
	}
	if iy1 > r.H {
		iy1 = r.H
	}
	a := sat[iy*w+ix]*(1-fx) + sat[iy*w+ix1]*fx
	b := sat[iy1*w+ix]*(1-fx) + sat[iy1*w+ix1]*fx
	return a*(1-fy) + b*fy
}

// Area returns mean alpha, alpha-weighted mean luma and colour over a
// rectangle in pixel coordinates.
func (r *Raster) Area(x0, y0, x1, y1 float64) (cov, luma float64, c render.RGB) {
	area := (x1 - x0) * (y1 - y0)
	if area <= 0 {
		return 0, 0, render.RGB{}
	}
	sa := r.boxSum(r.satA, x0, y0, x1, y1)
	if sa <= 1e-9 {
		return 0, 0, render.RGB{}
	}
	cov = sa / area
	luma = r.boxSum(r.satL, x0, y0, x1, y1) / sa
	c = render.RGB{
		R: to8(r.boxSum(r.satR, x0, y0, x1, y1) / sa),
		G: to8(r.boxSum(r.satG, x0, y0, x1, y1) / sa),
		B: to8(r.boxSum(r.satB, x0, y0, x1, y1) / sa),
	}
	return
}

// Bilinear samples alpha and colour at a fractional pixel position.
func (r *Raster) Bilinear(x, y float64) (a float64, c [3]float64) {
	x -= 0.5
	y -= 0.5
	ix, iy := int(floor(x)), int(floor(y))
	fx, fy := x-float64(ix), y-float64(iy)
	var wsum float64
	for dy := 0; dy < 2; dy++ {
		for dx := 0; dx < 2; dx++ {
			px, py := ix+dx, iy+dy
			wgt := (1 - fx) * (1 - fy)
			if dx == 1 {
				wgt = fx * (1 - fy)
			}
			if dy == 1 {
				wgt = (1 - fx) * fy
				if dx == 1 {
					wgt = fx * fy
				}
			}
			if px < 0 || py < 0 || px >= r.W || py >= r.H {
				continue
			}
			i := py*r.W + px
			pa := float64(r.A[i]) * wgt
			a += pa
			c[0] += pa * float64(r.R[i])
			c[1] += pa * float64(r.G[i])
			c[2] += pa * float64(r.B[i])
			wsum += wgt
		}
	}
	if a > 0 {
		c[0] /= a
		c[1] /= a
		c[2] /= a
	}
	return a, c
}

func floor(v float64) float64 {
	i := float64(int(v))
	if v < 0 && i != v {
		return i - 1
	}
	return i
}

func to8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return uint8(v*255 + 0.5)
}
