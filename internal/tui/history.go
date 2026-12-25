package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/avik-root/SmartTrash/internal/history"
	"github.com/avik-root/SmartTrash/internal/ops"
	"github.com/avik-root/SmartTrash/internal/util"
)

type historyModel struct {
	sessions []history.Session
	cursor   int
	open     bool
	items    []history.Item
	itemOff  int
	ask      string // "undo" | "purge"
	typing   bool
	input    textinput.Model
	err      string
}

func newHistory(m *model) *historyModel {
	h := &historyModel{}
	h.input = textinput.New()
	h.input.CharLimit = 10
	h.reload(m)
	return h
}

func (h *historyModel) reload(m *model) {
	list, err := history.List(m.env.StateDir)
	h.sessions = list
	if err != nil {
		h.err = err.Error()
	}
	if h.cursor >= len(h.sessions) {
		h.cursor = max(0, len(h.sessions)-1)
	}
}

func (h *historyModel) current() *history.Session {
	if h.cursor < 0 || h.cursor >= len(h.sessions) {
		return nil
	}
	return &h.sessions[h.cursor]
}

func (h *historyModel) pending(m *model) (n int, bytes int64) {
	s := h.current()
	if s == nil {
		return
	}
	items, b, err := ops.Restorable(m.env, s.ID)
	if err != nil {
		return
	}
	return len(items), b
}

func (h *historyModel) update(m *model, msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyMsg)
	if h.typing {
		if ok {
			switch k.String() {
			case "esc":
				h.typing, h.ask = false, ""
				return nil
			case "enter":
				if strings.TrimSpace(h.input.Value()) != "purge" {
					m.notify(`type "purge" to confirm`, true)
					return nil
				}
				h.typing, h.ask = false, ""
				h.doPurge(m)
				return nil
			}
		}
		var cmd tea.Cmd
		h.input, cmd = h.input.Update(msg)
		return cmd
	}
	if !ok {
		return nil
	}
	if h.ask == "undo" {
		if k.String() == "y" || k.String() == "Y" {
			s := h.current()
			n, fails := undoSession(m, s.ID)
			if fails > 0 {
				m.notify(fmt.Sprintf("restored %d, %d failed", n, fails), true)
			} else {
				m.notify(fmt.Sprintf("restored %d items", n), false)
			}
			h.reload(m)
			h.loadItems(m)
		}
		h.ask = ""
		return nil
	}
	switch k.String() {
	case "up", "k":
		if h.open {
			h.itemOff = max(0, h.itemOff-1)
		} else if h.cursor > 0 {
			h.cursor--
		}
	case "down", "j":
		if h.open {
			h.itemOff = min(max(0, len(h.items)-1), h.itemOff+1)
		} else if h.cursor < len(h.sessions)-1 {
			h.cursor++
		}
	case "enter", "right", "l":
		if h.current() != nil {
			h.open = true
			h.loadItems(m)
		}
	case "left", "h":
		h.open = false
	case "u":
		if n, _ := h.pending(m); n > 0 {
			h.ask = "undo"
		} else {
			m.notify("nothing to restore in this session", true)
		}
	case "p":
		if n, _ := h.pending(m); n > 0 {
			h.ask = "purge"
			h.typing = true
			h.input.SetValue("")
			h.input.Placeholder = "purge"
			return h.input.Focus()
		}
		m.notify("nothing in the Trash from this session", true)
	case "esc", "q":
		if h.open {
			h.open = false
			return nil
		}
		m.dash.build(m)
		m.go_(scrDashboard)
	}
	return nil
}

func (h *historyModel) loadItems(m *model) {
	s := h.current()
	if s == nil {
		return
	}
	_, items, err := history.Load(m.env.StateDir, s.ID)
	if err == nil {
		h.items = items
		h.itemOff = 0
	}
}

func (h *historyModel) doPurge(m *model) {
	s := h.current()
	n, fails, bytes, err := ops.Purge(m.env, s.ID)
	switch {
	case err != nil:
		m.notify(err.Error(), true)
		return
	case fails > 0:
		m.notify(fmt.Sprintf("freed %s (%d items), %d failed", util.Bytes(bytes), n, fails), true)
	default:
		m.notify(fmt.Sprintf("freed %s (%d items) permanently", util.Bytes(bytes), n), false)
	}
	h.reload(m)
	h.loadItems(m)
}

func (h *historyModel) view(m *model) string {
	var b strings.Builder
	b.WriteString(m.header("History", sDim.Render(fmt.Sprintf("%d sessions ", len(h.sessions)))) + "\n\n")
	if len(h.sessions) == 0 {
		b.WriteString("\n" + center(sDim.Render("No cleanups yet. Everything you remove will be listed here, ready to undo."), m.w) + "\n")
		b.WriteString("\n" + center(keyHint("esc", "back"), m.w))
		return b.String()
	}
	if !h.open {
		for i, s := range h.sessions {
			marker := "  "
			if i == h.cursor {
				marker = lipgloss.NewStyle().Foreground(pulse(m.frame, m.anim)).Bold(true).Render("▌ ")
			}
			state := ""
			if s.Restored > 0 {
				state += sView.Render(fmt.Sprintf("  %d restored", s.Restored))
			}
			if s.Purged > 0 {
				state += sFaint.Render(fmt.Sprintf("  %d purged", s.Purged))
			}
			mode := sOK.Render("trash    ")
			if s.Mode == "permanent" {
				mode = sCaut.Render("permanent")
			}
			line := marker + sText.Render(s.Started.Local().Format("Mon 02 Jan 15:04")) + "  " + mode + "  " +
				sBold.Render(util.PadLeft(fmt.Sprintf("%d items", s.Done), 10)) + "  " + sBold.Render(util.PadLeft(util.Bytes(s.Bytes), 9)) +
				"  " + sFaint.Render(util.Truncate(s.Scope, max(10, m.w-70))) + state
			if i == h.cursor {
				line = lipgloss.NewStyle().Background(cRowBg).Width(m.w).Render(line)
			}
			b.WriteString(line + "\n")
		}
	} else {
		s := h.current()
		b.WriteString("  " + sBold.Render("Session "+s.ID) + sDim.Render("  "+s.Started.Local().Format("2006-01-02 15:04")+" · "+s.Mode) + "\n\n")
		listH := m.h - 10
		for i := h.itemOff; i < len(h.items) && i < h.itemOff+listH; i++ {
			it := h.items[i]
			st := sOK
			status := it.Status
			switch {
			case it.Restored:
				status, st = "restored", sView
			case it.Purged:
				status, st = "purged", sFaint
			case it.Status == "failed" || it.Status == "interrupted":
				st = sCaut
			case it.Status == "skipped":
				st = sFaint
			}
			line := "  " + st.Render(util.PadRight(status, 10)) + " " + sBold.Render(util.PadLeft(util.Bytes(it.Bytes), 9)) + "  " +
				sText.Render(util.TruncatePath(m.env.Info.Pretty(it.Path), m.w-30))
			if it.Reason != "" {
				line += sFaint.Render("  " + it.Reason)
			}
			b.WriteString(truncLine(line, m.w) + "\n")
		}
	}
	if h.ask == "undo" {
		n, bytes := h.pending(m)
		card := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(pulse(m.frame, m.anim)).Padding(0, 2)
		b.WriteString("\n" + center(card.Render(sBold.Render(fmt.Sprintf("Restore %d items (%s) to their original folders?", n, util.Bytes(bytes)))+"   "+keyHint("y", "yes", "n", "no")), m.w) + "\n")
	}
	if h.typing {
		n, bytes := h.pending(m)
		card := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(cCaution).Padding(0, 2)
		text := sWarn.Render(fmt.Sprintf("Permanently delete %d items (%s) from the Trash? This cannot be undone.", n, util.Bytes(bytes))) + "\n" +
			sDim.Render("Only items SmartTrash put there are touched. Type ") + sKey.Render("purge") + sDim.Render(" to confirm:") + "\n" + h.input.View()
		b.WriteString("\n" + center(card.Render(text), m.w) + "\n")
	}
	if t := m.toastLine(); t != "" {
		b.WriteString("\n" + center(t, m.w) + "\n")
	}
	b.WriteString("\n" + center(keyHint("↑↓", "move", "enter", "details", "u", "undo", "p", "purge (free space)", "esc", "back"), m.w))
	return b.String()
}
