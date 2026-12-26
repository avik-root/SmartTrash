// Package app wires configuration, platform detection, the safety guard,
// the rule catalog and the scanner together. The CLI and the TUI share it.
package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/avik-root/SmartTrash/internal/config"
	"github.com/avik-root/SmartTrash/internal/gitinfo"
	"github.com/avik-root/SmartTrash/internal/platform"
	"github.com/avik-root/SmartTrash/internal/rules"
	"github.com/avik-root/SmartTrash/internal/safety"
	"github.com/avik-root/SmartTrash/internal/scanner"
)

// Version is set at build time with -ldflags "-X …/internal/app.Version=…".
var Version = "1.0.0-dev"

// Author and Repo credit the developer in every interface.
const (
	Author = "itsavik"
	Site   = "https://itsavik.com"
	Repo   = "https://github.com/avik-root/SmartTrash"
)

// Env is the shared runtime environment.
type Env struct {
	Info     platform.Info
	Cfg      *config.Config
	CfgPath  string
	StateDir string
	CfgDir   string
}

// ErrConsent means a whole-system scan was requested without consent.
var ErrConsent = errors.New("whole-system scanning needs your permission: run `smarttrash setup` (or choose Deep scan in the app) and type 'scan system'")

// Load detects the platform and reads the config. A missing config is not
// an error: Cfg is nil and the caller decides whether to run setup.
func Load() (*Env, error) {
	e := &Env{Info: platform.Detect()}
	var err error
	if e.CfgPath, err = config.Path(); err != nil {
		return nil, err
	}
	e.CfgDir = filepath.Dir(e.CfgPath)
	if e.StateDir, err = config.StateDir(); err != nil {
		return nil, err
	}
	cfg, err := config.Load(e.CfgPath, e.Info)
	switch {
	case errors.Is(err, config.ErrNotFound):
	case err != nil:
		return e, err
	default:
		e.Cfg = cfg
	}
	return e, nil
}

// Config returns the loaded config or defaults.
func (e *Env) Config() *config.Config {
	if e.Cfg != nil {
		return e.Cfg
	}
	return config.Default(e.Info)
}

// Save persists cfg and makes it current.
func (e *Env) Save(cfg *config.Config) error {
	if err := config.Save(e.CfgPath, cfg); err != nil {
		return err
	}
	e.Cfg = cfg
	return nil
}

// ExcludedMounts lists mount points the scanner must not enter.
func (e *Env) ExcludedMounts() []string {
	cfg := e.Config()
	var out []string
	for _, v := range e.Info.Volumes {
		switch v.Kind {
		case platform.KindPseudo:
			out = append(out, v.Mount)
		case platform.KindNetwork:
			if !cfg.Scope.IncludeNetwork {
				out = append(out, v.Mount)
			}
		case platform.KindRemovable:
			if !cfg.Scope.IncludeRemovable {
				out = append(out, v.Mount)
			}
		}
	}
	return out
}

// Guard builds the safety guard for this environment.
func (e *Env) Guard() *safety.Guard {
	cfg := e.Config()
	return safety.New(e.Info, safety.Options{
		UserProtected:  cfg.Protect.Paths,
		StateDirs:      []string{e.StateDir, e.CfgDir},
		ExcludedMounts: e.ExcludedMounts(),
		Excludes:       cfg.Scope.Exclude,
		IncludeCloud:   cfg.Scope.IncludeCloudSynced,
	})
}

// Request describes a scan.
type Request struct {
	Scope        string   // project | roots | home | system
	Paths        []string // for project scope (default: cwd)
	Deep         bool
	GlobalCaches bool
	Categories   []string // override enabled categories
	Only         []string // only these rule ids
	MinSize      int64    // -1 = from config
}

// ScopeLabel is a human description of a request.
func (e *Env) ScopeLabel(r Request) string {
	label := map[string]string{"project": "Folder", "roots": "Workspace", "home": "Home", "system": "Entire system"}[r.Scope]
	if r.Deep {
		label = "Deep scan · " + label
	}
	roots, err := e.Roots(r)
	if err == nil && len(roots) > 0 && r.Scope != "system" {
		var pretty []string
		for _, p := range roots {
			pretty = append(pretty, e.Info.Pretty(p))
		}
		label += " (" + strings.Join(pretty, ", ") + ")"
	}
	return label
}

// Roots resolves the folders to walk for a request.
func (e *Env) Roots(r Request) ([]string, error) {
	cfg := e.Config()
	switch r.Scope {
	case "project", "":
		if len(r.Paths) > 0 {
			return e.consentForWide(absAll(r.Paths))
		}
		wd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		return e.consentForWide([]string{wd})
	case "roots":
		if len(r.Paths) > 0 {
			return e.consentForWide(absAll(r.Paths))
		}
		var out []string
		for _, p := range cfg.Scope.Roots {
			if x := e.Info.Expand(p); x != "" {
				out = append(out, x)
			}
		}
		if len(out) == 0 {
			return nil, errors.New("no workspace folders configured: run `smarttrash setup` to pick them")
		}
		return e.consentForWide(out)
	case "home":
		return []string{e.Info.Home}, nil
	case "system":
		if !cfg.Permissions.SystemScan {
			return nil, ErrConsent
		}
		return e.systemRoots(), nil
	}
	return nil, fmt.Errorf("unknown scope %q", r.Scope)
}

// IsWideRoot reports whether scanning p amounts to scanning the whole
// system or a whole drive: a filesystem or drive root, a volume mount point,
// or a folder that contains the home folder (/Users, /home, C:\Users).
func (e *Env) IsWideRoot(p string) bool {
	p = filepath.Clean(p)
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	same := func(a, b string) bool {
		if e.Info.OS == "windows" || e.Info.OS == "darwin" {
			return strings.EqualFold(a, b)
		}
		return a == b
	}
	if filepath.Dir(p) == p {
		return true
	}
	for _, v := range e.Info.Volumes {
		if v.Kind != platform.KindPseudo && same(filepath.Clean(v.Mount), p) {
			return true
		}
	}
	if home := filepath.Clean(e.Info.Home); home != "" && home != "." {
		for h := filepath.Dir(home); ; h = filepath.Dir(h) {
			if same(h, p) {
				return true
			}
			if filepath.Dir(h) == h {
				break
			}
		}
	}
	return false
}

// consentForWide refuses folders that cover the whole system or a whole
// drive unless whole-system scanning was granted: picking "/" as a project
// folder must not be a way around the deep-scan consent.
func (e *Env) consentForWide(roots []string) ([]string, error) {
	if e.Config().Permissions.SystemScan {
		return roots, nil
	}
	for _, p := range roots {
		if e.IsWideRoot(p) {
			return nil, fmt.Errorf("%s covers the whole system or a whole drive: %w", e.Info.Pretty(p), ErrConsent)
		}
	}
	return roots, nil
}

func (e *Env) systemRoots() []string {
	cfg := e.Config()
	var out []string
	switch e.Info.OS {
	case "darwin":
		// The sealed system volume holds nothing of yours; user data lives
		// under /Users (firmlinked from the data volume).
		out = append(out, "/Users")
		if cfg.Scope.IncludeRemovable {
			for _, v := range e.Info.Volumes {
				if v.Kind == platform.KindRemovable {
					out = append(out, v.Mount)
				}
			}
		}
	case "windows":
		for _, v := range e.Info.Volumes {
			if v.Kind == platform.KindInternal || (v.Kind == platform.KindRemovable && cfg.Scope.IncludeRemovable) {
				out = append(out, v.Mount)
			}
		}
	default:
		out = append(out, "/")
	}
	return out
}

// Options builds scanner options for a request.
func (e *Env) Options(r Request) (scanner.Options, error) {
	cfg := e.Config()
	if r.Scope == "" {
		r.Scope = cfg.General.DefaultScope
	}
	roots, err := e.Roots(r)
	if err != nil {
		return scanner.Options{}, err
	}
	custom, err := rules.BuildCustom(cfg.Rules.Custom)
	if err != nil {
		return scanner.Options{}, err
	}
	cats := cfg.Categories.Enabled
	if len(r.Categories) > 0 {
		cats = r.Categories
	}
	if r.Deep {
		cats = appendUnique(cats, "system", "browser", "large")
	}
	sel := rules.Select(e.Info, rules.Selection{Categories: cats, Disabled: cfg.Rules.Disabled, Only: r.Only, Deep: r.Deep, Custom: custom})
	minSize := r.MinSize
	if minSize < 0 {
		minSize = config.MustSize(cfg.General.MinSize, 1<<20)
	}
	var git *gitinfo.Checker
	git = gitinfo.New(e.Info.GitPath)
	return scanner.Options{
		Roots:         roots,
		Deep:          r.Deep,
		IncludeGlobal: r.GlobalCaches || r.Deep || r.Scope == "home" || r.Scope == "system",
		Info:          e.Info,
		Guard:         e.Guard(),
		Rules:         sel,
		Git:           git,
		Workers:       cfg.General.Workers,
		MinSize:       minSize,
		StaleDays:     cfg.General.StaleDays,
		LargeDirSize:  config.MustSize(cfg.Scope.LargeFolderSize, 500<<20),
		LargeFileSize: config.MustSize(cfg.Scope.LargeFileSize, 1<<30),
	}, nil
}

func absAll(paths []string) []string {
	var out []string
	for _, p := range paths {
		if a, err := filepath.Abs(p); err == nil {
			out = append(out, a)
		}
	}
	return out
}

func appendUnique(list []string, add ...string) []string {
	have := map[string]bool{}
	for _, x := range list {
		have[x] = true
	}
	out := append([]string{}, list...)
	for _, a := range add {
		if !have[a] {
			out = append(out, a)
		}
	}
	return out
}

// DiscoverRoots suggests workspace folders: well-known names plus any home
// folder that contains at least two git repositories.
func DiscoverRoots(info platform.Info) []string {
	names := []string{"code", "Code", "dev", "Dev", "src", "projects", "Projects", "workspace", "Workspace",
		"Developer", "repos", "Repos", "git", "GitHub", "github", "work", "Work", "go/src", "IdeaProjects",
		"AndroidStudioProjects", "source/repos", "Documents/GitHub", "Documents/Projects", "Sites"}
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		k := p
		if info.CaseInsensitive() {
			k = strings.ToLower(p)
		}
		if !seen[k] {
			seen[k] = true
			out = append(out, p)
		}
	}
	for _, n := range names {
		p := filepath.Join(info.Home, filepath.FromSlash(n))
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			add(p)
		}
	}
	entries, _ := os.ReadDir(info.Home)
	skip := map[string]bool{"Library": true, "Applications": true, "Pictures": true, "Music": true, "Movies": true,
		"Videos": true, "Public": true, "AppData": true, "snap": true, "OneDrive": true, "Dropbox": true}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || skip[e.Name()] {
			continue
		}
		dir := filepath.Join(info.Home, e.Name())
		if countRepos(dir, 2, 0, new(int)) >= 2 {
			add(dir)
		}
	}
	sort.Strings(out)
	return out
}

func countRepos(dir string, maxDepth, depth int, budget *int) int {
	if depth > maxDepth || *budget > 400 {
		return 0
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		*budget++
		if !e.IsDir() || e.Type()&os.ModeSymlink != 0 {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, e.Name(), ".git")); err == nil {
			n++
			continue
		}
		if !strings.HasPrefix(e.Name(), ".") && e.Name() != "node_modules" {
			n += countRepos(filepath.Join(dir, e.Name()), maxDepth, depth+1, budget)
		}
	}
	return n
}
