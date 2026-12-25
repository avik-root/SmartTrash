package tui

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/avik-root/SmartTrash/internal/app"
	"github.com/avik-root/SmartTrash/internal/rules"
	"github.com/avik-root/SmartTrash/internal/scanner"
	"github.com/avik-root/SmartTrash/internal/util"
)

type group struct {
	key      string
	label    string
	isPath   bool
	items    []*scanner.Candidate
	total    int64
	activity time.Time
	stale    bool
	viewOnly bool
	order    int
}

type row struct {
	g    *group
	item *scanner.Candidate
}

type resultsModel struct {
	req     app.Request
	label   string
	items   []*scanner.Candidate
	summary *scanner.Summary
	sel     map[int]bool

	groupByCat bool
	sortBy     int // 0 size, 1 oldest activity, 2 name
	collapsed  map[string]bool

	filter    textinput.Model
	filtering bool

	rows    []row
	groups  []*group
	dirty   bool
	cursor  int
	offset  int
	details bool

	revealAt  int
	maxItem   int64
	maxGroup  int64
	selCount  tween
	selBytes  tween
	viewOnly  int64
	deletable int
}

func newResults(m *model, req app.Request, label string, items []*scanner.Candidate, sum *scanner.Summary) *resultsModel {
	r := &resultsModel{req: req, label: label, items: items, summary: sum, sel: map[int]bool{}, collapsed: map[string]bool{},
		dirty: true, revealAt: m.frame}
	r.filter = textinput.New()
	r.filter.Placeholder = "filter by name, path or category"
	r.filter.Prompt = "/ "
	for _, c := range items {
		if c.Preselect() {
			r.sel[c.ID] = true
		}
	}
	r.rebuild(m)
	r.selCount.snap()
	return r
}

func (r *resultsModel) selected() []*scanner.Candidate {
	var out []*scanner.Candidate
	for _, c := range r.items {
		if r.sel[c.ID] && !c.ViewOnly {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Reclaim > out[j].Reclaim })
	return out
}

func (r *resultsModel) totals() (int, int64) {
	n, b := 0, int64(0)
	for _, c := range r.items {
		if r.sel[c.ID] && !c.ViewOnly {
			n++
			b += c.Reclaim
		}
	}
	return n, b
}

// remove drops items that were cleaned (by path) and refreshes the view.
func (r *resultsModel) remove(m *model, done map[string]bool) {
	var keep []*scanner.Candidate
	for _, c := range r.items {
		if len(c.Members) > 0 {
			var ms []scanner.Member
			var sz int64
			for _, mb := range c.Members {
				if !done[mb.Path] {
					ms = append(ms, mb)
					sz += mb.Size
				}
			}
			if len(ms) == 0 {
				delete(r.sel, c.ID)
				continue
			}
			c.Members, c.Reclaim, c.Files = ms, sz, int64(len(ms))
			keep = append(keep, c)
			continue
		}
		if done[c.Path] {
			delete(r.sel, c.ID)
			continue
		}
		keep = append(keep, c)
	}
	r.items = keep
	r.dirty = true
	r.rebuild(m)
}

func (r *resultsModel) matches(c *scanner.Candidate, q string) bool {
	if q == "" {
		return true
	}
	q = strings.ToLower(q)
	return strings.Contains(strings.ToLower(c.Path), q) || strings.Contains(strings.ToLower(c.Name), q) ||
		strings.Contains(strings.ToLower(rules.CategoryName(c.Category)), q) || strings.Contains(c.RiskName, q)
}

func (r *resultsModel) rebuild(m *model) {
	if !r.dirty {
		return
	}
	r.dirty = false
	q := strings.TrimSpace(r.filter.Value())
	byKey := map[string]*group{}
	var groups []*group
	r.maxItem, r.viewOnly, r.deletable = 0, 0, 0
	for _, c := range r.items {
		if c.ViewOnly {
			r.viewOnly += c.Reclaim
		} else {
			r.deletable++
		}
		if !r.matches(c, q) {
			continue
		}
		key, label, isPath, order := c.Group, c.Group, false, 0
		switch {
		case c.ViewOnly:
			key, label, order = scanner.GroupLarge, scanner.GroupLarge, 3
		case r.groupByCat:
			key, label = c.Category, rules.CategoryName(c.Category)
		case c.Group == scanner.GroupDevCaches:
			order = 1
		case c.Group == scanner.GroupSystem:
			order = 1
		case c.Group == scanner.GroupClutter:
			order = 2
		default:
			label, isPath = m.env.Info.Pretty(c.Group), true
		}
		g := byKey[key]
		if g == nil {
			g = &group{key: key, label: label, isPath: isPath, stale: true, viewOnly: c.ViewOnly, order: order}
			byKey[key] = g
			groups = append(groups, g)
		}
		g.items = append(g.items, c)
		g.total += c.Reclaim
		if c.LastActivity.After(g.activity) {
			g.activity = c.LastActivity
		}
		if isPath && !c.Stale {
			g.stale = false
		}
		if c.Reclaim > r.maxItem && !c.ViewOnly {
			r.maxItem = c.Reclaim
		}
	}
	r.maxGroup = 0
	for _, g := range groups {
		if g.total > r.maxGroup && !g.viewOnly {
			r.maxGroup = g.total
		}
		sort.SliceStable(g.items, func(i, j int) bool { return r.less(g.items[i], g.items[j]) })
	}
	sort.SliceStable(groups, func(i, j int) bool {
		if groups[i].order != groups[j].order && (groups[i].viewOnly || groups[j].viewOnly) {
			return groups[i].order < groups[j].order
		}
		switch r.sortBy {
		case 1:
			return groups[i].activity.Before(groups[j].activity)
		case 2:
			return groups[i].label < groups[j].label
		}
		return groups[i].total > groups[j].total
	})
	r.groups = groups
	r.rows = r.rows[:0]
	for _, g := range groups {
		r.rows = append(r.rows, row{g: g})
		if r.collapsed[g.key] {
			continue
		}
		for _, c := range g.items {
			r.rows = append(r.rows, row{g: g, item: c})
		}
	}
	if r.cursor >= len(r.rows) {
		r.cursor = max(0, len(r.rows)-1)
	}
	n, b := r.totals()
	r.selCount.set(float64(n))
	r.selBytes.set(float64(b))
}

func (r *resultsModel) less(a, b *scanner.Candidate) bool {
	switch r.sortBy {
	case 1:
		return a.LastActivity.Before(b.LastActivity)
	case 2:
		return a.Name < b.Name
	}
	return a.Reclaim > b.Reclaim
}

func (r *resultsModel) step(m *model) {
	r.selCount.step(m.anim)
	r.selBytes.step(m.anim)
}

func (r *resultsModel) listHeight(m *model) int {
	h := m.h - 6
	if r.details {
		h -= 9
	}
	if r.filtering || r.filter.Value() != "" {
		h--
	}
	return max(3, h)
}

func (r *resultsModel) toggleGroup(g *group, on bool) {
	for _, c := range g.items {
		if c.ViewOnly {
			continue
		}
		if on {
			r.sel[c.ID] = true
		} else {
			delete(r.sel, c.ID)
		}
	}
}

func (r *resultsModel) groupState(g *group) (selected, selectable int) {
	for _, c := range g.items {
		if c.ViewOnly {
			continue
		}
		selectable++
		if r.sel[c.ID] {
			selected++
		}
	}
	return
}

func (r *resultsModel) update(m *model, msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		if r.filtering {
			var cmd tea.Cmd
			r.filter, cmd = r.filter.Update(msg)
			return cmd
		}
		return nil
	}
	if r.filtering {
		switch k.String() {
		case "esc":
			r.filter.SetValue("")
			r.filtering = false
			r.filter.Blur()
		case "enter":
			r.filtering = false
			r.filter.Blur()
		default:
			var cmd tea.Cmd
			r.filter, cmd = r.filter.Update(msg)
			r.dirty = true
			r.cursor, r.offset = 0, 0
			r.rebuild(m)
			return cmd
		}
		r.dirty = true
		r.rebuild(m)
		return nil
	}
	cur := r.current()
	switch k.String() {
	case "up", "k":
		if r.cursor > 0 {
			r.cursor--
		}
	case "down", "j":
		if r.cursor < len(r.rows)-1 {
			r.cursor++
		}
	case "pgup", "ctrl+u":
		r.cursor = max(0, r.cursor-r.listHeight(m))
	case "pgdown", "ctrl+d":
		r.cursor = min(len(r.rows)-1, r.cursor+r.listHeight(m))
	case "home", "g":
		r.cursor = 0
	case "end", "G":
		r.cursor = max(0, len(r.rows)-1)
	case " ":
		if cur == nil {
			break
		}
		if cur.item == nil {
			s, n := r.groupState(cur.g)
			if n == 0 {
				m.notify("view-only folders are shown for information and are never deleted", true)
				break
			}
			r.toggleGroup(cur.g, s < n)
		} else if cur.item.ViewOnly {
			m.notify("view only: SmartTrash never deletes this. Press o to open it", true)
		} else if r.sel[cur.item.ID] {
			delete(r.sel, cur.item.ID)
		} else {
			r.sel[cur.item.ID] = true
		}
		r.dirty = true
	case "right", "l":
		if cur != nil && cur.item == nil {
			delete(r.collapsed, cur.g.key)
			r.dirty = true
		}
	case "left", "h":
		if cur != nil {
			r.collapsed[cur.g.key] = true
			r.dirty = true
			r.rebuild(m)
			for i, rw := range r.rows {
				if rw.item == nil && rw.g.key == cur.g.key {
					r.cursor = i
				}
			}
		}
	case "c":
		allCollapsed := true
		for _, g := range r.groups {
			if !r.collapsed[g.key] {
				allCollapsed = false
			}
		}
		for _, g := range r.groups {
			if allCollapsed {
				delete(r.collapsed, g.key)
			} else {
				r.collapsed[g.key] = true
			}
		}
		r.cursor = 0
		r.dirty = true
	case "a":
		for _, rw := range r.rows {
			if rw.item != nil && !rw.item.ViewOnly {
				r.sel[rw.item.ID] = true
			}
		}
		for _, g := range r.groups {
			if r.collapsed[g.key] {
				r.toggleGroup(g, true)
			}
		}
		r.dirty = true
	case "A":
		r.sel = map[int]bool{}
		for _, c := range r.items {
			if !c.ViewOnly && c.Risk == rules.Safe && r.matches(c, r.filter.Value()) {
				r.sel[c.ID] = true
			}
		}
		r.dirty = true
	case "n":
		r.sel = map[int]bool{}
		r.dirty = true
	case "i":
		for _, c := range r.items {
			if c.ViewOnly || !r.matches(c, r.filter.Value()) {
				continue
			}
			if r.sel[c.ID] {
				delete(r.sel, c.ID)
			} else {
				r.sel[c.ID] = true
			}
		}
		r.dirty = true
	case "/":
		r.filtering = true
		return r.filter.Focus()
	case "s":
		r.sortBy = (r.sortBy + 1) % 3
		m.notify("sorted by "+[]string{"size", "oldest activity", "name"}[r.sortBy], false)
		r.dirty = true
	case "tab":
		r.groupByCat = !r.groupByCat
		r.cursor, r.offset = 0, 0
		m.notify("grouped by "+map[bool]string{true: "category", false: "project"}[r.groupByCat], false)
		r.dirty = true
	case "d":
		r.details = !r.details
	case "o":
		if cur != nil {
			p := ""
			if cur.item != nil {
				p = cur.item.Path
			} else if cur.g.isPath {
				p = cur.g.key
			}
			if p != "" {
				if err := reveal(p); err != nil {
					m.notify("could not open file manager: "+err.Error(), true)
				}
			}
		}
	case "x":
		if cur != nil && cur.item != nil {
			cfg := m.env.Config()
			cfg.Scope.Exclude = append(cfg.Scope.Exclude, cur.item.Path)
			if err := m.env.Save(cfg); err != nil {
				m.notify("could not save: "+err.Error(), true)
				break
			}
			r.remove(m, map[string]bool{cur.item.Path: true})
			m.notify("excluded from future scans: "+m.env.Info.Pretty(cur.item.Path), false)
		}
	case "r":
		return m.startScan(r.req)
	case "enter":
		sel := r.selected()
		if len(sel) == 0 {
			m.notify("nothing selected: press space to select items", true)
			break
		}
		m.rev = newReview(m, sel)
		m.go_(scrReview)
	case "esc", "q":
		m.dash.build(m)
		m.go_(scrDashboard)
	}
	r.rebuild(m)
	r.ensureVisible(m)
	return nil
}

func (r *resultsModel) current() *row {
	if r.cursor < 0 || r.cursor >= len(r.rows) {
		return nil
	}
	return &r.rows[r.cursor]
}

func (r *resultsModel) ensureVisible(m *model) {
	h := r.listHeight(m)
	if r.cursor < r.offset {
		r.offset = r.cursor
	}
	if r.cursor >= r.offset+h {
		r.offset = r.cursor - h + 1
	}
	if r.offset < 0 {
		r.offset = 0
	}
}

func (r *resultsModel) view(m *model) string {
	var b strings.Builder
	total := int64(0)
	for _, c := range r.items {
		if !c.ViewOnly {
			total += c.Reclaim
		}
	}
	right := sDim.Render(fmt.Sprintf("%d items · ", r.deletable)) + sBold.Render(util.Bytes(total))
	if r.viewOnly > 0 {
		right += sView.Render("  +" + util.Bytes(r.viewOnly) + " view-only")
	}
	b.WriteString(m.header("Results", right+" ") + "\n")
	sub := " " + sDim.Render(r.label)
	if r.summary != nil {
		if r.summary.Cancelled {
			sub += sModer.Render("  · scan stopped early")
		}
		if len(r.summary.RootErrors) > 0 {
			sub += sCaut.Render("  · " + r.summary.RootErrors[0])
		}
	}
	b.WriteString(sub + "\n")
	if r.filtering || r.filter.Value() != "" {
		b.WriteString(" " + r.filter.View() + "\n")
	}

	h := r.listHeight(m)
	r.ensureVisible(m)
	if len(r.rows) == 0 {
		msg := "Nothing to clean here. This folder is already tidy."
		if r.filter.Value() != "" {
			msg = "No items match the filter."
		}
		b.WriteString("\n\n" + center(shimmer(msg, float64(m.frame)/50, 0.02, false), m.w) + "\n")
		for i := 0; i < h-3; i++ {
			b.WriteString("\n")
		}
	} else {
		end := min(len(r.rows), r.offset+h)
		for i := r.offset; i < end; i++ {
			b.WriteString(r.renderRow(m, r.rows[i], i == r.cursor, i) + "\n")
		}
		for i := end - r.offset; i < h; i++ {
			b.WriteString("\n")
		}
	}
	if r.details {
		b.WriteString(r.detailsView(m))
	}
	b.WriteString(m.rule() + "\n")
	n := int(r.selCount.value() + 0.5)
	bytes := int64(r.selBytes.value())
	selText := sDim.Render("Selected ") + sBold.Render(fmt.Sprintf("%d", n)) + sDim.Render(" · ") +
		lipgloss.NewStyle().Foreground(cSafe).Bold(true).Render(util.Bytes(bytes))
	hint := keyHint("space", "select", "a/n", "all/none", "/", "filter", "s", "sort", "tab", "group", "d", "details", "enter", "clean", "?", "help")
	if t := m.toastLine(); t != "" {
		hint = t
	}
	b.WriteString(" " + selText + "   " + hint)
	return b.String()
}

func (r *resultsModel) barProgress(m *model) float64 {
	if !m.anim {
		return 1
	}
	return easeOutCubic(float64(m.frame-r.revealAt) / 14)
}

func (r *resultsModel) renderRow(m *model, rw row, cursor bool, idx int) string {
	w := m.w
	barW := 0
	switch {
	case w >= 110:
		barW = 14
	case w >= 90:
		barW = 8
	}
	showCat := w >= 96
	catW := 0
	if showCat {
		catW = 13
	}
	ageW := 9
	sizeW := 9
	riskW := 9
	marker := "  "
	if cursor {
		marker = lipgloss.NewStyle().Foreground(pulse(m.frame, m.anim)).Bold(true).Render("▌ ")
	}
	// stagger the reveal of rows on first display
	prog := r.barProgress(m)
	if m.anim {
		rowDelay := float64(idx-r.offset) * 0.6
		prog = easeOutCubic((float64(m.frame-r.revealAt) - rowDelay) / 14)
	}

	var line string
	if rw.item == nil {
		g := rw.g
		arrow := "▾"
		if r.collapsed[g.key] {
			arrow = "▸"
		}
		s, n := r.groupState(g)
		box := "   "
		switch {
		case n == 0:
			box = sView.Render("[-]")
		case s == 0:
			box = sDim.Render("[ ]")
		case s == n:
			box = sOK.Render("[✓]")
		default:
			box = sModer.Render("[■]")
		}
		fixed := 2 + 2 + 4 + sizeW + 1 + barW + 1 + ageW + 2
		labelW := max(10, w-fixed)
		label := g.label
		badge := ""
		if g.isPath && !g.stale {
			badge = "  ● active " + util.Ago(g.activity)
		}
		if g.isPath {
			label = util.TruncatePath(label, labelW-lipgloss.Width(badge)-6)
		} else {
			label = util.Truncate(label, labelW-lipgloss.Width(badge)-6)
		}
		count := fmt.Sprintf(" (%d)", len(g.items))
		labelR := sBold.Render(label) + sFaint.Render(count)
		if g.viewOnly {
			labelR = sView.Bold(true).Render(label) + sFaint.Render(count)
		}
		if badge != "" {
			labelR += sModer.Render(badge)
		}
		labelR = padR(labelR, labelW)
		var barS string
		if barW > 0 {
			frac := 0.0
			if r.maxGroup > 0 {
				frac = float64(g.total) / float64(r.maxGroup)
			}
			c := lipgloss.Color(gradientAt(float64(idx)/12 + float64(m.frame)/300).Hex())
			if g.viewOnly {
				c, frac = cView, 0
			}
			barS = " " + bar(frac*prog, barW, c)
		}
		age := ""
		if g.isPath {
			age = util.Ago(g.activity)
		}
		line = marker + sDim.Render(arrow) + " " + box + " " + labelR + " " + sBold.Render(util.PadLeft(util.Bytes(g.total), sizeW)) +
			barS + " " + sFaint.Render(util.PadLeft(age, ageW))
	} else {
		c := rw.item
		box := sDim.Render("[ ]")
		if c.ViewOnly {
			box = sView.Render("[-]")
		} else if r.sel[c.ID] {
			box = sOK.Render("[✓]")
		}
		fixed := 2 + 4 + 4 + catW + riskW + 1 + sizeW + 1 + barW + 1 + ageW + 2
		nameW := max(8, w-fixed)
		name := c.Name
		if rw.g.key == scanner.GroupLarge || rw.g.key == scanner.GroupSystem || rw.g.key == scanner.GroupDevCaches ||
			rw.g.key == scanner.GroupClutter || r.groupByCat {
			// show a path for items outside project groups
			name = util.TruncatePath(m.env.Info.Pretty(c.Path), nameW)
			if len(c.Members) > 0 {
				name = c.Name + " · " + m.env.Info.Pretty(c.Path)
			}
		}
		if len(c.Members) > 0 && rw.g.isPath {
			name = fmt.Sprintf("%s (%d files)", c.Name, len(c.Members))
		}
		nameR := sText.Render(util.PadRight(name, nameW))
		if cursor {
			nameR = sBold.Render(util.PadRight(name, nameW))
		}
		cat := ""
		if showCat {
			cat = sFaint.Render(util.PadRight(shortCat(c.Category), catW))
		}
		riskName := c.RiskName
		risk := riskStyle(c.Risk, c.ViewOnly).Render(util.PadRight(riskName, riskW))
		var barS string
		if barW > 0 {
			frac := 0.0
			if r.maxItem > 0 && !c.ViewOnly {
				frac = float64(c.Reclaim) / float64(r.maxItem)
			}
			barS = " " + bar(frac*prog, barW, riskColor(c.Risk, c.ViewOnly))
		}
		age := util.Ago(c.LastActivity)
		if c.LastActivity.IsZero() {
			age = util.Ago(c.ModTime)
		}
		line = marker + "    " + box + " " + nameR + cat + risk + " " + sBold.Render(util.PadLeft(util.Bytes(c.Reclaim), sizeW)) +
			barS + " " + sFaint.Render(util.PadLeft(age, ageW))
	}
	if cursor {
		return lipgloss.NewStyle().Background(cRowBg).Width(w).Render(line)
	}
	return line
}

func shortCat(id string) string {
	switch id {
	case "javascript":
		return "JavaScript"
	case "global-caches":
		return "Cache"
	case "os-junk":
		return "OS clutter"
	case "downloads":
		return "Downloads"
	case "system":
		return "System"
	case "browser":
		return "Browser"
	case "large":
		return "Storage"
	case "editors":
		return "Editor"
	case "tools":
		return "Tools"
	case "jvm":
		return "JVM"
	case "dotnet":
		return ".NET"
	case "apple":
		return "Apple"
	case "cpp":
		return "C/C++"
	case "infra":
		return "Infra"
	case "game":
		return "Game"
	}
	if id == "" {
		return ""
	}
	return strings.ToUpper(id[:1]) + id[1:]
}

func (r *resultsModel) detailsView(m *model) string {
	var b strings.Builder
	b.WriteString(m.rule() + "\n")
	cur := r.current()
	lines := []string{}
	if cur == nil {
		lines = append(lines, sDim.Render("  nothing selected"))
	} else if cur.item == nil {
		g := cur.g
		s, n := r.groupState(g)
		lines = append(lines, "  "+sBold.Render(g.label))
		lines = append(lines, fmt.Sprintf("  %s %d items · %s · %d of %d selected", sDim.Render("contains"), len(g.items), util.Bytes(g.total), s, n))
		if g.isPath {
			lines = append(lines, "  "+sDim.Render("last activity ")+util.Ago(g.activity)+
				sFaint.Render(map[bool]string{true: "  (stale: pre-selected)", false: "  (active recently: moderate items not pre-selected)"}[g.stale]))
		}
		if g.viewOnly {
			lines = append(lines, "  "+sView.Render("High-storage folders are shown so you can see where space goes. SmartTrash never deletes them."))
		}
	} else {
		c := cur.item
		rule := c.Rule
		title := sBold.Render(c.Name) + "  " + riskStyle(c.Risk, c.ViewOnly).Render(c.RiskName)
		if rule != nil {
			title += sFaint.Render("  rule " + rule.ID)
		}
		lines = append(lines, "  "+title)
		lines = append(lines, "  "+sDim.Render(util.TruncatePath(m.env.Info.Pretty(c.Path), m.w-4)))
		if rule != nil && rule.Description != "" {
			lines = append(lines, "  "+sText.Render(rule.Description))
		}
		var why []string
		if c.Evidence.Marker != "" {
			why = append(why, "found "+filepath.Base(c.Evidence.Marker)+" next to it")
		}
		if c.Evidence.Contains != "" {
			why = append(why, "contains "+filepath.Base(c.Evidence.Contains))
		}
		if c.GitStatus != "" {
			why = append(why, c.GitStatus)
		}
		if len(why) > 0 {
			lines = append(lines, "  "+sDim.Render("why   ")+sText.Render(strings.Join(why, " · ")))
		}
		sizeLine := fmt.Sprintf("%s files · %s on disk", util.Count(c.Files), util.Bytes(c.Allocated))
		if c.Hardlinked > 0 {
			sizeLine += fmt.Sprintf(" · %s shared via hard links (not counted)", util.Bytes(c.Hardlinked))
		}
		lines = append(lines, "  "+sDim.Render("size  ")+sText.Render(sizeLine))
		if c.ViewOnly && rule != nil && rule.Advice != "" {
			lines = append(lines, "  "+sDim.Render("tip   ")+sView.Render(rule.Advice))
		} else if rule != nil && rule.Regenerate != "" {
			tip := rule.Regenerate
			if len(rule.Native) > 0 {
				tip += "   (or: " + strings.Join(rule.Native, " ") + ")"
			}
			lines = append(lines, "  "+sDim.Render("undo  ")+sText.Render(tip))
		}
		for _, n := range c.Notes {
			lines = append(lines, "  "+sModer.Render("note  ")+sDim.Render(n))
		}
	}
	for i := 0; i < 8; i++ {
		if i < len(lines) {
			b.WriteString(truncLine(lines[i], m.w) + "\n")
		} else {
			b.WriteString("\n")
		}
	}
	return b.String()
}

func truncLine(s string, w int) string {
	if lipgloss.Width(s) <= w {
		return s
	}
	return truncateANSI(s, w)
}
