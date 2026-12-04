// Package config holds user settings and the on-disk locations used by the
// launcher.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/anim"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/render"
)

// Config is config.json. Every field is optional.
type Config struct {
	ApproachMs int `json:"approach_ms,omitempty"` // hands travelling in (default 900)
	HoldMs     int `json:"hold_ms,omitempty"`     // pause once the fingers are close (default 750, 500..1000 feels right)
	ExitMs     int `json:"exit_ms,omitempty"`     // dissolve (default 380)
	FPS        int `json:"fps,omitempty"`         // default 60

	Spin *bool `json:"spin,omitempty"` // 3D spin of the logo (default true)
	Ring *bool `json:"ring,omitempty"` // thin circle (default true)
	HUD  *bool `json:"hud,omitempty"`  // corner read-outs (default true)
	Glow *bool `json:"glow,omitempty"` // dotted halo (default true)

	Background string  `json:"background,omitempty"` // window colour (default #09090b)
	Opacity    float64 `json:"opacity,omitempty"`    // window opacity 0..1 (default 0.9)
	HandColor  string  `json:"hand_color,omitempty"` // default #e9e6e1
	Cols       int     `json:"cols,omitempty"`       // canvas size in characters for windows the launcher opens (default 200)
	Rows       int     `json:"rows,omitempty"`       // (default 54)
	Width      float64 `json:"width,omitempty"`      // overlay width as a fraction of the screen (default 0.62)
	Font       string  `json:"font,omitempty"`       // overlay font (Windows: Cascadia Mono, then Consolas; macOS: SF Mono, then Menlo)
	FontSize   float64 `json:"font_size,omitempty"`  // Linux terminal font size in points (default 7.5)

	LaunchDelayMs int `json:"launch_delay_ms,omitempty"` // start the app this long after the animation starts (default 0)

	Terminal     string `json:"terminal,omitempty"`      // Linux: auto, kitty, alacritty, wezterm, ghostty, foot, konsole, gnome-terminal, xterm
	WindowsStyle string `json:"windows_style,omitempty"` // Windows: overlay (default) or terminal (Windows Terminal, borderless)

	Disabled []string          `json:"disabled,omitempty"` // app ids to leave alone
	Logos    map[string]string `json:"logos,omitempty"`    // app id -> custom PNG
}

// Dir is the per-user data folder: the installed binaries, shims, backups
// and state live here.
func Dir() string {
	if runtime.GOOS == "windows" {
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(home(), "AppData", "Local")
		}
		return filepath.Join(base, "ASCIILauncher")
	}
	if runtime.GOOS == "darwin" {
		return filepath.Join(home(), "Library", "Application Support", "ASCIILauncher")
	}
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		base = filepath.Join(home(), ".local", "share")
	}
	return filepath.Join(base, "asciilauncher")
}

// ConfigPath is where config.json is read from.
func ConfigPath() string {
	if v := os.Getenv("ASCIILAUNCHER_CONFIG"); v != "" {
		return v
	}
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return filepath.Join(Dir(), "config.json")
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		base = filepath.Join(home(), ".config")
	}
	return filepath.Join(base, "asciilauncher", "config.json")
}

func home() string {
	h, _ := os.UserHomeDir()
	return h
}

// Load reads the config (missing file = defaults).
func Load() Config {
	var c Config
	if data, err := os.ReadFile(ConfigPath()); err == nil {
		json.Unmarshal(data, &c)
	}
	return c
}

// WriteDefault creates a starter config.json if there is none.
func WriteDefault() (string, error) {
	p := ConfigPath()
	if _, err := os.Stat(p); err == nil {
		return p, nil
	}
	t := true
	c := Config{ApproachMs: 900, HoldMs: 750, ExitMs: 380, FPS: 60, Spin: &t, Ring: &t, HUD: &t, Glow: &t,
		Background: "#09090b", Opacity: 0.9, HandColor: "#e9e6e1", Cols: 200, Rows: 54, Width: 0.62,
		Terminal: "auto", WindowsStyle: "overlay", Disabled: []string{}, Logos: map[string]string{}}
	data, _ := json.MarshalIndent(c, "", "  ")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return p, err
	}
	return p, os.WriteFile(p, append(data, '\n'), 0o644)
}

func boolOr(b *bool, d bool) bool {
	if b == nil {
		return d
	}
	return *b
}

// AnimOptions converts the config into animation options.
func (c Config) AnimOptions() anim.Options {
	o := anim.Defaults()
	if c.ApproachMs > 0 {
		o.Approach = time.Duration(c.ApproachMs) * time.Millisecond
	}
	if c.HoldMs > 0 {
		o.Hold = time.Duration(c.HoldMs) * time.Millisecond
	}
	if c.ExitMs > 0 {
		o.Exit = time.Duration(c.ExitMs) * time.Millisecond
	}
	o.Spin = boolOr(c.Spin, true)
	o.Ring = boolOr(c.Ring, true)
	o.HUD = boolOr(c.HUD, true)
	o.Glow = boolOr(c.Glow, true)
	if c.HandColor != "" {
		o.HandTint = render.Hex(c.HandColor)
	}
	return o
}

// Canvas returns the canvas size for windows the launcher opens itself.
func (c Config) Canvas() (int, int) {
	w, h := c.Cols, c.Rows
	if w < 60 {
		w = 200
	}
	if h < 20 {
		h = 54
	}
	return w, h
}

// FrameRate returns the target frames per second.
func (c Config) FrameRate() int {
	if c.FPS < 10 || c.FPS > 240 {
		return 60
	}
	return c.FPS
}

// BG returns the window background colour.
func (c Config) BG() render.RGB {
	if c.Background != "" {
		return render.Hex(c.Background)
	}
	return render.Hex("#09090b")
}

// Alpha returns the window opacity.
func (c Config) Alpha() float64 {
	if c.Opacity <= 0 || c.Opacity > 1 {
		return 0.9
	}
	return c.Opacity
}

// IsDisabled reports whether the app id was switched off.
func (c Config) IsDisabled(id string) bool {
	for _, d := range c.Disabled {
		if d == id {
			return true
		}
	}
	return false
}
