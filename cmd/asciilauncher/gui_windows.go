//go:build windows

package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/anim"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/apps"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/config"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/install"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/overlay"
)

var (
	kernel32                  = windows.NewLazySystemDLL("kernel32.dll")
	procGetConsoleProcessList = kernel32.NewProc("GetConsoleProcessList")
)

// ownsConsole is true when the program was double-clicked: the console
// window was created just for it.
func ownsConsole() bool {
	var pids [4]uint32
	n, _, _ := procGetConsoleProcessList.Call(uintptr(unsafePointer(&pids[0])), 4)
	return n == 1
}

func noArgs() int {
	if ownsConsole() {
		return cmdInstall([]string{"--pause"}, false)
	}
	printUsage()
	return 0
}

func installHint() {
	fmt.Println("Les commandes console sont actives dans les nouvelles fenêtres de terminal.")
}

func waitEnter() {
	fmt.Print("\nAppuyez sur Entrée pour fermer…")
	bufio.NewReader(os.Stdin).ReadString('\n')
}

func stopSignals() <-chan struct{} {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	out := make(chan struct{})
	go func() { <-ch; close(out) }()
	return out
}

// playGUI shows the animation in the overlay window (default) or in a
// borderless Windows Terminal window ("windows_style": "terminal").
func playGUI(app *apps.App, cfg config.Config, details []string) error {
	if strings.EqualFold(cfg.WindowsStyle, "terminal") {
		if err := playWindowsTerminal(app, cfg, details); err == nil {
			return nil
		}
	}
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

func playWindowsTerminal(app *apps.App, cfg config.Config, details []string) error {
	wt, err := exec.LookPath("wt.exe")
	if err != nil {
		return errors.New("Windows Terminal introuvable")
	}
	console := filepath.Join(filepath.Dir(os.Args[0]), "asciilauncher.exe")
	if st := install.LoadState(); st.Launcher != "" {
		console = st.Launcher
	}
	cols, rows := cfg.Canvas()
	args := []string{"-w", "new", "--focus", "--size", strconv.Itoa(cols) + "," + strconv.Itoa(rows),
		"-p", install.TerminalProfileName, "--", console, "play", app.ID, "--spawned"}
	for _, d := range details {
		args = append(args, "--detail", d)
	}
	cmd := exec.Command(wt, args...)
	return cmd.Start()
}
