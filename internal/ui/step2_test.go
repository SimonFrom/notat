package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimonFrom/notat/internal/config"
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

func TestSwitcherOpensNewFolder(t *testing.T) {
	m, first := setUp(t)
	second := filepath.Join(filepath.Dir(first), "second")

	m, _ = press(t, m, "ctrl+o")
	if m.switcher == nil {
		t.Fatal("ctrl+o should open the folder switcher")
	}
	if len(m.switcher.folders) != 1 || m.switcher.folders[0] != first {
		t.Errorf("folders = %v, want the current one", m.switcher.folders)
	}
	m, _ = press(t, m, "tab", second, "enter")
	if m.switcher != nil || m.root != second {
		t.Fatalf("root = %q, switcher open = %v, message = %q", m.root, m.switcher != nil, m.message)
	}
	if !strings.Contains(m.View().Content, "second") {
		t.Error("file tree should show the new folder")
	}

	cfg, err := config.Load(m.configPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BaseFolder != second || strings.Join(cfg.RecentFolders, ",") != second+","+first {
		t.Errorf("config = %+v", cfg)
	}
	// With two folders the next launch asks which one, the last one first.
	again := New(m.configPath)
	if again.splash == nil || again.splash.folders[0] != second {
		t.Fatal("the next launch should offer the new folder first")
	}
	if again, _ = press(t, again, "enter"); again.root != second {
		t.Error("enter should open the new folder")
	}

	// Pick the first folder from the list.
	m, _ = press(t, m, "ctrl+o", "down", "enter")
	if m.root != first {
		t.Errorf("root = %q, want %q", m.root, first)
	}
}

func TestSwitcherAsksAboutUnsavedChanges(t *testing.T) {
	m, first := setUp(t)
	other := filepath.Join(filepath.Dir(first), "other")
	m, _ = press(t, m, "f", "n", "enter", "unsaved", "ctrl+o", "tab", other, "enter")
	if m.prompt == nil || m.root != first {
		t.Fatal("switching with unsaved changes should ask first")
	}
	m, _ = press(t, m, "y")
	if m.root != other {
		t.Fatalf("root = %q", m.root)
	}
	if data, _ := os.ReadFile(filepath.Join(first, "n.md")); string(data) != "unsaved" {
		t.Errorf("note should be saved before switching, got %q", data)
	}
	if m.openPath != "" {
		t.Error("no note should be open in the new folder")
	}
}

func TestSwitcherRemoveAndMissing(t *testing.T) {
	m, first := setUp(t)
	gone := filepath.Join(filepath.Dir(first), "gone")
	if err := os.Mkdir(gone, 0o755); err != nil {
		t.Fatal(err)
	}
	m, _ = press(t, m, "ctrl+o", "tab", gone, "enter")
	m, _ = press(t, m, "ctrl+o", "down", "enter")
	if m.root != first {
		t.Fatalf("root = %q", m.root)
	}
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}

	m, _ = press(t, m, "ctrl+o")
	if !strings.Contains(m.View().Content, "(missing)") {
		t.Error("a missing folder should be marked")
	}
	m, _ = press(t, m, "down", "enter")
	if m.root != first || !strings.Contains(m.message, "doesn't exist") {
		t.Errorf("opening a missing folder: root=%q message=%q", m.root, m.message)
	}

	m, _ = press(t, m, "delete")
	if len(m.switcher.folders) != 1 {
		t.Errorf("folders = %v", m.switcher.folders)
	}
	m, _ = press(t, m, "delete")
	if !strings.Contains(m.message, "can't be removed") {
		t.Errorf("removing the open folder: %q", m.message)
	}
	if _, err := os.Stat(first); err != nil {
		t.Error("removing from the list must never touch the folder")
	}
	m, _ = press(t, m, "esc")
	if m.switcher != nil {
		t.Error("esc should close the switcher")
	}
	cfg, _ := config.Load(m.configPath)
	if strings.Join(cfg.RecentFolders, ",") != first {
		t.Errorf("recent folders = %v", cfg.RecentFolders)
	}
}

func TestOldConfigWithoutRecentFolders(t *testing.T) {
	_, cfgPath, tmp := newTestModel(t)
	root := filepath.Join(tmp, "vault")
	if err := os.MkdirAll(filepath.Join(root, ".obsidian"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte("base_folder = \""+root+"\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(cfgPath)
	m.width, m.height = 100, 30
	m, _ = press(t, m, "ctrl+o")
	if len(m.switcher.folders) != 1 || m.switcher.folders[0] != root {
		t.Errorf("folders = %v", m.switcher.folders)
	}
	lines := strings.Split(m.View().Content, "\n")
	if len(lines) != 30 {
		t.Errorf("view with switcher has %d lines", len(lines))
	}
	if _, err := os.Stat(filepath.Join(root, ".obsidian")); err != nil {
		t.Error(".obsidian should be untouched")
	}
}
