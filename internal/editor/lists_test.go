package editor

import "testing"

func TestListContinues(t *testing.T) {
	tests := []struct{ line, want string }{
		{"1. one", "1. one\n2. "},
		{"9) nine", "9) nine\n10) "},
		{"09. nine", "09. nine\n10. "},
		{"  3. indented", "  3. indented\n  4. "},
		{"- item", "- item\n- "},
		{"* item", "* item\n* "},
		{"+ item", "+ item\n+ "},
		{"- [x] done", "- [x] done\n- [ ] "},
		{"> - quoted", "> - quoted\n> - "},
		{"1. ", "1. \n2. "},
		{"plain", "plain\n"},
		{"---", "---\n"},
		{"1.5 not a list", "1.5 not a list\n"},
	}
	for _, tt := range tests {
		e := newEditor(tt.line, 40, 10)
		e.End(false)
		e.Newline()
		if got := e.Text(); got != tt.want {
			t.Errorf("%q: Text = %q, want %q", tt.line, got, tt.want)
		}
	}
}

func TestListContinuesMidLine(t *testing.T) {
	e := newEditor("1. onetwo", 40, 10)
	e.Select(Pos{0, 6}, Pos{0, 6})
	e.Newline()
	if got := e.Text(); got != "1. one\n2. two" {
		t.Errorf("Text = %q", got)
	}
	if e.Cursor() != (Pos{1, 3}) {
		t.Errorf("cursor = %v", e.Cursor())
	}
	// One undo step removes the line break and the marker.
	e.Undo()
	if got := e.Text(); got != "1. onetwo" {
		t.Errorf("after undo: %q", got)
	}
}

func TestListNotContinuedBeforeMarkerOrInCode(t *testing.T) {
	e := newEditor("1. one", 40, 10)
	e.Newline() // cursor at the start of the line
	if got := e.Text(); got != "\n1. one" {
		t.Errorf("Text = %q", got)
	}
	e = newEditor("```\n- code\n```", 40, 10)
	e.Down(false)
	e.End(false)
	e.Newline()
	if got := e.Text(); got != "```\n- code\n\n```" {
		t.Errorf("in code: Text = %q", got)
	}
}
