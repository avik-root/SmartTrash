// Package auth verifies the password of the account running SmartTrash,
// using the operating system's own checker:
//
//   - macOS: Directory Services (dscl /Search -authonly)
//   - Linux: the PAM helper unix_chkpwd, which screen lockers use
//   - Windows: LogonUserW
//
// It is used to sign in to the web UI and to unlock high-risk deletions.
// Passwords are passed through a pipe (never on a command line, where other
// users could read them), are never logged or stored, and only the current
// account can be checked.
package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"os"
	"os/user"
	"strings"
	"time"
)

var (
	// ErrWrong means the password was checked and is not correct.
	ErrWrong = errors.New("wrong password")
	// ErrUnavailable means this system offers no way to check passwords.
	ErrUnavailable = errors.New("password verification is not available on this system")
	// ErrInvalid means the input cannot be a password (empty, too long, or
	// containing line breaks or NUL characters).
	ErrInvalid = errors.New("invalid password")
)

// MaxLen is the longest password accepted, in bytes.
const MaxLen = 1024

// timeout bounds a single check, so a stuck helper cannot hang the caller.
const timeout = 20 * time.Second

// Available reports whether passwords can be verified on this system.
func Available() error { return available() }

// Method names the mechanism used, for display.
func Method() string { return method() }

// User is the account whose password is checked.
func User() string {
	_, name, err := currentUser()
	if err != nil {
		return ""
	}
	return name
}

// Verify checks password against the current account. It returns nil when
// the password is correct, ErrWrong when it is not, ErrInvalid for input
// that cannot be a password, and another error when the check itself
// could not be performed.
func Verify(ctx context.Context, password string) error {
	if err := Validate(password); err != nil {
		return err
	}
	if err := available(); err != nil {
		return err
	}
	domain, name, err := currentUser()
	if err != nil {
		return fmt.Errorf("cannot determine the current user: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return verify(ctx, domain, name, password)
}

// Validate rejects input that cannot be a password before any check runs.
func Validate(password string) error {
	if password == "" || len(password) > MaxLen || strings.ContainsAny(password, "\n\r\x00") {
		return ErrInvalid
	}
	return nil
}

// currentUser returns the account running this process. On Windows the
// domain (or computer name) is split off "DOMAIN\name".
func currentUser() (domain, name string, err error) {
	u, err := user.Current()
	if err == nil {
		name = u.Username
	} else if name = os.Getenv("USER"); name == "" {
		return "", "", err
	}
	if i := strings.LastIndex(name, `\`); i >= 0 {
		domain, name = name[:i], name[i+1:]
	}
	if name == "" || strings.HasPrefix(name, "-") || strings.ContainsAny(name, "\n\r\x00/") {
		return "", "", fmt.Errorf("unexpected user name %q", name)
	}
	return domain, name, nil
}

// Question returns a short arithmetic check, "a × b + c", and its answer.
// It confirms a high-risk deletion is deliberate; it is not a secret.
func Question() (text string, answer int) {
	a, b, c := pick(3, 9), pick(3, 9), pick(2, 19)
	return fmt.Sprintf("%d × %d + %d", a, b, c), a*b + c
}

func pick(lo, hi int) int {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(hi-lo+1)))
	if err != nil {
		return lo + int(time.Now().UnixNano()%int64(hi-lo+1))
	}
	return lo + int(n.Int64())
}
