//go:build windows || darwin

package main

import (
	"github.com/KAYTAY10ok/ASCIIluncher/internal/anim"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/apps"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/config"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/overlay"
)

// playOverlay draws the animation's characters in the launcher's own
// borderless, rounded, slightly translucent window.
func playOverlay(app *apps.App, cfg config.Config, details []string) error {
	cols, rows := cfg.Canvas()
	opts := cfg.AnimOptions()
	opts.AppName = app.Name
	opts.Detail = details
	opts.Subcell = true
	logo := logoFor(app, cfg)
	return overlay.Play(overlay.Options{
		Cols: cols, Rows: rows, Width: cfg.Width, BG: cfg.BG(), Alpha: cfg.Alpha(),
		Font: cfg.Font, FPS: cfg.FrameRate(),
	}, func(c, r int, aspect float64) (*anim.Scene, error) {
		return anim.New(c, r, aspect, logo, opts)
	})
}
