package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/keymap"
)

func TestOpenAlwaysNewTab(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "A", "b.md": "B", "c.md": "C"})
	m = wide(t, m, 140)
	// Tree rows: a, b, c. Enter from the tree, a click, and Find note.
	m = typeIn(t, m, "enter")
	m = send(t, m, tea.MouseClickMsg{X: 3, Y: 3, Button: tea.MouseLeft})
	m = typeIn(t, m, "ctrl+p", "c", "enter")
	if got := strings.Join(tabPaths(m), " "); got != "a.md b.md c.md" || m.active != 2 {
		t.Fatalf("tabs = %q, active %d", got, m.active)
	}
	// A note that's open already goes to its tab.
	m = typeIn(t, m, "ctrl+p", "a", "enter")
	if len(m.tabs) != 3 || m.openPath != filepath.Join(root, "a.md") {
		t.Errorf("%d tabs, open %q", len(m.tabs), m.openPath)
	}
}

func TestOpenInNewTabGone(t *testing.T) {
	m, _ := notesFolder(t, map[string]string{"a.md": "A"})
	if a := m.keys.Match(keymap.Tree, "alt+enter"); a != "" {
		t.Errorf("alt+enter = %q, want no keybind", a)
	}
	m = typeIn(t, m, "ctrl+p")
	if view := stripANSI(m.View().Content); strings.Contains(view, "new tab") {
		t.Error("Find note's hint should not mention a new tab")
	}
	if _, errs := keymap.New(map[string]any{"open_in_new_tab": "alt+o"}); len(errs) != 1 ||
		!strings.Contains(errs[0].Error(), `"open_in_new_tab" doesn't exist`) {
		t.Errorf("errs = %v", errs)
	}
}

func TestLeaveSaves(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "A", "b.md": "B"})
	read := func(name string) string {
		data, _ := os.ReadFile(filepath.Join(root, name))
		return string(data)
	}
	for _, n := range []string{"a.md", "b.md"} {
		m = settle(t, m, m.openNoteIn(filepath.Join(root, n), nil))
	}
	// Switching tabs.
	m = typeIn(t, m, "end", "1", "alt+1")
	if m.prompt != nil || read("b.md") != "B1" || m.active != 0 {
		t.Errorf("switch tab: b.md = %q, active %d", read("b.md"), m.active)
	}
	// Going to the file tree.
	m = typeIn(t, m, "end", "2", "ctrl+e")
	if m.prompt != nil || read("a.md") != "A2" || m.focus != focusTree {
		t.Errorf("to tree: a.md = %q", read("a.md"))
	}
	// Closing a tab.
	m = typeIn(t, m, "ctrl+e", "end", "3", "alt+q")
	if m.prompt != nil || read("a.md") != "A23" || len(m.tabs) != 1 {
		t.Errorf("close: a.md = %q, %d tabs", read("a.md"), len(m.tabs))
	}
}

func TestLeaveSaveFails(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write read-only files")
	}
	m, root := notesFolder(t, map[string]string{"a.md": "A", "b.md": "B"})
	for _, n := range []string{"a.md", "b.md"} {
		m = settle(t, m, m.openNoteIn(filepath.Join(root, n), nil))
	}
	os.Chmod(filepath.Join(root, "b.md"), 0o444)
	m = typeIn(t, m, "end", "1", "alt+1")
	if m.active != 1 || !m.dirty() {
		t.Errorf("a failed save should stay on the note: active %d", m.active)
	}
	if !strings.Contains(m.message, "permission denied") {
		t.Errorf("message = %q, want the error", m.message)
	}
	m = typeIn(t, m, "ctrl+e")
	if m.focus != focusEditor {
		t.Error("a failed save should keep the focus on the note")
	}
	m = typeIn(t, m, "alt+q")
	if len(m.tabs) != 2 {
		t.Error("a failed save should keep the tab open")
	}
}

func TestTabLimit(t *testing.T) {
	files := map[string]string{}
	for i := 1; i <= 11; i++ {
		files[string(rune('a'+i-1))+".md"] = "x"
	}
	m, root := notesFolder(t, files)
	note := func(c byte) string { return filepath.Join(root, string(c)+".md") }
	for c := byte('a'); c <= 'i'; c++ {
		m = settle(t, m, m.openNoteIn(note(c), nil))
	}
	if len(m.tabs) != maxTabs || m.tabPick != nil {
		t.Fatalf("%d tabs", len(m.tabs))
	}
	// A 10th asks which to close; Esc opens nothing.
	m = settle(t, m, m.openNoteIn(note('j'), nil))
	if m.tabPick == nil {
		t.Fatal("a 10th tab should ask which tab to close")
	}
	if view := stripANSI(m.View().Content); !strings.Contains(view, "Close one") || !strings.Contains(view, "3  c") {
		t.Errorf("picker view:\n%s", view)
	}
	m = typeIn(t, m, "esc")
	if m.tabPick != nil || len(m.tabs) != maxTabs || m.openPath != note('i') {
		t.Errorf("esc: %d tabs, open %q", len(m.tabs), m.openPath)
	}
	// Picking tab 3 saves and closes it, then opens the note.
	m = typeIn(t, m, "alt+3", "end", "!")
	m = settle(t, m, m.openNoteIn(note('j'), nil))
	m = typeIn(t, m, "down", "3", "enter")
	if data, _ := os.ReadFile(note('c')); string(data) != "x!" {
		t.Errorf("c.md = %q, want saved", data)
	}
	if got := strings.Join(tabPaths(m), " "); got != "a.md b.md d.md e.md f.md g.md h.md i.md j.md" || m.openPath != note('j') {
		t.Errorf("tabs = %q, open %q", got, m.openPath)
	}
	// Opening beside counts too.
	m = settle(t, m, m.openBeside(note('k')))
	if m.tabPick == nil {
		t.Fatal("opening beside with 9 tabs should ask")
	}
	m = typeIn(t, m, "1", "enter")
	if m.openPath != note('k') || m.splitWith == nil || len(m.tabs) != maxTabs {
		t.Errorf("beside: open %q, split %v, %d tabs", m.openPath, m.splitWith != nil, len(m.tabs))
	}
}
