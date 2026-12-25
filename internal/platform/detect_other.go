//go:build !darwin && !linux && !windows

package platform

import "os"

// On operating systems SmartTrash does not support, detection always yields
// read-only mode: scanning and reporting work, cleaning is disabled.
func detectOS(info *Info) (bool, string) {
	info.OSName = info.OS
	info.UID = os.Geteuid()
	info.Elevated = info.UID == 0
	return false, "unsupported operating system: " + info.OS
}

func detectVolumes() []Volume {
	return []Volume{{Mount: "/", FSType: "unknown", Kind: KindInternal}}
}
