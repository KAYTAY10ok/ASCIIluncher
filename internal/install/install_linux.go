//go:build !windows && !darwin

package install

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/apps"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/config"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/launch"
)

func userAppsDir() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		base = filepath.Join(home(), ".local", "share")
	}
	return filepath.Join(base, "applications")
}

// appDirs lists the application directories in XDG precedence order.
func appDirs() []string {
	dirs := []string{userAppsDir()}
	data := os.Getenv("XDG_DATA_DIRS")
	if data == "" {
		data = "/usr/local/share:/usr/share"
	}
	extra := []string{
		filepath.Join(home(), ".local/share/flatpak/exports/share"),
		"/var/lib/flatpak/exports/share",
		"/var/lib/snapd/desktop",
	}
	seen := map[string]bool{dirs[0]: true}
	for _, d := range append(strings.Split(data, ":"), extra...) {
		if d == "" {
			continue
		}
		p := filepath.Join(d, "applications")
		if !seen[p] {
			seen[p] = true
			dirs = append(dirs, p)
		}
	}
	return dirs
}

// scanDesktop returns the effective entry for every desktop file id.
func scanDesktop() map[string]*desktopEntry {
	out := map[string]*desktopEntry{}
	for _, dir := range appDirs() {
		filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(p, ".desktop") {
				return nil
			}
			rel, _ := filepath.Rel(dir, p)
			id := strings.TrimSuffix(strings.ReplaceAll(rel, string(filepath.Separator), "-"), ".desktop")
			if _, ok := out[id]; ok {
				return nil // shadowed by a higher-precedence directory
			}
			if e, err := parseDesktop(p, id); err == nil {
				out[id] = e
			}
			return nil
		})
	}
	return out
}

// original returns the entry an override of ours was generated from.
func original(e *desktopEntry) *desktopEntry {
	if !e.ours() {
		return e
	}
	src := e.Main["X-ASCIILauncher-Source"]
	if src == "" {
		return nil
	}
	o, err := parseDesktop(src, e.ID)
	if err != nil || o.ours() {
		return nil
	}
	return o
}

func matchesApp(a *apps.App, e *desktopEntry) bool {
	if !e.isApp() || strings.EqualFold(e.Main["Hidden"], "true") {
		return false
	}
	for _, id := range a.Linux.DesktopIDs {
		if strings.EqualFold(id, e.ID) {
			return true
		}
	}
	// url handlers and similar helper entries are not the app itself
	if strings.EqualFold(e.Main["NoDisplay"], "true") {
		return false
	}
	for _, n := range execNames(e.Main["Exec"]) {
		if apps.Match(a.Linux.ExecRe, n) {
			return true
		}
		for _, id := range a.Linux.DesktopIDs {
			if strings.EqualFold(id, n) {
				return true
			}
		}
	}
	return apps.Match(a.Linux.NameRe, e.Main["Name"])
}

func targetFromExec(exec string) launch.Target {
	args := stripFieldCodes(splitExec(exec))
	if len(args) == 0 {
		return launch.Target{}
	}
	return launch.Target{Exe: args[0], Args: args[1:]}
}

type linuxApp struct {
	app     *apps.App
	entries []*desktopEntry // originals
	target  launch.Target
}

// Detect lists the supported applications installed for this user.
func Detect(cfg config.Config) []Found {
	var out []Found
	for _, la := range detectLinux(cfg) {
		where := la.target.Exe
		if len(la.entries) > 0 {
			where = la.entries[0].Path
		}
		out = append(out, Found{App: la.app, Target: la.target, Where: where})
	}
	return out
}

func detectLinux(cfg config.Config) []*linuxApp {
	entries := scanDesktop()
	ids := make([]string, 0, len(entries))
	for id := range entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var out []*linuxApp
	claimed := map[string]bool{}
	for i := range apps.Catalog {
		a := &apps.Catalog[i]
		if cfg.IsDisabled(a.ID) || (a.Linux.DesktopIDs == nil && a.Linux.NameRe == "" && a.Linux.ExecRe == "") {
			continue
		}
		la := &linuxApp{app: a}
		for _, id := range ids {
			if claimed[id] {
				continue
			}
			o := original(entries[id])
			if o == nil || !matchesApp(a, o) {
				continue
			}
			claimed[id] = true
			la.entries = append(la.entries, o)
		}
		if len(la.entries) > 0 {
			la.target = targetFromExec(la.entries[0].Main["Exec"])
		} else {
			// no menu entry, but maybe a command (e.g. an AppImage in PATH)
			for _, c := range a.Linux.Commands {
				if p := launch.LookPathExcluding(c, BinDir()); p != "" {
					la.target = launch.Target{Exe: p}
					break
				}
			}
		}
		if !la.target.Empty() {
			out = append(out, la)
		}
	}
	return out
}

func desktopDir() string {
	if out, err := exec.Command("xdg-user-dir", "DESKTOP").Output(); err == nil {
		if d := strings.TrimSpace(string(out)); d != "" && d != home() {
			return d
		}
	}
	return filepath.Join(home(), "Desktop")
}

// Install wires the launcher into every detected application.
func Install(cfg config.Config, opt Options) error {
	self, _, err := selfPaths()
	if err != nil {
		return err
	}
	dir := config.Dir()
	launcher := filepath.Join(dir, exeName())
	if opt.DryRun {
		launcher = self
	}
	old := LoadState()
	if !opt.DryRun {
		// Undo the previous run first so repeated installs stay clean.
		restoreAll(old, opt, false)
		if !samePath(self, launcher) {
			if err := copyFile(self, launcher); err != nil {
				return fmt.Errorf("copie du binaire: %w", err)
			}
			os.Chmod(launcher, 0o755)
		}
	}
	st := &State{Version: opt.Version, Launcher: launcher, Apps: map[string]*AppState{}}
	found := detectLinux(cfg)
	if len(found) == 0 {
		opt.logf("Aucune application compatible trouvée.\n")
	}
	userDir := userAppsDir()
	deskDir := desktopDir()
	for _, la := range found {
		as := &AppState{ID: la.app.ID, Name: la.app.Name, Target: la.target}
		st.Apps[la.app.ID] = as
		opt.logf("  + %-20s %s\n", la.app.Name, la.target.Exe)
		for _, e := range la.entries {
			source := e.Path
			dst := filepath.Join(userDir, e.ID+".desktop")
			edit := Edit{Path: dst, Created: true}
			if samePath(e.Path, dst) {
				// user-level original: keep a copy, rewrite in place
				backup := filepath.Join(backupDir(), "applications", e.ID+".desktop")
				edit = Edit{Path: dst, Backup: backup}
				source = backup
				if !opt.DryRun {
					if err := copyFile(e.Path, backup); err != nil {
						opt.logf("    ! %s: %v\n", e.Path, err)
						continue
					}
				}
			}
			if !opt.DryRun {
				os.MkdirAll(userDir, 0o755)
				if err := os.WriteFile(dst, []byte(e.rewrite(launcher, la.app.ID, source)), 0o644); err != nil {
					opt.logf("    ! %s: %v\n", dst, err)
					continue
				}
			}
			as.Edits = append(as.Edits, edit)
			opt.logf("      menu     %s\n", dst)
		}
		// desktop icons
		if des, err := os.ReadDir(deskDir); err == nil {
			for _, de := range des {
				if !strings.HasSuffix(de.Name(), ".desktop") {
					continue
				}
				p := filepath.Join(deskDir, de.Name())
				e, err := parseDesktop(p, strings.TrimSuffix(de.Name(), ".desktop"))
				if err != nil || e.ours() || !matchesApp(la.app, e) {
					continue
				}
				backup := filepath.Join(backupDir(), "desktop", de.Name())
				if !opt.DryRun {
					if err := copyFile(p, backup); err != nil {
						continue
					}
					os.WriteFile(p, []byte(e.rewrite(launcher, la.app.ID, backup)), 0o755)
					os.Chmod(p, 0o755)
					if g, err := exec.LookPath("gio"); err == nil {
						exec.Command(g, "set", p, "metadata::trusted", "true").Run()
					}
				}
				as.Edits = append(as.Edits, Edit{Path: p, Backup: backup})
				opt.logf("      bureau   %s\n", p)
			}
		}
		as.Shims = writeShims(launcher, la.app, la.app.Linux.Commands, opt)
	}
	if opt.DryRun {
		return nil
	}
	st.RcFiles = addPathToShells(opt)
	if p, err := writeAutostart(launcher); err == nil {
		st.Extra = append(st.Extra, Edit{Path: p, Created: true})
	}
	if p, err := config.WriteDefault(); err == nil {
		opt.logf("\nConfiguration : %s\n", p)
	}
	refreshMenus(userDir)
	return st.save()
}

// writeAutostart re-applies the launchers at each login, so apps installed
// or updated later are picked up without the user doing anything.
func writeAutostart(launcher string) (string, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		base = filepath.Join(home(), ".config")
	}
	p := filepath.Join(base, "autostart", "asciilauncher-repair.desktop")
	body := "[Desktop Entry]\nType=Application\nName=ASCII Launcher (repair)\n" +
		"Comment=Re-applies the ASCII launch animation to newly installed or updated apps\n" +
		"Exec=" + quoteExecArg(launcher) + " repair --quiet\n" +
		"NoDisplay=true\nTerminal=false\nX-GNOME-Autostart-enabled=true\nX-ASCIILauncher=true\n"
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return "", err
	}
	return p, os.WriteFile(p, []byte(body), 0o644)
}

func refreshMenus(userDir string) {
	if p, err := exec.LookPath("update-desktop-database"); err == nil {
		exec.Command(p, "-q", userDir).Run()
	}
	for _, k := range []string{"kbuildsycoca6", "kbuildsycoca5"} {
		if p, err := exec.LookPath(k); err == nil {
			c := exec.Command(p)
			c.Start()
			go c.Wait()
			break
		}
	}
}

// Uninstall restores everything and removes the launcher's files.
func Uninstall(opt Options) error {
	st := LoadState()
	restoreAll(st, opt, true)
	refreshMenus(userAppsDir())
	os.RemoveAll(BinDir())
	os.RemoveAll(backupDir())
	os.Remove(statePath())
	os.Remove(filepath.Join(config.Dir(), exeName()))
	os.Remove(config.Dir())
	opt.logf("ASCII Launcher a été retiré. Raccourcis et menus d'origine restaurés.\n")
	opt.logf("(La configuration %s est conservée.)\n", config.ConfigPath())
	return nil
}

// ApplyPlan is only used on Windows.
func ApplyPlan(string, string) error { return fmt.Errorf("windows only") }
