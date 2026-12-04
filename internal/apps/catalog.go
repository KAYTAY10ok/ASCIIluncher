// Package apps lists the applications the launcher knows how to find, and
// how to recognise them on Windows, Linux and macOS.
package apps

import (
	"regexp"
	"strings"
)

// App describes one supported application.
type App struct {
	ID   string
	Name string
	Logo string // embedded logo name

	Win   Win
	Linux Linux
	Mac   Mac

	// PassFlags are arguments that mean "this is a command-line call, not
	// a launch" (version, help, waiting for a file...). With any of them the
	// shim runs the real command directly, without animation.
	PassFlags []string
}

// Win tells how to find the app on Windows.
type Win struct {
	Exes      []string // candidate paths, %VAR% expanded
	AppPaths  []string // exe names under the "App Paths" registry key
	TargetRe  string   // matches the (lower-case) target of its shortcuts
	StartName string   // matches its Start menu name (Get-StartApps), for Store apps
	LnkName   string   // matches the file name of its shortcuts when they have no target (Store apps)
	Commands  []string // console names to provide
	VSWhere   bool     // ask vswhere.exe for installations (Visual Studio)
}

// Linux tells how to find the app on Linux.
type Linux struct {
	DesktopIDs []string // desktop file ids (no .desktop suffix)
	NameRe     string   // matches Name= of other desktop entries
	ExecRe     string   // matches the program name in Exec=
	Commands   []string // console names to provide
}

// Mac tells how to recognise the app on macOS.
type Mac struct {
	BundleIDs []string // CFBundleIdentifier values
	NameRe    string   // matches the bundle's display name (fallback)
	Commands  []string // console names to provide
}

var chromiumPass = []string{"--version", "-version", "--help", "-h", "--headless", "--dump-dom",
	"--print-to-pdf", "--screenshot", "--remote-debugging-port", "--list-extensions"}

// Catalog is every supported application, in display order.
var Catalog = []App{
	{
		ID: "claude", Name: "Claude", Logo: "claude",
		Win: Win{
			Exes:      []string{`%LOCALAPPDATA%\AnthropicClaude\claude.exe`, `%LOCALAPPDATA%\Programs\Claude\Claude.exe`, `%ProgramFiles%\Claude\Claude.exe`},
			TargetRe:  `\\(anthropicclaude|programs\\claude|claude)\\(app-[^\\]+\\)?claude\.exe$`,
			StartName: `^Claude$`, LnkName: `^Claude$`,
			Commands: []string{"claude-desktop"},
		},
		Linux: Linux{
			DesktopIDs: []string{"claude-desktop", "claude", "com.anthropic.claude", "com.anthropic.Claude", "io.github.aaddrick.claude-desktop-debian"},
			NameRe:     `^Claude( Desktop)?$`, ExecRe: `^claude-desktop$`,
			Commands: []string{"claude-desktop"},
		},
		Mac: Mac{
			BundleIDs: []string{"com.anthropic.claudefordesktop"},
			NameRe:    `^Claude$`,
			Commands:  []string{"claude-desktop"},
		},
		PassFlags: []string{"--version", "--help"},
	},
	{
		ID: "chatgpt", Name: "ChatGPT", Logo: "chatgpt",
		Win: Win{
			Exes:      []string{`%LOCALAPPDATA%\Programs\ChatGPT\ChatGPT.exe`},
			TargetRe:  `\\chatgpt\.exe$`,
			StartName: `^ChatGPT$`, LnkName: `^ChatGPT$`,
			Commands: []string{"chatgpt"},
		},
		Linux: Linux{
			DesktopIDs: []string{"chatgpt", "chatgpt-desktop", "ChatGPT", "com.openai.chatgpt"},
			NameRe:     `^ChatGPT( Desktop)?$`, ExecRe: `^chatgpt(-desktop)?$`,
			Commands: []string{"chatgpt"},
		},
		Mac: Mac{
			BundleIDs: []string{"com.openai.chat"},
			NameRe:    `^ChatGPT$`,
			Commands:  []string{"chatgpt"},
		},
		PassFlags: []string{"--version", "--help"},
	},
	{
		ID: "vscode", Name: "Visual Studio Code", Logo: "vscode",
		Win: Win{
			Exes:     []string{`%LOCALAPPDATA%\Programs\Microsoft VS Code\Code.exe`, `%ProgramFiles%\Microsoft VS Code\Code.exe`},
			AppPaths: []string{"Code.exe"},
			TargetRe: `\\microsoft vs code\\code\.exe$`,
			Commands: []string{"code"},
		},
		Linux: Linux{
			DesktopIDs: []string{"code", "com.visualstudio.code", "visual-studio-code", "code_code"},
			NameRe:     `^Visual Studio Code$`, ExecRe: `^code$`,
			Commands: []string{"code"},
		},
		Mac: Mac{
			BundleIDs: []string{"com.microsoft.VSCode"},
			NameRe:    `^(Visual Studio )?Code$`,
			Commands:  []string{"code"},
		},
		PassFlags: []string{"--version", "-v", "--help", "-h", "--wait", "-w", "--status", "-s",
			"--list-extensions", "--install-extension", "--uninstall-extension", "--update-extensions",
			"--show-versions", "--locate-shell-integration-path", "--telemetry", "--diff", "-d",
			"--merge", "-m", "tunnel", "serve-web", "chat", "--verbose", "-"},
	},
	{
		ID: "visualstudio", Name: "Visual Studio", Logo: "visualstudio",
		Win: Win{
			VSWhere:  true,
			TargetRe: `\\common7\\ide\\devenv\.exe$`,
			Commands: []string{"devenv", "visualstudio"},
		},
		Mac: Mac{
			BundleIDs: []string{"com.microsoft.visual-studio"},
			NameRe:    `^Visual Studio( for Mac)?$`,
			Commands:  []string{"visualstudio"},
		},
		PassFlags: []string{"/build", "/rebuild", "/clean", "/deploy", "/upgrade", "/resetsettings",
			"/setup", "/updateconfiguration", "/?", "/help", "/project", "/projectconfig", "/out", "/command", "/safemode"},
	},
	{
		ID: "brave", Name: "Brave", Logo: "brave",
		Win: Win{
			Exes: []string{`%ProgramFiles%\BraveSoftware\Brave-Browser\Application\brave.exe`,
				`%ProgramFiles(x86)%\BraveSoftware\Brave-Browser\Application\brave.exe`,
				`%LOCALAPPDATA%\BraveSoftware\Brave-Browser\Application\brave.exe`},
			AppPaths: []string{"brave.exe"},
			TargetRe: `\\bravesoftware\\brave-browser\\application\\brave\.exe$`,
			Commands: []string{"brave"},
		},
		Linux: Linux{
			DesktopIDs: []string{"brave-browser", "com.brave.Browser", "brave", "brave_brave"},
			NameRe:     `^Brave( Web Browser)?$`, ExecRe: `^brave(-browser)?(-stable)?$`,
			Commands: []string{"brave", "brave-browser", "brave-browser-stable"},
		},
		Mac: Mac{
			BundleIDs: []string{"com.brave.Browser", "com.brave.Browser.beta", "com.brave.Browser.nightly"},
			NameRe:    `^Brave Browser( Beta| Nightly)?$`,
			Commands:  []string{"brave"},
		},
		PassFlags: chromiumPass,
	},
	{
		ID: "helium", Name: "Helium", Logo: "helium",
		Win: Win{
			Exes: []string{`%LOCALAPPDATA%\imput\Helium\Application\chrome.exe`, `%LOCALAPPDATA%\imput\Helium\Application\helium.exe`,
				`%ProgramFiles%\imput\Helium\Application\chrome.exe`, `%LOCALAPPDATA%\Programs\Helium\helium.exe`},
			TargetRe:  `\\helium\\(application\\)?(chrome|helium)\.exe$`,
			StartName: `^Helium( Browser)?$`, LnkName: `^Helium( Browser)?$`,
			Commands: []string{"helium"},
		},
		Linux: Linux{
			DesktopIDs: []string{"helium", "helium-browser", "net.imput.helium", "helium-bin"},
			NameRe:     `^Helium( Browser)?$`, ExecRe: `^helium(-browser)?$|helium.*\.appimage$`,
			Commands: []string{"helium"},
		},
		Mac: Mac{
			BundleIDs: []string{"net.imput.helium"},
			NameRe:    `^Helium$`,
			Commands:  []string{"helium"},
		},
		PassFlags: chromiumPass,
	},
	{
		ID: "chrome", Name: "Google Chrome", Logo: "chrome",
		Win: Win{
			Exes: []string{`%ProgramFiles%\Google\Chrome\Application\chrome.exe`, `%ProgramFiles(x86)%\Google\Chrome\Application\chrome.exe`,
				`%LOCALAPPDATA%\Google\Chrome\Application\chrome.exe`},
			AppPaths: []string{"chrome.exe"},
			TargetRe: `\\google\\chrome\\application\\chrome\.exe$`,
			Commands: []string{"chrome"},
		},
		Linux: Linux{
			DesktopIDs: []string{"google-chrome", "com.google.Chrome"},
			NameRe:     `^Google Chrome$`, ExecRe: `^google-chrome(-stable)?$`,
			Commands: []string{"google-chrome", "google-chrome-stable", "chrome"},
		},
		Mac: Mac{
			BundleIDs: []string{"com.google.Chrome", "com.google.Chrome.beta", "com.google.Chrome.dev", "com.google.Chrome.canary"},
			NameRe:    `^Google Chrome( Beta| Dev| Canary)?$`,
			Commands:  []string{"chrome", "google-chrome"},
		},
		PassFlags: chromiumPass,
	},
	{
		ID: "chromium", Name: "Chromium", Logo: "chromium",
		Win: Win{
			Exes:     []string{`%LOCALAPPDATA%\Chromium\Application\chrome.exe`, `%ProgramFiles%\Chromium\Application\chrome.exe`},
			TargetRe: `\\chromium\\application\\chrome\.exe$`,
		},
		Linux: Linux{
			DesktopIDs: []string{"chromium", "chromium-browser", "org.chromium.Chromium", "chromium_chromium"},
			NameRe:     `^Chromium( Web Browser)?$`, ExecRe: `^chromium(-browser)?$`,
			Commands: []string{"chromium", "chromium-browser"},
		},
		Mac: Mac{
			BundleIDs: []string{"org.chromium.Chromium"},
			NameRe:    `^Chromium$`,
			Commands:  []string{"chromium"},
		},
		PassFlags: chromiumPass,
	},
	{
		ID: "edge", Name: "Microsoft Edge", Logo: "edge",
		Win: Win{
			Exes:     []string{`%ProgramFiles(x86)%\Microsoft\Edge\Application\msedge.exe`, `%ProgramFiles%\Microsoft\Edge\Application\msedge.exe`},
			AppPaths: []string{"msedge.exe"},
			TargetRe: `\\microsoft\\edge\\application\\msedge\.exe$`,
			Commands: []string{"msedge"},
		},
		Linux: Linux{
			DesktopIDs: []string{"microsoft-edge", "com.microsoft.Edge"},
			NameRe:     `^Microsoft Edge$`, ExecRe: `^microsoft-edge(-stable)?$`,
			Commands: []string{"microsoft-edge", "microsoft-edge-stable"},
		},
		Mac: Mac{
			BundleIDs: []string{"com.microsoft.edgemac", "com.microsoft.edgemac.Beta", "com.microsoft.edgemac.Dev"},
			NameRe:    `^Microsoft Edge( Beta| Dev| Canary)?$`,
			Commands:  []string{"msedge", "microsoft-edge"},
		},
		PassFlags: chromiumPass,
	},
	{
		ID: "firefox", Name: "Firefox", Logo: "firefox",
		Win: Win{
			Exes:     []string{`%ProgramFiles%\Mozilla Firefox\firefox.exe`, `%ProgramFiles(x86)%\Mozilla Firefox\firefox.exe`},
			AppPaths: []string{"firefox.exe"},
			TargetRe: `\\mozilla firefox\\firefox\.exe$`,
			Commands: []string{"firefox"},
		},
		Linux: Linux{
			DesktopIDs: []string{"firefox", "org.mozilla.firefox", "firefox_firefox", "firefox-esr"},
			NameRe:     `^(Mozilla )?Firefox( Web Browser| ESR)?$`, ExecRe: `^firefox(-esr)?$`,
			Commands: []string{"firefox"},
		},
		Mac: Mac{
			BundleIDs: []string{"org.mozilla.firefox", "org.mozilla.firefoxdeveloperedition", "org.mozilla.nightly"},
			NameRe:    `^Firefox( Developer Edition| Nightly)?$`,
			Commands:  []string{"firefox"},
		},
		PassFlags: []string{"--version", "-v", "--help", "-h", "--headless", "--screenshot", "-screenshot", "--search", "-ProfileManager", "-P"},
	},
	{
		ID: "opera", Name: "Opera", Logo: "opera",
		Win: Win{
			Exes:     []string{`%LOCALAPPDATA%\Programs\Opera\launcher.exe`, `%ProgramFiles%\Opera\launcher.exe`},
			TargetRe: `\\opera\\(launcher|opera)\.exe$`,
			Commands: []string{"opera"},
		},
		Linux: Linux{
			DesktopIDs: []string{"opera", "com.opera.Opera", "opera_opera"},
			NameRe:     `^Opera$`, ExecRe: `^opera$`,
			Commands: []string{"opera"},
		},
		Mac: Mac{
			BundleIDs: []string{"com.operasoftware.Opera"},
			NameRe:    `^Opera$`,
			Commands:  []string{"opera"},
		},
		PassFlags: chromiumPass,
	},
	{
		ID: "operagx", Name: "Opera GX", Logo: "operagx",
		Win: Win{
			Exes:     []string{`%LOCALAPPDATA%\Programs\Opera GX\launcher.exe`},
			TargetRe: `\\opera gx\\(launcher|opera)\.exe$`,
		},
		Mac: Mac{
			BundleIDs: []string{"com.operasoftware.OperaGX"},
			NameRe:    `^Opera GX$`,
			Commands:  []string{"operagx"},
		},
		PassFlags: chromiumPass,
	},
	{
		ID: "vivaldi", Name: "Vivaldi", Logo: "vivaldi",
		Win: Win{
			Exes:     []string{`%LOCALAPPDATA%\Vivaldi\Application\vivaldi.exe`, `%ProgramFiles%\Vivaldi\Application\vivaldi.exe`},
			TargetRe: `\\vivaldi\\application\\vivaldi\.exe$`,
			Commands: []string{"vivaldi"},
		},
		Linux: Linux{
			DesktopIDs: []string{"vivaldi-stable", "vivaldi", "com.vivaldi.Vivaldi"},
			NameRe:     `^Vivaldi$`, ExecRe: `^vivaldi(-stable)?$`,
			Commands: []string{"vivaldi", "vivaldi-stable"},
		},
		Mac: Mac{
			BundleIDs: []string{"com.vivaldi.Vivaldi"},
			NameRe:    `^Vivaldi$`,
			Commands:  []string{"vivaldi"},
		},
		PassFlags: chromiumPass,
	},
	{
		ID: "zen", Name: "Zen Browser", Logo: "zen",
		Win: Win{
			Exes:     []string{`%ProgramFiles%\Zen Browser\zen.exe`, `%LOCALAPPDATA%\Zen Browser\zen.exe`},
			TargetRe: `\\zen browser\\zen\.exe$`,
			Commands: []string{"zen"},
		},
		Linux: Linux{
			DesktopIDs: []string{"zen", "zen-browser", "app.zen_browser.zen", "zen_browser"},
			NameRe:     `^Zen( Browser)?$`, ExecRe: `^zen(-browser)?$|^zen-bin$`,
			Commands: []string{"zen", "zen-browser"},
		},
		Mac: Mac{
			BundleIDs: []string{"app.zen-browser.zen"},
			NameRe:    `^Zen( Browser)?$`,
			Commands:  []string{"zen"},
		},
		PassFlags: []string{"--version", "-v", "--help", "-h", "--headless", "--screenshot"},
	},
	{
		ID: "arc", Name: "Arc", Logo: "arc",
		Win: Win{StartName: `^Arc$`, LnkName: `^Arc$`},
		Mac: Mac{
			BundleIDs: []string{"company.thebrowser.Browser"},
			NameRe:    `^Arc$`,
		},
	},
	{
		ID: "librewolf", Name: "LibreWolf", Logo: "librewolf",
		Win: Win{
			Exes:     []string{`%ProgramFiles%\LibreWolf\librewolf.exe`},
			TargetRe: `\\librewolf\\librewolf\.exe$`,
			Commands: []string{"librewolf"},
		},
		Linux: Linux{
			DesktopIDs: []string{"librewolf", "io.gitlab.librewolf-community"},
			NameRe:     `^LibreWolf$`, ExecRe: `^librewolf$`,
			Commands: []string{"librewolf"},
		},
		Mac: Mac{
			BundleIDs: []string{"org.mozilla.librewolf", "io.gitlab.librewolf-community"},
			NameRe:    `^LibreWolf$`,
			Commands:  []string{"librewolf"},
		},
		PassFlags: []string{"--version", "-v", "--help", "-h", "--headless"},
	},
}

// ByID finds an app.
func ByID(id string) *App {
	id = strings.ToLower(id)
	for i := range Catalog {
		if Catalog[i].ID == id {
			return &Catalog[i]
		}
	}
	return nil
}

// Match compiles pattern (case-insensitive) and tests s; empty pattern = no match.
func Match(pattern, s string) bool {
	if pattern == "" {
		return false
	}
	re, err := regexp.Compile("(?i)" + pattern)
	if err != nil {
		return false
	}
	return re.MatchString(s)
}

// IsPassthrough reports whether args ask for a command-line operation.
func (a *App) IsPassthrough(args []string) bool {
	for _, arg := range args {
		l := strings.ToLower(arg)
		for _, f := range a.PassFlags {
			lf := strings.ToLower(f)
			if l == lf || strings.HasPrefix(l, lf+"=") || (strings.HasPrefix(lf, "/") && strings.HasPrefix(l, lf+":")) {
				return true
			}
		}
	}
	return false
}

// MatchMac finds the catalog entry of a macOS application from its bundle
// identifier, or failing that its display name.
func MatchMac(bundleID, name string) *App {
	for i := range Catalog {
		for _, id := range Catalog[i].Mac.BundleIDs {
			if bundleID != "" && strings.EqualFold(id, bundleID) {
				return &Catalog[i]
			}
		}
	}
	if strings.Contains(strings.ToLower(bundleID), "helper") {
		return nil // Electron/Chromium helper processes are not the app
	}
	for i := range Catalog {
		if Match(Catalog[i].Mac.NameRe, name) {
			return &Catalog[i]
		}
	}
	return nil
}
