package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/avik-root/SmartTrash/internal/app"
	"github.com/avik-root/SmartTrash/internal/config"
	"github.com/avik-root/SmartTrash/internal/platform"
	"github.com/avik-root/SmartTrash/internal/rules"
	"github.com/avik-root/SmartTrash/internal/safety"
)

const (
	stWelcome = iota
	stSystem
	stSafety
	stScope
	stConsent
	stCategories
	stPrefs
	stSummary
	stCount
)

var stepNames = []string{"Welcome", "System", "Safety", "Scope", "Permission", "Ecosystems", "Preferences", "Save"}

type toggleItem struct {
	id, label, hint string
	on              bool
}

type prefRow struct {
	label   string
	options []string
	index   int
}

type setupModel struct {
	firstRun bool
	step     int
	stepAt   int
	cfg      *config.Config
	cursor   int
	offset   int

	scopes []string
	roots  []toggleItem
	cats   []toggleItem
	prefs  []prefRow

	input    textinput.Model
	inputFor string // "root" | "protect" | "consent"
	guard    *safety.Guard
}

func newSetup(m *model) *setupModel {
	s := &setupModel{firstRun: m.env.Cfg == nil, stepAt: m.frame}
	base := m.env.Config()
	cp := *base
	cp.Scope.Roots = append([]string{}, base.Scope.Roots...)
	cp.Protect.Paths = append([]string{}, base.Protect.Paths...)
	cp.Categories.Enabled = append([]string{}, base.Categories.Enabled...)
	s.cfg = &cp
	s.guard = m.env.Guard()
	s.scopes = []string{"project", "roots", "home", "system"}

	// workspace roots: configured + discovered
	have := map[string]bool{}
	for _, r := range s.cfg.Scope.Roots {
		p := m.env.Info.Expand(r)
		have[p] = true
		s.roots = append(s.roots, toggleItem{id: p, label: m.env.Info.Pretty(p), on: true})
	}
	for _, p := range app.DiscoverRoots(m.env.Info) {
		if !have[p] {
			s.roots = append(s.roots, toggleItem{id: p, label: m.env.Info.Pretty(p), on: s.firstRun})
		}
	}
	if s.firstRun && len(s.roots) > 0 {
		s.cfg.General.DefaultScope = "roots"
	} else if s.firstRun {
		s.cfg.General.DefaultScope = "project"
	}

	enabled := map[string]bool{}
	for _, c := range s.cfg.Categories.Enabled {
		enabled[c] = true
	}
	for _, c := range rules.Categories {
		hint := ""
		if rules.Detected(c, m.env.Info.Toolchains) {
			hint = "detected"
		}
		s.cats = append(s.cats, toggleItem{id: c.ID, label: c.Name, hint: hint, on: enabled[c.ID]})
	}

	g := s.cfg.General
	s.prefs = []prefRow{
		{label: "When removing", options: []string{"Move to " + trashName(m.env.Info) + " (recoverable)", "Delete permanently"}, index: b2i(g.DeleteMode == "permanent")},
		{label: "Ask me", options: []string{"before every single item", "once per batch (caution items still ask)"}, index: b2i(!g.ConfirmEach)},
		{label: "Project counts as stale after", options: []string{"7 days", "14 days", "30 days", "60 days", "90 days"}, index: indexOf([]int{7, 14, 30, 60, 90}, g.StaleDays, 1)},
		{label: "Hide items smaller than", options: []string{"0", "1MB", "10MB", "50MB", "100MB"}, index: indexOfS([]string{"0", "1MB", "10MB", "50MB", "100MB"}, g.MinSize, 1)},
		{label: "Deep scan: large folder threshold", options: []string{"200MB", "500MB", "1GB", "5GB"}, index: indexOfS([]string{"200MB", "500MB", "1GB", "5GB"}, s.cfg.Scope.LargeFolderSize, 1)},
		{label: "Include removable drives", options: []string{"no", "yes"}, index: b2i(s.cfg.Scope.IncludeRemovable)},
		{label: "Animations", options: []string{"on", "off"}, index: b2i(!g.Animations)},
	}
	s.input = textinput.New()
	s.input.CharLimit = 512
	return s
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func indexOf(list []int, v, def int) int {
	for i, x := range list {
		if x == v {
			return i
		}
	}
	return def
}

func indexOfS(list []string, v string, def int) int {
	for i, x := range list {
		if strings.EqualFold(x, v) {
			return i
		}
	}
	return def
}

func (s *setupModel) init() tea.Cmd { return nil }

func (s *setupModel) inputActive() bool { return s.inputFor != "" || s.step == stConsent }

func (s *setupModel) goStep(m *model, step int) tea.Cmd {
	s.step = step
	s.stepAt = m.frame
	s.cursor, s.offset = 0, 0
	s.inputFor = ""
	s.input.Blur()
	if step == stScope {
		for i, sc := range s.scopes {
			if sc == s.cfg.General.DefaultScope {
				s.cursor = i
			}
		}
	}
	if step == stConsent && !s.cfg.Permissions.SystemScan {
		s.inputFor = "consent"
		s.input.SetValue("")
		s.input.Placeholder = "scan system"
		return s.input.Focus()
	}
	return nil
}

func (s *setupModel) scopeRows() int { return len(s.scopes) + len(s.roots) + 1 }

func (s *setupModel) update(m *model, msg tea.Msg) tea.Cmd {
	if s.inputFor != "" {
		if k, ok := msg.(tea.KeyMsg); ok {
			switch k.String() {
			case "esc":
				if s.inputFor == "consent" {
					return s.goStep(m, s.step-1)
				}
				s.inputFor = ""
				s.input.Blur()
				return nil
			case "tab":
				if s.inputFor == "consent" {
					return s.goStep(m, s.step+1) // skip permission
				}
			case "enter":
				return s.submitInput(m)
			}
		}
		var cmd tea.Cmd
		s.input, cmd = s.input.Update(msg)
		return cmd
	}
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return nil
	}
	key := k.String()
	switch key {
	case "esc", "shift+tab":
		if s.step == stWelcome {
			if s.firstRun {
				return tea.Quit
			}
			m.go_(scrDashboard)
			return nil
		}
		return s.goStep(m, s.step-1)
	}
	switch s.step {
	case stWelcome, stSystem:
		if key == "enter" || key == " " {
			return s.goStep(m, s.step+1)
		}
	case stSafety:
		switch key {
		case "a":
			s.inputFor = "protect"
			s.input.SetValue("")
			s.input.Placeholder = "folder to protect, e.g. ~/clients/acme"
			return s.input.Focus()
		case "x", "backspace", "delete":
			if n := len(s.cfg.Protect.Paths); n > 0 {
				s.cfg.Protect.Paths = s.cfg.Protect.Paths[:n-1]
			}
		case "enter":
			return s.goStep(m, s.step+1)
		}
	case stScope:
		rows := s.scopeRows()
		switch key {
		case "up", "k":
			s.cursor = (s.cursor - 1 + rows) % rows
		case "down", "j", "tab":
			s.cursor = (s.cursor + 1) % rows
		case " ":
			s.toggleScope(m)
		case "enter":
			if s.cursor == rows-1 {
				s.toggleScope(m)
				return s.input.Focus()
			}
			if s.cfg.General.DefaultScope == "roots" && len(s.selectedRoots()) == 0 {
				m.notify("pick at least one workspace folder, or choose another default", true)
				return nil
			}
			return s.goStep(m, s.step+1)
		}
		if s.inputFor == "root" {
			return s.input.Focus()
		}
	case stConsent:
		switch key {
		case "r":
			s.cfg.Permissions.SystemScan = false
			s.cfg.Permissions.SystemScanGrantedAt = ""
			if s.cfg.General.DefaultScope == "system" {
				s.cfg.General.DefaultScope = "home"
			}
			return s.goStep(m, stConsent)
		case "enter", "tab":
			return s.goStep(m, s.step+1)
		}
	case stCategories:
		switch key {
		case "up", "k":
			s.cursor = (s.cursor - 1 + len(s.cats)) % len(s.cats)
		case "down", "j", "tab":
			s.cursor = (s.cursor + 1) % len(s.cats)
		case " ":
			s.cats[s.cursor].on = !s.cats[s.cursor].on
		case "a":
			all := true
			for _, c := range s.cats {
				all = all && c.on
			}
			for i := range s.cats {
				s.cats[i].on = !all
			}
		case "enter":
			return s.goStep(m, s.step+1)
		}
	case stPrefs:
		switch key {
		case "up", "k":
			s.cursor = (s.cursor - 1 + len(s.prefs)) % len(s.prefs)
		case "down", "j", "tab":
			s.cursor = (s.cursor + 1) % len(s.prefs)
		case "right", "l", " ":
			p := &s.prefs[s.cursor]
			p.index = (p.index + 1) % len(p.options)
		case "left", "h":
			p := &s.prefs[s.cursor]
			p.index = (p.index - 1 + len(p.options)) % len(p.options)
		case "enter":
			s.applyPrefs()
			return s.goStep(m, s.step+1)
		}
	case stSummary:
		if key == "enter" {
			return s.save(m)
		}
	}
	return nil
}

func (s *setupModel) toggleScope(m *model) {
	rows := s.scopeRows()
	switch {
	case s.cursor < len(s.scopes):
		s.cfg.General.DefaultScope = s.scopes[s.cursor]
	case s.cursor == rows-1:
		s.inputFor = "root"
		s.input.SetValue("")
		s.input.Placeholder = "folder path, e.g. ~/code"
	default:
		i := s.cursor - len(s.scopes)
		s.roots[i].on = !s.roots[i].on
	}
}

func (s *setupModel) submitInput(m *model) tea.Cmd {
	val := strings.TrimSpace(s.input.Value())
	switch s.inputFor {
	case "consent":
		switch strings.ToLower(val) {
		case "scan system":
			s.cfg.GrantSystemScan()
			m.notify("deep scan allowed", false)
			return s.goStep(m, s.step+1)
		case "":
			return s.goStep(m, s.step+1)
		}
		m.notify(`type exactly "scan system", or press tab to skip`, true)
		return nil
	case "root", "protect":
		if val == "" {
			s.inputFor = ""
			return nil
		}
		p := m.env.Info.Expand(val)
		if p == "" {
			m.notify("could not resolve "+val, true)
			return nil
		}
		abs, _ := filepath.Abs(p)
		if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
			m.notify("not a folder: "+abs, true)
			return nil
		}
		if s.inputFor == "root" {
			if v := s.guard.CheckScannable(abs); !v.Allowed {
				m.notify("can't scan there: "+v.Reason, true)
				return nil
			}
			s.roots = append(s.roots, toggleItem{id: abs, label: m.env.Info.Pretty(abs), on: true})
		} else {
			s.cfg.Protect.Paths = append(s.cfg.Protect.Paths, m.env.Info.Pretty(abs))
		}
		s.inputFor = ""
		s.input.Blur()
	}
	return nil
}

func (s *setupModel) selectedRoots() []string {
	var out []string
	for _, r := range s.roots {
		if r.on {
			out = append(out, r.label)
		}
	}
	return out
}

func (s *setupModel) applyPrefs() {
	g := &s.cfg.General
	g.DeleteMode = []string{"trash", "permanent"}[s.prefs[0].index]
	g.ConfirmEach = s.prefs[1].index == 0
	g.StaleDays = []int{7, 14, 30, 60, 90}[s.prefs[2].index]
	g.MinSize = s.prefs[3].options[s.prefs[3].index]
	s.cfg.Scope.LargeFolderSize = s.prefs[4].options[s.prefs[4].index]
	s.cfg.Scope.IncludeRemovable = s.prefs[5].index == 1
	g.Animations = s.prefs[6].index == 0
}

func (s *setupModel) save(m *model) tea.Cmd {
	s.applyPrefs()
	s.cfg.Scope.Roots = s.selectedRoots()
	var cats []string
	for _, c := range s.cats {
		if c.on {
			cats = append(cats, c.id)
		}
	}
	s.cfg.Categories.Enabled = cats
	if s.cfg.General.DefaultScope == "system" && !s.cfg.Permissions.SystemScan {
		s.cfg.General.DefaultScope = "home"
	}
	if err := s.cfg.Validate(); err != nil {
		m.notify(err.Error(), true)
		return nil
	}
	if err := m.env.Save(s.cfg); err != nil {
		m.notify("could not save: "+err.Error(), true)
		return nil
	}
	m.anim = s.cfg.General.Animations && m.opts.Animations
	if m.dash == nil {
		m.dash = newDash(m)
	}
	m.dash.build(m)
	m.notify("Setup saved to "+m.env.Info.Pretty(m.env.CfgPath), false)
	m.go_(scrDashboard)
	return nil
}

// ---------------------------------------------------------------- views

func (s *setupModel) progressDots(m *model) string {
	var parts []string
	for i := 0; i < stCount; i++ {
		switch {
		case i == s.step:
			parts = append(parts, lipgloss.NewStyle().Foreground(pulse(m.frame, m.anim)).Bold(true).Render("● "+stepNames[i]))
		case i < s.step:
			parts = append(parts, sSafe.Render("●"))
		default:
			parts = append(parts, sFaint.Render("○"))
		}
	}
	return strings.Join(parts, " ")
}

// revealLines shows lines one after another as a step appears.
func (s *setupModel) revealLines(m *model, lines []string) string {
	if !m.anim {
		return strings.Join(lines, "\n")
	}
	age := m.frame - s.stepAt
	n := age/2 + 1
	if n > len(lines) {
		n = len(lines)
	}
	return strings.Join(lines[:n], "\n")
}

func (s *setupModel) view(m *model) string {
	var b strings.Builder
	right := sDim.Render(fmt.Sprintf("step %d of %d ", s.step+1, stCount))
	b.WriteString(m.header("Setup", right) + "\n")
	b.WriteString(" " + s.progressDots(m) + "\n\n")
	var body []string
	var hint string
	ind := "   "
	switch s.step {
	case stWelcome:
		reveal := 1.0
		if m.anim {
			reveal = easeOutCubic(float64(m.frame-s.stepAt) / 16)
		}
		lw := lipgloss.Width(logoLines[0])
		for _, l := range strings.Split(logo(m.frame, reveal, m.anim), "\n") {
			body = append(body, strings.Repeat(" ", max(0, (m.w-lw)/2))+l)
		}
		body = append(body, "", center(sweepText("Welcome! Let's set things up. It takes about a minute.", m.frame/2, m.anim), m.w), "")
		for _, l := range []string{
			"SmartTrash finds junk that developers accumulate: node_modules, build outputs,",
			"virtualenvs, tool caches, OS & app caches, and the folders eating your disk.",
			"",
			sOK.Render("✔") + " It identifies your operating system first and loads a protection list:",
			"   system folders (like / , /System, C:\\Windows\\System32, /usr) can never be deleted.",
			sOK.Render("✔") + " It asks you before every deletion.",
			sOK.Render("✔") + " By default items go to the " + trashName(m.env.Info) + ", so you can always undo.",
		} {
			body = append(body, ind+"  "+sText.Render(l))
		}
		hint = keyHint("enter", "let's go", "esc", map[bool]string{true: "quit", false: "cancel"}[s.firstRun])
	case stSystem:
		i := m.env.Info
		check := func(ok bool, label, val string) string {
			mark := sOK.Render("✔")
			if !ok {
				mark = sModer.Render("!")
			}
			return ind + mark + " " + sDim.Render(padR(label, 18)) + sText.Render(val)
		}
		osName := i.OSName + " " + i.Version
		if i.DistroName != "" {
			osName = i.DistroName + " (" + i.Distro + ")"
		}
		body = append(body, ind+sBold.Render("Here's what SmartTrash detected about this machine"), "")
		body = append(body, check(i.Mode == platform.ModeFull, "Operating system", osName+" · "+i.Arch))
		if i.Mode != platform.ModeFull {
			body = append(body, ind+"  "+sModer.Render("read-only mode: "+i.ModeReason+" (scanning works, cleaning is disabled)"))
		}
		body = append(body, check(!i.Elevated, "User", i.Username+map[bool]string{true: " (elevated!)", false: " (normal user)"}[i.Elevated]))
		body = append(body, check(true, "Home", i.Home))
		var vols []string
		for _, v := range i.Volumes {
			if v.Kind != platform.KindPseudo {
				vols = append(vols, fmt.Sprintf("%s %s", v.Mount, sFaint.Render("("+v.FSType+", "+v.Kind+")")))
			}
		}
		body = append(body, check(true, "Drives", strings.Join(vols, "  ")))
		if i.FDA != nil {
			body = append(body, check(*i.FDA, "Full Disk Access", map[bool]string{true: "granted", false: "not granted: some private folders are skipped (optional)"}[*i.FDA]))
		}
		if i.WSL {
			body = append(body, check(true, "WSL", "detected: Windows drives under /mnt are skipped unless you include them"))
		}
		if i.Container {
			body = append(body, check(false, "Container", "running in a container: only its filesystem is visible"))
		}
		body = append(body, check(i.GitPath != "", "git", map[bool]string{true: "found: used to make sure tracked files are never offered", false: "not found: generic folders (build/, dist/) will be marked caution"}[i.GitPath != ""]))
		tc := strings.Join(i.Toolchains, ", ")
		if tc == "" {
			tc = "none detected"
		}
		body = append(body, check(true, "Toolchains", truncateANSI(tc, m.w-26)))
		hint = keyHint("enter", "continue", "esc", "back")
	case stSafety:
		var t0, t1, t2 int
		var samples []string
		for _, e := range s.guard.Entries() {
			switch e.Tier {
			case safety.Tier0:
				t0++
				if len(samples) < 7 && !e.User {
					samples = append(samples, m.env.Info.Pretty(e.Path))
				}
			case safety.Tier1:
				t1++
			case safety.Tier2:
				t2++
			}
		}
		body = append(body, ind+sBold.Render("Protection for "+m.env.Info.OSName+" is loaded"), "")
		body = append(body, ind+sCaut.Render("■ ")+sText.Render(fmt.Sprintf("%d forbidden", t0))+sDim.Render("   never read, never deleted (system, apps, credentials)"))
		body = append(body, ind+sModer.Render("■ ")+sText.Render(fmt.Sprintf("%d restricted", t1))+sDim.Render("  not searched; only known caches inside may be removed"))
		body = append(body, ind+sSafe.Render("■ ")+sText.Render(fmt.Sprintf("%d anchors", t2))+sDim.Render("     like your home folder: never deleted themselves"))
		body = append(body, "", ind+sDim.Render("e.g. ")+sFaint.Render(strings.Join(samples, "  ")))
		body = append(body, ind+sDim.Render("plus every git repository, every hidden folder in your home, and all mount points."))
		body = append(body, "", ind+sBold.Render("Your extra protected folders")+sFaint.Render("  (built-in protections can't be removed)"))
		if len(s.cfg.Protect.Paths) == 0 {
			body = append(body, ind+sFaint.Render("  none yet"))
		}
		for _, p := range s.cfg.Protect.Paths {
			body = append(body, ind+"  "+sSafe.Render("• ")+sText.Render(p))
		}
		if s.inputFor == "protect" {
			body = append(body, "", ind+s.input.View())
		}
		hint = keyHint("a", "add folder", "x", "remove last", "enter", "continue", "esc", "back")
	case stScope:
		body = append(body, ind+sBold.Render("Where should SmartTrash look by default?"), "")
		labels := map[string][2]string{
			"project": {"This folder", "wherever you run smarttrash"},
			"roots":   {"Workspace folders", "the folders ticked below"},
			"home":    {"Home folder", "all projects + developer caches"},
			"system":  {"Entire system", "needs permission (next step)"},
		}
		for i, sc := range s.scopes {
			radio := sDim.Render("( )")
			if s.cfg.General.DefaultScope == sc {
				radio = sOK.Render("(●)")
			}
			body = append(body, s.cursorLine(m, i, radio+" "+sText.Render(labels[sc][0])+sDim.Render("  "+labels[sc][1])))
		}
		body = append(body, "", ind+sBold.Render("Workspace folders")+sFaint.Render("  (found automatically: folders with git projects)"))
		for i, r := range s.roots {
			box := sDim.Render("[ ]")
			if r.on {
				box = sOK.Render("[✓]")
			}
			body = append(body, s.cursorLine(m, len(s.scopes)+i, box+" "+sText.Render(r.label)))
		}
		body = append(body, s.cursorLine(m, s.scopeRows()-1, sAccent.Render("+ add a folder…")))
		if s.inputFor == "root" {
			body = append(body, ind+"  "+s.input.View())
		}
		hint = keyHint("↑↓", "move", "space", "select / tick", "enter", "continue", "esc", "back")
	case stConsent:
		body = append(body, ind+sBold.Render("Deep scan permission"), "")
		for _, l := range []string{
			"A deep scan reads every local drive to show you:",
			"  • OS & app caches (" + map[string]string{"darwin": "~/Library/Caches, logs", "linux": "~/.cache, old /tmp files", "windows": "%TEMP%, INetCache, crash dumps"}[m.env.Info.OS] + ")",
			"  • browser caches, old installers, large log files",
			"  • high-storage folders and files (shown for information only)",
			"",
			"Protected system folders are never touched, and nothing is deleted",
			"without asking you first.",
		} {
			body = append(body, ind+sText.Render(l))
		}
		body = append(body, "")
		if s.cfg.Permissions.SystemScan {
			body = append(body, ind+sOK.Render("✔ Allowed")+sDim.Render(" ("+s.cfg.Permissions.SystemScanGrantedAt+")"))
			hint = keyHint("enter", "continue", "r", "revoke", "esc", "back")
		} else {
			body = append(body, ind+sDim.Render("Type ")+sKey.Render("scan system")+sDim.Render(" to allow it, or press ")+sKey.Render("tab")+sDim.Render(" to skip (you can allow it later)."))
			body = append(body, "", ind+s.input.View())
			hint = keyHint("enter", "confirm", "tab", "skip", "esc", "back")
		}
	case stCategories:
		body = append(body, ind+sBold.Render("What should SmartTrash look for?")+sFaint.Render("  every rule double-checks before offering anything"), "")
		listH := max(4, m.h-12)
		if s.cursor < s.offset {
			s.offset = s.cursor
		}
		if s.cursor >= s.offset+listH {
			s.offset = s.cursor - listH + 1
		}
		for i := s.offset; i < len(s.cats) && i < s.offset+listH; i++ {
			c := s.cats[i]
			box := sDim.Render("[ ]")
			if c.on {
				box = sOK.Render("[✓]")
			}
			line := box + " " + sText.Render(c.label)
			if c.hint != "" {
				line += "  " + sSafe.Render("● "+c.hint)
			}
			body = append(body, s.cursorLine(m, i, line))
		}
		hint = keyHint("space", "toggle", "a", "all / none", "enter", "continue", "esc", "back")
	case stPrefs:
		body = append(body, ind+sBold.Render("A few preferences"), "")
		for i, p := range s.prefs {
			val := p.options[p.index]
			valR := sAccent.Bold(true).Render("‹ " + val + " ›")
			if i == 0 && p.index == 1 {
				valR = sWarn.Render("‹ " + val + " ›")
			}
			body = append(body, s.cursorLine(m, i, sDim.Render(padR(p.label, 36))+valR))
		}
		body = append(body, "", ind+sFaint.Render("Caution items (archives, module caches, old installers) are always confirmed one by one."))
		hint = keyHint("↑↓", "move", "←→", "change", "enter", "continue", "esc", "back")
	case stSummary:
		s.applyPrefs()
		roots := s.selectedRoots()
		if len(roots) == 0 {
			roots = []string{"none"}
		}
		var cats int
		for _, c := range s.cats {
			if c.on {
				cats++
			}
		}
		row := func(k, v string) string { return ind + sDim.Render(padR(k, 22)) + sText.Render(v) }
		body = append(body, ind+sBold.Render("All set. Here's your setup"), "")
		body = append(body, row("Default scan", s.cfg.General.DefaultScope))
		body = append(body, row("Workspace folders", strings.Join(roots, ", ")))
		body = append(body, row("Deep scan", map[bool]string{true: "allowed", false: "not allowed (ask later)"}[s.cfg.Permissions.SystemScan]))
		body = append(body, row("Ecosystems", fmt.Sprintf("%d of %d enabled", cats, len(s.cats))))
		body = append(body, row("When removing", s.prefs[0].options[s.prefs[0].index]))
		body = append(body, row("Ask me", s.prefs[1].options[s.prefs[1].index]))
		body = append(body, row("Stale after", s.prefs[2].options[s.prefs[2].index]))
		body = append(body, row("Extra protected", fmt.Sprintf("%d folders", len(s.cfg.Protect.Paths))))
		body = append(body, "", ind+sFaint.Render("Saved to "+m.env.Info.Pretty(m.env.CfgPath)+" · change any time from Settings"))
		hint = keyHint("enter", "save & start", "esc", "back")
	}
	b.WriteString(s.revealLines(m, body) + "\n\n")
	if t := m.toastLine(); t != "" {
		b.WriteString("   " + t + "\n")
	}
	b.WriteString("\n   " + hint)
	return b.String()
}

func (s *setupModel) cursorLine(m *model, idx int, content string) string {
	if idx == s.cursor {
		marker := lipgloss.NewStyle().Foreground(pulse(m.frame, m.anim)).Bold(true).Render(" ▸ ")
		return lipgloss.NewStyle().Background(cRowBg).Width(m.w).Render(marker + content)
	}
	return "   " + content
}
