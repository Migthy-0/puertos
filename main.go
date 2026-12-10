// Command puertos is a terminal app that shows which processes are
// listening on the machine and lets you stop them.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"openports/internal/ui"
)

func main() {
	p := tea.NewProgram(ui.New(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "puertos:", err)
		os.Exit(1)
	}
}
