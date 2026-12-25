package rules

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/avik-root/SmartTrash/internal/testutil"
)

func names(t *testing.T, dir string) Names {
	t.Helper()
	n := readNames(dir)
	if n == nil {
		t.Fatalf("cannot read %s", dir)
	}
	return n
}

func TestCatalogIsWellFormed(t *testing.T) {
	seen := map[string]bool{}
	cats := map[string]bool{}
	for _, c := range Categories {
		cats[c.ID] = true
	}
	for _, r := range Builtin() {
		if r.ID == "" || seen[r.ID] {
			t.Errorf("rule id %q missing or duplicated", r.ID)
		}
		seen[r.ID] = true
		if !cats[r.Category] {
			t.Errorf("%s: unknown category %q", r.ID, r.Category)
		}
		for _, n := range append(append([]string{}, r.Names...), r.Globs...) {
			if n == ".git" || n == ".ssh" || n == "*" {
				t.Errorf("%s: dangerous name %q", r.ID, n)
			}
		}
		if (r.Kind == KindDir || r.Kind == KindFile) && len(r.Names)+len(r.Globs) == 0 {
			t.Errorf("%s: no names", r.ID)
		}
		if (r.Kind == KindGlobal || r.Kind == KindGlobalChildren) && len(r.Paths) == 0 {
			t.Errorf("%s: global rule without paths", r.ID)
		}
		// generic folder names must be backed by evidence
		generic := map[string]bool{"build": true, "dist": true, "out": true, "bin": true, "obj": true, "target": true, "env": true, "venv": true, "vendor": true}
		for _, n := range r.Names {
			if generic[n] && r.Kind == KindDir && len(r.MarkersAny) == 0 && len(r.ContainsAny) == 0 {
				t.Errorf("%s: generic name %q without markers", r.ID, n)
			}
		}
	}
}

func TestMarkersAreRequired(t *testing.T) {
	root := testutil.Workdir(t)
	testutil.Tree(t, root,
		"a/package.json", "a/node_modules/x.js",
		"b/node_modules/x.js",
		"c/Cargo.toml", "c/target/CACHEDIR.TAG",
		"d/target/random.txt",
		"e/pyvenv-less/.venv/lib/x",
		"f/.venv/pyvenv.cfg",
	)
	m := NewMatcher(runtime.GOOS, Builtin())
	check := func(parent, name string, want bool) {
		t.Helper()
		p := filepath.Join(root, parent)
		_, _, ok := m.MatchDir(p, names(t, p), name)
		if ok != want {
			t.Errorf("MatchDir(%s/%s) = %v, want %v", parent, name, ok, want)
		}
	}
	check("a", "node_modules", true)
	check("b", "node_modules", false)
	check("c", "target", true)
	check("d", "target", false)
	check("e/pyvenv-less", ".venv", false)
	check("f", ".venv", true)
}

func TestFileRulesRespectAgeAndSize(t *testing.T) {
	root := testutil.Workdir(t)
	testutil.Tree(t, root, "p/package.json", "p/npm-debug.log", "p/.DS_Store")
	m := NewMatcher(runtime.GOOS, Builtin())
	p := filepath.Join(root, "p")
	fi, _ := os.Lstat(filepath.Join(p, "npm-debug.log"))
	if _, _, ok := m.MatchFile(p, names(t, p), "npm-debug.log", fi, time.Now()); !ok {
		t.Error("npm-debug.log next to package.json should match")
	}
}

func TestCustomRulesAreValidated(t *testing.T) {
	bad := []CustomSpec{
		{ID: "", Names: []string{"x"}},
		{ID: "p", Names: []string{"a/b"}},
		{ID: "w", Names: []string{"*"}},
		{ID: "g", Names: []string{".git"}},
		{ID: "g2", Globs: []string{".g*"}},
		{ID: "d", Names: []string{"Documents"}},
		{ID: "k", Kind: "symlink", Names: []string{"x"}},
		{ID: "n"},
	}
	for _, s := range bad {
		if _, err := BuildCustom([]CustomSpec{s}); err == nil {
			t.Errorf("custom rule %+v should be rejected", s)
		}
	}
	if _, err := BuildCustom([]CustomSpec{{ID: "a", Names: []string{"x"}}, {ID: "a", Names: []string{"y"}}}); err == nil {
		t.Error("duplicate ids should be rejected")
	}
	rs, err := BuildCustom([]CustomSpec{{ID: "elm", Names: []string{"elm-stuff"}, Risk: "safe"}})
	if err != nil {
		t.Fatal(err)
	}
	if rs[0].Risk != Caution {
		t.Errorf("custom rule without markers must be caution, got %v", rs[0].Risk)
	}
	if rs[0].ID != "custom:elm" {
		t.Errorf("custom id = %s", rs[0].ID)
	}
}
