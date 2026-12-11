package editor

import "testing"

func TestMoveLine(t *testing.T) {
	e := newEditor("a\nb\nc", 40, 10)
	e.Down(false)
	e.Right(false) // on "b", after the b
	if !e.MoveLines(-1) || e.Text() != "b\na\nc" || e.Cursor() != (Pos{0, 1}) {
		t.Fatalf("up: %q at %v", e.Text(), e.Cursor())
	}
	if e.MoveLines(-1) {
		t.Error("the first line can't move up")
	}
	e.MoveLines(1)
	e.MoveLines(1)
	if e.Text() != "a\nc\nb" || e.Cursor() != (Pos{2, 1}) {
		t.Fatalf("down twice: %q at %v", e.Text(), e.Cursor())
	}
	if e.MoveLines(1) {
		t.Error("the last line can't move down")
	}
}

func TestMoveSelectedLines(t *testing.T) {
	e := newEditor("1\nfoo\nbar\n4", 40, 10)
	e.Select(Pos{1, 1}, Pos{2, 2}) // "oo\nba"
	e.MoveLines(1)
	if e.Text() != "1\n4\nfoo\nbar" {
		t.Fatalf("text = %q", e.Text())
	}
	if got := e.SelectedText(); got != "oo\nba" {
		t.Errorf("the selection should move with the text, got %q", got)
	}
	e.MoveLines(-1)
	e.MoveLines(-1)
	if e.Text() != "foo\nbar\n1\n4" || e.SelectedText() != "oo\nba" {
		t.Errorf("text = %q, selected %q", e.Text(), e.SelectedText())
	}
}

func TestMoveSelectionEndingAtLineStart(t *testing.T) {
	e := newEditor("a\nb\nc", 40, 10)
	e.Select(Pos{0, 0}, Pos{1, 0}) // all of "a" and its line break
	e.MoveLines(1)
	if e.Text() != "b\na\nc" {
		t.Errorf("only the line with selected text moves: %q", e.Text())
	}
}

func TestMoveLinesUndo(t *testing.T) {
	e := newEditor("a\nb\nc", 40, 10)
	e.MoveLines(1)
	e.MoveLines(1)
	e.Undo()
	if e.Text() != "b\na\nc" || e.Cursor().Line != 1 {
		t.Errorf("one undo per move: %q at %v", e.Text(), e.Cursor())
	}
	e.Undo()
	if e.Text() != "a\nb\nc" || e.Cursor().Line != 0 {
		t.Errorf("second undo: %q", e.Text())
	}
}

func TestMoveLineLeavesMultiCursor(t *testing.T) {
	e := newEditor("a\nb\nc", 40, 10)
	e.AddCursorBelow()
	e.MoveLines(1)
	if e.MultiCursor() || e.Text() != "a\nc\nb" {
		t.Errorf("text = %q, multi = %v", e.Text(), e.MultiCursor())
	}
}
