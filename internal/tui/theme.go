package tui

import (
	"math"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	colorful "github.com/lucasb-eyer/go-colorful"

	"github.com/avik-root/SmartTrash/internal/rules"
)

// ---------------------------------------------------------------- colours

var (
	palette = mustColors("#FF5F87", "#C86BFF", "#6C8CFF", "#3EC9FF", "#4FE3C1")

	cText    = lipgloss.AdaptiveColor{Light: "#262636", Dark: "#E6E6F0"}
	cDim     = lipgloss.AdaptiveColor{Light: "#5F5F78", Dark: "#9A9AB5"}
	cFaint   = lipgloss.AdaptiveColor{Light: "#9A9AB0", Dark: "#5C5C78"}
	cRowBg   = lipgloss.AdaptiveColor{Light: "#E8E6F7", Dark: "#24243A"}
	cSafe    = lipgloss.Color("#4FE3A0")
	cModer   = lipgloss.Color("#FFC857")
	cCaution = lipgloss.Color("#FF6B6B")
	cView    = lipgloss.Color("#7AA2F7")
	cAccent  = lipgloss.Color("#C86BFF")
	cPink    = lipgloss.Color("#FF5F87")

	sText   = lipgloss.NewStyle().Foreground(cText)
	sBold   = lipgloss.NewStyle().Foreground(cText).Bold(true)
	sDim    = lipgloss.NewStyle().Foreground(cDim)
	sFaint  = lipgloss.NewStyle().Foreground(cFaint)
	sKey    = lipgloss.NewStyle().Foreground(cAccent).Bold(true)
	sSafe   = lipgloss.NewStyle().Foreground(cSafe)
	sModer  = lipgloss.NewStyle().Foreground(cModer)
	sCaut   = lipgloss.NewStyle().Foreground(cCaution)
	sView   = lipgloss.NewStyle().Foreground(cView)
	sWarn   = lipgloss.NewStyle().Foreground(cCaution).Bold(true)
	sOK     = lipgloss.NewStyle().Foreground(cSafe).Bold(true)
	sAccent = lipgloss.NewStyle().Foreground(cAccent)
)

func mustColors(hex ...string) []colorful.Color {
	out := make([]colorful.Color, len(hex))
	for i, h := range hex {
		c, _ := colorful.Hex(h)
		out[i] = c
	}
	return out
}

// gradientAt returns the palette colour at t, cycling seamlessly.
func gradientAt(t float64) colorful.Color {
	t = t - math.Floor(t)
	n := len(palette)
	pos := t * float64(n)
	i := int(pos) % n
	j := (i + 1) % n
	return palette[i].BlendLuv(palette[j], pos-math.Floor(pos)).Clamped()
}

func riskStyle(r rules.Risk, viewOnly bool) lipgloss.Style {
	if viewOnly {
		return sView
	}
	switch r {
	case rules.Safe:
		return sSafe
	case rules.Moderate:
		return sModer
	}
	return sCaut
}

func riskColor(r rules.Risk, viewOnly bool) lipgloss.Color {
	if viewOnly {
		return cView
	}
	switch r {
	case rules.Safe:
		return cSafe
	case rules.Moderate:
		return cModer
	}
	return cCaution
}

// ---------------------------------------------------------------- animation

const fps = 24

type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(time.Second/fps, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func easeOutCubic(t float64) float64 {
	if t >= 1 {
		return 1
	}
	if t <= 0 {
		return 0
	}
	return 1 - math.Pow(1-t, 3)
}

func easeOutBack(t float64) float64 {
	if t >= 1 {
		return 1
	}
	const c1, c3 = 1.70158, 2.70158
	return 1 + c3*math.Pow(t-1, 3) + c1*math.Pow(t-1, 2)
}

// tween smoothly approaches a target value (used for counters).
type tween struct{ v, target float64 }

func (t *tween) set(v float64)  { t.target = v }
func (t *tween) snap()          { t.v = t.target }
func (t *tween) value() float64 { return t.v }
func (t *tween) step(anim bool) {
	if !anim {
		t.v = t.target
		return
	}
	d := t.target - t.v
	if math.Abs(d) < 0.5 || math.Abs(d) < math.Abs(t.target)*0.002 {
		t.v = t.target
		return
	}
	t.v += d * 0.18
}

var spinFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func spinner(frame int, anim bool) string {
	if !anim {
		return "•"
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(gradientAt(float64(frame) / 40).Hex())).Render(spinFrames[frame%len(spinFrames)])
}

// shimmer colours each rune along the moving palette gradient.
func shimmer(s string, phase, spread float64, bold bool) string {
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if r == ' ' {
			b.WriteRune(r)
			continue
		}
		c := gradientAt(phase + float64(i)*spread)
		st := lipgloss.NewStyle().Foreground(lipgloss.Color(c.Hex()))
		if bold {
			st = st.Bold(true)
		}
		b.WriteString(st.Render(string(r)))
	}
	return b.String()
}

// sweepText renders s dim with a bright band moving across it.
func sweepText(s string, frame int, anim bool) string {
	if !anim {
		return sDim.Render(s)
	}
	runes := []rune(s)
	n := len(runes)
	if n == 0 {
		return ""
	}
	period := n + 16
	pos := frame % period
	var b strings.Builder
	for i, r := range runes {
		d := math.Abs(float64(i - pos + 8))
		if d < 5 {
			c := gradientAt(float64(frame)/60 + float64(i)/float64(n))
			b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(c.Hex())).Bold(true).Render(string(r)))
		} else {
			b.WriteString(sDim.Render(string(r)))
		}
	}
	return b.String()
}

// pulse returns a colour that breathes between two palette entries.
func pulse(frame int, anim bool) lipgloss.Color {
	if !anim {
		return cAccent
	}
	t := (math.Sin(float64(frame)/5) + 1) / 2
	return lipgloss.Color(palette[1].BlendLuv(palette[3], t).Hex())
}

// comet draws a track with a glowing head bouncing back and forth.
func comet(width, frame int, anim bool) string {
	if width < 4 {
		return ""
	}
	if !anim {
		return sFaint.Render(strings.Repeat("─", width))
	}
	period := (width - 1) * 2
	p := frame % period
	head := p
	dir := 1
	if p >= width {
		head = period - p
		dir = -1
	}
	var b strings.Builder
	for i := 0; i < width; i++ {
		dist := (head - i) * dir
		switch {
		case i == head:
			b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(gradientAt(float64(frame) / 50).Hex())).Bold(true).Render("●"))
		case dist > 0 && dist < 10:
			c := gradientAt(float64(frame)/50 + float64(dist)/20)
			fade := 1 - float64(dist)/10
			bg, _ := colorful.Hex("#2A2A40")
			c = bg.BlendLuv(c, fade).Clamped()
			b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(c.Hex())).Render("━"))
		default:
			b.WriteString(sFaint.Render("─"))
		}
	}
	return b.String()
}

var barParts = []string{"", "▏", "▎", "▍", "▌", "▋", "▊", "▉"}

// bar renders a smooth horizontal bar of frac × width cells.
func bar(frac float64, width int, color lipgloss.Color) string {
	if width <= 0 {
		return ""
	}
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	eighths := int(math.Round(frac * float64(width) * 8))
	if frac > 0 && eighths == 0 {
		eighths = 1
	}
	full := eighths / 8
	rem := eighths % 8
	s := strings.Repeat("█", full) + barParts[rem]
	used := full
	if rem > 0 {
		used++
	}
	return lipgloss.NewStyle().Foreground(color).Render(s) + strings.Repeat(" ", width-used)
}

// twinkle draws a row of sparkles that shimmer over time.
func twinkle(width, frame int, seed int) string {
	stars := []string{"✦", "✧", "⋆", "·", "˚"}
	var b strings.Builder
	for i := 0; i < width; i++ {
		h := (i*7919 + seed*104729) % 97
		if h > 9 {
			b.WriteByte(' ')
			continue
		}
		phase := (frame + h*3) % 24
		if phase > 14 {
			b.WriteByte(' ')
			continue
		}
		c := gradientAt(float64(i)/float64(width) + float64(frame)/80)
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(c.Hex())).Render(stars[(h+frame/6)%len(stars)]))
	}
	return b.String()
}

// ---------------------------------------------------------------- logo

var logoLines = []string{
	"▄▀▀ █▄ ▄█ ▄▀▄ █▀▄ ▀█▀ ▀█▀ █▀▄ ▄▀▄ ▄▀▀ █ █",
	"▀▀▄ █ ▀ █ █▀█ █▀▄  █   █  █▀▄ █▀█ ▀▀▄ █▀█",
	"▀▀  ▀   ▀ ▀ ▀ ▀ ▀  ▀   ▀  ▀ ▀ ▀ ▀ ▀▀  ▀ ▀",
}

// logo renders the animated wordmark. reveal (0..1) wipes it in.
func logo(frame int, reveal float64, anim bool) string {
	w := len([]rune(logoLines[0]))
	cut := int(math.Ceil(reveal * float64(w)))
	var out []string
	for li, line := range logoLines {
		runes := []rune(line)
		if cut < len(runes) {
			runes = runes[:cut]
		}
		phase := 0.0
		if anim {
			phase = float64(frame)/90 + float64(li)*0.04
		}
		out = append(out, shimmer(string(runes), phase, 0.018, true))
	}
	return strings.Join(out, "\n")
}

func brand(frame int, anim bool) string {
	phase := 0.0
	if anim {
		phase = float64(frame) / 90
	}
	return shimmer("SmartTrash", phase, 0.05, true)
}
