package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/avik-root/SmartTrash/internal/app"
	"github.com/avik-root/SmartTrash/internal/scanner"
	"github.com/avik-root/SmartTrash/internal/util"
)

type scanEventsMsg struct {
	events []scanner.Event
	closed bool
}

type recentFind struct {
	c  *scanner.Candidate
	at int
}

type scanModel struct {
	req      app.Request
	label    string
	ch       chan scanner.Event
	cancel   context.CancelFunc
	prog     scanner.Progress
	found    []*scanner.Candidate
	recent   []recentFind
	sum      *scanner.Summary
	stopping bool

	dirs, files, bytes, foundBytes tween
}

// startScan launches a scan and switches to the scanning screen.
func (m *model) startScan(req app.Request) tea.Cmd {
	opts, err := m.env.Options(req)
	if err != nil {
		if errors.Is(err, app.ErrConsent) && m.dash != nil {
			m.go_(scrDashboard)
			m.dash.consent = true
			return m.dash.input.Focus()
		}
		m.notify(err.Error(), true)
		if m.dash == nil {
			m.dash = newDash(m)
		}
		m.go_(scrDashboard)
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &scanModel{req: req, label: m.env.ScopeLabel(req), ch: make(chan scanner.Event, 512), cancel: cancel}
	go scanner.Run(ctx, opts, s.ch)
	m.scan = s
	m.go_(scrScan)
	return s.waitCmd()
}

func (s *scanModel) waitCmd() tea.Cmd {
	ch := s.ch
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return scanEventsMsg{closed: true}
		}
		evs := []scanner.Event{ev}
		for len(evs) < 512 {
			select {
			case e, ok := <-ch:
				if !ok {
					return scanEventsMsg{events: evs, closed: true}
				}
				evs = append(evs, e)
			default:
				return scanEventsMsg{events: evs}
			}
		}
		return scanEventsMsg{events: evs}
	}
}

func (s *scanModel) update(m *model, msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case scanEventsMsg:
		for _, ev := range msg.events {
			switch {
			case ev.Progress != nil:
				s.prog = *ev.Progress
			case ev.Found != nil:
				s.found = append(s.found, ev.Found)
				if !ev.Found.ViewOnly {
					s.recent = append(s.recent, recentFind{c: ev.Found, at: m.frame})
					if len(s.recent) > 7 {
						s.recent = s.recent[len(s.recent)-7:]
					}
				}
			case ev.Done != nil:
				s.sum = ev.Done
				s.prog = ev.Done.Progress
			}
		}
		s.dirs.set(float64(s.prog.Dirs))
		s.files.set(float64(s.prog.Files))
		s.bytes.set(float64(s.prog.Bytes))
		s.foundBytes.set(float64(s.prog.FoundBytes))
		if msg.closed {
			m.res = newResults(m, s.req, s.label, s.found, s.sum)
			m.go_(scrResults)
			return nil
		}
		return s.waitCmd()
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q", "enter":
			if !s.stopping {
				s.stopping = true
				s.cancel()
			}
		}
	}
	return nil
}

func (s *scanModel) step(m *model) {
	s.dirs.step(m.anim)
	s.files.step(m.anim)
	s.bytes.step(m.anim)
	s.foundBytes.step(m.anim)
}

func (s *scanModel) view(m *model) string {
	var b strings.Builder
	right := sDim.Render(s.prog.Elapsed.Round(1e8).String())
	b.WriteString(m.header("Scanning", right) + "\n\n")

	phase := s.prog.Phase
	if s.stopping {
		phase = "Stopping"
	}
	title := spinner(m.frame, m.anim) + " " + sBold.Render(phase+"…") + "  " + sDim.Render(s.label)
	b.WriteString("  " + title + "\n\n")
	b.WriteString("  " + comet(m.w-4, m.frame, m.anim) + "\n\n")

	stat := func(label string, v string, st lipgloss.Style) string {
		return sDim.Render(label) + " " + st.Render(v)
	}
	b.WriteString("  " + stat("folders", util.Count(int64(s.dirs.value())), sBold) +
		"     " + stat("files", util.Count(int64(s.files.value())), sBold) +
		"     " + stat("read", util.Bytes(int64(s.bytes.value())), sBold) +
		"     " + stat("unreadable", util.Count(s.prog.Errors), sDim) + "\n\n")

	big := util.Bytes(int64(s.foundBytes.value()))
	b.WriteString("  " + sDim.Render("Reclaimable so far  ") + shimmer(big, float64(m.frame)/40, 0.08, true) +
		sDim.Render(fmt.Sprintf("   in %d items", s.prog.Found)) + "\n\n")

	cur := s.prog.Current
	if cur != "" {
		b.WriteString("  " + sFaint.Render("› "+util.TruncatePath(m.env.Info.Pretty(cur), m.w-6)) + "\n\n")
	} else {
		b.WriteString("\n\n")
	}

	if len(s.recent) > 0 {
		b.WriteString("  " + sDim.Render("Recent finds") + "\n")
		for i := len(s.recent) - 1; i >= 0; i-- {
			r := s.recent[i]
			age := m.frame - r.at
			name := util.PadRight(r.c.Name, 22)
			size := util.PadLeft(util.Bytes(r.c.Reclaim), 9)
			path := util.TruncatePath(m.env.Info.Pretty(r.c.Path), m.w-44)
			plus := riskStyle(r.c.Risk, false).Render("+")
			line := plus + " " + name + "  " + size + "  " + path
			if m.anim && age < 10 {
				// new finds slide in from the right and glow
				shift := int(float64(20) * (1 - easeOutCubic(float64(age)/10)))
				line = strings.Repeat(" ", shift) + shimmer(stripANSI(line), float64(m.frame)/30, 0.02, false)
			} else {
				line = plus + " " + sText.Render(name) + "  " + sBold.Render(size) + "  " + sFaint.Render(path)
			}
			b.WriteString("   " + line + "\n")
		}
	}
	b.WriteString("\n  " + keyHint("esc", "stop and show what was found so far", "?", "help"))
	return b.String()
}
