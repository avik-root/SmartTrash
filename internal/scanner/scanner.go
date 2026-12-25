// Package scanner walks the filesystem, applies the rule catalog and sizes
// every finding. It streams events so the UI can show progress live.
package scanner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/avik-root/SmartTrash/internal/gitinfo"
	"github.com/avik-root/SmartTrash/internal/platform"
	"github.com/avik-root/SmartTrash/internal/rules"
	"github.com/avik-root/SmartTrash/internal/safety"
	"github.com/avik-root/SmartTrash/internal/util"
)

// Options configure a scan.
type Options struct {
	Roots         []string
	Deep          bool // OS caches, high-storage folders and large files
	IncludeGlobal bool // probe global developer caches
	Info          platform.Info
	Guard         *safety.Guard
	Rules         []*rules.Rule
	Git           *gitinfo.Checker
	Workers       int
	MinSize       int64
	StaleDays     int
	LargeDirSize  int64
	LargeFileSize int64
}

// Progress is a periodic snapshot.
type Progress struct {
	Phase      string
	Dirs       int64
	Files      int64
	Bytes      int64
	Found      int64
	FoundBytes int64
	Errors     int64
	Current    string
	Elapsed    time.Duration
}

// Summary is sent once at the end.
type Summary struct {
	Progress
	Skipped     int64
	Unreadable  []string
	RootErrors  []string
	Cancelled   bool
	ViewOnlySum int64
}

// Event is one message from a running scan.
type Event struct {
	Progress *Progress
	Found    *Candidate
	Done     *Summary
}

type scan struct {
	o       Options
	ctx     context.Context
	events  chan<- Event
	started time.Time
	now     time.Time
	m       *rules.Matcher

	dirs, files, bytes, found, foundBytes, errs, skipped atomic.Int64
	current                                              atomic.Value
	phase                                                atomic.Value
	nextID                                               atomic.Int64

	mu         sync.Mutex
	unreadable []string
	rootErrs   []string
	aggregates map[string]*Candidate
	claimed    []string
	viewOnly   int64
	pendingVO  []*Candidate // view-only items, emitted last with overlap removed
	cleanable  []*Candidate

	sizeJobs chan func()
	sizeWG   sync.WaitGroup

	agg *aggregator
}

const trackDepth = 7

var bundleExts = map[string]bool{
	".app": true, ".photoslibrary": true, ".photolibrary": true, ".musiclibrary": true, ".tvlibrary": true,
	".fcpbundle": true, ".logicx": true, ".band": true, ".imovielibrary": true, ".sparsebundle": true,
	".pages": true, ".key": true, ".numbers": true, ".xcarchive": true, ".framework": true, ".bundle": true,
	".plugin": true, ".kext": true, ".rtfd": true, ".lrlibrary": true, ".lrdata": true, ".vmwarevm": true,
	".pvm": true, ".utm": true,
}

// Run performs a scan and closes events when finished.
func Run(ctx context.Context, o Options, events chan<- Event) {
	defer close(events)
	if o.Workers <= 0 {
		o.Workers = runtime.NumCPU() * 2
		if o.Workers < 4 {
			o.Workers = 4
		}
		if o.Workers > 64 {
			o.Workers = 64
		}
	}
	if o.LargeDirSize <= 0 {
		o.LargeDirSize = 500 << 20
	}
	if o.LargeFileSize <= 0 {
		o.LargeFileSize = 1 << 30
	}
	s := &scan{
		o: o, ctx: ctx, events: events, started: time.Now(), now: time.Now(),
		m:          rules.NewMatcher(o.Info.OS, o.Rules),
		aggregates: map[string]*Candidate{},
		sizeJobs:   make(chan func(), 4096),
	}
	s.current.Store("")
	s.phase.Store("Starting")
	if o.Deep {
		s.agg = newAggregator()
	}

	sizers := o.Workers / 2
	if sizers < 2 {
		sizers = 2
	}
	var sizerWG sync.WaitGroup
	for i := 0; i < sizers; i++ {
		sizerWG.Add(1)
		go func() {
			defer sizerWG.Done()
			for job := range s.sizeJobs {
				job()
				s.sizeWG.Done()
			}
		}()
	}

	tickDone := make(chan struct{})
	go s.ticker(tickDone)

	if o.IncludeGlobal || o.Deep {
		s.phase.Store("Checking caches")
		s.probeGlobals()
	}
	s.phase.Store("Scanning")
	s.walk(dedupeRoots(o.Roots))

	s.phase.Store("Measuring")
	s.sizeWG.Wait()
	if s.agg != nil && ctx.Err() == nil {
		s.phase.Store("Finding large folders")
		s.emitLargeFolders()
	}
	s.emitAggregates()
	s.flushViewOnly()
	close(s.sizeJobs)
	sizerWG.Wait()
	close(tickDone)

	sum := &Summary{Progress: s.snapshot(), Skipped: s.skipped.Load(), Cancelled: ctx.Err() != nil}
	s.mu.Lock()
	sum.Unreadable = append(sum.Unreadable, s.unreadable...)
	sum.RootErrors = append(sum.RootErrors, s.rootErrs...)
	sum.ViewOnlySum = s.viewOnly
	s.mu.Unlock()
	events <- Event{Done: sum}
}

func (s *scan) snapshot() Progress {
	cur, _ := s.current.Load().(string)
	ph, _ := s.phase.Load().(string)
	return Progress{
		Phase: ph, Dirs: s.dirs.Load(), Files: s.files.Load(), Bytes: s.bytes.Load(),
		Found: s.found.Load(), FoundBytes: s.foundBytes.Load(), Errors: s.errs.Load(),
		Current: cur, Elapsed: time.Since(s.started),
	}
}

func (s *scan) ticker(done <-chan struct{}) {
	t := time.NewTicker(80 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-done:
			return
		case <-t.C:
			p := s.snapshot()
			select {
			case s.events <- Event{Progress: &p}:
			default: // UI busy: drop this frame
			}
		}
	}
}

func (s *scan) emit(c *Candidate) {
	c.ID = int(s.nextID.Add(1))
	if c.Name == "" {
		c.Name = filepath.Base(c.Path)
	}
	c.finish()
	if c.ViewOnly {
		s.mu.Lock()
		s.pendingVO = append(s.pendingVO, c)
		s.mu.Unlock()
		return
	}
	s.found.Add(1)
	s.foundBytes.Add(c.Reclaim)
	if len(c.Members) == 0 {
		s.mu.Lock()
		s.cleanable = append(s.cleanable, c)
		s.mu.Unlock()
	}
	s.send(c)
}

func (s *scan) send(c *Candidate) {
	select {
	case s.events <- Event{Found: c}:
	case <-s.ctx.Done():
	}
}

func (s *scan) submit(job func()) {
	s.sizeWG.Add(1)
	select {
	case s.sizeJobs <- job:
	case <-s.ctx.Done():
		s.sizeWG.Done()
	}
}

func (s *scan) noteUnreadable(p string) {
	s.errs.Add(1)
	s.mu.Lock()
	if len(s.unreadable) < 8 {
		s.unreadable = append(s.unreadable, p)
	}
	s.mu.Unlock()
}

// ---------------------------------------------------------------- walking

type dirJob struct {
	path      string
	depth     int
	opaque    bool   // inside a macOS bundle: size only, no rules, no new nodes
	trackPath string // nearest tracked ancestor (deep scans)
}

type workQueue struct {
	mu      sync.Mutex
	cond    *sync.Cond
	items   []dirJob
	pending int
	stop    bool
}

func newQueue() *workQueue {
	q := &workQueue{}
	q.cond = sync.NewCond(&q.mu)
	return q
}

func (q *workQueue) push(j dirJob) {
	q.mu.Lock()
	q.items = append(q.items, j)
	q.pending++
	q.mu.Unlock()
	q.cond.Signal()
}

func (q *workQueue) pop() (dirJob, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 && q.pending > 0 && !q.stop {
		q.cond.Wait()
	}
	if q.stop || len(q.items) == 0 {
		return dirJob{}, false
	}
	j := q.items[len(q.items)-1]
	q.items = q.items[:len(q.items)-1]
	return j, true
}

func (q *workQueue) done() {
	q.mu.Lock()
	q.pending--
	if q.pending == 0 {
		q.cond.Broadcast()
	}
	q.mu.Unlock()
}

func (q *workQueue) halt() {
	q.mu.Lock()
	q.stop = true
	q.mu.Unlock()
	q.cond.Broadcast()
}

func (s *scan) walk(roots []string) {
	q := newQueue()
	for _, r := range roots {
		v := s.o.Guard.CheckScannable(r)
		if !v.Allowed {
			s.mu.Lock()
			s.rootErrs = append(s.rootErrs, s.o.Info.Pretty(r)+": "+v.Reason)
			s.mu.Unlock()
			continue
		}
		fi, err := os.Stat(v.Canonical)
		if err != nil || !fi.IsDir() {
			s.mu.Lock()
			s.rootErrs = append(s.rootErrs, s.o.Info.Pretty(r)+": not a readable folder")
			s.mu.Unlock()
			continue
		}
		if s.agg != nil {
			s.agg.register(v.Canonical, "", 0, true)
		}
		q.push(dirJob{path: v.Canonical, trackPath: v.Canonical})
	}
	stopWatch := make(chan struct{})
	go func() {
		select {
		case <-s.ctx.Done():
			q.halt()
		case <-stopWatch:
		}
	}()
	var wg sync.WaitGroup
	for i := 0; i < s.o.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				j, ok := q.pop()
				if !ok {
					return
				}
				s.processDir(q, j)
				q.done()
			}
		}()
	}
	wg.Wait()
	close(stopWatch)
}

func (s *scan) processDir(q *workQueue, j dirJob) {
	if s.ctx.Err() != nil {
		return
	}
	s.current.Store(j.path)
	f, err := os.Open(j.path)
	if err != nil {
		s.noteUnreadable(j.path)
		return
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil && len(entries) == 0 {
		s.noteUnreadable(j.path)
		return
	}
	names := make(rules.Names, len(entries))
	for _, e := range entries {
		names[e.Name()] = struct{}{}
	}
	if names.Has(KeepMarker) {
		return
	}
	isDarwin := s.o.Info.OS == "darwin"
	var own int64
	for _, e := range entries {
		name := e.Name()
		if e.Type()&os.ModeSymlink != 0 {
			continue
		}
		full := filepath.Join(j.path, name)
		if e.IsDir() {
			s.dirs.Add(1)
			if checkReparse {
				if fi, err := e.Info(); err != nil || isLinkLike(fi) {
					continue
				}
			}
			if !s.o.Guard.ScanChild(full) {
				continue
			}
			bundle := isDarwin && bundleExts[strings.ToLower(filepath.Ext(name))]
			if bundle && s.agg == nil {
				continue // bundles are opaque; only deep scans size them
			}
			if !j.opaque && !bundle {
				if r, ev, ok := s.m.MatchDir(j.path, names, name); ok {
					s.onDirMatch(r, ev, j, full, names)
					continue
				}
			}
			if name == "node_modules" || name == "site-packages" || name == "dist-packages" {
				// Not a project's dependency folder (no package.json next to it):
				// this is a global install prefix such as lib/node_modules of a
				// Node installation. Its contents are installed software.
				continue
			}
			child := dirJob{path: full, depth: j.depth + 1, opaque: j.opaque || bundle, trackPath: j.trackPath}
			if s.agg != nil && !j.opaque && child.depth <= trackDepth {
				s.agg.register(full, j.trackPath, child.depth, false)
				child.trackPath = full
			}
			q.push(child)
			continue
		}
		fi, err := e.Info()
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		s.files.Add(1)
		s.bytes.Add(fi.Size())
		if !j.opaque {
			if r, ev, ok := s.m.MatchFile(j.path, names, name, fi, s.now); ok {
				s.onFileMatch(r, ev, j, full, fi, names)
				continue
			}
			if s.agg != nil && fi.Size() >= s.o.LargeFileSize {
				s.emitLargeFile(full, fi)
			}
		}
		if s.agg != nil {
			alloc, _, _, _ := statInfo(fi)
			own += alloc
		}
	}
	if s.agg != nil {
		s.agg.addOwn(j.trackPath, own)
	}
}

// ---------------------------------------------------------------- matches

func (s *scan) onDirMatch(r *rules.Rule, ev rules.Evidence, j dirJob, full string, parentNames rules.Names) {
	v := s.o.Guard.CheckDeletable(full)
	if !v.Allowed {
		s.skipped.Add(1)
		return
	}
	if _, err := os.Lstat(filepath.Join(full, ".git")); err == nil {
		s.skipped.Add(1) // a repository is never junk
		return
	}
	fi, err := os.Lstat(full)
	if err != nil {
		return
	}
	project := j.path
	if r.MarkerLevel == 2 {
		project = filepath.Dir(j.path)
	}
	c := &Candidate{Path: v.Canonical, Rule: r, Risk: r.Risk, IsDir: true, Evidence: ev, Stat: fi,
		ModTime: fi.ModTime(), Project: project, Group: project}
	s.submit(func() {
		ts := measure(s.ctx, c.Path, s.o.Guard, false)
		if ts.hasVCS || ts.hasKeep {
			s.skipped.Add(1)
			return
		}
		s.applySize(c, ts)
		if !s.gitGate(c) {
			return
		}
		c.LastActivity = s.projectActivity(project, parentNames, ev.Marker)
		if c.LastActivity.IsZero() {
			c.LastActivity = ts.newest
		}
		c.Stale = s.isStale(c.LastActivity)
		if c.Reclaim < s.o.MinSize {
			return
		}
		s.emit(c)
	})
}

func (s *scan) onFileMatch(r *rules.Rule, ev rules.Evidence, j dirJob, full string, fi os.FileInfo, parentNames rules.Names) {
	v := s.o.Guard.CheckDeletable(full)
	if !v.Allowed {
		s.skipped.Add(1)
		return
	}
	if r.Aggregate {
		s.mu.Lock()
		c := s.aggregates[r.ID]
		if c == nil {
			c = &Candidate{Path: j.path, Name: r.Name, Rule: r, Risk: r.Risk, Group: GroupClutter, Stale: true}
			s.aggregates[r.ID] = c
		}
		ts := measureFile(fi)
		c.Members = append(c.Members, Member{Path: v.Canonical, Size: ts.reclaim, Stat: fi})
		c.Files++
		c.Apparent += ts.apparent
		c.Allocated += ts.allocated
		c.Reclaim += ts.reclaim
		if fi.ModTime().After(c.ModTime) {
			c.ModTime = fi.ModTime()
		}
		s.mu.Unlock()
		return
	}
	c := &Candidate{Path: v.Canonical, Rule: r, Risk: r.Risk, Evidence: ev, Stat: fi, ModTime: fi.ModTime(),
		Group: GroupClutter, Stale: true}
	if len(r.MarkersAny) > 0 {
		c.Project, c.Group = j.path, j.path
	}
	s.submit(func() {
		s.applySize(c, measureFile(fi))
		if !s.gitGate(c) {
			return
		}
		if c.Project != "" {
			c.LastActivity = s.projectActivity(c.Project, parentNames, ev.Marker)
			c.Stale = s.isStale(c.LastActivity)
		}
		s.emit(c)
	})
}

// gitGate drops candidates that contain tracked files and raises generic
// names to Caution when git cannot confirm they are ignored.
func (s *scan) gitGate(c *Candidate) bool {
	if s.o.Git == nil {
		if c.Rule.RequiresVCSIgnored {
			c.Risk = rules.Caution
			c.Notes = append(c.Notes, "git status unknown: generic folder name")
		}
		return true
	}
	c.Git = s.o.Git.Check(s.ctx, c.Path)
	switch c.Git {
	case gitinfo.Tracked:
		s.skipped.Add(1)
		return false
	case gitinfo.Unknown:
		if c.Rule.RequiresVCSIgnored {
			c.Risk = rules.Caution
			c.Notes = append(c.Notes, "git could not confirm this folder is ignored")
		}
	case gitinfo.NotInRepo:
		if c.Rule.RequiresVCSIgnored {
			c.Risk = rules.Caution
			c.Notes = append(c.Notes, "not in a git repo: cannot confirm this generic folder is build output")
		}
	}
	return true
}

func (s *scan) applySize(c *Candidate, ts treeSize) {
	c.Files, c.Apparent, c.Allocated, c.Reclaim, c.Partial = ts.files, ts.apparent, ts.allocated, ts.reclaim, ts.partial
	c.Hardlinked = ts.hardlinked
	if ts.hardlinked > 0 {
		c.Notes = append(c.Notes, "some files are hard-linked elsewhere (e.g. a pnpm store); only unshared bytes count as reclaimable")
	}
	if ts.partial {
		c.Notes = append(c.Notes, "some contents could not be read; size is a minimum")
	}
}

func (s *scan) isStale(t time.Time) bool {
	if s.o.StaleDays <= 0 {
		return true
	}
	return !t.IsZero() && s.now.Sub(t) > time.Duration(s.o.StaleDays)*24*time.Hour
}

// projectActivity is the newest modification time among the project's
// manifest/lock files and its git index.
func (s *scan) projectActivity(project string, names rules.Names, marker string) time.Time {
	var newest time.Time
	consider := func(p string) {
		if fi, err := os.Stat(p); err == nil && fi.ModTime().After(newest) {
			newest = fi.ModTime()
		}
	}
	for _, a := range rules.ActivityFiles {
		if names == nil || names.Has(a) {
			consider(filepath.Join(project, a))
		}
	}
	if marker != "" {
		consider(marker)
	}
	if s.o.Git != nil {
		if root := s.o.Git.Root(project); root != "" {
			consider(filepath.Join(root, ".git", "index"))
			consider(filepath.Join(root, ".git", "HEAD"))
		}
	}
	return newest
}

func (s *scan) emitAggregates() {
	s.mu.Lock()
	aggs := make([]*Candidate, 0, len(s.aggregates))
	for _, c := range s.aggregates {
		aggs = append(aggs, c)
	}
	s.mu.Unlock()
	for _, c := range aggs {
		if len(c.Members) == 0 || c.Reclaim == 0 {
			continue
		}
		c.Path = commonParent(c.Members)
		c.Name = c.Rule.Name
		c.Notes = append(c.Notes, plural(len(c.Members), "file")+" across your scanned folders")
		s.emit(c)
	}
}

// ---------------------------------------------------------------- globals

func (s *scan) isClaimed(p string) bool {
	k := s.fold(p)
	s.mu.Lock()
	defer s.mu.Unlock()
	sep := string(filepath.Separator)
	for _, c := range s.claimed {
		if k == c || strings.HasPrefix(k, c+sep) || strings.HasPrefix(c, k+sep) {
			return true
		}
	}
	return false
}

func (s *scan) claim(p string) {
	s.mu.Lock()
	s.claimed = append(s.claimed, s.fold(p))
	s.mu.Unlock()
}

func (s *scan) fold(p string) string {
	if s.o.Info.CaseInsensitive() {
		return strings.ToLower(p)
	}
	return p
}

func (s *scan) expandPaths(r *rules.Rule) []string {
	var out []string
	for _, raw := range r.PathsFor(s.o.Info.OS) {
		p := s.o.Info.Expand(raw)
		if p == "" {
			continue
		}
		if strings.ContainsAny(p, "*?[") {
			matches, _ := filepath.Glob(p)
			out = append(out, matches...)
			continue
		}
		out = append(out, p)
	}
	return out
}

func (s *scan) probeGlobals() {
	global := s.m.Global()
	// Exact paths claim first so the broad "children of ~/Library/Caches"
	// style rules never double-count a cache another rule already owns.
	order := func(r *rules.Rule) int {
		n := 0
		if r.Deep {
			n += 2
		}
		if r.Kind == rules.KindGlobalChildren {
			n++
		}
		return n
	}
	sorted := append([]*rules.Rule{}, global...)
	sort.SliceStable(sorted, func(i, j int) bool { return order(sorted[i]) < order(sorted[j]) })
	for _, r := range sorted {
		if s.ctx.Err() != nil {
			return
		}
		for _, p := range s.expandPaths(r) {
			fi, err := os.Lstat(p)
			if err != nil || isLinkLike(fi) {
				continue
			}
			if r.Kind == rules.KindGlobal {
				s.probeExact(r, p, fi)
			} else if fi.IsDir() {
				s.probeChildren(r, p)
			}
		}
	}
}

func (s *scan) groupFor(r *rules.Rule) string {
	switch {
	case r.ViewOnly:
		return GroupLarge
	case r.Category == "system" || r.Category == "browser":
		return GroupSystem
	default:
		return GroupDevCaches
	}
}

func (s *scan) probeExact(r *rules.Rule, p string, fi os.FileInfo) {
	s.current.Store(p)
	if r.ViewOnly {
		c := &Candidate{Path: p, Rule: r, ViewOnly: true, IsDir: fi.IsDir(), Stat: fi, ModTime: fi.ModTime(), Group: GroupLarge}
		s.submit(func() {
			if fi.IsDir() {
				s.applySize(c, measure(s.ctx, p, s.o.Guard, true))
			} else {
				s.applySize(c, measureFile(fi))
			}
			if c.Reclaim > 0 {
				s.emit(c)
			}
		})
		return
	}
	if s.isClaimed(p) {
		return
	}
	s.o.Guard.AllowExact(p, r.Name)
	v := s.o.Guard.CheckDeletable(p)
	if !v.Allowed {
		s.skipped.Add(1)
		return
	}
	s.claim(v.Canonical)
	c := &Candidate{Path: v.Canonical, Rule: r, Risk: r.Risk, IsDir: fi.IsDir(), Stat: fi, ModTime: fi.ModTime(), Group: s.groupFor(r)}
	s.submit(func() {
		if fi.IsDir() {
			ts := measure(s.ctx, c.Path, s.o.Guard, false)
			if ts.hasKeep || ts.hasVCS {
				s.skipped.Add(1)
				return
			}
			s.applySize(c, ts)
		} else {
			s.applySize(c, measureFile(fi))
		}
		if c.Reclaim < s.o.MinSize {
			return
		}
		s.emit(c)
	})
}

func (s *scan) probeChildren(r *rules.Rule, parent string) {
	entries, err := os.ReadDir(parent)
	if err != nil {
		if os.IsPermission(err) {
			s.noteUnreadable(parent)
		}
		return
	}
	if !r.ViewOnly {
		if s.isClaimed(parent) && !r.Deep {
			return
		}
		s.o.Guard.AllowChildren(parent, r.Name)
	}
	for _, e := range entries {
		name := e.Name()
		if r.OnlyHidden && !strings.HasPrefix(name, ".") {
			continue
		}
		if !r.OnlyHidden && name == ".DS_Store" {
			continue
		}
		if rules.MatchChildName(r.SkipChildren, name) {
			continue
		}
		full := filepath.Join(parent, name)
		fi, err := os.Lstat(full)
		if err != nil || isLinkLike(fi) {
			continue
		}
		if r.OnlyHidden && !fi.IsDir() {
			continue
		}
		if s.o.Info.OS != "windows" && s.o.Info.UID >= 0 {
			if _, _, _, uid := statInfo(fi); uid >= 0 && uid != s.o.Info.UID {
				continue // never offer another account's files (shared /tmp)
			}
		}
		if r.ViewOnly {
			if s.o.Guard.IsForbidden(full) {
				continue
			}
		} else {
			if s.isClaimed(full) {
				continue
			}
			v := s.o.Guard.CheckDeletable(full)
			if !v.Allowed {
				s.skipped.Add(1)
				continue
			}
			full = v.Canonical
		}
		c := &Candidate{Path: full, Rule: r, Risk: r.Risk, ViewOnly: r.ViewOnly, IsDir: fi.IsDir(), Stat: fi,
			ModTime: fi.ModTime(), Group: s.groupFor(r)}
		fiCopy := fi
		s.submit(func() {
			s.current.Store(c.Path)
			var ts treeSize
			if fiCopy.IsDir() {
				ts = measure(s.ctx, c.Path, s.o.Guard, false)
				if !c.ViewOnly && (ts.hasKeep || ts.hasVCS) {
					s.skipped.Add(1)
					return
				}
			} else {
				ts = measureFile(fiCopy)
			}
			if ts.newest.IsZero() {
				ts.newest = fiCopy.ModTime()
			}
			if r.MinAge > 0 && s.now.Sub(ts.newest) < r.MinAge {
				return
			}
			s.applySize(c, ts)
			c.LastActivity = ts.newest
			c.Stale = s.isStale(ts.newest)
			if r.ViewOnly {
				if c.Reclaim < r.MinItemSize || c.Reclaim == 0 {
					return
				}
			} else if c.Reclaim < s.o.MinSize {
				return
			}
			s.emit(c)
		})
	}
}

// ---------------------------------------------------------------- large items

var largeFileRule = &rules.Rule{ID: "large-file", Name: "Large file", Category: "large", ViewOnly: true,
	Advice:      "not junk by itself: open its folder (o) and decide",
	Description: "A single file over the large-file threshold."}

var largeDirRule = &rules.Rule{ID: "large-folder", Name: "High-storage folder", Category: "large", ViewOnly: true,
	Advice:      "not junk by itself: open it (o) and decide what to keep",
	Description: "A folder holding a lot of data that no junk rule claims."}

func (s *scan) emitLargeFile(full string, fi os.FileInfo) {
	c := &Candidate{Path: full, Rule: largeFileRule, ViewOnly: true, Stat: fi, ModTime: fi.ModTime(), Group: GroupLarge}
	s.applySize(c, measureFile(fi))
	s.emit(c)
}

func (s *scan) emitLargeFolders() {
	for _, n := range s.agg.large(s.o.LargeDirSize) {
		if s.o.Info.IsMountPoint(n.path) || s.isAnchor(n.path) {
			continue
		}
		fi, err := os.Lstat(n.path)
		if err != nil {
			continue
		}
		c := &Candidate{Path: n.path, Rule: largeDirRule, ViewOnly: true, IsDir: true, Stat: fi, ModTime: fi.ModTime(),
			Group: GroupLarge, Apparent: n.total, Allocated: n.total, Reclaim: n.total}
		if n.reported > 0 {
			c.Notes = append(c.Notes, "includes large subfolders listed separately")
		}
		s.emit(c)
	}
}

// flushViewOnly emits the view-only items with sizes that do not overlap
// anything listed elsewhere: a heavy folder such as ~/.npm reports only what
// remains after the cleanable caches inside it (and nested view-only
// folders), so totals are never double counted. Items whose remainder falls
// below their threshold are dropped because everything notable inside them
// is already listed.
func (s *scan) flushViewOnly() {
	s.mu.Lock()
	pending := s.pendingVO
	clean := s.cleanable
	s.mu.Unlock()
	sep := string(filepath.Separator)
	inside := func(child, parent string) bool {
		c, p := s.fold(child), s.fold(parent)
		return strings.HasPrefix(c, strings.TrimSuffix(p, sep)+sep)
	}
	// deepest first, so nested view-only folders are settled before parents
	sort.SliceStable(pending, func(i, j int) bool {
		return strings.Count(pending[i].Path, sep) > strings.Count(pending[j].Path, sep)
	})
	var kept []*Candidate
	for _, v := range pending {
		if !v.IsDir {
			kept = append(kept, v)
			continue
		}
		var inner int64
		if v.Rule != largeDirRule { // the large-folder aggregator never counts cleanable items
			for _, c := range clean {
				if inside(c.Path, v.Path) {
					inner += c.Reclaim
				}
			}
		}
		for _, k := range kept {
			if k.IsDir && inside(k.Path, v.Path) {
				inner += k.Reclaim
			}
		}
		if inner <= 0 {
			kept = append(kept, v)
			continue
		}
		residual := v.Reclaim - inner
		min := s.o.LargeDirSize
		if v.Rule != nil && v.Rule.MinItemSize > 0 {
			min = v.Rule.MinItemSize
		}
		if residual < min {
			continue
		}
		total := v.Reclaim
		v.Reclaim, v.Allocated = residual, residual
		if v.Apparent > residual {
			v.Apparent = residual
		}
		v.Notes = append(v.Notes[:0:0], fmt.Sprintf("%s in total; %s inside is listed separately", util.Bytes(total), util.Bytes(inner)))
		kept = append(kept, v)
	}
	for _, v := range kept {
		s.mu.Lock()
		s.viewOnly += v.Reclaim
		s.mu.Unlock()
		s.send(v)
	}
}

func (s *scan) isAnchor(p string) bool {
	for _, e := range s.o.Guard.Entries() {
		if e.Tier == safety.Tier2 && s.fold(e.Path) == s.fold(p) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- helpers

func dedupeRoots(roots []string) []string {
	var clean []string
	for _, r := range roots {
		if a, err := filepath.Abs(r); err == nil {
			clean = append(clean, filepath.Clean(a))
		}
	}
	sort.Strings(clean)
	var out []string
	sep := string(filepath.Separator)
	for _, r := range clean {
		dup := false
		for _, o := range out {
			if r == o || strings.HasPrefix(r, strings.TrimSuffix(o, sep)+sep) {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, r)
		}
	}
	return out
}

func commonParent(ms []Member) string {
	if len(ms) == 0 {
		return ""
	}
	prefix := filepath.Dir(ms[0].Path)
	sep := string(filepath.Separator)
	for _, m := range ms[1:] {
		d := filepath.Dir(m.Path)
		for prefix != "" && d != prefix && !strings.HasPrefix(d, strings.TrimSuffix(prefix, sep)+sep) {
			parent := filepath.Dir(prefix)
			if parent == prefix {
				return prefix
			}
			prefix = parent
		}
	}
	return prefix
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return itoa(n) + " " + word + "s"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
