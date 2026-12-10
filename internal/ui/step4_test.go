package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/editor"
	"github.com/SimonFrom/notat/internal/search"
)

// settle runs the commands a key press returned and feeds their messages
// back, so background searches finish. Commands that wait (cursor blink)
// are skipped.
func settle(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		return m
	}
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	var msg tea.Msg
	select {
	case msg = <-done:
	case <-time.After(200 * time.Millisecond):
		return m
	}
	switch msg := msg.(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			m = settle(t, m, c)
		}
	case searchDone, backlinksCounted, gitDone:
		next, cmd := m.Update(msg)
		m = settle(t, next.(Model), cmd)
	}
	return m
}

// typeIn presses keys and lets any search they start finish.
func typeIn(t *testing.T, m Model, keys ...string) Model {
	t.Helper()
	for _, k := range keys {
		var cmd tea.Cmd
		m, cmd = press(t, m, k)
		m = settle(t, m, cmd)
	}
	return m
}

func notesFolder(t *testing.T, files map[string]string) (Model, string) {
	t.Helper()
	m, root := setUp(t)
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m.reloadTree("")
	return m, root
}

func shownItems(m Model) []string {
	var out []string
	for _, it := range m.finder.items {
		out = append(out, it.text)
	}
	return out
}

func TestFindNote(t *testing.T) {
	m, root := notesFolder(t, map[string]string{
		"Meetings/2026-12 team.md": "",
		"Shopping.md":              "",
		"Projects/notat/Plan.md":   "",
	})
	m = typeIn(t, m, "ctrl+p")
	if m.finder == nil || m.finder.mode != findNote {
		t.Fatal("ctrl+p should open Find note")
	}
	if !strings.Contains(m.finder.status, "No recent notes") {
		t.Errorf("status = %q", m.finder.status)
	}
	m = typeIn(t, m, "mtg")
	// The folder matches on the same letters and is shorter, so it's first.
	if items := shownItems(m); strings.Join(items, ",") != "Meetings,Meetings/2026-12 team" {
		t.Fatalf("results for mtg = %v", items)
	}
	m = typeIn(t, m, "down", "enter")
	if m.finder != nil || m.openPath != filepath.Join(root, "Meetings", "2026-12 team.md") || m.focus != focusEditor {
		t.Fatalf("enter should open the note: open=%q", m.openPath)
	}

	// Recent notes, newest first.
	m = typeIn(t, m, "ctrl+p", "shop", "enter", "ctrl+p")
	if items := shownItems(m); strings.Join(items, ",") != "Shopping,Meetings/2026-12 team" {
		t.Errorf("recent = %v", items)
	}
	m = typeIn(t, m, "esc")
	if m.finder != nil {
		t.Error("esc should close Find note")
	}
}

func TestFindFolder(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"Projects/notat/Plan.md": ""})
	m = typeIn(t, m, "ctrl+p", "proj")
	items := m.finder.items
	if len(items) == 0 || !items[0].isDir || items[0].text != "Projects" {
		t.Fatalf("results = %v", shownItems(m))
	}
	if !strings.Contains(m.finderRow(items[0], false, 60), "▸") {
		t.Error("folders should have a folder icon")
	}
	m = typeIn(t, m, "enter")
	if n := m.tree.selected(); n == nil || n.Path != filepath.Join(root, "Projects") || !m.tree.expanded[n.Path] || m.focus != focusTree {
		t.Errorf("picking a folder should select and expand it in the tree")
	}
}

func TestSearchInNotes(t *testing.T) {
	m, root := notesFolder(t, map[string]string{
		"a.md":           "intro\nBudget for the meeting\nother",
		"sub/b.md":       "the meeting budget",
		"c.md":           "meeting only",
		".obsidian/x.md": "meeting budget",
	})
	m = typeIn(t, m, "ctrl+f")
	if m.finder == nil || m.finder.mode != searchNotes {
		t.Fatal("ctrl+f should open Search in notes")
	}
	m = typeIn(t, m, "meeting budget")
	if m.finder.status != "2 matches in 2 notes" {
		t.Fatalf("status = %q, items = %v", m.finder.status, shownItems(m))
	}
	items := m.finder.items
	if len(items) != 4 || !items[0].heading || items[0].text != "a" || items[1].line != 1 {
		t.Fatalf("items = %+v", items)
	}
	if m.finder.cursor != 1 {
		t.Errorf("cursor should start on the first match, not a heading: %d", m.finder.cursor)
	}
	m = typeIn(t, m, "down")
	if m.finder.cursor != 3 {
		t.Errorf("down should skip the heading: %d", m.finder.cursor)
	}
	m = typeIn(t, m, "up", "enter")
	if m.openPath != filepath.Join(root, "a.md") || m.editor.Cursor() != (editor.Pos{Line: 1, Col: 0}) {
		t.Fatalf("open = %q, cursor at %v, want the start of the match", m.openPath, m.editor.Cursor())
	}
	if m.editor.HasSelection() {
		t.Error("the match should not be selected")
	}
	// The arrow keys move on from the match as usual.
	m = typeIn(t, m, "down")
	if m.editor.Cursor() != (editor.Pos{Line: 2, Col: 0}) || m.editor.HasSelection() {
		t.Errorf("down from the match: cursor at %v", m.editor.Cursor())
	}
}

func TestSearchShortcutAndStaleResults(t *testing.T) {
	m, _ := notesFolder(t, map[string]string{"a.md": "word"})
	m = typeIn(t, m, "ctrl+f", "nothing")
	if m.finder.status != "No matches" {
		t.Errorf("status = %q", m.finder.status)
	}
	// A result from an older query is ignored.
	next, _ := m.Update(searchDone{id: m.finder.searchID - 1, res: search.Result{Matches: 9, Notes: 9}})
	m = next.(Model)
	if m.finder.status != "No matches" {
		t.Error("an old search result replaced the newer one")
	}
}

func TestFinderAsksAboutUnsavedChanges(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"other.md": "x"})
	m = typeIn(t, m, "f", "draft", "enter", "unsaved text", "ctrl+p", "other", "enter")
	if m.prompt == nil || m.openPath != filepath.Join(root, "draft.md") {
		t.Fatal("opening from Find note should ask about unsaved changes")
	}
	m = typeIn(t, m, "n")
	if m.openPath != filepath.Join(root, "other.md") {
		t.Errorf("open = %q", m.openPath)
	}
}

func TestFinderViewFits(t *testing.T) {
	files := map[string]string{}
	for i := 0; i < 60; i++ {
		files[strings.Repeat("x", i%7+1)+string(rune('a'+i%26))+".md"] = "needle " + strings.Repeat("hay ", 40) + "needle"
	}
	m, _ := notesFolder(t, files)
	m = typeIn(t, m, "ctrl+f", "needle")
	lines := strings.Split(m.View().Content, "\n")
	if len(lines) != 30 {
		t.Errorf("view has %d lines", len(lines))
	}
	for i := 0; i < 80; i++ {
		m = typeIn(t, m, "down")
		m.View() // scrolling follows the cursor when drawn
	}
	if m.finder.cursor <= m.finder.offset || m.finder.cursor >= m.finder.offset+m.finderListHeight() {
		t.Errorf("cursor %d not visible from offset %d", m.finder.cursor, m.finder.offset)
	}
}
