package web

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/avik-root/SmartTrash/internal/auth"
	"github.com/avik-root/SmartTrash/internal/testutil"
)

const goodPassword = "correct horse battery staple"

// withLogin turns sign-in on with a fake OS check and a controllable clock.
func withLogin(h *harness) (calls *atomic.Int32, clock *time.Time) {
	calls = &atomic.Int32{}
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	clock = &now
	h.s.login = true
	h.s.authUser = "tester"
	h.s.verify = func(_ context.Context, pw string) error {
		calls.Add(1)
		if pw == goodPassword {
			return nil
		}
		return auth.ErrWrong
	}
	h.s.auth.now = func() time.Time { return *clock }
	return calls, clock
}

func (h *harness) signIn() {
	h.t.Helper()
	r := h.post("/api/auth/login", map[string]any{"password": goodPassword})
	if r.code != 200 {
		h.t.Fatalf("sign in: %d %v", r.code, r.body)
	}
	h.session = r.body["session"].(string)
}

func TestSignInIsRequiredBeforeAnything(t *testing.T) {
	h := newHarness(t, t.TempDir())
	withLogin(h)

	for _, p := range []string{"/api/info", "/api/scan", "/api/history", "/api/settings", "/api/disks"} {
		if r := h.get(p); r.code != 401 || r.body["kind"] != "login" {
			t.Errorf("%s before sign-in: %d %v", p, r.code, r.body)
		}
	}
	if r := h.post("/api/scan", map[string]any{"scope": "home"}); r.code != 401 {
		t.Errorf("start scan before sign-in: %d", r.code)
	}
	st := h.get("/api/auth/status")
	if st.code != 200 || st.body["required"] != true || st.body["signed_in"] != false || st.body["user"] != "tester" {
		t.Fatalf("status: %d %v", st.code, st.body)
	}

	if r := h.post("/api/auth/login", map[string]any{"password": "nope"}); r.code != 403 || r.body["kind"] != "password" {
		t.Errorf("wrong password: %d %v", r.code, r.body)
	}
	for _, bad := range []string{"", "a\nb", "a\x00b"} {
		if r := h.post("/api/auth/login", map[string]any{"password": bad}); r.code != 400 {
			t.Errorf("password %q: %d %v", bad, r.code, r.body)
		}
	}

	h.signIn()
	if len(h.session) != 64 {
		t.Fatalf("session id %q", h.session)
	}
	if r := h.get("/api/info"); r.code != 200 {
		t.Fatalf("info after sign-in: %d %v", r.code, r.body)
	}
	if r := h.get("/api/auth/status"); r.body["signed_in"] != true {
		t.Errorf("status after sign-in: %v", r.body)
	}
	// The session never replaces the link token.
	if r := h.do("GET", "/api/info", "", func(r *http.Request) { r.Header.Del("X-SmartTrash-Token") }); r.code != 401 || r.body["kind"] != "auth" {
		t.Errorf("session without token: %d %v", r.code, r.body)
	}
	// A made-up session is refused.
	good := h.session
	h.session = "f" + good[1:]
	if r := h.get("/api/info"); r.code != 401 {
		t.Errorf("forged session: %d", r.code)
	}
	h.session = good

	if r := h.post("/api/auth/logout", map[string]any{}); r.code != 200 {
		t.Fatalf("logout: %d", r.code)
	}
	if r := h.get("/api/info"); r.code != 401 || r.body["kind"] != "login" {
		t.Errorf("info after sign-out: %d %v", r.code, r.body)
	}
}

func TestSessionsExpire(t *testing.T) {
	h := newHarness(t, t.TempDir())
	_, clock := withLogin(h)
	h.signIn()

	*clock = clock.Add(sessionIdle - time.Minute)
	if r := h.get("/api/info"); r.code != 200 {
		t.Fatalf("active session refused: %d", r.code)
	}
	*clock = clock.Add(sessionIdle + time.Second)
	if r := h.get("/api/info"); r.code != 401 || r.body["kind"] != "login" {
		t.Errorf("idle session still valid: %d %v", r.code, r.body)
	}

	// Activity keeps a session alive, but never past sessionMax.
	h.signIn()
	for elapsed := time.Duration(0); elapsed < sessionMax-20*time.Minute; elapsed += 20 * time.Minute {
		*clock = clock.Add(20 * time.Minute)
		if r := h.get("/api/info"); r.code != 200 {
			t.Fatalf("session dropped after %v of activity: %d", elapsed, r.code)
		}
	}
	*clock = clock.Add(25 * time.Minute)
	if r := h.get("/api/info"); r.code != 401 {
		t.Errorf("session outlived %v: %d", sessionMax, r.code)
	}
}

func TestWrongPasswordsLockSignIn(t *testing.T) {
	h := newHarness(t, t.TempDir())
	calls, clock := withLogin(h)

	for i := 1; i < lockAfter; i++ {
		r := h.post("/api/auth/login", map[string]any{"password": "guess" + strconv.Itoa(i)})
		if r.code != 403 || r.body["attempts_left"] != float64(lockAfter-i) {
			t.Fatalf("attempt %d: %d %v", i, r.code, r.body)
		}
	}
	r := h.post("/api/auth/login", map[string]any{"password": "guess5"})
	if r.code != 429 || r.body["kind"] != "locked" || r.body["retry_after"] != float64(30) {
		t.Fatalf("5th failure should lock for 30 s: %d %v", r.code, r.body)
	}
	before := calls.Load()
	if r := h.post("/api/auth/login", map[string]any{"password": goodPassword}); r.code != 429 {
		t.Errorf("correct password during lockout: %d %v", r.code, r.body)
	}
	if calls.Load() != before {
		t.Error("the OS check ran during a lockout")
	}
	if st := h.get("/api/auth/status"); st.body["locked_seconds"] != float64(30) {
		t.Errorf("status during lockout: %v", st.body)
	}

	*clock = clock.Add(31 * time.Second)
	if r := h.post("/api/auth/login", map[string]any{"password": "guess6"}); r.code != 429 || r.body["retry_after"] != float64(60) {
		t.Errorf("next failure should double the pause: %d %v", r.code, r.body)
	}
	*clock = clock.Add(61 * time.Second)
	h.signIn() // success resets the counter
	if r := h.post("/api/auth/login", map[string]any{"password": "x"}); r.body["attempts_left"] != float64(lockAfter-1) {
		t.Errorf("counter not reset after success: %v", r.body)
	}

	// The pause is capped.
	h.s.auth.fails = 40
	if _, d := h.s.auth.recordFailure(); d != lockMax {
		t.Errorf("pause after many failures = %v, want %v", d, lockMax)
	}
}

var questionRE = regexp.MustCompile(`^(\d+) × (\d+) \+ (\d+)$`)

func answerOf(t *testing.T, q any) string {
	t.Helper()
	m := questionRE.FindStringSubmatch(q.(string))
	if m == nil {
		t.Fatalf("unexpected question %v", q)
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	c, _ := strconv.Atoi(m[3])
	return strconv.Itoa(a*b + c)
}

// cautionCleanup scans a fixture with a Go vendor folder (rated caution)
// and a node_modules folder, and starts a permanent cleanup of both.
func cautionCleanup(t *testing.T, h *harness, root string) (cleanID any, vendorID, nmID float64) {
	t.Helper()
	h.s.env.Cfg.Categories.Enabled = append(h.s.env.Cfg.Categories.Enabled, "go", "javascript")
	if got := h.post("/api/scan", map[string]any{"scope": "project", "path": root}); got.code != 200 {
		t.Fatalf("start scan: %d %v", got.code, got.body)
	}
	res := waitForScan(t, h)
	for _, raw := range res.body["items"].([]any) {
		it := raw.(map[string]any)
		switch it["path"] {
		case filepath.Join(root, "gomod", "vendor"):
			vendorID = it["id"].(float64)
			if it["risk"] != "caution" {
				t.Fatalf("vendor risk %v, want caution", it["risk"])
			}
		case filepath.Join(root, "web", "node_modules"):
			nmID = it["id"].(float64)
		}
	}
	if vendorID == 0 || nmID == 0 {
		t.Fatalf("fixture items not found in %v", res.body["items"])
	}
	// Permanent mode keeps the test away from the user's real Trash.
	start := h.post("/api/clean/start", map[string]any{"scan_id": res.body["id"], "ids": []float64{vendorID, nmID}, "mode": "permanent", "confirm_text": "delete"})
	if start.code != 200 {
		t.Fatalf("clean start: %d %v", start.code, start.body)
	}
	return start.body["clean_id"], vendorID, nmID
}

func cautionFixture(t *testing.T) string {
	root := testutil.Workdir(t)
	testutil.Tree(t, root,
		"gomod/go.mod", "gomod/main.go", "gomod/vendor/modules.txt", "gomod/vendor/example.com/x/x.go",
		"web/package.json", "web/node_modules/left-pad/index.js",
	)
	return root
}

func TestCautionItemsNeedThreeChecks(t *testing.T) {
	root := cautionFixture(t)
	h := newHarness(t, root)
	withLogin(h)
	h.signIn()
	cleanID, vendor, nm := cautionCleanup(t, h, root)
	item := func(extra map[string]any) reply {
		body := map[string]any{"clean_id": cleanID, "id": vendor}
		for k, v := range extra {
			body[k] = v
		}
		return h.post("/api/clean/item", body)
	}

	// Ordinary items need no extra checks.
	if r := h.post("/api/clean/item", map[string]any{"clean_id": cleanID, "id": nm}); r.code != 200 {
		t.Fatalf("node_modules: %d %v", r.code, r.body)
	}
	if r := h.post("/api/clean/unlock", map[string]any{"clean_id": cleanID, "id": nm, "password": goodPassword}); r.code != 409 {
		t.Errorf("unlock of a handled item: %d %v", r.code, r.body)
	}

	// Without a challenge, or with a made-up one, a caution item stays.
	if r := item(nil); r.code != 403 || r.body["kind"] != "challenge" {
		t.Fatalf("caution item without checks: %d %v", r.code, r.body)
	}
	if r := item(map[string]any{"challenge": "deadbeef", "typed": "vendor", "answer": "1"}); r.code != 403 {
		t.Errorf("forged challenge: %d %v", r.code, r.body)
	}
	vendorPath := filepath.Join(root, "gomod", "vendor")
	if _, err := os.Stat(vendorPath); err != nil {
		t.Fatalf("vendor removed without checks: %v", err)
	}

	// Step 1: the password.
	if r := h.post("/api/clean/unlock", map[string]any{"clean_id": cleanID, "id": vendor, "password": "wrong"}); r.code != 403 || r.body["kind"] != "password" {
		t.Fatalf("unlock with wrong password: %d %v", r.code, r.body)
	}
	u := h.post("/api/clean/unlock", map[string]any{"clean_id": cleanID, "id": vendor, "password": goodPassword})
	if u.code != 200 || u.body["name"] != "vendor" {
		t.Fatalf("unlock: %d %v", u.code, u.body)
	}
	ch := u.body["challenge"]

	// Steps 2 and 3: the typed name and the answer, checked together.
	if r := item(map[string]any{"challenge": ch, "typed": "Vendor", "answer": answerOf(t, u.body["question"])}); r.code != 400 || r.body["kind"] != "typed" {
		t.Fatalf("wrong name: %d %v", r.code, r.body)
	}
	r := item(map[string]any{"challenge": ch, "typed": "vendor", "answer": "-1"})
	if r.code != 400 || r.body["kind"] != "answer" || r.body["tries_left"] != float64(1) {
		t.Fatalf("wrong answer: %d %v", r.code, r.body)
	}
	if _, err := os.Stat(vendorPath); err != nil {
		t.Fatalf("vendor removed after wrong answers: %v", err)
	}
	ok := item(map[string]any{"challenge": ch, "typed": " vendor ", "answer": answerOf(t, r.body["question"])})
	if ok.code != 200 {
		t.Fatalf("all three checks passed but removal failed: %d %v", ok.code, ok.body)
	}
	if _, err := os.Stat(vendorPath); !os.IsNotExist(err) {
		t.Errorf("vendor still exists after confirmed removal: %v", err)
	}
	// A challenge is single-use.
	if r := item(map[string]any{"challenge": ch, "typed": "vendor", "answer": "0"}); r.code != 409 {
		t.Errorf("reused challenge: %d %v", r.code, r.body)
	}
}

func TestCautionChallengeRunsOutAndExpires(t *testing.T) {
	root := cautionFixture(t)
	h := newHarness(t, root)
	_, clock := withLogin(h)
	h.signIn()
	cleanID, vendor, _ := cautionCleanup(t, h, root)
	unlock := func() map[string]any {
		u := h.post("/api/clean/unlock", map[string]any{"clean_id": cleanID, "id": vendor, "password": goodPassword})
		if u.code != 200 {
			t.Fatalf("unlock: %d %v", u.code, u.body)
		}
		return u.body
	}
	try := func(ch any, answer string) reply {
		return h.post("/api/clean/item", map[string]any{"clean_id": cleanID, "id": vendor, "challenge": ch, "typed": "vendor", "answer": answer})
	}

	u := unlock()
	try(u["challenge"], "-1")
	try(u["challenge"], "-1")
	if r := try(u["challenge"], "-1"); r.code != 403 || r.body["kind"] != "challenge" {
		t.Fatalf("third wrong answer should end the challenge: %d %v", r.code, r.body)
	}
	if r := try(u["challenge"], answerOf(t, u["question"])); r.code != 403 {
		t.Errorf("challenge usable after running out: %d %v", r.code, r.body)
	}

	u = unlock()
	*clock = clock.Add(challengeTTL + time.Second)
	if r := try(u["challenge"], answerOf(t, u["question"])); r.code != 403 || r.body["kind"] != "challenge" {
		t.Errorf("expired challenge accepted: %d %v", r.code, r.body)
	}

	// Skipping a caution item never needs the checks.
	if r := h.post("/api/clean/skip", map[string]any{"clean_id": cleanID, "id": vendor}); r.code != 200 {
		t.Errorf("skip caution item: %d %v", r.code, r.body)
	}
}

func TestCautionItemsNeedPasswordCheckEvenWithoutSignIn(t *testing.T) {
	root := cautionFixture(t)
	h := newHarness(t, root) // sign-in off, as with --no-login
	cleanID, vendor, _ := cautionCleanup(t, h, root)
	if r := h.post("/api/clean/item", map[string]any{"clean_id": cleanID, "id": vendor}); r.code != 403 || r.body["kind"] != "challenge" {
		t.Errorf("caution item without checks under --no-login: %d %v", r.code, r.body)
	}
	// No way to verify passwords here: the web UI refuses, pointing to the TUI.
	if r := h.post("/api/clean/unlock", map[string]any{"clean_id": cleanID, "id": vendor, "password": goodPassword}); r.code != 403 || r.body["kind"] != "noauth" {
		t.Errorf("unlock without a password checker: %d %v", r.code, r.body)
	}
}
