//go:build !windows

package install

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/apps"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/launch"
)

func home() string { h, _ := os.UserHomeDir(); return h }

func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

const (
	rcBegin = "# >>> asciilauncher >>>"
	rcEnd   = "# <<< asciilauncher <<<"
)

// addPathToShells puts the shim folder first in PATH for login and
// interactive shells (bash, zsh, fish), in clearly marked blocks.
func addPathToShells(opt Options) []string {
	bin := BinDir()
	posix := fmt.Sprintf("%s\ncase \":$PATH:\" in *\":%s:\"*) ;; *) export PATH=\"%s:$PATH\" ;; esac\n%s\n", rcBegin, bin, bin, rcEnd)
	fish := fmt.Sprintf("%s\nif not contains %s $PATH\n    set -gx PATH %s $PATH\nend\n%s\n", rcBegin, shQuote(bin), shQuote(bin), rcEnd)
	h := home()
	var files []string
	candidates := []string{".bashrc", ".zshrc", ".profile", ".bash_profile"}
	for _, f := range candidates {
		p := filepath.Join(h, f)
		_, err := os.Stat(p)
		shell := filepath.Base(os.Getenv("SHELL"))
		if err != nil && !(f == ".zshrc" && shell == "zsh") && !(f == ".bashrc" && shell == "bash") && f != ".profile" {
			continue
		}
		if writeBlock(p, posix) == nil {
			files = append(files, p)
		}
	}
	fishDir := filepath.Join(h, ".config", "fish")
	if st, err := os.Stat(fishDir); err == nil && st.IsDir() {
		p := filepath.Join(fishDir, "conf.d", "asciilauncher.fish")
		os.MkdirAll(filepath.Dir(p), 0o755)
		if os.WriteFile(p, []byte(fish), 0o644) == nil {
			files = append(files, p)
		}
	}
	return files
}

func writeBlock(path, block string) error {
	data, _ := os.ReadFile(path)
	s := removeBlock(string(data))
	if s != "" && !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	return os.WriteFile(path, []byte(s+block), 0o644)
}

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
		if end < len(s) && s[end] == '\n' {
			end++
		}
		s = s[:i] + s[end:]
	}
}

// restoreAll undoes every recorded change.
func restoreAll(st *State, opt Options, removeShell bool) {
	for _, id := range st.sortedIDs() {
		a := st.Apps[id]
		for _, e := range a.Edits {
			switch {
			case e.Backup != "":
				if err := copyFile(e.Backup, e.Path); err == nil {
					os.Remove(e.Backup)
				}
			case e.Created:
				// only delete files that are still ours
				if d, err := parseDesktop(e.Path, ""); err == nil && d.ours() {
					os.Remove(e.Path)
				}
			}
		}
		for _, s := range a.Shims {
			os.Remove(s)
		}
	}
	if removeShell {
		for _, e := range st.Extra {
			if e.Created {
				os.Remove(e.Path)
			}
		}
		for _, f := range st.RcFiles {
			if strings.HasSuffix(f, "asciilauncher.fish") {
				os.Remove(f)
				continue
			}
			if data, err := os.ReadFile(f); err == nil {
				rest := removeBlock(string(data))
				if strings.TrimSpace(rest) == "" {
					os.Remove(f) // the file only held our block
				} else {
					os.WriteFile(f, []byte(rest), 0o644)
				}
			}
		}
	}
}

// writeShims puts small scripts named after the app's console commands in
// BinDir: the real commands are wrapped, the free names (e.g. "brave" when
// only brave-browser exists) start the app.
func writeShims(launcher string, app *apps.App, commands []string, opt Options) []string {
	var out []string
	for _, c := range commands {
		real := launch.LookPathExcluding(c, BinDir())
		shim := filepath.Join(BinDir(), c)
		body := "#!/bin/sh\n# ASCII Launcher (généré) — retirer avec: asciilauncher uninstall\n"
		if real != "" {
			body += fmt.Sprintf("exec %s open %s --cmd %s -- \"$@\"\n", shQuote(launcher), app.ID, shQuote(c))
		} else {
			body += fmt.Sprintf("exec %s open %s -- \"$@\"\n", shQuote(launcher), app.ID)
		}
		if !opt.DryRun {
			os.MkdirAll(BinDir(), 0o755)
			if err := os.WriteFile(shim, []byte(body), 0o755); err != nil {
				continue
			}
		}
		out = append(out, shim)
	}
	if len(out) > 0 {
		names := make([]string, len(out))
		for i, p := range out {
			names[i] = filepath.Base(p)
		}
		opt.logf("      console  %s\n", strings.Join(names, ", "))
	}
	return out
}
