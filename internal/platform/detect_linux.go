//go:build linux

package platform

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

func detectOS(info *Info) (bool, string) {
	info.OSName = "Linux"
	info.UID = os.Geteuid()
	info.Elevated = info.UID == 0
	info.SudoUser = os.Getenv("SUDO_USER")

	rel := parseOSRelease("/etc/os-release")
	if rel == nil {
		rel = parseOSRelease("/usr/lib/os-release")
	}
	if rel == nil {
		return false, "neither /etc/os-release nor /usr/lib/os-release could be read"
	}
	info.Distro = rel["ID"]
	info.DistroName = rel["PRETTY_NAME"]
	info.Version = rel["VERSION_ID"]
	if info.Distro == "" {
		return false, "os-release has no ID"
	}

	if b, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil && strings.Contains(strings.ToLower(string(b)), "microsoft") {
		info.WSL = true
	}
	if os.Getenv("WSL_DISTRO_NAME") != "" {
		info.WSL = true
	}
	if exists("/.dockerenv") || exists("/run/.containerenv") {
		info.Container = true
	}

	info.Dirs["XDG_CACHE_HOME"] = envOr("XDG_CACHE_HOME", filepath.Join(info.Home, ".cache"))
	info.Dirs["XDG_DATA_HOME"] = envOr("XDG_DATA_HOME", filepath.Join(info.Home, ".local", "share"))
	info.Dirs["XDG_CONFIG_HOME"] = envOr("XDG_CONFIG_HOME", filepath.Join(info.Home, ".config"))
	info.Dirs["XDG_STATE_HOME"] = envOr("XDG_STATE_HOME", filepath.Join(info.Home, ".local", "state"))
	tmp := os.Getenv("TMPDIR")
	if tmp == "" {
		tmp = "/tmp"
	}
	info.Dirs["TMPDIR"] = filepath.Clean(tmp)
	info.Dirs["TEMP"] = info.Dirs["TMPDIR"]
	return true, ""
}

func parseOSRelease(path string) map[string]string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		out[k] = strings.Trim(v, `"'`)
	}
	return out
}

var pseudoFS = map[string]bool{
	"proc": true, "sysfs": true, "devtmpfs": true, "devpts": true, "tmpfs": true, "cgroup": true, "cgroup2": true,
	"securityfs": true, "debugfs": true, "tracefs": true, "pstore": true, "bpf": true, "mqueue": true,
	"hugetlbfs": true, "configfs": true, "fusectl": true, "autofs": true, "binfmt_misc": true, "rpc_pipefs": true,
	"nsfs": true, "overlay": true, "squashfs": true, "efivarfs": true, "ramfs": true, "selinuxfs": true,
	"fuse.gvfsd-fuse": true, "fuse.portal": true, "fuse.lxcfs": true,
}

var networkFS = map[string]bool{
	"nfs": true, "nfs4": true, "cifs": true, "smb3": true, "smbfs": true, "fuse.sshfs": true, "9p": true,
	"drvfs": true, "ceph": true, "glusterfs": true, "afs": true, "fuse.rclone": true, "davfs": true,
}

func detectVolumes() []Volume {
	f, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return []Volume{{Mount: "/", FSType: "unknown", Kind: KindInternal}}
	}
	defer f.Close()
	var vols []Volume
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		sep := -1
		for i, fld := range fields {
			if fld == "-" {
				sep = i
				break
			}
		}
		if sep < 0 || len(fields) < 5 || sep+1 >= len(fields) {
			continue
		}
		mount := unescapeMount(fields[4])
		fstype := fields[sep+1]
		if seen[mount] {
			continue
		}
		seen[mount] = true
		kind := KindInternal
		switch {
		case pseudoFS[fstype]:
			kind = KindPseudo
		case networkFS[fstype]:
			kind = KindNetwork
		case strings.HasPrefix(mount, "/media/") || strings.HasPrefix(mount, "/run/media/"):
			kind = KindRemovable
		}
		vols = append(vols, Volume{Mount: mount, FSType: fstype, Kind: kind})
	}
	return vols
}

// unescapeMount decodes the octal escapes (\040 for space) used in mountinfo.
func unescapeMount(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			v := 0
			okOct := true
			for j := 1; j <= 3; j++ {
				c := s[i+j]
				if c < '0' || c > '7' {
					okOct = false
					break
				}
				v = v*8 + int(c-'0')
			}
			if okOct {
				b.WriteByte(byte(v))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return filepath.Clean(v)
	}
	return def
}
