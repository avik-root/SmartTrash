//go:build !windows

package scanner

import (
	"os"
	"syscall"
)

type fileID struct {
	dev uint64
	ino uint64
}

// statInfo extracts allocation, identity, link count and owner.
func statInfo(fi os.FileInfo) (alloc int64, id fileID, nlink uint64, uid int) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return fi.Size(), fileID{}, 1, -1
	}
	return int64(st.Blocks) * 512, fileID{dev: uint64(st.Dev), ino: uint64(st.Ino)}, uint64(st.Nlink), int(st.Uid)
}

// isLinkLike reports symlinks (and, on Windows, any reparse point).
func isLinkLike(fi os.FileInfo) bool { return fi.Mode()&os.ModeSymlink != 0 }

const checkReparse = false
