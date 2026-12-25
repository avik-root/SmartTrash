package scanner

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/avik-root/SmartTrash/internal/safety"
)

// treeSize is the measured size of a directory tree.
type treeSize struct {
	files      int64
	apparent   int64
	allocated  int64
	reclaim    int64
	hardlinked int64
	newest     time.Time
	partial    bool
	hasVCS     bool
	hasKeep    bool // a .smarttrashkeep file somewhere inside
}

// KeepMarker is the file name that opts a folder, and everything in it,
// out of cleaning.
const KeepMarker = ".smarttrashkeep"

type linkInfo struct {
	seen, nlink uint64
	alloc       int64
}

// measure walks root without following links. When readForbidden is false
// it never enters Tier 0 folders. Files whose hard-link count is above one
// only count as reclaimable when every link was seen inside the tree.
func measure(ctx context.Context, root string, g *safety.Guard, readForbidden bool) treeSize {
	var ts treeSize
	links := map[fileID]*linkInfo{}
	stack := []string{root}
	for len(stack) > 0 {
		if ctx.Err() != nil {
			ts.partial = true
			break
		}
		dir := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		f, err := os.Open(dir)
		if err != nil {
			ts.partial = true
			continue
		}
		entries, err := f.ReadDir(-1)
		f.Close()
		if err != nil && len(entries) == 0 {
			ts.partial = true
			continue
		}
		for _, e := range entries {
			if e.Type()&os.ModeSymlink != 0 {
				continue
			}
			full := filepath.Join(dir, e.Name())
			if e.IsDir() {
				if checkReparse {
					if fi, err := e.Info(); err != nil || isLinkLike(fi) {
						continue
					}
				}
				if e.Name() == ".git" || e.Name() == ".hg" || e.Name() == ".svn" {
					ts.hasVCS = true
				}
				if !readForbidden && g.IsForbidden(full) {
					continue
				}
				stack = append(stack, full)
				continue
			}
			fi, err := e.Info()
			if err != nil {
				ts.partial = true
				continue
			}
			if !fi.Mode().IsRegular() {
				continue
			}
			if e.Name() == KeepMarker {
				ts.hasKeep = true
			}
			alloc, id, nlink, _ := statInfo(fi)
			ts.files++
			ts.apparent += fi.Size()
			ts.allocated += alloc
			if mt := fi.ModTime(); mt.After(ts.newest) {
				ts.newest = mt
			}
			if nlink <= 1 || id == (fileID{}) {
				ts.reclaim += alloc
				continue
			}
			li := links[id]
			if li == nil {
				li = &linkInfo{nlink: nlink, alloc: alloc}
				links[id] = li
			}
			li.seen++
		}
	}
	for _, li := range links {
		if li.seen >= li.nlink {
			ts.reclaim += li.alloc
		} else {
			ts.hardlinked += li.alloc
		}
	}
	return ts
}

// measureFile sizes a single file.
func measureFile(fi os.FileInfo) treeSize {
	alloc, _, nlink, _ := statInfo(fi)
	ts := treeSize{files: 1, apparent: fi.Size(), allocated: alloc, newest: fi.ModTime()}
	if nlink <= 1 {
		ts.reclaim = alloc
	} else {
		ts.hardlinked = alloc
	}
	return ts
}
