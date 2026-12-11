package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimonFrom/notat/internal/config"
	"github.com/SimonFrom/notat/internal/editor"
	"github.com/SimonFrom/notat/internal/session"
)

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

func TestSplashNewCollection(t *testing.T) {
	cfgPath, first, _ := twoCollections(t)
	m := New(cfgPath)
	m.width, m.height = 100, 30
	m, _ = press(t, m, "down", "down")
	if !strings.Contains(m.View().Content, "+ New collection") || m.splash.cursor != 2 {
		t.Fatalf("cursor %d should be on + New collection", m.splash.cursor)
	}
	m, _ = press(t, m, "enter", "esc")
	if m.splash.naming {
		t.Error("esc should go back to the list")
	}
	fresh := filepath.Join(filepath.Dir(first), "fresh")
	m, _ = press(t, m, "enter")
	m.splash.input.SetValue(fresh)
	m, _ = press(t, m, "enter")
	if m.screen != screenMain || m.root != fresh || !dirExists(fresh) {
		t.Fatalf("root = %q, message %q", m.root, m.message)
	}
	if cfg, _ := config.Load(cfgPath); cfg.BaseFolder != fresh || len(cfg.RecentFolders) != 4 {
		t.Errorf("config = %+v", cfg)
	}
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func TestPickUpWhereYouLeftOff(t *testing.T) {
	m, root := setUp(t)
	m, _ = press(t, m, "F", "projects", "enter")
	m, _ = press(t, m, "f", "first", "enter", "line one", "enter", "line two", "ctrl+s")
	second := filepath.Join(root, "projects", "second.md")
	os.WriteFile(second, []byte("hello"), 0o644)
	m.reloadTree("")
	m.openNoteIn(second, nil, true)
	m, _ = press(t, m, "end", "alt+T", "ctrl+b")
	if m.splitWith == nil || !m.treeHidden {
		t.Fatal("setup: the notes should be side by side with the tree hidden")
	}
	m, cmd := press(t, m, "ctrl+q")
	if cmd == nil {
		t.Fatal("ctrl+q should quit")
	}
	if _, err := os.Stat(session.PathFor(m.configPath)); err != nil {
		t.Fatal("session.toml should be written on quit")
	}

	again := New(m.configPath)
	again.width, again.height = 100, 30
	if len(again.tabs) != 2 || again.openPath != filepath.Join(root, "projects", "second.md") {
		t.Fatalf("tabs = %d, open = %q", len(again.tabs), again.openPath)
	}
	if again.editor.Cursor() != (editor.Pos{Line: 0, Col: 5}) {
		t.Errorf("cursor = %v", again.editor.Cursor())
	}
	if again.splitWith == nil || again.splitWith.Cursor() != (editor.Pos{Line: 1, Col: 8}) {
		t.Error("the first note should be beside the second, with its cursor")
	}
	if !again.treeHidden || !again.tree.expanded[filepath.Join(root, "projects")] {
		t.Error("the file tree should be as it was")
	}
	if again.focus != focusEditor {
		t.Error("the editor should have focus")
	}
}

func TestSessionSkipsMissingNotesAndIsPerCollection(t *testing.T) {
	m, root := setUp(t)
	for _, name := range []string{"keep.md", "gone.md"} {
		os.WriteFile(filepath.Join(root, name), []byte("x"), 0o644)
	}
	m.reloadTree("")
	m.openNoteIn(filepath.Join(root, "keep.md"), nil, true)
	m.openNoteIn(filepath.Join(root, "gone.md"), nil, true)
	press(t, m, "ctrl+q")
	os.Remove(filepath.Join(root, "gone.md"))

	again := New(m.configPath)
	if len(again.tabs) != 1 || again.openPath != filepath.Join(root, "keep.md") {
		t.Errorf("tabs = %d, open = %q", len(again.tabs), again.openPath)
	}

	// Another collection has its own state: nothing open yet.
	other := filepath.Join(filepath.Dir(root), "other")
	again, _ = press(t, again, "ctrl+o", "tab")
	again.switcher.input.SetValue(other)
	again, _ = press(t, again, "enter")
	if again.root != other || len(again.tabs) != 0 {
		t.Fatalf("root = %q, tabs = %d", again.root, len(again.tabs))
	}
	// Going back restores the first collection's notes.
	again, _ = press(t, again, "ctrl+o", "tab")
	again.switcher.input.SetValue(root)
	again, _ = press(t, again, "enter")
	if again.openPath != filepath.Join(root, "keep.md") {
		t.Errorf("switching back: open = %q", again.openPath)
	}
}
