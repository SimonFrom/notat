package ui

import (
	"strings"
	"testing"
)

func TestStatusBarKeybindHint(t *testing.T) {
	m, _ := setUp(t)
	bar := m.statusBar()
	if !strings.Contains(bar, "F1 Keybinds") || strings.Contains(bar, "?") {
		t.Errorf("status bar = %q", bar)
	}
}

func TestEditorSettingsFromConfig(t *testing.T) {
	m, _ := withConfig(t, "")
	if !m.editor.LineNumbers || m.editor.ScrollPastEnd != 25 {
		t.Errorf("defaults: line numbers %v, past end %d", m.editor.LineNumbers, m.editor.ScrollPastEnd)
	}
	m, _ = withConfig(t, "line_numbers = false\nscroll_past_end = 5\n")
	if m.editor.LineNumbers || m.editor.ScrollPastEnd != 5 {
		t.Errorf("from config: line numbers %v, past end %d", m.editor.LineNumbers, m.editor.ScrollPastEnd)
	}
}

func TestEnterContinuesList(t *testing.T) {
	m, _ := setUp(t)
	m, _ = press(t, m, "f", "n", "enter", "1. a", "enter", "b")
	if got := m.editor.Text(); got != "1. a\n2. b" {
		t.Errorf("Text = %q", got)
	}
}
