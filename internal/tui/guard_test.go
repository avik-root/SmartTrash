package tui

import (
	"context"
	"regexp"
	"strconv"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/avik-root/SmartTrash/internal/auth"
	"github.com/avik-root/SmartTrash/internal/rules"
	"github.com/avik-root/SmartTrash/internal/scanner"
)

func fakePassword(t *testing.T) {
	old := verifyPassword
	verifyPassword = func(_ context.Context, pw string) error {
		if pw == "right" {
			return nil
		}
		return auth.ErrWrong
	}
	t.Cleanup(func() { verifyPassword = old })
}

// submit types s into the guard and presses enter, running any password
// check it starts. It returns what the guard decided.
func submit(g *cautionGuard, s string) (done bool, skip string) {
	for _, r := range s {
		g.update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	done, skip, cmd := g.update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		if msg, ok := cmd().(guardCheckedMsg); ok {
			done, skip, _ = g.update(msg)
		}
	}
	return done, skip
}

func passwordGuard() *cautionGuard {
	g := newCautionGuard(&scanner.Candidate{Name: "vendor", Risk: rules.Caution, RiskName: "caution"})
	g.noAuth = false // run the password step even where the OS offers no checker
	g.toStep(1)
	return g
}

var qRE = regexp.MustCompile(`^(\d+) × (\d+) \+ (\d+)$`)

func answer(t *testing.T, q string) string {
	m := qRE.FindStringSubmatch(q)
	if m == nil {
		t.Fatalf("question %q", q)
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	c, _ := strconv.Atoi(m[3])
	return strconv.Itoa(a*b + c)
}

func TestCautionGuardNeedsAllThreeChecks(t *testing.T) {
	fakePassword(t)
	g := passwordGuard()
	if done, skip := submit(g, "wrong"); done || skip != "" || g.step != 1 {
		t.Fatalf("wrong password: done=%v skip=%q step=%d", done, skip, g.step)
	}
	if g.input.Value() != "" {
		t.Error("password left in the input after submitting")
	}
	if done, _ := submit(g, "right"); done || g.step != 2 {
		t.Fatalf("right password should lead to the name step, got step %d", g.step)
	}
	if done, _ := submit(g, "Vendor"); done || g.step != 2 {
		t.Fatalf("wrong name accepted: step %d", g.step)
	}
	if done, _ := submit(g, "vendor"); done || g.step != 3 {
		t.Fatalf("right name should lead to the math step, got step %d", g.step)
	}
	first := g.question
	if done, skip := submit(g, "-1"); done || skip != "" {
		t.Fatalf("wrong answer: done=%v skip=%q", done, skip)
	}
	if g.question == "" || (g.question == first && g.answer == 0) {
		t.Fatal("no new question after a wrong answer")
	}
	if done, skip := submit(g, answer(t, g.question)); !done || skip != "" {
		t.Fatalf("all checks passed but not done: done=%v skip=%q", done, skip)
	}
}

func TestCautionGuardSkipsAfterRepeatedFailures(t *testing.T) {
	fakePassword(t)
	g := passwordGuard()
	submit(g, "a")
	submit(g, "b")
	if _, skip := submit(g, "c"); skip == "" {
		t.Error("three wrong passwords should skip the item")
	}

	g = passwordGuard()
	submit(g, "right")
	submit(g, "right") // still the name step: "right" is not the name
	submit(g, "x")
	if g.step != 2 {
		t.Fatalf("step %d", g.step)
	}
	if _, skip := submit(g, "y"); skip == "" {
		t.Error("three wrong names should skip the item")
	}
}
