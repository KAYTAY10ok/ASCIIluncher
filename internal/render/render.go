// Package render holds the character grid that every animation frame is
// made of, plus the helpers that turn coverage and shading into ASCII.
package render

import "math"

// RGB is a 24-bit colour.
type RGB struct{ R, G, B uint8 }

// Hex parses "#rrggbb" (falls back to grey on malformed input).
func Hex(s string) RGB {
	if len(s) == 7 && s[0] == '#' {
		var v [3]uint8
		for i := 0; i < 3; i++ {
			v[i] = uint8(hexDigit(s[1+2*i])<<4 | hexDigit(s[2+2*i]))
		}
		return RGB{v[0], v[1], v[2]}
	}
	return RGB{200, 200, 200}
}

func hexDigit(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return 0
}

// Scale multiplies a colour by f (clamped).
func (c RGB) Scale(f float64) RGB {
	return RGB{clamp8(float64(c.R) * f), clamp8(float64(c.G) * f), clamp8(float64(c.B) * f)}
}

// Mix blends c towards o by t in [0,1].
func (c RGB) Mix(o RGB, t float64) RGB {
	return RGB{
		clamp8(float64(c.R) + (float64(o.R)-float64(c.R))*t),
		clamp8(float64(c.G) + (float64(o.G)-float64(c.G))*t),
		clamp8(float64(c.B) + (float64(o.B)-float64(c.B))*t),
	}
}

// Luma returns perceived brightness in [0,1].
func (c RGB) Luma() float64 {
	return (0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)) / 255
}

func clamp8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}

// Cell is one character of a frame. Ch == 0 means "nothing here" (the layer
// below, or the background, shows through).
type Cell struct {
	Ch byte
	FG RGB
}

// Grid is a rectangle of cells.
type Grid struct {
	W, H  int
	Cells []Cell
}

// NewGrid allocates an empty grid.
func NewGrid(w, h int) *Grid {
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return &Grid{W: w, H: h, Cells: make([]Cell, w*h)}
}

// At returns a pointer to the cell at x,y or nil when out of range.
func (g *Grid) At(x, y int) *Cell {
	if x < 0 || y < 0 || x >= g.W || y >= g.H {
		return nil
	}
	return &g.Cells[y*g.W+x]
}

// Set writes a cell when in range.
func (g *Grid) Set(x, y int, ch byte, fg RGB) {
	if c := g.At(x, y); c != nil {
		c.Ch, c.FG = ch, fg
	}
}

// Text writes a string starting at x,y.
func (g *Grid) Text(x, y int, s string, fg RGB) {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' {
			g.Set(x+i, y, s[i], fg)
		}
	}
}

// Clear empties every cell.
func (g *Grid) Clear() {
	for i := range g.Cells {
		g.Cells[i] = Cell{}
	}
}

// Clone copies the grid.
func (g *Grid) Clone() *Grid {
	c := &Grid{W: g.W, H: g.H, Cells: make([]Cell, len(g.Cells))}
	copy(c.Cells, g.Cells)
	return c
}

// Blit draws src onto g with its top-left corner at (ox, oy); empty source
// cells are transparent.
func (g *Grid) Blit(src *Grid, ox, oy int) {
	for y := 0; y < src.H; y++ {
		gy := y + oy
		if gy < 0 || gy >= g.H {
			continue
		}
		for x := 0; x < src.W; x++ {
			gx := x + ox
			if gx < 0 || gx >= g.W {
				continue
			}
			s := src.Cells[y*src.W+x]
			if s.Ch != 0 {
				g.Cells[gy*g.W+gx] = s
			}
		}
	}
}

// Layer is a grid placed on the canvas. X and Y are in cells and may be
// fractional: the native overlay draws them at sub-cell pixel offsets, the
// terminal rounds them.
type Layer struct {
	Grid *Grid
	X, Y float64
	// EdgeFade, when > 0, dims the layer over that many cells next to the
	// canvas' left and right edges, so things entering from outside (the
	// arms) emerge from the dark instead of being cut off.
	EdgeFade float64
}

// EdgeFactor is the brightness multiplier at horizontal position x (in
// cells, may be fractional) of a canvas w cells wide.
func EdgeFactor(x float64, w int, fade float64) float64 {
	if fade <= 0 {
		return 1
	}
	d := math.Min(x, float64(w)-x) / fade
	if d >= 1 {
		return 1
	}
	if d <= 0 {
		return 0
	}
	return d * d * (3 - 2*d)
}

// Frame is everything needed to draw one moment of the animation.
type Frame struct {
	W, H    int
	Layers  []Layer
	Opacity float64 // whole-window opacity (overlay only), 0..1
}

// Flatten composes the layers into one grid (used by the terminal).
func (f *Frame) Flatten(dst *Grid) {
	dst.Clear()
	for _, l := range f.Layers {
		ox, oy := int(math.Round(l.X)), int(math.Round(l.Y))
		if l.EdgeFade <= 0 {
			dst.Blit(l.Grid, ox, oy)
			continue
		}
		for y := 0; y < l.Grid.H; y++ {
			gy := y + oy
			if gy < 0 || gy >= dst.H {
				continue
			}
			for x := 0; x < l.Grid.W; x++ {
				gx := x + ox
				if gx < 0 || gx >= dst.W {
					continue
				}
				c := l.Grid.Cells[y*l.Grid.W+x]
				if c.Ch == 0 {
					continue
				}
				k := EdgeFactor(float64(gx)+0.5, dst.W, l.EdgeFade)
				if k < 0.12 {
					continue
				}
				c.FG = c.FG.Scale(k)
				dst.Cells[gy*dst.W+gx] = c
			}
		}
	}
}

// HexString formats the colour as "#RRGGBB".
func (c RGB) HexString() string {
	const digits = "0123456789ABCDEF"
	b := []byte{'#', 0, 0, 0, 0, 0, 0}
	for i, v := range []uint8{c.R, c.G, c.B} {
		b[1+2*i] = digits[v>>4]
		b[2+2*i] = digits[v&15]
	}
	return string(b)
}
