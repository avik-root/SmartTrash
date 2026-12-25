// Package cleaner removes approved candidates. Every item is re-validated
// right before it is touched: the safety guard runs again, the path must
// still be the same file the scan saw, and the rule's evidence must still be
// present. Anything unexpected skips the item.
package cleaner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/avik-root/SmartTrash/internal/platform"
	"github.com/avik-root/SmartTrash/internal/rules"
	"github.com/avik-root/SmartTrash/internal/safety"
	"github.com/avik-root/SmartTrash/internal/scanner"
)

// Mode is how items are removed.
type Mode int

const (
	ModeTrash Mode = iota
	ModePermanent
)

func (m Mode) String() string {
	if m == ModePermanent {
		return "permanent"
	}
	return "trash"
}

// ParseMode converts a config value.
func ParseMode(s string) Mode {
	if s == "permanent" || s == "delete" {
		return ModePermanent
	}
	return ModeTrash
}

// Status of one removal.
type Status string

const (
	Done    Status = "done"
	Failed  Status = "failed"
	Skipped Status = "skipped"
)

// Result describes what happened to one path.
type Result struct {
	Path      string `json:"path"`
	RuleID    string `json:"rule"`
	Status    Status `json:"status"`
	Reason    string `json:"reason,omitempty"`
	TrashPath string `json:"trash_path,omitempty"`
	Bytes     int64  `json:"bytes"`
	IsDir     bool   `json:"is_dir"`
}

// Recorder journals operations; history.Journal implements it.
type Recorder interface {
	Started(path, ruleID string)
	Finished(r Result)
}

// Trasher moves items to the OS trash and back.
type Trasher interface {
	Name() string
	Trash(path string) (string, error)
	Restore(trashPath, original string) error
	Owns(trashPath string) bool
}

// ErrNoTrash means no trash is available for a path; SmartTrash never
// silently falls back to permanent deletion.
var ErrNoTrash = errors.New("no trash available for this location")

// Cleaner removes candidates.
type Cleaner struct {
	info  platform.Info
	guard *safety.Guard
	mode  Mode
	trash Trasher
	rec   Recorder
}

// New creates a cleaner.
func New(info platform.Info, g *safety.Guard, mode Mode, rec Recorder) *Cleaner {
	return &Cleaner{info: info, guard: g, mode: mode, trash: newTrasher(info), rec: rec}
}

// Mode returns the removal mode.
func (c *Cleaner) Mode() Mode { return c.mode }

// TrashName describes the trash backend ("Trash", "Recycle Bin").
func (c *Cleaner) TrashName() string { return c.trash.Name() }

// Clean removes one candidate (every member, for aggregates).
func (c *Cleaner) Clean(ctx context.Context, cand *scanner.Candidate) []Result {
	if cand.ViewOnly {
		return []Result{{Path: cand.Path, RuleID: cand.RuleID, Status: Skipped, Reason: "view-only item: SmartTrash never deletes it"}}
	}
	if len(cand.Members) > 0 {
		var out []Result
		for _, m := range cand.Members {
			if ctx.Err() != nil {
				out = append(out, Result{Path: m.Path, RuleID: cand.RuleID, Status: Skipped, Reason: "stopped"})
				continue
			}
			out = append(out, c.one(ctx, m.Path, m.Stat, cand.Rule, m.Size, false))
		}
		return out
	}
	return []Result{c.one(ctx, cand.Path, cand.Stat, cand.Rule, cand.Reclaim, cand.IsDir)}
}

func (c *Cleaner) one(ctx context.Context, path string, prev os.FileInfo, r *rules.Rule, size int64, isDir bool) Result {
	res := Result{Path: path, Bytes: size, IsDir: isDir}
	if r != nil {
		res.RuleID = r.ID
	}
	if reason := c.revalidate(path, prev, r); reason != "" {
		res.Status, res.Reason = Skipped, reason
		c.finish(res)
		return res
	}
	if c.rec != nil {
		c.rec.Started(path, res.RuleID)
	}
	var err error
	if c.mode == ModeTrash {
		res.TrashPath, err = c.trash.Trash(path)
	} else {
		err = removeTree(ctx, path)
	}
	if err != nil {
		res.Status, res.Reason = Failed, friendly(err)
	} else {
		res.Status = Done
	}
	c.finish(res)
	return res
}

func (c *Cleaner) finish(r Result) {
	if c.rec != nil {
		c.rec.Finished(r)
	}
}

// revalidate returns "" when the path may be removed now, or a reason.
func (c *Cleaner) revalidate(path string, prev os.FileInfo, r *rules.Rule) string {
	if r == nil || r.ViewOnly {
		return "no rule permits removing this item"
	}
	v := c.guard.CheckDeletable(path)
	if !v.Allowed {
		return "safety check refused: " + v.Reason
	}
	fi, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "no longer exists"
		}
		return "cannot inspect: " + friendly(err)
	}
	if isLinkLike(fi) {
		return "changed into a link since the scan"
	}
	if prev != nil {
		if fi.IsDir() != prev.IsDir() {
			return "changed type since the scan"
		}
		if !os.SameFile(prev, fi) {
			return "replaced by a different item since the scan"
		}
	}
	if fi.IsDir() {
		if _, err := os.Lstat(filepath.Join(path, scanner.KeepMarker)); err == nil {
			return "marked to keep (" + scanner.KeepMarker + ")"
		}
	}
	if !rules.Revalidate(r, path) {
		return "the files that identified it as junk are gone"
	}
	return ""
}

// Restore moves a trashed item back. If something now exists at the
// original location the item is restored next to it with a suffix.
func (c *Cleaner) Restore(trashPath, original string) (string, error) {
	if !c.trash.Owns(trashPath) {
		return "", fmt.Errorf("%s is not in a trash folder SmartTrash manages", trashPath)
	}
	if _, err := os.Lstat(trashPath); err != nil {
		return "", fmt.Errorf("no longer in the trash")
	}
	dest := original
	if _, err := os.Lstat(dest); err == nil {
		dest = uniqueName(original, func(i int) string { return fmt.Sprintf("%s (restored %d)", original, i) })
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	if err := c.trash.Restore(trashPath, dest); err != nil {
		return "", err
	}
	return dest, nil
}

// Purge permanently deletes an item SmartTrash previously moved to the
// trash. It refuses paths outside the trash folders it manages.
func (c *Cleaner) Purge(ctx context.Context, trashPath string) error {
	if !c.trash.Owns(trashPath) {
		return fmt.Errorf("refusing: %s is not inside a SmartTrash-managed trash folder", trashPath)
	}
	if _, err := os.Lstat(trashPath); err != nil {
		return fmt.Errorf("no longer in the trash")
	}
	if err := removeTree(ctx, trashPath); err != nil {
		return err
	}
	purgeTrashInfo(trashPath)
	return nil
}

func uniqueName(base string, variant func(int) string) string {
	for i := 2; i < 10000; i++ {
		p := variant(i)
		if _, err := os.Lstat(p); os.IsNotExist(err) {
			return p
		}
	}
	return variant(10000)
}

func friendly(err error) string {
	switch {
	case errors.Is(err, os.ErrPermission):
		return "permission denied (" + err.Error() + ")"
	case errors.Is(err, ErrNoTrash):
		return err.Error()
	}
	return err.Error()
}
