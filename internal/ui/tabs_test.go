package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tabPaths(m Model) []string {
	m.storeTab()
	var out []string
	for _, t := range m.tabs {
		out = append(out, filepath.Base(t.path))
	}
	return out
}

func TestTabsFromFileTree(t *testing.T) {
	m, _ := notesFolder(t, map[string]string{"a.md": "A", "b.md": "B", "c.md": "C", "d.md": "D"})
	// Tree rows: a, b, c, d. Enter opens in the active tab, Alt+Enter in a new one.
	m = typeIn(t, m, "enter")
	m = typeIn(t, m, "ctrl+e", "down", "alt+enter")
	m = typeIn(t, m, "ctrl+e", "down", "alt+enter")
	if got := strings.Join(tabPaths(m), " "); got != "a.md b.md c.md" || m.active != 2 {
		t.Fatalf("tabs = %q, active %d", got, m.active)
	}
	// A note that's open already is shown in its tab.
	m = typeIn(t, m, "ctrl+e", "up", "up", "enter")
	if got := strings.Join(tabPaths(m), " "); got != "a.md b.md c.md" || m.active != 0 {
		t.Errorf("a is in tab 1: %q, active %d", got, m.active)
	}
	// Enter on another note replaces the active tab's note.
	m = typeIn(t, m, "ctrl+e", "down", "down", "down", "enter")
	if got := strings.Join(tabPaths(m), " "); got != "d.md b.md c.md" || m.active != 0 {
		t.Errorf("enter: %q, active %d", got, m.active)
	}
	view := m.View().Content
	if !strings.Contains(view, "1 d") || !strings.Contains(view, "2 b") {
		t.Error("the tab bar should show numbered tabs")
	}
}

func TestSwitchMoveAndCloseTabs(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "A", "b.md": "B", "c.md": "C"})
	for _, n := range []string{"a.md", "b.md", "c.md"} {
		m = settle(t, m, m.openNoteIn(filepath.Join(root, n), nil, true))
	}
	m = typeIn(t, m, "alt+1")
	if m.openPath != filepath.Join(root, "a.md") || m.editor.Text() != "A" {
		t.Fatalf("alt+1: %q %q", m.openPath, m.editor.Text())
	}
	m = typeIn(t, m, "alt+9")
	if m.message != "There is no tab 9" {
		t.Errorf("message = %q", m.message)
	}

	// Each tab keeps its own text, cursor and undo.
	m = typeIn(t, m, "end", "1", "alt+2", "end", "2", "alt+1")
	if m.editor.Text() != "A1" || !m.dirty() {
		t.Errorf("tab 1 = %q", m.editor.Text())
	}
	m = typeIn(t, m, "ctrl+z", "alt+2")
	if m.editor.Text() != "B2" {
		t.Errorf("undo in tab 1 changed tab 2: %q", m.editor.Text())
	}

	// Move tab 2 (b) right and back.
	m = typeIn(t, m, "alt+shift+right")
	if got := strings.Join(tabPaths(m), " "); got != "a.md c.md b.md" || m.active != 2 {
		t.Errorf("move right: %q, active %d", got, m.active)
	}
	m = typeIn(t, m, "alt+shift+right", "alt+shift+left", "alt+shift+left", "alt+shift+left")
	if got := strings.Join(tabPaths(m), " "); got != "b.md a.md c.md" || m.active != 0 {
		t.Errorf("move left: %q, active %d", got, m.active)
	}

	// Closing a tab with unsaved changes asks first.
	m = typeIn(t, m, "alt+q")
	if m.prompt == nil {
		t.Fatal("b has unsaved changes")
	}
	m = typeIn(t, m, "esc")
	if len(m.tabs) != 3 {
		t.Fatal("esc should keep the tab")
	}
	m = typeIn(t, m, "alt+q", "n")
	if got := strings.Join(tabPaths(m), " "); got != "a.md c.md" || m.openPath != filepath.Join(root, "a.md") {
		t.Errorf("after close: %q, open %q", got, m.openPath)
	}
	m = typeIn(t, m, "alt+q", "alt+q")
	if len(m.tabs) != 0 || m.openPath != "" || m.focus != focusTree {
		t.Errorf("all closed: %d tabs, open %q", len(m.tabs), m.openPath)
	}
	if strings.Contains(m.View().Content, " 1 ") {
		t.Error("no tab bar without tabs")
	}
}

func TestQuitAsksAboutEveryUnsavedTab(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "A", "b.md": "B", "c.md": "C"})
	for _, n := range []string{"a.md", "b.md", "c.md"} {
		m = settle(t, m, m.openNoteIn(filepath.Join(root, n), nil, true))
	}
	m = typeIn(t, m, "alt+1", "end", "1", "alt+3", "end", "3", "alt+2")
	m, _ = press(t, m, "ctrl+q")
	if m.prompt == nil || m.openPath != filepath.Join(root, "a.md") {
		t.Fatalf("should ask about a first, open %q", m.openPath)
	}
	m, _ = press(t, m, "y")
	if m.prompt == nil || m.openPath != filepath.Join(root, "c.md") {
		t.Fatalf("then about c, open %q", m.openPath)
	}
	m, cmd := press(t, m, "n")
	if !isQuit(cmd) {
		t.Error("should quit after the last answer")
	}
	if data, _ := os.ReadFile(filepath.Join(root, "a.md")); string(data) != "A1" {
		t.Errorf("a.md = %q", data)
	}
	if data, _ := os.ReadFile(filepath.Join(root, "c.md")); string(data) != "C" {
		t.Errorf("c.md = %q", data)
	}
}

func TestTreeChangesUpdateTabs(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"dir/a.md": "A", "b.md": "B"})
	m = settle(t, m, m.openNoteIn(filepath.Join(root, "dir", "a.md"), nil, true))
	m = settle(t, m, m.openNoteIn(filepath.Join(root, "b.md"), nil, true))

	// Rename the folder: the tab follows.
	m = typeIn(t, m, "ctrl+e")
	m.tree.selectPath(filepath.Join(root, "dir"))
	m = typeIn(t, m, "r")
	m.prompt.input.SetValue("moved")
	m = typeIn(t, m, "enter")
	if got := m.tabs[0].path; got != filepath.Join(root, "moved", "a.md") {
		t.Errorf("renamed tab = %q", got)
	}

	// Delete it: its tab closes, the other stays.
	m.tree.selectPath(filepath.Join(root, "moved"))
	m = typeIn(t, m, "d", "y")
	if got := strings.Join(tabPaths(m), " "); got != "b.md" || m.openPath != filepath.Join(root, "b.md") {
		t.Errorf("after delete: %q, open %q", got, m.openPath)
	}
}

func TestFinderOpensInNewTab(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "A", "plan.md": "P"})
	m = settle(t, m, m.openNoteIn(filepath.Join(root, "a.md"), nil, true))
	m = typeIn(t, m, "ctrl+p", "plan", "alt+enter")
	if got := strings.Join(tabPaths(m), " "); got != "a.md plan.md" || m.active != 1 {
		t.Errorf("tabs = %q, active %d", got, m.active)
	}
}

func TestSwitchFolderClosesTabs(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "A"})
	m = settle(t, m, m.openNoteIn(filepath.Join(root, "a.md"), nil, true))
	other := t.TempDir()
	m.switchFolder(other)
	if len(m.tabs) != 0 || m.openPath != "" || m.root != other {
		t.Errorf("tabs %d, open %q, root %q", len(m.tabs), m.openPath, m.root)
	}
}

func TestFocusNeighbourTab(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "A", "b.md": "B", "c.md": "C"})
	for _, n := range []string{"a.md", "b.md", "c.md"} {
		m = settle(t, m, m.openNoteIn(filepath.Join(root, n), nil, true))
	}
	m = typeIn(t, m, "alt+left")
	if m.active != 1 || m.openPath != filepath.Join(root, "b.md") {
		t.Fatalf("alt+left: active %d", m.active)
	}
	m = typeIn(t, m, "alt+right")
	if m.active != 2 || strings.Join(tabPaths(m), " ") != "a.md b.md c.md" {
		t.Errorf("alt+right: active %d, tabs %v", m.active, tabPaths(m))
	}
	m = typeIn(t, m, "alt+right")
	if m.active != 2 || m.focus != focusEditor {
		t.Errorf("stops at the last tab: active %d", m.active)
	}
}
