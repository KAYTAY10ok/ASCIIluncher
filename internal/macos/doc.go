// Package macos wraps the few Cocoa services the launcher needs on macOS:
// seeing applications start, finding application bundles, rasterising a
// monospaced font and showing the borderless overlay window.
//
// The Cocoa calls need cgo (cocoa.go); without it the functions report that
// they are unavailable (stub.go) so the rest still builds.
package macos

import (
	"strconv"
	"strings"
	"time"
)

// RunningApp is one regular (Dock) application process.
type RunningApp struct {
	PID      int
	BundleID string
	Name     string
	Path     string        // the .app bundle
	Age      time.Duration // time since launch, -1 when unknown
}

// Screen is the usable area of a display (without menu bar and Dock), in
// points with Cocoa's bottom-left origin, and its pixels per point.
type Screen struct {
	X, Y, W, H float64
	Scale      float64
}

// FontMetrics are a font's advance (of "M"), ascent and descent for a size
// of one pixel.
type FontMetrics struct {
	Adv, Asc, Desc float64
}

// parseRunning reads the "pid\tbundle\tname\tage\tpath" lines of cocoa.go.
func parseRunning(s string) []RunningApp {
	var out []RunningApp
	for _, line := range strings.Split(s, "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 5 {
			continue
		}
		pid, err := strconv.Atoi(f[0])
		if err != nil {
			continue
		}
		age := time.Duration(-1)
		if v, err := strconv.ParseFloat(f[3], 64); err == nil && v >= 0 {
			age = time.Duration(v * float64(time.Second))
		}
		out = append(out, RunningApp{PID: pid, BundleID: f[1], Name: f[2], Path: f[4], Age: age})
	}
	return out
}
