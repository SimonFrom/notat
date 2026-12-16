package editor

import "testing"

func TestReloadIsOneUndoStep(t *testing.T) {
	e := newEditor("one\ntwo\nthree", 40, 10)
	e.MoveTo(Pos{1, 2}, false)
	e.Insert("X") // earlier history
	e.Reload("one\ntwo changed\nthree\nfour")
	if got := e.Text(); got != "one\ntwo changed\nthree\nfour" {
		t.Fatalf("Text = %q", got)
	}
	if c := e.Cursor(); c != (Pos{1, 3}) {
		t.Errorf("cursor = %v, want it to stay", c)
	}
	e.Undo()
	if got := e.Text(); got != "one\ntwXo\nthree" {
		t.Errorf("undo the reload = %q", got)
	}
	e.Undo()
	if got := e.Text(); got != "one\ntwo\nthree" {
		t.Errorf("earlier history should be kept, got %q", got)
	}
}

func TestReloadKeepsCursorInside(t *testing.T) {
	e := newEditor("a long line\nsecond\nthird", 40, 10)
	e.MoveTo(Pos{2, 4}, false)
	e.Reload("short")
	if c := e.Cursor(); c != (Pos{0, 4}) {
		t.Errorf("cursor = %v, want the closest place", c)
	}
	e.Reload("short") // same text: nothing to undo
	e.Undo()
	if got := e.Text(); got != "a long line\nsecond\nthird" {
		t.Errorf("Text = %q", got)
	}
}
