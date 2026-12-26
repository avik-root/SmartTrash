package auth

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestValidateRejectsNonPasswords(t *testing.T) {
	bad := []string{"", "a\nb", "a\rb", "a\x00b", strings.Repeat("x", MaxLen+1)}
	for _, p := range bad {
		if err := Validate(p); !errors.Is(err, ErrInvalid) {
			t.Errorf("Validate(%q) = %v, want ErrInvalid", p, err)
		}
		if err := Verify(context.Background(), p); !errors.Is(err, ErrInvalid) {
			t.Errorf("Verify(%q) = %v, want ErrInvalid before any check runs", p, err)
		}
	}
	if err := Validate(strings.Repeat("x", MaxLen)); err != nil {
		t.Errorf("a %d-byte password should be accepted: %v", MaxLen, err)
	}
	if err := Validate("correct horse battery staple"); err != nil {
		t.Errorf("spaces are fine: %v", err)
	}
}

func TestQuestionAnswerMatches(t *testing.T) {
	re := regexp.MustCompile(`^(\d+) × (\d+) \+ (\d+)$`)
	for range 200 {
		q, ans := Question()
		m := re.FindStringSubmatch(q)
		if m == nil {
			t.Fatalf("unexpected question %q", q)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		c, _ := strconv.Atoi(m[3])
		if a < 3 || a > 9 || b < 3 || b > 9 || c < 2 || c > 19 {
			t.Fatalf("operand out of range in %q", q)
		}
		if a*b+c != ans {
			t.Fatalf("%q: answer %d, want %d", q, ans, a*b+c)
		}
	}
}

// A wrong password must be reported as ErrWrong, never as success. This
// runs the real OS checker against your account (one failed attempt is
// logged by the OS), so it only runs with SMARTTRASH_AUTH_TEST=1.
func TestWrongPasswordIsRejected(t *testing.T) {
	if os.Getenv("SMARTTRASH_AUTH_TEST") != "1" {
		t.Skip("set SMARTTRASH_AUTH_TEST=1 to run the OS password checker with a wrong password")
	}
	if err := Available(); err != nil {
		t.Skip(err)
	}
	err := Verify(context.Background(), "smarttrash-test-not-the-password-7Qz")
	if err == nil {
		t.Fatal("a made-up password was accepted")
	}
	if !errors.Is(err, ErrWrong) {
		t.Logf("checker could not run here (%v); that is acceptable, but it must never succeed", err)
	}
}
