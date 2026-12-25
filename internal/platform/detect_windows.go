//go:build windows

package platform

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func detectOS(info *Info) (bool, string) {
	info.OSName = "Windows"
	info.Elevated = windows.GetCurrentProcessToken().IsElevated()

	v := windows.RtlGetVersion()
	if v == nil || v.MajorVersion == 0 {
		return false, "RtlGetVersion failed"
	}
	info.Version = fmt.Sprintf("%d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber)
	if v.MajorVersion == 10 && v.BuildNumber >= 22000 {
		info.OSName = "Windows 11"
	} else if v.MajorVersion == 10 {
		info.OSName = "Windows 10"
	}

	// Resolve system folders through Known Folder APIs, not the environment.
	winDir, err := windows.GetWindowsDirectory()
	if err != nil || !isDir(filepath.Join(winDir, "System32")) {
		return false, "Windows directory could not be verified"
	}
	info.Dirs["SystemRoot"] = filepath.Clean(winDir)
	info.Dirs["windir"] = info.Dirs["SystemRoot"]
	info.Dirs["SystemDrive"] = filepath.VolumeName(winDir)

	known := []struct {
		name string
		id   *windows.KNOWNFOLDERID
	}{
		{"ProgramFiles", windows.FOLDERID_ProgramFiles},
		{"ProgramFiles(x86)", windows.FOLDERID_ProgramFilesX86},
		{"ProgramW6432", windows.FOLDERID_ProgramFilesX64},
		{"ProgramData", windows.FOLDERID_ProgramData},
		{"APPDATA", windows.FOLDERID_RoamingAppData},
		{"LOCALAPPDATA", windows.FOLDERID_LocalAppData},
		{"USERPROFILE", windows.FOLDERID_Profile},
		{"PUBLIC", windows.FOLDERID_Public},
		{"DOWNLOADS", windows.FOLDERID_Downloads},
	}
	for _, k := range known {
		if p, err := windows.KnownFolderPath(k.id, 0); err == nil && p != "" {
			info.Dirs[k.name] = filepath.Clean(p)
		}
	}
	if info.Dirs["LOCALAPPDATA"] == "" || info.Dirs["USERPROFILE"] == "" {
		return false, "user profile folders could not be resolved"
	}
	if od := os.Getenv("OneDrive"); od != "" {
		info.Dirs["OneDrive"] = filepath.Clean(od)
	}
	temp := os.TempDir()
	info.Dirs["TEMP"] = filepath.Clean(temp)
	info.Dirs["TMP"] = info.Dirs["TEMP"]
	info.Dirs["TMPDIR"] = info.Dirs["TEMP"]
	return true, ""
}

func detectVolumes() []Volume {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil
	}
	var vols []Volume
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		p, _ := windows.UTF16PtrFromString(root)
		kind := KindInternal
		switch windows.GetDriveType(p) {
		case windows.DRIVE_FIXED, windows.DRIVE_RAMDISK:
			kind = KindInternal
		case windows.DRIVE_REMOVABLE, windows.DRIVE_CDROM:
			kind = KindRemovable
		case windows.DRIVE_REMOTE:
			kind = KindNetwork
		default:
			kind = KindPseudo
		}
		vols = append(vols, Volume{Mount: root, FSType: "ntfs", Kind: kind})
	}
	return vols
}
