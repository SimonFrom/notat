package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelpModal(t *testing.T) {
	m, _ := setUp(t)
	if !strings.Contains(m.View().Content, "F1  Keybinds") {
		t.Error("the file tree should show the help key")
	}
	m, _ = press(t, m, "f1")
	if m.help == nil {
		t.Fatal("F1 should open the help from the file tree")
	}
	view := m.View().Content
	for _, want := range []string{"Keybinds", "General", "Ctrl+S", "Save note", "config.toml"} {
		if !strings.Contains(view, want) {
			t.Errorf("help is missing %q", want)
		}
	}
	// Every group is in the list, though not all fit on one screen.
	groups := map[string]bool{}
	for _, r := range m.helpRows() {
		groups[r.heading] = true
	}
	for _, want := range []string{"General", "File tree", "Editor"} {
		if !groups[want] {
			t.Errorf("help has no %q group", want)
		}
	}
	if n := len(strings.Split(view, "\n")); n != 30 {
		t.Errorf("view has %d lines", n)
	}

	m, _ = press(t, m, "save")
	rows := m.helpRows()
	if len(rows) != 2 || rows[1].binding.Description != "Save note" {
		t.Errorf("search 'save' rows = %+v", rows)
	}
	m, _ = press(t, m, "backspace", "backspace", "backspace", "backspace", "ctrl", "+z")
	if rows := m.helpRows(); len(rows) != 2 || rows[1].binding.Description != "Undo" {
		t.Errorf("search by key 'ctrl+z' rows = %+v", rows)
	}
	m, _ = press(t, m, "backspace", "backspace", "backspace", "backspace", "backspace", "backspace", "switcher")
	if !strings.Contains(m.View().Content, "Folder switcher") {
		t.Error("search should find the folder switcher group")
	}
	m, _ = press(t, m, "esc")
	if m.help != nil {
		t.Error("esc should close the help")
	}

	// From the editor, and typing in the help doesn't reach the note.
	m, _ = press(t, m, "f", "n", "enter", "text", "f1", "abc")
	if m.help == nil || m.editor.Text() != "text" {
		t.Fatalf("help open = %v, text = %q", m.help != nil, m.editor.Text())
	}
	if m.View().Cursor != nil {
		t.Error("editor cursor should be hidden while the help is open")
	}
	m, _ = press(t, m, "f1")
	if m.help != nil {
		t.Error("F1 should close the help again")
	}
}

func TestHelpScrolls(t *testing.T) {
	m, _ := setUp(t)
	m.height = 20
	m, _ = press(t, m, "f1", "pgdown")
	if m.help.offset == 0 {
		t.Error("page down should scroll a long list")
	}
	for i := 0; i < 10; i++ {
		m, _ = press(t, m, "pgdown")
	}
	if last := m.help.offset + m.helpListHeight(); last != len(m.helpRows()) {
		t.Errorf("scrolled past the end: offset %d", m.help.offset)
	}
}

func TestChangedKeybinds(t *testing.T) {
	m, root := withConfig(t, "[keybinds]\nsave = \"ctrl+w\"\nnew_note = \"n\"\n")
	if m.message != "" {
		t.Fatalf("unexpected error: %s", m.message)
	}
	m, _ = press(t, m, "n", "fresh", "enter", "hello", "ctrl+s")
	if data, _ := os.ReadFile(filepath.Join(root, "fresh.md")); len(data) != 0 {
		t.Error("ctrl+s shouldn't save any more")
	}
	m, _ = press(t, m, "ctrl+w")
	if data, _ := os.ReadFile(filepath.Join(root, "fresh.md")); string(data) != "hello" {
		t.Errorf("ctrl+w should save, file = %q", data)
	}
	m, _ = press(t, m, "f1", "save")
	if !strings.Contains(m.View().Content, "Ctrl+W") {
		t.Error("help should show the changed key")
	}
}

func TestBadKeybindShownAtStartup(t *testing.T) {
	m, _ := withConfig(t, "[keybinds]\nundo = \"ctrl+s\"\nfly = \"x\"\n")
	if !m.isError || !strings.Contains(m.message, "config.toml") || !strings.Contains(m.message, "1 more") {
		t.Errorf("message = %q", m.message)
	}
	if len(m.keyErrors) != 2 {
		t.Fatalf("keyErrors = %v", m.keyErrors)
	}
	m, _ = press(t, m, "f1")
	view := m.View().Content
	if !strings.Contains(view, "already used by save") || !strings.Contains(view, `"fly" doesn't exist`) {
		t.Error("help should list the keybind errors")
	}
}

func TestSwitchingFolderKeepsKeybinds(t *testing.T) {
	m, root := withConfig(t, "# my comment\n[keybinds]\nsave = \"ctrl+w\"\n")
	m, _ = press(t, m, "ctrl+o", "tab", filepath.Join(filepath.Dir(root), "other"), "enter")
	data, _ := os.ReadFile(m.configPath)
	if !strings.Contains(string(data), "# my comment") || !strings.Contains(string(data), `save = "ctrl+w"`) {
		t.Errorf("config lost the user's text:\n%s", data)
	}
}
