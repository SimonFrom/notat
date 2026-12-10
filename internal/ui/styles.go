package ui

import (
	"image/color"
	"strings"

	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/editor"
	"github.com/SimonFrom/notat/internal/theme"
)

// styles are the UI's looks, made from the theme by useTheme.
var styles struct {
	treeHeader, treeDir, treeOpen, treeCursor, treeCursorBlurred lipgloss.Style
	separator, faint, title                                      lipgloss.Style
	statusBar, saved, unsaved                                    lipgloss.Style
	message, errorMsg, prompt                                    lipgloss.Style
	tabActive, tab, tabBeside                                    lipgloss.Style
	border, popupSelected, match, logo                           lipgloss.Style
	background, text                                             color.Color // nil: the terminal's own
	input                                                        textinput.Styles
}

// inputView draws a text field in the theme's colours.
func inputView(in textinput.Model) string {
	in.SetStyles(styles.input)
	return in.View()
}

func init() {
	t, _ := theme.Load("", theme.Default)
	useTheme(t)
}

// useTheme colours the whole app with t.
func useTheme(t theme.Theme) {
	editor.SetTheme(t)
	c := func(role string) color.Color {
		if v := t.Color(role); v != "" {
			return lipgloss.Color(v)
		}
		return nil
	}
	plain := lipgloss.NewStyle()
	fg := func(role string) lipgloss.Style {
		if col := c(role); col != nil {
			return plain.Foreground(col)
		}
		return plain
	}
	// A selected row has a background colour, or is reversed without one.
	picked := func(role string) lipgloss.Style {
		if col := c(role); col != nil {
			return plain.Background(col)
		}
		return plain.Reverse(true)
	}
	faint := plain.Faint(true)
	if col := c("faint"); col != nil {
		faint = plain.Foreground(col)
	}
	bar := plain.Background(c("bar")).Foreground(c("bar_text"))
	if c("bar") == nil {
		bar = plain.Reverse(true)
	}

	styles.treeHeader = plain.Bold(true)
	styles.treeDir = fg("folder")
	styles.treeOpen = fg("open_note").Bold(true)
	styles.treeCursor = picked("tree_selected")
	styles.treeCursorBlurred = picked("unfocused_selected")
	styles.separator = fg("separator")
	styles.faint = faint
	styles.title = plain.Bold(true)
	styles.logo = fg("heading1").Bold(true)
	styles.statusBar = bar
	styles.saved = bar.Foreground(c("saved"))
	styles.unsaved = bar.Foreground(c("unsaved"))
	styles.message = fg("message")
	styles.errorMsg = fg("error")
	styles.prompt = plain.Bold(true)
	styles.tabActive = picked("tab_active")
	styles.tab = faint
	if c("tab") != nil {
		styles.tab = fg("tab")
	}
	styles.tabBeside = fg("tab_beside").Bold(true)
	styles.border = fg("border")
	styles.popupSelected = picked("popup_selected")
	styles.match = fg("match").Bold(true)
	styles.background, styles.text = c("background"), c("text")

	// Text fields keep their usual look with the terminal's colours.
	styles.input = textinput.DefaultDarkStyles()
	if t.Name != theme.Default {
		text := fg("text")
		for _, st := range []*textinput.StyleState{&styles.input.Focused, &styles.input.Blurred} {
			st.Text, st.Prompt = text, text
			st.Placeholder, st.Suggestion = faint, faint
		}
		styles.input.Blurred.Text = faint
		if col := c("text"); col != nil {
			styles.input.Cursor.Color = col
		}
	}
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
