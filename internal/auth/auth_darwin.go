package auth

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

const dscl = "/usr/bin/dscl"

func method() string { return "macOS Directory Services" }

func available() error {
	if fi, err := os.Stat(dscl); err != nil || fi.IsDir() {
		return ErrUnavailable
	}
	return nil
}

// verify runs `dscl /Search -authonly <user>` and writes the password to
// its stdin. dscl prompts on the controlling terminal when there is one,
// so the child gets a new session (Setsid) with no terminal and reads the
// pipe instead; that also keeps it from drawing over the terminal UI.
func verify(ctx context.Context, _, name, password string) error {
	cmd := exec.CommandContext(ctx, dscl, "/Search", "-authonly", name)
	cmd.Stdin = strings.NewReader(password + "\n")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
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
		msg := out.String()
		if strings.Contains(msg, "eDSAuthFailed") || strings.Contains(msg, "eDSAuthBadPassword") {
			return ErrWrong
		}
		if s := strings.TrimSpace(strings.ReplaceAll(msg, "Password:", "")); s != "" {
			return fmt.Errorf("password check failed: %s", firstLine(s))
		}
		if ee.ExitCode() == 10 {
			return ErrWrong
		}
		return fmt.Errorf("password check failed (dscl exit code %d)", ee.ExitCode())
	}
	return fmt.Errorf("password check failed: %w", err)
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}
