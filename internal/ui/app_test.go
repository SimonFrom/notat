package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/clipboard"
	"github.com/SimonFrom/notat/internal/config"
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

func TestFirstLaunchCreatesFolderAndRemembersIt(t *testing.T) {
	m, cfgPath, tmp := newTestModel(t)
	if m.screen != screenSetup {
		t.Fatal("first launch should ask for a folder")
	}
	root := filepath.Join(tmp, "notes")
	m.setupInput.SetValue(root)
	m, _ = press(t, m, "enter")

	if m.screen != screenMain {
		t.Fatalf("still on setup screen: %s", m.message)
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		t.Fatal("notes folder was not created")
	}
	cfg, err := config.Load(cfgPath)
	if err != nil || cfg.BaseFolder != root {
		t.Fatalf("config = %+v, %v", cfg, err)
	}

	// Next launch opens the folder straight away.
	if again := New(cfgPath); again.screen != screenMain || again.root != root {
		t.Error("second launch did not reuse the saved folder")
	}
}

func TestMissingFolderAsksAgain(t *testing.T) {
	_, cfgPath, tmp := newTestModel(t)
	gone := filepath.Join(tmp, "gone")
	if err := config.Save(cfgPath, config.Config{BaseFolder: gone}); err != nil {
		t.Fatal(err)
	}
	m := New(cfgPath)
	if m.screen != screenSetup || m.setupInput.Value() != gone {
		t.Error("a missing folder should bring back the setup screen, prefilled")
	}
}

func TestCreateWriteSaveNote(t *testing.T) {
	m, root := setUp(t)
	m, _ = press(t, m, "f", "todo", "enter")

	path := filepath.Join(root, "todo.md")
	if m.openPath != path || m.focus != focusEditor {
		t.Fatalf("new note not opened in editor: open=%q focus=%v msg=%q", m.openPath, m.focus, m.message)
	}
	m, _ = press(t, m, "hello world")
	if !m.dirty() || !strings.Contains(m.statusBar(), "Unsaved") {
		t.Error("typing should mark the note unsaved")
	}
	if !strings.Contains(m.statusBar(), "2 words · 11 characters") || !strings.Contains(m.statusBar(), "todo.md") {
		t.Errorf("status bar = %q", m.statusBar())
	}
	m, _ = press(t, m, "ctrl+s")
	if data, _ := os.ReadFile(path); string(data) != "hello world" {
		t.Errorf("file = %q", data)
	}
	if m.dirty() || !strings.Contains(m.statusBar(), "Saved") {
		t.Error("note should be saved")
	}
}

func TestQuitAsksAboutUnsavedChanges(t *testing.T) {
	m, root := setUp(t)
	m, _ = press(t, m, "f", "a", "enter", "text")

	m, cmd := press(t, m, "ctrl+q")
	if isQuit(cmd) || m.prompt == nil {
		t.Fatal("quitting with unsaved changes should ask first")
	}
	m, cmd = press(t, m, "esc")
	if isQuit(cmd) || m.prompt != nil {
		t.Fatal("esc should cancel quitting")
	}
	m, _ = press(t, m, "ctrl+q")
	_, cmd = press(t, m, "y")
	if !isQuit(cmd) {
		t.Fatal("y should save and quit")
	}
	if data, _ := os.ReadFile(filepath.Join(root, "a.md")); string(data) != "text" {
		t.Errorf("file = %q, want saved text", data)
	}
}

func TestQuitWithoutSaving(t *testing.T) {
	m, root := setUp(t)
	m, _ = press(t, m, "f", "a", "enter", "text", "ctrl+q")
	_, cmd := press(t, m, "n")
	if !isQuit(cmd) {
		t.Fatal("n should quit without saving")
	}
	if data, _ := os.ReadFile(filepath.Join(root, "a.md")); len(data) != 0 {
		t.Errorf("file = %q, want unchanged", data)
	}
}

func TestSwitchingNoteAsksAboutUnsavedChanges(t *testing.T) {
	m, root := setUp(t)
	m, _ = press(t, m, "f", "a", "enter", "ctrl+e", "f", "b", "enter")
	// b is open; type, then go back to a.
	m, _ = press(t, m, "changed", "ctrl+e")
	m.tree.selectPath(filepath.Join(root, "a.md"))
	m, _ = press(t, m, "enter")
	if m.prompt == nil || m.openPath != filepath.Join(root, "b.md") {
		t.Fatal("opening another note with unsaved changes should ask first")
	}
	m, _ = press(t, m, "y")
	if m.openPath != filepath.Join(root, "a.md") {
		t.Errorf("open = %q, want a.md", m.openPath)
	}
	if data, _ := os.ReadFile(filepath.Join(root, "b.md")); string(data) != "changed" {
		t.Errorf("b.md = %q, want saved", data)
	}
}

func TestFolderRenameAndTree(t *testing.T) {
	m, root := setUp(t)
	m, _ = press(t, m, "F", "Projects", "enter")
	if m.tree.selected() == nil || m.tree.selected().Path != filepath.Join(root, "Projects") {
		t.Fatal("new folder should be selected")
	}
	m, _ = press(t, m, "f", "plan", "enter")
	note := filepath.Join(root, "Projects", "plan.md")
	if m.openPath != note {
		t.Fatalf("note should be created inside the selected folder, open = %q", m.openPath)
	}

	// Rename the folder that holds the open note.
	m, _ = press(t, m, "ctrl+e")
	m.tree.selectPath(filepath.Join(root, "Projects"))
	m, _ = press(t, m, "r")
	if m.prompt == nil || m.prompt.input.Value() != "Projects" {
		t.Fatal("rename should be prefilled with the current name")
	}
	m.prompt.input.SetValue("Work")
	m, _ = press(t, m, "enter")
	if m.openPath != filepath.Join(root, "Work", "plan.md") {
		t.Errorf("open note path not updated after rename: %q", m.openPath)
	}

	// Collapse with left, expand with right.
	m.tree.selectPath(filepath.Join(root, "Work"))
	m, _ = press(t, m, "left")
	if len(m.tree.rows) != 1 {
		t.Errorf("rows after collapse = %d, want 1", len(m.tree.rows))
	}
	m, _ = press(t, m, "right")
	if len(m.tree.rows) != 2 {
		t.Errorf("rows after expand = %d, want 2", len(m.tree.rows))
	}
}

func TestDeleteMovesToTrash(t *testing.T) {
	m, root := setUp(t)
	m, _ = press(t, m, "f", "old", "enter", "ctrl+e")
	m, _ = press(t, m, "d")
	if m.prompt == nil {
		t.Fatal("delete should ask first")
	}
	m, _ = press(t, m, "n")
	if _, err := os.Stat(filepath.Join(root, "old.md")); err != nil {
		t.Fatal("n should keep the note")
	}
	m, _ = press(t, m, "d", "y")
	if _, err := os.Stat(filepath.Join(root, "old.md")); !os.IsNotExist(err) {
		t.Fatal("note should be gone from the notes folder")
	}
	trashed := filepath.Join(os.Getenv("XDG_DATA_HOME"), "Trash", "files", "old.md")
	if _, err := os.Stat(trashed); err != nil {
		t.Errorf("note not in trash: %v", err)
	}
	if m.openPath != "" {
		t.Error("deleting the open note should close it")
	}
}

func TestFoldTreeAndFocus(t *testing.T) {
	m, _ := setUp(t)
	m, _ = press(t, m, "ctrl+e")
	if m.focus != focusTree {
		t.Error("editor needs an open note before it can get focus")
	}
	m, _ = press(t, m, "f", "n", "enter", "ctrl+b")
	if !m.treeHidden {
		t.Error("ctrl+b should hide the tree")
	}
	m, _ = press(t, m, "ctrl+e")
	if m.treeHidden || m.focus != focusTree {
		t.Error("switching focus to the tree should show it again")
	}
}

func TestViewFitsScreen(t *testing.T) {
	m, _ := setUp(t)
	m, _ = press(t, m, "f", "a note with a rather long name that will not fit", "enter", "some text")
	lines := strings.Split(m.View().Content, "\n")
	if len(lines) != 30 {
		t.Errorf("view has %d lines, want 30", len(lines))
	}
}

func TestTabsAreKeptWhenSaving(t *testing.T) {
	m, root := setUp(t)
	path := filepath.Join(root, "tabs.md")
	if err := os.WriteFile(path, []byte("- list\n\t- nested\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m.reloadTree(path)
	m, _ = press(t, m, "enter")
	if m.dirty() {
		t.Error("opening a note with tabs should not mark it unsaved")
	}
	m, _ = press(t, m, "x", "backspace", "ctrl+s")
	if data, _ := os.ReadFile(path); string(data) != "- list\n\t- nested\n" {
		t.Errorf("file = %q, tabs should be kept", data)
	}
}

func TestEditorKeys(t *testing.T) {
	m, root := setUp(t)
	m, _ = press(t, m, "f", "n", "enter", "hello", "enter", "world")
	next, _ := m.Update(tea.PasteMsg{Content: "\npasted"})
	m = next.(Model)
	if got := m.editor.Text(); got != "hello\nworld\npasted" {
		t.Fatalf("text = %q", got)
	}

	// Shift+Home selects to the line start; typing replaces it.
	m, _ = press(t, m, "up")
	shiftHome := tea.KeyPressMsg{Code: tea.KeyHome, Mod: tea.ModShift}
	next, _ = m.Update(shiftHome)
	m = next.(Model)
	if got := m.editor.SelectedText(); got != "world" {
		t.Fatalf("selected = %q", got)
	}
	m, _ = press(t, m, "W")
	if got := m.editor.Text(); got != "hello\nW\npasted" {
		t.Errorf("text = %q", got)
	}

	// Tab inserts a real tab.
	m, _ = press(t, m, "tab")
	m, _ = press(t, m, "ctrl+s")
	if data, _ := os.ReadFile(filepath.Join(root, "n.md")); string(data) != "hello\nW\t\npasted" {
		t.Errorf("file = %q", data)
	}
}

func TestCopy(t *testing.T) {
	m, _ := setUp(t)
	m, _ = press(t, m, "f", "n", "enter", "copy me")
	m, cmd := press(t, m, "ctrl+c")
	if cmd != nil || m.message != "Nothing selected" {
		t.Errorf("copy without a selection: cmd=%v message=%q", cmd != nil, m.message)
	}

	m, _ = press(t, m, "ctrl+a")
	if got := m.editor.SelectedText(); got != "copy me" {
		t.Fatalf("ctrl+a selected %q", got)
	}
	m, cmd = press(t, m, "ctrl+c")
	if cmd == nil {
		t.Fatal("copy should return a command")
	}

	// Without a clipboard tool, notat falls back to the terminal (OSC 52).
	next, cmd := m.Update(copyResult{text: "copy me", err: clipboard.ErrNoTool})
	m = next.(Model)
	if cmd == nil || m.message != "Copied" {
		t.Errorf("fallback: cmd=%v message=%q", cmd != nil, m.message)
	}
}

func TestCursorShownOnlyInEditor(t *testing.T) {
	m, _ := setUp(t)
	if m.View().Cursor != nil {
		t.Error("no cursor while the tree has focus")
	}
	m, _ = press(t, m, "f", "n", "enter", "ab")
	// Line numbers are on by default: "1 " comes before the text, and the
	// tab bar is above it.
	c := m.View().Cursor
	if c == nil || c.X != m.editorLeft()+4 || c.Y != 1 {
		t.Errorf("cursor = %+v, want x=%d y=1", c, m.editorLeft()+4)
	}
}
