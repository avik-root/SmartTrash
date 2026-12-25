// Command smarttrash is an interactive, safety-first junk cleaner for
// developers on macOS, Linux and Windows.
package main

import (
	"os"

	"github.com/avik-root/SmartTrash/internal/cli"
	// Must initialize before Bubble Tea: settles the terminal background
	// so Bubble Tea's init does not stall for 5s on silent terminals.
	_ "github.com/avik-root/SmartTrash/internal/termbg"
)

func main() {
	os.Exit(cli.Execute())
}
