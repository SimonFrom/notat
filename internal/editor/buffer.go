// Package editor is notat's text editor: a buffer of lines with a cursor and
// selection, word wrapping, scrolling and Obsidian-style live preview.
// It knows nothing about keys; the ui package maps keys to its methods.
package editor

import "strings"

// Pos is a position in the text: a line and a rune index in that line.
type Pos struct {
	Line, Col int
}

func (p Pos) before(q Pos) bool {
	return p.Line < q.Line || (p.Line == q.Line && p.Col < q.Col)
}

// Editor holds the text and everything needed to edit and show it.
type Editor struct {
	lines  [][]rune
	cur    Pos
	anchor *Pos // other end of the selection; nil when nothing is selected
	goalX  int  // column the cursor aims for when moving up and down

	width, height int
	top           rowPos // first visible row
	focused       bool
	kinds         []lineKind // cached block kind per line; nil after an edit

	// Placeholder is shown, faint, when the text is empty.
	Placeholder string
}

// New returns an empty editor.
func New() *Editor {
	return &Editor{lines: [][]rune{{}}, width: 80, height: 24}
}

// SetText replaces all text and moves the cursor to the start.
func (e *Editor) SetText(s string) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	parts := strings.Split(s, "\n")
	e.lines = make([][]rune, len(parts))
	for i, p := range parts {
		e.lines[i] = []rune(p)
	}
	e.cur, e.anchor, e.goalX, e.top = Pos{}, nil, 0, rowPos{}
	e.kinds = nil
}

// Text returns all text, lines joined with "\n".
func (e *Editor) Text() string {
	var b strings.Builder
	for i, l := range e.lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(string(l))
	}
	return b.String()
}

// Cursor returns the cursor position.
func (e *Editor) Cursor() Pos { return e.cur }

// SetSize sets the size of the editor area in terminal cells.
func (e *Editor) SetSize(width, height int) {
	e.width, e.height = max(2, width), max(1, height)
	e.scrollToCursor()
}

// HasSelection reports whether any text is selected.
func (e *Editor) HasSelection() bool {
	return e.anchor != nil && *e.anchor != e.cur
}

// selection returns the selected range, start before end.
func (e *Editor) selection() (Pos, Pos, bool) {
	if !e.HasSelection() {
		return Pos{}, Pos{}, false
	}
	a, b := *e.anchor, e.cur
	if b.before(a) {
		a, b = b, a
	}
	return a, b, true
}

// SelectedText returns the selected text, or "" if nothing is selected.
func (e *Editor) SelectedText() string {
	start, end, ok := e.selection()
	if !ok {
		return ""
	}
	if start.Line == end.Line {
		return string(e.lines[start.Line][start.Col:end.Col])
	}
	var b strings.Builder
	b.WriteString(string(e.lines[start.Line][start.Col:]))
	for l := start.Line + 1; l < end.Line; l++ {
		b.WriteByte('\n')
		b.WriteString(string(e.lines[l]))
	}
	b.WriteByte('\n')
	b.WriteString(string(e.lines[end.Line][:end.Col]))
	return b.String()
}

// SelectAll selects all text.
func (e *Editor) SelectAll() {
	e.anchor = &Pos{}
	last := len(e.lines) - 1
	e.cur = Pos{last, len(e.lines[last])}
	e.afterMove(true)
}

// deleteSelection removes the selected text. It reports whether there was any.
func (e *Editor) deleteSelection() bool {
	start, end, ok := e.selection()
	e.anchor = nil
	if !ok {
		return false
	}
	head := e.lines[start.Line][:start.Col]
	tail := e.lines[end.Line][end.Col:]
	line := append(append([]rune{}, head...), tail...)
	e.lines = append(e.lines[:start.Line+1], e.lines[end.Line+1:]...)
	e.lines[start.Line] = line
	e.cur = start
	return true
}

// Insert types s at the cursor, replacing any selection. s may hold
// several lines.
func (e *Editor) Insert(s string) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	e.deleteSelection()
	parts := strings.Split(s, "\n")
	line := e.lines[e.cur.Line]
	head := append([]rune{}, line[:e.cur.Col]...)
	tail := append([]rune{}, line[e.cur.Col:]...)

	if len(parts) == 1 {
		e.lines[e.cur.Line] = append(append(head, []rune(parts[0])...), tail...)
		e.cur.Col += len([]rune(parts[0]))
	} else {
		newLines := make([][]rune, len(parts))
		newLines[0] = append(head, []rune(parts[0])...)
		for i := 1; i < len(parts)-1; i++ {
			newLines[i] = []rune(parts[i])
		}
		last := []rune(parts[len(parts)-1])
		newLines[len(parts)-1] = append(last, tail...)

		rest := append([][]rune{}, e.lines[e.cur.Line+1:]...)
		e.lines = append(append(e.lines[:e.cur.Line], newLines...), rest...)
		e.cur = Pos{e.cur.Line + len(parts) - 1, len(last)}
	}
	e.afterMove(false)
}

// Backspace deletes the selection, or the character before the cursor.
func (e *Editor) Backspace() {
	if !e.deleteSelection() {
		switch {
		case e.cur.Col > 0:
			line := e.lines[e.cur.Line]
			e.lines[e.cur.Line] = append(line[:e.cur.Col-1:e.cur.Col-1], line[e.cur.Col:]...)
			e.cur.Col--
		case e.cur.Line > 0:
			prev := e.lines[e.cur.Line-1]
			col := len(prev)
			e.lines[e.cur.Line-1] = append(prev[:col:col], e.lines[e.cur.Line]...)
			e.lines = append(e.lines[:e.cur.Line], e.lines[e.cur.Line+1:]...)
			e.cur = Pos{e.cur.Line - 1, col}
		}
	}
	e.afterMove(false)
}

// Delete deletes the selection, or the character after the cursor.
func (e *Editor) Delete() {
	if !e.deleteSelection() {
		line := e.lines[e.cur.Line]
		switch {
		case e.cur.Col < len(line):
			e.lines[e.cur.Line] = append(line[:e.cur.Col:e.cur.Col], line[e.cur.Col+1:]...)
		case e.cur.Line < len(e.lines)-1:
			e.lines[e.cur.Line] = append(line[:len(line):len(line)], e.lines[e.cur.Line+1]...)
			e.lines = append(e.lines[:e.cur.Line+1], e.lines[e.cur.Line+2:]...)
		}
	}
	e.afterMove(false)
}

// startMove begins a cursor move. With select it starts or extends the
// selection; without it the selection is dropped.
func (e *Editor) startMove(sel bool) {
	if !sel {
		e.anchor = nil
		return
	}
	if e.anchor == nil {
		a := e.cur
		e.anchor = &a
	}
}

// afterMove runs after the cursor changed. Horizontal moves and edits
// update the column the cursor aims for when moving up and down.
func (e *Editor) afterMove(keepGoal bool) {
	e.kinds = nil
	if !keepGoal {
		e.goalX = e.cursorX()
	}
	e.scrollToCursor()
}

// Left moves the cursor one character left, to the previous line at the
// start. Without select, it collapses a selection to its start.
func (e *Editor) Left(sel bool) {
	if start, _, ok := e.selection(); ok && !sel {
		e.anchor, e.cur = nil, start
		e.afterMove(false)
		return
	}
	e.startMove(sel)
	if e.cur.Col > 0 {
		e.cur.Col--
	} else if e.cur.Line > 0 {
		e.cur.Line--
		e.cur.Col = len(e.lines[e.cur.Line])
	}
	e.afterMove(false)
}

// Right moves the cursor one character right, to the next line at the end.
// Without select, it collapses a selection to its end.
func (e *Editor) Right(sel bool) {
	if _, end, ok := e.selection(); ok && !sel {
		e.anchor, e.cur = nil, end
		e.afterMove(false)
		return
	}
	e.startMove(sel)
	if e.cur.Col < len(e.lines[e.cur.Line]) {
		e.cur.Col++
	} else if e.cur.Line < len(e.lines)-1 {
		e.cur = Pos{e.cur.Line + 1, 0}
	}
	e.afterMove(false)
}

// Home moves the cursor to the start of the line.
func (e *Editor) Home(sel bool) {
	e.startMove(sel)
	e.cur.Col = 0
	e.afterMove(false)
}

// End moves the cursor to the end of the line.
func (e *Editor) End(sel bool) {
	e.startMove(sel)
	e.cur.Col = len(e.lines[e.cur.Line])
	e.afterMove(false)
}
