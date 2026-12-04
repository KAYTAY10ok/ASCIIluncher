//go:build darwin

package main

import (
	"runtime"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/apps"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/config"
)

// Cocoa windows must be driven from the process' main thread.
func init() { runtime.LockOSThread() }

// playGUI shows the animation in the borderless overlay window.
func playGUI(app *apps.App, cfg config.Config, details []string) error {
	return playOverlay(app, cfg, details)
}
