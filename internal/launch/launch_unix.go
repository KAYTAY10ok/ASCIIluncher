//go:build !windows

package launch

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// Start launches the target fully detached (own session, no terminal), so
// it outlives the launcher and never writes into the animation.
func Start(t Target) (int, error) {
	if t.Exe == "" {
		return 0, errors.New("nothing to start")
	}
	cmd := exec.Command(t.Exe, t.Args...)
	cmd.Dir = t.Dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0); err == nil {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = null, null, null
		defer null.Close()
	}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	pid := cmd.Process.Pid
	// Reap it in the background so it never lingers as a zombie while the
	// animation is still running.
	go cmd.Wait()
	return pid, nil
}

// Run executes the target attached to the current terminal and returns its
// exit code (used for command-line calls such as "code --version").
func Run(t Target) (int, error) {
	cmd := exec.Command(t.Exe, t.Args...)
	cmd.Dir = t.Dir
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode(), nil
	}
	if err != nil {
		return 127, err
	}
	return 0, nil
}

// AllowForeground is a no-op outside Windows.
func AllowForeground() {}
