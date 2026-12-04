//go:build darwin

package install

import (
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/apps"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/config"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/launch"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/macos"
)

// On macOS applications are signed bundles that must not be modified, so
// instead of rewriting shortcuts the launcher runs a small background agent
// ("asciilauncher watch", a LaunchAgent) that notices when one of the
// listed applications starts — from the Dock, Launchpad, Finder, Spotlight,
// a terminal… — and plays the animation above it while it loads.

// AgentLabel is the launchd label of the background watcher.
const AgentLabel = "com.asciilauncher.watch"

func agentPath() string {
	return filepath.Join(home(), "Library", "LaunchAgents", AgentLabel+".plist")
}

type macApp struct {
	app  *apps.App
	path string
}

func (m macApp) target() launch.Target {
	return launch.Target{Exe: "/usr/bin/open", Args: []string{"-a", m.path}}
}

func detectMac(cfg config.Config) []macApp {
	var out []macApp
	for i := range apps.Catalog {
		a := &apps.Catalog[i]
		if cfg.IsDisabled(a.ID) || (len(a.Mac.BundleIDs) == 0 && a.Mac.NameRe == "") {
			continue
		}
		path := ""
		for _, id := range a.Mac.BundleIDs {
			if p := macos.AppPath(id); p != "" {
				path = p
				break
			}
		}
		if path == "" {
			path = findBundle(a)
		}
		if path != "" {
			out = append(out, macApp{app: a, path: path})
		}
	}
	return out
}

// findBundle looks for the app by name in the usual folders (used when
// Launch Services does not know the bundle identifier).
func findBundle(a *apps.App) string {
	dirs := []string{"/Applications", filepath.Join(home(), "Applications"), "/Applications/Setapp"}
	for _, d := range dirs {
		entries, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range entries {
			n, ok := strings.CutSuffix(e.Name(), ".app")
			if ok && apps.Match(a.Mac.NameRe, n) {
				return filepath.Join(d, e.Name())
			}
		}
	}
	return ""
}

// Detect lists the supported applications installed on this Mac.
func Detect(cfg config.Config) []Found {
	var out []Found
	for _, m := range detectMac(cfg) {
		out = append(out, Found{App: m.app, Target: m.target(), Where: m.path})
	}
	return out
}

// Install copies the launcher, writes the console commands and starts the
// background agent.
func Install(cfg config.Config, opt Options) error {
	self, _, err := selfPaths()
	if err != nil {
		return err
	}
	launcher := filepath.Join(config.Dir(), exeName())
	if opt.DryRun {
		launcher = self
	}
	old := LoadState()
	if !opt.DryRun {
		restoreAll(old, opt, false)
		if !samePath(self, launcher) {
			if err := copyFile(self, launcher); err != nil {
				return fmt.Errorf("copie du binaire: %w", err)
			}
			os.Chmod(launcher, 0o755)
		}
	}
	st := &State{Version: opt.Version, Launcher: launcher, Apps: map[string]*AppState{}}
	found := detectMac(cfg)
	if len(found) == 0 {
		opt.logf("Aucune application compatible trouvée pour l'instant (elles seront prises en charge dès leur installation).\n")
	}
	for _, m := range found {
		as := &AppState{ID: m.app.ID, Name: m.app.Name, Target: m.target()}
		st.Apps[m.app.ID] = as
		opt.logf("  + %-20s %s\n", m.app.Name, m.path)
		as.Shims = writeShims(launcher, m.app, m.app.Mac.Commands, opt)
	}
	if opt.DryRun {
		return nil
	}
	st.RcFiles = addPathToShells(opt)
	if err := startAgent(launcher); err != nil {
		opt.logf("\n  ! surveillance des lancements : %v\n", err)
	} else {
		opt.logf("\n  Surveillance des lancements active (Dock, Launchpad, Finder, Spotlight, terminal).\n")
		opt.logf("  macOS peut afficher « Élément d'arrière-plan ajouté » : c'est ce petit agent.\n")
	}
	st.Extra = append(st.Extra, Edit{Path: agentPath(), Created: true})
	if p, err := config.WriteDefault(); err == nil {
		opt.logf("\nConfiguration : %s\n", p)
	}
	return st.save()
}

func xmlText(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

// startAgent writes the LaunchAgent and (re)loads it in the user's session.
func startAgent(launcher string) error {
	p := agentPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	logPath := filepath.Join(config.Dir(), "watch.log")
	body := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>` + AgentLabel + `</string>
	<key>ProgramArguments</key>
	<array>
		<string>` + xmlText(launcher) + `</string>
		<string>watch</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<dict>
		<key>SuccessfulExit</key>
		<false/>
	</dict>
	<key>LimitLoadToSessionType</key>
	<string>Aqua</string>
	<key>ProcessType</key>
	<string>Interactive</string>
	<key>StandardErrorPath</key>
	<string>` + xmlText(logPath) + `</string>
</dict>
</plist>
`
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		return err
	}
	stopAgent()
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	var err error
	for i := 0; i < 4; i++ {
		var out []byte
		out, err = exec.Command("launchctl", "bootstrap", domain, p).CombinedOutput()
		if err == nil {
			return nil
		}
		err = fmt.Errorf("launchctl bootstrap: %v %s", err, strings.TrimSpace(string(out)))
		time.Sleep(300 * time.Millisecond) // the previous instance may still be stopping
	}
	// older systems
	if exec.Command("launchctl", "load", "-w", p).Run() == nil {
		return nil
	}
	return err
}

func stopAgent() {
	exec.Command("launchctl", "bootout", fmt.Sprintf("gui/%d/%s", os.Getuid(), AgentLabel)).Run()
	exec.Command("launchctl", "unload", agentPath()).Run()
}

// Uninstall stops the agent and removes everything the installer added.
func Uninstall(opt Options) error {
	st := LoadState()
	stopAgent()
	restoreAll(st, opt, true)
	os.Remove(agentPath())
	os.RemoveAll(BinDir())
	os.RemoveAll(backupDir())
	os.RemoveAll(filepath.Join(config.Dir(), "claims"))
	for _, f := range []string{"watch.lock", "watch.log", "asciilauncher.log"} {
		os.Remove(filepath.Join(config.Dir(), f))
	}
	os.Remove(statePath())
	os.Remove(filepath.Join(config.Dir(), exeName()))
	os.Remove(config.Dir())
	opt.logf("ASCII Launcher a été retiré (agent d'arrière-plan arrêté, commandes console supprimées).\n")
	opt.logf("(La configuration %s est conservée.)\n", config.ConfigPath())
	return nil
}

// ApplyPlan is only used on Windows.
func ApplyPlan(string, string) error { return fmt.Errorf("windows only") }
