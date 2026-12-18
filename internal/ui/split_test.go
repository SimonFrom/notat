package ui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestSideBySide(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "Alpha text", "b.md": "Beta text", "c.md": "Gamma"})
	m = wide(t, m, 140)
	m = settle(t, m, m.openNote(filepath.Join(root, "a.md")))

	// Alt+Shift+Enter in the tree opens b next to a.
	m = typeIn(t, m, "ctrl+e", "down", "alt+shift+enter")
	if m.openPath != filepath.Join(root, "b.md") || len(m.panes()) != 2 {
		t.Fatalf("open %q, %d panes", m.openPath, len(m.panes()))
	}
	view := m.View().Content
	if !strings.Contains(view, "Alpha text") || !strings.Contains(view, "Beta text") {
		t.Error("both notes should be on screen")
	}

	// Tab keys move between them; the other note stays on screen.
	m = typeIn(t, m, "alt+1")
	if m.openPath != filepath.Join(root, "a.md") || len(m.panes()) != 2 {
		t.Errorf("alt+1: %q, %d panes", m.openPath, len(m.panes()))
	}
	// Moving tabs swaps the panes' sides.
	m = typeIn(t, m, "alt+shift+right")
	if ps := m.panes(); ps[0].editor == m.editor {
		t.Error("a moved right, so it should be the right pane")
	}

	// Too narrow: one note, and the split is back when it's wide again.
	m = wide(t, m, 100)
	if len(m.panes()) != 1 {
		t.Error("100 columns is too narrow for two 40-column notes and the tree")
	}
	m = wide(t, m, 140)
	if len(m.panes()) != 2 {
		t.Error("the split should come back")
	}

	// Alt+Shift+T turns it off and on.
	m = typeIn(t, m, "alt+T")
	if len(m.panes()) != 1 {
		t.Error("alt+shift+t should show one note")
	}
	m = typeIn(t, m, "alt+T")
	if len(m.panes()) != 2 {
		t.Error("alt+shift+t should split again")
	}

	// Closing the active note leaves the other one.
	m = typeIn(t, m, "alt+q")
	if m.openPath != filepath.Join(root, "b.md") || len(m.panes()) != 1 || len(m.tabs) != 1 {
		t.Errorf("after close: %q, %d panes, %d tabs", m.openPath, len(m.panes()), len(m.tabs))
	}
}

func TestTabNamesOverTheirPanes(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "A", "b.md": "B", "c.md": "C"})
	m = wide(t, m, 140)
	m = settle(t, m, m.openNote(filepath.Join(root, "a.md")))
	m = settle(t, m, m.openBeside(filepath.Join(root, "b.md")))
	m = settle(t, m, m.openNoteIn(filepath.Join(root, "c.md"), nil, true))
	// c took b's place next to a; b is a hidden tab between them.
	m = typeIn(t, m, "alt+1")
	ps := m.panes()
	if len(ps) != 2 {
		t.Fatalf("%d panes", len(ps))
	}
	bar := stripANSI(strings.Split(m.View().Content, "\n")[0])
	at := func(label string) int { return len([]rune(bar[:strings.Index(bar, label)])) }
	for label, p := range map[string]pane{"1 a": ps[0], "2 b": ps[0], "3 c": ps[1]} {
		if x := at(label); x < p.x || x >= p.x+p.width {
			t.Errorf("%q at column %d, want over the pane at %d–%d", label, x, p.x, p.x+p.width)
		}
	}
	// Clicking a tab over the right pane goes to it.
	x := at("3 c")
	m = send(t, m, tea.MouseClickMsg{X: x, Y: 0, Button: tea.MouseLeft})
	if m.openPath != filepath.Join(root, "c.md") {
		t.Errorf("click opened %q", m.openPath)
	}
}
