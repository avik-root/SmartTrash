//go:build darwin

package cleaner

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/avik-root/SmartTrash/internal/platform"
)

// macTrash moves items into ~/.Trash, or into <volume>/.Trashes/<uid> for
// items on other volumes, with a plain rename (instant, no copying).
type macTrash struct {
	info platform.Info
	home string
	uid  int
}

func newTrasher(info platform.Info) Trasher {
	return &macTrash{info: info, home: filepath.Join(info.Home, ".Trash"), uid: os.Getuid()}
}

func (t *macTrash) Name() string { return "Trash" }

func (t *macTrash) dirFor(path string) (string, error) {
	src, ok := pathDev(filepath.Dir(path))
	if !ok {
		return "", ErrNoTrash
	}
	if err := os.MkdirAll(t.home, 0o700); err == nil {
		if d, ok := pathDev(t.home); ok && d == src {
			return t.home, nil
		}
	}
	vol, ok := t.info.VolumeFor(path)
	if !ok || vol.Mount == "/" {
		return "", ErrNoTrash
	}
	dir := filepath.Join(vol.Mount, ".Trashes", strconv.Itoa(t.uid))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", ErrNoTrash
	}
	if d, ok := pathDev(dir); !ok || d != src {
		return "", ErrNoTrash
	}
	return dir, nil
}

func (t *macTrash) Trash(path string) (string, error) {
	dir, err := t.dirFor(path)
	if err != nil {
		return "", err
	}
	base := filepath.Base(path)
	dest := filepath.Join(dir, base)
	if _, err := os.Lstat(dest); err == nil {
		ext := filepath.Ext(base)
		stem := strings.TrimSuffix(base, ext)
		if stem == "" { // dotfiles like .DS_Store
			stem, ext = base, ""
		}
		dest = uniqueName(dest, func(i int) string { return filepath.Join(dir, stem+" "+strconv.Itoa(i)+ext) })
	}
	if err := os.Rename(path, dest); err != nil {
		var le *os.LinkError
		if errors.As(err, &le) && errors.Is(le.Err, syscall.EXDEV) {
			return "", ErrNoTrash
		}
		return "", err
	}
	return dest, nil
}

func (t *macTrash) Restore(trashPath, dest string) error { return os.Rename(trashPath, dest) }

func (t *macTrash) Owns(p string) bool {
	parent := filepath.Dir(filepath.Clean(p))
	if strings.EqualFold(parent, t.home) {
		return true
	}
	return strings.HasPrefix(parent, "/Volumes/") && filepath.Base(filepath.Dir(parent)) == ".Trashes" &&
		filepath.Base(parent) == strconv.Itoa(t.uid)
}

func purgeTrashInfo(string) {}
