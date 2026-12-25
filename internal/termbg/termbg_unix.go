//go:build unix

package termbg

import (
	"os"
	"time"

	xterm "github.com/charmbracelet/x/term"
	"golang.org/x/sys/unix"
)

// queryBackground asks the terminal for its background colour (OSC 11),
// followed by a cursor position request that every VT100-style terminal
// answers, so terminals without OSC 11 support end the wait immediately.
func queryBackground(timeout time.Duration) (dark, ok bool) {
	in, out := os.Stdin.Fd(), os.Stdout.Fd()
	if !xterm.IsTerminal(in) || !xterm.IsTerminal(out) {
		return false, false
	}
	state, err := xterm.MakeRaw(in)
	if err != nil {
		return false, false
	}
	defer func() { _ = xterm.Restore(in, state) }()
	if _, err := os.Stdout.WriteString("\x1b]11;?\x1b\\\x1b[6n"); err != nil {
		return false, false
	}
	fd := int(in)
	var buf []byte
	tmp := make([]byte, 256)
	deadline := time.Now().Add(timeout)
	for !cursorReport(buf) {
		left := time.Until(deadline)
		if left <= 0 {
			break
		}
		// select, not poll: poll does not work on terminal devices on macOS
		var rd unix.FdSet
		rd.Set(fd)
		tv := unix.NsecToTimeval(left.Nanoseconds())
		n, err := unix.Select(fd+1, &rd, nil, nil, &tv)
		if err == unix.EINTR {
			continue
		}
		if err != nil || n <= 0 {
			break
		}
		k, err := unix.Read(fd, tmp)
		if err != nil || k <= 0 {
			break
		}
		buf = append(buf, tmp[:k]...)
	}
	return parseOSC11(buf)
}
