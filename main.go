package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"cal-tui/internal/store"
	"cal-tui/internal/ui"
)

func main() {
	// Any command-line argument switches cal-tui from the interactive
	// calendar into quick, one-shot shell commands (add, today, next, ...).
	if len(os.Args) > 1 {
		os.Exit(runCLI(os.Args[1:]))
	}

	unlock, err := store.Lock()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cal-tui: %v\n", err)
		os.Exit(1)
	}
	defer unlock()

	db, err := store.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cal-tui: cannot load calendar: %v\n", err)
		os.Exit(1)
	}
	// Optional user config: custom themes and presentation overrides.
	if err := store.LoadConfig(db); err != nil {
		fmt.Fprintf(os.Stderr, "cal-tui: config ignored: %v\n", err)
	}

	p := tea.NewProgram(ui.New(db), tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "cal-tui: %v\n", err)
		os.Exit(1)
	}
}
