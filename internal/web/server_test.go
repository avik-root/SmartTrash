package web

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/avik-root/SmartTrash/internal/app"
	"github.com/avik-root/SmartTrash/internal/config"
	"github.com/avik-root/SmartTrash/internal/platform"
	"github.com/avik-root/SmartTrash/internal/testutil"
)

const testToken = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

type harness struct {
	t       *testing.T
	srv     *httptest.Server
	s       *Server
	session string // sent as X-SmartTrash-Session when set
}

// newHarness starts the web UI on a test listener with config and state in
// a temporary folder, so the user's own settings are never touched.
func newHarness(t *testing.T, cwd string) *harness {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("SMARTTRASH_CONFIG", filepath.Join(tmp, "config.toml"))
	t.Setenv("SMARTTRASH_STATE", filepath.Join(tmp, "state"))
	env, err := app.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Default(env.Info)
	cfg.General.MinSize = "0"
	env.Cfg = cfg

	ctx, cancel := context.WithCancel(context.Background())
	s := &Server{env: env, token: testToken, cwd: cwd, base: ctx, auth: newAuthState()}
	srv := httptest.NewServer(s.routes())
	u, _ := url.Parse(srv.URL)
	s.port, _ = strconv.Atoi(u.Port())
	t.Cleanup(func() {
		s.shutdown()
		cancel()
		srv.Close()
	})
	return &harness{t: t, srv: srv, s: s}
}

type reply struct {
	code int
	body map[string]any
}

func (h *harness) do(method, path, body string, edit func(*http.Request)) reply {
	h.t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, h.srv.URL+path, rd)
	if err != nil {
		h.t.Fatal(err)
	}
	req.Header.Set("X-SmartTrash-Token", testToken)
	if h.session != "" {
		req.Header.Set(sessionHeader, h.session)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", h.srv.URL)
	}
	if edit != nil {
		edit(req)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		h.t.Fatal(err)
	}
	defer res.Body.Close()
	out := reply{code: res.StatusCode, body: map[string]any{}}
	_ = json.NewDecoder(res.Body).Decode(&out.body)
	return out
}

func (h *harness) get(path string) reply { return h.do("GET", path, "", nil) }

func (h *harness) post(path string, v any) reply {
	b, _ := json.Marshal(v)
	return h.do("POST", path, string(b), nil)
}

func TestStaticFilesCarrySecurityHeaders(t *testing.T) {
	h := newHarness(t, t.TempDir())
	res, err := http.Get(h.srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("index: %d", res.StatusCode)
	}
	csp := res.Header.Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'none'", "script-src 'self'", "frame-ancestors 'none'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP %q lacks %q", csp, want)
		}
	}
	for k, v := range map[string]string{"X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY", "Cache-Control": "no-store"} {
		if got := res.Header.Get(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
	for _, p := range []string{"/app.js", "/app.css", "/favicon.svg", "/itsavik.svg"} {
		r, err := http.Get(h.srv.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != 200 {
			t.Errorf("%s: %d", p, r.StatusCode)
		}
	}
}

func TestAPIRequestsAreAuthenticated(t *testing.T) {
	h := newHarness(t, t.TempDir())
	cases := []struct {
		name string
		edit func(*http.Request)
		body string
		path string
		want int
	}{
		{"no token", func(r *http.Request) { r.Header.Del("X-SmartTrash-Token") }, "", "/api/info", 401},
		{"wrong token", func(r *http.Request) { r.Header.Set("X-SmartTrash-Token", strings.Repeat("f", 64)) }, "", "/api/info", 401},
		{"token in query is ignored", func(r *http.Request) {
			r.Header.Del("X-SmartTrash-Token")
			r.URL.RawQuery = "token=" + testToken
		}, "", "/api/info", 401},
		{"foreign Host (DNS rebinding)", func(r *http.Request) { r.Host = "attacker.example:" + strconv.Itoa(h.s.port) }, "", "/api/info", 403},
		{"cross-origin POST", func(r *http.Request) { r.Header.Set("Origin", "http://attacker.example") }, "{}", "/api/scan/cancel", 403},
		{"form POST", func(r *http.Request) { r.Header.Set("Content-Type", "application/x-www-form-urlencoded") }, "{}", "/api/scan/cancel", 415},
		{"valid", nil, "", "/api/info", 200},
	}
	for _, c := range cases {
		method := "GET"
		if c.body != "" {
			method = "POST"
		}
		if got := h.do(method, c.path, c.body, c.edit); got.code != c.want {
			t.Errorf("%s: status %d (%v), want %d", c.name, got.code, got.body, c.want)
		}
	}
	big := `{"text":"` + strings.Repeat("a", 2<<20) + `"}`
	if got := h.do("POST", "/api/consent", big, nil); got.code < 400 {
		t.Errorf("2 MB body accepted: %d", got.code)
	}
}

func TestWholeSystemScansNeedConsent(t *testing.T) {
	h := newHarness(t, t.TempDir())
	for _, body := range []map[string]any{
		{"scope": "system"},
		{"scope": "project", "path": "/"},
	} {
		got := h.post("/api/scan", body)
		if got.code != 403 || got.body["kind"] != "consent" {
			t.Errorf("scan %v without consent: %d %v", body, got.code, got.body)
		}
	}
	if got := h.post("/api/consent", map[string]any{"text": "yes"}); got.code != 400 {
		t.Errorf("wrong consent phrase accepted: %d", got.code)
	}
}

func waitForScan(t *testing.T, h *harness) reply {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		r := h.get("/api/scan?since=0")
		if r.code != 200 {
			t.Fatalf("scan status: %d %v", r.code, r.body)
		}
		if r.body["running"] == false {
			return r
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("scan did not finish")
	return reply{}
}

func TestScanCleanAndHistory(t *testing.T) {
	root := testutil.Workdir(t)
	testutil.Tree(t, root,
		"app/package.json", "app/node_modules/left-pad/index.js",
		"keep/package.json", "keep/node_modules/x/index.js", "keep/node_modules/.smarttrashkeep",
		"notes/node_modules/x/index.js", // no package.json: not offered
	)
	h := newHarness(t, root)

	if got := h.post("/api/scan", map[string]any{"scope": "project", "path": root}); got.code != 200 {
		t.Fatalf("start scan: %d %v", got.code, got.body)
	}
	res := waitForScan(t, h)
	scanID := res.body["id"]
	var target float64
	for _, raw := range res.body["items"].([]any) {
		it := raw.(map[string]any)
		p := it["path"].(string)
		switch {
		case p == filepath.Join(root, "app", "node_modules"):
			target = it["id"].(float64)
		case strings.HasPrefix(p, filepath.Join(root, "keep")), strings.HasPrefix(p, filepath.Join(root, "notes")):
			t.Errorf("offered %s", p)
		}
	}
	if target == 0 {
		t.Fatalf("app/node_modules not found in %v", res.body["items"])
	}

	// Guard rails on starting a cleanup.
	if got := h.post("/api/clean/start", map[string]any{"scan_id": 999, "ids": []float64{target}, "mode": "trash"}); got.code != 409 {
		t.Errorf("stale scan id: %d", got.code)
	}
	if got := h.post("/api/clean/start", map[string]any{"scan_id": scanID, "ids": []float64{target}, "mode": "permanent"}); got.code != 400 {
		t.Errorf("permanent without typed confirmation: %d", got.code)
	}

	// Permanent mode keeps the test away from the user's real Trash.
	start := h.post("/api/clean/start", map[string]any{"scan_id": scanID, "ids": []float64{target}, "mode": "permanent", "confirm_text": "delete"})
	if start.code != 200 {
		t.Fatalf("clean start: %d %v", start.code, start.body)
	}
	cleanID := start.body["clean_id"]
	if got := h.post("/api/scan", map[string]any{"scope": "project", "path": root}); got.code != 409 {
		t.Errorf("scan allowed during cleanup: %d", got.code)
	}
	item := h.post("/api/clean/item", map[string]any{"clean_id": cleanID, "id": target})
	if item.code != 200 {
		t.Fatalf("clean item: %d %v", item.code, item.body)
	}
	if r := item.body["results"].([]any)[0].(map[string]any); r["status"] != "done" {
		t.Fatalf("item result: %v", r)
	}
	if _, err := os.Lstat(filepath.Join(root, "app", "node_modules")); !os.IsNotExist(err) {
		t.Errorf("node_modules still exists: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(root, "app", "package.json")); err != nil {
		t.Errorf("package.json was touched: %v", err)
	}
	if got := h.post("/api/clean/item", map[string]any{"clean_id": cleanID, "id": target}); got.code != 409 {
		t.Errorf("same item cleaned twice: %d", got.code)
	}
	fin := h.post("/api/clean/finish", map[string]any{"clean_id": cleanID})
	if fin.code != 200 || fin.body["removed"] != float64(1) || fin.body["session"] == "" {
		t.Fatalf("finish: %d %v", fin.code, fin.body)
	}

	after := h.get("/api/scan?since=0")
	for _, raw := range after.body["items"].([]any) {
		if raw.(map[string]any)["id"] == target {
			t.Error("cleaned item still listed in results")
		}
	}

	hist := h.get("/api/history")
	sessions := hist.body["sessions"].([]any)
	if len(sessions) != 1 {
		t.Fatalf("history: %v", hist.body)
	}
	sid := sessions[0].(map[string]any)["id"].(string)
	if got := h.get("/api/history/items?id=" + url.QueryEscape("../"+sid)); got.code != 400 {
		t.Errorf("path-like session id: %d", got.code)
	}
	if got := h.post("/api/history/purge", map[string]any{"id": sid}); got.code != 400 {
		t.Errorf("purge without typed confirmation: %d", got.code)
	}
}

func TestReadOnlyModeRefusesCleanup(t *testing.T) {
	root := testutil.Workdir(t)
	testutil.Tree(t, root, "app/package.json", "app/node_modules/x/index.js")
	h := newHarness(t, root)
	h.post("/api/scan", map[string]any{"scope": "project", "path": root})
	res := waitForScan(t, h)
	items := res.body["items"].([]any)
	if len(items) == 0 {
		t.Fatal("nothing found")
	}
	h.s.env.Info.Mode = platform.ModeReadOnly
	h.s.env.Info.ModeReason = "test"
	got := h.post("/api/clean/start", map[string]any{"scan_id": res.body["id"], "ids": []any{items[0].(map[string]any)["id"]}, "mode": "trash"})
	if got.code != 403 {
		t.Errorf("read-only clean start: %d %v", got.code, got.body)
	}
}
