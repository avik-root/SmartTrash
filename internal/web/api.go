package web

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/avik-root/SmartTrash/internal/app"
	"github.com/avik-root/SmartTrash/internal/cleaner"
	"github.com/avik-root/SmartTrash/internal/history"
	"github.com/avik-root/SmartTrash/internal/ops"
	"github.com/avik-root/SmartTrash/internal/platform"
	"github.com/avik-root/SmartTrash/internal/rules"
	"github.com/avik-root/SmartTrash/internal/safety"
	"github.com/avik-root/SmartTrash/internal/scanner"
)

// typedThreshold: batches at least this big need a typed confirmation.
const typedThreshold = int64(10) << 30

// ================================================================ info

func (s *Server) handleInfo(r *http.Request) (any, error) {
	i := s.env.Info
	cfg := s.env.Config()
	g := s.env.Guard()
	var t0, t1, t2, user int
	for _, e := range g.Entries() {
		switch {
		case e.User:
			user++
		case e.Tier == safety.Tier0:
			t0++
		case e.Tier == safety.Tier1:
			t1++
		case e.Tier == safety.Tier2:
			t2++
		}
	}
	type vol struct {
		Mount string `json:"mount"`
		FS    string `json:"fs"`
		Kind  string `json:"kind"`
	}
	var vols []vol
	for _, v := range i.Volumes {
		if v.Kind != platform.KindPseudo {
			vols = append(vols, vol{v.Mount, v.FSType, v.Kind})
		}
	}
	var roots []string
	for _, r := range cfg.Scope.Roots {
		if x := i.Expand(r); x != "" {
			roots = append(roots, i.Pretty(x))
		}
	}
	name := i.OSName + " " + i.Version
	if i.DistroName != "" {
		name = i.DistroName
	}
	return map[string]any{
		"version": app.Version, "catalog": rules.CatalogVersion, "author": app.Author, "site": app.Site, "repo": app.Repo,
		"auth": map[string]any{"required": s.login, "available": s.verify != nil, "user": s.authUser, "method": s.authMethod},
		"os":   i.OS, "os_name": strings.TrimSpace(name), "arch": i.Arch,
		"mode": i.ModeName, "full": i.Mode == platform.ModeFull, "mode_reason": i.ModeReason,
		"username": i.Username, "home": i.Home, "elevated": i.Elevated, "fda": i.FDA, "wsl": i.WSL,
		"volumes": vols, "toolchains": i.Toolchains, "git": i.GitPath != "",
		"protected":   map[string]int{"forbidden": t0, "restricted": t1, "anchors": t2, "user": user, "patterns": len(g.Patterns())},
		"cwd":         i.Pretty(s.cwd),
		"trash_name":  trashName(i),
		"first_run":   s.env.Cfg == nil,
		"config_path": i.Pretty(s.env.CfgPath),
		"config": map[string]any{
			"default_scope": cfg.General.DefaultScope, "delete_mode": cfg.General.DeleteMode,
			"confirm_each": cfg.General.ConfirmEach, "stale_days": cfg.General.StaleDays,
			"min_size": cfg.General.MinSize, "roots": roots, "system_scan": cfg.Permissions.SystemScan,
			"animations": cfg.General.Animations,
		},
	}, nil
}

// handleDisks reports size and free space for each local drive. Volumes
// that share storage (APFS containers report identical numbers) are listed
// once, and drives under 1 GB are left out.
func (s *Server) handleDisks(r *http.Request) (any, error) {
	type disk struct {
		Mount string `json:"mount"`
		Label string `json:"label"`
		Kind  string `json:"kind"`
		FS    string `json:"fs"`
		Total uint64 `json:"total"`
		Free  uint64 `json:"free"`
	}
	i := s.env.Info
	vols := i.Volumes
	if len(vols) == 0 {
		root := "/"
		if i.OS == "windows" {
			root = filepath.VolumeName(i.Home) + `\`
		}
		vols = []platform.Volume{{Mount: root, Kind: platform.KindInternal}}
	}
	seen := map[[2]uint64]bool{}
	out := []disk{}
	for _, v := range vols {
		if v.Kind == platform.KindPseudo || v.Kind == platform.KindNetwork {
			continue
		}
		total, free, err := platform.DiskUsage(v.Mount)
		if err != nil || total < 1<<30 {
			continue
		}
		key := [2]uint64{total, free}
		if seen[key] {
			continue
		}
		seen[key] = true
		label := filepath.Base(v.Mount)
		switch {
		case v.Mount == "/":
			label = "System"
		case i.OS == "windows" && len(v.Mount) >= 2:
			label = strings.TrimRight(v.Mount, `\`)
		}
		out = append(out, disk{v.Mount, label, v.Kind, v.FSType, total, free})
	}
	return map[string]any{"disks": out}, nil
}

func trashName(i platform.Info) string {
	if i.OS == "windows" {
		return "Recycle Bin"
	}
	return "Trash"
}

// ================================================================ settings

type categoryDTO struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Enabled  bool   `json:"enabled"`
	Detected bool   `json:"detected"`
}

func (s *Server) handleGetSettings(r *http.Request) (any, error) {
	i := s.env.Info
	cfg := s.env.Config()
	have := map[string]bool{}
	var roots []string
	for _, r := range cfg.Scope.Roots {
		if x := i.Expand(r); x != "" {
			have[x] = true
			roots = append(roots, i.Pretty(x))
		}
	}
	var suggested []string
	for _, p := range app.DiscoverRoots(i) {
		if !have[p] {
			suggested = append(suggested, i.Pretty(p))
		}
	}
	if s.env.Cfg == nil && len(roots) == 0 {
		roots, suggested = suggested, nil // first run: pre-tick what we found
	}
	enabled := map[string]bool{}
	for _, c := range cfg.Categories.Enabled {
		enabled[c] = true
	}
	var cats []categoryDTO
	for _, c := range rules.Categories {
		cats = append(cats, categoryDTO{c.ID, c.Name, enabled[c.ID], rules.Detected(c, i.Toolchains)})
	}
	nz := func(v []string) []string {
		if v == nil {
			return []string{}
		}
		return v
	}
	return map[string]any{
		"first_run":     s.env.Cfg == nil,
		"default_scope": cfg.General.DefaultScope, "delete_mode": cfg.General.DeleteMode,
		"confirm_each": cfg.General.ConfirmEach, "stale_days": cfg.General.StaleDays,
		"min_size": cfg.General.MinSize, "large_folder_size": cfg.Scope.LargeFolderSize,
		"include_removable": cfg.Scope.IncludeRemovable, "animations": cfg.General.Animations,
		"roots": nz(roots), "suggested_roots": nz(suggested),
		"protect": nz(cfg.Protect.Paths), "exclude": nz(cfg.Scope.Exclude),
		"categories": cats, "system_scan": cfg.Permissions.SystemScan,
		"system_scan_granted_at": cfg.Permissions.SystemScanGrantedAt,
		"config_path":            i.Pretty(s.env.CfgPath),
	}, nil
}

type settingsIn struct {
	DefaultScope     string   `json:"default_scope"`
	DeleteMode       string   `json:"delete_mode"`
	ConfirmEach      bool     `json:"confirm_each"`
	StaleDays        int      `json:"stale_days"`
	MinSize          string   `json:"min_size"`
	LargeFolderSize  string   `json:"large_folder_size"`
	IncludeRemovable bool     `json:"include_removable"`
	Animations       bool     `json:"animations"`
	Roots            []string `json:"roots"`
	Protect          []string `json:"protect"`
	Exclude          []string `json:"exclude"`
	Categories       []string `json:"categories"`
	SystemScan       bool     `json:"system_scan"`
	ConsentText      string   `json:"consent_text"`
}

func (s *Server) handleSaveSettings(r *http.Request) (any, error) {
	var in settingsIn
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	i := s.env.Info
	cur := s.env.Config()
	cfg := *cur
	cfg.General.DefaultScope = in.DefaultScope
	cfg.General.DeleteMode = in.DeleteMode
	cfg.General.ConfirmEach = in.ConfirmEach
	cfg.General.StaleDays = in.StaleDays
	cfg.General.MinSize = in.MinSize
	cfg.General.Animations = in.Animations
	cfg.Scope.LargeFolderSize = in.LargeFolderSize
	cfg.Scope.IncludeRemovable = in.IncludeRemovable
	g := s.env.Guard()

	cfg.Scope.Roots = []string{}
	seen := map[string]bool{}
	for _, p := range in.Roots {
		abs, err := s.resolveDir(p)
		if err != nil {
			return nil, err
		}
		if v := g.CheckScannable(abs); !v.Allowed {
			return nil, errf(http.StatusBadRequest, "can't scan %s: %s", i.Pretty(abs), v.Reason)
		}
		if !seen[abs] {
			seen[abs] = true
			cfg.Scope.Roots = append(cfg.Scope.Roots, i.Pretty(abs))
		}
	}
	cfg.Protect.Paths = []string{}
	for _, p := range in.Protect {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		x := i.Expand(p)
		if x == "" {
			return nil, errf(http.StatusBadRequest, "can't resolve %q", p)
		}
		abs, err := filepath.Abs(x)
		if err != nil {
			return nil, errf(http.StatusBadRequest, "can't resolve %q", p)
		}
		cfg.Protect.Paths = append(cfg.Protect.Paths, i.Pretty(abs))
	}
	// Exclusions can only be kept or removed here, never invented, so the
	// list is filtered against the current one.
	keep := map[string]bool{}
	for _, e := range in.Exclude {
		keep[e] = true
	}
	cfg.Scope.Exclude = []string{}
	for _, e := range cur.Scope.Exclude {
		if keep[e] {
			cfg.Scope.Exclude = append(cfg.Scope.Exclude, e)
		}
	}
	valid := map[string]bool{}
	for _, c := range rules.Categories {
		valid[c.ID] = true
	}
	cfg.Categories.Enabled = []string{}
	for _, c := range in.Categories {
		if valid[c] {
			cfg.Categories.Enabled = append(cfg.Categories.Enabled, c)
		}
	}
	switch {
	case in.SystemScan && !cur.Permissions.SystemScan:
		if strings.ToLower(strings.TrimSpace(in.ConsentText)) != "scan system" {
			return nil, &apiError{code: http.StatusBadRequest, msg: `type "scan system" to allow deep scans of the whole system`, kind: "consent"}
		}
		cfg.GrantSystemScan()
	case !in.SystemScan:
		cfg.Permissions.SystemScan = false
		cfg.Permissions.SystemScanGrantedAt = ""
	}
	if !cfg.Permissions.SystemScan {
		for _, p := range cfg.Scope.Roots {
			if s.env.IsWideRoot(i.Expand(p)) {
				return nil, &apiError{code: http.StatusBadRequest, kind: "consent",
					msg: p + " covers the whole system or a whole drive: allow deep scans first, or pick your project folders"}
			}
		}
	}
	if cfg.General.DefaultScope == "system" && !cfg.Permissions.SystemScan {
		cfg.General.DefaultScope = "home"
	}
	if cfg.General.DefaultScope == "roots" && len(cfg.Scope.Roots) == 0 {
		return nil, errf(http.StatusBadRequest, "pick at least one workspace folder, or choose another default scan location")
	}
	if err := cfg.Validate(); err != nil {
		return nil, errf(http.StatusBadRequest, "%v", err)
	}
	if err := s.env.Save(&cfg); err != nil {
		return nil, errf(http.StatusInternalServerError, "could not save settings: %v", err)
	}
	return s.handleGetSettings(r)
}

func (s *Server) resolveDir(p string) (string, error) {
	p = strings.TrimSpace(p)
	x := s.env.Info.Expand(p)
	if x == "" {
		return "", errf(http.StatusBadRequest, "can't resolve %q", p)
	}
	abs, err := filepath.Abs(x)
	if err != nil {
		return "", errf(http.StatusBadRequest, "can't resolve %q", p)
	}
	fi, err := os.Stat(abs)
	if err != nil || !fi.IsDir() {
		return "", errf(http.StatusBadRequest, "not a folder: %s", s.env.Info.Pretty(abs))
	}
	return abs, nil
}

func (s *Server) handleConsent(r *http.Request) (any, error) {
	var in struct {
		Text string `json:"text"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if strings.ToLower(strings.TrimSpace(in.Text)) != "scan system" {
		return nil, &apiError{code: http.StatusBadRequest, msg: `type exactly "scan system" to allow it`, kind: "consent"}
	}
	cfg := *s.env.Config()
	cfg.GrantSystemScan()
	if err := s.env.Save(&cfg); err != nil {
		return nil, errf(http.StatusInternalServerError, "could not save: %v", err)
	}
	return nil, nil
}

// ================================================================ scan

type scanJob struct {
	id      int
	label   string
	scope   string
	path    string // as requested, so the page can rescan after a reload
	deep    bool
	cancel  context.CancelFunc
	running bool
	prog    scanner.Progress
	items   []*scanner.Candidate
	byID    map[int]*scanner.Candidate
	sum     *scanner.Summary
}

func (s *Server) handleStartScan(r *http.Request) (any, error) {
	var in struct {
		Scope string `json:"scope"`
		Path  string `json:"path"`
		Deep  bool   `json:"deep"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	req := app.Request{Scope: in.Scope, Deep: in.Deep, MinSize: -1}
	switch in.Scope {
	case "project":
		p := in.Path
		if strings.TrimSpace(p) == "" {
			p = s.cwd
		}
		abs, err := s.resolveDir(p)
		if err != nil {
			return nil, err
		}
		req.Paths = []string{abs}
	case "roots", "home":
	case "system":
		req.Deep = true
	default:
		return nil, errf(http.StatusBadRequest, "unknown scope %q", in.Scope)
	}
	opts, err := s.env.Options(req)
	if err != nil {
		if errors.Is(err, app.ErrConsent) {
			msg := "deep scans of the whole system need your permission"
			if in.Scope != "system" {
				msg = strings.TrimSuffix(err.Error(), ": "+app.ErrConsent.Error()) + ": this needs deep scan permission"
			}
			return nil, &apiError{code: http.StatusForbidden, msg: msg, kind: "consent"}
		}
		return nil, errf(http.StatusBadRequest, "%v", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.clean != nil {
		return nil, errf(http.StatusConflict, "finish the current cleanup first")
	}
	if s.scan != nil && s.scan.running {
		return nil, errf(http.StatusConflict, "a scan is already running")
	}
	ctx, cancel := context.WithCancel(s.base)
	s.scanSeq++
	job := &scanJob{id: s.scanSeq, label: s.env.ScopeLabel(req), scope: in.Scope, path: in.Path, deep: req.Deep,
		cancel: cancel, running: true, byID: map[int]*scanner.Candidate{}}
	s.scan = job
	ch := make(chan scanner.Event, 256)
	go scanner.Run(ctx, opts, ch)
	go s.consume(job, ch)
	return map[string]any{"id": job.id, "label": job.label}, nil
}

func (s *Server) consume(job *scanJob, ch <-chan scanner.Event) {
	for ev := range ch {
		s.mu.Lock()
		switch {
		case ev.Progress != nil:
			job.prog = *ev.Progress
		case ev.Found != nil:
			job.items = append(job.items, ev.Found)
			job.byID[ev.Found.ID] = ev.Found
		case ev.Done != nil:
			job.sum = ev.Done
			job.prog = ev.Done.Progress
		}
		s.mu.Unlock()
	}
	s.mu.Lock()
	job.running = false
	job.cancel()
	s.mu.Unlock()
}

func (s *Server) handleScanStatus(r *http.Request) (any, error) {
	since, _ := strconv.Atoi(r.URL.Query().Get("since"))
	s.mu.Lock()
	defer s.mu.Unlock()
	job := s.scan
	if job == nil {
		return map[string]any{"active": false}, nil
	}
	if since < 0 || since > len(job.items) {
		since = 0
	}
	items := make([]itemDTO, 0, len(job.items)-since)
	for _, c := range job.items[since:] {
		items = append(items, s.itemDTO(c))
	}
	p := job.prog
	out := map[string]any{
		"active": true, "id": job.id, "label": job.label, "scope": job.scope, "path": job.path, "deep": job.deep,
		"running": job.running, "total": len(job.items), "since": since, "items": items,
		"progress": map[string]any{
			"phase": p.Phase, "dirs": p.Dirs, "files": p.Files, "bytes": p.Bytes,
			"found": p.Found, "found_bytes": p.FoundBytes, "errors": p.Errors,
			"current": s.env.Info.Pretty(p.Current), "elapsed_ms": p.Elapsed.Milliseconds(),
		},
	}
	if job.sum != nil {
		out["summary"] = map[string]any{
			"cancelled": job.sum.Cancelled, "skipped": job.sum.Skipped, "unreadable": len(job.sum.Unreadable),
			"root_errors": job.sum.RootErrors, "view_only_bytes": job.sum.ViewOnlySum,
		}
	}
	return out, nil
}

func (s *Server) handleCancelScan(r *http.Request) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.scan != nil && s.scan.running {
		s.scan.cancel()
	}
	return nil, nil
}

// candidate finds an item of the current scan by ID.
func (s *Server) candidateLocked(scanID, id int) (*scanner.Candidate, error) {
	if s.scan == nil || s.scan.id != scanID {
		return nil, errf(http.StatusConflict, "these results are out of date: scan again")
	}
	c := s.scan.byID[id]
	if c == nil {
		return nil, errf(http.StatusNotFound, "item not found in the current results")
	}
	return c, nil
}

type idIn struct {
	ScanID int `json:"scan_id"`
	ID     int `json:"id"`
}

func (s *Server) handleReveal(r *http.Request) (any, error) {
	var in idIn
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	s.mu.Lock()
	c, err := s.candidateLocked(in.ScanID, in.ID)
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if err := ops.Reveal(c.Path); err != nil {
		return nil, errf(http.StatusInternalServerError, "could not open the file manager: %v", err)
	}
	return nil, nil
}

func (s *Server) handleExclude(r *http.Request) (any, error) {
	var in idIn
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.candidateLocked(in.ScanID, in.ID)
	if err != nil {
		return nil, err
	}
	cfg := *s.env.Config()
	cfg.Scope.Exclude = append(append([]string{}, cfg.Scope.Exclude...), c.Path)
	if err := s.env.Save(&cfg); err != nil {
		return nil, errf(http.StatusInternalServerError, "could not save: %v", err)
	}
	s.removeLocked(map[string]bool{c.Path: true})
	return nil, nil
}

// removeLocked drops cleaned or excluded paths from the current results.
func (s *Server) removeLocked(done map[string]bool) {
	if s.scan == nil {
		return
	}
	var keep []*scanner.Candidate
	for _, c := range s.scan.items {
		if len(c.Members) > 0 {
			var ms []scanner.Member
			var sz int64
			for _, m := range c.Members {
				if !done[m.Path] {
					ms = append(ms, m)
					sz += m.Size
				}
			}
			if len(ms) == 0 {
				delete(s.scan.byID, c.ID)
				continue
			}
			c.Members, c.Reclaim, c.Files = ms, sz, int64(len(ms))
			keep = append(keep, c)
			continue
		}
		if done[c.Path] {
			delete(s.scan.byID, c.ID)
			continue
		}
		keep = append(keep, c)
	}
	s.scan.items = keep
}

// ================================================================ clean

type cleanJob struct {
	id      int
	scanID  int
	mode    cleaner.Mode
	cl      *cleaner.Cleaner
	journal *history.Journal
	ctx     context.Context
	cancel  context.CancelFunc
	queue   []*scanner.Candidate
	pending map[int]*scanner.Candidate
	busy    map[int]bool
	results []cleaner.Result
	done    map[string]bool
}

func (s *Server) handleCleanStart(r *http.Request) (any, error) {
	var in struct {
		ScanID      int    `json:"scan_id"`
		IDs         []int  `json:"ids"`
		Mode        string `json:"mode"`
		ConfirmText string `json:"confirm_text"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if s.env.Info.Mode != platform.ModeFull {
		return nil, errf(http.StatusForbidden, "cleaning is disabled: %s", s.env.Info.ModeReason)
	}
	var mode cleaner.Mode
	switch in.Mode {
	case "trash":
		mode = cleaner.ModeTrash
	case "permanent":
		mode = cleaner.ModePermanent
	default:
		return nil, errf(http.StatusBadRequest, "mode must be trash or permanent")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.scan == nil || s.scan.id != in.ScanID {
		return nil, errf(http.StatusConflict, "these results are out of date: scan again")
	}
	if s.scan.running {
		return nil, errf(http.StatusConflict, "wait for the scan to finish")
	}
	var queue []*scanner.Candidate
	var total int64
	seen := map[int]bool{}
	for _, id := range in.IDs {
		c := s.scan.byID[id]
		if c == nil || seen[id] {
			continue
		}
		if c.ViewOnly {
			return nil, errf(http.StatusBadRequest, "%s is view-only: SmartTrash never deletes it", c.Name)
		}
		seen[id] = true
		queue = append(queue, c)
		total += c.Reclaim
	}
	if len(queue) == 0 {
		return nil, errf(http.StatusBadRequest, "nothing selected")
	}
	if mode == cleaner.ModePermanent && strings.TrimSpace(strings.ToLower(in.ConfirmText)) != "delete" {
		return nil, errf(http.StatusBadRequest, `permanent deletion needs the typed confirmation "delete"`)
	}
	sort.SliceStable(queue, func(a, b int) bool { return queue[a].Reclaim > queue[b].Reclaim })
	if s.clean != nil {
		s.finishCleanLocked() // an abandoned cleanup, e.g. the page was reloaded
	}
	j, jerr := history.Open(s.env.StateDir, mode.String(), s.scan.label, app.Version)
	var rec cleaner.Recorder
	if jerr == nil {
		rec = j
	}
	ctx, cancel := context.WithCancel(s.base)
	s.cleanSeq++
	cj := &cleanJob{id: s.cleanSeq, scanID: s.scan.id, mode: mode, cl: cleaner.New(s.env.Info, s.env.Guard(), mode, rec),
		journal: j, ctx: ctx, cancel: cancel, queue: queue, pending: map[int]*scanner.Candidate{}, busy: map[int]bool{},
		done: map[string]bool{}}
	for _, c := range queue {
		cj.pending[c.ID] = c
	}
	s.clean = cj
	items := make([]itemDTO, 0, len(queue))
	for _, c := range queue {
		items = append(items, s.itemDTO(c))
	}
	out := map[string]any{"clean_id": cj.id, "mode": in.Mode, "items": items, "total": total,
		"typed_required": total >= typedThreshold || mode == cleaner.ModePermanent}
	if jerr != nil {
		out["warning"] = "history is unavailable, so this cleanup cannot be undone from SmartTrash: " + jerr.Error()
	}
	return out, nil
}

type cleanItemIn struct {
	CleanID int `json:"clean_id"`
	ID      int `json:"id"`
	// For items rated caution: the challenge from /api/clean/unlock, the
	// item's name as typed, and the answer to the challenge's question.
	Challenge string `json:"challenge,omitempty"`
	Typed     string `json:"typed,omitempty"`
	Answer    string `json:"answer,omitempty"`
}

type resultDTO struct {
	Path    string `json:"path"`
	Display string `json:"display"`
	Status  string `json:"status"`
	Reason  string `json:"reason,omitempty"`
	Bytes   int64  `json:"bytes"`
}

// pendingLocked finds an item of the active cleanup that is still waiting.
func (s *Server) pendingLocked(cleanID, id int) (*scanner.Candidate, error) {
	cj := s.clean
	if cj == nil || cj.id != cleanID {
		return nil, errf(http.StatusConflict, "this cleanup is no longer active")
	}
	c := cj.pending[id]
	if c == nil || cj.busy[id] {
		return nil, errf(http.StatusConflict, "item already handled")
	}
	return c, nil
}

// takeItem claims a pending item. With removing set, an item rated caution
// must also pass its challenge (see auth.go); skipping never needs one.
func (s *Server) takeItem(in cleanItemIn, removing bool) (*cleanJob, *scanner.Candidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.pendingLocked(in.CleanID, in.ID)
	if err != nil {
		return nil, nil, err
	}
	if removing && c.Risk == rules.Caution {
		if err := s.checkChallenge(c, in); err != nil {
			return nil, nil, err
		}
	}
	s.clean.busy[in.ID] = true
	return s.clean, c, nil
}

// handleCleanItem removes one item the user has just confirmed.
func (s *Server) handleCleanItem(r *http.Request) (any, error) {
	var in cleanItemIn
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	cj, c, err := s.takeItem(in, true)
	if err != nil {
		return nil, err
	}
	s.cleanMu.Lock()
	res := cj.cl.Clean(cj.ctx, c)
	s.cleanMu.Unlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	delete(cj.pending, in.ID)
	delete(cj.busy, in.ID)
	out := make([]resultDTO, 0, len(res))
	var freed int64
	for _, x := range res {
		cj.results = append(cj.results, x)
		if x.Status == cleaner.Done {
			cj.done[x.Path] = true
			freed += x.Bytes
		}
		out = append(out, resultDTO{x.Path, s.env.Info.Pretty(x.Path), string(x.Status), x.Reason, x.Bytes})
	}
	return map[string]any{"results": out, "freed": freed}, nil
}

func (s *Server) handleCleanSkip(r *http.Request) (any, error) {
	var in cleanItemIn
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	cj, c, err := s.takeItem(in, false)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(cj.pending, in.ID)
	delete(cj.busy, in.ID)
	cj.results = append(cj.results, cleaner.Result{Path: c.Path, RuleID: c.RuleID, Status: cleaner.Skipped, Reason: "skipped by you", Bytes: c.Reclaim})
	return nil, nil
}

func (s *Server) handleCleanFinish(r *http.Request) (any, error) {
	var in struct {
		CleanID int `json:"clean_id"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cj := s.clean
	if cj == nil || cj.id != in.CleanID {
		return nil, errf(http.StatusConflict, "this cleanup is no longer active")
	}
	if len(cj.busy) > 0 {
		cj.cancel()
		return nil, errf(http.StatusConflict, "an item is still being removed: try again in a moment")
	}
	return s.finishCleanLocked(), nil
}

// finishCleanLocked closes the cleanup, records what was left, and drops
// removed items from the results.
func (s *Server) finishCleanLocked() map[string]any {
	cj := s.clean
	s.clean = nil
	for _, c := range cj.queue {
		if cj.pending[c.ID] != nil {
			cj.results = append(cj.results, cleaner.Result{Path: c.Path, RuleID: c.RuleID, Status: cleaner.Skipped, Reason: "stopped by you", Bytes: c.Reclaim})
		}
	}
	cj.cancel()
	session := ""
	if cj.journal != nil {
		session = cj.journal.ID
		cj.journal.Close()
	}
	history.Prune(s.env.StateDir, s.env.Config().General.HistoryDays)
	if s.scan != nil && s.scan.id == cj.scanID {
		s.removeLocked(cj.done)
	}
	var removed, skipped int
	var bytes int64
	failed := []resultDTO{}
	for _, x := range cj.results {
		switch x.Status {
		case cleaner.Done:
			removed++
			bytes += x.Bytes
		case cleaner.Failed:
			failed = append(failed, resultDTO{x.Path, s.env.Info.Pretty(x.Path), string(x.Status), x.Reason, x.Bytes})
		default:
			skipped++
		}
	}
	if removed == 0 {
		session = "" // empty sessions are discarded by Close
	}
	return map[string]any{"mode": cj.mode.String(), "session": session, "removed": removed, "skipped": skipped,
		"failed": failed, "bytes": bytes, "trash_name": trashName(s.env.Info)}
}

// ================================================================ history

var sessionID = regexp.MustCompile(`^[0-9A-Za-z_-]{1,64}$`)

func (s *Server) handleHistory(r *http.Request) (any, error) {
	list, err := history.List(s.env.StateDir)
	if err != nil {
		return nil, errf(http.StatusInternalServerError, "%v", err)
	}
	out := []map[string]any{}
	for _, x := range list {
		items, b, _ := ops.Restorable(s.env, x.ID)
		out = append(out, map[string]any{
			"id": x.ID, "started": x.Started.UnixMilli(), "mode": x.Mode, "scope": x.Scope,
			"done": x.Done, "failed": x.Failed, "skipped": x.Skipped, "restored": x.Restored, "purged": x.Purged,
			"bytes": x.Bytes, "restorable": len(items), "restorable_bytes": b,
		})
	}
	return map[string]any{"sessions": out, "trash_name": trashName(s.env.Info), "can_restore": s.env.Info.OS != "windows"}, nil
}

func (s *Server) sessionArg(id string) (string, error) {
	if !sessionID.MatchString(id) {
		return "", errf(http.StatusBadRequest, "invalid session id")
	}
	return id, nil
}

func (s *Server) handleHistoryItems(r *http.Request) (any, error) {
	id, err := s.sessionArg(r.URL.Query().Get("id"))
	if err != nil {
		return nil, err
	}
	_, items, err := history.Load(s.env.StateDir, id)
	if err != nil {
		return nil, errf(http.StatusNotFound, "%v", err)
	}
	out := []map[string]any{}
	for _, it := range items {
		out = append(out, map[string]any{"display": s.env.Info.Pretty(it.Path), "status": it.Status, "reason": it.Reason,
			"bytes": it.Bytes, "restored": it.Restored, "purged": it.Purged})
	}
	return map[string]any{"items": out}, nil
}

func (s *Server) handleUndo(r *http.Request) (any, error) {
	var in struct {
		ID string `json:"id"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	id, err := s.sessionArg(in.ID)
	if err != nil {
		return nil, err
	}
	if s.env.Info.OS == "windows" {
		return nil, errf(http.StatusBadRequest, "on Windows, restore items from the Recycle Bin in Explorer")
	}
	s.cleanMu.Lock()
	n, failed, err := ops.Undo(s.env, id)
	s.cleanMu.Unlock()
	if err != nil {
		return nil, errf(http.StatusNotFound, "%v", err)
	}
	return map[string]any{"restored": n, "failed": failed}, nil
}

func (s *Server) handlePurge(r *http.Request) (any, error) {
	var in struct {
		ID          string `json:"id"`
		ConfirmText string `json:"confirm_text"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	id, err := s.sessionArg(in.ID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ConfirmText) != "purge" {
		return nil, errf(http.StatusBadRequest, `type "purge" to confirm`)
	}
	s.cleanMu.Lock()
	n, failed, bytes, err := ops.Purge(s.env, id)
	s.cleanMu.Unlock()
	if err != nil {
		return nil, errf(http.StatusNotFound, "%v", err)
	}
	return map[string]any{"purged": n, "failed": failed, "bytes": bytes}, nil
}

// ================================================================ items

type itemDTO struct {
	ID           int      `json:"id"`
	Path         string   `json:"path"`
	Display      string   `json:"display"`
	Name         string   `json:"name"`
	Category     string   `json:"category"`
	CategoryName string   `json:"category_name"`
	Group        string   `json:"group"`
	GroupLabel   string   `json:"group_label"`
	GroupKind    string   `json:"group_kind"` // project | dev | system | clutter | large
	IsDir        bool     `json:"is_dir"`
	Files        int64    `json:"files"`
	Size         int64    `json:"size"`
	Allocated    int64    `json:"allocated"`
	Hardlinked   int64    `json:"hardlinked,omitempty"`
	LastActivity int64    `json:"last_activity,omitempty"`
	Modified     int64    `json:"modified,omitempty"`
	Stale        bool     `json:"stale"`
	Risk         string   `json:"risk"`
	ViewOnly     bool     `json:"view_only"`
	Preselect    bool     `json:"preselect"`
	RuleID       string   `json:"rule_id"`
	RuleName     string   `json:"rule_name,omitempty"`
	Description  string   `json:"description,omitempty"`
	Regenerate   string   `json:"regenerate,omitempty"`
	Native       []string `json:"native,omitempty"`
	Advice       string   `json:"advice,omitempty"`
	Marker       string   `json:"marker,omitempty"`
	Contains     string   `json:"contains,omitempty"`
	Git          string   `json:"git,omitempty"`
	Notes        []string `json:"notes,omitempty"`
	Members      int      `json:"members,omitempty"`
}

func (s *Server) itemDTO(c *scanner.Candidate) itemDTO {
	i := s.env.Info
	d := itemDTO{ID: c.ID, Path: c.Path, Display: i.Pretty(c.Path), Name: c.Name, Category: c.Category,
		CategoryName: rules.CategoryName(c.Category), Group: c.Group, GroupLabel: c.Group, IsDir: c.IsDir,
		Files: c.Files, Size: c.Reclaim, Allocated: c.Allocated, Hardlinked: c.Hardlinked, Stale: c.Stale,
		Risk: c.RiskName, ViewOnly: c.ViewOnly, Preselect: c.Preselect(), RuleID: c.RuleID,
		Git: c.GitStatus, Notes: c.Notes, Members: len(c.Members)}
	switch {
	case c.ViewOnly:
		d.GroupKind, d.Group, d.GroupLabel = "large", scanner.GroupLarge, scanner.GroupLarge
	case c.Group == scanner.GroupDevCaches:
		d.GroupKind = "dev"
	case c.Group == scanner.GroupSystem:
		d.GroupKind = "system"
	case c.Group == scanner.GroupClutter:
		d.GroupKind = "clutter"
	default:
		d.GroupKind, d.GroupLabel = "project", i.Pretty(c.Group)
	}
	if !c.LastActivity.IsZero() {
		d.LastActivity = c.LastActivity.UnixMilli()
	}
	if !c.ModTime.IsZero() {
		d.Modified = c.ModTime.UnixMilli()
	}
	if r := c.Rule; r != nil {
		d.RuleID, d.RuleName, d.Description, d.Regenerate, d.Native, d.Advice = r.ID, r.Name, r.Description, r.Regenerate, r.Native, r.Advice
	}
	if c.Evidence.Marker != "" {
		d.Marker = filepath.Base(c.Evidence.Marker)
	}
	if c.Evidence.Contains != "" {
		d.Contains = filepath.Base(c.Evidence.Contains)
	}
	return d
}
