//go:build !darwin && !linux && !windows

package platform

import "errors"

// DiskUsage is not implemented on this system.
func DiskUsage(string) (uint64, uint64, error) {
	return 0, 0, errors.New("disk usage is not available on this system")
}
