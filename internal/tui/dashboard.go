package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/avik-root/SmartTrash/internal/app"
	"github.com/avik-root/SmartTrash/internal/platform"
)

type menuItem struct {
	key, title, desc string
	action           func(m *model) tea.Cmd
	disabled         string
}

type dashModel struct {
	cursor  int
	items   []menuItem
	consent bool
	input   textinput.Model
}

func newDash(m *model) *dashModel {
	d := &dashModel{}
	d.input = textinput.New()
	d.input.Placeholder = "scan system"
	d.input.CharLimit = 20
	d.build(m)
	return d
}

func (d *dashModel) build(m *model) {
	cfg := m.env.Config()
	wd, _ := os.Getwd()
	rootsDesc := "no workspace folders yet (pick them in Settings)"
	var roots []string
	for _, r := range cfg.Scope.Roots {
		roots = append(roots, m.env.Info.Pretty(m.env.Info.Expand(r)))
	}
	if len(roots) > 0 {
		rootsDesc = strings.Join(roots, ", ")
	}
	deepDesc := "OS & app caches, browser caches, high-storage folders, large files"
	if !cfg.Permissions.SystemScan {
		deepDesc += "  " + sModer.Render("· needs your permission")
	}
	d.items = []menuItem{
		{key: "1", title: "Scan this folder", desc: m.env.Info.Pretty(wd), action: func(m *model) tea.Cmd {
			return m.startScan(app.Request{Scope: "project", MinSize: -1})
		}},
		{key: "2", title: "Scan workspace", desc: rootsDesc, action: func(m *model) tea.Cmd {
			return m.startScan(app.Request{Scope: "roots", MinSize: -1})
		}},
		{key: "3", title: "Scan home folder", desc: "projects + developer caches in " + m.env.Info.Pretty(m.env.Info.Home), action: func(m *model) tea.Cmd {
			return m.startScan(app.Request{Scope: "home", MinSize: -1})
		}},
		{key: "4", title: "Deep scan · entire system", desc: deepDesc, action: func(m *model) tea.Cmd {
			if !m.env.Config().Permissions.SystemScan {
				m.dash.consent = true
				m.dash.input.SetValue("")
				return m.dash.input.Focus()
			}
			return m.startScan(app.Request{Scope: "system", Deep: true, MinSize: -1})
		}},
		{key: "5", title: "History & undo", desc: "past cleanups · restore from Trash", action: func(m *model) tea.Cmd {
			m.hist = newHistory(m)
			m.go_(scrHistory)
			return nil
		}},
		{key: "6", title: "Settings", desc: "re-run setup", action: func(m *model) tea.Cmd {
			m.setup = newSetup(m)
			m.go_(scrSetup)
			return m.setup.init()
		}},
		{key: "q", title: "Quit", desc: "", action: func(m *model) tea.Cmd { return tea.Quit }},
	}
	if len(roots) == 0 {
		d.items[1].disabled = "set up workspace folders in Settings first"
	}
	if m.env.Info.Mode != platform.ModeFull {
		for i := 0; i < 4; i++ {
			d.items[i].desc += sModer.Render("  · read-only: " + m.env.Info.ModeReason)
		}
	}
}

func (d *dashModel) update(m *model, msg tea.Msg) tea.Cmd {
	if d.consent {
		if k, ok := msg.(tea.KeyMsg); ok {
			switch k.String() {
			case "esc":
				d.consent = false
				return nil
			case "enter":
				if strings.TrimSpace(strings.ToLower(d.input.Value())) == "scan system" {
					cfg := m.env.Config()
					cfg.GrantSystemScan()
					if err := m.env.Save(cfg); err != nil {
						m.notify("could not save permission: "+err.Error(), true)
						return nil
					}
					d.consent = false
					d.build(m)
					m.notify("Permission saved. Starting deep scan…", false)
					return m.startScan(app.Request{Scope: "system", Deep: true, MinSize: -1})
				}
				m.notify(`type exactly: scan system`, true)
				return nil
			}
		}
		var cmd tea.Cmd
		d.input, cmd = d.input.Update(msg)
		return cmd
	}
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return nil
	}
	switch k.String() {
	case "up", "k":
		d.cursor = (d.cursor - 1 + len(d.items)) % len(d.items)
	case "down", "j", "tab":
		d.cursor = (d.cursor + 1) % len(d.items)
	case "q", "esc":
		return tea.Quit
	case "enter", " ":
		return d.run(m, d.cursor)
	default:
		for i, it := range d.items {
			if it.key == k.String() {
				d.cursor = i
				return d.run(m, i)
			}
		}
	}
	return nil
}

func (d *dashModel) run(m *model, i int) tea.Cmd {
	it := d.items[i]
	if it.disabled != "" {
		m.notify(it.disabled, true)
		return nil
	}
	return it.action(m)
}

func (d *dashModel) view(m *model) string {
	var b strings.Builder
	age := float64(m.frame-m.enteredAt) / 14
	reveal := 1.0
	if m.anim && m.frame < 20 {
		reveal = easeOutCubic(age)
	}
	lw := lipgloss.Width(logoLines[0])
	pad := strings.Repeat(" ", max(0, (m.w-lw)/2))
	b.WriteString("\n")
	for _, line := range strings.Split(logo(m.frame, reveal, m.anim), "\n") {
		b.WriteString(pad + line + "\n")
	}
	tag := "developer junk cleaner · safety first · asks before every deletion"
	b.WriteString(center(sweepText(tag, m.frame/2, m.anim), m.w) + "\n")
	b.WriteString(center(sFaint.Render("built by ")+sKey.Render(app.Author)+sFaint.Render(" · "+strings.TrimPrefix(app.Site, "https://")), m.w) + "\n\n")

	i := m.env.Info
	osName := i.OSName + " " + i.Version
	if i.DistroName != "" {
		osName = i.DistroName
	}
	cfg := m.env.Config()
	mode := "Move to " + map[string]string{"darwin": "Trash", "windows": "Recycle Bin"}[i.OS]
	if mode == "Move to " {
		mode = "Move to Trash"
	}
	if cfg.General.DeleteMode == "permanent" {
		mode = sWarn.Render("Permanent delete")
	}
	confirm := "asks for every item"
	if !cfg.General.ConfirmEach {
		confirm = "asks once per batch"
	}
	status := fmt.Sprintf("%s  %s %s   %s %s   %s %s",
		sOK.Render("●"), sText.Render(osName), sDim.Render(i.Arch),
		sDim.Render("mode"), sText.Render(mode), sDim.Render("confirm"), sText.Render(confirm))
	b.WriteString(center(status, m.w) + "\n")
	protected := fmt.Sprintf("%s %d system paths loaded for %s", sSafe.Render("Protected:"), len(m.env.Guard().Entries()), i.OSName)
	b.WriteString(center(sDim.Render(protected), m.w) + "\n\n")

	menuW := min(78, m.w-4)
	left := strings.Repeat(" ", max(0, (m.w-menuW)/2))
	for idx, it := range d.items {
		sel := idx == d.cursor
		marker := "  "
		titleSt := sText
		if sel {
			marker = lipgloss.NewStyle().Foreground(pulse(m.frame, m.anim)).Bold(true).Render("▸ ")
			titleSt = sBold
		}
		key := sFaint.Render(it.key + " ")
		title := titleSt.Render(it.title)
		if sel && m.anim {
			title = shimmer(it.title, float64(m.frame)/60, 0.03, true)
		}
		if it.disabled != "" {
			title = sFaint.Render(it.title)
		}
		line := left + marker + key + title
		if it.desc != "" {
			room := menuW - lipgloss.Width(marker+key+it.title) - 3
			desc := it.desc
			if lipgloss.Width(desc) > room && room > 3 {
				desc = truncateANSI(desc, room)
			}
			line += "  " + sDim.Render(desc)
		}
		if sel {
			line = lipgloss.NewStyle().Background(cRowBg).Width(m.w).Render(line)
		}
		b.WriteString(line + "\n")
	}

	if d.consent {
		b.WriteString("\n")
		card := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(pulse(m.frame, m.anim)).Padding(0, 2).Width(min(76, m.w-6))
		text := sBold.Render("Allow deep scanning of the entire system?") + "\n\n" +
			sText.Render("SmartTrash will read all local drives to find OS & app caches,\n"+
				"browser caches and high-storage folders. Protected system folders\n"+
				"stay untouched, and nothing is deleted without asking you first.") + "\n\n" +
			sDim.Render("Type ") + sKey.Render("scan system") + sDim.Render(" and press enter · esc to cancel") + "\n" + d.input.View()
		b.WriteString(center(card.Render(text), m.w) + "\n")
	}

	b.WriteString("\n" + center(m.toastLine(), m.w) + "\n")
	footer := keyHint("↑↓", "move", "enter", "select", "1-6", "jump", "?", "help", "q", "quit")
	b.WriteString(center(footer, m.w))
	return b.String()
}

func center(s string, w int) string {
	if strings.Contains(s, "\n") {
		lines := strings.Split(s, "\n")
		pad := (w - lipgloss.Width(s)) / 2
		if pad <= 0 {
			return s
		}
		for i := range lines {
			lines[i] = strings.Repeat(" ", pad) + lines[i]
		}
		return strings.Join(lines, "\n")
	}
	pad := (w - lipgloss.Width(s)) / 2
	if pad <= 0 {
		return s
	}
	return strings.Repeat(" ", pad) + s
}

func truncateANSI(s string, w int) string {
	// cheap: strip to plain text when too long
	plain := stripANSI(s)
	r := []rune(plain)
	if len(r) > w {
		return string(r[:max(0, w-1)]) + "…"
	}
	return plain
}

func stripANSI(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '\x1b':
			in = true
		case in && ((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')):
			in = false
		case !in:
			b.WriteRune(r)
		}
	}
	return b.String()
}
