package scanner

import (
	"os"
	"time"

	"github.com/avik-root/SmartTrash/internal/gitinfo"
	"github.com/avik-root/SmartTrash/internal/rules"
)

// Group names used to organise findings.
const (
	GroupDevCaches = "Developer caches"
	GroupSystem    = "System & app caches"
	GroupClutter   = "Clutter & old files"
	GroupLarge     = "High-storage folders (view only)"
)

// Member is one file of an aggregate candidate (e.g. every .DS_Store).
type Member struct {
	Path string      `json:"path"`
	Size int64       `json:"size"`
	Stat os.FileInfo `json:"-"`
}

// Candidate is one finding.
type Candidate struct {
	ID           int            `json:"-"`
	Path         string         `json:"path"`
	Name         string         `json:"name"`
	Rule         *rules.Rule    `json:"-"`
	RuleID       string         `json:"rule_id"`
	Category     string         `json:"category"`
	Group        string         `json:"group"`
	Project      string         `json:"project,omitempty"`
	IsDir        bool           `json:"is_dir"`
	Files        int64          `json:"files"`
	Apparent     int64          `json:"apparent_bytes"`
	Allocated    int64          `json:"allocated_bytes"`
	Reclaim      int64          `json:"reclaimable_bytes"`
	ModTime      time.Time      `json:"modified"`
	LastActivity time.Time      `json:"last_activity,omitempty"`
	Stale        bool           `json:"stale"`
	Risk         rules.Risk     `json:"-"`
	RiskName     string         `json:"risk"`
	ViewOnly     bool           `json:"view_only"`
	Partial      bool           `json:"partial,omitempty"`
	Evidence     rules.Evidence `json:"evidence"`
	Git          gitinfo.Status `json:"-"`
	GitStatus    string         `json:"git,omitempty"`
	Members      []Member       `json:"members,omitempty"`
	Notes        []string       `json:"notes,omitempty"`
	Stat         os.FileInfo    `json:"-"`
	Hardlinked   int64          `json:"hardlinked_bytes,omitempty"`
}

// Preselect says whether the item starts selected in the UI.
func (c *Candidate) Preselect() bool {
	if c.ViewOnly {
		return false
	}
	switch c.Risk {
	case rules.Safe:
		return true
	case rules.Moderate:
		return c.Stale
	}
	return false
}

// Size is the number shown to users: reclaimable bytes.
func (c *Candidate) Size() int64 { return c.Reclaim }

func (c *Candidate) finish() {
	if c.Rule != nil {
		c.RuleID = c.Rule.ID
		c.Category = c.Rule.Category
	}
	c.RiskName = c.Risk.String()
	if c.ViewOnly {
		c.RiskName = "view-only"
	}
	if c.Git != gitinfo.NotInRepo {
		c.GitStatus = c.Git.String()
	}
}
