package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/anim"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/apps"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/assets"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/config"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/install"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/launch"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/render"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/term"
)

func appIDs() []string {
	var ids []string
	for _, a := range apps.Catalog {
		ids = append(ids, a.ID)
	}
	return ids
}

func configPath() string { return config.ConfigPath() }

// appFor returns the catalog entry, or a generic one for unknown ids.
func appFor(id string) *apps.App {
	if a := apps.ByID(id); a != nil {
		return a
	}
	return &apps.App{ID: id, Name: id, Logo: "browser"}
}

func logoFor(a *apps.App, cfg config.Config) image.Image {
	if p := cfg.Logos[a.ID]; p != "" {
		if img, err := assets.Logo(p); err == nil {
			return img
		}
	}
	if img, err := assets.Logo(a.Logo); err == nil {
		return img
	}
	img, _ := assets.Logo("browser")
	return img
}

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

// cmdOpen starts an application with the animation. It is what shortcuts,
// menu entries and console commands call.
func cmdOpen(args []string) int {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		fmt.Fprintln(os.Stderr, "usage: asciilauncher open <app> [options] [-- arguments]")
		return 2
	}
	id := strings.ToLower(args[0])
	o, err := parseOpen(args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "asciilauncher:", err)
		return 2
	}
	exe, args64, aumid, cmdName, cwd := &o.exe, &o.args64, &o.aumid, &o.cmd, &o.cwd
	argv, noAnim, gui := &o.argv, &o.noAnim, &o.gui
	extra := o.extra
	app := appFor(id)
	cfg := config.Load()

	var t launch.Target
	cmdMode := false
	switch {
	case *argv && len(extra) > 0:
		prog := extra[0]
		if !filepath.IsAbs(prog) {
			if p := launch.LookPathExcluding(prog, install.BinDir()); p != "" {
				prog = p
			}
		}
		t = launch.Target{Exe: prog, Args: extra[1:]}
	case *exe != "":
		t = launch.Target{Exe: *exe, Args: extra}
		if *args64 != "" {
			if raw, err := base64.RawURLEncoding.DecodeString(*args64); err == nil {
				t.RawArgs = string(raw)
			}
		}
	case *aumid != "":
		t = launch.Target{AUMID: *aumid}
	case *cmdName != "":
		if real := launch.LookPathExcluding(*cmdName, install.BinDir()); real != "" {
			t = launch.Target{Exe: real, Args: extra}
			cmdMode = true
		}
	}
	if t.Empty() {
		if st, ok := install.TargetFor(id); ok {
			t = st
			t.Args = append(append([]string{}, st.Args...), extra...)
		}
	}
	if t.Empty() {
		for _, f := range install.Detect(cfg) {
			if f.App.ID == id {
				t = f.Target
				t.Args = append(t.Args, extra...)
				break
			}
		}
	}
	if t.Empty() {
		fmt.Fprintf(os.Stderr, "asciilauncher: %s introuvable sur cet ordinateur\n", app.Name)
		return 1
	}
	if *cwd != "" {
		t.Dir = *cwd
	}

	interactive := !*gui && term.IsTerminal(os.Stdout)
	stdinTTY := term.IsTerminal(os.Stdin)
	off := os.Getenv("ASCIILAUNCHER_OFF") != ""
	// Command-line uses of a console command (code --version, piping,
	// scripts...) run untouched, attached to the terminal.
	if cmdMode && (off || *noAnim || app.IsPassthrough(extra) || !interactive || !stdinTTY) {
		code, err := launch.Run(t)
		if err != nil {
			fmt.Fprintln(os.Stderr, "asciilauncher:", err)
		}
		return code
	}
	if off || *noAnim {
		return startOnly(t)
	}

	if runtime.GOOS == "darwin" {
		writeClaim(app.ID) // the background watcher must not animate this launch again
	}
	delay := time.Duration(cfg.LaunchDelayMs) * time.Millisecond
	pid := 0
	var startErr error
	if delay <= 0 {
		pid, startErr = launch.Start(t)
		if startErr != nil {
			fmt.Fprintln(os.Stderr, "asciilauncher:", startErr)
			return 1
		}
	} else {
		go func() {
			time.Sleep(delay)
			launch.Start(t)
		}()
	}
	details := hudDetails(t, pid)
	if interactive {
		if err := playTerminal(app, cfg, details, false); err != nil && delay > 0 {
			// make sure the delayed start happened even if nothing was shown
			time.Sleep(delay)
		}
		if delay > 0 {
			time.Sleep(20 * time.Millisecond)
		}
		return 0
	}
	if err := playGUI(app, cfg, details); err != nil {
		logError(err)
	}
	if delay > 0 {
		time.Sleep(delay)
	}
	return 0
}

type openFlags struct {
	exe, args64, aumid, cmd, cwd string
	argv, noAnim, gui            bool
	extra                        []string
}

// parseOpen reads the launcher's own options and stops at "--" or at the
// first argument it does not know: everything after belongs to the app.
// (PowerShell may drop "--" when calling an .exe, so it is optional.)
func parseOpen(args []string) (openFlags, error) {
	var o openFlags
	str := map[string]*string{"--exe": &o.exe, "--args64": &o.args64, "--aumid": &o.aumid, "--cmd": &o.cmd, "--cwd": &o.cwd}
	boolean := map[string]*bool{"--argv": &o.argv, "--no-anim": &o.noAnim, "--gui": &o.gui}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			o.extra = args[i+1:]
			return o, nil
		}
		name, val, hasVal := strings.Cut(a, "=")
		if p, ok := str[name]; ok {
			if !hasVal {
				if i+1 >= len(args) {
					return o, fmt.Errorf("%s attend une valeur", name)
				}
				i++
				val = args[i]
			}
			*p = val
			continue
		}
		if p, ok := boolean[a]; ok {
			*p = true
			continue
		}
		o.extra = args[i:]
		return o, nil
	}
	return o, nil
}

func startOnly(t launch.Target) int {
	if _, err := launch.Start(t); err != nil {
		fmt.Fprintln(os.Stderr, "asciilauncher:", err)
		return 1
	}
	return 0
}

func hudDetails(t launch.Target, pid int) []string {
	d := []string{"binary ..... " + t.Short()}
	if pid > 0 {
		d = append(d, fmt.Sprintf("pid ........ %d", pid))
	} else {
		d = append(d, "pid ........ ----")
	}
	return d
}

// playTerminal plays the animation in the current terminal.
func playTerminal(app *apps.App, cfg config.Config, details []string, spawned bool) error {
	tm, err := term.Open()
	if err != nil {
		return err
	}
	defer tm.Close()
	if spawned {
		// Our own window: paint the configured background behind everything.
		fmt.Fprintf(os.Stdout, "\x1b]11;%s\x07", cfg.BG().HexString())
	}
	opts := cfg.AnimOptions()
	opts.AppName = app.Name
	opts.Detail = details
	sc, err := anim.New(tm.W, tm.H, tm.Aspect, logoFor(app, cfg), opts)
	if err != nil {
		return err
	}
	return run(sc, cfg.FrameRate(), tm.Draw, tm.Keys(), stopSignals())
}

// run drives a scene at the given frame rate. A key press (or a signal)
// skips straight to the final dissolve.
func run(sc *anim.Scene, fps int, draw func(*render.Frame) error, keys <-chan byte, stop <-chan struct{}) error {
	frame := time.Second / time.Duration(fps)
	total := sc.Duration()
	exit := 380 * time.Millisecond
	start := time.Now()
	skipAt := time.Duration(-1)
	for {
		t := time.Since(start)
		select {
		case <-keys:
			if skipAt < 0 {
				skipAt = t
			}
		case <-stop:
			return nil
		default:
		}
		st := t
		if skipAt >= 0 && t < total-exit {
			st = total - exit + (t - skipAt)
		} else if skipAt >= 0 {
			st = t
		}
		if st >= total {
			return nil
		}
		if err := draw(sc.Frame(st)); err != nil {
			return err
		}
		next := start.Add((time.Since(start)/frame + 1) * frame)
		time.Sleep(time.Until(next))
	}
}

// cmdPlay plays the animation without starting anything: used by the
// terminal windows the launcher opens, and for previews.
func cmdPlay(args []string, preview bool) int {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		fmt.Fprintf(os.Stderr, "usage: asciilauncher preview <app> [--gui]\napplications: %s\n", strings.Join(appIDs(), ", "))
		return 2
	}
	app := appFor(strings.ToLower(args[0]))
	fs := flag.NewFlagSet("play", flag.ContinueOnError)
	spawned := fs.Bool("spawned", false, "")
	gui := fs.Bool("gui", false, "")
	var details multiFlag
	fs.Var(&details, "detail", "")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	cfg := config.Load()
	if len(details) == 0 {
		details = multiFlag{"binary ..... " + app.ID, "pid ........ ----"}
		if preview {
			details = multiFlag{"mode ....... preview"}
		}
	}
	if *gui {
		if err := playGUI(app, cfg, details); err != nil {
			fmt.Fprintln(os.Stderr, "asciilauncher:", err)
			return 1
		}
		return 0
	}
	if err := playTerminal(app, cfg, details, *spawned); err != nil {
		if *spawned {
			logError(err)
		} else {
			fmt.Fprintln(os.Stderr, "asciilauncher:", err)
		}
		return 1
	}
	return 0
}

func cmdInstall(args []string, repair bool) int {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	quiet := fs.Bool("quiet", false, "")
	dry := fs.Bool("dry-run", false, "")
	noElev := fs.Bool("no-elevate", repair, "")
	pause := fs.Bool("pause", false, "")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	cfg := config.Load()
	opt := install.Options{Quiet: *quiet, DryRun: *dry, NoElevate: *noElev, Out: os.Stdout, Version: version}
	if !repair && !*quiet {
		fmt.Printf("ASCII Launcher %s — installation\n\n", version)
	}
	err := install.Install(cfg, opt)
	code := 0
	if err != nil {
		fmt.Fprintln(os.Stderr, "asciilauncher:", err)
		code = 1
	} else if !*quiet && !*dry {
		fmt.Println()
		fmt.Println("C'est prêt. Lancez une application (bureau, menu, ou console) pour voir l'animation.")
		fmt.Println("Aperçu immédiat :  asciilauncher preview claude")
		installHint()
	}
	if *pause {
		waitEnter()
	}
	return code
}

func cmdUninstall(args []string) int {
	fs := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	quiet := fs.Bool("quiet", false, "")
	pause := fs.Bool("pause", false, "")
	fs.Parse(args)
	err := install.Uninstall(install.Options{Quiet: *quiet, Out: os.Stdout})
	if *pause {
		waitEnter()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "asciilauncher:", err)
		return 1
	}
	return 0
}

func cmdList() int {
	found := install.Detect(config.Load())
	if len(found) == 0 {
		fmt.Println("Aucune application compatible trouvée.")
		return 0
	}
	fmt.Println("Applications détectées :")
	for _, f := range found {
		fmt.Printf("  %-14s %-22s %s\n", f.App.ID, f.App.Name, f.Where)
	}
	return 0
}

func cmdStatus() int {
	install.Status(os.Stdout)
	fmt.Printf("\nConfiguration : %s\n", configPath())
	return 0
}

func cmdApplyPlan(args []string) int {
	if len(args) != 2 {
		return 2
	}
	if err := install.ApplyPlan(args[0], args[1]); err != nil {
		logError(err)
		return 1
	}
	return 0
}

// logError records errors of windowless runs (shortcuts) in a log file.
func logError(err error) {
	p := filepath.Join(config.Dir(), "asciilauncher.log")
	os.MkdirAll(filepath.Dir(p), 0o755)
	if f, e := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); e == nil {
		fmt.Fprintf(f, "%s %v\n", time.Now().Format(time.RFC3339), err)
		f.Close()
	}
}
