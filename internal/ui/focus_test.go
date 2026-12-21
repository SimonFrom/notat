package ui

import (
	"path/filepath"
	"strings"
	"testing"
)

// threeTabs opens a.md, b.md and c.md, each in its own tab.
func threeTabs(t *testing.T, m Model, root string) Model {
	t.Helper()
	for _, n := range []string{"a.md", "b.md", "c.md"} {
		m = settle(t, m, m.openNoteIn(filepath.Join(root, n), nil, true))
	}
	return m
}

func TestAltLeftFromFirstTabFocusesTree(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "A", "b.md": "B", "c.md": "C"})
	m = threeTabs(t, m, root)
	m = typeIn(t, m, "alt+left", "alt+left")
	if m.active != 0 || m.focus != focusEditor {
		t.Fatalf("two steps left: active %d, focus %v", m.active, m.focus)
	}
	m = typeIn(t, m, "alt+left")
	if m.focus != focusTree || m.active != 0 || m.openPath != filepath.Join(root, "a.md") {
		t.Errorf("from tab 1: focus %v, active %d, open %q", m.focus, m.active, m.openPath)
	}
	m = typeIn(t, m, "alt+left")
	if m.focus != focusTree || m.active != 0 {
		t.Errorf("alt+left in the tree should do nothing: focus %v, active %d", m.focus, m.active)
	}
}

func TestAltLeftShowsHiddenTree(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "A"})
	m = settle(t, m, m.openNote(filepath.Join(root, "a.md")))
	m.treeHidden = true
	m = typeIn(t, m, "alt+left")
	if m.treeHidden || m.focus != focusTree {
		t.Errorf("hidden %v, focus %v", m.treeHidden, m.focus)
	}
}

func TestAltRightFromTreeGoesToFirstTab(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "A", "b.md": "B", "c.md": "C"})
	m = threeTabs(t, m, root) // tab 3 is active
	m = settle(t, m, m.setFocus(focusTree))
	m = typeIn(t, m, "alt+right")
	if m.active != 0 || m.focus != focusEditor || m.openPath != filepath.Join(root, "a.md") {
		t.Errorf("active %d, focus %v, open %q", m.active, m.focus, m.openPath)
	}
}

func TestAltRightWithNoNotesDoesNothing(t *testing.T) {
	m, _ := notesFolder(t, map[string]string{"a.md": "A"})
	m = typeIn(t, m, "alt+right")
	if m.focus != focusTree || m.openPath != "" || m.message != "" {
		t.Errorf("focus %v, open %q, message %q", m.focus, m.openPath, m.message)
	}
}

func TestAltLeftRightSideBySide(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "A", "b.md": "B"})
	m = wide(t, m, 140)
	m = settle(t, m, m.openNoteIn(filepath.Join(root, "a.md"), nil, true))
	m = settle(t, m, m.openNoteIn(filepath.Join(root, "b.md"), nil, true))
	m = typeIn(t, m, "alt+T")
	if len(m.panes()) != 2 {
		t.Fatal("two notes should be side by side")
	}
	m = typeIn(t, m, "alt+left")
	if m.active != 0 || m.focus != focusEditor || len(m.panes()) != 2 {
		t.Fatalf("to the left pane: active %d, focus %v", m.active, m.focus)
	}
	m = typeIn(t, m, "alt+left")
	if m.focus != focusTree || len(m.panes()) != 2 {
		t.Fatalf("from the left pane: focus %v", m.focus)
	}
	m = typeIn(t, m, "alt+right", "alt+right")
	if m.active != 1 || m.focus != focusEditor || len(m.panes()) != 2 {
		t.Errorf("back to the right pane: active %d, focus %v", m.active, m.focus)
	}
}

func TestReboundTabKeysMoveAlongRow(t *testing.T) {
	m, root := withConfig(t, "[keybinds]\nprev_tab = \"alt+j\"\nnext_tab = \"alt+k\"\n")
	if m.message != "" {
		t.Fatalf("unexpected error: %s", m.message)
	}
	m = settle(t, m, m.openNote(filepath.Join(root, "n.md")))
	m = typeIn(t, m, "alt+j")
	if m.focus != focusTree {
		t.Fatalf("alt+j: focus %v", m.focus)
	}
	m = typeIn(t, m, "alt+k")
	if m.focus != focusEditor || m.active != 0 {
		t.Errorf("alt+k: focus %v, active %d", m.focus, m.active)
	}
}

func TestTreeWidthFromConfig(t *testing.T) {
	for _, c := range []struct {
		config      string
		width, want int
	}{
		{"", 100, 30},
		{"tree_width = 45\n", 100, 45},
		{"tree_width = 4\n", 100, 10},
		{"tree_width = 80\n", 100, 50},
		{"tree_width = 45\n", 60, 30},
	} {
		m, _ := withConfig(t, c.config)
		m.width = c.width
		if got := m.treeSize(); got != c.want {
			t.Errorf("%q at width %d: tree %d, want %d", c.config, c.width, got, c.want)
		}
	}
}

func TestBadTreeWidthIsAnError(t *testing.T) {
	m, _ := withConfig(t, "tree_width = \"wide\"\n")
	if !strings.Contains(m.setupText, "tree_width") {
		t.Errorf("setup text %q", m.setupText)
	}
}

func TestHelpDescribesRow(t *testing.T) {
	m, _ := setUp(t)
	m, _ = press(t, m, "f1", "tab on the")
	view := m.View().Content
	for _, want := range []string{"or the file tree", "from the tree, tab 1"} {
		if !strings.Contains(view, want) {
			t.Errorf("help is missing %q", want)
		}
	}
}
