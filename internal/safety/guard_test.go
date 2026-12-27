package safety

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/avik-root/SmartTrash/internal/platform"
	"github.com/avik-root/SmartTrash/internal/testutil"
)

func hostInfo(home string) platform.Info {
	return platform.Info{
		OS: runtime.GOOS, OSName: runtime.GOOS, Home: home, Username: "tester", Mode: platform.ModeFull,
		Dirs:    map[string]string{},
		Volumes: []platform.Volume{{Mount: "/", FSType: "test", Kind: platform.KindInternal}},
	}
}

type tcase struct {
	path  string
	allow bool
}

func run(t *testing.T, g *Guard, cases []tcase) {
	t.Helper()
	for _, c := range cases {
		v := g.CheckDeletable(c.path)
		if v.Allowed != c.allow {
			t.Errorf("CheckDeletable(%q) allowed=%v, want %v (reason: %s)", c.path, v.Allowed, c.allow, v.Reason)
		}
	}
}

func TestDarwinTable(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS table is exercised on macOS")
	}
	h := "/Users/tester"
	g := New(hostInfo(h), Options{})
	run(t, g, []tcase{
		{"/", false},
		{"/System", false},
		{"/System/Library/Caches/com.apple.x", false},
		{"/System/Volumes/Data/Users/tester", false},
		{"/usr", false},
		{"/usr/local/lib/node_modules", false},
		{"/bin", false},
		{"/Library/Caches/foo", false},
		{"/Applications/Xcode.app", false},
		{"/private/var/db", false},
		{"/Users", false},
		{h, false},
		{h + "/Desktop", false},
		{h + "/Documents", false},
		{h + "/Library", false},
		{h + "/Library/Preferences/com.example.plist", false},
		{h + "/Library/Containers/com.x", false},
		{h + "/Library/Mobile Documents/x", false},
		{h + "/.ssh", false},
		{h + "/.ssh/id_ed25519", false},
		{h + "/.aws/credentials", false},
		{h + "/.npm", false}, // hidden folders under home are never deleted whole
		{h + "/.cargo/registry", false},
		{h + "/.Trash/x", false},
		{h + "/code/app/.git", false},
		{h + "/code/app/.git/objects/pack", false},
		{"/srvx/a", false}, // too shallow
		{"/Volumes/USB", false},
		// legitimate junk deep inside the user's projects
		{h + "/code/app/node_modules", true},
		{h + "/Desktop/proj/target", true},
		{h + "/Documents/work/api/.venv", true},
		{h + "/Desktop/proj/web/.next", true},
	})
}

func TestLinuxTable(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux table is exercised on Linux")
	}
	h := "/home/tester"
	g := New(hostInfo(h), Options{})
	run(t, g, []tcase{
		{"/", false}, {"/usr", false}, {"/usr/lib/node_modules", false}, {"/etc", false},
		{"/var/lib/docker", false}, {"/boot", false}, {"/proc/1", false}, {"/home", false},
		{h, false}, {h + "/.ssh/id_rsa", false}, {h + "/.local/share/Trash/files/x", false},
		{h + "/.config", false}, {h + "/Videos", false}, {h + "/Templates", false},
		{h + "/code/app/node_modules", true}, {h + "/src/proj/target", true},
	})
}

func TestAllowlistOnlyOpensWhatIsNamed(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("uses macOS paths")
	}
	h := "/Users/tester"
	g := New(hostInfo(h), Options{})
	g.AllowExact(h+"/Library/Caches/pip", "pip cache")
	g.AllowChildren(h+"/Library/Developer/Xcode/DerivedData", "derived data")
	g.reindex()
	run(t, g, []tcase{
		{h + "/Library/Caches/pip", true},
		{h + "/Library/Caches/pip-other", false},
		{h + "/Library/Caches", false},
		{h + "/Library/Developer/Xcode/DerivedData/App-abc", true},
		{h + "/Library/Developer/Xcode/DerivedData", false},
		{h + "/Library/Developer/Xcode/Archives", false},
	})
}

func TestUserProtectionAndExcludes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses unix paths")
	}
	h := "/Users/tester"
	if runtime.GOOS == "linux" {
		h = "/home/tester"
	}
	g := New(hostInfo(h), Options{UserProtected: []string{"~/clients"}, Excludes: []string{"~/code/keep", "**/vendor-bundle/**"}})
	run(t, g, []tcase{
		{h + "/clients/acme/node_modules", false},
		{h + "/clients", false},
		{h + "/code/keep/node_modules", false},
		{h + "/code/x/vendor-bundle/y/node_modules", false},
		{h + "/code/other/node_modules", true},
	})
}

func TestReadOnlyModeRefusesEverything(t *testing.T) {
	h, _ := os.UserHomeDir()
	info := hostInfo(h)
	info.Mode = platform.ModeReadOnly
	g := New(info, Options{})
	if v := g.CheckDeletable(filepath.Join(h, "code", "app", "node_modules")); v.Allowed {
		t.Fatal("read-only mode must refuse every deletion")
	}
}

func TestMalformedAndTraversalPaths(t *testing.T) {
	h, _ := os.UserHomeDir()
	g := New(hostInfo(h), Options{})
	for _, p := range []string{
		"", "   ", "a\x00b",
		filepath.Join(h, "code", "app", "..", "..", ".."),
		filepath.Join(h, "code", "..", "..", "..", "..", "etc"),
		strings.Repeat("../", 40),
		filepath.Join(h, strings.Repeat("../", 10)),
	} {
		if v := g.CheckDeletable(p); v.Allowed {
			t.Errorf("CheckDeletable(%q) was allowed: %+v", p, v)
		}
	}
}

func TestSymlinkedParentResolvesToTarget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	h, _ := os.UserHomeDir()
	dir := testutil.Workdir(t)
	if !strings.HasPrefix(dir, h) {
		t.Skip("work dir is outside home")
	}
	link := filepath.Join(dir, "sneaky")
	target := "/usr"
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	g := New(hostInfo(h), Options{})
	// "sneaky/lib" really is /usr/lib: it must be refused.
	if v := g.CheckDeletable(filepath.Join(link, "lib")); v.Allowed {
		t.Fatalf("path through a symlink into /usr was allowed: %+v", v)
	}
	// A real junk folder next to it is fine.
	testutil.Tree(t, dir, "proj/package.json", "proj/node_modules/")
	if v := g.CheckDeletable(filepath.Join(dir, "proj", "node_modules")); !v.Allowed {
		t.Fatalf("project node_modules refused: %s", v.Reason)
	}
}

func TestStateDirsAreForbidden(t *testing.T) {
	h, _ := os.UserHomeDir()
	state := filepath.Join(h, "code", "x", "smarttrash-state")
	g := New(hostInfo(h), Options{StateDirs: []string{state}})
	if v := g.CheckDeletable(filepath.Join(state, "history")); v.Allowed {
		t.Fatal("SmartTrash's own state must never be deletable")
	}
}

// FuzzCheckDeletable checks invariants for arbitrary input: an allowed path
// is never the root, the home folder or an ancestor of it, and is never
// shallower than the minimum depth.
func FuzzCheckDeletable(f *testing.F) {
	h, _ := os.UserHomeDir()
	for _, s := range []string{"/", h, h + "/code/app/node_modules", h + "/../..", "~/.ssh", "/usr/../usr/lib", h + "/a/b/../../.."} {
		f.Add(s)
	}
	g := New(hostInfo(h), Options{})
	f.Fuzz(func(t *testing.T, p string) {
		v := g.CheckDeletable(p)
		if !v.Allowed {
			return
		}
		c := v.Canonical
		if c == "" {
			t.Fatalf("allowed without canonical path: %q", p)
		}
		if filepath.Dir(c) == c {
			t.Fatalf("root allowed: %q", p)
		}
		if strings.HasPrefix(h+string(filepath.Separator), strings.TrimSuffix(c, string(filepath.Separator))+string(filepath.Separator)) {
			t.Fatalf("home or its ancestor allowed: %q -> %q", p, c)
		}
		if depth(c) < MinDepth {
			t.Fatalf("too shallow path allowed: %q -> %q", p, c)
		}
	})
}
