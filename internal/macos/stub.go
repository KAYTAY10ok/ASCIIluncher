//go:build darwin && !cgo

package macos

import (
	"errors"
	"time"
	"unsafe"
)

var errNoCgo = errors.New("macos: built without cgo, Cocoa is unavailable")

// Init prepares Cocoa for windows (no Dock icon, never takes focus).
func Init() error { return errNoCgo }

// Pump handles pending window-server events, waiting up to wait for one.
func Pump(wait time.Duration) { time.Sleep(wait) }

// Running lists the regular applications currently running.
func Running() []RunningApp { return nil }

// AppPath finds an installed application from its bundle identifier.
func AppPath(bundleID string) string { return "" }

// MouseScreen describes the display under the mouse pointer.
func MouseScreen() Screen { return Screen{W: 1440, H: 900, Scale: 2} }

// Metrics measures a monospaced font ("" is the system's, SF Mono).
func Metrics(name string) (FontMetrics, bool) { return FontMetrics{}, false }

// Atlas rasterises printable ASCII, one cw×ch coverage map per character.
func Atlas(name string, size float64, cw, ch int, baseline float64) ([128][]uint8, bool) {
	return [128][]uint8{}, false
}

// Window is a borderless, transparent, click-to-skip overlay panel.
type Window struct{ p unsafe.Pointer }

// OpenWindow creates the panel, in points, without activating anything.
func OpenWindow(x, y, w, h float64) (*Window, error) { return nil, errNoCgo }

// Present shows premultiplied BGRA pixels at the given opacity.
func (w *Window) Present(px []uint32, pw, ph int, scale, alpha float64) {}

// Clicked reports a click since the last call.
func (w *Window) Clicked() bool { return false }

// Close removes the panel.
func (w *Window) Close() {}
