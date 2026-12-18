package main

import (
	"fmt"
	"os"
	"runtime/debug"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/config"
	"github.com/SimonFrom/notat/internal/ui"
)

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		info, _ := debug.ReadBuildInfo()
		fmt.Println("notat", versionString(info))
		return
	}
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
