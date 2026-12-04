//go:build windows

package launch

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

const (
	detachedProcess       = 0x00000008
	createNewProcessGroup = 0x00000200
	createNoWindow        = 0x08000000
)

var (
	user32                 = windows.NewLazySystemDLL("user32.dll")
	procAllowSetForeground = user32.NewProc("AllowSetForegroundWindow")
	asfwAny                = ^uintptr(0) // ASFW_ANY = (DWORD)-1
)

// AllowForeground lets the app we start take the foreground even though
// the launcher itself never activates its own window.
func AllowForeground() {
	procAllowSetForeground.Call(asfwAny & 0xffffffff)
}

func cmdLine(t Target) string {
	var b strings.Builder
	b.WriteString(syscall.EscapeArg(t.Exe))
	if strings.TrimSpace(t.RawArgs) != "" {
		b.WriteByte(' ')
		b.WriteString(t.RawArgs)
	}
	for _, a := range t.Args {
		b.WriteByte(' ')
		b.WriteString(syscall.EscapeArg(a))
	}
	return b.String()
}

func isScript(p string) bool {
	e := strings.ToLower(filepath.Ext(p))
	return e == ".cmd" || e == ".bat"
}

// Start launches the target detached from the launcher.
func Start(t Target) (int, error) {
	AllowForeground()
	if t.AUMID != "" {
		cmd := exec.Command(filepath.Join(os.Getenv("WINDIR"), "explorer.exe"), `shell:AppsFolder\`+t.AUMID)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmd.Start(); err != nil {
			return 0, err
		}
		go cmd.Wait()
		return cmd.Process.Pid, nil
	}
	if t.Exe == "" {
		return 0, errors.New("nothing to start")
	}
	var cmd *exec.Cmd
	if isScript(t.Exe) {
		cmd = exec.Command(os.Getenv("ComSpec"))
		if cmd.Path == "" {
			cmd = exec.Command("cmd.exe")
		}
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CmdLine:       `cmd.exe /d /s /c "` + cmdLine(t) + `"`,
			HideWindow:    true,
			CreationFlags: createNoWindow | createNewProcessGroup,
		}
	} else {
		cmd = exec.Command(t.Exe)
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CmdLine:       cmdLine(t),
			CreationFlags: detachedProcess | createNewProcessGroup,
		}
	}
	cmd.Dir = t.Dir
	if cmd.Dir == "" {
		cmd.Dir = filepath.Dir(t.Exe)
	}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	pid := cmd.Process.Pid
	go cmd.Wait()
	return pid, nil
}

// Run executes the target attached to the console and returns its exit code.
func Run(t Target) (int, error) {
	var cmd *exec.Cmd
	if isScript(t.Exe) {
		cmd = exec.Command(os.Getenv("ComSpec"))
		if cmd.Path == "" {
			cmd = exec.Command("cmd.exe")
		}
		cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd.exe /d /s /c "` + cmdLine(t) + `"`}
	} else {
		cmd = exec.Command(t.Exe)
		cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: cmdLine(t)}
	}
	cmd.Dir = t.Dir
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode(), nil
	}
	if err != nil {
		return 1, err
	}
	return 0, nil
}
