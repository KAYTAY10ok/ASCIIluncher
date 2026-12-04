package art

import (
	"math"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/render"
)

// Sprite is an image converted to ASCII at a fixed size. Phases holds the
// same picture shifted right by 0, 1/n, 2/n ... of a cell, so motion in a
// terminal advances in fractions of a character instead of whole jumps.
type Sprite struct {
	Phases     []*render.Grid
	W, H       int
	TipX, TipY float64 // fingertip, in cells, for phase 0
}

// SpriteStyle controls how shading becomes colour.
type SpriteStyle struct {
	Tint      render.RGB // colour of the brightest parts
	Floor     float64    // brightness of the darkest parts (0..1)
	Gamma     float64
	CharFloor float64 // lowest density-ramp position inside the shape
}

// MakeSprite converts r so that it is rows cells tall. aspect is the cell
// height/width ratio. pointsRight tells where the fingertip is.
func MakeSprite(r *Raster, rows int, aspect float64, phases int, st SpriteStyle, pointsRight bool) *Sprite {
	if rows < 1 {
		rows = 1
	}
	if phases < 1 {
		phases = 1
	}
	pxRow := float64(r.H) / float64(rows)
	pxCol := pxRow / aspect
	cols := int(math.Ceil(float64(r.W)/pxCol)) + 1
	s := &Sprite{W: cols, H: rows}
	for p := 0; p < phases; p++ {
		shift := float64(p) / float64(phases)
		g := render.NewGrid(cols, rows)
		var cov [render.Subs]float64
		for y := 0; y < rows; y++ {
			for x := 0; x < cols; x++ {
				x0 := (float64(x) - shift) * pxCol
				y0 := float64(y) * pxRow
				var wsum, lsum float64
				var cr, cg, cb float64
				for sy := 0; sy < render.SubY; sy++ {
					for sx := 0; sx < render.SubX; sx++ {
						ax0 := x0 + float64(sx)*pxCol/render.SubX
						ay0 := y0 + float64(sy)*pxRow/render.SubY
						c, l, col := r.Area(ax0, ay0, ax0+pxCol/render.SubX, ay0+pxRow/render.SubY)
						cov[sy*render.SubX+sx] = c
						wsum += c
						lsum += c * l
						cr += c * float64(col.R)
						cg += c * float64(col.G)
						cb += c * float64(col.B)
					}
				}
				if wsum <= 0 {
					continue
				}
				luma := lsum / wsum
				// Characters stay fairly dense everywhere so the silhouette
				// reads clearly; the colour carries most of the shading.
				ch := render.PickChar(&cov, st.CharFloor+(1-st.CharFloor)*luma)
				if ch == 0 {
					continue
				}
				total := wsum / render.Subs
				shade := math.Pow(math.Max(luma, 0), st.Gamma)
				bright := st.Floor + (1-st.Floor)*shade
				bright *= 0.55 + 0.45*math.Min(1, total*1.25)
				g.Set(x, y, ch, st.Tint.Scale(bright))
			}
		}
		s.Phases = append(s.Phases, g)
	}
	s.TipX, s.TipY = fingertip(r, pointsRight)
	s.TipX /= pxCol
	s.TipY /= pxRow
	return s
}

// fingertip finds the extreme opaque column on the pointing side and the
// alpha-weighted mean row of the few columns behind it (pixel units).
func fingertip(r *Raster, pointsRight bool) (float64, float64) {
	colHas := func(x int) bool {
		for y := 0; y < r.H; y++ {
			if r.A[y*r.W+x] > 0.5 {
				return true
			}
		}
		return false
	}
	tip := 0
	if pointsRight {
		for x := r.W - 1; x >= 0; x-- {
			if colHas(x) {
				tip = x
				break
			}
		}
	} else {
		for x := 0; x < r.W; x++ {
			if colHas(x) {
				tip = x
				break
			}
		}
	}
	span := r.W / 60
	if span < 2 {
		span = 2
	}
	var sy, sw float64
	for d := 0; d <= span; d++ {
		x := tip - d
		if !pointsRight {
			x = tip + d
		}
		if x < 0 || x >= r.W {
			continue
		}
		for y := 0; y < r.H; y++ {
			a := float64(r.A[y*r.W+x])
			sy += a * (float64(y) + 0.5)
			sw += a
		}
	}
	ty := float64(r.H) / 2
	if sw > 0 {
		ty = sy / sw
	}
	tx := float64(tip)
	if pointsRight {
		tx++
	}
	return tx, ty
}
