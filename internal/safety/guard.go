// Package safety decides which paths SmartTrash may scan and which it may
// delete. It is deliberately small, dependency-free (apart from platform) and
// fail-closed: any error or ambiguity yields a denial.
//
// Protection tiers:
//
//	Tier 0 (forbidden)  never read, never deleted, no exceptions.
//	Tier 1 (restricted) not walked; only exact built-in cache paths inside
//	                    may be deleted.
//	Tier 2 (anchor)     walked; descendants may be deleted when a rule
//	                    matches, the anchor itself and its ancestors never.
//
// Universal invariant: a deletion target is never equal to, nor an ancestor
// of, any protected path of any tier.
package safety

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"golang.org/x/text/unicode/norm"

	"github.com/avik-root/SmartTrash/internal/platform"
)

// Tier is a protection level.
type Tier int

const (
	TierNone Tier = -1
	Tier0    Tier = 0 // forbidden
	Tier1    Tier = 1 // restricted
	Tier2    Tier = 2 // anchor
)

func (t Tier) String() string {
	switch t {
	case Tier0:
		return "forbidden"
	case Tier1:
		return "restricted"
	case Tier2:
		return "anchor"
	}
	return "none"
}

// MinDepth is the minimum number of path components (below the volume) a
// deletion target must have, e.g. /Users/dev/x or C:\Users\dev\x.
const MinDepth = 3

// Entry is one protected path.
type Entry struct {
	Path   string `json:"path"`
	Tier   Tier   `json:"tier"`
	Reason string `json:"reason"`
	User   bool   `json:"user,omitempty"`
	key    string
}

// Verdict is the result of a check.
type Verdict struct {
	Allowed   bool   `json:"allowed"`
	Reason    string `json:"reason"`
	Tier      Tier   `json:"tier"`
	Match     string `json:"match,omitempty"`
	Canonical string `json:"canonical,omitempty"`
}

func allow(c string) Verdict {
	return Verdict{Allowed: true, Reason: "allowed", Tier: TierNone, Canonical: c}
}

func deny(c, reason string, t Tier, match string) Verdict {
	return Verdict{Allowed: false, Reason: reason, Tier: t, Match: match, Canonical: c}
}

// Options configure a Guard beyond the built-in tables.
type Options struct {
	UserProtected  []string // always treated as Tier 0
	StateDirs      []string // SmartTrash's own config/state, Tier 0
	ExcludedMounts []string // mount points not to walk (network, removable…)
	Excludes       []string // user exclude globs or paths (scan + delete)
	IncludeCloud   bool     // treat cloud-sync roots as anchors instead of Tier 0
}

// Guard evaluates paths against the protection tables.
type Guard struct {
	info     platform.Info
	sep      string
	entries  []Entry
	byKey    map[string]*Entry
	patterns map[string]Entry // basename key → entry (Tier 0 wherever found)

	allowExact    map[string]string // builtin global cache paths (keys)
	allowChildren map[string]string // builtin "children of" roots (keys)

	homeKey     string
	skipMounts  map[string]bool
	mounts      map[string]bool
	excludes    []string // keyed (folded) patterns
	excludeDirs []string // keyed plain-path excludes
}

// ErrReadOnly is returned when the platform was not verified.
var ErrReadOnly = errors.New("read-only mode: operating system not verified")

// New builds a guard for the detected platform.
func New(info platform.Info, opts Options) *Guard {
	g := &Guard{
		info:          info,
		sep:           string(filepath.Separator),
		byKey:         map[string]*Entry{},
		patterns:      map[string]Entry{},
		allowExact:    map[string]string{},
		allowChildren: map[string]string{},
		skipMounts:    map[string]bool{},
		mounts:        map[string]bool{},
	}
	if info.Home != "" {
		g.homeKey = g.key(canonicalBestEffort(info, info.Home))
	}
	for _, e := range builtinTable(info, opts.IncludeCloud) {
		g.add(e)
	}
	for _, p := range builtinPatterns() {
		g.patterns[g.key(p.Path)] = p
	}
	for _, p := range opts.StateDirs {
		if p != "" {
			g.add(Entry{Path: p, Tier: Tier0, Reason: "SmartTrash configuration and history"})
		}
	}
	for _, p := range opts.UserProtected {
		if e := info.Expand(p); e != "" {
			g.add(Entry{Path: e, Tier: Tier0, Reason: "protected by you (config)", User: true})
		}
	}
	for _, v := range info.Volumes {
		g.mounts[g.key(canonicalBestEffort(info, v.Mount))] = true
	}
	for _, m := range opts.ExcludedMounts {
		g.skipMounts[g.key(canonicalBestEffort(info, m))] = true
	}
	for _, ex := range opts.Excludes {
		e := ex
		if strings.HasPrefix(e, "~") || strings.ContainsAny(e, "$%") {
			e = info.Expand(e)
		}
		if e == "" {
			continue
		}
		if strings.ContainsAny(e, "*?[{") {
			g.excludes = append(g.excludes, g.key(e))
		} else {
			g.excludeDirs = append(g.excludeDirs, g.key(canonicalBestEffort(info, e)))
		}
	}
	g.reindex()
	return g
}

func (g *Guard) add(e Entry) {
	if e.Path == "" {
		return
	}
	e.Path = canonicalBestEffort(g.info, e.Path)
	e.key = g.key(e.Path)
	for i := range g.entries {
		if g.entries[i].key == e.key {
			// Keep the strictest tier for duplicate entries.
			if e.Tier < g.entries[i].Tier {
				g.entries[i].Tier, g.entries[i].Reason, g.entries[i].User = e.Tier, e.Reason, e.User
			}
			return
		}
	}
	g.entries = append(g.entries, e)
}

func (g *Guard) reindex() {
	sort.Slice(g.entries, func(i, j int) bool { return g.entries[i].Path < g.entries[j].Path })
	g.byKey = make(map[string]*Entry, len(g.entries))
	for i := range g.entries {
		g.byKey[g.entries[i].key] = &g.entries[i]
	}
}

// AllowExact whitelists one exact path inside a restricted zone. Only the
// built-in rule catalog calls this; custom rules cannot.
func (g *Guard) AllowExact(path, reason string) {
	if c, err := g.Canonical(path); err == nil {
		g.allowExact[g.key(c)] = reason
	}
}

// AllowChildren whitelists the direct children of a path inside a
// restricted zone (e.g. each app folder under ~/Library/Caches).
func (g *Guard) AllowChildren(path, reason string) {
	if c, err := g.Canonical(path); err == nil {
		g.allowChildren[g.key(c)] = reason
	}
}

// Entries returns a copy of the protection table.
func (g *Guard) Entries() []Entry {
	out := make([]Entry, len(g.entries))
	copy(out, g.entries)
	return out
}

// Patterns returns the basename patterns protected everywhere.
func (g *Guard) Patterns() []Entry {
	var out []Entry
	for _, p := range g.patterns {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// key folds a canonical path for comparison.
func (g *Guard) key(p string) string {
	switch g.info.OS {
	case "darwin":
		return strings.ToLower(norm.NFC.String(p))
	case "windows":
		return strings.ToLower(p)
	}
	return p
}

// Canonical makes p absolute and clean, resolves symlinks in its parent
// components (never the leaf) and applies OS-specific normalisation.
func (g *Guard) Canonical(p string) (string, error) {
	return canonical(g.info, p)
}

// within reports whether child is a strict descendant of parent (keys).
func (g *Guard) within(child, parent string) bool {
	if len(child) <= len(parent) {
		return false
	}
	if strings.HasSuffix(parent, g.sep) {
		return strings.HasPrefix(child, parent)
	}
	return strings.HasPrefix(child, parent) && child[len(parent)] == g.sep[0]
}

func depth(p string) int {
	rest := p[len(filepath.VolumeName(p)):]
	n := 0
	for _, part := range strings.Split(rest, string(filepath.Separator)) {
		if part != "" {
			n++
		}
	}
	return n
}

func (g *Guard) isExcluded(k string) bool {
	for _, d := range g.excludeDirs {
		if k == d || g.within(k, d) {
			return true
		}
	}
	for _, pat := range g.excludes {
		if ok, _ := doublestar.PathMatch(pat, k); ok {
			return true
		}
	}
	return false
}

// isHomeDot reports whether k is (or is inside) a dot-directory directly
// under the home directory. Those are restricted (Tier 1): they hold tool
// installs, editor extensions, credentials and config.
func (g *Guard) isHomeDot(k string) (string, bool) {
	if g.homeKey == "" || !g.within(k, g.homeKey) {
		return "", false
	}
	rest := strings.TrimPrefix(k[len(g.homeKey):], g.sep)
	first, _, _ := strings.Cut(rest, g.sep)
	if strings.HasPrefix(first, ".") {
		return filepath.Join(g.info.Home, first), true
	}
	return "", false
}

// patternHit reports a Tier 0 basename (like .git) anywhere in k.
func (g *Guard) patternHit(k string) (Entry, bool) {
	for _, part := range strings.Split(k, g.sep) {
		if e, ok := g.patterns[part]; ok {
			return e, true
		}
	}
	return Entry{}, false
}

// ScanChild is the fast check used by the walker for every directory it
// is about to enter. path must already be canonical (the walker builds it
// from a canonical root by joining names and never follows links).
func (g *Guard) ScanChild(path string) bool {
	k := g.key(path)
	if e, ok := g.byKey[k]; ok && e.Tier <= Tier1 {
		return false
	}
	if _, ok := g.patterns[g.key(filepath.Base(path))]; ok {
		return false
	}
	if g.skipMounts[k] {
		return false
	}
	if _, dot := g.isHomeDot(k); dot {
		return false
	}
	if g.isExcluded(k) {
		return false
	}
	return true
}

// CheckScannable is the full check for a scan root.
func (g *Guard) CheckScannable(path string) Verdict {
	c, err := g.Canonical(path)
	if err != nil {
		return deny(path, "cannot resolve path: "+err.Error(), TierNone, "")
	}
	k := g.key(c)
	if e, ok := g.patternHit(k); ok {
		return deny(c, e.Reason, Tier0, e.Path)
	}
	for _, e := range g.entries {
		if e.Tier <= Tier1 && (k == e.key || g.within(k, e.key)) {
			return deny(c, "inside "+e.Tier.String()+" zone: "+e.Reason, e.Tier, e.Path)
		}
	}
	if dotDir, ok := g.isHomeDot(k); ok {
		return deny(c, "hidden folder in home (tool installs, config, credentials)", Tier1, dotDir)
	}
	if g.isExcluded(k) {
		return deny(c, "excluded in your config", TierNone, "")
	}
	return allow(c)
}

// IsForbidden reports whether path is inside a Tier 0 zone. Read-only
// sizing of view-only folders uses it to avoid reading forbidden areas.
func (g *Guard) IsForbidden(path string) bool {
	k := g.key(path)
	if _, ok := g.patternHit(k); ok {
		return true
	}
	for _, e := range g.entries {
		if e.Tier == Tier0 && (k == e.key || g.within(k, e.key)) {
			return true
		}
	}
	return false
}

// CheckDeletable returns Allowed only when every check passes.
func (g *Guard) CheckDeletable(path string) Verdict {
	if g.info.Mode != platform.ModeFull {
		return deny(path, ErrReadOnly.Error(), TierNone, "")
	}
	c, err := g.Canonical(path)
	if err != nil {
		return deny(path, "cannot resolve path: "+err.Error(), TierNone, "")
	}
	k := g.key(c)

	if filepath.Dir(c) == c {
		return deny(c, "filesystem or drive root", Tier2, c)
	}
	if g.mounts[k] {
		return deny(c, "mount point", Tier2, c)
	}
	if e, ok := g.patternHit(k); ok {
		return deny(c, e.Reason, Tier0, e.Path)
	}
	parentKey := g.key(filepath.Dir(c))
	allowlisted := g.allowExact[k] != "" || g.allowChildren[parentKey] != ""

	for _, e := range g.entries {
		switch {
		case k == e.key:
			return deny(c, "protected path ("+e.Tier.String()+"): "+e.Reason, e.Tier, e.Path)
		case g.within(e.key, k):
			return deny(c, "would remove protected path "+e.Path+" ("+e.Reason+")", e.Tier, e.Path)
		case e.Tier == Tier0 && g.within(k, e.key):
			return deny(c, "inside forbidden zone: "+e.Reason, Tier0, e.Path)
		case e.Tier == Tier1 && g.within(k, e.key) && !allowlisted:
			return deny(c, "inside restricted zone: "+e.Reason, Tier1, e.Path)
		}
	}
	if dotDir, ok := g.isHomeDot(k); ok && !allowlisted {
		return deny(c, "inside hidden home folder (tool installs, config, credentials)", Tier1, dotDir)
	}
	if g.homeKey != "" && g.within(g.homeKey, k) {
		return deny(c, "would remove your home folder", Tier2, g.info.Home)
	}
	if g.info.OS == "windows" && parentKey == g.homeKey && strings.HasPrefix(strings.ToLower(filepath.Base(c)), "ntuser.") {
		return deny(c, "Windows user registry hive", Tier0, c)
	}
	if depth(c) < MinDepth && !allowlisted {
		return deny(c, "path is too shallow to be junk", Tier2, c)
	}
	if g.isExcluded(k) {
		return deny(c, "excluded in your config", TierNone, "")
	}
	return allow(c)
}

// canonicalBestEffort canonicalises table entries that may not exist.
func canonicalBestEffort(info platform.Info, p string) string {
	if c, err := canonical(info, p); err == nil {
		if full, err := filepath.EvalSymlinks(c); err == nil {
			return stripFirmlink(info, full)
		}
		return c
	}
	return filepath.Clean(p)
}

func canonical(info platform.Info, p string) (string, error) {
	if strings.TrimSpace(p) == "" {
		return "", errors.New("empty path")
	}
	if strings.ContainsRune(p, 0) {
		return "", errors.New("path contains NUL")
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	abs, err = platformClean(filepath.Clean(abs))
	if err != nil {
		return "", err
	}
	dir, base := filepath.Dir(abs), filepath.Base(abs)
	if dir == abs { // root
		return abs, nil
	}
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		if os.IsNotExist(err) {
			// Parent missing: fall back to the cleaned path. Callers that
			// delete re-check existence before acting.
			return stripFirmlink(info, abs), nil
		}
		return "", err
	}
	realDir, err = platformClean(realDir)
	if err != nil {
		return "", err
	}
	return stripFirmlink(info, filepath.Join(realDir, base)), nil
}

// stripFirmlink maps /System/Volumes/Data/<x> to /<x> on macOS, where the
// data volume is firmlinked into the root.
func stripFirmlink(info platform.Info, p string) string {
	if info.OS != "darwin" {
		return p
	}
	const data = "/System/Volumes/Data"
	if len(p) > len(data) && strings.EqualFold(p[:len(data)], data) && p[len(data)] == '/' {
		return p[len(data):]
	}
	return p
}
