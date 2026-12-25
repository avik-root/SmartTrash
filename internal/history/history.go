// Package history keeps an append-only journal of every clean session.
// Entries are written before and after each operation, so even a crash
// leaves an accurate record for undo and purge.
package history

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/avik-root/SmartTrash/internal/cleaner"
)

// Record is one journal line.
type Record struct {
	Type      string    `json:"type"` // session | start | result | restored | purged | end
	Time      time.Time `json:"time"`
	Session   string    `json:"session,omitempty"`
	Mode      string    `json:"mode,omitempty"`
	Scope     string    `json:"scope,omitempty"`
	Version   string    `json:"version,omitempty"`
	Path      string    `json:"path,omitempty"`
	RuleID    string    `json:"rule,omitempty"`
	Status    string    `json:"status,omitempty"`
	Reason    string    `json:"reason,omitempty"`
	TrashPath string    `json:"trash_path,omitempty"`
	Bytes     int64     `json:"bytes,omitempty"`
	IsDir     bool      `json:"is_dir,omitempty"`
}

// Session summarises one journal file.
type Session struct {
	ID       string
	Started  time.Time
	Mode     string
	Scope    string
	Done     int
	Failed   int
	Skipped  int
	Restored int
	Purged   int
	Bytes    int64
	File     string
}

// Item is the final state of one path in a session.
type Item struct {
	Path      string
	RuleID    string
	Status    string
	Reason    string
	TrashPath string
	Bytes     int64
	Restored  bool
	Purged    bool
}

// Journal writes one session.
type Journal struct {
	mu   sync.Mutex
	f    *os.File
	ID   string
	file string
}

// Open starts a new session journal in dir.
func Open(dir, mode, scope, version string) (*Journal, error) {
	if err := os.MkdirAll(filepath.Join(dir, "sessions"), 0o700); err != nil {
		return nil, err
	}
	id := time.Now().Format("20060102-150405")
	file := filepath.Join(dir, "sessions", id+".jsonl")
	for i := 2; ; i++ {
		if _, err := os.Stat(file); os.IsNotExist(err) {
			break
		}
		id = fmt.Sprintf("%s-%d", time.Now().Format("20060102-150405"), i)
		file = filepath.Join(dir, "sessions", id+".jsonl")
	}
	f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	j := &Journal{f: f, ID: id, file: file}
	j.write(Record{Type: "session", Session: id, Mode: mode, Scope: scope, Version: version})
	return j, nil
}

func (j *Journal) write(r Record) {
	if j == nil || j.f == nil {
		return
	}
	r.Time = time.Now()
	b, err := json.Marshal(r)
	if err != nil {
		return
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	_, _ = j.f.Write(append(b, '\n'))
	_ = j.f.Sync()
}

// Started implements cleaner.Recorder.
func (j *Journal) Started(path, ruleID string) {
	j.write(Record{Type: "start", Path: path, RuleID: ruleID})
}

// Finished implements cleaner.Recorder.
func (j *Journal) Finished(r cleaner.Result) {
	j.write(Record{Type: "result", Path: r.Path, RuleID: r.RuleID, Status: string(r.Status), Reason: r.Reason,
		TrashPath: r.TrashPath, Bytes: r.Bytes, IsDir: r.IsDir})
}

// Close ends the session; empty sessions are removed.
func (j *Journal) Close() {
	if j == nil || j.f == nil {
		return
	}
	j.write(Record{Type: "end"})
	j.f.Close()
	if s, _, err := load(j.file); err == nil && s.Done+s.Failed == 0 {
		os.Remove(j.file)
	}
}

// AppendTo adds a record (restored/purged) to an existing session file.
func AppendTo(dir, id string, r Record) error {
	file := filepath.Join(dir, "sessions", id+".jsonl")
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	r.Time = time.Now()
	b, _ := json.Marshal(r)
	_, err = f.Write(append(b, '\n'))
	return err
}

// List returns sessions, newest first.
func List(dir string) ([]Session, error) {
	files, err := filepath.Glob(filepath.Join(dir, "sessions", "*.jsonl"))
	if err != nil {
		return nil, err
	}
	var out []Session
	for _, f := range files {
		if s, _, err := load(f); err == nil {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Started.After(out[j].Started) })
	return out, nil
}

// Load returns one session and the final state of its items.
func Load(dir, id string) (Session, []Item, error) {
	if strings.ContainsAny(id, `/\`) || id == "" {
		return Session{}, nil, fmt.Errorf("invalid session id %q", id)
	}
	return load(filepath.Join(dir, "sessions", id+".jsonl"))
}

func load(file string) (Session, []Item, error) {
	f, err := os.Open(file)
	if err != nil {
		return Session{}, nil, err
	}
	defer f.Close()
	s := Session{File: file, ID: strings.TrimSuffix(filepath.Base(file), ".jsonl")}
	byPath := map[string]*Item{}
	var order []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		var r Record
		if json.Unmarshal(sc.Bytes(), &r) != nil {
			continue
		}
		switch r.Type {
		case "session":
			s.Started, s.Mode, s.Scope = r.Time, r.Mode, r.Scope
		case "start":
			if _, ok := byPath[r.Path]; !ok {
				byPath[r.Path] = &Item{Path: r.Path, RuleID: r.RuleID, Status: "interrupted"}
				order = append(order, r.Path)
			}
		case "result":
			it, ok := byPath[r.Path]
			if !ok {
				it = &Item{Path: r.Path}
				byPath[r.Path] = it
				order = append(order, r.Path)
			}
			it.RuleID, it.Status, it.Reason, it.TrashPath, it.Bytes = r.RuleID, r.Status, r.Reason, r.TrashPath, r.Bytes
		case "restored":
			if it, ok := byPath[r.Path]; ok {
				it.Restored = true
			}
		case "purged":
			if it, ok := byPath[r.Path]; ok {
				it.Purged = true
			}
		}
	}
	items := make([]Item, 0, len(order))
	for _, p := range order {
		it := byPath[p]
		switch it.Status {
		case "done":
			s.Done++
			s.Bytes += it.Bytes
		case "failed", "interrupted":
			s.Failed++
		case "skipped":
			s.Skipped++
		}
		if it.Restored {
			s.Restored++
		}
		if it.Purged {
			s.Purged++
		}
		items = append(items, *it)
	}
	return s, items, sc.Err()
}

// Prune deletes journals older than the retention period.
func Prune(dir string, keepDays int) {
	if keepDays <= 0 {
		return
	}
	files, _ := filepath.Glob(filepath.Join(dir, "sessions", "*.jsonl"))
	cutoff := time.Now().Add(-time.Duration(keepDays) * 24 * time.Hour)
	for _, f := range files {
		if fi, err := os.Stat(f); err == nil && fi.ModTime().Before(cutoff) {
			os.Remove(f)
		}
	}
}
