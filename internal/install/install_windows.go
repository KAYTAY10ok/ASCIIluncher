//go:build windows

package install

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/apps"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/assets"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/config"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/launch"
)

//go:embed ps/scan.ps1
var scanPS string

//go:embed ps/apply.ps1
var applyPS string

type lnk struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Scope   string `json:"scope"`
	Kind    string `json:"kind"`
	Target  string `json:"target"`
	Args    string `json:"args"`
	Workdir string `json:"workdir"`
	Icon    string `json:"icon"`
}

type startApp struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

type scanResult struct {
	Links           []lnk           `json:"-"`
	StartApps       []startApp      `json:"-"`
	RawLinks        json.RawMessage `json:"links"`
	RawStart        json.RawMessage `json:"startApps"`
	Elevated        bool            `json:"elevated"`
	ExecutionPolicy string          `json:"executionPolicy"`
	Documents       string          `json:"documents"`
	Programs        string          `json:"programs"`
	Desktop         string          `json:"desktop"`
}

// unmarshalList accepts a JSON array or a single object (PowerShell 5
// unwraps one-element arrays).
func unmarshalList[T any](raw json.RawMessage) []T {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if raw[0] == '[' {
		var out []T
		json.Unmarshal(raw, &out)
		return out
	}
	var one T
	if json.Unmarshal(raw, &one) == nil {
		return []T{one}
	}
	return nil
}

type planOp struct {
	Op                string `json:"op"`
	Path              string `json:"path"`
	Backup            string `json:"backup,omitempty"`
	Target            string `json:"target,omitempty"`
	Args              string `json:"args,omitempty"`
	Workdir           string `json:"workdir,omitempty"`
	Icon              string `json:"icon,omitempty"`
	Description       string `json:"description,omitempty"`
	RemoveEmptyParent bool   `json:"removeEmptyParent,omitempty"`
}

type opResult struct {
	Path  string `json:"path"`
	OK    bool   `json:"ok"`
	Error string `json:"error"`
}

// powershell runs one of the embedded scripts with -File (bypassing the
// execution policy for this process only) and no visible window.
func powershell(script string, args ...string) error {
	_, err := powershellOut(script, args...)
	return err
}

// powershellOut runs a script and also returns what it printed.
func powershellOut(script string, args ...string) (string, error) {
	dir, err := os.MkdirTemp("", "asciilauncher-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	p := filepath.Join(dir, "script.ps1")
	// UTF-8 with BOM so Windows PowerShell 5 reads accents correctly.
	if err := os.WriteFile(p, append([]byte{0xEF, 0xBB, 0xBF}, []byte(script)...), 0o644); err != nil {
		return "", err
	}
	ps := filepath.Join(os.Getenv("SystemRoot"), `System32\WindowsPowerShell\v1.0\powershell.exe`)
	if _, err := os.Stat(ps); err != nil {
		ps = "powershell.exe"
	}
	cmd := exec.Command(ps, append([]string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", p}, args...)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.Env = windowsPowerShellEnv()
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		return text, fmt.Errorf("powershell: %v: %s", err, text)
	}
	return text, nil
}

// windowsPowerShellEnv is our environment without PSModulePath: when the
// launcher is started from PowerShell 7, that variable points Windows
// PowerShell 5 at PowerShell 7's modules, which it cannot load
// (Get-ExecutionPolicy, Get-StartApps... then fail). Without it, Windows
// PowerShell rebuilds its own default.
func windowsPowerShellEnv() []string {
	var env []string
	for _, e := range os.Environ() {
		if len(e) > len("PSModulePath=") && strings.EqualFold(e[:len("PSModulePath=")], "PSModulePath=") {
			continue
		}
		env = append(env, e)
	}
	return env
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	return json.Unmarshal(data, v)
}

func scan() (*scanResult, error) {
	out := filepath.Join(os.TempDir(), fmt.Sprintf("asciilauncher-scan-%d.json", os.Getpid()))
	defer os.Remove(out)
	printed, err := powershellOut(scanPS, "-OutFile", out)
	if err != nil {
		return nil, err
	}
	var r scanResult
	if err := readJSON(out, &r); err != nil {
		if printed != "" {
			return nil, fmt.Errorf("analyse des raccourcis: %v (%s)", err, printed)
		}
		return nil, fmt.Errorf("analyse des raccourcis: %v", err)
	}
	r.Links = unmarshalList[lnk](r.RawLinks)
	r.StartApps = unmarshalList[startApp](r.RawStart)
	return &r, nil
}

func applyPlan(plan []planOp) ([]opResult, error) {
	if len(plan) == 0 {
		return nil, nil
	}
	dir, err := os.MkdirTemp("", "asciilauncher-plan-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	in, out := filepath.Join(dir, "plan.json"), filepath.Join(dir, "result.json")
	data, _ := json.Marshal(plan)
	os.WriteFile(in, data, 0o644)
	if err := powershell(applyPS, "-PlanFile", in, "-OutFile", out); err != nil {
		return nil, err
	}
	var res []opResult
	raw, _ := os.ReadFile(out)
	res = unmarshalList[opResult](bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF}))
	return res, nil
}

// ApplyPlan is the elevated half of an install: it runs in an
// administrator process started by applyPlanElevated.
func ApplyPlan(planFile, outFile string) error {
	var plan []planOp
	if err := readJSON(planFile, &plan); err != nil {
		return err
	}
	res, err := applyPlan(plan)
	if err != nil {
		return err
	}
	data, _ := json.Marshal(res)
	return os.WriteFile(outFile, data, 0o644)
}

// applyPlanElevated asks for administrator rights (UAC) to change the
// all-users shortcuts.
func applyPlanElevated(plan []planOp, gui string) ([]opResult, error) {
	if len(plan) == 0 {
		return nil, nil
	}
	dir, err := os.MkdirTemp("", "asciilauncher-elev-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	in, out := filepath.Join(dir, "plan.json"), filepath.Join(dir, "result.json")
	data, _ := json.Marshal(plan)
	os.WriteFile(in, data, 0o644)
	script := fmt.Sprintf("param()\n$p = Start-Process -FilePath %s -ArgumentList @('apply-plan', %s, %s) -Verb RunAs -Wait -PassThru\nexit $p.ExitCode\n",
		psQuote(gui), psQuote(`"`+in+`"`), psQuote(`"`+out+`"`))
	if err := powershell(script); err != nil {
		return nil, errors.New("droits administrateur refusés")
	}
	var res []opResult
	if err := readJSON(out, &res); err != nil {
		return nil, errors.New("droits administrateur refusés")
	}
	return res, nil
}

func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func expand(p string) string {
	re := regexp.MustCompile(`%([^%]+)%`)
	return re.ReplaceAllStringFunc(p, func(m string) string {
		return os.Getenv(strings.Trim(m, "%"))
	})
}

func exists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func appPath(exe string) string {
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		k, err := registry.OpenKey(root, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\`+exe, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, err := k.GetStringValue("")
		k.Close()
		if err == nil {
			v = strings.Trim(expand(v), `"`)
			if exists(v) {
				return v
			}
		}
	}
	return ""
}

func vswhere() []string {
	vw := expand(`%ProgramFiles(x86)%\Microsoft Visual Studio\Installer\vswhere.exe`)
	if !exists(vw) {
		return nil
	}
	cmd := exec.Command(vw, "-all", "-prerelease", "-products", "*", "-property", "productPath")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	var res []string
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(l); l != "" && exists(l) {
			res = append(res, l)
		}
	}
	return res
}

type winApp struct {
	app    *apps.App
	target launch.Target
	links  []lnk
}

func isOurs(target string) bool {
	b := strings.ToLower(filepath.Base(target))
	return b == "asciilauncher.exe" || b == "asciilauncherw.exe"
}

func detectWindows(cfg config.Config, sc *scanResult) []*winApp {
	var out []*winApp
	for i := range apps.Catalog {
		a := &apps.Catalog[i]
		if cfg.IsDisabled(a.ID) {
			continue
		}
		w := a.Win
		wa := &winApp{app: a}
		var exe string
		for _, p := range w.Exes {
			if p = expand(p); exists(p) {
				exe = p
				break
			}
		}
		if exe == "" && w.VSWhere {
			if vs := vswhere(); len(vs) > 0 {
				exe = vs[0]
			}
		}
		if exe == "" {
			for _, n := range w.AppPaths {
				if p := appPath(n); p != "" {
					exe = p
					break
				}
			}
		}
		var aumid string
		if w.StartName != "" && sc != nil {
			for _, s := range sc.StartApps {
				if strings.Contains(s.ID, "!") && apps.Match(w.StartName, s.Name) {
					aumid = s.ID
					break
				}
			}
		}
		if sc != nil {
			for _, l := range sc.Links {
				if isOurs(l.Target) {
					continue
				}
				t := strings.ToLower(l.Target)
				byTarget := t != "" && apps.Match(w.TargetRe, t) && exists(l.Target)
				noTarget := t == "" || strings.HasSuffix(t, `\explorer.exe`)
				byName := noTarget && aumid != "" && apps.Match(w.LnkName, l.Name)
				if byTarget || byName {
					wa.links = append(wa.links, l)
					if exe == "" && byTarget {
						exe = l.Target
					}
				}
			}
		}
		switch {
		case exe != "":
			wa.target = launch.Target{Exe: exe}
		case aumid != "":
			wa.target = launch.Target{AUMID: aumid}
		default:
			continue
		}
		out = append(out, wa)
	}
	return out
}

// Detect lists the supported applications installed on this PC.
func Detect(cfg config.Config) []Found {
	sc, _ := scan()
	var out []Found
	for _, wa := range detectWindows(cfg, sc) {
		where := wa.target.Exe
		if where == "" {
			where = "Microsoft Store: " + wa.target.AUMID
		}
		out = append(out, Found{App: wa.app, Target: wa.target, Where: where})
	}
	return out
}

func backupName(path string) string {
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(path)))
	return fmt.Sprintf("%08x_%s", h.Sum32(), filepath.Base(path))
}

func quoteArg(s string) string {
	if s == "" || strings.ContainsAny(s, " \t\"") {
		return syscall.EscapeArg(s)
	}
	return s
}

// launchArgs builds the shortcut arguments that reproduce the original
// shortcut through the launcher.
func launchArgs(id string, l lnk, aumid string) string {
	if aumid != "" && (l.Target == "" || strings.HasSuffix(strings.ToLower(l.Target), `\explorer.exe`)) {
		return "open " + id + " --aumid " + quoteArg(aumid)
	}
	s := "open " + id + " --exe " + quoteArg(l.Target)
	if strings.TrimSpace(l.Args) != "" {
		s += " --args64 " + base64.RawURLEncoding.EncodeToString([]byte(l.Args))
	}
	return s
}

// Install wires the launcher into every detected application.
func Install(cfg config.Config, opt Options) error {
	self, selfGUI, err := selfPaths()
	if err != nil {
		return err
	}
	dir := config.Dir()
	launcher := filepath.Join(dir, exeName())
	launcherW := filepath.Join(dir, exeNameGUI())
	if !exists(selfGUI) && !exists(launcherW) {
		return fmt.Errorf("%s introuvable à côté de %s (utilisez le zip de la release)", exeNameGUI(), self)
	}
	opt.logf("Analyse des raccourcis et des applications…\n")
	sc, err := scan()
	if err != nil {
		return err
	}
	old := LoadState()
	kept := map[string][]Edit{}
	if !opt.DryRun {
		kept = restoreAllWindows(old, opt, sc.Elevated, false)
		os.MkdirAll(dir, 0o755)
		if !samePath(self, launcher) {
			if err := copyFile(self, launcher); err != nil {
				return fmt.Errorf("copie de %s: %w", exeName(), err)
			}
		}
		if exists(selfGUI) && !samePath(selfGUI, launcherW) {
			if err := copyFile(selfGUI, launcherW); err != nil {
				return fmt.Errorf("copie de %s: %w", exeNameGUI(), err)
			}
		}
	}
	found := detectWindows(cfg, sc)
	st := &State{Version: opt.Version, Launcher: launcher, LauncherW: launcherW, Apps: map[string]*AppState{}}
	var userPlan, commonPlan []planOp
	owner := map[string]string{} // shortcut path -> app id
	for _, wa := range found {
		as := &AppState{ID: wa.app.ID, Name: wa.app.Name, Target: wa.target}
		st.Apps[wa.app.ID] = as
		label := wa.target.Exe
		if label == "" {
			label = "Store: " + wa.target.AUMID
		}
		opt.logf("  + %-20s %s\n", wa.app.Name, label)
		ico := filepath.Join(iconDir(), wa.app.ID+".ico")
		if !opt.DryRun {
			if data, err := assets.LogoPNG(wa.app.Logo); err == nil {
				os.MkdirAll(iconDir(), 0o755)
				os.WriteFile(ico, makeICO(data), 0o644)
			}
		}
		for _, l := range wa.links {
			icon := l.Icon
			if strings.TrimSpace(icon) == "" || strings.HasPrefix(icon, ",") {
				if l.Target != "" && !strings.HasSuffix(strings.ToLower(l.Target), `\explorer.exe`) {
					icon = l.Target + ",0"
				} else {
					icon = ico + ",0"
				}
			}
			op := planOp{Op: "patch", Path: l.Path, Backup: filepath.Join(backupDir(), "lnk", backupName(l.Path)),
				Target: launcherW, Args: launchArgs(wa.app.ID, l, wa.target.AUMID), Icon: icon, Workdir: l.Workdir}
			if op.Workdir == "" && wa.target.Exe != "" {
				op.Workdir = filepath.Dir(wa.target.Exe)
			}
			owner[l.Path] = wa.app.ID
			if l.Scope == "common" && !sc.Elevated {
				commonPlan = append(commonPlan, op)
			} else {
				userPlan = append(userPlan, op)
			}
		}
		// Store apps whose Start entry cannot be changed get a twin entry.
		if wa.target.AUMID != "" {
			p := filepath.Join(sc.Programs, "ASCII Launcher", wa.app.Name+".lnk")
			userPlan = append(userPlan, planOp{Op: "create", Path: p, Target: launcherW,
				Args: "open " + wa.app.ID + " --aumid " + quoteArg(wa.target.AUMID), Icon: ico + ",0",
				Description: wa.app.Name + " (ASCII Launcher)"})
			owner[p] = wa.app.ID
		}
		// console commands
		for _, c := range wa.app.Win.Commands {
			shim := filepath.Join(BinDir(), c+".cmd")
			real := launch.LookPathExcluding(c, BinDir())
			line := fmt.Sprintf(`"%s" open %s -- %%*`, launcher, wa.app.ID)
			if real != "" {
				line = fmt.Sprintf(`"%s" open %s --cmd %s -- %%*`, launcher, wa.app.ID, c)
			}
			body := "@echo off\r\nrem ASCII Launcher (genere) - retirer avec: asciilauncher uninstall\r\n" + line + "\r\nexit /b %ERRORLEVEL%\r\n"
			if !opt.DryRun {
				os.MkdirAll(BinDir(), 0o755)
				if os.WriteFile(shim, []byte(body), 0o644) != nil {
					continue
				}
			}
			as.Shims = append(as.Shims, shim)
		}
	}
	if opt.DryRun {
		for _, op := range append(userPlan, commonPlan...) {
			opt.logf("      %-7s %s\n", op.Op, op.Path)
		}
		return nil
	}
	record := func(plan []planOp, res []opResult, common bool) {
		for i, op := range plan {
			ok := i < len(res) && res[i].OK
			if !ok {
				msg := "échec"
				if i < len(res) {
					msg = res[i].Error
				}
				opt.logf("      ! %s: %s\n", op.Path, msg)
				continue
			}
			a := st.Apps[owner[op.Path]]
			e := Edit{Path: op.Path, Common: common}
			if op.Op == "patch" {
				e.Backup = op.Backup
			} else {
				e.Created = true
			}
			a.Edits = append(a.Edits, e)
			opt.logf("      raccourci %s\n", op.Path)
		}
	}
	// all-users shortcuts still pointing at the launcher from a previous run
	for id, edits := range kept {
		a := st.Apps[id]
		if a == nil {
			a = old.Apps[id]
			a = &AppState{ID: id, Name: a.Name, Target: a.Target}
			st.Apps[id] = a
		}
		a.Edits = append(a.Edits, edits...)
	}
	res, err := applyPlan(userPlan)
	if err != nil {
		opt.logf("  ! %v\n", err)
	}
	record(userPlan, res, sc.Elevated)
	if len(commonPlan) > 0 {
		if opt.NoElevate {
			opt.logf("\n  %d raccourci(s) « tous les utilisateurs » ignoré(s) (relancez en administrateur).\n", len(commonPlan))
		} else {
			opt.logf("\nDroits administrateur demandés pour %d raccourci(s) du menu Démarrer commun…\n", len(commonPlan))
			res, err := applyPlanElevated(commonPlan, launcherW)
			if err != nil {
				opt.logf("  ! %v — ces raccourcis restent inchangés.\n", err)
			} else {
				record(commonPlan, res, true)
			}
		}
	}

	opt.logf("\n")
	if addUserPath(BinDir()) {
		opt.logf("Commandes console ajoutées au PATH utilisateur : %s\n", BinDir())
	}
	st.Extra = append(st.Extra, writeProfiles(st, sc, launcher)...)
	setRunKey(launcherW)
	if strings.EqualFold(cfg.WindowsStyle, "terminal") {
		if p := writeTerminalFragment(cfg); p != "" {
			st.Extra = append(st.Extra, Edit{Path: p, Created: true})
		}
	}
	if p, err := config.WriteDefault(); err == nil {
		opt.logf("Configuration : %s\n", p)
	}
	return st.save()
}

// restoreAllWindows puts the recorded shortcuts back. All-users shortcuts
// need administrator rights: when they cannot be restored now (repair at
// logon, UAC declined) they are returned so the new state keeps them.
func restoreAllWindows(st *State, opt Options, elevated, removeAll bool) map[string][]Edit {
	kept := map[string][]Edit{}
	var user, common []planOp
	commonOwner := map[string]Edit{}
	commonID := map[string]string{}
	for _, id := range st.sortedIDs() {
		a := st.Apps[id]
		for _, e := range a.Edits {
			var op planOp
			switch {
			case e.Backup != "":
				if !exists(e.Backup) {
					continue
				}
				op = planOp{Op: "restore", Path: e.Path, Backup: e.Backup}
			case e.Created:
				op = planOp{Op: "delete", Path: e.Path, RemoveEmptyParent: true}
			default:
				continue
			}
			if e.Common && !elevated {
				common = append(common, op)
				commonOwner[e.Path] = e
				commonID[e.Path] = id
			} else {
				user = append(user, op)
			}
		}
		for _, s := range a.Shims {
			os.Remove(s)
		}
	}
	applyPlan(user)
	restored := map[string]bool{}
	if len(common) > 0 && !opt.NoElevate && st.LauncherW != "" && exists(st.LauncherW) {
		res, err := applyPlanElevated(common, st.LauncherW)
		if err != nil {
			opt.logf("  ! raccourcis communs non restaurés: %v\n", err)
		}
		for i, r := range res {
			if r.OK && i < len(common) {
				restored[common[i].Path] = true
			}
		}
	}
	for _, op := range common {
		if !restored[op.Path] {
			id := commonID[op.Path]
			kept[id] = append(kept[id], commonOwner[op.Path])
		}
	}
	if removeAll {
		for _, e := range st.Extra {
			if e.Created {
				os.Remove(e.Path)
			} else if strings.HasSuffix(strings.ToLower(e.Path), ".ps1") {
				if data, err := os.ReadFile(e.Path); err == nil {
					os.WriteFile(e.Path, []byte(removeBlock(string(data))), 0o644)
				}
			}
		}
	}
	return kept
}

const (
	rcBegin = "# >>> asciilauncher >>>"
	rcEnd   = "# <<< asciilauncher <<<"
)

func removeBlock(s string) string {
	for {
		i := strings.Index(s, rcBegin)
		if i < 0 {
			return s
		}
		j := strings.Index(s[i:], rcEnd)
		if j < 0 {
			return s
		}
		end := i + j + len(rcEnd)
		for end < len(s) && (s[end] == '\r' || s[end] == '\n') {
			end++
		}
		s = s[:i] + s[end:]
	}
}

// writeProfiles defines PowerShell functions for the console commands so
// they win even over programs found earlier in the system PATH. Only done
// where scripts are allowed to run, otherwise PowerShell would print an
// error at every start.
func writeProfiles(st *State, sc *scanResult, launcher string) []Edit {
	var funcs strings.Builder
	funcs.WriteString(rcBegin + "\r\n")
	n := 0
	for _, id := range st.sortedIDs() {
		a := st.Apps[id]
		for _, s := range a.Shims {
			c := strings.TrimSuffix(filepath.Base(s), ".cmd")
			flag := ""
			if launch.LookPathExcluding(c, BinDir()) != "" {
				flag = " --cmd " + c
			}
			fmt.Fprintf(&funcs, "function global:%s { & %s open %s%s -- @args }\r\n", c, psQuote(launcher), a.ID, flag)
			n++
		}
	}
	funcs.WriteString(rcEnd + "\r\n")
	if n == 0 || sc.Documents == "" {
		return nil
	}
	var edits []Edit
	targets := []struct {
		path    string
		allowed bool
	}{
		{filepath.Join(sc.Documents, "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1"),
			!strings.EqualFold(sc.ExecutionPolicy, "Restricted") && !strings.EqualFold(sc.ExecutionPolicy, "AllSigned")},
	}
	if _, err := exec.LookPath("pwsh.exe"); err == nil {
		targets = append(targets, struct {
			path    string
			allowed bool
		}{filepath.Join(sc.Documents, "PowerShell", "Microsoft.PowerShell_profile.ps1"), true})
	}
	for _, t := range targets {
		if !t.allowed {
			continue
		}
		data, _ := os.ReadFile(t.path)
		s := removeBlock(string(data))
		if s != "" && !strings.HasSuffix(s, "\n") {
			s += "\r\n"
		}
		os.MkdirAll(filepath.Dir(t.path), 0o755)
		if os.WriteFile(t.path, []byte(s+funcs.String()), 0o644) == nil {
			edits = append(edits, Edit{Path: t.path})
		}
	}
	return edits
}

var (
	user32                 = windows.NewLazySystemDLL("user32.dll")
	procSendMessageTimeout = user32.NewProc("SendMessageTimeoutW")
)

func broadcastEnvChange() {
	env, _ := windows.UTF16PtrFromString("Environment")
	const hwndBroadcast = 0xffff
	const wmSettingChange = 0x001A
	const smtoAbortIfHung = 0x0002
	var res uintptr
	procSendMessageTimeout.Call(hwndBroadcast, wmSettingChange, 0, uintptr(unsafe.Pointer(env)), smtoAbortIfHung, 3000, uintptr(unsafe.Pointer(&res)))
}

func addUserPath(dir string) bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	cur, _, _ := k.GetStringValue("Path")
	parts := []string{dir}
	for _, p := range strings.Split(cur, ";") {
		if p != "" && !strings.EqualFold(strings.TrimRight(p, `\`), strings.TrimRight(dir, `\`)) {
			parts = append(parts, p)
		}
	}
	if k.SetExpandStringValue("Path", strings.Join(parts, ";")) != nil {
		return false
	}
	broadcastEnvChange()
	return true
}

func removeUserPath(dir string) {
	k, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	cur, _, err := k.GetStringValue("Path")
	if err != nil {
		return
	}
	var parts []string
	for _, p := range strings.Split(cur, ";") {
		if p != "" && !strings.EqualFold(strings.TrimRight(p, `\`), strings.TrimRight(dir, `\`)) {
			parts = append(parts, p)
		}
	}
	k.SetExpandStringValue("Path", strings.Join(parts, ";"))
	broadcastEnvChange()
}

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// setRunKey re-applies the shortcuts at each logon: application updates
// sometimes recreate their shortcuts.
func setRunKey(gui string) {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	k.SetStringValue("ASCIILauncher", `"`+gui+`" repair --quiet`)
}

func deleteRunKey() {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	k.DeleteValue("ASCIILauncher")
}

// TerminalProfileName is the Windows Terminal profile used by the
// "terminal" style.
const TerminalProfileName = "ASCII Launcher"

func writeTerminalFragment(cfg config.Config) string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return ""
	}
	p := filepath.Join(base, "Microsoft", "Windows Terminal", "Fragments", "ASCIILauncher", "asciilauncher.json")
	frag := map[string]any{
		"profiles": []map[string]any{{
			"guid":                     "{5f8c0a77-6c2e-4b9b-9a51-a5c11a0c1e55}",
			"name":                     TerminalProfileName,
			"commandline":              "cmd.exe /c exit",
			"hidden":                   false,
			"opacity":                  int(cfg.Alpha() * 100),
			"useAcrylic":               true,
			"background":               cfg.BG().HexString(),
			"foreground":               "#E9E6E1",
			"font":                     map[string]any{"face": "Cascadia Mono", "size": 7},
			"padding":                  "10",
			"scrollbarState":           "hidden",
			"cursorShape":              "underscore",
			"closeOnExit":              "always",
			"bellStyle":                "none",
			"suppressApplicationTitle": true,
			"tabTitle":                 " ",
		}},
	}
	data, _ := json.MarshalIndent(frag, "", "  ")
	os.MkdirAll(filepath.Dir(p), 0o755)
	if os.WriteFile(p, data, 0o644) != nil {
		return ""
	}
	return p
}

// Uninstall restores every shortcut and removes the launcher.
func Uninstall(opt Options) error {
	st := LoadState()
	sc, _ := scan()
	elevated := sc != nil && sc.Elevated
	restoreAllWindows(st, opt, elevated, true)
	removeUserPath(BinDir())
	deleteRunKey()
	os.RemoveAll(BinDir())
	os.RemoveAll(backupDir())
	os.RemoveAll(iconDir())
	os.Remove(statePath())
	opt.logf("ASCII Launcher a été retiré. Raccourcis d'origine restaurés.\n")
	opt.logf("(La configuration %s est conservée.)\n", config.ConfigPath())
	// The running executables cannot delete themselves: let cmd do it
	// once this process has exited.
	dir := config.Dir()
	script := fmt.Sprintf(`ping -n 3 127.0.0.1 >nul & del /f /q "%s" "%s" >nul 2>&1`,
		filepath.Join(dir, exeName()), filepath.Join(dir, exeNameGUI()))
	c := exec.Command("cmd.exe")
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd.exe /d /c "` + script + `"`, HideWindow: true, CreationFlags: 0x08000000 | 0x00000008}
	c.Start()
	time.Sleep(50 * time.Millisecond)
	return nil
}
