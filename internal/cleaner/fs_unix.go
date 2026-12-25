//go:build !windows

package cleaner

import (
	"os"
	"syscall"
)

func isLinkLike(fi os.FileInfo) bool { return fi.Mode()&os.ModeSymlink != 0 }

func devOf(fi os.FileInfo) uint64 {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return uint64(st.Dev)
	}
	return 0
}

// makeWritable adds owner write/exec permission to a directory so its
// entries can be removed (Go's module cache is read-only by design).
func makeWritable(dir string) {
	fi, err := os.Lstat(dir)
	if err != nil || !fi.IsDir() {
		return
	}
	if fi.Mode().Perm()&0o300 != 0o300 {
		_ = os.Chmod(dir, fi.Mode().Perm()|0o700)
	}
}

func pathDev(p string) (uint64, bool) {
	fi, err := os.Stat(p)
	if err != nil {
		return 0, false
	}
	return devOf(fi), true
}
