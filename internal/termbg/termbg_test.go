package termbg

import (
	"strings"
	"testing"
)

func TestParseOSC11(t *testing.T) {
	cases := []struct {
		in       string
		dark, ok bool
	}{
		{"\x1b]11;rgb:1e1e/1e1e/2e2e\x1b\\", true, true},
		{"\x1b]11;rgb:ffff/ffff/ffff\x07", false, true},
		{"\x1b]11;rgb:fb/f1/c7\x1b\\\x1b[12;1R", false, true},
		{"\x1b]11;rgba:0000/0000/0000/ffff\x07", true, true},
		{"\x1b[12;1R", false, false}, // terminal without OSC 11 support
		{"\x1b]11;garbage\x07", false, false},
		{"", false, false},
	}
	for _, c := range cases {
		dark, ok := parseOSC11([]byte(c.in))
		if dark != c.dark || ok != c.ok {
			t.Errorf("parseOSC11(%q) = %v,%v want %v,%v", c.in, dark, ok, c.dark, c.ok)
		}
	}
}

func TestCursorReportAndCOLORFGBG(t *testing.T) {
	if !cursorReport([]byte("\x1b]11;rgb:0/0/0\x1b\\\x1b[24;80R")) || cursorReport([]byte("\x1b]11;rgb:0/0/0\x1b\\")) {
		t.Error("cursorReport detection wrong")
	}
	for in, want := range map[string]bool{"15;0": true, "0;15": false, "default;default;0": true, "0;7": false} {
		if dark, ok := colorFGBG(in); !ok || dark != want {
			t.Errorf("colorFGBG(%q) = %v,%v want %v", in, dark, ok, want)
		}
	}
	if _, ok := colorFGBG("nonsense"); ok {
		t.Error("bad COLORFGBG accepted")
	}
}

func TestLaunchesUI(t *testing.T) {
	for args, want := range map[string]bool{
		"": true, "setup": true, "clean": true, "--no-anim": true, "clean --scope home": true,
		"clean --dry-run": false, "scan": false, "version": false, "--version": false, "doctor": false, "help": false, "scan --json": false,
	} {
		var a []string
		if args != "" {
			a = strings.Fields(args)
		}
		if got := launchesUI(a); got != want {
			t.Errorf("launchesUI(%q) = %v, want %v", args, got, want)
		}
	}
}
