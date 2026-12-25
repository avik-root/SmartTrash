//go:build windows

package cleaner

import (
	"os"
	"syscall"
)

// isLinkLike treats every reparse point (symlink, junction, mount point,
// cloud placeholder) as a link: it is removed, never traversed.
func isLinkLike(fi os.FileInfo) bool {
	if fi.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return true
	}
	if d, ok := fi.Sys().(*syscall.Win32FileAttributeData); ok {
		return d.FileAttributes&0x400 != 0 // FILE_ATTRIBUTE_REPARSE_POINT
	}
	return false
}

func devOf(fi os.FileInfo) uint64 { return 0 }

func makeWritable(dir string) { _ = os.Chmod(dir, 0o777) }
