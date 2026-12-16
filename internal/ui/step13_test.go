package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/config"
)

const logoLine = `/\ "-.\ \   /\  __ \`

func TestLogoOnFirstLaunchAndEmptyEditor(t *testing.T) {
	m, _, _ := newTestModel(t)
	if !strings.Contains(m.View().Content, logoLine) {
		t.Error("the first launch screen should show the logo")
	}
	m, _ = setUp(t)
	if !strings.Contains(m.View().Content, logoLine) {
		t.Error("the empty editor should show the logo")
	}
	m, _ = press(t, m, "f", "a", "enter")
	if strings.Contains(m.View().Content, logoLine) {
		t.Error("the logo should go away when a note is open")
	}
}

func TestLogoHiddenWhenTooSmall(t *testing.T) {
	m, _ := setUp(t)
	next, _ := m.Update(windowSize(40, 12))
	if content := next.(Model).View().Content; strings.Contains(content, logoLine) || !strings.Contains(content, "No note open") {
		t.Error("a small window shows only the hint")
	}
}

// twoCollections saves a config with two existing folders and a missing one.
func twoCollections(t *testing.T) (cfgPath, first, second string) {
	t.Helper()
	tmp := t.TempDir()
	first, second = filepath.Join(tmp, "work"), filepath.Join(tmp, "home")
	for _, f := range []string{first, second} {
		if err := os.MkdirAll(f, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cfgPath = filepath.Join(tmp, "config", "config.toml")
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{BaseFolder: first, RecentFolders: []string{first, filepath.Join(tmp, "gone"), second}}
	if err := config.Save(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	return cfgPath, first, second
}

func TestSplashChoosesCollection(t *testing.T) {
	cfgPath, first, second := twoCollections(t)
	m := New(cfgPath)
	if m.screen != screenSplash || m.initCmd != nil || m.root != "" {
		t.Fatal("several collections should show the splash, without opening one yet")
	}
	if strings.Join(m.splash.folders, ",") != first+","+second {
		t.Errorf("folders = %v, missing folders should be left out", m.splash.folders)
	}
	next, _ := m.Update(windowSize(100, 30))
	m = next.(Model)
	view := m.View().Content
	if !strings.Contains(view, logoLine) || !strings.Contains(view, "Open a collection") || !strings.Contains(view, "home") {
		t.Errorf("splash view:\n%s", view)
	}
	m, _ = press(t, m, "down", "enter")
	if m.screen != screenMain || m.root != second {
		t.Fatalf("root = %q", m.root)
	}
	if cfg, _ := config.Load(cfgPath); cfg.BaseFolder != second {
		t.Error("the chosen collection should be remembered")
	}
}

func TestOneCollectionSkipsSplash(t *testing.T) {
	m, _ := setUp(t)
	again := New(m.configPath)
	if again.screen != screenMain || again.splash != nil {
		t.Error("with one collection, notat opens it straight away")
	}
}

func TestSplashQuits(t *testing.T) {
	cfgPath, _, _ := twoCollections(t)
	_, cmd := press(t, New(cfgPath), "ctrl+q")
	if cmd == nil {
		t.Error("ctrl+q should quit from the splash")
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

func windowSize(w, h int) tea.WindowSizeMsg { return tea.WindowSizeMsg{Width: w, Height: h} }
