package editor

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestLineNumbers(t *testing.T) {
	var lines []string
	for i := 0; i < 12; i++ {
		lines = append(lines, "line")
	}
	e := newEditor(strings.Join(lines, "\n")+"\nthis line is long enough to wrap", 20, 20)
	e.LineNumbers = true
	e.Down(false)
	content, x, y, _ := e.View()
	rows := strings.Split(content, "\n")
	plain := func(i int) string { return strings.TrimRight(stripANSI(rows[i]), " ") }
	if plain(0) != " 1 line" || plain(11) != "12 line" {
		t.Errorf("rows = %q, %q", plain(0), plain(11))
	}
	if !strings.HasPrefix(stripANSI(rows[13]), "   ") {
		t.Errorf("wrapped row should have no number: %q", plain(13))
	}
	if x != 3 || y != 1 {
		t.Errorf("cursor at %d,%d, want 3,1", x, y)
	}
	// Text wraps to the width left after the numbers.
	for i, r := range rows {
		if w := lipgloss.Width(r); w > 20 {
			t.Errorf("row %d is %d wide", i, w)
		}
	}
}

func TestScrollPastEnd(t *testing.T) {
	var lines []string
	for i := 0; i < 30; i++ {
		lines = append(lines, "line")
	}
	e := newEditor(strings.Join(lines, "\n"), 20, 10)
	e.ScrollPastEnd = 5
	for i := 0; i < 5; i++ {
		e.PageDown(false)
	}
	if e.Cursor().Line != 29 {
		t.Fatalf("cursor on line %d, want 29", e.Cursor().Line)
	}
	// 5 empty rows below the last line, cursor still on screen.
	if e.top != (rowPos{25, 0}) {
		t.Errorf("top = %v, want line 25", e.top)
	}
	if _, _, y, ok := e.View(); !ok || y != 4 {
		t.Errorf("cursor row = %d (%v), want 4", y, ok)
	}
	// Moving up keeps the view while the cursor is visible.
	e.Up(false)
	if e.top != (rowPos{25, 0}) {
		t.Errorf("after up: top = %v", e.top)
	}

	// Ctrl+Down scrolls too, and never hides the cursor.
	e = newEditor(strings.Join(lines, "\n"), 20, 10)
	e.ScrollPastEnd = 25
	for i := 0; i < 6; i++ {
		e.JumpDown(false)
	}
	if e.top != (rowPos{29, 0}) {
		t.Errorf("jump: top = %v, want the cursor's line", e.top)
	}

	// A single Down on the last line scrolls one row.
	e = newEditor("a\nb", 20, 2)
	e.ScrollPastEnd = 5
	e.Down(false)
	e.Down(false)
	if e.top != (rowPos{1, 0}) || e.Cursor() != (Pos{1, 1}) {
		t.Errorf("down: top = %v, cursor = %v", e.top, e.Cursor())
	}

	// Off: the last line stays at the bottom.
	e = newEditor(strings.Join(lines, "\n"), 20, 10)
	for i := 0; i < 5; i++ {
		e.PageDown(false)
	}
	if e.top != (rowPos{20, 0}) {
		t.Errorf("no scroll past end: top = %v", e.top)
	}
}

// stripANSI removes terminal escape codes.
func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
