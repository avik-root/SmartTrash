// Package web serves SmartTrash's browser UI on the local machine.
//
// Security model (the UI can delete files, so it is locked down):
//   - listens on 127.0.0.1 only, never on other interfaces;
//   - a fresh 256-bit token is created on every start and must accompany
//     every API call in the X-SmartTrash-Token header; the browser gets it
//     through the URL fragment, which is never sent to servers or put in
//     Referer headers;
//   - the Host header must be 127.0.0.1 or localhost on our port (stops DNS
//     rebinding) and, when present, so must Origin;
//   - API writes require Content-Type: application/json, so browsers will
//     not send them cross-origin without a preflight, which we never allow;
//   - unless started with --no-login, the page must sign in with the
//     account password (verified by the OS) and then carry a session ID in
//     X-SmartTrash-Session; see auth.go;
//   - a strict Content-Security-Policy forbids inline and third-party code;
//   - deletion is only possible by the ID of an item from the server's own
//     scan results; the browser can never name a path to delete, and every
//     item still goes through the safety guard and revalidation.
package web

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/avik-root/SmartTrash/internal/app"
	"github.com/avik-root/SmartTrash/internal/auth"
)

//go:embed static
var staticFiles embed.FS

// Options configures Serve.
type Options struct {
	Port  int       // 0 picks a free port
	Open  bool      // open the browser
	Out   io.Writer // where the URL is printed
	Login bool      // require the account password before anything is shown
}

// ErrNoAuth is returned by Serve when sign-in is required but this system
// offers no way to verify passwords.
var ErrNoAuth = errors.New("the web UI signs you in with your account password, but SmartTrash cannot verify passwords on this system")

// Server holds the web UI state. One scan and one cleanup at a time.
type Server struct {
	env   *app.Env
	token string
	port  int
	cwd   string
	base  context.Context

	login      bool       // sign-in required
	verify     verifyFunc // nil when passwords cannot be verified
	authUser   string
	authMethod string
	auth       *authState

	mu       sync.Mutex
	scan     *scanJob
	scanSeq  int
	clean    *cleanJob
	cleanSeq int
	cleanMu  sync.Mutex // serializes actual file operations
}

// Serve runs the web UI until ctx is cancelled.
func Serve(ctx context.Context, env *app.Env, o Options) error {
	availErr := auth.Available()
	if o.Login && availErr != nil {
		return fmt.Errorf("%w (%v)", ErrNoAuth, availErr)
	}
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(o.Port)))
	if err != nil {
		return fmt.Errorf("cannot listen on 127.0.0.1:%d: %w", o.Port, err)
	}
	tok, err := newToken()
	if err != nil {
		ln.Close()
		return err
	}
	cwd, _ := os.Getwd()
	s := &Server{env: env, token: tok, port: ln.Addr().(*net.TCPAddr).Port, cwd: cwd, base: ctx,
		login: o.Login, auth: newAuthState(), authUser: auth.User(), authMethod: auth.Method()}
	if availErr == nil {
		s.verify = auth.Verify
	}
	srv := &http.Server{
		Handler:           s.routes(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/#token=%s", s.port, tok)
	if o.Out != nil {
		fmt.Fprintf(o.Out, "SmartTrash web UI is running (local only).\n\n  %s\n\n", url)
		if o.Login {
			fmt.Fprintf(o.Out, "Sign in with the password of your account (%s). It is checked by %s and never stored.\n", s.authUser, s.authMethod)
		} else {
			fmt.Fprintln(o.Out, "Sign-in is off (--no-login): anyone with this link can use this session.")
		}
		fmt.Fprintln(o.Out, "Keep this link private. Press Ctrl+C to stop.")
	}
	if o.Open {
		if err := openBrowser(url); err != nil && o.Out != nil {
			fmt.Fprintf(o.Out, "Could not open a browser (%v). Open the link above yourself.\n", err)
		}
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	select {
	case <-ctx.Done():
	case err := <-errc:
		s.shutdown()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
	s.shutdown()
	shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
	if o.Out != nil {
		fmt.Fprintln(o.Out, "\nWeb UI stopped.")
	}
	return nil
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// shutdown stops a running scan and closes an open cleanup journal.
func (s *Server) shutdown() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.scan != nil && s.scan.cancel != nil {
		s.scan.cancel()
	}
	if s.clean != nil {
		s.finishCleanLocked()
	}
}

// ---------------------------------------------------------------- routing

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(staticFiles, "static")
	mux.HandleFunc("GET /{$}", s.file(static, "index.html", "text/html; charset=utf-8"))
	mux.HandleFunc("GET /app.js", s.file(static, "app.js", "text/javascript; charset=utf-8"))
	mux.HandleFunc("GET /app.css", s.file(static, "app.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET /favicon.svg", s.file(static, "favicon.svg", "image/svg+xml"))
	mux.HandleFunc("GET /itsavik.svg", s.file(static, "itsavik.svg", "image/svg+xml"))

	mux.HandleFunc("GET /api/auth/status", s.apiPublic(s.handleAuthStatus))
	mux.HandleFunc("POST /api/auth/login", s.apiPublic(s.handleLogin))
	mux.HandleFunc("POST /api/auth/logout", s.apiPublic(s.handleLogout))
	mux.HandleFunc("GET /api/info", s.api(s.handleInfo))
	mux.HandleFunc("GET /api/disks", s.api(s.handleDisks))
	mux.HandleFunc("GET /api/settings", s.api(s.handleGetSettings))
	mux.HandleFunc("POST /api/settings", s.api(s.handleSaveSettings))
	mux.HandleFunc("POST /api/consent", s.api(s.handleConsent))
	mux.HandleFunc("POST /api/scan", s.api(s.handleStartScan))
	mux.HandleFunc("GET /api/scan", s.api(s.handleScanStatus))
	mux.HandleFunc("POST /api/scan/cancel", s.api(s.handleCancelScan))
	mux.HandleFunc("POST /api/reveal", s.api(s.handleReveal))
	mux.HandleFunc("POST /api/exclude", s.api(s.handleExclude))
	mux.HandleFunc("POST /api/clean/start", s.api(s.handleCleanStart))
	mux.HandleFunc("POST /api/clean/unlock", s.api(s.handleUnlock))
	mux.HandleFunc("POST /api/clean/item", s.api(s.handleCleanItem))
	mux.HandleFunc("POST /api/clean/skip", s.api(s.handleCleanSkip))
	mux.HandleFunc("POST /api/clean/finish", s.api(s.handleCleanFinish))
	mux.HandleFunc("GET /api/history", s.api(s.handleHistory))
	mux.HandleFunc("GET /api/history/items", s.api(s.handleHistoryItems))
	mux.HandleFunc("POST /api/history/undo", s.api(s.handleUndo))
	mux.HandleFunc("POST /api/history/purge", s.api(s.handlePurge))
	return s.secure(mux)
}

// secure adds headers to every response and rejects requests whose Host
// is not ours.
func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		if !s.hostOK(r.Host) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) hostOK(host string) bool {
	p := strconv.Itoa(s.port)
	return host == "127.0.0.1:"+p || host == "localhost:"+p
}

func (s *Server) originOK(origin string) bool {
	if origin == "" {
		return true
	}
	p := strconv.Itoa(s.port)
	return origin == "http://127.0.0.1:"+p || origin == "http://localhost:"+p
}

func (s *Server) file(fsys fs.FS, name, ctype string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", ctype)
		_, _ = w.Write(b)
	}
}

type apiError struct {
	code  int
	msg   string
	kind  string         // machine-readable hint for the UI, e.g. "consent"
	extra map[string]any // more fields for the UI, e.g. a new question
}

func (e *apiError) Error() string { return e.msg }

func errf(code int, format string, a ...any) error {
	return &apiError{code: code, msg: fmt.Sprintf(format, a...)}
}

type handler func(r *http.Request) (any, error)

// api authenticates a request (token, and session when sign-in is on) and
// encodes the handler's result as JSON.
func (s *Server) api(h handler) http.HandlerFunc { return s.wrap(h, true) }

// apiPublic needs only the token: sign-in itself and its status.
func (s *Server) apiPublic(h handler) http.HandlerFunc { return s.wrap(h, false) }

func (s *Server) wrap(h handler, needSession bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		got := r.Header.Get("X-SmartTrash-Token")
		if subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or missing session token: open the link printed in your terminal", "kind": "auth"})
			return
		}
		if needSession && s.login && !s.auth.sessionOK(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "sign in with your account password", "kind": "login"})
			return
		}
		if r.Method != http.MethodGet {
			if !s.originOK(r.Header.Get("Origin")) {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross-origin request refused"})
				return
			}
			if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "JSON required"})
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		}
		defer func() {
			if v := recover(); v != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": fmt.Sprint("internal error: ", v)})
			}
		}()
		out, err := h(r)
		if err != nil {
			var ae *apiError
			if errors.As(err, &ae) {
				body := map[string]any{"error": ae.msg, "kind": ae.kind}
				for k, v := range ae.extra {
					body[k] = v
				}
				writeJSON(w, ae.code, body)
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if out == nil {
			out = map[string]bool{"ok": true}
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	_ = enc.Encode(v)
}

func decode(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return errf(http.StatusBadRequest, "bad request: %v", err)
	}
	return nil
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
