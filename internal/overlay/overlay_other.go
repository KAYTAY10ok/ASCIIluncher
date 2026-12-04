//go:build !windows && !darwin

package overlay

import "errors"

// Play is only implemented on Windows and macOS.
func Play(Options, Builder) error { return errors.New("overlay: Windows and macOS only") }
