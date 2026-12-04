// Package install finds the supported applications on this computer and
// wires the launcher in front of them: shortcuts, application menu entries
// and console commands. Everything it changes is recorded in state.json so
// that "uninstall" can put it all back.
package install

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/apps"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/config"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/launch"
)

// Edit is one file the installer changed or created.
type Edit struct {
	Path    string `json:"path"`
	Backup  string `json:"backup,omitempty"`  // copy of the original, restored on uninstall
	Created bool   `json:"created,omitempty"` // the file did not exist before: deleted on uninstall
	Common  bool   `json:"common,omitempty"`  // all-users location (needs admin)
}

// AppState records what was done for one application.
type AppState struct {
	ID     string        `json:"id"`
	Name   string        `json:"name"`
	Target launch.Target `json:"target"`
	Edits  []Edit        `json:"edits,omitempty"`
	Shims  []string      `json:"shims,omitempty"`
}

// State is state.json.
type State struct {
	Version   string               `json:"version"`
	Launcher  string               `json:"launcher"`
	LauncherW string               `json:"launcher_gui,omitempty"`
	Apps      map[string]*AppState `json:"apps"`
	RcFiles   []string             `json:"rc_files,omitempty"`
	Extra     []Edit               `json:"extra,omitempty"` // icons, profiles, fragments...
}

// Paths used by the installer.
func statePath() string  { return filepath.Join(config.Dir(), "state.json") }
func BinDir() string     { return filepath.Join(config.Dir(), "bin") }
func backupDir() string  { return filepath.Join(config.Dir(), "backup") }
func iconDir() string    { return filepath.Join(config.Dir(), "icons") }
func exeName() string    { return withExe("asciilauncher") }
func exeNameGUI() string { return withExe("asciilauncherw") }

func withExe(s string) string {
	if runtime.GOOS == "windows" {
		return s + ".exe"
	}
	return s
}

// LoadState reads state.json (empty state when missing).
func LoadState() *State {
	st := &State{Apps: map[string]*AppState{}}
	if data, err := os.ReadFile(statePath()); err == nil {
		json.Unmarshal(data, st)
	}
	if st.Apps == nil {
		st.Apps = map[string]*AppState{}
	}
	return st
}

func (s *State) save() error {
	if err := os.MkdirAll(config.Dir(), 0o755); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(s, "", "  ")
	return os.WriteFile(statePath(), append(data, '\n'), 0o644)
}

// TargetFor returns the recorded way to start an installed app.
func TargetFor(id string) (launch.Target, bool) {
	st := LoadState()
	if a, ok := st.Apps[id]; ok && !a.Target.Empty() {
		return a.Target, true
	}
	return launch.Target{}, false
}

// Options control an install run.
type Options struct {
	Quiet     bool
	DryRun    bool
	NoElevate bool // Windows: never ask for admin rights
	Out       io.Writer
	Version   string
}

func (o *Options) logf(format string, a ...any) {
	if o.Quiet || o.Out == nil {
		return
	}
	fmt.Fprintf(o.Out, format, a...)
}

// Found is a detected application.
type Found struct {
	App    *apps.App
	Target launch.Target
	Where  string // human description of where it was found
}

// selfPaths returns the running executable and its GUI twin (Windows).
func selfPaths() (string, string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", "", err
	}
	exe, _ = filepath.EvalSymlinks(exe)
	gui := filepath.Join(filepath.Dir(exe), exeNameGUI())
	return exe, gui, nil
}

// copyFile copies src to dst (creating folders), keeping the mode.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, st.Mode()|0o200)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

func samePath(a, b string) bool {
	ca, _ := filepath.Abs(a)
	cb, _ := filepath.Abs(b)
	if runtime.GOOS == "windows" {
		return equalFold(ca, cb)
	}
	return ca == cb
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		x, y := a[i], b[i]
		if 'A' <= x && x <= 'Z' {
			x += 'a' - 'A'
		}
		if 'A' <= y && y <= 'Z' {
			y += 'a' - 'A'
		}
		if x != y {
			return false
		}
	}
	return true
}

// sortedIDs returns the state's app ids in catalog order.
func (s *State) sortedIDs() []string {
	order := map[string]int{}
	for i, a := range apps.Catalog {
		order[a.ID] = i
	}
	var ids []string
	for id := range s.Apps {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return order[ids[i]] < order[ids[j]] })
	return ids
}

// Status prints what is installed.
func Status(w io.Writer) {
	st := LoadState()
	if len(st.Apps) == 0 {
		fmt.Fprintln(w, "ASCII Launcher n'est branché sur aucune application (lancez: asciilauncher install).")
		return
	}
	fmt.Fprintf(w, "ASCII Launcher %s — %s\n", st.Version, st.Launcher)
	for _, id := range st.sortedIDs() {
		a := st.Apps[id]
		fmt.Fprintf(w, "  %-14s %-22s %d raccourci(s), %d commande(s)\n", a.ID, a.Name, len(a.Edits), len(a.Shims))
	}
}
