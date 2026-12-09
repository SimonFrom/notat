package editor

import (
	"strings"
	"testing"
)

func TestWordMoves(t *testing.T) {
	e := newEditor("hello, big world\nnext", 40, 10)
	var stops []int
	for i := 0; i < 5; i++ {
		e.WordRight(false)
		stops = append(stops, e.Cursor().Col)
	}
	// hello | , | big | world | (next line)
	if got := stops[:4]; got[0] != 5 || got[1] != 6 || got[2] != 10 || got[3] != 16 {
		t.Errorf("word right stops = %v", stops)
	}
	if e.Cursor() != (Pos{1, 0}) {
		t.Errorf("past the line end: %v", e.Cursor())
	}
	e.WordLeft(false)
	if e.Cursor() != (Pos{0, 16}) {
		t.Errorf("back to line above: %v", e.Cursor())
	}
	e.WordLeft(false)
	if e.Cursor() != (Pos{0, 11}) {
		t.Errorf("word left: %v", e.Cursor())
	}
	e.WordLeft(true)
	if got := e.SelectedText(); got != "big " {
		t.Errorf("select word left = %q", got)
	}
}

func TestDeleteWord(t *testing.T) {
	e := newEditor("one two  three", 40, 10)
	e.End(false)
	e.DeleteWord()
	if got := e.Text(); got != "one two  " {
		t.Fatalf("Text = %q", got)
	}
	e.DeleteWord() // skips the spaces, then deletes "two"
	if got := e.Text(); got != "one " {
		t.Fatalf("Text = %q", got)
	}
	e.Undo()
	if got := e.Text(); got != "one two  " {
		t.Errorf("undo delete word: %q", got)
	}

	e2 := newEditor("a\nb", 40, 10)
	e2.Down(false)
	e2.Home(false)
	e2.DeleteWord() // at line start: joins with the line above
	if got := e2.Text(); got != "ab" {
		t.Errorf("Text = %q", got)
	}
}

func TestJump(t *testing.T) {
	var lines []string
	for i := 0; i < 30; i++ {
		lines = append(lines, "x")
	}
	e := newEditor(strings.Join(lines, "\n"), 40, 10)
	e.JumpDown(false)
	e.JumpDown(false)
	if e.Cursor().Line != 20 {
		t.Errorf("line = %d, want 20", e.Cursor().Line)
	}
	e.JumpUp(true)
	if e.Cursor().Line != 10 || !e.HasSelection() {
		t.Errorf("line = %d, selected = %v", e.Cursor().Line, e.HasSelection())
	}
}
