package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func selectedPath(m Model) string {
	if n := m.tree.selected(); n != nil {
		return n.Path
	}
	return ""
}

func TestCopyAndPaste(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"Templates/Step.md": "# Step", "Steps/a.md": ""})
	m.tree.selectPath(filepath.Join(root, "Templates", "Step.md"))
	m, _ = press(t, m, "c")
	if !strings.Contains(m.message, "Copied Step") {
		t.Errorf("message after c = %q", m.message)
	}

	// Paste into the folder of the selected note; Esc makes nothing.
	m.tree.selectPath(filepath.Join(root, "Steps", "a.md"))
	m, _ = press(t, m, "p")
	if m.prompt == nil || m.prompt.input.Value() != "Copy Step" {
		t.Fatal("p should open the name field with Copy Step")
	}
	m, _ = press(t, m, "esc")
	copied := filepath.Join(root, "Steps", "Copy Step.md")
	if fileExists(copied) {
		t.Fatal("Esc should not create the copy")
	}

	// Paste again, into the selected folder, and keep the name.
	m.tree.selectPath(filepath.Join(root, "Steps"))
	m, _ = press(t, m, "p", "enter")
	if readFile(t, copied) != "# Step" {
		t.Error("the copy should hold the template text")
	}
	if selectedPath(m) != copied {
		t.Errorf("cursor on %q, want the copy", selectedPath(m))
	}
	if readFile(t, filepath.Join(root, "Templates", "Step.md")) != "# Step" {
		t.Error("the original changed")
	}
}

func TestPasteTakenNameKeepsFieldOpen(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"Step.md": "new", "Copy Step.md": "old"})
	m.tree.selectPath(filepath.Join(root, "Step.md"))
	m, _ = press(t, m, "c", "p", "enter")
	if m.prompt == nil || !strings.Contains(m.prompt.problem, "already exists") {
		t.Fatal("a taken name should keep the field open with a message")
	}
	if readFile(t, filepath.Join(root, "Copy Step.md")) != "old" {
		t.Error("an existing note was overwritten")
	}
	m.prompt.input.SetValue("Step 20")
	m, _ = press(t, m, "enter")
	if m.prompt != nil || readFile(t, filepath.Join(root, "Step 20.md")) != "new" {
		t.Error("a free name should create the copy")
	}
}

func TestPasteNothingCopied(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"n.md": ""})
	m.tree.selectPath(filepath.Join(root, "n.md"))
	m, _ = press(t, m, "p")
	if m.prompt != nil || !strings.Contains(m.message, "Nothing copied") {
		t.Errorf("prompt = %v, message = %q", m.prompt != nil, m.message)
	}
}

func TestDuplicate(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"A/n.md": "text", "A/Sub/x.md": "x"})
	m.tree.selectPath(filepath.Join(root, "A", "n.md"))
	m, _ = press(t, m, "alt+d")
	if m.prompt == nil || m.prompt.input.Value() != "Copy n" {
		t.Fatal("alt+d should open the name field with Copy n")
	}
	m, _ = press(t, m, "enter")
	dup := filepath.Join(root, "A", "Copy n.md")
	if readFile(t, dup) != "text" || selectedPath(m) != dup {
		t.Errorf("duplicate not made in the same folder or not selected (%q)", selectedPath(m))
	}

	// A folder is duplicated with what's inside it.
	m.tree.selectPath(filepath.Join(root, "A", "Sub"))
	m, _ = press(t, m, "alt+d", "enter")
	if readFile(t, filepath.Join(root, "A", "Copy Sub", "x.md")) != "x" {
		t.Error("folder duplicate should hold its notes")
	}
	if m.treeClip != "" {
		t.Error("duplicate should not change the clipboard")
	}
}

func TestMoveNote(t *testing.T) {
	m, root := notesFolder(t, map[string]string{
		"A/n.md":     "see [other](../Home.md)",
		"B/Sub/k.md": "",
		"Home.md":    "[[A/n]] and [[n]]",
	})
	note := filepath.Join(root, "A", "n.md")
	m.tree.selectPath(note)
	m, _ = press(t, m, "m")
	if m.mover == nil {
		t.Fatal("m should open the move dialog")
	}
	for _, c := range m.mover.cands {
		if c.Text == "A" {
			t.Error("the note's own folder should not be listed")
		}
	}
	m, _ = press(t, m, "bsub")
	if len(m.mover.shown) == 0 || m.mover.cands[m.mover.shown[0].Index].Text != "B/Sub" {
		t.Fatal("fuzzy search should find B/Sub")
	}
	m, _ = press(t, m, "enter")

	moved := filepath.Join(root, "B", "Sub", "n.md")
	if m.mover != nil || fileExists(note) || !fileExists(moved) {
		t.Fatalf("note not moved; message %q", m.message)
	}
	if selectedPath(m) != moved {
		t.Errorf("cursor on %q, want the moved note", selectedPath(m))
	}
	if got := readFile(t, filepath.Join(root, "Home.md")); got != "[[B/Sub/n]] and [[n]]" {
		t.Errorf("Home.md = %q", got)
	}
	if got := readFile(t, moved); got != "see [other](../../Home.md)" {
		t.Errorf("moved note = %q", got)
	}
	if !strings.Contains(m.message, "Updated 2 links in 2 notes") {
		t.Errorf("message = %q", m.message)
	}
}

func TestMoveKeepsOpenTabs(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"A/n.md": "", "B/x.md": "", "Home.md": "[[A/n]]"})

	// Home.md is edited (and saved on leaving it) and has a link that will change.
	m.openNote(filepath.Join(root, "Home.md"))
	m, _ = press(t, m, "end", " edit")
	m.openNoteIn(filepath.Join(root, "A", "n.md"), nil)
	m, _ = press(t, m, "text", "ctrl+e")

	m.tree.selectPath(filepath.Join(root, "A"))
	m, _ = press(t, m, "m", "B", "enter")
	moved := filepath.Join(root, "B", "A", "n.md")
	if m.openPath != moved || m.editor.Text() != "text" || m.dirty() {
		t.Errorf("active tab: path %q, text %q, dirty %v", m.openPath, m.editor.Text(), m.dirty())
	}
	m.storeTab()
	home := m.tabs[0]
	if home.editor.Text() != "[[B/A/n]] edit" || home.dirty() {
		t.Errorf("Home tab = %q, dirty %v", home.editor.Text(), home.dirty())
	}
	if readFile(t, filepath.Join(root, "Home.md")) != "[[B/A/n]] edit" || home.saved != "[[B/A/n]] edit" {
		t.Errorf("Home.md on disk or saved copy not updated: saved %q", home.saved)
	}
	home.editor.Undo()
	if home.editor.Text() != "[[A/n]] edit" {
		t.Errorf("undo should take back the link change, got %q", home.editor.Text())
	}
}

func TestMoveRefusesTakenName(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"n.md": "mine", "B/n.md": "theirs"})
	m.tree.selectPath(filepath.Join(root, "n.md"))
	m, _ = press(t, m, "m", "B", "enter")
	if !m.isError || !strings.Contains(m.message, "already exists in B") {
		t.Errorf("message = %q", m.message)
	}
	if readFile(t, filepath.Join(root, "B", "n.md")) != "theirs" || !fileExists(filepath.Join(root, "n.md")) {
		t.Error("a refused move changed files")
	}
}

func TestMoveEscAndNoTargets(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"n.md": ""})
	m.tree.selectPath(filepath.Join(root, "n.md"))
	m, _ = press(t, m, "m")
	if m.mover != nil {
		t.Error("with no other folder, the dialog should not open")
	}

	m, root = notesFolder(t, map[string]string{"n.md": "", "B/x.md": ""})
	m.tree.selectPath(filepath.Join(root, "n.md"))
	m, _ = press(t, m, "m", "esc")
	if m.mover != nil || !fileExists(filepath.Join(root, "n.md")) {
		t.Error("Esc should close without moving")
	}
}

func TestCopiedItemFollowsMove(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"A/n.md": "x", "B/k.md": ""})
	m.tree.selectPath(filepath.Join(root, "A", "n.md"))
	m, _ = press(t, m, "c", "m", "B", "enter", "p", "enter")
	if readFile(t, filepath.Join(root, "B", "Copy n.md")) != "x" {
		t.Errorf("paste after moving the copied note failed: %q", m.message)
	}
}

func TestTreeKeysInHelp(t *testing.T) {
	m, _ := setUp(t)
	m, _ = press(t, m, "f1")
	want := map[string]bool{"Copy note or folder": false, "Paste the copied note or folder here": false,
		"Duplicate note or folder": false, "Move note or folder to another folder": false}
	for _, r := range m.helpRows() {
		if _, ok := want[r.binding.Description]; ok {
			want[r.binding.Description] = true
		}
	}
	for desc, found := range want {
		if !found {
			t.Errorf("help is missing %q", desc)
		}
	}
}

func TestMoverView(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"n.md": "", "Projects/x.md": ""})
	m.tree.selectPath(filepath.Join(root, "n.md"))
	m, _ = press(t, m, "m")
	view := stripANSI(m.View().Content)
	for _, want := range []string{"Move n.md to", "Projects", "Enter move"} {
		if !strings.Contains(view, want) {
			t.Errorf("move dialog is missing %q", want)
		}
	}
	if n := len(strings.Split(view, "\n")); n != 30 {
		t.Errorf("view has %d lines, want 30", n)
	}
}

func TestPromptIsCentredModal(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"Step.md": "", "Copy Step.md": ""})
	m.tree.selectPath(filepath.Join(root, "Step.md"))
	m, _ = press(t, m, "alt+d", "enter")
	view := stripANSI(m.View().Content)
	lines := strings.Split(view, "\n")
	if len(lines) != 30 {
		t.Fatalf("view has %d lines, want 30", len(lines))
	}
	at := -1
	for i, l := range lines {
		if strings.Contains(l, "Copy Step.md already exists") {
			at = i
		}
	}
	if at < 5 || at > 25 {
		t.Errorf("the prompt should be in the middle of the screen, error found on line %d", at)
	}
	if strings.Contains(lines[28], "Copy Step") {
		t.Error("the prompt should not be in the bottom bar")
	}

	// Yes/no questions too.
	m, _ = press(t, m, "esc", "d")
	view = stripANSI(m.View().Content)
	lines = strings.Split(view, "\n")
	for i, l := range lines {
		if strings.Contains(l, "to the trash?") && (i < 5 || i > 25) {
			t.Errorf("delete question on line %d", i)
		}
	}
	if !strings.Contains(view, "to the trash?") {
		t.Error("delete question not shown")
	}
}

func TestCopyBoxText(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"Templates/Step.md": "", "Steps/a.md": ""})
	m.tree.selectPath(filepath.Join(root, "Templates", "Step.md"))
	m, _ = press(t, m, "alt+d")
	view := stripANSI(m.View().Content)
	for _, want := range []string{"─ Duplicate ─", "File: Step.md", "From: Templates", "To: Templates", "New name: Copy Step"} {
		if !strings.Contains(view, want) {
			t.Errorf("duplicate box is missing %q", want)
		}
	}

	m, _ = press(t, m, "esc", "c")
	m.tree.selectPath(filepath.Join(root, "Steps"))
	m, _ = press(t, m, "p")
	view = stripANSI(m.View().Content)
	for _, want := range []string{"─ Copy ─", "File: Step.md", "From: Templates", "To: Steps", "New name: Copy Step"} {
		if !strings.Contains(view, want) {
			t.Errorf("copy box is missing %q", want)
		}
	}
}
