package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/theme"
)

// resetTheme puts the default theme back after a test, since the styles
// are shared.
func resetTheme(t *testing.T) {
	t.Cleanup(func() {
		th, _ := theme.Load("", theme.Default)
		useTheme(th)
	})
}

func TestThemePicker(t *testing.T) {
	resetTheme(t)
	m, root := notesFolder(t, map[string]string{"a.md": "# Head"})
	m = settle(t, m, m.openNote(filepath.Join(root, "a.md")))
	if m.View().BackgroundColor != nil {
		t.Fatal("the default theme should keep the terminal's background")
	}

	m = typeIn(t, m, "f3")
	if m.picker == nil || m.picker.current() != theme.Default {
		t.Fatal("f3 should open the picker on the theme in use")
	}
	m = typeIn(t, m, "down")
	if m.View().BackgroundColor == nil {
		t.Error("moving should show the theme")
	}
	m = typeIn(t, m, "esc")
	if m.picker != nil || m.View().BackgroundColor != nil {
		t.Error("esc should go back to the old theme")
	}

	m = typeIn(t, m, "f3", "n", "o", "r", "d")
	if got := m.picker.shown; len(got) == 0 || got[0] != "nord" {
		t.Fatalf("search = %v", got)
	}
	m = typeIn(t, m, "enter")
	data, _ := os.ReadFile(m.configPath)
	if !strings.Contains(string(data), `theme = "nord"`) {
		t.Errorf("config:\n%s", data)
	}
	v := m.View()
	if v.BackgroundColor == nil || !strings.Contains(v.Content, "38;2;208;135;112") { // nord orange line number
		t.Error("nord should colour the screen")
	}

	// It's still used after a restart.
	m2 := New(m.configPath)
	next, _ := m2.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if next.(Model).View().BackgroundColor == nil {
		t.Error("the theme should load at start")
	}
}

func TestOwnThemes(t *testing.T) {
	resetTheme(t)
	m, _ := notesFolder(t, map[string]string{"a.md": ""})
	m = typeIn(t, m, "f3", "n", "o", "r", "d", "ctrl+n")
	made := filepath.Join(m.themeDir(), "my-nord.toml")
	if _, err := os.Stat(made); err != nil {
		t.Fatalf("ctrl+n: %v (%q)", err, m.message)
	}
	if !strings.Contains(m.picker.input.Value(), "nord") || !strings.Contains(strings.Join(m.picker.names, ","), "my-nord") {
		t.Errorf("the copy should be in the list: %v", m.picker.names)
	}
	m = typeIn(t, m, "esc")

	os.WriteFile(filepath.Join(m.themeDir(), "broken.toml"), []byte("base = \"nord\"\nlink = \"blue\"\n"), 0o644)
	m = typeIn(t, m, "f3", "b", "r", "o", "k")
	if !strings.Contains(m.message, `broken.toml line 2: "blue" is not a colour`) {
		t.Errorf("message = %q", m.message)
	}
	if m.View().BackgroundColor == nil {
		t.Error("a broken theme should still load")
	}
}
