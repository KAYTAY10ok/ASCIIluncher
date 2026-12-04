package apps

import "testing"

func TestMatchMac(t *testing.T) {
	cases := []struct{ bundle, name, want string }{
		{"com.microsoft.VSCode", "Code", "vscode"},
		{"com.anthropic.claudefordesktop", "Claude", "claude"},
		{"com.openai.chat", "ChatGPT", "chatgpt"},
		{"com.brave.Browser", "Brave Browser", "brave"},
		{"", "Helium", "helium"},
		{"net.example.unknown", "Google Chrome", "chrome"},
		{"com.google.Chrome.helper", "Google Chrome Helper", ""},
		{"com.apple.Safari", "Safari", ""},
		{"com.microsoft.VSCode.helper", "Code Helper (Renderer)", ""},
	}
	for _, c := range cases {
		got := ""
		if a := MatchMac(c.bundle, c.name); a != nil {
			got = a.ID
		}
		if got != c.want {
			t.Errorf("MatchMac(%q, %q) = %q, want %q", c.bundle, c.name, got, c.want)
		}
	}
}
