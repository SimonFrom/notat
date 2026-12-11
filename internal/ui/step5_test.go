package ui

import (
	"strings"
	"testing"
)

// The key hints moved from the bottom bar to the file tree in step 14.
func TestKeyHintsInFileTree(t *testing.T) {
	m, _ := setUp(t)
	if bar := m.statusBar(); strings.Contains(bar, "Keybinds") {
		t.Errorf("status bar = %q", bar)
	}
	view := m.View().Content
	for _, want := range []string{"F1  Keybinds", "F2  Markdown cheatsheet", "F3  Themes"} {
		if !strings.Contains(view, want) {
			t.Errorf("file tree is missing %q", want)
		}
	}
	m, _ = press(t, m, "ctrl+b") // hide the tree
	if strings.Contains(m.View().Content, "Keybinds") {
		t.Error("with the tree hidden, the hints are hidden too")
	}
	m, _ = press(t, m, "ctrl+b") // show it again
	if !strings.Contains(m.View().Content, "Keybinds") {
		t.Fatal("the hints should be back with the tree")
	}
	m.height = 8
	if strings.Contains(m.View().Content, "Keybinds") {
		t.Error("a low window has no room for the hints")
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
