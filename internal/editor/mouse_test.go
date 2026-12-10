package editor

import (
	"strings"
	"testing"
)

func TestPosAt(t *testing.T) {
	e := newEditor("first line\n**bold** text\nthis line wraps around here", 16, 10)
	e.LineNumbers = true // "1 " gutter
	if p := e.PosAt(2+3, 0); p != (Pos{0, 3}) {
		t.Errorf("on the cursor line: %v", p)
	}
	// Line 1 is shown as preview: "bold text", markers hidden.
	if p := e.PosAt(2+0, 1); p != (Pos{1, 2}) {
		t.Errorf("start of bold: %v, want the b after **", p)
	}
	if p := e.PosAt(2+5, 1); p != (Pos{1, 9}) {
		t.Errorf("after bold: %v", p)
	}
	// Second row of the wrapped line, and past the end.
	if p := e.PosAt(2+0, 3); p.Line != 2 || p.Col == 0 {
		t.Errorf("wrapped row: %v", p)
	}
	if p := e.PosAt(50, 9); p != (Pos{2, 27}) {
		t.Errorf("below the text: %v", p)
	}
	e.MoveTo(Pos{1, 2}, false)
	e.MoveTo(Pos{1, 6}, true)
	if e.SelectedText() != "bold" {
		t.Errorf("drag select: %q", e.SelectedText())
	}
}

func TestScrollBy(t *testing.T) {
	var lines []string
	for i := 0; i < 50; i++ {
		lines = append(lines, "line")
	}
	e := newEditor(strings.Join(lines, "\n"), 20, 10)
	e.ScrollPastEnd = 5
	e.ScrollBy(3)
	if e.top != (rowPos{3, 0}) || e.Cursor().Line != 3 {
		t.Errorf("scroll down: top %v, cursor %v", e.top, e.Cursor())
	}
	e.ScrollBy(-10)
	if e.top != (rowPos{0, 0}) || e.Cursor().Line != 3 {
		t.Errorf("scroll up: top %v, cursor %v (should stay, it's visible)", e.top, e.Cursor())
	}
	e.ScrollBy(100)
	if e.top != (rowPos{45, 0}) {
		t.Errorf("scroll past end: top %v, want 5 empty rows", e.top)
	}
	if _, _, y, ok := e.View(); !ok || y < 0 || y > 9 {
		t.Errorf("cursor off screen: %d %v", y, ok)
	}
	e.ScrollBy(-100)
	if e.top != (rowPos{0, 0}) || e.Cursor().Line != 9 {
		t.Errorf("back up: top %v, cursor %v", e.top, e.Cursor())
	}
}
