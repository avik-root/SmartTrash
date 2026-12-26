package platform

import "golang.org/x/sys/windows"

// DiskUsage reports the size of the drive holding path and the space
// available to the current user.
func DiskUsage(path string) (total, free uint64, err error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, 0, err
	}
	var avail, size, all uint64
	if err := windows.GetDiskFreeSpaceEx(p, &avail, &size, &all); err != nil {
		return 0, 0, err
	}
	return size, avail, nil
}
