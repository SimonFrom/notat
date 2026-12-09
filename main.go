package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/config"
	"github.com/SimonFrom/notat/internal/ui"
)

func main() {
	configPath, err := config.DefaultPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, "notat:", err)
		os.Exit(1)
	}
	if _, err := tea.NewProgram(ui.New(configPath)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "notat:", err)
		os.Exit(1)
	}
}
