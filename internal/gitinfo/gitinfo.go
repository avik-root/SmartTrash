// Package gitinfo answers one question: does a candidate contain files that
// git tracks? A tracked folder is never junk, whatever its name.
package gitinfo

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// Status of a path with respect to git.
type Status int

const (
	NotInRepo Status = iota // no enclosing git work tree
	Untracked               // inside a repo, no tracked files
	Tracked                 // inside a repo, contains tracked files
	Unknown                 // inside a repo, but git could not be consulted
)

func (s Status) String() string {
	switch s {
	case NotInRepo:
		return "not in a git repo"
	case Untracked:
		return "git-ignored / untracked"
	case Tracked:
		return "contains tracked files"
	}
	return "git status unknown"
}

// Checker caches repository roots and runs git with a timeout.
type Checker struct {
	git   string
	mu    sync.Mutex
	roots map[string]string // dir → repo root ("" = none)
}

// New returns a checker. gitPath may be empty (git not installed).
func New(gitPath string) *Checker {
	return &Checker{git: gitPath, roots: map[string]string{}}
}

// Root returns the work-tree root that contains dir, or "".
func (c *Checker) Root(dir string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var visited []string
	d := dir
	for {
		if r, ok := c.roots[d]; ok {
			for _, v := range visited {
				c.roots[v] = r
			}
			return r
		}
		visited = append(visited, d)
		if fi, err := os.Lstat(filepath.Join(d, ".git")); err == nil && (fi.IsDir() || fi.Mode().IsRegular()) {
			for _, v := range visited {
				c.roots[v] = d
			}
			return d
		}
		parent := filepath.Dir(d)
		if parent == d {
			for _, v := range visited {
				c.roots[v] = ""
			}
			return ""
		}
		d = parent
	}
}

// Check reports whether path contains tracked files.
func (c *Checker) Check(ctx context.Context, path string) Status {
	root := c.Root(filepath.Dir(path))
	if root == "" {
		return NotInRepo
	}
	if c.git == "" {
		return Unknown
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return Unknown
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.git, "-C", root, "ls-files", "-z", "--", rel)
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return Unknown
	}
	if err := cmd.Start(); err != nil {
		return Unknown
	}
	r := bufio.NewReader(out)
	_, readErr := r.ReadByte() // one byte is enough: any output means tracked
	if readErr == nil {
		cancel()
		_ = cmd.Wait()
		return Tracked
	}
	if err := cmd.Wait(); err != nil {
		return Unknown
	}
	return Untracked
}
