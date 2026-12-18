package ui

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestUndoRedoKeys(t *testing.T) {
	m, _ := setUp(t)
	m, _ = press(t, m, "f", "n", "enter", "hello world")
	m, _ = press(t, m, "ctrl+s")
	m, _ = press(t, m, " again")
	if !m.dirty() {
		t.Fatal("should be unsaved after typing")
	}
	m, _ = press(t, m, "ctrl+z")
	if got := m.editor.Text(); got != "hello world" {
		t.Fatalf("after undo: %q", got)
	}
	if m.dirty() || !strings.Contains(m.statusBar(), "✓ Saved") {
		t.Error("undoing back to the saved text should show Saved")
	}
	m, _ = press(t, m, "ctrl+y")
	if got := m.editor.Text(); got != "hello world again" {
		t.Errorf("after redo: %q", got)
	}
	m, _ = press(t, m, "ctrl+z", "ctrl+z", "ctrl+z", "ctrl+z")
	if m.message != "Nothing to undo" {
		t.Errorf("message = %q", m.message)
	}
}

func TestWordAndJumpKeys(t *testing.T) {
	m, _ := setUp(t)
	m, _ = press(t, m, "f", "n", "enter", "one two three")
	m, _ = press(t, m, "ctrl+backspace")
	if got := m.editor.Text(); got != "one two " {
		t.Fatalf("ctrl+backspace: %q", got)
	}
	m, _ = press(t, m, "ctrl+left")
	if c := m.editor.Cursor(); c.Col != 4 {
		t.Errorf("ctrl+left: col %d", c.Col)
	}
	m, _ = press(t, m, "ctrl+shift+left")
	if got := m.editor.SelectedText(); got != "one " {
		t.Errorf("ctrl+shift+left selected %q", got)
	}
	m, _ = press(t, m, "ctrl+right")
	if c := m.editor.Cursor(); c.Col != 3 || m.editor.HasSelection() {
		t.Errorf("ctrl+right: col %d", c.Col)
	}

	m.editor.SetText(strings.Repeat("x\n", 25))
	m, _ = press(t, m, "ctrl+down")
	if c := m.editor.Cursor(); c.Line != 10 {
		t.Errorf("ctrl+down: line %d", c.Line)
	}
	m, _ = press(t, m, "ctrl+up")
	if c := m.editor.Cursor(); c.Line != 0 {
		t.Errorf("ctrl+up: line %d", c.Line)
	}
}

func TestEnterContinuesList(t *testing.T) {
	m, _ := setUp(t)
	m, _ = press(t, m, "f", "n", "enter", "1. a", "enter", "b")
	if got := m.editor.Text(); got != "1. a\n2. b" {
		t.Errorf("Text = %q", got)
	}
}

func TestDocStartEndKeys(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "one\ntwo\nthree"})
	m = settle(t, m, m.openNote(filepath.Join(root, "a.md")))
	m = typeIn(t, m, "ctrl+alt+down")
	if m.editor.Cursor().Line != 2 {
		t.Errorf("ctrl+alt+down: %v", m.editor.Cursor())
	}
	m = typeIn(t, m, "ctrl+alt+shift+up")
	if m.editor.Cursor().Line != 0 || m.editor.SelectedText() != "one\ntwo\nthree" {
		t.Errorf("ctrl+alt+shift+up: %v %q", m.editor.Cursor(), m.editor.SelectedText())
	}
}

func TestMultiCursorKeys(t *testing.T) {
	m, _ := setUp(t)
	m, _ = press(t, m, "f", "list", "enter", "one", "enter", "two", "enter", "three")
	m, _ = press(t, m, "ctrl+alt+up", "alt+shift+down", "alt+shift+down")
	if m.editor.Cursors() != 3 {
		t.Fatalf("cursors = %d", m.editor.Cursors())
	}
	if !strings.Contains(m.statusBar(), "3 cursors") {
		t.Errorf("status bar: %q", m.statusBar())
	}
	m, _ = press(t, m, "- ", "end", "!")
	if got := m.editor.Text(); got != "- one!\n- two!\n- three!" {
		t.Fatalf("text = %q", got)
	}
	m, _ = press(t, m, "alt+shift+down")
	if m.message != "No line below" {
		t.Errorf("message = %q", m.message)
	}
	m, _ = press(t, m, "esc")
	if m.editor.MultiCursor() || strings.Contains(m.statusBar(), "cursors") {
		t.Error("esc should go back to one cursor")
	}
	// Each multi-line edit is one undo step; moving (End) started a new one.
	m, _ = press(t, m, "ctrl+z")
	if got := m.editor.Text(); got != "- one\n- two\n- three" {
		t.Errorf("first undo: %q", got)
	}
	m, _ = press(t, m, "ctrl+z")
	if got := m.editor.Text(); got != "one\ntwo\nthree" {
		t.Errorf("second undo: %q", got)
	}
}

func TestAltUpDownMovesLines(t *testing.T) {
	m, _ := setUp(t)
	m, _ = press(t, m, "f", "n", "enter", "a", "enter", "b", "enter", "c")
	m, _ = press(t, m, "alt+up", "alt+up")
	if got := m.editor.Text(); got != "c\na\nb" {
		t.Fatalf("text = %q", got)
	}
	m, _ = press(t, m, "shift+down", "alt+down") // "c" and "a" are selected
	if got := m.editor.Text(); got != "b\nc\na" {
		t.Errorf("selected lines: %q", got)
	}
	m, _ = press(t, m, "ctrl+z")
	if got := m.editor.Text(); got != "c\na\nb" {
		t.Errorf("undo: %q", got)
	}
}
