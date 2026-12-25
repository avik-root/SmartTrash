package app

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/avik-root/SmartTrash/internal/platform"
)

func testEnv(t *testing.T) (*Env, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(root, "people", "dev")
	if err := os.MkdirAll(filepath.Join(home, "code", "app"), 0o755); err != nil {
		t.Fatal(err)
	}
	info := platform.Info{OS: runtime.GOOS, Home: home, Volumes: []platform.Volume{
		{Mount: filepath.Join(root, "mnt", "usb"), Kind: platform.KindRemovable},
		{Mount: filepath.Join(root, "proc"), Kind: platform.KindPseudo},
	}}
	return &Env{Info: info}, root
}

func TestIsWideRoot(t *testing.T) {
	env, root := testEnv(t)
	home := env.Info.Home
	fsRoot := filepath.VolumeName(root) + string(filepath.Separator)
	cases := []struct {
		path string
		want bool
	}{
		{fsRoot, true},
		{filepath.Dir(home), true},               // like /Users or /home
		{filepath.Dir(filepath.Dir(home)), true}, // further ancestors too
		{filepath.Join(root, "mnt", "usb"), true},
		{filepath.Join(root, "proc"), false}, // pseudo filesystems are not drives
		{home, false},
		{filepath.Join(home, "code"), false},
		{filepath.Join(home, "code", "app"), false},
		{filepath.Join(root, "mnt"), false},
	}
	for _, c := range cases {
		if got := env.IsWideRoot(c.path); got != c.want {
			t.Errorf("IsWideRoot(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func TestWideFolderNeedsConsent(t *testing.T) {
	env, root := testEnv(t)
	fsRoot := filepath.VolumeName(root) + string(filepath.Separator)
	for _, scope := range []string{"project", "roots"} {
		for _, p := range []string{fsRoot, filepath.Dir(env.Info.Home)} {
			_, err := env.Roots(Request{Scope: scope, Paths: []string{p}})
			if !errors.Is(err, ErrConsent) {
				t.Errorf("%s scan of %s without consent: err = %v, want ErrConsent", scope, p, err)
			}
		}
	}
	project := filepath.Join(env.Info.Home, "code")
	if got, err := env.Roots(Request{Scope: "project", Paths: []string{project}}); err != nil || len(got) != 1 || got[0] != project {
		t.Errorf("project folder: got %v, %v", got, err)
	}

	cfg := env.Config()
	cfg.Permissions.SystemScan = true
	env.Cfg = cfg
	if _, err := env.Roots(Request{Scope: "project", Paths: []string{fsRoot}}); err != nil {
		t.Errorf("with consent, scanning %s should be allowed: %v", fsRoot, err)
	}
}
