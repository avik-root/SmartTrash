// Package platform identifies the host operating system and the locations
// SmartTrash needs to know about. Detection runs before any rule is loaded or
// any path is scanned: its result selects the protection table, the global
// cache paths and the trash backend.
package platform

import (
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Mode says whether SmartTrash may delete anything on this host.
type Mode int

const (
	// ModeFull allows cleaning: the OS was identified and verified.
	ModeFull Mode = iota
	// ModeReadOnly allows scanning and reporting only.
	ModeReadOnly
)

func (m Mode) String() string {
	if m == ModeFull {
		return "full"
	}
	return "read-only"
}

// Volume kinds.
const (
	KindInternal  = "internal"
	KindRemovable = "removable"
	KindNetwork   = "network"
	KindPseudo    = "pseudo"
)

// Volume is a mounted filesystem.
type Volume struct {
	Mount  string `json:"mount"`
	FSType string `json:"fs"`
	Kind   string `json:"kind"`
}

// Info is everything SmartTrash learned about the host.
type Info struct {
	OS         string            `json:"os"`
	OSName     string            `json:"os_name"`
	Version    string            `json:"version"`
	Arch       string            `json:"arch"`
	Distro     string            `json:"distro,omitempty"`
	DistroName string            `json:"distro_name,omitempty"`
	Home       string            `json:"home"`
	Username   string            `json:"username"`
	UID        int               `json:"uid"`
	Elevated   bool              `json:"elevated"`
	SudoUser   string            `json:"sudo_user,omitempty"`
	WSL        bool              `json:"wsl"`
	Container  bool              `json:"container"`
	FDA        *bool             `json:"full_disk_access,omitempty"`
	Mode       Mode              `json:"-"`
	ModeName   string            `json:"mode"`
	ModeReason string            `json:"mode_reason,omitempty"`
	Volumes    []Volume          `json:"volumes"`
	Toolchains []string          `json:"toolchains"`
	Dirs       map[string]string `json:"dirs"`
	GitPath    string            `json:"git,omitempty"`
}

// Detect identifies the running system. It never fails: anything it cannot
// verify downgrades the result to ModeReadOnly.
func Detect() Info {
	info := Info{
		OS:   runtime.GOOS,
		Arch: runtime.GOARCH,
		Dirs: map[string]string{},
		UID:  -1,
	}
	if home, err := os.UserHomeDir(); err == nil {
		info.Home = filepath.Clean(home)
	}
	if u, err := user.Current(); err == nil {
		info.Username = u.Username
		if i := strings.LastIndexAny(info.Username, `\/`); i >= 0 {
			info.Username = info.Username[i+1:]
		}
	}
	info.Dirs["HOME"] = info.Home
	info.Dirs["USER"] = info.Username

	verified, reason := detectOS(&info) // per-OS file
	info.Volumes = detectVolumes()
	sort.Slice(info.Volumes, func(i, j int) bool { return info.Volumes[i].Mount < info.Volumes[j].Mount })
	info.Toolchains = detectToolchains(info)
	if p, err := exec.LookPath("git"); err == nil {
		info.GitPath = p
	}

	switch {
	case !verified:
		info.Mode, info.ModeReason = ModeReadOnly, reason
	case info.Home == "" || !isDir(info.Home):
		info.Mode, info.ModeReason = ModeReadOnly, "home directory could not be resolved"
	default:
		info.Mode = ModeFull
	}
	info.ModeName = info.Mode.String()
	return info
}

// Expand replaces ~, $VAR, ${VAR} and %VAR% using the detected directories
// first and the process environment second. It returns "" when a variable
// cannot be resolved, so callers never act on a half-expanded path.
func (i Info) Expand(p string) string {
	if p == "" {
		return ""
	}
	if p == "~" {
		return i.Home
	}
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		p = filepath.Join(i.Home, p[2:])
	}
	ok := true
	lookup := func(name string) string {
		if v, found := i.Dirs[name]; found && v != "" {
			return v
		}
		if v := os.Getenv(name); v != "" {
			return v
		}
		ok = false
		return ""
	}
	// %VAR% (Windows style)
	for {
		start := strings.Index(p, "%")
		if start < 0 {
			break
		}
		end := strings.Index(p[start+1:], "%")
		if end < 0 {
			break
		}
		name := p[start+1 : start+1+end]
		p = p[:start] + lookup(name) + p[start+2+end:]
	}
	p = os.Expand(p, lookup)
	if !ok {
		return ""
	}
	return filepath.Clean(filepath.FromSlash(p))
}

// Pretty shortens a path for display by replacing the home prefix with ~.
func (i Info) Pretty(p string) string {
	if i.Home != "" && (p == i.Home || strings.HasPrefix(p, i.Home+string(filepath.Separator))) {
		return "~" + p[len(i.Home):]
	}
	return p
}

// VolumeFor returns the volume whose mount point is the longest prefix of p.
func (i Info) VolumeFor(p string) (Volume, bool) {
	best := -1
	for idx, v := range i.Volumes {
		m := v.Mount
		if p == m || strings.HasPrefix(p, strings.TrimSuffix(m, string(filepath.Separator))+string(filepath.Separator)) {
			if best < 0 || len(m) > len(i.Volumes[best].Mount) {
				best = idx
			}
		}
	}
	if best < 0 {
		return Volume{}, false
	}
	return i.Volumes[best], true
}

// IsMountPoint reports whether p is exactly a mount point.
func (i Info) IsMountPoint(p string) bool {
	for _, v := range i.Volumes {
		if samePath(i.OS, v.Mount, p) {
			return true
		}
	}
	return false
}

// CaseInsensitive reports whether path comparisons should ignore case.
func (i Info) CaseInsensitive() bool { return i.OS == "darwin" || i.OS == "windows" }

func samePath(goos, a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if goos == "darwin" || goos == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

var toolchainBins = []struct{ name, bin string }{
	{"node", "node"}, {"npm", "npm"}, {"pnpm", "pnpm"}, {"yarn", "yarn"}, {"bun", "bun"}, {"deno", "deno"},
	{"go", "go"}, {"rust", "cargo"}, {"python", "python3"}, {"uv", "uv"}, {"poetry", "poetry"}, {"conda", "conda"},
	{"java", "java"}, {"gradle", "gradle"}, {"maven", "mvn"}, {"dotnet", "dotnet"},
	{"xcode", "xcodebuild"}, {"swift", "swift"}, {"cocoapods", "pod"}, {"flutter", "flutter"}, {"dart", "dart"},
	{"ruby", "ruby"}, {"php", "php"}, {"composer", "composer"}, {"elixir", "mix"}, {"haskell", "stack"},
	{"zig", "zig"}, {"cmake", "cmake"}, {"terraform", "terraform"}, {"docker", "docker"}, {"homebrew", "brew"},
	{"bazel", "bazel"},
}

func detectToolchains(info Info) []string {
	var found []string
	for _, t := range toolchainBins {
		if _, err := exec.LookPath(t.bin); err == nil {
			found = append(found, t.name)
		}
	}
	// Cache folders reveal ecosystems even when the binary is not on PATH.
	hints := map[string][]string{
		"node":   {"~/.npm"},
		"go":     {"~/go/pkg/mod"},
		"rust":   {"~/.cargo"},
		"gradle": {"~/.gradle"},
		"maven":  {"~/.m2"},
		"xcode":  {"~/Library/Developer/Xcode"},
	}
	have := map[string]bool{}
	for _, f := range found {
		have[f] = true
	}
	for name, paths := range hints {
		if have[name] {
			continue
		}
		for _, p := range paths {
			if e := info.Expand(p); e != "" && exists(e) {
				found = append(found, name)
				break
			}
		}
	}
	sort.Strings(found)
	return found
}
