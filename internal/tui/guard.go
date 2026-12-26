package tui

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/avik-root/SmartTrash/internal/auth"
	"github.com/avik-root/SmartTrash/internal/scanner"
	"github.com/avik-root/SmartTrash/internal/util"
)

// cautionGuard runs the three checks an item rated caution needs before it
// is removed: the account password (verified by the OS), the item's name
// typed exactly, and the answer to a short arithmetic question. The web UI
// enforces the same checks on its server.
type cautionGuard struct {
	item     *scanner.Candidate
	step     int // 1 password, 2 name, 3 math
	noAuth   bool
	input    textinput.Model
	question string
	answer   int
	pwFails  int
	tries    int
	checking bool
	msg      string
}

const guardTries = 3

type guardCheckedMsg struct{ err error }

var verifyPassword = auth.Verify // tests replace it

func newCautionGuard(it *scanner.Candidate) *cautionGuard {
	g := &cautionGuard{item: it, step: 1, input: textinput.New()}
	g.input.CharLimit = auth.MaxLen
	g.input.Width = 40
	if err := auth.Available(); err != nil {
		g.noAuth = true
		g.toStep(2)
	} else {
		g.toStep(1)
	}
	return g
}

func (g *cautionGuard) toStep(n int) {
	g.step = n
	g.input.SetValue("")
	g.input.EchoMode = textinput.EchoNormal
	switch n {
	case 1:
		g.input.EchoMode = textinput.EchoPassword
		g.input.EchoCharacter = '•'
		g.input.Placeholder = "account password"
	case 2:
		g.input.Placeholder = g.item.Name
	case 3:
		g.question, g.answer = auth.Question()
		g.input.Placeholder = "answer"
	}
	g.input.Focus()
}

// update handles a key. It returns done when the checks passed, skip with
// a reason when the item should be skipped, and a command to run.
func (g *cautionGuard) update(msg tea.Msg) (done bool, skip string, cmd tea.Cmd) {
	switch msg := msg.(type) {
	case guardCheckedMsg:
		g.checking = false
		switch {
		case msg.err == nil:
			g.msg = ""
			g.toStep(2)
		case errors.Is(msg.err, auth.ErrWrong):
			g.pwFails++
			if g.pwFails >= guardTries {
				return false, "password not confirmed", nil
			}
			g.msg = "Wrong password. " + strconv.Itoa(guardTries-g.pwFails) + " more tries."
		case errors.Is(msg.err, auth.ErrInvalid):
			g.msg = "Enter your account password."
		default:
			g.msg = msg.err.Error()
		}
		return false, "", nil
	case tea.KeyMsg:
		if g.checking {
			return false, "", nil
		}
		if msg.String() != "enter" {
			var c tea.Cmd
			g.input, c = g.input.Update(msg)
			return false, "", c
		}
		val := g.input.Value()
		switch g.step {
		case 1:
			g.input.SetValue("")
			g.checking = true
			g.msg = ""
			return false, "", func() tea.Msg { return guardCheckedMsg{verifyPassword(context.Background(), val)} }
		case 2:
			if strings.TrimSpace(val) == g.item.Name {
				g.msg = ""
				g.toStep(3)
				return false, "", nil
			}
			g.tries++
			if g.tries >= guardTries {
				return false, "name not confirmed", nil
			}
			g.input.SetValue("")
			g.msg = "Type the name exactly: " + g.item.Name
		case 3:
			if strings.TrimSpace(val) == strconv.Itoa(g.answer) {
				return true, "", nil
			}
			g.tries++
			if g.tries >= guardTries {
				return false, "math check not passed", nil
			}
			g.toStep(3)
			g.msg = "Not quite. Here is a new question."
		}
	}
	return false, "", nil
}

func (g *cautionGuard) view(m *model, w int) string {
	it := g.item
	var t strings.Builder
	t.WriteString(sWarn.Render("High-risk item: three checks before removal") + "\n\n")
	t.WriteString(sBold.Render(it.Name) + "  " + riskStyle(it.Risk, false).Render(it.RiskName) + "  " + sText.Render(util.Bytes(it.Reclaim)) + "\n")
	t.WriteString(sDim.Render(util.TruncatePath(m.env.Info.Pretty(it.Path), w-8)) + "\n\n")

	labels := []string{"1 Password", "2 Type the name", "3 Math check"}
	var steps []string
	for i, l := range labels {
		n := i + 1
		switch {
		case n == 1 && g.noAuth:
			steps = append(steps, sFaint.Render(l+" (unavailable)"))
		case n < g.step:
			steps = append(steps, sOK.Render("✓ "+l[2:]))
		case n == g.step:
			steps = append(steps, sKey.Render(l))
		default:
			steps = append(steps, sFaint.Render(l))
		}
	}
	t.WriteString(strings.Join(steps, sFaint.Render("  ·  ")) + "\n\n")

	switch g.step {
	case 1:
		t.WriteString(sText.Render("Enter the password of your account ("+auth.User()+").") + "\n")
		t.WriteString(sDim.Render("It is checked by "+auth.Method()+" and never stored.") + "\n")
	case 2:
		t.WriteString(sText.Render("Type the item's name exactly: ") + sBold.Render(it.Name) + "\n")
		if g.noAuth {
			t.WriteString(sDim.Render("Password checks are not available on this system.") + "\n")
		}
	case 3:
		t.WriteString(sText.Render("What is ") + sBold.Render(g.question) + sText.Render("?") + "\n")
	}
	t.WriteString(g.input.View() + "\n")
	switch {
	case g.checking:
		t.WriteString(sDim.Render(spinner(m.frame, m.anim)+" checking…") + "\n")
	case g.msg != "":
		t.WriteString(sWarn.Render(g.msg) + "\n")
	default:
		t.WriteString("\n")
	}
	t.WriteString("\n" + keyHint("enter", "confirm", "esc", "back"))
	st := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(cCaution).Padding(1, 3).Width(w)
	return center(st.Render(t.String()), m.w)
}
