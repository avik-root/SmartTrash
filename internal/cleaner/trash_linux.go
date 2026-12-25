//go:build linux

package cleaner

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/avik-root/SmartTrash/internal/platform"
)

// xdgTrash implements the FreeDesktop.org Trash specification, so trashed
// items show up (and can be restored) in GNOME Files, Dolphin, etc.
type xdgTrash struct {
	info platform.Info
	home string
	uid  int
}

func newTrasher(info platform.Info) Trasher {
	data := info.Dirs["XDG_DATA_HOME"]
	if data == "" {
		data = filepath.Join(info.Home, ".local", "share")
	}
	return &xdgTrash{info: info, home: filepath.Join(data, "Trash"), uid: os.Getuid()}
}

func (t *xdgTrash) Name() string { return "Trash" }

// dirFor returns the trash directory and, for per-volume trashes, the
// volume's top directory (paths in .trashinfo are then relative to it).
func (t *xdgTrash) dirFor(path string) (dir, top string, err error) {
	src, ok := pathDev(filepath.Dir(path))
	if !ok {
		return "", "", ErrNoTrash
	}
	if err := mkTrash(t.home); err == nil {
		if d, ok := pathDev(t.home); ok && d == src {
			return t.home, "", nil
		}
	}
	vol, ok := t.info.VolumeFor(path)
	if !ok {
		return "", "", ErrNoTrash
	}
	top = vol.Mount
	// $topdir/.Trash/$uid is allowed only if .Trash is a real sticky dir.
	if fi, err := os.Lstat(filepath.Join(top, ".Trash")); err == nil && fi.IsDir() && fi.Mode()&os.ModeSticky != 0 {
		d := filepath.Join(top, ".Trash", strconv.Itoa(t.uid))
		if mkTrash(d) == nil {
			return d, top, nil
		}
	}
	d := filepath.Join(top, ".Trash-"+strconv.Itoa(t.uid))
	if err := mkTrash(d); err != nil {
		return "", "", ErrNoTrash
	}
	if dd, ok := pathDev(d); !ok || dd != src {
		return "", "", ErrNoTrash
	}
	return d, top, nil
}

func mkTrash(dir string) error {
	if err := os.MkdirAll(filepath.Join(dir, "files"), 0o700); err != nil {
		return err
	}
	return os.MkdirAll(filepath.Join(dir, "info"), 0o700)
}

func (t *xdgTrash) Trash(path string) (string, error) {
	dir, top, err := t.dirFor(path)
	if err != nil {
		return "", err
	}
	recorded := path
	if top != "" {
		if rel, err := filepath.Rel(top, path); err == nil {
			recorded = rel
		}
	}
	base := filepath.Base(path)
	var name string
	var info *os.File
	for i := 1; i < 10000; i++ {
		name = base
		if i > 1 {
			name = base + "." + strconv.Itoa(i)
		}
		f, err := os.OpenFile(filepath.Join(dir, "info", name+".trashinfo"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			if _, err := os.Lstat(filepath.Join(dir, "files", name)); err == nil {
				f.Close()
				os.Remove(f.Name())
				continue
			}
			info = f
			break
		}
		if !os.IsExist(err) {
			return "", err
		}
	}
	if info == nil {
		return "", fmt.Errorf("could not reserve a trash name for %s", base)
	}
	u := url.URL{Path: recorded}
	_, werr := fmt.Fprintf(info, "[Trash Info]\nPath=%s\nDeletionDate=%s\n", u.EscapedPath(), time.Now().Format("2006-01-02T15:04:05"))
	info.Close()
	if werr != nil {
		os.Remove(info.Name())
		return "", werr
	}
	dest := filepath.Join(dir, "files", name)
	if err := os.Rename(path, dest); err != nil {
		os.Remove(info.Name())
		var le *os.LinkError
		if errors.As(err, &le) && errors.Is(le.Err, syscall.EXDEV) {
			return "", ErrNoTrash
		}
		return "", err
	}
	return dest, nil
}

func (t *xdgTrash) Restore(trashPath, dest string) error {
	if err := os.Rename(trashPath, dest); err != nil {
		return err
	}
	purgeTrashInfo(trashPath)
	return nil
}

func (t *xdgTrash) Owns(p string) bool {
	files := filepath.Dir(filepath.Clean(p))
	if filepath.Base(files) != "files" {
		return false
	}
	root := filepath.Dir(files)
	if root == t.home {
		return true
	}
	b := filepath.Base(root)
	return b == ".Trash-"+strconv.Itoa(t.uid) || (b == strconv.Itoa(t.uid) && filepath.Base(filepath.Dir(root)) == ".Trash")
}

func purgeTrashInfo(trashPath string) {
	files := filepath.Dir(trashPath)
	if filepath.Base(files) != "files" {
		return
	}
	info := filepath.Join(filepath.Dir(files), "info", filepath.Base(trashPath)+".trashinfo")
	if strings.HasSuffix(info, ".trashinfo") {
		os.Remove(info)
	}
}
