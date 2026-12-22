// Package editor is notat's text editor: a buffer of lines with a cursor and
// selection, word wrapping, scrolling and Obsidian-style live preview.
// It knows nothing about keys; the ui package maps keys to its methods.
package editor

import (
	"strings"

	"github.com/SimonFrom/notat/internal/links"
)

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
	edits         int        // counts every change to the text
	hist          history
	extra         []Pos       // more cursors, each on its own line (multicursor.go)
	multiCol      int         // column the first cursor was at when more were added
	sections      []section   // colour of each line in a coloured section, found with kinds
	blocks        []codeBlock // fenced code blocks, found with kinds (code.go)
	codeWin       *codeWindow // syntax colours of the code lines drawn last
	typed         *Pos        // where the last edit ended, while the cursor is still in that word

	// Placeholder is shown, faint, when the text is empty.
	Placeholder string
	// LineNumbers shows a line number in front of every line.
	LineNumbers bool
	// LinkExists reports whether a link points to a note. Links for which
	// it returns false are greyed out. Nil means every link is fine.
	LinkExists func(links.Link) bool
	// Misspelled returns the misspelled words in a line, as the start and
	// end of each. Nil turns spell checking off.
	Misspelled func(line []rune) [][2]int
	// ScrollPastEnd is how many empty rows Page Down and Ctrl+Down can
	// scroll past the last line.
	ScrollPastEnd int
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
	e.extra = nil
	e.typed = nil
	e.kinds = nil
	e.hist = history{}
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

// Edits counts the changes made to the text, so callers can tell an edit
// from a cursor move.
func (e *Editor) Edits() int { return e.edits }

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
	return e.textRange(start, end)
}

// SelectAll selects all text.
func (e *Editor) SelectAll() {
	e.hist.sealed = true
	e.extra = nil
	e.anchor = &Pos{}
	last := len(e.lines) - 1
	e.cur = Pos{last, len(e.lines[last])}
	e.afterMove(true)
}

// textRange returns the text between start and end.
func (e *Editor) textRange(start, end Pos) string {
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

// replace swaps the text between start and end for s and returns the
// position just after the new text. All edits go through here.
func (e *Editor) replace(start, end Pos, s string) Pos {
	e.edits++
	parts := strings.Split(s, "\n")
	newLines := make([][]rune, len(parts))
	for i, p := range parts {
		newLines[i] = []rune(p)
	}
	last := len(newLines) - 1
	after := Pos{start.Line + last, len(newLines[last])}
	if last == 0 {
		after.Col += start.Col
	}
	head := append([]rune{}, e.lines[start.Line][:start.Col]...)
	tail := append([]rune{}, e.lines[end.Line][end.Col:]...)
	newLines[0] = append(head, newLines[0]...)
	newLines[last] = append(newLines[last], tail...)

	rest := append([][]rune{}, e.lines[end.Line+1:]...)
	e.lines = append(append(e.lines[:start.Line], newLines...), rest...)
	e.kinds = nil
	e.typed = &after
	return after
}

// change replaces the text between start and end with s, records it for
// undo and puts the cursor after the new text.
func (e *Editor) change(start, end Pos, s string, kind editKind) {
	e.extra = nil
	ed := edit{start: start, old: e.textRange(start, end), new: s, before: e.cur, kind: kind}
	if e.anchor != nil {
		a := *e.anchor
		ed.anchor = &a
	}
	e.anchor = nil
	e.cur = e.replace(start, end, s)
	ed.after = e.cur
	e.hist.record(ed)
	e.afterMove(false)
}

// Insert types s at the cursor, replacing any selection. s may hold
// several lines.
func (e *Editor) Insert(s string) {
	if e.MultiCursor() && multiText(s) {
		e.multiInsert(s)
		return
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	if start, end, ok := e.selection(); ok {
		e.change(start, end, s, editOther)
		return
	}
	kind := editOther
	if len([]rune(s)) == 1 && s != "\n" {
		kind = editType
	}
	e.change(e.cur, e.cur, s, kind)
}

// Backspace deletes the selection, or the character before the cursor.
func (e *Editor) Backspace() {
	if e.MultiCursor() {
		e.multiBackspace()
		return
	}
	if start, end, ok := e.selection(); ok {
		e.change(start, end, "", editOther)
		return
	}
	prev := e.cur
	switch {
	case e.cur.Col > 0:
		prev.Col--
	case e.cur.Line > 0:
		prev = Pos{e.cur.Line - 1, len(e.lines[e.cur.Line-1])}
	default:
		return
	}
	e.change(prev, e.cur, "", editBackspace)
}

// Delete deletes the selection, or the character after the cursor.
func (e *Editor) Delete() {
	if e.MultiCursor() {
		e.multiDelete()
		return
	}
	if start, end, ok := e.selection(); ok {
		e.change(start, end, "", editOther)
		return
	}
	next := e.cur
	switch {
	case e.cur.Col < len(e.lines[e.cur.Line]):
		next.Col++
	case e.cur.Line < len(e.lines)-1:
		next = Pos{e.cur.Line + 1, 0}
	default:
		return
	}
	e.change(e.cur, next, "", editDelete)
}

// startMove begins a cursor move. With select it starts or extends the
// selection; without it the selection is dropped.
func (e *Editor) startMove(sel bool) {
	e.hist.sealed = true // moving ends the current undo step
	e.extra = nil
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
	e.typing() // forgets the word when the cursor leaves it
	if !keepGoal {
		e.goalX = e.cursorX()
	}
	e.scrollToCursor()
}

// Left moves the cursor one character left, to the previous line at the
// start. Without select, it collapses a selection to its start.
func (e *Editor) Left(sel bool) {
	if e.MultiCursor() && !sel {
		e.multiMove(func(_ []rune, col int, _ Pos) int { return max(0, col-1) })
		return
	}
	if start, _, ok := e.selection(); ok && !sel {
		e.hist.sealed = true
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
	if e.MultiCursor() && !sel {
		e.multiMove(func(line []rune, col int, _ Pos) int { return min(len(line), col+1) })
		return
	}
	if _, end, ok := e.selection(); ok && !sel {
		e.hist.sealed = true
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
	if e.MultiCursor() && !sel {
		e.multiMove(func([]rune, int, Pos) int { return 0 })
		return
	}
	e.startMove(sel)
	e.cur.Col = 0
	e.afterMove(false)
}

// End moves the cursor to the end of the line.
func (e *Editor) End(sel bool) {
	if e.MultiCursor() && !sel {
		e.multiMove(func(line []rune, _ int, _ Pos) int { return len(line) })
		return
	}
	e.startMove(sel)
	e.cur.Col = len(e.lines[e.cur.Line])
	e.afterMove(false)
}

// Select selects from start to end and puts the cursor at end. Positions
// outside the text are moved inside it. Used to show a search match.
func (e *Editor) Select(start, end Pos) {
	start, end = e.clampPos(start), e.clampPos(end)
	e.hist.sealed = true
	e.extra = nil
	e.anchor = nil
	if start != end {
		e.anchor = &start
	}
	e.cur = end
	e.afterMove(false)
}

func (e *Editor) clampPos(p Pos) Pos {
	p.Line = clamp(p.Line, 0, len(e.lines)-1)
	p.Col = clamp(p.Col, 0, len(e.lines[p.Line]))
	return p
}
