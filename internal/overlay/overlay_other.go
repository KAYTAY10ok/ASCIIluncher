//go:build !windows

package overlay

import "errors"

// Play is only implemented on Windows.
func Play(Options, Builder) error { return errors.New("overlay: Windows only") }
