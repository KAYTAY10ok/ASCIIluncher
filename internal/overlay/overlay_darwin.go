//go:build darwin

package overlay

import (
	"errors"
	"math"
	"time"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/macos"
)

// Play shows the animation in a borderless, translucent panel centred on
// the display under the mouse, above the application that is starting.
// It must run on the main thread.
func Play(opt Options, build Builder) error {
	if err := macos.Init(); err != nil {
		return err
	}
	scr := macos.MouseScreen()
	scale := scr.Scale
	if scale < 1 {
		scale = 1
	}
	cols, rows := opt.Cols, opt.Rows
	width := opt.Width
	if width <= 0.2 || width > 1 {
		width = 0.62
	}
	pad, shadow := Margins(scale)

	// Font: the configured one if installed, else SF Mono, else Menlo.
	var name string
	var fm macos.FontMetrics
	ok := false
	candidates := []string{"", "Menlo"}
	if opt.Font != "" {
		candidates = append([]string{opt.Font}, candidates...)
	}
	for _, n := range candidates {
		if m, found := macos.Metrics(n); found {
			name, fm, ok = n, m, true
			break
		}
	}
	if !ok {
		return errors.New("overlay: no monospaced font found")
	}
	// Largest cell that fits (the font size makes the advance a whole
	// pixel); on a small screen use more of it, then fewer characters.
	cw, ch, size := 0, 0, 0.0
	for cw == 0 {
		maxW := (int(scr.W*scale*width) - 2*pad) / cols
		maxH := (int(scr.H*scale*0.86) - 2*pad - 2*shadow) / rows
		for w := maxW; w >= 4; w-- {
			s := float64(w) / fm.Adv
			h := int(math.Ceil((fm.Asc + fm.Desc) * s))
			if h <= maxH {
				cw, ch, size = w, h, s
				break
			}
		}
		if cw > 0 {
			break
		}
		if width < 0.9 {
			width = 0.9
		} else if cols > 60 {
			cols, rows = cols*4/5, max(rows*4/5, 16)
		} else {
			return errors.New("overlay: screen too small")
		}
	}
	baseline := fm.Desc*size + (float64(ch)-(fm.Asc+fm.Desc)*size)/2
	glyphs, ok := macos.Atlas(name, size, cw, ch, baseline)
	if !ok {
		return errors.New("overlay: could not rasterise the font")
	}
	at := &Atlas{CW: cw, CH: ch, Glyphs: glyphs}
	scene, err := build(cols, rows, float64(ch)/float64(cw))
	if err != nil {
		return err
	}

	W, H := cols*cw+2*pad+2*shadow, rows*ch+2*pad+2*shadow
	wp, hp := float64(W)/scale, float64(H)/scale
	win, err := macos.OpenWindow(scr.X+(scr.W-wp)/2, scr.Y+(scr.H-hp)/2, wp, hp)
	if err != nil {
		return err
	}
	defer win.Close()

	base := Background(W, H, shadow, scale, opt.BG, opt.Alpha)
	px := make([]uint32, len(base))
	fps := opt.FPS
	if fps <= 0 {
		fps = 60
	}
	frame := time.Second / time.Duration(fps)
	total := scene.Duration()
	const exit = 380 * time.Millisecond
	start := time.Now()
	skipAt := time.Duration(-1)
	for {
		t := time.Since(start)
		if win.Clicked() && skipAt < 0 && t < total-exit {
			skipAt = t // a click jumps to the dissolve
		}
		st := t
		if skipAt >= 0 {
			st = total - exit + (t - skipAt)
		}
		if st >= total {
			return nil
		}
		f := scene.Frame(st)
		copy(px, base)
		Draw(px, W, H, f, at, shadow+pad)
		win.Present(px, W, H, scale, clamp(f.Opacity))
		next := start.Add((time.Since(start)/frame + 1) * frame)
		macos.Pump(time.Until(next))
	}
}
