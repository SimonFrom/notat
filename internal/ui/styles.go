package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

var styles = struct {
	treeHeader, treeDir, treeOpen, treeCursor, treeCursorBlurred lipgloss.Style
	separator, faint, title                                      lipgloss.Style
	statusBar, saved, unsaved                                    lipgloss.Style
	message, errorMsg, prompt                                    lipgloss.Style
}{
	treeHeader:        lipgloss.NewStyle().Bold(true),
	treeDir:           lipgloss.NewStyle().Foreground(lipgloss.Color("12")),
	treeOpen:          lipgloss.NewStyle().Bold(true),
	treeCursor:        lipgloss.NewStyle().Reverse(true),
	treeCursorBlurred: lipgloss.NewStyle().Background(lipgloss.Color("8")),
	separator:         lipgloss.NewStyle().Foreground(lipgloss.Color("8")),
	faint:             lipgloss.NewStyle().Faint(true),
	title:             lipgloss.NewStyle().Bold(true),
	statusBar:         lipgloss.NewStyle().Background(lipgloss.Color("8")).Foreground(lipgloss.Color("15")),
	saved:             lipgloss.NewStyle().Background(lipgloss.Color("8")).Foreground(lipgloss.Color("10")),
	unsaved:           lipgloss.NewStyle().Background(lipgloss.Color("8")).Foreground(lipgloss.Color("11")),
	message:           lipgloss.NewStyle().Foreground(lipgloss.Color("10")),
	errorMsg:          lipgloss.NewStyle().Foreground(lipgloss.Color("9")),
	prompt:            lipgloss.NewStyle().Bold(true),
}

// pad fills s with spaces up to width columns.
func pad(s string, width int) string {
	if w := lipgloss.Width(s); w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

// truncate shortens plain (unstyled) text to width columns, ending with "…".
func truncate(s string, width int) string {
	if lipgloss.Width(s) <= width {
		return s
	}
	if width <= 0 {
		return ""
	}
	runes := []rune(s)
	for len(runes) > 0 && lipgloss.Width(string(runes))+1 > width {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "…"
}

func clamp(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	return min(max(v, lo), hi)
}
