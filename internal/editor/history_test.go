package editor

import "testing"

func typeText(e *Editor, s string) {
	for _, r := range s {
		e.Insert(string(r))
	}
}

func TestUndoTypingByWord(t *testing.T) {
	e := newEditor("", 40, 10)
	typeText(e, "hello world")
	e.Undo()
	if got := e.Text(); got != "hello" {
		t.Errorf("after one undo: %q, want hello", got)
	}
	e.Undo()
	if got := e.Text(); got != "" {
		t.Errorf("after two undos: %q, want empty", got)
	}
	if e.Undo() {
		t.Error("nothing left to undo")
	}
	e.Redo()
	e.Redo()
	if got := e.Text(); got != "hello world" || e.Cursor() != (Pos{0, 11}) {
		t.Errorf("after redo: %q at %v", got, e.Cursor())
	}
	if e.Redo() {
		t.Error("nothing left to redo")
	}
}

func TestUndoMovesCursorToChange(t *testing.T) {
	e := newEditor("first line\nsecond line", 40, 10)
	e.End(false)
	typeText(e, "!")
	e.Down(false)
	e.Down(false)
	e.Undo()
	if e.Text() != "first line\nsecond line" || e.Cursor() != (Pos{0, 10}) {
		t.Errorf("undo: %q at %v", e.Text(), e.Cursor())
	}
	e.Redo()
	if e.Cursor() != (Pos{0, 11}) {
		t.Errorf("redo cursor = %v", e.Cursor())
	}
}

func TestMovingStartsNewUndoStep(t *testing.T) {
	e := newEditor("", 40, 10)
	typeText(e, "ab")
	e.Left(false)
	e.Right(false)
	typeText(e, "cd")
	e.Undo()
	if got := e.Text(); got != "ab" {
		t.Errorf("Text = %q, want ab", got)
	}
}

func TestUndoEnterBackspaceDelete(t *testing.T) {
	e := newEditor("abc", 40, 10)
	e.End(false)
	e.Insert("\n")
	typeText(e, "x")
	e.Undo()
	e.Undo()
	if got := e.Text(); got != "abc" {
		t.Fatalf("undo Enter: %q", got)
	}

	// Several backspaces are one step.
	e.Backspace()
	e.Backspace()
	if e.Text() != "a" {
		t.Fatalf("backspace: %q", e.Text())
	}
	e.Undo()
	if got := e.Text(); got != "abc" || e.Cursor() != (Pos{0, 3}) {
		t.Errorf("undo backspace: %q at %v", got, e.Cursor())
	}

	e.Home(false)
	e.Delete()
	e.Delete()
	e.Undo()
	if got := e.Text(); got != "abc" || e.Cursor() != (Pos{0, 0}) {
		t.Errorf("undo delete: %q at %v", got, e.Cursor())
	}
}

func TestUndoPasteAndReplacedSelection(t *testing.T) {
	e := newEditor("keep", 40, 10)
	e.End(false)
	e.Insert(" pasted\ntext")
	e.Undo()
	if got := e.Text(); got != "keep" {
		t.Fatalf("undo paste: %q", got)
	}

	e.SelectAll()
	typeText(e, "new")
	if e.Text() != "new" {
		t.Fatalf("replace: %q", e.Text())
	}
	e.Undo() // "ew"
	e.Undo() // replacing the selection with "n"
	if got := e.Text(); got != "keep" {
		t.Errorf("undo replaced selection: %q", got)
	}
	if got := e.SelectedText(); got != "keep" {
		t.Errorf("selection should come back: %q", got)
	}
}

func TestNewEditClearsRedo(t *testing.T) {
	e := newEditor("", 40, 10)
	typeText(e, "a")
	e.Undo()
	typeText(e, "b")
	if e.Redo() {
		t.Error("redo should be gone after a new edit")
	}
	if e.Text() != "b" {
		t.Errorf("Text = %q", e.Text())
	}
}

func TestSetTextClearsHistory(t *testing.T) {
	e := newEditor("", 40, 10)
	typeText(e, "a")
	e.SetText("other note")
	if e.Undo() {
		t.Error("history should be cleared when a note is opened")
	}
}

func TestUndoLimit(t *testing.T) {
	e := newEditor("", 40, 10)
	for i := 0; i < maxUndo+10; i++ {
		e.Insert("\n") // each Enter is its own step
	}
	steps := 0
	for e.Undo() {
		steps++
	}
	if steps != maxUndo {
		t.Errorf("undo steps = %d, want %d", steps, maxUndo)
	}
}
