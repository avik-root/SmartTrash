package rules

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/avik-root/SmartTrash/internal/platform"
)

// Selection controls which rules are active for a scan.
type Selection struct {
	Categories []string // enabled category ids; empty = all defaults
	Disabled   []string // rule ids
	Only       []string // if set, only these rule ids
	Deep       bool
	Custom     []*Rule
}

// Select returns the active rules for this host, with paths expanded.
func Select(info platform.Info, sel Selection) []*Rule {
	enabled := map[string]bool{}
	for _, c := range sel.Categories {
		enabled[c] = true
	}
	if len(sel.Categories) == 0 {
		for _, c := range Categories {
			enabled[c.ID] = true
		}
	}
	enabled["custom"] = true
	disabled := map[string]bool{}
	for _, d := range sel.Disabled {
		disabled[d] = true
	}
	only := map[string]bool{}
	for _, o := range sel.Only {
		only[o] = true
	}
	var out []*Rule
	for _, r := range append(Builtin(), sel.Custom...) {
		if !enabled[r.Category] || disabled[r.ID] || (len(only) > 0 && !only[r.ID]) {
			continue
		}
		if r.Deep && !sel.Deep {
			continue
		}
		c := *r
		if len(c.OnlyUnder) > 0 {
			var ex []string
			for _, u := range c.OnlyUnder {
				if e := info.Expand(u); e != "" {
					ex = append(ex, e)
				}
			}
			if len(ex) == 0 {
				continue
			}
			c.OnlyUnder = ex
		}
		out = append(out, &c)
	}
	return out
}

// DefaultCategories returns every category: rules are marker-validated, so
// enabling an ecosystem you don't use costs nothing. Detected toolchains are
// only shown as hints in setup.
func DefaultCategories(toolchains []string) []string {
	out := make([]string, 0, len(Categories))
	for _, c := range Categories {
		out = append(out, c.ID)
	}
	return out
}

// Detected reports whether a category's toolchain was found on this machine.
func Detected(c Category, toolchains []string) bool {
	for _, t := range toolchains {
		for _, want := range c.Toolchain {
			if t == want {
				return true
			}
		}
	}
	return false
}

// CustomSpec is a user-defined rule as written in the config file.
type CustomSpec struct {
	ID          string   `toml:"id"`
	Name        string   `toml:"name"`
	Kind        string   `toml:"kind"` // dir | file
	Names       []string `toml:"names"`
	Globs       []string `toml:"globs,omitempty"`
	MarkersAny  []string `toml:"markers_any,omitempty"`
	ContainsAny []string `toml:"contains_any,omitempty"`
	Risk        string   `toml:"risk"`
	Regenerate  string   `toml:"regenerate,omitempty"`
}

var protectedNames = map[string]bool{
	".git": true, ".hg": true, ".svn": true, ".ssh": true, ".gnupg": true, ".aws": true, ".kube": true,
	"Library": false, "Documents": true, "Desktop": true, "Downloads": true, "Users": true, "home": true,
	"Windows": true, "System32": true, "Program Files": true, "src": true, "System": true, "etc": true, "usr": true,
}

// BuildCustom validates custom rules. Custom rules can only match folders
// or files found while walking: they can never target known system or
// cache paths, and a rule without markers is forced to Caution.
func BuildCustom(specs []CustomSpec) ([]*Rule, error) {
	var out []*Rule
	seen := map[string]bool{}
	for i, s := range specs {
		where := fmt.Sprintf("custom rule #%d (%s)", i+1, s.ID)
		if strings.TrimSpace(s.ID) == "" {
			return nil, fmt.Errorf("%s: id is required", where)
		}
		if seen[s.ID] {
			return nil, fmt.Errorf("%s: duplicate id", where)
		}
		seen[s.ID] = true
		r := &Rule{ID: "custom:" + s.ID, Name: s.Name, Category: "custom", Custom: true,
			Names: s.Names, Globs: s.Globs, MarkersAny: s.MarkersAny, ContainsAny: s.ContainsAny, Regenerate: s.Regenerate,
			Description: "Custom rule from your config."}
		if r.Name == "" {
			r.Name = s.ID
		}
		switch strings.ToLower(s.Kind) {
		case "dir", "":
			r.Kind = KindDir
		case "file":
			r.Kind = KindFile
		default:
			return nil, fmt.Errorf("%s: kind must be dir or file", where)
		}
		if len(r.Names) == 0 && len(r.Globs) == 0 {
			return nil, fmt.Errorf("%s: names or globs required", where)
		}
		for _, n := range append(append([]string{}, r.Names...), r.Globs...) {
			if strings.ContainsAny(n, `/\`) {
				return nil, fmt.Errorf("%s: %q must be a single name, not a path", where, n)
			}
			if strings.Trim(n, "*?.") == "" {
				return nil, fmt.Errorf("%s: %q matches almost everything", where, n)
			}
			if protectedNames[n] {
				return nil, fmt.Errorf("%s: %q is a protected name", where, n)
			}
			if ok, _ := filepath.Match(n, ".git"); ok {
				return nil, fmt.Errorf("%s: %q would match .git", where, n)
			}
		}
		risk, err := ParseRisk(s.Risk)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", where, err)
		}
		r.Risk = risk
		if len(r.MarkersAny) == 0 && len(r.ContainsAny) == 0 {
			r.Risk = Caution
		}
		out = append(out, r)
	}
	return out, nil
}
