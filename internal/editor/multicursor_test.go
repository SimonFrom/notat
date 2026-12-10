package editor

import "testing"

func TestAddCursors(t *testing.T) {
	e := newEditor("alpha\nbeta\nx\ngamma", 40, 10)
	e.Right(false)
	e.Right(false)
	e.Right(false) // column 3
	if !e.AddCursorBelow() || !e.AddCursorBelow() || !e.AddCursorBelow() {
		t.Fatal("there were lines below")
	}
	if e.AddCursorBelow() {
		t.Error("no line below the last one")
	}
	if e.Cursors() != 4 || e.Cursor() != (Pos{3, 3}) {
		t.Errorf("cursors = %d, newest at %v", e.Cursors(), e.Cursor())
	}
	if !e.extraAt(2, 1) {
		t.Error("a short line gets its cursor at the end")
	}
	e.Insert("_")
	want := "alp_ha\nbet_a\nx_\ngam_ma"
	if e.Text() != want {
		t.Fatalf("text = %q, want %q", e.Text(), want)
	}
	e.Backspace()
	e.Backspace()
	if e.Text() != "alha\nbea\n\ngama" {
		t.Errorf("after two backspaces: %q", e.Text())
	}
	e.Backspace() // the empty line's cursor stays at its start
	if e.Text() != "aha\nba\n\ngma" {
		t.Errorf("backspace at a line start: %q", e.Text())
	}
}

func TestAddCursorAboveOnlyAdds(t *testing.T) {
	e := newEditor("a\nb\nc\nd", 40, 10)
	e.Down(false)
	e.Down(false)
	e.AddCursorAbove()
	e.AddCursorBelow() // adds below the lowest, doesn't remove
	e.AddCursorAbove()
	if e.Cursors() != 4 {
		t.Fatalf("cursors = %d", e.Cursors())
	}
	e.End(false)
	e.Insert("!")
	if e.Text() != "a!\nb!\nc!\nd!" {
		t.Errorf("text = %q", e.Text())
	}
}

func TestMultiMoveAndWords(t *testing.T) {
	e := newEditor("one two\nthree four", 40, 10)
	e.End(false)
	e.AddCursorBelow()
	e.WordLeft(false)
	e.Insert("X")
	if e.Text() != "one Xtwo\nthree Xfour" {
		t.Fatalf("text = %q", e.Text())
	}
	e.Home(false)
	e.Left(false) // stays on its own line
	e.Delete()
	e.WordRight(false)
	e.Right(false)
	e.DeleteWord() // deletes "ne " and "hree "
	if e.Text() != "Xtwo\nXfour" || e.Cursors() != 2 {
		t.Errorf("text = %q, cursors %d", e.Text(), e.Cursors())
	}
	e.End(false)
	e.Right(false) // stays at the line end
	e.Insert(".")
	if e.Text() != "Xtwo.\nXfour." {
		t.Errorf("text = %q, cursors %d", e.Text(), e.Cursors())
	}
}

func TestMultiUndoIsOneStep(t *testing.T) {
	e := newEditor("a\nb\nc", 40, 10)
	e.AddCursorBelow()
	e.AddCursorBelow()
	for _, s := range []string{"x", "y", " ", "z"} {
		e.Insert(s)
	}
	e.Backspace()
	if e.Text() != "xy a\nxy b\nxy c" {
		t.Fatalf("text = %q", e.Text())
	}
	e.Undo()
	if e.Text() != "a\nb\nc" || e.MultiCursor() {
		t.Errorf("undo should remove the whole edit and leave one cursor: %q", e.Text())
	}
	e.Redo()
	if e.Text() != "xy a\nxy b\nxy c" {
		t.Errorf("redo: %q", e.Text())
	}
}

func TestLeavingMultiCursor(t *testing.T) {
	cases := map[string]func(e *Editor){
		"up":         func(e *Editor) { e.Up(false) },
		"shift+left": func(e *Editor) { e.Left(true) },
		"enter":      func(e *Editor) { e.Newline() },
		"paste":      func(e *Editor) { e.Insert("two\nlines") },
		"click":      func(e *Editor) { e.MoveTo(Pos{0, 0}, false) },
		"select all": func(e *Editor) { e.SelectAll() },
		"esc":        func(e *Editor) { e.SingleCursor() },
	}
	for name, do := range cases {
		e := newEditor("a\nb\nc", 40, 10)
		e.AddCursorBelow()
		do(e)
		if e.MultiCursor() {
			t.Errorf("%s should go back to one cursor", name)
		}
	}
	e := newEditor("ab\ncd", 40, 10)
	e.AddCursorBelow()
	e.Insert("xy") // a one-line paste goes to every cursor
	if e.Text() != "xyab\nxycd" {
		t.Errorf("paste: %q", e.Text())
	}
}

func TestExtraCursorsShowRawMarkdownAndAreDrawn(t *testing.T) {
	e := newEditor("**a**\n**b**\n**c**", 40, 10)
	e.Focus()
	e.AddCursorBelow()
	if !e.rawLine(0) || !e.rawLine(1) || e.rawLine(2) {
		t.Error("lines with a cursor show raw markdown")
	}
	content, _, _, _ := e.View()
	if want := caret(Style{}).lipgloss().Render("*"); !contains(content, want) {
		t.Errorf("extra cursor not drawn in %q", content)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
