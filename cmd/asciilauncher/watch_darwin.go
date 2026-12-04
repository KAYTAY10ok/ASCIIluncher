//go:build darwin

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/apps"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/config"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/macos"
)

// cmdWatch is the background agent (a LaunchAgent started at login). It
// notices when a listed application starts, however it was opened, and
// plays the animation above it while it loads.
func cmdWatch(args []string) int {
	lock, err := lockWatcher()
	if err != nil {
		fmt.Fprintln(os.Stderr, "asciilauncher: la surveillance tourne déjà")
		return 0
	}
	defer lock.Close()
	if err := macos.Init(); err != nil {
		logError(err)
		return 1
	}
	known := map[int]bool{}
	for _, a := range macos.Running() {
		known[a.PID] = true // already running: no animation
	}
	for {
		macos.Pump(70 * time.Millisecond)
		cur := macos.Running()
		if cur == nil {
			continue
		}
		next := make(map[int]bool, len(cur))
		var started []macos.RunningApp
		for _, a := range cur {
			next[a.PID] = true
			if !known[a.PID] {
				started = append(started, a)
			}
		}
		known = next
		for _, a := range started {
			app := apps.MatchMac(a.BundleID, a.Name)
			if app == nil || a.Age > 5*time.Second || os.Getenv("ASCIILAUNCHER_OFF") != "" {
				continue
			}
			cfg := config.Load()
			if cfg.IsDisabled(app.ID) || takeClaim(app.ID) {
				continue
			}
			fmt.Fprintf(os.Stderr, "%s animation %s (pid %d)\n", time.Now().Format(time.RFC3339), app.ID, a.PID)
			details := []string{"binary ..... " + filepath.Base(a.Path), fmt.Sprintf("pid ........ %d", a.PID)}
			if err := playOverlay(app, cfg, details); err != nil {
				logError(err)
			}
		}
	}
}

// lockWatcher makes sure only one watcher runs per user.
func lockWatcher() (*os.File, error) {
	p := filepath.Join(config.Dir(), "watch.lock")
	os.MkdirAll(filepath.Dir(p), 0o755)
	f, err := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
