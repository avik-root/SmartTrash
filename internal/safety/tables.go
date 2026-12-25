package safety

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/avik-root/SmartTrash/internal/platform"
)

// The built-in protection tables are Go code on purpose: they are compiled
// into the binary and cannot be edited or weakened through configuration.

func builtinPatterns() []Entry {
	names := map[string]string{
		".git":                      "version-control repository data",
		".hg":                       "version-control repository data",
		".svn":                      "version-control repository data",
		".Spotlight-V100":           "Spotlight index",
		".fseventsd":                "filesystem event log",
		".DocumentRevisions-V100":   "document version store",
		".TemporaryItems":           "system temporary items",
		".Trashes":                  "volume trash",
		".MobileBackups":            "Time Machine local backups",
		"Backups.backupdb":          "Time Machine backups",
		"System Volume Information": "Windows system volume data",
		"$Recycle.Bin":              "Windows Recycle Bin",
		"lost+found":                "filesystem recovery folder",
	}
	var out []Entry
	for n, r := range names {
		out = append(out, Entry{Path: n, Tier: Tier0, Reason: r})
	}
	return out
}

func builtinTable(info platform.Info, includeCloud bool) []Entry {
	var out []Entry
	add := func(t Tier, reason string, paths ...string) {
		for _, p := range paths {
			if e := info.Expand(p); e != "" {
				out = append(out, Entry{Path: e, Tier: t, Reason: reason})
			}
		}
	}
	home := info.Home

	// ---- All platforms -------------------------------------------------
	add(Tier0, "credentials and keys",
		"~/.ssh", "~/.gnupg", "~/.aws", "~/.azure", "~/.kube", "~/.docker", "~/.password-store",
		"~/.config/gcloud", "~/.config/gh", "~/.netrc", "~/.git-credentials", "~/.npmrc", "~/.pypirc")
	add(Tier1, "toolchain installation", "~/go", "~/miniconda3", "~/anaconda3", "~/miniforge3", "~/sdk", "~/flutter")
	add(Tier2, "your home folder", "~")
	add(Tier2, "personal folder", "~/Desktop", "~/Documents", "~/Downloads", "~/Pictures", "~/Music", "~/Public")
	cloud := []string{"~/Dropbox", "~/OneDrive", "~/Google Drive", "~/iCloud Drive", "~/Box", "~/pCloud Drive", "~/MEGA"}
	if includeCloud {
		add(Tier2, "cloud-synced folder", cloud...)
	} else {
		add(Tier0, "cloud-synced folder (deletions would sync to your other devices)", cloud...)
	}

	switch info.OS {
	case "darwin":
		add(Tier0, "macOS system",
			"/System", "/bin", "/sbin", "/usr", "/cores", "/dev", "/Network",
			"/private/etc", "/private/var/db", "/private/var/root", "/private/var/vm", "/private/var/log",
			"/private/var/audit", "/private/var/protected", "/private/var/select", "/private/var/run")
		add(Tier0, "installed software", "/opt", "/Applications", "/Library", "~/Applications")
		add(Tier0, "sandboxed app data (reading triggers privacy prompts)",
			"~/Library/Containers", "~/Library/Group Containers", "~/Library/Daemon Containers")
		add(Tier0, "iCloud / cloud storage", "~/Library/Mobile Documents", "~/Library/CloudStorage")
		add(Tier0, "private user data",
			"~/Library/Keychains", "~/Library/Mail", "~/Library/Messages", "~/Library/Safari",
			"~/Library/Cookies", "~/Library/Accounts", "~/Library/Calendars", "~/Library/Photos",
			"~/Library/Preferences", "~/Library/HomeKit", "~/Library/IdentityServices")
		add(Tier0, "your Trash (emptied only by you)", "~/.Trash")
		add(Tier0, "Time Machine", "/Volumes/com.apple.TimeMachine.localsnapshots", "/Volumes/.timemachine")
		add(Tier1, "user Library (only known caches inside may be removed)", "~/Library")
		add(Tier1, "system private area (only temp files inside may be removed)", "/private")
		add(Tier2, "filesystem root", "/")
		add(Tier2, "users folder", "/Users", "/Users/Shared")
		add(Tier2, "volumes folder", "/Volumes")
		add(Tier2, "personal folder", "~/Movies")
		out = append(out, otherUsers(info, "/Users", "Shared", "Guest")...)

	case "linux":
		add(Tier0, "Linux system",
			"/bin", "/boot", "/dev", "/etc", "/lib", "/lib32", "/lib64", "/libx32", "/proc", "/root",
			"/run", "/sbin", "/srv", "/sys", "/usr", "/var", "/efi")
		add(Tier0, "installed software", "/opt", "/snap", "/nix", "/gnu", "/ostree", "/sysroot", "/app", "/flatpak")
		add(Tier0, "app sandboxes", "~/snap", "~/.var/app", "~/.local/share/flatpak")
		add(Tier0, "keyrings", "~/.local/share/keyrings")
		add(Tier0, "your Trash (emptied only by you)", "~/.local/share/Trash")
		add(Tier1, "shared temp folder (only stale temp files may be removed)", "/tmp")
		add(Tier2, "filesystem root", "/")
		add(Tier2, "homes folder", "/home")
		add(Tier2, "mount folder", "/mnt", "/media")
		add(Tier2, "personal folder", "~/Videos", "~/Templates")
		out = append(out, otherUsers(info, "/home")...)
		if info.WSL {
			out = append(out, wslWindowsTable(info)...)
		}

	case "windows":
		add(Tier0, "Windows system", "%SystemRoot%")
		add(Tier0, "installed software", "%ProgramFiles%", "%ProgramFiles(x86)%", "%ProgramW6432%", "%ProgramData%")
		add(Tier1, "app data (only known caches inside may be removed)", "%APPDATA%", "%LOCALAPPDATA%", "~/AppData")
		add(Tier1, "package manager installs", "~/scoop")
		if od := info.Dirs["OneDrive"]; od != "" {
			if includeCloud {
				add(Tier2, "OneDrive folder", od)
			} else {
				add(Tier0, "OneDrive folder (deletions would sync to your other devices)", od)
			}
		}
		add(Tier2, "personal folder", "~/Videos")
		for _, v := range info.Volumes {
			root := v.Mount
			for _, n := range []string{
				"$Recycle.Bin", "System Volume Information", "Recovery", "Boot", "EFI", "$WinREAgent",
				"$Windows.~BT", "$Windows.~WS", "Windows.old", "PerfLogs", "Config.Msi",
				"Documents and Settings", "MSOCache", "$SysReset", "$GetCurrent",
				"pagefile.sys", "hiberfil.sys", "swapfile.sys", "bootmgr", "BOOTNXT", "DumpStack.log", "DumpStack.log.tmp",
			} {
				out = append(out, Entry{Path: filepath.Join(root, n), Tier: Tier0, Reason: "Windows system file"})
			}
			out = append(out, Entry{Path: root, Tier: Tier2, Reason: "drive root"})
		}
		if home != "" {
			usersDir := filepath.Dir(home)
			out = append(out, Entry{Path: usersDir, Tier: Tier2, Reason: "users folder"})
			for _, n := range []string{"Default", "Default User", "Public", "All Users"} {
				out = append(out, Entry{Path: filepath.Join(usersDir, n), Tier: Tier0, Reason: "Windows profile template"})
			}
			out = append(out, otherUsers(info, usersDir, "Default", "Default User", "Public", "All Users", "desktop.ini")...)
		}
	}
	return out
}

// otherUsers marks every other account's home as forbidden.
func otherUsers(info platform.Info, parent string, skip ...string) []Entry {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return nil
	}
	var out []Entry
	for _, e := range entries {
		name := e.Name()
		full := filepath.Join(parent, name)
		if strings.EqualFold(full, info.Home) || strings.HasPrefix(name, ".") {
			continue
		}
		skipped := false
		for _, s := range skip {
			if strings.EqualFold(name, s) {
				skipped = true
			}
		}
		if skipped {
			continue
		}
		out = append(out, Entry{Path: full, Tier: Tier0, Reason: "another user's home folder"})
	}
	return out
}

// wslWindowsTable maps the Windows protections onto /mnt/<drive> in WSL.
func wslWindowsTable(info platform.Info) []Entry {
	entries, err := os.ReadDir("/mnt")
	if err != nil {
		return nil
	}
	var out []Entry
	for _, e := range entries {
		if len(e.Name()) != 1 {
			continue
		}
		root := filepath.Join("/mnt", e.Name())
		out = append(out, Entry{Path: root, Tier: Tier2, Reason: "Windows drive (WSL)"})
		for _, n := range []string{"Windows", "Program Files", "Program Files (x86)", "ProgramData", "$Recycle.Bin",
			"System Volume Information", "Recovery", "Boot", "pagefile.sys", "hiberfil.sys", "swapfile.sys"} {
			out = append(out, Entry{Path: filepath.Join(root, n), Tier: Tier0, Reason: "Windows system (via WSL)"})
		}
		out = append(out, Entry{Path: filepath.Join(root, "Users"), Tier: Tier2, Reason: "Windows users folder (via WSL)"})
	}
	return out
}
