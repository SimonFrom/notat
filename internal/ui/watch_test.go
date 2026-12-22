package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/git"
)

// gitDoneHere ends the automatic pull that opening a folder starts, as it
// ends for a folder that isn't a git repo.
func gitDoneHere(m Model, root string) Model {
	next, _ := m.Update(gitDone{auto: true, root: root, err: git.ErrNotRepo})
	return next.(Model)
}

// check runs one background check to the end, as the timer would.
func check(t *testing.T, m Model) Model {
	t.Helper()
	cmd := m.startCheck()
	if cmd == nil {
		t.Fatal("no check started")
	}
	next, _ := m.Update(cmd())
	return next.(Model)
}

// outsideSetUp opens a.md, and runs the first check, which only looks.
func outsideSetUp(t *testing.T, text string) (Model, string) {
	t.Helper()
	m, root := setUp(t)
	m = gitDoneHere(m, root)
	writeFile(t, filepath.Join(root, "a.md"), text)
	m.reloadTree("")
	m.openNote(filepath.Join(root, "a.md"))
	return check(t, m), root
}

func TestOutsideChangeReloads(t *testing.T) {
	m, root := outsideSetUp(t, "one")
	writeFile(t, filepath.Join(root, "a.md"), "one two")
	m = check(t, m)
	if got := m.editor.Text(); got != "one two" || m.dirty() || m.prompt != nil {
		t.Fatalf("text = %q dirty=%v prompt=%v", got, m.dirty(), m.prompt != nil)
	}
	m, _ = press(t, m, "ctrl+z")
	if got := m.editor.Text(); got != "one" {
		t.Errorf("undo should bring back the text before the reload, got %q", got)
	}
}

func TestOutsideChangeKeepMine(t *testing.T) {
	m, root := outsideSetUp(t, "one")
	m, _ = press(t, m, "X")
	writeFile(t, filepath.Join(root, "a.md"), "from outside")
	m = check(t, m)
	if m.prompt == nil || !strings.Contains(m.prompt.text, "a.md changed outside notat") {
		t.Fatal("unsaved edits should ask")
	}
	m, _ = press(t, m, "n")
	if got := m.editor.Text(); got != "Xone" {
		t.Errorf("keep mine: text = %q", got)
	}
	// Something else changes: no new question about the same version.
	writeFile(t, filepath.Join(root, "b.md"), "B")
	m = check(t, m)
	if m.prompt != nil {
		t.Error("asked again about a version already answered")
	}
	m, _ = press(t, m, "ctrl+s")
	if data, _ := os.ReadFile(filepath.Join(root, "a.md")); string(data) != "Xone" {
		t.Errorf("saving should write mine, file has %q", data)
	}
}

func TestOutsideChangeLoadIt(t *testing.T) {
	m, root := outsideSetUp(t, "one")
	m, _ = press(t, m, "X")
	writeFile(t, filepath.Join(root, "a.md"), "from outside")
	m = check(t, m)
	m, _ = press(t, m, "y")
	if got := m.editor.Text(); got != "from outside" || m.dirty() {
		t.Fatalf("load it: text = %q dirty=%v", got, m.dirty())
	}
	m, _ = press(t, m, "ctrl+z")
	if got := m.editor.Text(); got != "Xone" {
		t.Errorf("undo should bring back my edits, got %q", got)
	}
}

func TestOutsideChangeEscKeepsMine(t *testing.T) {
	m, root := outsideSetUp(t, "one")
	m, _ = press(t, m, "X")
	writeFile(t, filepath.Join(root, "a.md"), "from outside")
	m = check(t, m)
	m, _ = press(t, m, "esc")
	writeFile(t, filepath.Join(root, "b.md"), "B")
	if m = check(t, m); m.prompt != nil || m.editor.Text() != "Xone" {
		t.Error("Esc should keep mine and not ask again")
	}
}

func TestDeletedOutside(t *testing.T) {
	m, root := outsideSetUp(t, "one")
	writeFile(t, filepath.Join(root, "b.md"), "B")
	m.openNoteIn(filepath.Join(root, "b.md"), nil)
	m, _ = press(t, m, "alt+1", "X") // a.md has unsaved edits
	m = check(t, m)
	os.Remove(filepath.Join(root, "a.md"))
	os.Remove(filepath.Join(root, "b.md"))
	m = check(t, m)
	if len(m.tabs) != 1 || m.openPath != filepath.Join(root, "a.md") || m.editor.Text() != "Xone" {
		t.Fatalf("tabs = %d, open = %s: the clean tab should close, the edited one stay", len(m.tabs), m.openPath)
	}
	if !strings.Contains(m.message, "unsaved edits (save to keep it): a.md. Closed: b.md") {
		t.Errorf("message = %q", m.message)
	}
}

func TestTreeFollowsOutside(t *testing.T) {
	m, root := setUp(t)
	m = gitDoneHere(m, root)
	writeFile(t, filepath.Join(root, "a.md"), "A")
	os.MkdirAll(filepath.Join(root, "sub"), 0o755)
	writeFile(t, filepath.Join(root, "sub", "c.md"), "C")
	m.tree.expanded[filepath.Join(root, "sub")] = true
	m.reloadTree(filepath.Join(root, "a.md"))
	m = check(t, m)

	writeFile(t, filepath.Join(root, "sub", "new.md"), "N")
	m = check(t, m)
	var names []string
	for _, n := range m.tree.rows {
		names = append(names, n.node.Name)
	}
	if got := strings.Join(names, ","); got != "sub,c.md,new.md,a.md" {
		t.Errorf("tree = %s", got)
	}
	if sel := m.tree.selected(); sel == nil || sel.Name != "a.md" {
		t.Error("the selection should stay")
	}
	if _, ok := m.index.Resolve("new", ""); !ok {
		t.Error("new notes should be linkable")
	}
}

func TestOwnSaveIsNotOutside(t *testing.T) {
	m, root := outsideSetUp(t, "one")
	m, _ = press(t, m, "X")
	cmd := m.startCheck() // reads the old file...
	stale := cmd()
	m, _ = press(t, m, "ctrl+s") // ...then notat saves
	next, _ := m.Update(stale)
	m = next.(Model)
	if m.editor.Text() != "Xone" || m.prompt != nil {
		t.Errorf("a check from before the save must be dropped: %q", m.editor.Text())
	}
	_ = root
}

func TestFocusStartsCheck(t *testing.T) {
	m, _ := outsideSetUp(t, "one")
	if _, cmd := m.Update(tea.FocusMsg{}); cmd == nil {
		t.Error("focus should start a check")
	}
	if !m.View().ReportFocus {
		t.Error("focus reporting should be on")
	}
}
