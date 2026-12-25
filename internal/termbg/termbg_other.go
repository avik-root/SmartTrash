//go:build !unix

package termbg

import "time"

// queryBackground is not attempted on Windows consoles; lipgloss would not
// query them either. A dark background is assumed.
func queryBackground(time.Duration) (dark, ok bool) { return false, false }
