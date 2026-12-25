package cleaner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// removeTree permanently deletes path. It never follows symlinks or
// junctions (a link is removed, never its target), never crosses into
// another filesystem, and only relaxes permissions on items inside the
// approved path (e.g. Go's read-only module cache).
func removeTree(ctx context.Context, path string) error {
	fi, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if isLinkLike(fi) || !fi.IsDir() {
		return removeEntry(path, fi)
	}
	return removeDir(ctx, path, devOf(fi), 0)
}

func removeDir(ctx context.Context, dir string, dev uint64, depth int) error {
	if depth > 512 {
		return fmt.Errorf("folder nesting too deep at %s", dir)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	makeWritable(dir)
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil && len(entries) == 0 {
		return err
	}
	var firstErr error
	for _, e := range entries {
		full := filepath.Join(dir, e.Name())
		fi, err := os.Lstat(full)
		if err != nil {
			if !os.IsNotExist(err) && firstErr == nil {
				firstErr = err
			}
			continue
		}
		switch {
		case isLinkLike(fi):
			err = removeEntry(full, fi)
		case fi.IsDir() && isVCSDir(e.Name()):
			// defence in depth: the scanner never offers folders holding a
			// repository, and the remover refuses to destroy one regardless
			err = fmt.Errorf("refusing to delete version-control folder %s", full)
		case fi.IsDir():
			if devOf(fi) != dev {
				err = fmt.Errorf("refusing to cross into another filesystem at %s", full)
			} else {
				err = removeDir(ctx, full, dev, depth+1)
			}
		default:
			err = removeEntry(full, fi)
		}
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if firstErr != nil {
		return firstErr
	}
	return os.Remove(dir)
}

func isVCSDir(name string) bool {
	switch name {
	case ".git", ".hg", ".svn", ".bzr", "_darcs", ".fossil":
		return true
	}
	return false
}

func removeEntry(path string, fi os.FileInfo) error {
	err := os.Remove(path)
	if err == nil || os.IsNotExist(err) {
		return nil
	}
	if errors.Is(err, os.ErrPermission) {
		makeWritable(filepath.Dir(path))
		if !isLinkLike(fi) {
			_ = os.Chmod(path, 0o600)
		}
		if err2 := os.Remove(path); err2 == nil || os.IsNotExist(err2) {
			return nil
		}
	}
	return err
}
