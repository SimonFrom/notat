package editor

// PosAt returns the text position drawn at column x, row y of the editor's
// view, counting the line numbers. Points past the text go to the nearest
// position.
func (e *Editor) PosAt(x, y int) Pos {
	x = max(0, x-e.gutterWidth())
	l, r := e.top.line, e.top.row
	for range max(0, y) {
		if r+1 < len(e.rows(l)) {
			r++
		} else if l+1 < len(e.lines) {
			l, r = l+1, 0
		} else {
			return Pos{l, len(e.lines[l])} // below the text
		}
	}
	rows := e.rows(l)
	r = min(r, len(rows)-1)
	return Pos{l, colAt(rows[r], x, r == len(rows)-1, len(e.lines[l]))}
}

// MoveTo puts the cursor at p. With sel, it selects from where the
// selection started (or from the cursor) to p.
func (e *Editor) MoveTo(p Pos, sel bool) {
	e.startMove(sel)
	e.cur = e.clampPos(p)
	e.afterMove(false)
}

// ScrollBy scrolls the view n rows down (up if n < 0) without moving it
// past the start or more than ScrollPastEnd rows past the end. The cursor
// moves along if it would leave the view.
func (e *Editor) ScrollBy(n int) {
	left := e.rowsFromTop()
	for ; n > 0 && left > max(1, e.height-e.ScrollPastEnd); n-- {
		if e.top.row+1 < len(e.rows(e.top.line)) {
			e.top.row++
		} else {
			e.top = rowPos{e.top.line + 1, 0}
		}
		left--
	}
	for ; n < 0 && (e.top.line > 0 || e.top.row > 0); n++ {
		if e.top.row > 0 {
			e.top.row--
		} else {
			e.top.line--
			e.top.row = len(e.rows(e.top.line)) - 1
		}
	}

	// Keep the cursor on screen, at the same column if it can.
	cr, _ := e.cursorRow()
	switch {
	case e.cur.Line < e.top.line || (e.cur.Line == e.top.line && cr < e.top.row):
		e.cur = e.PosAt(e.goalX+e.gutterWidth(), 0)
	case e.rowsBetween(e.top, rowPos{e.cur.Line, cr}) >= e.height:
		e.cur = e.PosAt(e.goalX+e.gutterWidth(), e.height-1)
	}
}

// rowsFromTop counts the rows from the top of the view to the end of the text.
func (e *Editor) rowsFromTop() int {
	n := len(e.rows(e.top.line)) - e.top.row
	for l := e.top.line + 1; l < len(e.lines); l++ {
		n += len(e.rows(l))
	}
	return n
}

// rowsBetween counts the rows from a to b, a before b.
func (e *Editor) rowsBetween(a, b rowPos) int {
	if a.line == b.line {
		return b.row - a.row
	}
	n := len(e.rows(a.line)) - a.row
	for l := a.line + 1; l < b.line && n < e.height+1; l++ {
		n += len(e.rows(l))
	}
	return n + b.row
}
