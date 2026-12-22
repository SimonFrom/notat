package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimonFrom/notat/internal/links"
)

// openIn opens the note at rel and lets the backlink count finish.
func openIn(t *testing.T, m Model, root, rel string) Model {
	t.Helper()
	cmd := m.openNote(filepath.Join(root, rel))
	next, _ := m.Update(nil)
	return settle(t, next.(Model), cmd)
}

func TestFollowLinkOpensNewTab(t *testing.T) {
	m, root := notesFolder(t, map[string]string{
		"Home.md":           "intro\nsee [[Plan#Next steps|the plan]] now",
		"Projects/Plan.md":  "# Plan\ntext\n## Next steps\nmore",
		"Projects/Other.md": "",
	})
	m = openIn(t, m, root, "Home.md")
	m = typeIn(t, m, "x") // unsaved change, kept in its tab
	m.editor.Select(editorPos(1, 6), editorPos(1, 6))

	m = typeIn(t, m, "ctrl+g")
	if m.prompt != nil {
		t.Fatal("a new tab needs no prompt")
	}
	if m.openPath != filepath.Join(root, "Projects", "Plan.md") || len(m.tabs) != 2 || m.active != 1 {
		t.Fatalf("open = %q, %d tabs, active %d", m.openPath, len(m.tabs), m.active)
	}
	if m.editor.Cursor().Line != 2 {
		t.Errorf("cursor on line %d, want the heading on line 2", m.editor.Cursor().Line)
	}
	// The tree unfolds to the open note.
	if n := m.tree.selected(); n == nil || n.Path != m.openPath {
		t.Errorf("tree selection = %v", n)
	}

	// Following the same link again goes to the open tab.
	m = typeIn(t, m, "alt+1", "ctrl+g")
	if len(m.tabs) != 2 || m.active != 1 {
		t.Errorf("%d tabs, active %d", len(m.tabs), m.active)
	}
	m = typeIn(t, m, "alt+1")
	if !strings.Contains(m.editor.Text(), "x") || m.dirty() {
		t.Error("the first tab should keep its change, saved when it was left")
	}
}

func TestFollowLinkCreatesMissingNote(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "[[Ideas/New note]] [[Old]]"})
	m = openIn(t, m, root, "a.md")
	if m.editor.LinkExists(linkTo("Ideas/New note")) {
		t.Error("missing link should be reported as missing")
	}
	m = typeIn(t, m, "ctrl+g")
	want := filepath.Join(root, "Ideas", "New note.md")
	if m.openPath != want || !fileExists(want) {
		t.Fatalf("open = %q", m.openPath)
	}
	if !strings.HasPrefix(m.message, "Created") {
		t.Errorf("message = %q", m.message)
	}
	if !m.editor.LinkExists(linkTo("New note")) {
		t.Error("the new note should be found by links now")
	}
}

func TestMarkdownLinkAndWebLink(t *testing.T) {
	m, root := notesFolder(t, map[string]string{
		"sub/a.md": "[b](b.md) [web](https://example.org)",
		"sub/b.md": "",
	})
	m = openIn(t, m, root, "sub/a.md")
	m = typeIn(t, m, "ctrl+g")
	if m.openPath != filepath.Join(root, "sub", "b.md") {
		t.Fatalf("open = %q", m.openPath)
	}
	m = typeIn(t, m, "alt+1", "end", "ctrl+g")
	if m.openPath != filepath.Join(root, "sub", "a.md") || m.message != "No link under the cursor" {
		t.Errorf("web link: %q, %q", m.openPath, m.message)
	}
}

func TestLinkCompletion(t *testing.T) {
	m, root := notesFolder(t, map[string]string{
		"a.md": "", "Projects/Plan.md": "", "Archive/Plan.md": "", "Meeting notes.md": "",
	})
	m = openIn(t, m, root, "a.md")
	m = typeIn(t, m, "see [[")
	if m.complete == nil || len(m.complete.items) != 4 {
		t.Fatalf("[[ should list every note: %+v", m.complete)
	}
	if !strings.Contains(m.View().Content, "Meeting notes") {
		t.Error("the list should be drawn")
	}
	m = typeIn(t, m, "mtg")
	if len(m.complete.items) == 0 || m.complete.items[0].text != "Meeting notes" {
		t.Fatalf("items = %+v", m.complete.items)
	}
	m = typeIn(t, m, "enter")
	if got := m.editor.Text(); got != "see [[Meeting notes]]" {
		t.Errorf("Text = %q", got)
	}
	if m.complete != nil {
		t.Error("the list should close")
	}

	// A name two notes share is completed with its path.
	m = typeIn(t, m, " [[plan", "down", "tab")
	if got := m.editor.Text(); !strings.HasSuffix(got, " [[Projects/Plan]]") && !strings.HasSuffix(got, " [[Archive/Plan]]") {
		t.Errorf("Text = %q", got)
	}

	// Esc closes the list and keeps the text.
	m = typeIn(t, m, " [[x", "esc")
	if m.complete != nil || !strings.HasSuffix(m.editor.Text(), "[[x") {
		t.Errorf("esc: %v %q", m.complete != nil, m.editor.Text())
	}
	m = typeIn(t, m, "y")
	if m.complete != nil {
		t.Error("the list should stay closed for this link")
	}
}

// Moving the cursor into a link doesn't open the list, so up and down
// still leave the line.
func TestLinkCompletionNotOnMove(t *testing.T) {
	m, root := notesFolder(t, map[string]string{
		"a.md": "see [[Plan]]\nnext", "Plan.md": "",
	})
	m = openIn(t, m, root, "a.md")
	m = typeIn(t, m, "right", "right", "right", "right", "right", "right", "right")
	if m.complete != nil {
		t.Fatal("moving into a link should not open the list")
	}
	m = typeIn(t, m, "down")
	if got := m.editor.Cursor().Line; got != 1 {
		t.Errorf("down: cursor on line %d, want 1", got)
	}

	// Typing inside the link still opens it, and moving away closes it.
	m = typeIn(t, m, "up", "x")
	if m.complete == nil {
		t.Fatal("typing inside a link should open the list")
	}
	m = typeIn(t, m, "right")
	if m.complete != nil {
		t.Error("moving the cursor should close the list")
	}
}

func TestBacklinks(t *testing.T) {
	m, root := notesFolder(t, map[string]string{
		"Target.md": "me",
		"a.md":      "one\n[[Target]]",
		"b.md":      "[[target|t]] and [[Target#x]]",
		"c.md":      "no links",
	})
	m = openIn(t, m, root, "Target.md")
	if !strings.Contains(m.statusBar(), "2 backlinks") {
		t.Errorf("status bar = %q", m.statusBar())
	}
	m = typeIn(t, m, "ctrl+l")
	if m.finder == nil || m.finder.mode != backlinksOf {
		t.Fatal("Ctrl+L should open the backlinks")
	}
	if m.finder.status != "Linked from 2 notes" {
		t.Errorf("status = %q", m.finder.status)
	}
	m = typeIn(t, m, "enter")
	if m.openPath != filepath.Join(root, "a.md") || m.editor.Cursor() != editorPos(1, 0) {
		t.Errorf("open = %q at %v", m.openPath, m.editor.Cursor())
	}

	// Saving updates the count.
	if err := os.WriteFile(filepath.Join(root, "c.md"), []byte("[[Target]]"), 0o644); err != nil {
		t.Fatal(err)
	}
	m = openIn(t, m, root, "Target.md")
	m = typeIn(t, m, "ctrl+s")
	if !strings.Contains(m.statusBar(), "3 backlinks") {
		t.Errorf("after save: %q", m.statusBar())
	}
}

func TestOpenNoteUnfoldsTree(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"A/B/deep.md": "", "top.md": ""})
	m = typeIn(t, m, "ctrl+p", "deep", "enter")
	if m.openPath != filepath.Join(root, "A", "B", "deep.md") {
		t.Fatalf("open = %q", m.openPath)
	}
	if !m.tree.expanded[filepath.Join(root, "A")] || !m.tree.expanded[filepath.Join(root, "A", "B")] {
		t.Error("folders above the note should be open")
	}
	if n := m.tree.selected(); n == nil || n.Path != m.openPath {
		t.Errorf("tree selection = %v", n)
	}
}

func linkTo(target string) links.Link { return links.Link{Target: target, Wiki: true} }

// A note named "CLAUDE.md.md" is linked as [[CLAUDE.md]]; following the
// link must open it, not create CLAUDE.md.
func TestFollowLinkToNoteNamedWithMD(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "", "Claude/CLAUDE.md.md": "rules", "pic.png": ""})
	m = openIn(t, m, root, "a.md")
	m = typeIn(t, m, "[[claude", "enter", "left", "ctrl+g", "n")
	if m.openPath != filepath.Join(root, "Claude", "CLAUDE.md.md") {
		t.Fatalf("open = %q, message %q, text %q at %v", m.openPath, m.message, m.editor.Text(), m.editor.Cursor())
	}
	if fileExists(filepath.Join(root, "CLAUDE.md")) {
		t.Error("no new note should be created")
	}

	// Links to images aren't turned into notes.
	m = openIn(t, m, root, "a.md")
	m.editor.SetText("[[pic.png]]")
	m = typeIn(t, m, "ctrl+g")
	if fileExists(filepath.Join(root, "pic.png.md")) || fileExists(filepath.Join(root, "pic.md")) || m.openPath != filepath.Join(root, "a.md") {
		t.Errorf("attachment link: open %q, message %q", m.openPath, m.message)
	}
}

// A long path in the note list is cut from the left, so the note's name
// stays visible.
func TestLinkCompletionShowsNameOfLongPath(t *testing.T) {
	long := "Datamatiker/Fremtidige projekter/notat/Steps/Step 22 - Dark theme.md"
	m, root := notesFolder(t, map[string]string{"a.md": "", long: ""})
	m = openIn(t, m, root, "a.md")
	m = typeIn(t, m, "[[", "dark")
	if m.complete == nil || len(m.complete.items) != 1 {
		t.Fatalf("complete = %+v", m.complete)
	}
	if !strings.Contains(stripANSI(m.View().Content), "Step 22 - Dark theme") {
		t.Errorf("the note's name should show:\n%s", m.View().Content)
	}
}

func TestFitPath(t *testing.T) {
	cases := []struct {
		text      string
		nameStart int
		width     int
		want      string
	}{
		{"Plan", 0, 10, "Plan"},
		{"Projects/Plan", 9, 20, "Projects/Plan"},
		{"Projects/Plan", 9, 8, "…ts/Plan"},
		{"Projects/A very long name", 9, 8, "A very …"},
	}
	for _, c := range cases {
		from, to, left, right := fitPath([]rune(c.text), c.nameStart, c.width)
		got := string([]rune(c.text)[from:to])
		if left {
			got = "…" + got
		}
		if right {
			got += "…"
		}
		if got != c.want {
			t.Errorf("fitPath(%q, %d) = %q, want %q", c.text, c.width, got, c.want)
		}
	}
}
