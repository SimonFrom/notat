package editor

import (
	"slices"
	"strings"
)

// Multi-line cursor: besides e.cur there can be extra cursors, each on its
// own line. They all type, delete and move together. e.cur is the newest
// cursor, so the view follows it.

// MultiCursor reports whether there is more than one cursor.
func (e *Editor) MultiCursor() bool { return len(e.extra) > 0 }

// Cursors returns how many cursors there are.
func (e *Editor) Cursors() int { return len(e.extra) + 1 }

// SingleCursor removes the extra cursors and keeps the newest.
func (e *Editor) SingleCursor() { e.extra = nil }

// AddCursorBelow adds a cursor on the line below the lowest cursor, at
// the column the first cursor started at (the end of a shorter line).
// It reports whether there was a line below.
func (e *Editor) AddCursorBelow() bool {
	all := e.cursors()
	return e.addCursor(all[len(all)-1].Line + 1)
}

// AddCursorAbove adds a cursor on the line above the highest cursor.
func (e *Editor) AddCursorAbove() bool {
	return e.addCursor(e.cursors()[0].Line - 1)
}

func (e *Editor) addCursor(line int) bool {
	if line < 0 || line >= len(e.lines) {
		return false
	}
	if !e.MultiCursor() {
		e.anchor = nil
		e.multiCol = e.cur.Col
	}
	e.hist.sealed = true
	e.extra = append(e.extra, e.cur)
	e.cur = Pos{line, min(e.multiCol, len(e.lines[line]))}
	e.afterMove(false)
	return true
}

// cursors returns every cursor, top to bottom.
func (e *Editor) cursors() []Pos {
	all := append([]Pos{e.cur}, e.extra...)
	slices.SortFunc(all, func(a, b Pos) int { return a.Line - b.Line })
	return all
}

// extraAt reports whether an extra cursor is at line and col.
func (e *Editor) extraAt(line, col int) bool {
	return slices.Contains(e.extra, Pos{line, col})
}

func (e *Editor) extraOn(line int) bool {
	for _, p := range e.extra {
		if p.Line == line {
			return true
		}
	}
	return false
}

// multiMove moves every cursor within its own line.
func (e *Editor) multiMove(to func(line []rune, col int, p Pos) int) {
	e.hist.sealed = true
	e.cur.Col = to(e.lines[e.cur.Line], e.cur.Col, e.cur)
	for i, p := range e.extra {
		e.extra[i].Col = to(e.lines[p.Line], p.Col, p)
	}
	e.afterMove(false)
}

// multiEdit changes the line of every cursor. The whole change is one undo
// step, joined with the edits before it until a cursor moves.
func (e *Editor) multiEdit(apply func(line []rune, col int) ([]rune, int)) {
	all := e.cursors()
	start := Pos{all[0].Line, 0}
	last := all[len(all)-1].Line
	old := e.textRange(start, Pos{last, len(e.lines[last])})
	before := e.cur

	for _, p := range all {
		line, col := apply(e.lines[p.Line], p.Col)
		e.lines[p.Line] = line
		if p.Line == e.cur.Line {
			e.cur.Col = col
		}
		for i := range e.extra {
			if e.extra[i].Line == p.Line {
				e.extra[i].Col = col
			}
		}
	}
	e.kinds = nil
	if text := e.textRange(start, Pos{last, len(e.lines[last])}); text != old {
		e.hist.record(edit{start: start, old: old, new: text, before: before, after: e.cur, kind: editMulti})
	}
	e.afterMove(false)
}

func (e *Editor) multiInsert(s string) {
	r := []rune(s)
	e.multiEdit(func(line []rune, col int) ([]rune, int) {
		return slices.Concat(line[:col], r, line[col:]), col + len(r)
	})
}

func (e *Editor) multiBackspace() {
	e.multiEdit(func(line []rune, col int) ([]rune, int) {
		if col == 0 {
			return line, 0
		}
		return slices.Concat(line[:col-1], line[col:]), col - 1
	})
}

func (e *Editor) multiDelete() {
	e.multiEdit(func(line []rune, col int) ([]rune, int) {
		if col == len(line) {
			return line, col
		}
		return slices.Concat(line[:col], line[col+1:]), col
	})
}

func (e *Editor) multiDeleteWord() {
	e.multiEdit(func(line []rune, col int) ([]rune, int) {
		start := wordStartIn(line, col)
		return slices.Concat(line[:start], line[col:]), start
	})
}

// wordStartIn is wordStart without leaving the line.
func wordStartIn(line []rune, col int) int {
	e := Editor{lines: [][]rune{line}}
	return e.wordStart(Pos{0, col}).Col
}

// wordEndIn is wordEnd without leaving the line.
func wordEndIn(line []rune, col int) int {
	e := Editor{lines: [][]rune{line}}
	return e.wordEnd(Pos{0, col}).Col
}

// multiText reports whether s can be typed at every cursor: it must be
// on one line.
func multiText(s string) bool {
	return !strings.ContainsAny(s, "\r\n")
}
