package install

import (
	"os"
	"path/filepath"
	"strings"
)

// desktopEntry is a parsed .desktop file. Lines are kept verbatim so a
// rewritten copy differs from the original only where it must.
type desktopEntry struct {
	ID    string // desktop file id, e.g. "brave-browser"
	Path  string
	Lines []string
	Main  map[string]string // keys of [Desktop Entry]
}

func parseDesktop(path, id string) (*desktopEntry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	e := &desktopEntry{ID: id, Path: path, Main: map[string]string{}}
	e.Lines = strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	group := ""
	for _, l := range e.Lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			group = t[1 : len(t)-1]
			continue
		}
		if group != "Desktop Entry" || t == "" || t[0] == '#' {
			continue
		}
		if k, v, ok := strings.Cut(t, "="); ok {
			k = strings.TrimSpace(k)
			if _, dup := e.Main[k]; !dup {
				e.Main[k] = strings.TrimSpace(v)
			}
		}
	}
	return e, nil
}

func (e *desktopEntry) isApp() bool {
	return e.Main["Type"] == "Application" && e.Main["Exec"] != ""
}

func (e *desktopEntry) ours() bool {
	return strings.EqualFold(e.Main["X-ASCIILauncher"], "true")
}

// splitExec splits an Exec value into arguments following the Desktop
// Entry spec quoting rules (after the key-file "\\" unescaping).
func splitExec(s string) []string {
	s = unescapeString(s)
	var args []string
	var cur strings.Builder
	in, have := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case in && c == '\\' && i+1 < len(s):
			i++
			cur.WriteByte(s[i])
		case c == '"':
			in = !in
			have = true
		case !in && (c == ' ' || c == '\t'):
			if have || cur.Len() > 0 {
				args = append(args, cur.String())
				cur.Reset()
				have = false
			}
		default:
			cur.WriteByte(c)
		}
	}
	if have || cur.Len() > 0 {
		args = append(args, cur.String())
	}
	return args
}

// unescapeString applies the key-file string escapes (\s \n \t \r \\).
func unescapeString(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 's':
				b.WriteByte(' ')
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case '\\':
				b.WriteByte('\\')
			default:
				b.WriteByte('\\')
				b.WriteByte(s[i+1])
			}
			i++
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// stripFieldCodes drops %f %F %u %U %i %c %k (and deprecated codes) and
// turns %% into %.
func stripFieldCodes(args []string) []string {
	var out []string
	for _, a := range args {
		if len(a) == 2 && a[0] == '%' && strings.ContainsRune("fFuUickdDnNvm", rune(a[1])) {
			continue
		}
		out = append(out, strings.ReplaceAll(a, "%%", "%"))
	}
	return out
}

// execNames returns the names an Exec line can be recognised by: the
// program's base name and, for "env ..." and "flatpak run ...", the real
// program / flatpak application id behind it.
func execNames(exec string) []string {
	args := splitExec(exec)
	if len(args) == 0 {
		return nil
	}
	i := 0
	if filepath.Base(args[0]) == "env" {
		i++
		for i < len(args) && (strings.Contains(args[i], "=") || strings.HasPrefix(args[i], "-")) {
			i++
		}
	}
	if i >= len(args) {
		return nil
	}
	names := []string{filepath.Base(args[i])}
	if filepath.Base(args[i]) == "flatpak" {
		for _, a := range args[i+1:] {
			if strings.HasPrefix(a, "--command=") {
				names = append(names, filepath.Base(strings.TrimPrefix(a, "--command=")))
			} else if !strings.HasPrefix(a, "-") && a != "run" && !strings.HasPrefix(a, "@@") {
				names = append(names, a) // the application id
				break
			}
		}
	}
	return names
}

// quoteExecArg quotes one argument for an Exec line (spec quoting, then
// key-file escaping of backslashes).
func quoteExecArg(s string) string {
	if s != "" && !strings.ContainsAny(s, " \t\n\"'\\><~|&;$*?#()`%") {
		return s
	}
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`, `%`, `%%`)
	q := `"` + r.Replace(s) + `"`
	return strings.ReplaceAll(q, `\`, `\\`)
}

// rewrite returns the entry with every Exec= line (main group and
// actions) routed through the launcher.
func (e *desktopEntry) rewrite(launcher, appID, source string) string {
	prefix := quoteExecArg(launcher) + " open " + appID + " --argv -- "
	var out []string
	group := ""
	sawMarker := false
	for _, l := range e.Lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			if group == "Desktop Entry" && !sawMarker {
				out = appendMarker(out, source)
				sawMarker = true
			}
			group = t[1 : len(t)-1]
			out = append(out, l)
			continue
		}
		k, v, ok := strings.Cut(t, "=")
		k = strings.TrimSpace(k)
		switch {
		case ok && k == "Exec" && (group == "Desktop Entry" || strings.HasPrefix(group, "Desktop Action ")):
			out = append(out, "Exec="+prefix+strings.TrimSpace(v))
		case ok && group == "Desktop Entry" && k == "DBusActivatable":
			// D-Bus activation would bypass Exec entirely.
			out = append(out, "DBusActivatable=false")
		case ok && group == "Desktop Entry" && strings.HasPrefix(k, "X-ASCIILauncher"):
			// drop stale markers, fresh ones are appended
		default:
			out = append(out, l)
		}
	}
	if group == "Desktop Entry" && !sawMarker {
		out = appendMarker(out, source)
	}
	return strings.Join(out, "\n")
}

func appendMarker(lines []string, source string) []string {
	// keep the marker before trailing blank lines of the group
	i := len(lines)
	for i > 0 && strings.TrimSpace(lines[i-1]) == "" {
		i--
	}
	tail := append([]string{}, lines[i:]...)
	lines = append(lines[:i], "X-ASCIILauncher=true", "X-ASCIILauncher-Source="+source)
	return append(lines, tail...)
}
