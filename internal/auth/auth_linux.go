package auth

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// unix_chkpwd is installed setuid (or with a capability) by PAM so that
// unprivileged programs, such as screen lockers, can check the password
// of the account they run as. It refuses to check any other account.
var chkpwdPaths = []string{"/usr/sbin/unix_chkpwd", "/sbin/unix_chkpwd", "/usr/bin/unix_chkpwd", "/bin/unix_chkpwd"}

// Exit codes from Linux-PAM's _pam_types.h.
const (
	pamSuccess = 0
	pamAuthErr = 7
)

func method() string { return "PAM (unix_chkpwd)" }

func chkpwd() string {
	for _, p := range chkpwdPaths {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}
	return ""
}

func available() error {
	if chkpwd() == "" {
		return fmt.Errorf("%w: unix_chkpwd was not found (install PAM: libpam-runtime or pam)", ErrUnavailable)
	}
	return nil
}

// verify runs `unix_chkpwd <user> nonull` and writes the password to its
// stdin. The helper reads up to a NUL byte, which is required, and it
// refuses to read from a terminal, so stdin is always a pipe.
func verify(ctx context.Context, _, name, password string) error {
	path := chkpwd()
	if path == "" {
		return ErrUnavailable
	}
	cmd := exec.CommandContext(ctx, path, name, "nonull")
	cmd.Stdin = strings.NewReader(password + "\x00")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	err := cmd.Run()
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return fmt.Errorf("password check timed out")
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		if ee.ExitCode() == pamAuthErr {
			return ErrWrong
		}
		return fmt.Errorf("password check failed (unix_chkpwd exit code %d)", ee.ExitCode())
	}
	return fmt.Errorf("password check failed: %w", err)
}
