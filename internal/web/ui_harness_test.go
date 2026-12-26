package web

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"testing"

	"github.com/avik-root/SmartTrash/internal/app"
	"github.com/avik-root/SmartTrash/internal/auth"
	"github.com/avik-root/SmartTrash/internal/config"
	"github.com/avik-root/SmartTrash/internal/testutil"
)

// TestUIHarness serves the web UI over a fixture workspace for browser
// tests, with sign-in on and a fake password check (the password is
// goodPassword). It runs only when SMARTTRASH_UI_HARNESS is set, prints the
// link, and serves until interrupted:
//
//	SMARTTRASH_UI_HARNESS=1 go test -run TestUIHarness -timeout 0 ./internal/web
//
// SMARTTRASH_UI_NOLOGIN=1 starts it as with --no-login.
func TestUIHarness(t *testing.T) {
	if os.Getenv("SMARTTRASH_UI_HARNESS") == "" {
		t.Skip("set SMARTTRASH_UI_HARNESS=1 to serve the UI for browser tests")
	}
	root := testutil.Workdir(t)
	files := map[string]int{
		"shop-api/package.json": 40, "shop-api/node_modules/express/index.js": 9 << 20, "shop-api/node_modules/lodash/lodash.js": 5 << 20,
		"shop-api/dist/main.js":   2 << 20,
		"storefront/package.json": 40, "storefront/node_modules/react/index.js": 14 << 20, "storefront/.next/cache/a.bin": 6 << 20,
		"ml-notebooks/requirements.txt": 30, "ml-notebooks/.venv/pyvenv.cfg": 100, "ml-notebooks/.venv/lib/torch.so": 22 << 20,
		"ml-notebooks/__pycache__/a.cpython-312.pyc": 1 << 20,
		"payments/go.mod": 30, "payments/main.go": 30, "payments/vendor/modules.txt": 50, "payments/vendor/example.com/x/x.go": 7 << 20,
		"engine/Cargo.toml": 30, "engine/target/CACHEDIR.TAG": 50, "engine/target/debug/engine": 18 << 20,
	}
	for name, size := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(strings.Repeat("x", size)), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	tmp := t.TempDir()
	t.Setenv("SMARTTRASH_CONFIG", filepath.Join(tmp, "config.toml"))
	t.Setenv("SMARTTRASH_STATE", filepath.Join(tmp, "state"))
	env, err := app.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Default(env.Info)
	cfg.General.MinSize = "0"
	cfg.General.DeleteMode = "permanent" // never touch the real Trash
	cfg.Scope.Roots = []string{root}
	cfg.Categories.Enabled = append(cfg.Categories.Enabled, "javascript", "python", "go", "rust")
	if err := config.Save(env.CfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	if env, err = app.Load(); err != nil {
		t.Fatal(err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	s := &Server{env: env, token: testToken, port: ln.Addr().(*net.TCPAddr).Port, cwd: root, base: ctx,
		login: os.Getenv("SMARTTRASH_UI_NOLOGIN") == "", auth: newAuthState(), authUser: "tester", authMethod: "a test password check"}
	s.verify = func(_ context.Context, pw string) error {
		if pw == goodPassword {
			return nil
		}
		return auth.ErrWrong
	}
	srv := &http.Server{Handler: s.routes()}
	go func() { <-ctx.Done(); s.shutdown(); _ = srv.Close() }()
	fmt.Printf("UI_HARNESS http://127.0.0.1:%d/#token=%s ROOT=%s\n", s.port, testToken, root)
	_ = srv.Serve(ln)
}
