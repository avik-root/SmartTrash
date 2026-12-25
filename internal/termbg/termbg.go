// Package termbg decides whether the terminal background is dark before
// Bubble Tea starts.
//
// Bubble Tea v1 asks the terminal for its background colour in a package
// init function (tea_init.go) and waits up to five seconds for an answer.
// On terminals that never answer, every run of the program starts with a
// blank, frozen-looking screen. This package's init runs first (Go
// initializes ready packages in import-path order, and this path sorts
// before github.com/charmbracelet/...) and tells lipgloss the answer, so
// that query never happens. It only talks to the terminal when the
// interactive UI is about to start, and then waits at most queryTimeout.
package termbg

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// queryTimeout bounds how long we wait for the terminal to report its
// background colour. Terminals that support the query answer in a few
// milliseconds; terminals that do not support it still answer the cursor
// position request we send right after it, which ends the wait at once.
const queryTimeout = 600 * time.Millisecond

func init() {
	if launchesUI(os.Args[1:]) {
		lipgloss.SetHasDarkBackground(detectDark())
		return
	}
	// Plain commands never render adaptive colours on a terminal they need
	// to ask about; skip the query entirely.
	lipgloss.SetHasDarkBackground(true)
}

// launchesUI reports whether these arguments start the interactive UI:
// no command, "setup", or "clean" (without --dry-run).
func launchesUI(args []string) bool {
	cmd := ""
	for _, a := range args {
		if a == "--dry-run" || a == "-h" || a == "--help" || a == "-v" || a == "--version" {
			return false
		}
		if cmd == "" && !strings.HasPrefix(a, "-") {
			cmd = a
		}
	}
	return cmd == "" || cmd == "setup" || cmd == "clean"
}

func detectDark() bool {
	if dark, ok := colorFGBG(os.Getenv("COLORFGBG")); ok {
		return dark
	}
	term := os.Getenv("TERM")
	if term == "" || term == "dumb" || strings.HasPrefix(term, "screen") || strings.HasPrefix(term, "tmux") {
		return true
	}
	if dark, ok := queryBackground(queryTimeout); ok {
		return dark
	}
	return true
}

// colorFGBG reads the "fg;bg" convention some terminals export.
func colorFGBG(v string) (dark, ok bool) {
	if v == "" {
		return false, false
	}
	parts := strings.Split(v, ";")
	bg, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return false, false
	}
	return bg < 7 || bg == 8, true
}

// parseOSC11 extracts the background colour from an OSC 11 reply such as
// "\x1b]11;rgb:1e1e/1e1e/2e2e\x1b\\" and reports whether it is dark.
func parseOSC11(b []byte) (dark, ok bool) {
	s := string(b)
	i := strings.Index(s, "]11;")
	if i < 0 {
		return false, false
	}
	s = s[i+4:]
	if j := strings.IndexAny(s, "\x07\x1b"); j >= 0 {
		s = s[:j]
	}
	s = strings.TrimPrefix(strings.TrimPrefix(s, "rgba:"), "rgb:")
	comps := strings.Split(s, "/")
	if len(comps) < 3 {
		return false, false
	}
	var rgb [3]float64
	for k := 0; k < 3; k++ {
		c := comps[k]
		if c == "" || len(c) > 4 {
			return false, false
		}
		n, err := strconv.ParseUint(c, 16, 32)
		if err != nil {
			return false, false
		}
		rgb[k] = float64(n) / float64(uint64(1)<<(4*len(c))-1)
	}
	hi, lo := rgb[0], rgb[0]
	for _, v := range rgb[1:] {
		hi, lo = max(hi, v), min(lo, v)
	}
	return (hi+lo)/2 < 0.5, true
}

// cursorReport reports whether b contains a cursor position reply
// (ESC [ row ; col R), which ends the query.
func cursorReport(b []byte) bool {
	s := string(b)
	for {
		i := strings.Index(s, "\x1b[")
		if i < 0 {
			return false
		}
		s = s[i+2:]
		j := 0
		for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == ';') {
			j++
		}
		if j > 0 && j < len(s) && s[j] == 'R' {
			return true
		}
	}
}
