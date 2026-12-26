// Package tui is SmartTrash's animated interactive interface.
package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/avik-root/SmartTrash/internal/app"
	"github.com/avik-root/SmartTrash/internal/ops"
)

// Options tune the interface.
type Options struct {
	Animations bool
	NoColor    bool
}

type screen int

const (
	scrSetup screen = iota
	scrDashboard
	scrScan
	scrResults
	scrReview
	scrClean
	scrSummary
	scrHistory
)

type model struct {
	env  *app.Env
	opts Options
	anim bool

	w, h      int
	frame     int
	screen    screen
	enteredAt int
	help      bool

	toast      string
	toastAt    int
	toastError bool

	setup *setupModel
	dash  *dashModel
	scan  *scanModel
	res   *resultsModel
	rev   *reviewModel
	clean *cleanModel
	sum   *summaryModel
	hist  *historyModel
}

// Run starts the interactive interface. With req set it scans right away;
// with setup it starts in the setup wizard.
func Run(env *app.Env, o Options, req *app.Request, setup bool) error {
	if o.NoColor {
		lipgloss.SetColorProfile(termenv.Ascii)
	}
	m := &model{env: env, opts: o, anim: o.Animations, w: 100, h: 30}
	switch {
	case setup:
		m.setup = newSetup(m)
		m.screen = scrSetup
	case req != nil:
		m.dash = newDash(m)
		m.startScan(*req)
	default:
		m.dash = newDash(m)
		m.screen = scrDashboard
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	if m.scan != nil && m.scan.cancel != nil {
		m.scan.cancel()
	}
	if m.clean != nil && m.clean.cancel != nil {
		m.clean.cancel()
	}
	return err
}

func (m *model) Init() tea.Cmd {
	var cmds []tea.Cmd
	cmds = append(cmds, tick())
	if m.screen == scrScan && m.scan != nil {
		cmds = append(cmds, m.scan.waitCmd())
	}
	if m.screen == scrSetup && m.setup != nil {
		cmds = append(cmds, m.setup.init())
	}
	return tea.Batch(cmds...)
}

func (m *model) go_(s screen) {
	m.screen = s
	m.enteredAt = m.frame
	m.help = false
}

func (m *model) notify(msg string, isErr bool) {
	m.toast, m.toastAt, m.toastError = msg, m.frame, isErr
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		if m.clean != nil {
			m.clean.resize(m)
		}
		return m, nil
	case tickMsg:
		m.frame++
		m.stepAnimations()
		return m, tick()
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			if m.screen == scrClean && m.clean != nil && m.clean.working {
				m.clean.stop(m)
				return m, nil
			}
			return m, tea.Quit
		}
		if m.help {
			if msg.String() == "?" || msg.String() == "esc" || msg.String() == "q" {
				m.help = false
			}
			return m, nil
		}
		if msg.String() == "?" && !m.textFocused() {
			m.help = true
			return m, nil
		}
	}

	switch m.screen {
	case scrSetup:
		return m, m.setup.update(m, msg)
	case scrDashboard:
		return m, m.dash.update(m, msg)
	case scrScan:
		return m, m.scan.update(m, msg)
	case scrResults:
		return m, m.res.update(m, msg)
	case scrReview:
		return m, m.rev.update(m, msg)
	case scrClean:
		return m, m.clean.update(m, msg)
	case scrSummary:
		return m, m.sum.update(m, msg)
	case scrHistory:
		return m, m.hist.update(m, msg)
	}
	return m, nil
}

func (m *model) textFocused() bool {
	switch m.screen {
	case scrSetup:
		return m.setup != nil && m.setup.inputActive()
	case scrDashboard:
		return m.dash != nil && m.dash.consent
	case scrResults:
		return m.res != nil && m.res.filtering
	case scrClean:
		return m.clean != nil && (m.clean.typing || m.clean.guard != nil)
	case scrHistory:
		return m.hist != nil && m.hist.typing
	}
	return false
}

func (m *model) stepAnimations() {
	if m.scan != nil {
		m.scan.step(m)
	}
	if m.res != nil {
		m.res.step(m)
	}
	if m.sum != nil {
		m.sum.step(m)
	}
}

func (m *model) View() string {
	if m.w < 60 || m.h < 18 {
		return "\n  Please enlarge the terminal (at least 60×18).\n"
	}
	var body string
	switch m.screen {
	case scrSetup:
		body = m.setup.view(m)
	case scrDashboard:
		body = m.dash.view(m)
	case scrScan:
		body = m.scan.view(m)
	case scrResults:
		body = m.res.view(m)
	case scrReview:
		body = m.rev.view(m)
	case scrClean:
		body = m.clean.view(m)
	case scrSummary:
		body = m.sum.view(m)
	case scrHistory:
		body = m.hist.view(m)
	}
	if m.help {
		body = m.helpView()
	}
	body = fitHeight(body, m.h)
	return m.transition(body)
}

// transition reveals a freshly entered screen top-to-bottom.
func (m *model) transition(body string) string {
	if !m.anim {
		return body
	}
	const frames = 7
	age := m.frame - m.enteredAt
	if age >= frames {
		return body
	}
	lines := strings.Split(body, "\n")
	k := int(easeOutCubic(float64(age+1)/frames) * float64(len(lines)))
	for i := k; i < len(lines); i++ {
		lines[i] = ""
	}
	return strings.Join(lines, "\n")
}

// toastLine renders the transient notification, fading out over time.
func (m *model) toastLine() string {
	if m.toast == "" {
		return ""
	}
	age := m.frame - m.toastAt
	if age > fps*4 {
		return ""
	}
	st := sOK
	icon := "✔ "
	if m.toastError {
		st, icon = sWarn, "✖ "
	}
	if age > fps*3 {
		st = sFaint
	}
	return st.Render(icon + m.toast)
}

func fitHeight(s string, h int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	for len(lines) < h {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

// header renders the top bar shared by most screens.
func (m *model) header(title, right string) string {
	left := " " + brand(m.frame, m.anim) + sFaint.Render(" › ") + sBold.Render(title)
	gap := m.w - lipgloss.Width(left) - lipgloss.Width(right) - 1
	if gap < 1 {
		gap = 1
	}
	line := left + strings.Repeat(" ", gap) + right
	return line + "\n" + m.rule()
}

func (m *model) rule() string {
	if !m.anim {
		return sFaint.Render(strings.Repeat("─", m.w))
	}
	// a faint gradient rule that slowly drifts
	var b strings.Builder
	const chunk = 4 // colour every few cells: smooth enough, far cheaper
	for i := 0; i < m.w; i += chunk {
		n := min(chunk, m.w-i)
		c := gradientAt(float64(i)/float64(m.w)*0.6 + float64(m.frame)/240)
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(c.Hex())).Faint(true).Render(strings.Repeat("─", n)))
	}
	return b.String()
}

func keyHint(pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, sKey.Render(pairs[i])+" "+sDim.Render(pairs[i+1]))
	}
	return strings.Join(parts, sFaint.Render("  ·  "))
}

func (m *model) helpView() string {
	var b strings.Builder
	b.WriteString(m.header("Help", sDim.Render("press ? or esc to close")) + "\n\n")
	sections := []struct {
		title string
		keys  [][2]string
	}{
		{"Everywhere", [][2]string{{"?", "this help"}, {"ctrl+c", "quit (or stop the current cleanup)"}, {"esc", "back"}}},
		{"Results", [][2]string{{"↑ ↓ / j k", "move"}, {"space", "select / deselect item or whole group"}, {"→ ← / l h", "expand / collapse group"},
			{"a  n  i", "select all · none · invert"}, {"A", "select only safe items"}, {"/", "filter by text"},
			{"s", "sort: size · age · name"}, {"tab", "group by project ⇄ category"}, {"c", "collapse / expand all"},
			{"d", "details panel"}, {"o", "reveal in file manager"}, {"x", "always exclude this path"}, {"r", "rescan"}, {"enter", "review & clean"}}},
		{"While cleaning", [][2]string{{"y", "yes, remove this item"}, {"n", "skip this item"}, {"a", "yes to all remaining (caution items still ask)"}, {"q / esc", "stop"}}},
	}
	for _, s := range sections {
		b.WriteString("  " + sBold.Render(s.title) + "\n")
		for _, k := range s.keys {
			b.WriteString("    " + sKey.Render(padR(k[0], 12)) + sText.Render(k[1]) + "\n")
		}
		b.WriteString("\n")
	}
	b.WriteString("  " + sDim.Render("SmartTrash never deletes protected system folders and asks before every deletion.") + "\n")
	b.WriteString("  " + sDim.Render("Items rated caution also need your password, their typed name and a math check.") + "\n\n")
	b.WriteString("  " + sFaint.Render("SmartTrash "+app.Version+" · built by ") + sKey.Render(app.Author) + sFaint.Render(" · "+app.Site+" · "+app.Repo) + "\n")
	return b.String()
}

func padR(s string, w int) string {
	if d := w - lipgloss.Width(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

// reveal opens a file manager with the item selected.
func reveal(p string) error { return ops.Reveal(p) }
