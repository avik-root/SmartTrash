//go:build windows

package scanner

import (
	"os"
	"syscall"
)

type fileID struct {
	dev uint64
	ino uint64
}

func statInfo(fi os.FileInfo) (alloc int64, id fileID, nlink uint64, uid int) {
	sz := fi.Size()
	const cluster = 4096
	return (sz + cluster - 1) / cluster * cluster, fileID{}, 1, -1
}

// isLinkLike treats every reparse point (symlink, junction, mount point,
// cloud placeholder) as a link that must never be traversed.
func isLinkLike(fi os.FileInfo) bool {
	if fi.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return true
	}
	if d, ok := fi.Sys().(*syscall.Win32FileAttributeData); ok {
		const reparse = 0x400      // FILE_ATTRIBUTE_REPARSE_POINT
		const recallOpen = 0x40000 // FILE_ATTRIBUTE_RECALL_ON_OPEN
		const recallData = 0x400000
		const offline = 0x1000
		return d.FileAttributes&(reparse|recallOpen|recallData|offline) != 0
	}
	return false
}

const checkReparse = true
