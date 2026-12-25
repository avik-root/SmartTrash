//go:build darwin

package platform

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/sys/unix"
)

var plistVersion = regexp.MustCompile(`<key>ProductVersion</key>\s*<string>([^<]+)</string>`)

func detectOS(info *Info) (bool, string) {
	info.OSName = "macOS"
	info.UID = os.Geteuid()
	info.Elevated = info.UID == 0
	info.SudoUser = os.Getenv("SUDO_USER")

	data, err := os.ReadFile("/System/Library/CoreServices/SystemVersion.plist")
	if err != nil {
		return false, "macOS system version file not readable"
	}
	m := plistVersion.FindSubmatch(data)
	if m == nil {
		return false, "macOS system version not recognised"
	}
	info.Version = string(m[1])

	tmp := os.Getenv("TMPDIR")
	if tmp == "" {
		tmp = os.TempDir()
	}
	info.Dirs["TMPDIR"] = filepath.Clean(tmp)
	info.Dirs["TEMP"] = info.Dirs["TMPDIR"]
	info.Dirs["XDG_CACHE_HOME"] = envOr("XDG_CACHE_HOME", filepath.Join(info.Home, ".cache"))
	info.Dirs["XDG_DATA_HOME"] = envOr("XDG_DATA_HOME", filepath.Join(info.Home, ".local", "share"))
	info.Dirs["XDG_CONFIG_HOME"] = envOr("XDG_CONFIG_HOME", filepath.Join(info.Home, ".config"))

	// Full Disk Access probe: reading a TCC-protected folder fails with EPERM
	// when the terminal has not been granted access.
	fda := true
	if _, err := os.ReadDir(filepath.Join(info.Home, "Library", "Safari")); err != nil && os.IsPermission(err) {
		fda = false
	}
	info.FDA = &fda
	return true, ""
}

func detectVolumes() []Volume {
	n, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil || n <= 0 {
		return []Volume{{Mount: "/", FSType: "apfs", Kind: KindInternal}}
	}
	buf := make([]unix.Statfs_t, n)
	n, err = unix.Getfsstat(buf, unix.MNT_NOWAIT)
	if err != nil {
		return []Volume{{Mount: "/", FSType: "apfs", Kind: KindInternal}}
	}
	var vols []Volume
	for _, s := range buf[:n] {
		mount := cstr(s.Mntonname[:])
		fstype := cstr(s.Fstypename[:])
		kind := KindInternal
		switch {
		case fstype == "devfs" || fstype == "autofs" || fstype == "nullfs" || fstype == "lifs":
			kind = KindPseudo
		case s.Flags&unix.MNT_LOCAL == 0:
			kind = KindNetwork
		case s.Flags&unix.MNT_DONTBROWSE != 0 && mount != "/":
			kind = KindPseudo // hidden system volumes: VM, Preboot, Update, xarts…
		case strings.HasPrefix(mount, "/Volumes/"):
			kind = KindRemovable
		}
		vols = append(vols, Volume{Mount: mount, FSType: fstype, Kind: kind})
	}
	return vols
}

func cstr(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return filepath.Clean(v)
	}
	return def
}
