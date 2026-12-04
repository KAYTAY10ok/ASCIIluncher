package anim

import (
	"fmt"
	"math"
	"strings"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/render"
)

// drawHUD adds the small terminal read-outs of the reference artwork: a
// launch log typing itself in the lower left, a dotted waveform in the lower
// right and reticle corners that lock onto the logo when the hands arrive.
func (s *Scene) drawHUD(g *render.Grid, sec, pa, ph, pe float64) {
	col := s.opt.HUDColor
	dim := col.Scale(0.62)
	name := s.opt.AppName
	if name == "" {
		name = "app"
	}
	lines := []string{
		"asciilauncher // launch sequence",
		"",
		fmt.Sprintf("> target ..... %s", strings.ToLower(name)),
	}
	for _, d := range s.opt.Detail {
		lines = append(lines, "> "+d)
	}
	state := "loading"
	bar := int(math.Round(pa * 12))
	if pa >= 1 {
		state = "handoff"
		bar = 12
	}
	if pe > 0 {
		state = "ready"
	}
	lines = append(lines, fmt.Sprintf("> state ...... %-8s [%s%s]", state,
		strings.Repeat("#", bar), strings.Repeat(".", 12-bar)))

	// type the log out at ~90 chars/s, line by line
	budget := int(sec * 160)
	x0, y0 := 3, s.H-len(lines)-2
	for i, l := range lines {
		if budget <= 0 {
			break
		}
		n := len(l)
		if n > budget {
			n = budget
		}
		c := col
		if i == 0 {
			c = col.Scale(1.25)
		}
		g.Text(x0, y0+i, l[:n], c)
		budget -= len(l) + 4
	}
	// blinking block cursor at the end of the typed text
	if int(sec*4)%2 == 0 && pe == 0 {
		g.Set(x0, y0+len(lines), '_', col)
	}

	// signal trace: one smooth dotted sine whose amplitude breathes,
	// drawn with the character that matches where the curve sits in the cell
	ww, wh := 32, 5
	wx, wy := s.W-ww-3, s.H-wh-3
	for x := 0; x < ww; x++ {
		env := 0.3 + 0.7*math.Pow(math.Sin(math.Pi*float64(x)/float64(ww-1)), 1.5)
		amp := env * (0.55 + 0.45*math.Sin(sec*2.1)) * float64(wh-1) / 2
		y := float64(wh-1)/2 + math.Sin(float64(x)*0.55-sec*7)*amp
		row := int(math.Floor(y + 0.5))
		fy := y + 0.5 - float64(row)
		ch := byte('-')
		switch {
		case fy < 0.33:
			ch = '\''
		case fy > 0.66:
			ch = '.'
		}
		g.Set(wx+x, wy+row, ch, dim.Scale(0.9+0.4*env))
	}
	for x := 0; x <= ww; x++ {
		ch := byte('-')
		if x%8 == 0 {
			ch = '+'
		}
		g.Set(wx+x, wy+wh, ch, dim.Scale(0.45))
	}
	g.Text(wx, wy+wh+1, "sig", dim)
	g.Text(wx+ww-5, wy+wh+1, fmt.Sprintf("%4.2fs", sec), dim)

	// reticle corners: they close in on the logo as the hands arrive
	if pa > 0.6 {
		k := easeOutCubic((pa - 0.6) / 0.4)
		pad := 6 - 4*k
		x0 := int(math.Round(s.cx - s.halfW - pad*2))
		x1 := int(math.Round(s.cx + s.halfW + pad*2))
		y0 := int(math.Round(s.cy - s.halfH - pad*0.5 - 0.5))
		y1 := int(math.Round(s.cy + s.halfH + pad*0.5))
		rc := col.Scale(0.7 + 0.6*math.Sin(math.Pi*ph))
		corner := func(x, y, dx, dy int) {
			g.Set(x, y, '+', rc)
			g.Set(x+dx, y, '-', rc)
			g.Set(x+2*dx, y, '-', rc)
			g.Set(x, y+dy, '|', rc)
		}
		corner(x0, y0, 1, 1)
		corner(x1, y0, -1, 1)
		corner(x0, y1, 1, -1)
		corner(x1, y1, -1, -1)
	}
}
