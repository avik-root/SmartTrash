package cleaner

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/avik-root/SmartTrash/internal/platform"
	"github.com/avik-root/SmartTrash/internal/rules"
	"github.com/avik-root/SmartTrash/internal/safety"
	"github.com/avik-root/SmartTrash/internal/scanner"
	"github.com/avik-root/SmartTrash/internal/testutil"
)

func nodeRule(t *testing.T) *rules.Rule {
	for _, r := range rules.Builtin() {
		if r.ID == "node-modules" {
			return r
		}
	}
	t.Fatal("node-modules rule missing")
	return nil
}

// setup makes a project with node_modules and returns a permanent-mode
// cleaner plus a candidate for it, as the scanner would produce.
func setup(t *testing.T) (*Cleaner, *scanner.Candidate, string) {
	t.Helper()
	info := platform.Detect()
	if info.Mode != platform.ModeFull {
		t.Skip("platform not verified")
	}
	root := testutil.Workdir(t)
	if !strings.HasPrefix(root, info.Home) {
		t.Skip("fixtures are outside the home folder")
	}
	testutil.Tree(t, root, "app/package.json", "app/node_modules/left-pad/index.js", "app/node_modules/.bin/x")
	nm := filepath.Join(root, "app", "node_modules")
	fi, err := os.Lstat(nm)
	if err != nil {
		t.Fatal(err)
	}
	c := New(info, safety.New(info, safety.Options{}), ModePermanent, nil)
	cand := &scanner.Candidate{Path: nm, Rule: nodeRule(t), RuleID: "node-modules", IsDir: true, Stat: fi, Reclaim: 2}
	return c, cand, root
}

func one(t *testing.T, rs []Result) Result {
	t.Helper()
	if len(rs) != 1 {
		t.Fatalf("got %d results", len(rs))
	}
	return rs[0]
}

func TestPermanentRemovesApprovedItem(t *testing.T) {
	c, cand, root := setup(t)
	r := one(t, c.Clean(context.Background(), cand))
	if r.Status != Done {
		t.Fatalf("status %v: %s", r.Status, r.Reason)
	}
	if _, err := os.Lstat(cand.Path); !os.IsNotExist(err) {
		t.Fatal("node_modules still exists")
	}
	if _, err := os.Lstat(filepath.Join(root, "app", "package.json")); err != nil {
		t.Fatal("sibling file was touched")
	}
}

func TestSkipsWhenReplacedBySymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	c, cand, root := setup(t)
	victim := filepath.Join(root, "precious")
	testutil.Tree(t, root, "precious/data.txt")
	if err := os.RemoveAll(cand.Path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, cand.Path); err != nil {
		t.Fatal(err)
	}
	r := one(t, c.Clean(context.Background(), cand))
	if r.Status != Skipped || !strings.Contains(r.Reason, "link") {
		t.Fatalf("expected skip for symlink swap, got %v: %s", r.Status, r.Reason)
	}
	if _, err := os.Stat(filepath.Join(victim, "data.txt")); err != nil {
		t.Fatal("symlink target was damaged")
	}
}

func TestSkipsWhenReplacedByDifferentFolder(t *testing.T) {
	c, cand, _ := setup(t)
	if err := os.Rename(cand.Path, cand.Path+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(cand.Path, 0o755); err != nil {
		t.Fatal(err)
	}
	r := one(t, c.Clean(context.Background(), cand))
	if r.Status != Skipped || !strings.Contains(r.Reason, "replaced") {
		t.Fatalf("expected skip for replaced folder, got %v: %s", r.Status, r.Reason)
	}
}

func TestSkipsWhenMarkerGone(t *testing.T) {
	c, cand, root := setup(t)
	if err := os.Remove(filepath.Join(root, "app", "package.json")); err != nil {
		t.Fatal(err)
	}
	r := one(t, c.Clean(context.Background(), cand))
	if r.Status != Skipped {
		t.Fatalf("expected skip without marker, got %v", r.Status)
	}
}

func TestSkipsKeepMarkerAddedAfterScan(t *testing.T) {
	c, cand, _ := setup(t)
	testutil.Tree(t, cand.Path, scanner.KeepMarker)
	r := one(t, c.Clean(context.Background(), cand))
	if r.Status != Skipped || !strings.Contains(r.Reason, "keep") {
		t.Fatalf("expected skip for keep marker, got %v: %s", r.Status, r.Reason)
	}
}

func TestViewOnlyNeverDeleted(t *testing.T) {
	c, cand, _ := setup(t)
	cand.ViewOnly = true
	r := one(t, c.Clean(context.Background(), cand))
	if r.Status != Skipped {
		t.Fatal("view-only item was not skipped")
	}
	if _, err := os.Lstat(cand.Path); err != nil {
		t.Fatal("view-only item was removed")
	}
}

func TestNoRuleNoDeletion(t *testing.T) {
	c, cand, _ := setup(t)
	cand.Rule = nil
	if r := one(t, c.Clean(context.Background(), cand)); r.Status != Skipped {
		t.Fatal("item without a rule was not skipped")
	}
}

func TestRemoverDoesNotFollowLinksOrDeleteRepos(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	root := testutil.Workdir(t)
	testutil.Tree(t, root, "outside/keep.txt", "junk/a/b.txt", "junk/repo/.git/HEAD", "junk/c.txt")
	if err := os.Symlink(filepath.Join(root, "outside"), filepath.Join(root, "junk", "link")); err != nil {
		t.Fatal(err)
	}
	err := removeTree(context.Background(), filepath.Join(root, "junk"))
	if err == nil || !strings.Contains(err.Error(), "version-control") {
		t.Fatalf("expected refusal to delete .git, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "outside", "keep.txt")); err != nil {
		t.Fatal("link target was deleted")
	}
	if _, err := os.Stat(filepath.Join(root, "junk", "repo", ".git", "HEAD")); err != nil {
		t.Fatal(".git content was deleted")
	}
	if _, err := os.Lstat(filepath.Join(root, "junk", "link")); !os.IsNotExist(err) {
		t.Fatal("the link itself should have been removed")
	}
}

func TestRemoverHandlesReadOnlyTrees(t *testing.T) {
	root := testutil.Workdir(t)
	testutil.Tree(t, root, "mod/pkg@v1/a.go", "mod/pkg@v1/sub/b.go")
	for _, p := range []string{"mod/pkg@v1/sub/b.go", "mod/pkg@v1/a.go", "mod/pkg@v1/sub", "mod/pkg@v1"} {
		mode := os.FileMode(0o444)
		if !strings.HasSuffix(p, ".go") {
			mode = 0o555
		}
		if err := os.Chmod(filepath.Join(root, p), mode); err != nil {
			t.Fatal(err)
		}
	}
	if err := removeTree(context.Background(), filepath.Join(root, "mod")); err != nil {
		t.Fatalf("read-only tree not removed: %v", err)
	}
}
