//go:build darwin || linux

package platform

import "golang.org/x/sys/unix"

// DiskUsage reports the size of the filesystem holding path and the space
// available to an unprivileged user.
func DiskUsage(path string) (total, free uint64, err error) {
	var st unix.Statfs_t
	if err := unix.Statfs(path, &st); err != nil {
		return 0, 0, err
	}
	bs := uint64(st.Bsize)
	return uint64(st.Blocks) * bs, uint64(st.Bavail) * bs, nil
}
