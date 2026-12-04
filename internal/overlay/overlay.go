// Package overlay shows the animation in its own borderless, rounded,
// slightly translucent window (Windows). It draws the same character grid
// a terminal would, with a monospace font, but opens instantly, stays on
// top while the application loads underneath and never steals focus.
package overlay

import (
	"github.com/KAYTAY10ok/ASCIIluncher/internal/anim"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/render"
)

// Options for the overlay window.
type Options struct {
	Cols, Rows int        // canvas size in characters
	Width      float64    // window width as a fraction of the screen work area
	BG         render.RGB // background colour
	Alpha      float64    // background opacity (text stays opaque)
	Font       string     // preferred font face
	FPS        int
}

// Builder creates the scene once the cell geometry is known.
type Builder func(cols, rows int, aspect float64) (*anim.Scene, error)
