// Package util has small formatting helpers shared by the CLI and TUI.
package util

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"
)

// Bytes formats a size with binary units (GB = 1024³), one decimal.
func Bytes(n int64) string {
	if n < 0 {
		n = 0
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	units := []string{"KB", "MB", "GB", "TB", "PB"}
	v := float64(n)
	i := -1
	for v >= unit && i < len(units)-1 {
		v /= unit
		i++
	}
	if v >= 100 {
		return fmt.Sprintf("%.0f %s", v, units[i])
	}
	return fmt.Sprintf("%.1f %s", v, units[i])
}

// Count formats an integer with thousands separators.
func Count(n int64) string {
	s := fmt.Sprintf("%d", n)
	if n < 0 {
		return s
	}
	var b strings.Builder
	pre := len(s) % 3
	if pre > 0 {
		b.WriteString(s[:pre])
	}
	for i := pre; i < len(s); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// Ago formats a time relative to now ("3d ago").
func Ago(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 365*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
	return fmt.Sprintf("%.1fy ago", d.Hours()/24/365)
}

// Days returns whole days since t.
func Days(t time.Time) int {
	if t.IsZero() {
		return math.MaxInt32
	}
	return int(time.Since(t).Hours() / 24)
}

// Width returns the display width of s.
func Width(s string) int { return runewidth.StringWidth(s) }

// Truncate cuts s to w display cells, adding an ellipsis.
func Truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if runewidth.StringWidth(s) <= w {
		return s
	}
	return runewidth.Truncate(s, w, "…")
}

// TruncatePath shortens a path from the middle, keeping its tail.
func TruncatePath(p string, w int) string {
	if w <= 0 {
		return ""
	}
	if runewidth.StringWidth(p) <= w {
		return p
	}
	if w < 8 {
		return Truncate(p, w)
	}
	sep := string(filepath.Separator)
	parts := strings.Split(p, sep)
	tail := parts[len(parts)-1]
	for i := len(parts) - 2; i >= 0; i-- {
		cand := parts[i] + sep + tail
		if runewidth.StringWidth("…"+sep+cand) > w {
			break
		}
		tail = cand
	}
	out := "…" + sep + tail
	if runewidth.StringWidth(out) > w {
		return "…" + runewidth.TruncateLeft(tail, runewidth.StringWidth(tail)-(w-1), "")
	}
	return out
}

// PadRight pads s with spaces to w display cells (truncating if needed).
func PadRight(s string, w int) string {
	s = Truncate(s, w)
	if d := w - runewidth.StringWidth(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

// PadLeft right-aligns s in w display cells.
func PadLeft(s string, w int) string {
	s = Truncate(s, w)
	if d := w - runewidth.StringWidth(s); d > 0 {
		return strings.Repeat(" ", d) + s
	}
	return s
}
