//go:build windows

package safety

import (
	"errors"
	"strings"

	"golang.org/x/sys/windows"
)

// platformClean normalises Windows paths: strips the \\?\ prefix, rejects
// UNC and device paths, and expands 8.3 short names (C:\PROGRA~1) so that
// protection checks cannot be bypassed with an alternate spelling.
func platformClean(p string) (string, error) {
	switch {
	case strings.HasPrefix(p, `\\?\UNC\`), strings.HasPrefix(p, `\\.\`):
		return "", errors.New("UNC and device paths are not supported")
	case strings.HasPrefix(p, `\\?\`):
		p = p[4:]
	case strings.HasPrefix(p, `\\`):
		return "", errors.New("network (UNC) paths are not supported")
	}
	if !strings.Contains(p, "~") {
		return p, nil
	}
	u, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return "", err
	}
	buf := make([]uint16, 1024)
	for {
		n, err := windows.GetLongPathName(u, &buf[0], uint32(len(buf)))
		if err != nil {
			// Path may not exist yet; a short-name component we cannot expand
			// is treated as unresolvable (fail closed).
			for _, part := range strings.Split(p, `\`) {
				if i := strings.Index(part, "~"); i > 0 && i < len(part)-1 && part[i+1] >= '0' && part[i+1] <= '9' {
					return "", errors.New("cannot expand short (8.3) path name")
				}
			}
			return p, nil
		}
		if int(n) <= len(buf) {
			return windows.UTF16ToString(buf[:n]), nil
		}
		buf = make([]uint16, n)
	}
}
