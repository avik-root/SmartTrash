// Package ops holds operations shared by the terminal UI and the web UI:
// undoing and purging history sessions, and revealing paths in the file
// manager. Callers are responsible for asking the user first.
package ops

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/avik-root/SmartTrash/internal/app"
	"github.com/avik-root/SmartTrash/internal/cleaner"
	"github.com/avik-root/SmartTrash/internal/history"
)

// Restorable returns the items of a session that are still in the trash.
func Restorable(env *app.Env, id string) ([]history.Item, int64, error) {
	_, items, err := history.Load(env.StateDir, id)
	if err != nil {
		return nil, 0, err
	}
	var out []history.Item
	var bytes int64
	for _, it := range items {
		if it.Status != "done" || it.TrashPath == "" || it.Restored || it.Purged {
			continue
		}
		if _, err := os.Lstat(it.TrashPath); err != nil {
			continue
		}
		out = append(out, it)
		bytes += it.Bytes
	}
	return out, bytes, nil
}

// Undo restores everything a session moved to the trash.
func Undo(env *app.Env, id string) (restored, failed int, err error) {
	items, _, err := Restorable(env, id)
	if err != nil {
		return 0, 0, err
	}
	cl := cleaner.New(env.Info, env.Guard(), cleaner.ModeTrash, nil)
	for _, it := range items {
		if _, err := cl.Restore(it.TrashPath, it.Path); err != nil {
			failed++
			continue
		}
		_ = history.AppendTo(env.StateDir, id, history.Record{Type: "restored", Path: it.Path})
		restored++
	}
	return restored, failed, nil
}

// Purge permanently deletes the items a session moved to the trash. Only
// items SmartTrash itself put there are touched.
func Purge(env *app.Env, id string) (purged, failed int, bytes int64, err error) {
	items, _, err := Restorable(env, id)
	if err != nil {
		return 0, 0, 0, err
	}
	cl := cleaner.New(env.Info, env.Guard(), cleaner.ModePermanent, nil)
	for _, it := range items {
		if err := cl.Purge(context.Background(), it.TrashPath); err != nil {
			failed++
			continue
		}
		_ = history.AppendTo(env.StateDir, id, history.Record{Type: "purged", Path: it.Path})
		purged++
		bytes += it.Bytes
	}
	return purged, failed, bytes, nil
}

// Reveal shows a path in the system file manager.
func Reveal(p string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", "-R", p)
	case "windows":
		cmd = exec.Command("explorer", "/select,", p)
	default:
		target := p
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			target = filepath.Dir(p)
		}
		cmd = exec.Command("xdg-open", target)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
