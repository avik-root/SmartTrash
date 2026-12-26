package tui

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/avik-root/SmartTrash/internal/app"
	"github.com/avik-root/SmartTrash/internal/cleaner"
	"github.com/avik-root/SmartTrash/internal/history"
	"github.com/avik-root/SmartTrash/internal/ops"
	"github.com/avik-root/SmartTrash/internal/platform"
	"github.com/avik-root/SmartTrash/internal/rules"
	"github.com/avik-root/SmartTrash/internal/scanner"
	"github.com/avik-root/SmartTrash/internal/util"
)

const typedThreshold = int64(10) << 30 // 10 GB

// ================================================================ review

type reviewModel struct {
	items       []*scanner.Candidate
	mode        cleaner.Mode
	confirmEach bool
	offset      int
}

func newReview(m *model, items []*scanner.Candidate) *reviewModel {
	cfg := m.env.Config()
	return &reviewModel{items: items, mode: cleaner.ParseMode(cfg.General.DeleteMode), confirmEach: cfg.General.ConfirmEach}
}

func (r *reviewModel) totals() (n int, bytes int64, byRisk map[rules.Risk][2]int64) {
	byRisk = map[rules.Risk][2]int64{}
	for _, c := range r.items {
		n++
		bytes += c.Reclaim
		v := byRisk[c.Risk]
		v[0]++
		v[1] += c.Reclaim
		byRisk[c.Risk] = v
	}
	return
}

func (r *reviewModel) update(m *model, msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return nil
	}
	switch k.String() {
	case "esc", "q":
		m.go_(scrResults)
	case "p":
		if r.mode == cleaner.ModeTrash {
			r.mode = cleaner.ModePermanent
			m.notify("permanent delete: items will NOT go to the Trash", true)
		} else {
			r.mode = cleaner.ModeTrash
			m.notify("items will be moved to the "+trashName(m.env.Info), false)
		}
	case "c":
		r.confirmEach = !r.confirmEach
	case "down", "j":
		if r.offset < len(r.items)-1 {
			r.offset++
		}
	case "up", "k":
		if r.offset > 0 {
			r.offset--
		}
	case "enter", "y":
		if m.env.Info.Mode != platform.ModeFull {
			m.notify("cleaning is disabled: "+m.env.Info.ModeReason, true)
			return nil
		}
		m.clean = newClean(m, r.items, r.mode, r.confirmEach)
		m.go_(scrClean)
		return m.clean.start(m)
	}
	return nil
}

func trashName(info platform.Info) string {
	if info.OS == "windows" {
		return "Recycle Bin"
	}
	return "Trash"
}

func (r *reviewModel) view(m *model) string {
	var b strings.Builder
	b.WriteString(m.header("Review", "") + "\n\n")
	n, bytes, byRisk := r.totals()
	cardW := min(84, m.w-6)
	border := pulse(m.frame, m.anim)
	if r.mode == cleaner.ModePermanent {
		border = cCaution
	}
	card := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(border).Padding(1, 3).Width(cardW)

	var c strings.Builder
	c.WriteString(sBold.Render(fmt.Sprintf("%d items", n)) + sDim.Render("  ·  ") + shimmer(util.Bytes(bytes), float64(m.frame)/40, 0.08, true) + "\n\n")
	for _, rk := range []rules.Risk{rules.Safe, rules.Moderate, rules.Caution} {
		v := byRisk[rk]
		if v[0] == 0 {
			continue
		}
		c.WriteString("  " + riskStyle(rk, false).Render(util.PadRight(rk.String(), 10)) +
			sText.Render(util.PadLeft(fmt.Sprintf("%d items", v[0]), 10)) + "  " + sBold.Render(util.PadLeft(util.Bytes(v[1]), 9)) + "\n")
	}
	c.WriteString("\n")
	action := sOK.Render("Move to "+trashName(m.env.Info)) + sDim.Render("  (restore any time with History › undo)")
	if r.mode == cleaner.ModePermanent {
		action = sWarn.Render("PERMANENTLY DELETE") + sDim.Render("  (cannot be undone)")
	}
	c.WriteString(sDim.Render("Action        ") + action + "\n")
	confirm := sText.Render("ask me before every item")
	if !r.confirmEach {
		confirm = sText.Render("ask once for the whole batch")
	}
	c.WriteString(sDim.Render("Confirmation  ") + confirm + sFaint.Render("  (caution items always ask)") + "\n")
	if r.mode == cleaner.ModeTrash {
		c.WriteString("\n" + sFaint.Render("Disk space is freed when the Trash is emptied (or: smarttrash purge).") + "\n")
	}
	b.WriteString(center(card.Render(c.String()), m.w) + "\n\n")

	// reinstall hints
	need := map[string]int{}
	for _, it := range r.items {
		if it.Risk != rules.Safe && it.Rule != nil && it.Rule.Regenerate != "" && it.Rule.Kind == rules.KindDir {
			need[strings.SplitN(it.Rule.Regenerate, " · ", 2)[0]]++
		}
	}
	if len(need) > 0 {
		var parts []string
		for k, v := range need {
			parts = append(parts, fmt.Sprintf("%s ×%d", k, v))
		}
		sort.Strings(parts)
		b.WriteString(center(sDim.Render("Afterwards you may need: ")+sText.Render(util.Truncate(strings.Join(parts, ", "), m.w-30)), m.w) + "\n\n")
	}

	listH := m.h - lipgloss.Height(b.String()) - 4
	listW := min(100, m.w-6)
	left := strings.Repeat(" ", max(0, (m.w-listW)/2))
	for i := r.offset; i < len(r.items) && i < r.offset+listH; i++ {
		it := r.items[i]
		line := riskStyle(it.Risk, false).Render("● ") + sText.Render(util.PadRight(it.Name, 20)) + " " +
			sBold.Render(util.PadLeft(util.Bytes(it.Reclaim), 9)) + "  " + sFaint.Render(util.TruncatePath(m.env.Info.Pretty(it.Path), listW-36))
		b.WriteString(left + line + "\n")
	}
	if t := m.toastLine(); t != "" {
		b.WriteString("\n" + center(t, m.w) + "\n")
	}
	b.WriteString("\n" + center(keyHint("enter", "start", "p", "trash ⇄ permanent", "c", "confirm each ⇄ once", "↑↓", "scroll", "esc", "back"), m.w))
	return b.String()
}

// ================================================================ cleaning

type cleanedMsg struct {
	cand    *scanner.Candidate
	results []cleaner.Result
}

type logLine struct {
	text string
	st   lipgloss.Style
	at   int
}

type cleanModel struct {
	queue       []*scanner.Candidate
	idx         int
	mode        cleaner.Mode
	confirmEach bool
	yesAll      bool

	asking  bool          // waiting for y/n/a/q on the current item
	guard   *cautionGuard // the three checks for a caution item, when active
	working bool
	typing  bool // batch confirmation input
	batchOK bool
	input   textinput.Model

	cl      *cleaner.Cleaner
	journal *history.Journal
	ctx     context.Context
	cancel  context.CancelFunc
	prog    progress.Model

	results []cleaner.Result
	log     []logLine
	done    map[string]bool
	stopped bool
	askAt   int
}

func newClean(m *model, items []*scanner.Candidate, mode cleaner.Mode, confirmEach bool) *cleanModel {
	ctx, cancel := context.WithCancel(context.Background())
	c := &cleanModel{queue: items, mode: mode, confirmEach: confirmEach, ctx: ctx, cancel: cancel, done: map[string]bool{}}
	c.prog = progress.New(progress.WithScaledGradient("#FF5F87", "#4FE3C1"), progress.WithWidth(min(70, m.w-20)))
	c.input = textinput.New()
	c.input.CharLimit = 16
	j, err := history.Open(m.env.StateDir, mode.String(), m.scanLabel(), app.Version)
	if err != nil {
		m.notify("history unavailable (undo will not work): "+err.Error(), true)
	}
	c.journal = j
	var rec cleaner.Recorder
	if j != nil {
		rec = j
	}
	c.cl = cleaner.New(m.env.Info, m.env.Guard(), mode, rec)
	return c
}

func (m *model) scanLabel() string {
	if m.res != nil {
		return m.res.label
	}
	return ""
}

func (c *cleanModel) resize(m *model) { c.prog.Width = min(70, m.w-20) }

func (c *cleanModel) total() int64 {
	var t int64
	for _, it := range c.queue {
		t += it.Reclaim
	}
	return t
}

// start asks for batch confirmation (when not confirming each item) and
// then proceeds item by item.
func (c *cleanModel) start(m *model) tea.Cmd {
	if !c.confirmEach {
		c.typing = true
		c.input.SetValue("")
		c.input.Placeholder = c.batchWord()
		return c.input.Focus()
	}
	return c.next(m)
}

func (c *cleanModel) batchWord() string {
	if c.mode == cleaner.ModePermanent || c.total() >= typedThreshold {
		return "delete"
	}
	return "y"
}

func (c *cleanModel) needsAsk(it *scanner.Candidate) bool {
	if it.Risk == rules.Caution {
		return true // caution items are always confirmed individually
	}
	return c.confirmEach && !c.yesAll
}

func (c *cleanModel) next(m *model) tea.Cmd {
	if c.idx >= len(c.queue) || c.stopped {
		return c.finish(m)
	}
	it := c.queue[c.idx]
	if c.needsAsk(it) {
		c.asking = true
		c.askAt = m.frame
		return nil
	}
	return c.run(it)
}

func (c *cleanModel) run(it *scanner.Candidate) tea.Cmd {
	c.asking = false
	c.working = true
	cl, ctx := c.cl, c.ctx
	return func() tea.Msg {
		return cleanedMsg{cand: it, results: cl.Clean(ctx, it)}
	}
}

func (c *cleanModel) skip(m *model, reason string) {
	it := c.queue[c.idx]
	c.results = append(c.results, cleaner.Result{Path: it.Path, RuleID: it.RuleID, Status: cleaner.Skipped, Reason: reason, Bytes: it.Reclaim})
	c.log = append(c.log, logLine{text: "–  skipped  " + it.Name + "  " + m.env.Info.Pretty(it.Path), st: sFaint, at: m.frame})
	c.idx++
}

func (c *cleanModel) stop(m *model) {
	c.stopped = true
	c.cancel()
}

func (c *cleanModel) finish(m *model) tea.Cmd {
	for ; c.idx < len(c.queue); c.idx++ {
		it := c.queue[c.idx]
		c.results = append(c.results, cleaner.Result{Path: it.Path, RuleID: it.RuleID, Status: cleaner.Skipped, Reason: "stopped by you", Bytes: it.Reclaim})
	}
	sessionID := ""
	if c.journal != nil {
		sessionID = c.journal.ID
		c.journal.Close()
	}
	history.Prune(m.env.StateDir, m.env.Config().General.HistoryDays)
	if m.res != nil {
		m.res.remove(m, c.done)
	}
	m.sum = newSummary(m, c.results, c.mode, sessionID)
	m.go_(scrSummary)
	return nil
}

// confirmItem removes the current item, after the three checks if it is
// rated caution.
func (c *cleanModel) confirmItem() tea.Cmd {
	it := c.queue[c.idx]
	if it.Risk == rules.Caution {
		c.guard = newCautionGuard(it)
		return textinput.Blink
	}
	return c.run(it)
}

func (c *cleanModel) updateGuard(m *model, msg tea.Msg) tea.Cmd {
	if k, ok := msg.(tea.KeyMsg); ok && k.String() == "esc" && !c.guard.checking {
		c.guard = nil // back to the y/n question
		return nil
	}
	done, skip, cmd := c.guard.update(msg)
	switch {
	case done:
		c.guard = nil
		return c.run(c.queue[c.idx])
	case skip != "":
		c.guard = nil
		m.notify(c.queue[c.idx].Name+" skipped: "+skip, true)
		c.skip(m, "skipped: "+skip)
		c.asking = false
		return tea.Batch(c.prog.SetPercent(float64(c.idx)/float64(len(c.queue))), c.next(m))
	}
	return cmd
}

func (c *cleanModel) update(m *model, msg tea.Msg) tea.Cmd {
	if c.guard != nil {
		switch msg.(type) {
		case tea.KeyMsg, guardCheckedMsg:
			return c.updateGuard(m, msg)
		}
	}
	switch msg := msg.(type) {
	case progress.FrameMsg:
		pm, cmd := c.prog.Update(msg)
		c.prog = pm.(progress.Model)
		return cmd
	case cleanedMsg:
		c.working = false
		var freed int64
		for _, r := range msg.results {
			c.results = append(c.results, r)
			switch r.Status {
			case cleaner.Done:
				c.done[r.Path] = true
				freed += r.Bytes
			case cleaner.Failed:
				c.log = append(c.log, logLine{text: "✖  " + m.env.Info.Pretty(r.Path) + "  " + r.Reason, st: sCaut, at: m.frame})
			case cleaner.Skipped:
				c.log = append(c.log, logLine{text: "–  " + m.env.Info.Pretty(r.Path) + "  " + r.Reason, st: sFaint, at: m.frame})
			}
		}
		if freed > 0 {
			verb := "moved to " + trashName(m.env.Info)
			if c.mode == cleaner.ModePermanent {
				verb = "deleted"
			}
			c.log = append(c.log, logLine{text: fmt.Sprintf("✔  %s  %s  %s", msg.cand.Name, util.Bytes(freed), verb), st: sOK, at: m.frame})
		}
		c.idx++
		cmd := c.prog.SetPercent(float64(c.idx) / float64(len(c.queue)))
		return tea.Batch(cmd, c.next(m))
	case tea.KeyMsg:
		key := msg.String()
		if c.typing {
			switch key {
			case "esc":
				m.go_(scrReview)
				c.cancel()
				if c.journal != nil {
					c.journal.Close()
				}
				return nil
			case "enter":
				want := c.batchWord()
				got := strings.TrimSpace(strings.ToLower(c.input.Value()))
				if got == want || (want == "y" && (got == "yes" || got == "")) {
					c.typing = false
					c.batchOK = true
					c.input.Blur()
					return c.next(m)
				}
				m.notify(fmt.Sprintf("type %q to confirm, or esc to go back", want), true)
				return nil
			}
			var cmd tea.Cmd
			c.input, cmd = c.input.Update(msg)
			return cmd
		}
		if c.asking {
			switch key {
			case "y", "Y":
				return c.confirmItem()
			case "n", "N", "s":
				c.skip(m, "skipped by you")
				cmd := c.prog.SetPercent(float64(c.idx) / float64(len(c.queue)))
				c.asking = false
				return tea.Batch(cmd, c.next(m))
			case "a", "A":
				c.yesAll = true
				return c.confirmItem()
			case "q", "esc":
				c.asking = false
				c.stopped = true
				return c.finish(m)
			}
			return nil
		}
		if key == "esc" || key == "q" {
			c.stop(m)
		}
	}
	return nil
}

func (c *cleanModel) view(m *model) string {
	var b strings.Builder
	title := "Cleaning"
	if c.mode == cleaner.ModePermanent {
		title = "Deleting permanently"
	}
	b.WriteString(m.header(title, sDim.Render(fmt.Sprintf("%d / %d ", min(c.idx, len(c.queue)), len(c.queue)))) + "\n\n")
	b.WriteString("  " + c.prog.View() + "\n\n")

	switch {
	case c.typing:
		n := len(c.queue)
		word := c.batchWord()
		card := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(pulse(m.frame, m.anim)).Padding(1, 3).Width(min(80, m.w-6))
		verb := "Move %d items (%s) to the " + trashName(m.env.Info) + "?"
		if c.mode == cleaner.ModePermanent {
			verb = "PERMANENTLY delete %d items (%s)? This cannot be undone."
		}
		text := sBold.Render(fmt.Sprintf(verb, n, util.Bytes(c.total()))) + "\n\n"
		if word == "y" {
			text += sDim.Render("Press ") + sKey.Render("enter") + sDim.Render(" or type ") + sKey.Render("y") + sDim.Render(" to confirm · esc to go back")
		} else {
			text += sDim.Render("Type ") + sKey.Render(word) + sDim.Render(" and press enter to confirm · esc to go back")
		}
		text += "\n" + c.input.View()
		if hasCaution(c.queue) {
			text += "\n\n" + sModer.Render("Caution items will still be confirmed one by one.")
		}
		b.WriteString(center(card.Render(text), m.w) + "\n")
	case c.guard != nil:
		b.WriteString(c.guard.view(m, min(84, m.w-6)) + "\n")
	case c.asking && c.idx < len(c.queue):
		b.WriteString(c.askCard(m) + "\n")
	case c.working && c.idx < len(c.queue):
		it := c.queue[c.idx]
		verb := "Moving to " + trashName(m.env.Info)
		if c.mode == cleaner.ModePermanent {
			verb = "Deleting"
		}
		b.WriteString("  " + spinner(m.frame, m.anim) + " " + sText.Render(verb+" ") + sBold.Render(it.Name) + "  " +
			sFaint.Render(util.TruncatePath(m.env.Info.Pretty(it.Path), m.w-40)) + "\n")
	default:
		b.WriteString("\n")
	}

	b.WriteString("\n")
	logH := m.h - lipgloss.Height(b.String()) - 3
	start := max(0, len(c.log)-logH)
	for _, l := range c.log[start:] {
		text := util.Truncate(l.text, m.w-4)
		age := m.frame - l.at
		if m.anim && age < 8 {
			// typewriter reveal for fresh log lines
			r := []rune(text)
			cut := int(float64(len(r)) * easeOutCubic(float64(age+1)/8))
			text = string(r[:cut])
		}
		b.WriteString("  " + l.st.Render(text) + "\n")
	}
	if t := m.toastLine(); t != "" {
		b.WriteString("\n  " + t)
	}
	return b.String()
}

func hasCaution(items []*scanner.Candidate) bool {
	for _, it := range items {
		if it.Risk == rules.Caution {
			return true
		}
	}
	return false
}

func (c *cleanModel) askCard(m *model) string {
	it := c.queue[c.idx]
	w := min(84, m.w-6)
	age := m.frame - c.askAt
	border := pulse(m.frame, m.anim)
	if it.Risk == rules.Caution || c.mode == cleaner.ModePermanent {
		border = cCaution
	}
	st := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(border).Padding(1, 3).Width(w)
	var t strings.Builder
	head := fmt.Sprintf("Remove item %d of %d?", c.idx+1, len(c.queue))
	t.WriteString(sDim.Render(head) + "\n\n")
	t.WriteString(sBold.Render(it.Name) + "  " + riskStyle(it.Risk, false).Render(it.RiskName) + "\n")
	t.WriteString(sDim.Render(util.TruncatePath(m.env.Info.Pretty(it.Path), w-8)) + "\n\n")
	size := shimmer(util.Bytes(it.Reclaim), float64(m.frame)/40, 0.08, true)
	files := ""
	if it.Files > 0 {
		files = sDim.Render(" · " + util.Count(it.Files) + " files")
	}
	t.WriteString(size + files + sDim.Render(" · "+rules.CategoryName(it.Category)) + "\n")
	if it.Rule != nil && it.Rule.Regenerate != "" {
		t.WriteString(sDim.Render("Rebuild with: ") + sText.Render(it.Rule.Regenerate) + "\n")
	}
	for _, n := range it.Notes {
		t.WriteString(sModer.Render("Note: "+n) + "\n")
	}
	if it.Risk == rules.Caution {
		t.WriteString(sWarn.Render("Caution: this may be expensive or impossible to regenerate.") + "\n")
		t.WriteString(sDim.Render("Removing it needs your password, its typed name and a math check.") + "\n")
	}
	action := sOK.Render("→ will be moved to the " + trashName(m.env.Info))
	if c.mode == cleaner.ModePermanent {
		action = sWarn.Render("→ will be PERMANENTLY deleted")
	}
	t.WriteString("\n" + action + "\n\n")
	keys := keyHint("y", "yes, remove", "n", "skip", "a", "yes to all remaining", "q", "stop")
	t.WriteString(keys)
	card := st.Render(t.String())
	if m.anim && age < 6 {
		// pop-in: card slides up slightly as it appears
		pad := int(4 * (1 - easeOutBack(float64(age+1)/6)))
		if pad > 0 {
			card = strings.Repeat("\n", pad) + card
		}
	}
	return center(card, m.w)
}

// ================================================================ summary

type summaryModel struct {
	results   []cleaner.Result
	mode      cleaner.Mode
	session   string
	removed   int
	failed    []cleaner.Result
	skipped   int
	bytes     int64
	counter   tween
	startedAt int
	undoAsk   bool
}

func newSummary(m *model, results []cleaner.Result, mode cleaner.Mode, session string) *summaryModel {
	s := &summaryModel{results: results, mode: mode, session: session, startedAt: m.frame}
	for _, r := range results {
		switch r.Status {
		case cleaner.Done:
			s.removed++
			s.bytes += r.Bytes
		case cleaner.Failed:
			s.failed = append(s.failed, r)
		case cleaner.Skipped:
			s.skipped++
		}
	}
	s.counter.set(float64(s.bytes))
	return s
}

func (s *summaryModel) step(m *model) { s.counter.step(m.anim) }

func (s *summaryModel) update(m *model, msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return nil
	}
	if s.undoAsk {
		switch k.String() {
		case "y", "Y":
			s.undoAsk = false
			n, fails := undoSession(m, s.session)
			if fails > 0 {
				m.notify(fmt.Sprintf("restored %d items, %d could not be restored", n, fails), true)
			} else {
				m.notify(fmt.Sprintf("restored %d items to where they were", n), false)
			}
			if m.res != nil && n > 0 {
				return m.startScan(m.res.req)
			}
		default:
			s.undoAsk = false
		}
		return nil
	}
	switch k.String() {
	case "u":
		if s.mode == cleaner.ModeTrash && s.removed > 0 && s.session != "" {
			s.undoAsk = true
		} else {
			m.notify("nothing to undo (permanent deletions cannot be undone)", true)
		}
	case "enter", "r":
		if m.res != nil {
			m.go_(scrResults)
		} else {
			m.go_(scrDashboard)
		}
	case "esc", "q":
		m.dash.build(m)
		m.go_(scrDashboard)
	}
	return nil
}

func (s *summaryModel) view(m *model) string {
	var b strings.Builder
	b.WriteString(m.header("Done", "") + "\n")
	if m.anim {
		b.WriteString(twinkle(m.w, m.frame, 1) + "\n")
	} else {
		b.WriteString("\n")
	}
	b.WriteString("\n")
	verb := "moved to the " + trashName(m.env.Info)
	if s.mode == cleaner.ModePermanent {
		verb = "freed"
	}
	big := util.Bytes(int64(s.counter.value()))
	scale := easeOutBack(float64(m.frame-s.startedAt) / 12)
	if !m.anim {
		scale = 1
	}
	_ = scale
	b.WriteString(center(shimmer(big, float64(m.frame)/30, 0.1, true), m.w) + "\n")
	b.WriteString(center(sDim.Render(verb), m.w) + "\n\n")

	stats := fmt.Sprintf("%s removed   %s skipped   %s failed",
		sOK.Render(fmt.Sprintf("%d", s.removed)), sDim.Render(fmt.Sprintf("%d", s.skipped)),
		map[bool]lipgloss.Style{true: sCaut, false: sDim}[len(s.failed) > 0].Render(fmt.Sprintf("%d", len(s.failed))))
	b.WriteString(center(stats, m.w) + "\n\n")

	if s.mode == cleaner.ModeTrash && s.removed > 0 {
		b.WriteString(center(sText.Render("Changed your mind? Press ")+sKey.Render("u")+sText.Render(" to put everything back."), m.w) + "\n")
		b.WriteString(center(sFaint.Render("Space is reclaimed when you empty the Trash, or run: smarttrash purge"), m.w) + "\n")
	}
	if s.session != "" {
		b.WriteString(center(sFaint.Render("session "+s.session+" · see History"), m.w) + "\n")
	}
	if len(s.failed) > 0 {
		b.WriteString("\n  " + sCaut.Render("Could not remove:") + "\n")
		for i, f := range s.failed {
			if i >= 8 {
				b.WriteString("  " + sFaint.Render(fmt.Sprintf("…and %d more", len(s.failed)-8)) + "\n")
				break
			}
			b.WriteString("  " + sDim.Render(util.Truncate(m.env.Info.Pretty(f.Path)+"  "+f.Reason, m.w-4)) + "\n")
		}
	}
	if s.undoAsk {
		card := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(pulse(m.frame, m.anim)).Padding(0, 2)
		b.WriteString("\n" + center(card.Render(sBold.Render(fmt.Sprintf("Restore %d items from the %s?", s.removed, trashName(m.env.Info)))+"   "+keyHint("y", "yes", "n", "no")), m.w) + "\n")
	}
	if m.anim {
		b.WriteString("\n" + twinkle(m.w, m.frame+7, 2) + "\n")
	}
	if t := m.toastLine(); t != "" {
		b.WriteString("\n" + center(t, m.w) + "\n")
	}
	b.WriteString("\n" + center(keyHint("enter", "back to results", "u", "undo", "esc", "home"), m.w))
	return b.String()
}

// undoSession restores everything a session moved to the trash.
func undoSession(m *model, id string) (restored, failed int) {
	r, f, err := ops.Undo(m.env, id)
	if err != nil {
		return 0, 1
	}
	return r, f
}
