package scanner

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/avik-root/SmartTrash/internal/gitinfo"
	"github.com/avik-root/SmartTrash/internal/platform"
	"github.com/avik-root/SmartTrash/internal/rules"
	"github.com/avik-root/SmartTrash/internal/safety"
	"github.com/avik-root/SmartTrash/internal/testutil"
)

// Scan runs a project scan over root and returns candidates keyed by path
// relative to root.
func Scan(t *testing.T, root string) map[string]*Candidate {
	t.Helper()
	info := platform.Detect()
	if info.Mode != platform.ModeFull {
		t.Skip("platform not verified: " + info.ModeReason)
	}
	if !strings.HasPrefix(root, info.Home) {
		t.Skip("fixtures are outside the home folder")
	}
	cats := []string{}
	for _, c := range rules.Categories {
		cats = append(cats, c.ID)
	}
	opts := Options{
		Roots: []string{root}, Info: info,
		Guard: safety.New(info, safety.Options{}),
		Rules: rules.Select(info, rules.Selection{Categories: cats}),
		Git:   gitinfo.New(info.GitPath), StaleDays: 14,
	}
	ch := make(chan Event, 64)
	go Run(context.Background(), opts, ch)
	out := map[string]*Candidate{}
	for ev := range ch {
		if ev.Found != nil {
			rel, _ := filepath.Rel(root, ev.Found.Path)
			out[filepath.ToSlash(rel)] = ev.Found
		}
	}
	return out
}

func keys(m map[string]*Candidate) []string {
	var k []string
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}

func TestScanFindsMarkedJunkOnly(t *testing.T) {
	root := testutil.Workdir(t)
	testutil.Tree(t, root,
		"web/package.json", "web/node_modules/react/index.js", "web/.next/cache/x",
		"py/pyproject.toml", "py/.venv/pyvenv.cfg", "py/.venv/lib/x.py", "py/pkg/__pycache__/m.pyc",
		"rs/Cargo.toml", "rs/target/CACHEDIR.TAG", "rs/target/debug/app",
		// no markers: must not be offered
		"notes/build/report.pdf", "plain/node_modules/x.js", "docs/target/x",
		// a .env FILE (secrets) next to a python project: never a candidate
		"py/.env",
		// opt-out marker
		"kept/package.json", "kept/node_modules/.smarttrashkeep", "kept/node_modules/a.js",
		// repository inside a node_modules: refused as a whole
		"vcs/package.json", "vcs/node_modules/.git/HEAD", "vcs/node_modules/a.js",
	)
	if runtime.GOOS != "windows" {
		if err := os.Symlink("/", filepath.Join(root, "web", "dist")); err != nil {
			t.Fatal(err)
		}
		testutil.Tree(t, root, "link/package.json")
		if err := os.Symlink("/usr", filepath.Join(root, "link", "node_modules")); err != nil {
			t.Fatal(err)
		}
	}
	found := Scan(t, root)
	want := []string{"py/.venv", "py/pkg/__pycache__", "rs/target", "web/.next", "web/node_modules"}
	for _, w := range want {
		if found[w] == nil {
			t.Errorf("expected %s to be found; got %v", w, keys(found))
		}
	}
	for _, bad := range []string{"notes/build", "plain/node_modules", "docs/target", "py/.env", "kept/node_modules",
		"vcs/node_modules", "web/dist", "link/node_modules"} {
		if found[bad] != nil {
			t.Errorf("%s must not be offered", bad)
		}
	}
	if c := found["web/node_modules"]; c != nil {
		if c.Evidence.Marker == "" || !strings.HasSuffix(c.Evidence.Marker, "package.json") {
			t.Errorf("node_modules evidence = %+v", c.Evidence)
		}
		if c.Risk != rules.Moderate || c.Preselect() {
			t.Errorf("fresh node_modules should be moderate and not preselected (risk %v, preselect %v)", c.Risk, c.Preselect())
		}
	}
	if c := found["web/.next"]; c != nil && !c.Preselect() {
		t.Error("safe build output should be preselected")
	}
}

func TestViewOnlyOverlapIsRemoved(t *testing.T) {
	events := make(chan Event, 16)
	s := &scan{o: Options{LargeDirSize: 100, Info: platform.Info{OS: runtime.GOOS}}, events: events, ctx: context.Background()}
	heavy := &rules.Rule{ID: "heavy", ViewOnly: true, MinItemSize: 100}
	sep := string(filepath.Separator)
	s.cleanable = []*Candidate{{Path: sep + filepath.Join("h", ".npm", "_cacache"), Reclaim: 900}}
	s.pendingVO = []*Candidate{
		{Path: sep + filepath.Join("h", ".npm"), Reclaim: 950, IsDir: true, Rule: heavy, ViewOnly: true},   // residual 50: dropped
		{Path: sep + filepath.Join("h", ".cache"), Reclaim: 500, IsDir: true, Rule: heavy, ViewOnly: true}, // untouched
	}
	s.flushViewOnly()
	close(events)
	var got []*Candidate
	for ev := range events {
		got = append(got, ev.Found)
	}
	if len(got) != 1 || !strings.HasSuffix(got[0].Path, ".cache") || got[0].Reclaim != 500 {
		t.Fatalf("unexpected view-only output: %+v", got)
	}
	if s.viewOnly != 500 {
		t.Fatalf("view-only total = %d, want 500", s.viewOnly)
	}
}
