//go:build !darwin && !linux && !windows

package cleaner

import "github.com/avik-root/SmartTrash/internal/platform"

type noTrash struct{}

func newTrasher(platform.Info) Trasher { return noTrash{} }

func (noTrash) Name() string                 { return "Trash" }
func (noTrash) Trash(string) (string, error) { return "", ErrNoTrash }
func (noTrash) Restore(string, string) error { return ErrNoTrash }
func (noTrash) Owns(string) bool             { return false }

func purgeTrashInfo(string) {}
