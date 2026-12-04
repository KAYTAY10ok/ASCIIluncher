// Package launch starts the real applications.
package launch

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Target is what to start.
type Target struct {
	Exe     string   `json:"exe,omitempty"`      // program path
	Args    []string `json:"args,omitempty"`     // arguments
	RawArgs string   `json:"raw_args,omitempty"` // Windows: argument string passed verbatim before Args (from a shortcut)
	AUMID   string   `json:"aumid,omitempty"`    // Windows Store app id (PackageFamilyName!App)
	Dir     string   `json:"dir,omitempty"`      // working directory
}

// Empty reports whether nothing can be started.
func (t Target) Empty() bool { return t.Exe == "" && t.AUMID == "" }

// Short is a human label for the HUD.
func (t Target) Short() string {
	if t.AUMID != "" {
		if i := strings.IndexByte(t.AUMID, '!'); i > 0 {
			return strings.SplitN(t.AUMID[:i], "_", 2)[0]
		}
		return t.AUMID
	}
	return filepath.Base(t.Exe)
}

// LookPathExcluding finds name in PATH, skipping the directory skip (our
// own shims) so that a shim never finds itself.
func LookPathExcluding(name, skip string) string {
	if strings.ContainsAny(name, `/\`) {
		if isExec(name) {
			return name
		}
		return ""
	}
	exts := []string{""}
	if runtime.GOOS == "windows" {
		exts = nil
		pe := os.Getenv("PATHEXT")
		if pe == "" {
			pe = ".COM;.EXE;.BAT;.CMD"
		}
		if filepath.Ext(name) != "" {
			exts = append(exts, "")
		}
		for _, e := range strings.Split(pe, ";") {
			if e != "" {
				exts = append(exts, strings.ToLower(e))
			}
		}
	}
	skipC := cleanDir(skip)
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" || (skip != "" && cleanDir(dir) == skipC) {
			continue
		}
		for _, e := range exts {
			p := filepath.Join(dir, name+e)
			if isExec(p) {
				return p
			}
		}
	}
	return ""
}

func cleanDir(d string) string {
	d = filepath.Clean(os.ExpandEnv(d))
	if runtime.GOOS == "windows" {
		d = strings.ToLower(d)
	}
	return d
}

func isExec(p string) bool {
	st, err := os.Stat(p)
	if err != nil || st.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return st.Mode()&0o111 != 0
}
