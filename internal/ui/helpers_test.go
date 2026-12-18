package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/config"
	"github.com/SimonFrom/notat/internal/editor"
)

// press sends keys to the model. Plain text is typed one character at a
// time; names like "enter" and "ctrl+s" are single key presses.
func press(t *testing.T, m Model, keys ...string) (Model, tea.Cmd) {
	t.Helper()
	special := map[string]tea.KeyPressMsg{
		"enter": {Code: tea.KeyEnter}, "esc": {Code: tea.KeyEscape},
		"up": {Code: tea.KeyUp}, "down": {Code: tea.KeyDown},
		"left": {Code: tea.KeyLeft}, "right": {Code: tea.KeyRight},
		"backspace": {Code: tea.KeyBackspace}, "tab": {Code: tea.KeyTab},
		"delete": {Code: tea.KeyDelete}, "f1": {Code: tea.KeyF1}, "f2": {Code: tea.KeyF2}, "f3": {Code: tea.KeyF3},
		"pgdown": {Code: tea.KeyPgDown},
		"home":   {Code: tea.KeyHome}, "end": {Code: tea.KeyEnd},
		"ctrl+left": {Code: tea.KeyLeft, Mod: tea.ModCtrl}, "ctrl+right": {Code: tea.KeyRight, Mod: tea.ModCtrl},
		"ctrl+up": {Code: tea.KeyUp, Mod: tea.ModCtrl}, "ctrl+down": {Code: tea.KeyDown, Mod: tea.ModCtrl},
		"ctrl+backspace":  {Code: tea.KeyBackspace, Mod: tea.ModCtrl},
		"ctrl+shift+left": {Code: tea.KeyLeft, Mod: tea.ModCtrl | tea.ModShift},
		"alt+left":        {Code: tea.KeyLeft, Mod: tea.ModAlt}, "alt+right": {Code: tea.KeyRight, Mod: tea.ModAlt},
		"alt+shift+left":    {Code: tea.KeyLeft, Mod: tea.ModAlt | tea.ModShift},
		"alt+up":            {Code: tea.KeyUp, Mod: tea.ModAlt},
		"alt+down":          {Code: tea.KeyDown, Mod: tea.ModAlt},
		"alt+shift+up":      {Code: tea.KeyUp, Mod: tea.ModAlt | tea.ModShift},
		"shift+down":        {Code: tea.KeyDown, Mod: tea.ModShift},
		"alt+shift+down":    {Code: tea.KeyDown, Mod: tea.ModAlt | tea.ModShift},
		"alt+shift+right":   {Code: tea.KeyRight, Mod: tea.ModAlt | tea.ModShift},
		"alt+P":             {Code: 'p', Mod: tea.ModAlt | tea.ModShift},
		"alt+T":             {Code: 't', Mod: tea.ModAlt | tea.ModShift},
		"alt+shift+enter":   {Code: tea.KeyEnter, Mod: tea.ModAlt | tea.ModShift},
		"ctrl+alt+up":       {Code: tea.KeyUp, Mod: tea.ModCtrl | tea.ModAlt},
		"ctrl+alt+down":     {Code: tea.KeyDown, Mod: tea.ModCtrl | tea.ModAlt},
		"ctrl+alt+shift+up": {Code: tea.KeyUp, Mod: tea.ModCtrl | tea.ModAlt | tea.ModShift},
	}
	var cmd tea.Cmd
	for _, k := range keys {
		var msgs []tea.KeyPressMsg
		switch {
		case special[k].Code != 0:
			msgs = append(msgs, special[k])
		case k == "alt+enter":
			msgs = append(msgs, tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModAlt})
		case strings.HasPrefix(k, "alt+") && len(k) == 5:
			msgs = append(msgs, tea.KeyPressMsg{Code: rune(k[4]), Mod: tea.ModAlt})
		case strings.HasPrefix(k, "ctrl+"):
			msgs = append(msgs, tea.KeyPressMsg{Code: rune(k[5]), Mod: tea.ModCtrl})
		default:
			for _, r := range k {
				msgs = append(msgs, tea.KeyPressMsg{Code: r, Text: string(r)})
			}
		}
		for _, msg := range msgs {
			var next tea.Model
			next, cmd = m.Update(msg)
			m = next.(Model)
		}
	}
	return m, cmd
}

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func newTestModel(t *testing.T) (Model, string, string) {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "data"))
	cfgPath := filepath.Join(tmp, "config", "notat", "config.toml")
	m := New(cfgPath)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return next.(Model), cfgPath, tmp
}

// setUp gets past the folder prompt with a fresh notes folder.
func setUp(t *testing.T) (Model, string) {
	t.Helper()
	m, _, tmp := newTestModel(t)
	root := filepath.Join(tmp, "notes")
	m.setupInput.SetValue(root)
	m, _ = press(t, m, "enter")
	return m, root
}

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

// withConfig starts notat with a config.toml containing text, plus a notes
// folder holding one note.
func withConfig(t *testing.T, text string) (Model, string) {
	t.Helper()
	_, cfgPath, tmp := newTestModel(t)
	root := filepath.Join(tmp, "notes")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "n.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	full := "base_folder = \"" + root + "\"\n" + text
	if err := os.WriteFile(cfgPath, []byte(full), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(cfgPath)
	m.width, m.height = 100, 30
	return m, root
}

func editorPos(line, col int) editor.Pos { return editor.Pos{Line: line, Col: col} }

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// wide makes the window wide enough for two notes side by side.
func wide(t *testing.T, m Model, w int) Model {
	t.Helper()
	next, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: 30})
	return next.(Model)
}

func send(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	next, cmd := m.Update(msg)
	return settle(t, next.(Model), cmd)
}

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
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

func windowSize(w, h int) tea.WindowSizeMsg { return tea.WindowSizeMsg{Width: w, Height: h} }
