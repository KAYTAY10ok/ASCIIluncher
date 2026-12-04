package main

import (
	"os"
	"path/filepath"
	"time"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/config"
)

// A claim tells the macOS watcher that a launch is already being animated
// (for example "code ." playing in the terminal), so it does not show the
// overlay on top as well.

func claimPath(id string) string { return filepath.Join(config.Dir(), "claims", id) }

func writeClaim(id string) {
	p := claimPath(id)
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, nil, 0o644)
	now := time.Now()
	os.Chtimes(p, now, now)
}

// takeClaim consumes a recent claim for id.
func takeClaim(id string) bool {
	p := claimPath(id)
	st, err := os.Stat(p)
	if err != nil {
		return false
	}
	os.Remove(p)
	return time.Since(st.ModTime()) < 8*time.Second
}
