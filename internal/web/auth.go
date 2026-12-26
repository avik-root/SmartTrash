package web

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/avik-root/SmartTrash/internal/auth"
	"github.com/avik-root/SmartTrash/internal/rules"
	"github.com/avik-root/SmartTrash/internal/scanner"
)

// Sign-in and the high-risk checks.
//
// Signing in exchanges the account password, verified by the OS, for a
// random session ID that the page sends in X-SmartTrash-Session. Only a
// SHA-256 hash of the ID is kept. Sessions end after sessionIdle without a
// request, after sessionMax in total, on sign-out, or when the server stops.
//
// Removing an item rated caution needs three checks, all enforced here:
// the password again (POST /api/clean/unlock), which issues a single-use
// challenge bound to that one item; then the item's exact name and the
// answer to an arithmetic question, sent with POST /api/clean/item.
//
// Wrong passwords, at sign-in or unlock, share one limiter: after
// lockAfter failures, attempts pause for lockBase, doubling with each
// further failure up to lockMax.

const (
	sessionIdle      = 30 * time.Minute
	sessionMax       = 12 * time.Hour
	challengeTTL     = 5 * time.Minute
	challengeTries   = 3
	lockAfter        = 5
	lockBase         = 30 * time.Second
	lockMax          = 15 * time.Minute
	maxSessions      = 16
	sessionHeader    = "X-SmartTrash-Session"
	verifyErrMessage = "SmartTrash could not check your password"
)

// verifyFunc checks the account password; tests replace it.
type verifyFunc func(ctx context.Context, password string) error

type session struct {
	created, last time.Time
}

type challenge struct {
	cleanID, itemID int
	name            string
	question        string
	answer          int
	tries           int
	expires         time.Time
}

type authState struct {
	mu         sync.Mutex
	sessions   map[[32]byte]*session
	challenges map[string]*challenge
	fails      int
	lockedTill time.Time
	verifyMu   sync.Mutex // one password check at a time
	now        func() time.Time
}

func newAuthState() *authState {
	return &authState{sessions: map[[32]byte]*session{}, challenges: map[string]*challenge{}, now: time.Now}
}

func hashID(id string) [32]byte { return sha256.Sum256([]byte(id)) }

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// sessionOK reports whether r carries a live session and refreshes it.
func (a *authState) sessionOK(r *http.Request) bool {
	id := r.Header.Get(sessionHeader)
	if len(id) != 64 {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	k := hashID(id)
	s := a.sessions[k]
	if s == nil {
		return false
	}
	now := a.now()
	if now.Sub(s.last) > sessionIdle || now.Sub(s.created) > sessionMax {
		delete(a.sessions, k)
		return false
	}
	s.last = now
	return true
}

func (a *authState) newSession() (string, error) {
	id, err := randomHex(32)
	if err != nil {
		return "", err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	for k, s := range a.sessions { // drop expired sessions; cap the rest
		if now.Sub(s.last) > sessionIdle || now.Sub(s.created) > sessionMax {
			delete(a.sessions, k)
		}
	}
	if len(a.sessions) >= maxSessions {
		var oldest [32]byte
		var t time.Time
		for k, s := range a.sessions {
			if t.IsZero() || s.last.Before(t) {
				oldest, t = k, s.last
			}
		}
		delete(a.sessions, oldest)
	}
	a.sessions[hashID(id)] = &session{created: now, last: now}
	return id, nil
}

func (a *authState) endSession(r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.sessions, hashID(r.Header.Get(sessionHeader)))
}

// lockedFor is how long password attempts are still paused.
func (a *authState) lockedFor() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	if d := a.lockedTill.Sub(a.now()); d > 0 {
		return d
	}
	return 0
}

func (a *authState) recordFailure() (attemptsLeft int, locked time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.fails++
	if a.fails < lockAfter {
		return lockAfter - a.fails, 0
	}
	d := lockBase << min(a.fails-lockAfter, 10)
	if d > lockMax || d <= 0 {
		d = lockMax
	}
	a.lockedTill = a.now().Add(d)
	return 0, d
}

func (a *authState) recordSuccess() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.fails = 0
	a.lockedTill = time.Time{}
}

func lockedError(d time.Duration) error {
	secs := int((d + time.Second - 1) / time.Second)
	return &apiError{code: http.StatusTooManyRequests, kind: "locked",
		msg:   "too many wrong passwords: try again in " + humanSeconds(secs),
		extra: map[string]any{"retry_after": secs}}
}

func humanSeconds(s int) string {
	if s < 60 {
		return strconv.Itoa(s) + " s"
	}
	return strconv.Itoa((s+59)/60) + " min"
}

// checkPassword runs the OS check through the shared limiter.
func (s *Server) checkPassword(ctx context.Context, password string) error {
	if s.verify == nil {
		return &apiError{code: http.StatusForbidden, kind: "noauth", msg: "SmartTrash cannot verify passwords on this system"}
	}
	if err := auth.Validate(password); err != nil {
		return &apiError{code: http.StatusBadRequest, kind: "password", msg: "enter your account password"}
	}
	a := s.auth
	a.verifyMu.Lock()
	defer a.verifyMu.Unlock()
	if d := a.lockedFor(); d > 0 {
		return lockedError(d)
	}
	err := s.verify(ctx, password)
	switch {
	case err == nil:
		a.recordSuccess()
		return nil
	case errors.Is(err, auth.ErrWrong):
		left, d := a.recordFailure()
		if d > 0 {
			return lockedError(d)
		}
		msg := "wrong password"
		if left <= 2 {
			msg += ": " + strconv.Itoa(left) + " more before a pause"
		}
		return &apiError{code: http.StatusForbidden, kind: "password", msg: msg, extra: map[string]any{"attempts_left": left}}
	default:
		return &apiError{code: http.StatusInternalServerError, kind: "verify", msg: verifyErrMessage + ": " + err.Error()}
	}
}

// ---------------------------------------------------------------- endpoints

func (s *Server) handleAuthStatus(r *http.Request) (any, error) {
	return map[string]any{
		"required":       s.login,
		"available":      s.verify != nil,
		"signed_in":      !s.login || s.auth.sessionOK(r),
		"user":           s.authUser,
		"method":         s.authMethod,
		"locked_seconds": int((s.auth.lockedFor() + time.Second - 1) / time.Second),
	}, nil
}

func (s *Server) handleLogin(r *http.Request) (any, error) {
	if !s.login {
		return nil, errf(http.StatusBadRequest, "sign-in is turned off for this session")
	}
	var in struct {
		Password string `json:"password"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if err := s.checkPassword(r.Context(), in.Password); err != nil {
		return nil, err
	}
	id, err := s.auth.newSession()
	if err != nil {
		return nil, err
	}
	return map[string]any{"session": id, "user": s.authUser, "idle_minutes": int(sessionIdle / time.Minute)}, nil
}

func (s *Server) handleLogout(r *http.Request) (any, error) {
	s.auth.endSession(r)
	return nil, nil
}

// handleUnlock is the first high-risk check: the password, again. It
// returns a challenge for the other two.
func (s *Server) handleUnlock(r *http.Request) (any, error) {
	var in struct {
		CleanID  int    `json:"clean_id"`
		ID       int    `json:"id"`
		Password string `json:"password"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	s.mu.Lock()
	c, err := s.pendingLocked(in.CleanID, in.ID)
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if c.Risk != rules.Caution {
		return nil, errf(http.StatusBadRequest, "%s does not need the extra checks", c.Name)
	}
	if s.verify == nil {
		return nil, &apiError{code: http.StatusForbidden, kind: "noauth",
			msg: "high-risk items can only be removed from the terminal UI on this system, because SmartTrash cannot verify your password here"}
	}
	if err := s.checkPassword(r.Context(), in.Password); err != nil {
		return nil, err
	}
	tok, err := randomHex(24)
	if err != nil {
		return nil, err
	}
	q, ans := auth.Question()
	a := s.auth
	a.mu.Lock()
	for k, ch := range a.challenges { // one live challenge per item; drop stale ones
		if (ch.cleanID == in.CleanID && ch.itemID == in.ID) || a.now().After(ch.expires) {
			delete(a.challenges, k)
		}
	}
	a.challenges[tok] = &challenge{cleanID: in.CleanID, itemID: in.ID, name: c.Name, question: q, answer: ans, expires: a.now().Add(challengeTTL)}
	a.mu.Unlock()
	return map[string]any{"challenge": tok, "question": q, "name": c.Name, "expires_in": int(challengeTTL / time.Second), "tries": challengeTries}, nil
}

// checkChallenge enforces the name and arithmetic checks for a caution
// item. A correct answer consumes the challenge; a wrong one gets a new
// question until the tries run out, and then the password is needed again.
func (s *Server) checkChallenge(c *scanner.Candidate, in cleanItemIn) error {
	a := s.auth
	a.mu.Lock()
	defer a.mu.Unlock()
	ch := a.challenges[in.Challenge]
	if in.Challenge == "" || ch == nil || ch.cleanID != in.CleanID || ch.itemID != in.ID || a.now().After(ch.expires) {
		if ch != nil && a.now().After(ch.expires) {
			delete(a.challenges, in.Challenge)
		}
		return &apiError{code: http.StatusForbidden, kind: "challenge",
			msg: c.Name + " is rated caution: confirm it with your password, its name and the math check first"}
	}
	typedOK := strings.TrimSpace(in.Typed) == ch.name
	answerOK := strings.TrimSpace(in.Answer) == strconv.Itoa(ch.answer)
	if typedOK && answerOK {
		delete(a.challenges, in.Challenge)
		return nil
	}
	ch.tries++
	if ch.tries >= challengeTries {
		delete(a.challenges, in.Challenge)
		return &apiError{code: http.StatusForbidden, kind: "challenge", msg: "too many wrong answers: start again with your password"}
	}
	left := challengeTries - ch.tries
	if !typedOK {
		return &apiError{code: http.StatusBadRequest, kind: "typed", msg: `type the name exactly: ` + ch.name,
			extra: map[string]any{"tries_left": left}}
	}
	ch.question, ch.answer = auth.Question()
	return &apiError{code: http.StatusBadRequest, kind: "answer", msg: "that is not the answer: here is a new question",
		extra: map[string]any{"question": ch.question, "tries_left": left}}
}
