// Package rules holds the junk catalog and the matcher that applies it.
// Every deletable finding comes from a rule; SmartTrash never deletes a path
// that no rule matched.
package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Kind is how a rule finds its targets.
type Kind int

const (
	KindDir            Kind = iota // a directory found while walking
	KindFile                       // a file found while walking
	KindGlobal                     // exact, known paths (global caches)
	KindGlobalChildren             // every direct child of known paths
)

// Risk drives default selection and warnings.
type Risk int

const (
	Safe Risk = iota
	Moderate
	Caution
)

func (r Risk) String() string {
	switch r {
	case Safe:
		return "safe"
	case Moderate:
		return "moderate"
	}
	return "caution"
}

// ParseRisk converts a risk name.
func ParseRisk(s string) (Risk, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "safe", "":
		return Safe, nil
	case "moderate":
		return Moderate, nil
	case "caution":
		return Caution, nil
	}
	return Safe, fmt.Errorf("unknown risk %q (want safe, moderate or caution)", s)
}

// Rule describes one kind of junk.
type Rule struct {
	ID          string
	Name        string
	Category    string
	Kind        Kind
	Names       []string // exact basenames
	Globs       []string // basename glob patterns
	ParentNames []string // the match's parent folder must be named one of these
	MarkersAny  []string // at least one must exist next to the match (in its parent)
	MarkerLevel int      // 2 = look for markers in the grandparent
	ContainsAny []string // at least one must exist inside the match
	// RequiresVCSIgnored marks generic names: outside a git repository the
	// match cannot be confirmed as ignored and is raised to Caution.
	RequiresVCSIgnored bool
	Risk               Risk
	Regenerate         string
	Description        string
	Paths              map[string][]string // GOOS (or "unix", "all") → paths
	SkipChildren       []string            // for children rules: names (or globs) to ignore
	OnlyHidden         bool                // children rules: only dot-entries
	MinAge             time.Duration       // ignore items modified more recently
	MinFileSize        int64               // file rules: ignore smaller files
	MinItemSize        int64               // children rules: ignore smaller children
	OnlyUnder          []string            // file rules: only below these folders
	Aggregate          bool                // file rules: report all matches as one item
	Native             []string            // the owning tool's own clean command (shown as a tip)
	Deep               bool                // only active in deep scans
	ViewOnly           bool                // shown with its size, never deletable
	Advice             string              // for view-only items: what to do instead
	Custom             bool
}

// PathsFor returns the rule's paths for an OS.
func (r *Rule) PathsFor(goos string) []string {
	var out []string
	out = append(out, r.Paths["all"]...)
	if goos == "darwin" || goos == "linux" {
		out = append(out, r.Paths["unix"]...)
	}
	out = append(out, r.Paths[goos]...)
	return out
}

// Evidence explains why a rule matched.
type Evidence struct {
	Marker   string `json:"marker,omitempty"`   // full path of the marker file found
	Contains string `json:"contains,omitempty"` // full path of the inner file found
}

// Names is the set of entry names in a directory.
type Names map[string]struct{}

// Has reports whether name is present.
func (n Names) Has(name string) bool { _, ok := n[name]; return ok }

// Matcher applies a set of rules.
type Matcher struct {
	goos       string
	dirByName  map[string][]*Rule
	dirGlobs   []*Rule
	fileByName map[string][]*Rule
	fileGlobs  []*Rule
	global     []*Rule
	all        []*Rule
}

// NewMatcher indexes the given (already filtered) rules.
func NewMatcher(goos string, rs []*Rule) *Matcher {
	m := &Matcher{goos: goos, dirByName: map[string][]*Rule{}, fileByName: map[string][]*Rule{}}
	for _, r := range rs {
		m.all = append(m.all, r)
		switch r.Kind {
		case KindDir:
			for _, n := range r.Names {
				m.dirByName[n] = append(m.dirByName[n], r)
			}
			if len(r.Globs) > 0 {
				m.dirGlobs = append(m.dirGlobs, r)
			}
		case KindFile:
			for _, n := range r.Names {
				m.fileByName[n] = append(m.fileByName[n], r)
			}
			if len(r.Globs) > 0 {
				m.fileGlobs = append(m.fileGlobs, r)
			}
		case KindGlobal, KindGlobalChildren:
			if len(r.PathsFor(goos)) > 0 {
				m.global = append(m.global, r)
			}
		}
	}
	return m
}

// Global returns rules that probe known paths.
func (m *Matcher) Global() []*Rule { return m.global }

// All returns every rule in the matcher.
func (m *Matcher) All() []*Rule { return m.all }

// MatchDir finds the first rule that matches directory name inside parent.
// parentNames holds the names of all entries in parent.
func (m *Matcher) MatchDir(parent string, parentNames Names, name string) (*Rule, Evidence, bool) {
	full := filepath.Join(parent, name)
	try := func(r *Rule) (Evidence, bool) { return validate(r, parent, parentNames, full) }
	for _, r := range m.dirByName[name] {
		if ev, ok := try(r); ok {
			return r, ev, true
		}
	}
	for _, r := range m.dirGlobs {
		if globAny(r.Globs, name) {
			if ev, ok := try(r); ok {
				return r, ev, true
			}
		}
	}
	return nil, Evidence{}, false
}

// MatchFile finds the first rule that matches file name inside parent.
func (m *Matcher) MatchFile(parent string, parentNames Names, name string, fi os.FileInfo, now time.Time) (*Rule, Evidence, bool) {
	full := filepath.Join(parent, name)
	check := func(r *Rule) (Evidence, bool) {
		if r.MinFileSize > 0 && fi.Size() < r.MinFileSize {
			return Evidence{}, false
		}
		if r.MinAge > 0 && now.Sub(fi.ModTime()) < r.MinAge {
			return Evidence{}, false
		}
		if len(r.OnlyUnder) > 0 && !under(parent, r.OnlyUnder) {
			return Evidence{}, false
		}
		return validate(r, parent, parentNames, full)
	}
	for _, r := range m.fileByName[name] {
		if ev, ok := check(r); ok {
			return r, ev, true
		}
	}
	for _, r := range m.fileGlobs {
		if globAny(r.Globs, name) {
			if ev, ok := check(r); ok {
				return r, ev, true
			}
		}
	}
	return nil, Evidence{}, false
}

// Revalidate re-checks a match right before deletion: the markers and
// contents that justified it must still be there.
func Revalidate(r *Rule, full string) bool {
	if r.Kind == KindGlobal || r.Kind == KindGlobalChildren {
		return true
	}
	parent := filepath.Dir(full)
	names := readNames(parent)
	if names == nil {
		return false
	}
	if !names.Has(filepath.Base(full)) {
		return false
	}
	_, ok := validate(r, parent, names, full)
	return ok
}

func validate(r *Rule, parent string, parentNames Names, full string) (Evidence, bool) {
	var ev Evidence
	if len(r.ParentNames) > 0 && !contains(r.ParentNames, filepath.Base(parent)) {
		return ev, false
	}
	if len(r.MarkersAny) > 0 {
		dir, names := parent, parentNames
		if r.MarkerLevel == 2 {
			dir = filepath.Dir(parent)
			names = nil
		}
		found := findMarker(dir, names, r.MarkersAny)
		if found == "" {
			return ev, false
		}
		ev.Marker = found
	}
	if len(r.ContainsAny) > 0 {
		found := findMarker(full, nil, r.ContainsAny)
		if found == "" {
			return ev, false
		}
		ev.Contains = found
	}
	return ev, true
}

// findMarker returns the full path of the first marker present in dir.
// names may be nil, in which case the directory is read on demand.
func findMarker(dir string, names Names, markers []string) string {
	for _, mk := range markers {
		switch {
		case strings.ContainsAny(mk, `/\`):
			p := filepath.Join(dir, filepath.FromSlash(mk))
			if _, err := os.Lstat(p); err == nil {
				return p
			}
		case strings.ContainsAny(mk, "*?["):
			if names == nil {
				names = readNames(dir)
			}
			for n := range names {
				if ok, _ := filepath.Match(mk, n); ok {
					return filepath.Join(dir, n)
				}
			}
		default:
			if names != nil {
				if names.Has(mk) {
					return filepath.Join(dir, mk)
				}
				continue
			}
			p := filepath.Join(dir, mk)
			if _, err := os.Lstat(p); err == nil {
				return p
			}
		}
	}
	return ""
}

func readNames(dir string) Names {
	f, err := os.Open(dir)
	if err != nil {
		return nil
	}
	defer f.Close()
	list, err := f.Readdirnames(-1)
	if err != nil && len(list) == 0 {
		return nil
	}
	n := make(Names, len(list))
	for _, s := range list {
		n[s] = struct{}{}
	}
	return n
}

func globAny(globs []string, name string) bool {
	for _, g := range globs {
		if ok, _ := filepath.Match(g, name); ok {
			return true
		}
	}
	return false
}

// MatchChildName reports whether a child name matches any skip pattern.
func MatchChildName(patterns []string, name string) bool {
	for _, p := range patterns {
		if p == name {
			return true
		}
		if ok, _ := filepath.Match(p, name); ok {
			return true
		}
	}
	return false
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func under(dir string, roots []string) bool {
	for _, r := range roots {
		if dir == r || strings.HasPrefix(dir, strings.TrimSuffix(r, string(filepath.Separator))+string(filepath.Separator)) {
			return true
		}
	}
	return false
}
