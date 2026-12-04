package install

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSplitExec(t *testing.T) {
	cases := map[string][]string{
		`/usr/bin/brave-browser-stable %U`:                           {"/usr/bin/brave-browser-stable", "%U"},
		`"/opt/My App/app" --flag "a b" %f`:                          {"/opt/My App/app", "--flag", "a b", "%f"},
		`env BAMF_DESKTOP_FILE_HINT=/x.desktop /snap/bin/firefox %u`: {"env", "BAMF_DESKTOP_FILE_HINT=/x.desktop", "/snap/bin/firefox", "%u"},
		`sh -c "echo \\"hi\\""`:                                      {"sh", "-c", `echo "hi"`},
	}
	for in, want := range cases {
		if got := splitExec(in); !reflect.DeepEqual(got, want) {
			t.Errorf("splitExec(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestExecNames(t *testing.T) {
	got := execNames(`/usr/bin/flatpak run --branch=stable --arch=x86_64 --command=brave --file-forwarding com.brave.Browser @@u %U @@`)
	want := []string{"flatpak", "brave", "com.brave.Browser"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	if got := execNames(`env A=1 /snap/bin/firefox %u`); !reflect.DeepEqual(got, []string{"firefox"}) {
		t.Fatalf("env: %q", got)
	}
}

func TestRewriteRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "code.desktop")
	src := `[Desktop Entry]
Name=Visual Studio Code
Exec=/usr/share/code/code %F
Type=Application
DBusActivatable=true

[Desktop Action new-empty-window]
Name=New Empty Window
Exec=/usr/share/code/code --new-window %F
`
	os.WriteFile(p, []byte(src), 0o644)
	e, err := parseDesktop(p, "code")
	if err != nil || !e.isApp() {
		t.Fatal(err)
	}
	out := e.rewrite("/home/u/.local/share/asciilauncher/asciilauncher", "vscode", p)
	for _, want := range []string{
		"Exec=/home/u/.local/share/asciilauncher/asciilauncher open vscode --argv -- /usr/share/code/code %F",
		"Exec=/home/u/.local/share/asciilauncher/asciilauncher open vscode --argv -- /usr/share/code/code --new-window %F",
		"DBusActivatable=false",
		"X-ASCIILauncher=true",
		"X-ASCIILauncher-Source=" + p,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	// the marker belongs to [Desktop Entry], before the action group
	if strings.Index(out, "X-ASCIILauncher=true") > strings.Index(out, "[Desktop Action") {
		t.Errorf("marker outside main group:\n%s", out)
	}
	os.WriteFile(p, []byte(out), 0o644)
	e2, _ := parseDesktop(p, "code")
	if !e2.ours() || e2.Main["X-ASCIILauncher-Source"] != p {
		t.Errorf("marker not parsed back: %v", e2.Main)
	}
}

func TestQuoteExecArg(t *testing.T) {
	if got := quoteExecArg("/opt/a b/x"); got != `"/opt/a b/x"` {
		t.Errorf("got %s", got)
	}
	if got := splitExec(quoteExecArg("/opt/a b/x") + " open"); !reflect.DeepEqual(got, []string{"/opt/a b/x", "open"}) {
		t.Errorf("round trip: %q", got)
	}
	if got := splitExec(quoteExecArg(`/opt/we"ird$/x`)); !reflect.DeepEqual(got, []string{`/opt/we"ird$/x`}) {
		t.Errorf("round trip special: %q", got)
	}
}

func TestStripFieldCodes(t *testing.T) {
	got := stripFieldCodes([]string{"/usr/bin/x", "%U", "--a", "100%%"})
	if !reflect.DeepEqual(got, []string{"/usr/bin/x", "--a", "100%"}) {
		t.Errorf("got %q", got)
	}
}
