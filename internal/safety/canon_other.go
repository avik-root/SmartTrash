//go:build !windows

package safety

func platformClean(p string) (string, error) { return p, nil }
