package ui

import (
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestMouse(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "first line\nsecond line", "b.md": "Beta", "dir/c.md": "C"})
	m = wide(t, m, 140)
	m = settle(t, m, m.openNote(filepath.Join(root, "a.md")))
	m = settle(t, m, m.openNoteIn(filepath.Join(root, "b.md"), nil, true))

	// Click a tab.
	left := m.editorLeft() - 1
	m = send(t, m, tea.MouseClickMsg{X: left + 2, Y: 0, Button: tea.MouseLeft})
	if m.openPath != filepath.Join(root, "a.md") {
		t.Fatalf("tab click opened %q", m.openPath)
	}

	// Click in the text: row 2 of the screen is line 1, after "1 " numbers.
	textX := m.editorLeft() + 2
	m = send(t, m, tea.MouseClickMsg{X: textX + 7, Y: 2, Button: tea.MouseLeft})
	if m.editor.Cursor() != editorPos(1, 7) || m.focus != focusEditor {
		t.Errorf("click: cursor %v, focus %v", m.editor.Cursor(), m.focus)
	}
	// Drag selects.
	m = send(t, m, tea.MouseClickMsg{X: textX, Y: 1, Button: tea.MouseLeft})
	m = send(t, m, tea.MouseMotionMsg{X: textX + 5, Y: 1, Button: tea.MouseLeft})
	m = send(t, m, tea.MouseReleaseMsg{X: textX + 5, Y: 1, Button: tea.MouseLeft})
	if m.editor.SelectedText() != "first" {
		t.Errorf("drag selected %q", m.editor.SelectedText())
	}

	// Click a folder in the tree, then the note in it. Rows start at y=2.
	m = send(t, m, tea.MouseClickMsg{X: 3, Y: 2, Button: tea.MouseLeft})
	if !m.tree.expanded[filepath.Join(root, "dir")] {
		t.Fatal("clicking a folder should open it")
	}
	m = send(t, m, tea.MouseClickMsg{X: 5, Y: 3, Button: tea.MouseLeft})
	if m.openPath != filepath.Join(root, "dir", "c.md") {
		t.Errorf("tree click opened %q", m.openPath)
	}

	// The wheel scrolls; dialogs block the mouse.
	m = send(t, m, tea.MouseWheelMsg{X: textX, Y: 3, Button: tea.MouseWheelDown})
	m = typeIn(t, m, "f1")
	before := m.openPath
	m = send(t, m, tea.MouseClickMsg{X: 3, Y: 3, Button: tea.MouseLeft})
	if m.openPath != before || m.help == nil {
		t.Error("clicks shouldn't reach the screen behind a dialog")
	}
}

func TestWheelScrollsTreeWithoutMovingCursor(t *testing.T) {
	files := map[string]string{}
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t"} {
		files[name+".md"] = name
	}
	m, _ := notesFolder(t, files)
	m = send(t, m, windowSize(100, 12))
	m.View()

	m = send(t, m, tea.MouseWheelMsg{X: 3, Y: 4, Button: tea.MouseWheelDown})
	m.View()
	if m.tree.cursor != 0 {
		t.Errorf("wheel moved the cursor to %d", m.tree.cursor)
	}
	if m.tree.offset != wheelRows {
		t.Errorf("offset %d after the wheel, want %d", m.tree.offset, wheelRows)
	}

	m = send(t, m, tea.MouseWheelMsg{X: 3, Y: 4, Button: tea.MouseWheelUp})
	m.View()
	if m.tree.offset != 0 {
		t.Errorf("offset %d after scrolling back, want 0", m.tree.offset)
	}

	// Moving the cursor with keys still brings it into view.
	m = send(t, m, tea.MouseWheelMsg{X: 3, Y: 4, Button: tea.MouseWheelDown})
	m.View()
	m = typeIn(t, m, "down")
	m.View()
	if m.tree.cursor != 1 || m.tree.offset > 1 {
		t.Errorf("after down: cursor %d, offset %d", m.tree.cursor, m.tree.offset)
	}
}
