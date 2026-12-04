// Package anim builds the launch animation: two hands slide in from the
// sides towards a spinning ASCII logo, hold for a moment once the fingers
// are close, then everything dissolves.
package anim

import (
	"fmt"
	"image"
	"math"
	"time"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/art"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/assets"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/render"
)

// Options tune the animation. Zero values fall back to the defaults.
type Options struct {
	Approach time.Duration // hands travelling in
	Hold     time.Duration // fingers almost touching
	Exit     time.Duration // dissolve
	FadeIn   time.Duration // window fade-in (overlay)

	Spin  bool // spin the logo in 3D while the hands approach
	Ring  bool // thin circle around the logo
	HUD   bool // small terminal-style read-outs in the corners
	Glow  bool // dotted halo around the logo
	Shine bool // glint sweeping across the logo during the hold

	HandTint render.RGB
	HUDColor render.RGB

	// Subcell: the renderer can place layers at fractional cell offsets
	// (native overlay). Otherwise hands use pre-shifted sprite phases.
	Subcell bool

	AppName string
	Detail  []string // extra HUD lines ("binary  claude.exe", ...)
}

// Defaults returns the standard look.
func Defaults() Options {
	return Options{
		Approach: 900 * time.Millisecond,
		Hold:     750 * time.Millisecond,
		Exit:     380 * time.Millisecond,
		FadeIn:   140 * time.Millisecond,
		Spin:     true,
		Ring:     true,
		HUD:      true,
		Glow:     true,
		Shine:    true,
		HandTint: render.Hex("#e9e6e1"),
		HUDColor: render.Hex("#6e6e73"),
	}
}

func (o *Options) fill() {
	d := Defaults()
	if o.Approach <= 0 {
		o.Approach = d.Approach
	}
	if o.Hold < 0 {
		o.Hold = 0
	}
	if o.Exit <= 0 {
		o.Exit = d.Exit
	}
	if o.FadeIn < 0 {
		o.FadeIn = 0
	}
	if o.HandTint == (render.RGB{}) {
		o.HandTint = d.HandTint
	}
	if o.HUDColor == (render.RGB{}) {
		o.HUDColor = d.HUDColor
	}
}

// Scene is a prepared animation for a canvas size.
type Scene struct {
	W, H   int
	opt    Options
	logo   *art.Logo
	left   *art.Sprite
	right  *art.Sprite
	phases int

	cx, cy       float64 // logo centre (cells)
	halfW, halfH float64 // logo half size (cols, rows)
	leftY        float64 // sprite top rows
	rightY       float64
	leftEnd      float64 // final sprite x positions
	rightEnd     float64
	leftStart    float64
	rightStart   float64
	gap          float64
	showHands    bool
	hud          bool

	seed []uint32 // per-cell dissolve thresholds
}

// New prepares a scene for a w x h canvas. aspect is the cell
// height/width ratio (about 2 in terminals).
func New(w, h int, aspect float64, logoImg image.Image, opt Options) (*Scene, error) {
	opt.fill()
	if w < 20 || h < 8 {
		return nil, fmt.Errorf("canvas too small (%dx%d)", w, h)
	}
	if aspect <= 0 {
		aspect = 2
	}
	s := &Scene{W: w, H: h, opt: opt}
	s.logo = art.NewLogo(art.NewRaster(logoImg, 200))

	// Logo box: about 44% of the height, kept square on screen.
	logoRows := math.Round(float64(h) * 0.40)
	if maxRows := float64(w) * 0.28 / aspect; logoRows > maxRows {
		logoRows = math.Round(maxRows)
	}
	s.halfH = logoRows / 2
	s.halfW = s.halfH * aspect
	s.cx = float64(w) / 2
	s.cy = float64(h)*0.45 + 0.5
	s.gap = math.Max(2, s.halfW*0.22)

	s.showHands = w >= 50 && h >= 12
	s.hud = opt.HUD && w >= 110 && h >= 30
	if s.showHands {
		if err := s.prepareHands(aspect); err != nil {
			return nil, err
		}
	}
	s.seed = make([]uint32, w*h)
	x := uint32(2463534242)
	for i := range s.seed {
		x ^= x << 13
		x ^= x >> 17
		x ^= x << 5
		s.seed[i] = x
	}
	return s, nil
}

func (s *Scene) prepareHands(aspect float64) error {
	limg, err := assets.Hand("left")
	if err != nil {
		return err
	}
	rimg, err := assets.Hand("right")
	if err != nil {
		return err
	}
	lr, rr := art.NewRaster(limg, 0), art.NewRaster(rimg, 0)
	// Same pixel scale for both hands; the taller one sets it.
	rows := float64(s.H) * 0.60
	pxRow := math.Max(float64(lr.H), float64(rr.H)) / rows
	st := art.SpriteStyle{Tint: s.opt.HandTint, Floor: 0.30, Gamma: 0.9, CharFloor: 0.38}
	s.phases = 4
	if s.opt.Subcell {
		s.phases = 1
	}
	lrows := int(math.Round(float64(lr.H) / pxRow))
	rrows := int(math.Round(float64(rr.H) / pxRow))
	s.left = art.MakeSprite(lr, lrows, aspect, s.phases, st, true)
	s.right = art.MakeSprite(rr, rrows, aspect, s.phases, st, false)

	// Fingertips sit level with the logo centre (slightly offset, like the
	// fresco: one hand reaching up, the other down).
	s.leftY = s.cy + 0.6 - s.left.TipY
	s.rightY = s.cy - 0.8 - s.right.TipY
	s.leftEnd = s.cx - s.halfW - s.gap - s.left.TipX
	s.rightEnd = s.cx + s.halfW + s.gap - s.right.TipX
	s.leftStart = -s.left.TipX - 1
	s.rightStart = float64(s.W) + 1 - s.right.TipX
	return nil
}

// Duration is the total length of the animation.
func (s *Scene) Duration() time.Duration {
	return s.opt.Approach + s.opt.Hold + s.opt.Exit
}

func easeOutCubic(t float64) float64 { t = clamp01(t); return 1 - math.Pow(1-t, 3) }
func easeOutQuint(t float64) float64 { t = clamp01(t); return 1 - math.Pow(1-t, 5) }
func easeInOut(t float64) float64 {
	t = clamp01(t)
	return t * t * (3 - 2*t)
}
func clamp01(t float64) float64 { return math.Max(0, math.Min(1, t)) }

// Frame renders the scene at time t.
func (s *Scene) Frame(t time.Duration) *render.Frame {
	o := s.opt
	sec := t.Seconds()
	ap, ho, ex := o.Approach.Seconds(), o.Hold.Seconds(), o.Exit.Seconds()
	pa := clamp01(sec / ap)                        // approach progress
	ph := clamp01((sec - ap) / math.Max(ho, 1e-6)) // hold progress
	pe := clamp01((sec - ap - ho) / ex)            // exit progress
	if ho == 0 && sec >= ap {
		ph = 1
	}

	f := &render.Frame{W: s.W, H: s.H, Opacity: 1}
	if o.FadeIn > 0 {
		f.Opacity = easeInOut(sec / o.FadeIn.Seconds())
	}
	if pe > 0 {
		f.Opacity *= 1 - easeInOut(pe)
	}

	// Background layer: ring + HUD.
	bg := render.NewGrid(s.W, s.H)
	if o.Ring {
		s.drawRing(bg, easeOutCubic(sec/(ap*0.9)))
	}
	if s.hud {
		s.drawHUD(bg, sec, pa, ph, pe)
	}

	// Logo.
	lg := render.NewGrid(s.W, s.H)
	pose := art.Pose{Scale: 1, Bright: 1, Shine: -3}
	intro := easeOutCubic(sec / (ap * 0.55))
	pose.Scale = 0.72 + 0.28*intro
	pose.Bright = 0.35 + 0.65*intro
	if o.Spin {
		// One and a quarter turns, decelerating to face the viewer exactly
		// when the hands arrive, with a small elastic settle.
		k := easeOutQuint(pa)
		pose.Angle = (1 - k) * (2*math.Pi + math.Pi/2)
		if pa >= 1 {
			pose.Angle = 0.06 * math.Sin(ph*math.Pi*2) * (1 - ph)
		}
	}
	if sec >= ap {
		pulse := math.Sin(math.Pi * ph)
		pose.Bright = 1 + 0.32*pulse
		if o.Glow {
			pose.Glow = 0.55 + 0.9*pulse
		}
		if o.Shine {
			pose.Shine = -1.4 + 2.8*easeInOut(ph)
		}
	} else if o.Glow {
		pose.Glow = 0.55 * intro
	}
	s.logo.Render(lg, s.cx, s.cy, s.halfW, s.halfH, pose)

	f.Layers = append(f.Layers, render.Layer{Grid: bg}, render.Layer{Grid: lg})

	// Hands.
	if s.showHands {
		k := easeOutCubic(pa)
		// a last slow drift closer during the hold
		drift := 0.0
		if sec >= ap {
			drift = 1.2 * easeInOut(ph)
		}
		lx := s.leftStart + (s.leftEnd-s.leftStart)*k - 1.2 + drift
		rx := s.rightStart + (s.rightEnd-s.rightStart)*k + 1.2 - drift
		f.Layers = append(f.Layers, s.handLayer(s.left, lx, s.leftY), s.handLayer(s.right, rx, s.rightY))
	}

	if pe > 0 {
		s.dissolve(f, pe)
	}
	return f
}

func (s *Scene) handLayer(sp *art.Sprite, x, y float64) render.Layer {
	fade := math.Max(4, float64(s.W)*0.06)
	if s.opt.Subcell {
		return render.Layer{Grid: sp.Phases[0], X: x, Y: math.Round(y), EdgeFade: fade}
	}
	base := math.Floor(x)
	frac := x - base
	p := int(math.Round(frac * float64(s.phases)))
	if p == s.phases {
		p = 0
		base++
	}
	return render.Layer{Grid: sp.Phases[p], X: base, Y: math.Round(y), EdgeFade: fade}
}

// dissolve breaks the frame into dust: every character gets a random
// threshold, turns into a dot just before it, and vanishes after it.
func (s *Scene) dissolve(f *render.Frame, p float64) {
	p = easeInOut(p)
	for li := range f.Layers {
		src := f.Layers[li].Grid
		g := src.Clone()
		ox, oy := int(math.Round(f.Layers[li].X)), int(math.Round(f.Layers[li].Y))
		for y := 0; y < g.H; y++ {
			for x := 0; x < g.W; x++ {
				c := &g.Cells[y*g.W+x]
				if c.Ch == 0 {
					continue
				}
				sx, sy := x+ox, y+oy
				var r float64
				if sx >= 0 && sy >= 0 && sx < s.W && sy < s.H {
					r = float64(s.seed[sy*s.W+sx]%10007) / 10007
				} else {
					r = float64((uint32(x*73856093)^uint32(y*19349663))%10007) / 10007
				}
				// bias: things dissolve from the centre outwards slightly later
				switch {
				case r < p*1.15-0.15:
					c.Ch = 0
				case r < p*1.15:
					c.Ch = '.'
					c.FG = c.FG.Scale(0.6)
				default:
					c.FG = c.FG.Scale(1 - 0.5*p)
				}
			}
		}
		f.Layers[li].Grid = g
	}
}

// drawRing traces a thin circle around the logo, sweeping in clockwise.
// Each cell the curve crosses gets one light character chosen from where
// the curve passes inside it, so the line stays one character thin.
func (s *Scene) drawRing(g *render.Grid, prog float64) {
	if prog <= 0 {
		return
	}
	rr := s.halfH * 1.5
	rc := s.halfW * 1.5
	maxA := prog * 2 * math.Pi
	col := render.Hex("#3c3c42")
	steps := int(rc * 16)
	seen := map[int]bool{}
	for i := 0; i <= steps; i++ {
		a := float64(i) / float64(steps) * 2 * math.Pi
		if a > maxA {
			break
		}
		th := a - math.Pi/2
		x := s.cx + rc*math.Cos(th)
		y := s.cy + rr*math.Sin(th)
		gx, gy := int(math.Floor(x)), int(math.Floor(y))
		key := gy*s.W + gx
		if seen[key] {
			continue
		}
		seen[key] = true
		if c := g.At(gx, gy); c == nil || c.Ch != 0 {
			continue
		}
		// steepness of the curve in screen space (rows are ~2x taller)
		dx, dy := -rc*math.Sin(th), rr*math.Cos(th)*2
		steep := math.Abs(dy) > math.Abs(dx)*1.6
		var ch byte
		switch {
		case steep && math.Cos(th) < 0:
			ch = '('
		case steep:
			ch = ')'
		default:
			fy := y - math.Floor(y)
			switch {
			case fy < 0.3:
				ch = '\''
			case fy < 0.7:
				ch = '-'
			default:
				ch = '.'
			}
		}
		g.Set(gx, gy, ch, col)
	}
}
