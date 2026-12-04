//go:build !windows

package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/apps"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/config"
)

func noArgs() int {
	printUsage()
	return 0
}

func installHint() {
	fmt.Println("Les commandes console sont actives dans les nouveaux terminaux.")
}

func waitEnter() {
	fmt.Print("\nAppuyez sur Entrée pour fermer…")
	bufio.NewReader(os.Stdin).ReadString('\n')
}

func stopSignals() <-chan struct{} {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	out := make(chan struct{})
	go func() { <-ch; close(out) }()
	return out
}

// playGUI opens a borderless, translucent terminal window that plays the
// animation (the terminal emulators below can hide their title bar).
func playGUI(app *apps.App, cfg config.Config, details []string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	play := []string{self, "play", app.ID, "--spawned"}
	for _, d := range details {
		play = append(play, "--detail", d)
	}
	argv := terminalCommand(cfg, play)
	if argv == nil {
		return errors.New("aucun émulateur de terminal trouvé (installez kitty ou alacritty)")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	// The activation token belongs to the application, not to our window.
	var env []string
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "XDG_ACTIVATION_TOKEN=") || strings.HasPrefix(e, "DESKTOP_STARTUP_ID=") {
			continue
		}
		env = append(env, e)
	}
	cmd.Env = env
	if null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0); err == nil {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = null, null, null
		defer null.Close()
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	cmd.Process.Release()
	return nil
}

func have(name string) string {
	p, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return p
}

func f2(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }

// terminalCommand builds the command line of the preferred terminal
// emulator, configured to look like a frameless overlay.
func terminalCommand(cfg config.Config, play []string) []string {
	cols, rows := cfg.Canvas()
	fs := cfg.FontSize
	if fs <= 0 {
		fs = 7.5
	}
	bg := cfg.BG().HexString()
	op := cfg.Alpha()
	c, r := strconv.Itoa(cols), strconv.Itoa(rows)
	wayland := os.Getenv("WAYLAND_DISPLAY") != ""
	order := []string{"kitty", "alacritty", "wezterm", "ghostty", "foot", "xfce4-terminal", "konsole", "xterm", "gnome-terminal", "ptyxis", "kgx"}
	if t := strings.ToLower(cfg.Terminal); t != "" && t != "auto" {
		order = append([]string{t}, order...)
	}
	for _, name := range order {
		p := have(name)
		if p == "" {
			continue
		}
		switch name {
		case "kitty":
			return append([]string{p, "--class", "asciilauncher", "--title", "ASCII Launcher",
				"-o", "hide_window_decorations=yes", "-o", "background_opacity=" + f2(op),
				"-o", "background=" + bg, "-o", "foreground=#e9e6e1", "-o", "font_size=" + f2(fs),
				"-o", "remember_window_size=no", "-o", "initial_window_width=" + c + "c",
				"-o", "initial_window_height=" + r + "c", "-o", "window_padding_width=10",
				"-o", "confirm_os_window_close=0", "-o", "enable_audio_bell=no",
				"-o", "placement_strategy=center", "-o", "startup_session=none", "-o", "cursor_trail=0"}, play...)
		case "alacritty":
			return append([]string{p, "--class", "asciilauncher", "-T", "ASCII Launcher",
				"-o", `window.decorations="None"`, "-o", "window.opacity=" + f2(op),
				"-o", "window.dimensions.columns=" + c, "-o", "window.dimensions.lines=" + r,
				"-o", "window.padding.x=10", "-o", "window.padding.y=10", "-o", "font.size=" + f2(fs),
				"-o", `colors.primary.background="` + bg + `"`, "-e"}, play...)
		case "wezterm":
			return append([]string{p, "--config", `window_decorations="NONE"`,
				"--config", "window_background_opacity=" + f2(op), "--config", "initial_cols=" + c,
				"--config", "initial_rows=" + r, "--config", "font_size=" + f2(fs),
				"--config", `colors={background="` + bg + `"}`, "--config", "enable_tab_bar=false",
				"--config", `window_close_confirmation="NeverPrompt"`,
				"start", "--always-new-process", "--class", "asciilauncher", "--"}, play...)
		case "ghostty":
			return []string{p, "--window-decoration=false", "--background-opacity=" + f2(op),
				"--background=" + strings.TrimPrefix(bg, "#"), "--window-width=" + c, "--window-height=" + r,
				"--font-size=" + f2(fs), "--gtk-single-instance=false", "--confirm-close-surface=false",
				"-e", strings.Join(shellQuoteAll(play), " ")}
		case "foot":
			if !wayland {
				continue
			}
			return append([]string{p, "--app-id=asciilauncher", "-o", "csd.preferred=none",
				"-o", "colors.alpha=" + f2(op), "-o", "colors.background=" + strings.TrimPrefix(bg, "#"),
				"-o", "font=monospace:size=" + f2(fs), "--window-size-chars=" + c + "x" + r, "-o", "pad=10x10"}, play...)
		case "xfce4-terminal":
			return append([]string{p, "--hide-menubar", "--hide-toolbar", "--hide-borders", "--hide-scrollbar",
				"--geometry=" + c + "x" + r, "--font=Monospace " + f2(fs), "-x"}, play...)
		case "konsole":
			return append([]string{p, "--hide-menubar", "--hide-tabbar", "--separate",
				"-p", "TerminalColumns=" + c, "-p", "TerminalRows=" + r, "-e"}, play...)
		case "xterm":
			return append([]string{p, "-class", "asciilauncher", "-title", "ASCII Launcher", "-bg", bg, "-fg", "#e9e6e1",
				"-geometry", c + "x" + r, "-fa", "Monospace", "-fs", f2(fs), "+sb", "-b", "10", "-e"}, play...)
		case "gnome-terminal":
			return append([]string{p, "--hide-menubar", "--geometry=" + c + "x" + r, "--"}, play...)
		case "ptyxis":
			return append([]string{p, "--new-window", "--"}, play...)
		case "kgx":
			return append([]string{p, "-e"}, play...)
		}
	}
	return nil
}

func shellQuoteAll(args []string) []string {
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	return out
}
