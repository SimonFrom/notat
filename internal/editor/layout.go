package editor

import "strconv"

// cell is one drawn character with the raw position it stands for.
type cell struct {
	text  string // what is drawn; "\t" is expanded when wrapping
	style Style
	raw   int // rune index in the raw line, or -1 for none
	w     int // width in terminal columns, set by wrap
}

// rowPos is a wrapped row: a line and a row index within it.
type rowPos struct {
	line, row int
}

const tabWidth = 4

// gutterWidth is the width of the line numbers and the space after them,
// or 0 when they are off.
func (e *Editor) gutterWidth() int {
	if !e.LineNumbers {
		return 0
	}
	return len(strconv.Itoa(len(e.lines))) + 1
}

// textWidth is the width left for text after the line numbers.
func (e *Editor) textWidth() int {
	return max(2, e.width-e.gutterWidth())
}

// Focus shows the cursor, and the raw markdown on the cursor's line.
func (e *Editor) Focus() { e.focused = true; e.scrollToCursor() }

// Blur hides the cursor and shows every line as live preview.
func (e *Editor) Blur() { e.focused, e.typed = false, nil }

// rawLine reports whether line i is shown as raw markdown.
func (e *Editor) rawLine(i int) bool {
	return e.focused && (i == e.cur.Line || e.extraOn(i))
}

// cells returns how line i is drawn: raw or as live preview.
func (e *Editor) cells(i int) []cell {
	kind := e.lineKinds()[i]
	raw := e.rawLine(i)
	var cells []cell
	if raw {
		cells = rawCells(e.lines[i], kind)
	} else {
		cells = previewLine(e.lines[i], kind, e.textWidth())
		if isText(kind) {
			cells = e.markMissing(i, cells)
		}
	}
	if sec := e.sections[i]; sec > 0 {
		// The fences stay faint while they are shown as typed.
		cells = tint(cells, sec, raw && kind == kindSectionFence)
	}
	return cells
}

// rows returns line i wrapped to the editor width.
func (e *Editor) rows(i int) [][]cell {
	return wrap(e.cells(i), e.textWidth())
}

func (e *Editor) rawRows(i int) [][]cell {
	return wrap(rawCells(e.lines[i], e.lineKinds()[i]), e.textWidth())
}

// wrap splits cells into rows that fit width, breaking after spaces when
// possible. One column is kept free for the cursor at the end of a row.
// There is always at least one row.
func wrap(cells []cell, width int) [][]cell {
	avail := max(1, width-1)
	var rows [][]cell
	var row []cell
	x, breakAt := 0, -1
	for _, c := range cells {
		w := cellWidth(c, x)
		if x+w > avail && len(row) > 0 {
			if breakAt > 0 && breakAt < len(row) {
				carry := append([]cell{}, row[breakAt:]...)
				rows = append(rows, row[:breakAt])
				row, x = carry, 0
				for i := range row {
					row[i].w = cellWidth(row[i], x)
					x += row[i].w
				}
			} else {
				rows = append(rows, row)
				row, x = nil, 0
			}
			breakAt = -1
			w = cellWidth(c, x)
		}
		c.w = w
		row = append(row, c)
		x += w
		if c.text == " " || c.text == "\t" {
			breakAt = len(row)
		}
	}
	return append(rows, row)
}

func cellWidth(c cell, x int) int {
	if c.text == "\t" {
		return tabWidth - x%tabWidth
	}
	return strWidth(c.text)
}

// cursorRow returns the cursor's wrapped row and column on its raw line.
func (e *Editor) cursorRow() (row, x int) {
	rows := e.rawRows(e.cur.Line)
	for r, cells := range rows {
		x = 0
		for _, c := range cells {
			if c.raw == e.cur.Col {
				return r, x
			}
			x += c.w
		}
	}
	return len(rows) - 1, x
}

func (e *Editor) cursorX() int {
	_, x := e.cursorRow()
	return x
}

// colAt returns the raw column at screen column x in a row.
func colAt(row []cell, x int, lastRow bool, lineLen int) int {
	acc := 0
	for _, c := range row {
		if x < acc+c.w {
			return c.raw
		}
		acc += c.w
	}
	if lastRow || len(row) == 0 {
		return lineLen
	}
	return row[len(row)-1].raw
}

// Up moves the cursor one wrapped row up.
func (e *Editor) Up(sel bool) {
	e.startMove(sel)
	row, _ := e.cursorRow()
	switch {
	case row > 0:
		rows := e.rawRows(e.cur.Line)
		e.cur.Col = colAt(rows[row-1], e.goalX, false, len(e.lines[e.cur.Line]))
	case e.cur.Line > 0:
		e.cur.Line--
		rows := e.rawRows(e.cur.Line)
		e.cur.Col = colAt(rows[len(rows)-1], e.goalX, true, len(e.lines[e.cur.Line]))
	default:
		e.cur.Col = 0
		e.afterMove(false)
		return
	}
	e.afterMove(true)
}

// Down moves the cursor one wrapped row down.
func (e *Editor) Down(sel bool) {
	e.startMove(sel)
	rows := e.rawRows(e.cur.Line)
	row, _ := e.cursorRow()
	switch {
	case row < len(rows)-1:
		e.cur.Col = colAt(rows[row+1], e.goalX, row+1 == len(rows)-1, len(e.lines[e.cur.Line]))
	case e.cur.Line < len(e.lines)-1:
		e.cur.Line++
		rows = e.rawRows(e.cur.Line)
		e.cur.Col = colAt(rows[0], e.goalX, len(rows) == 1, len(e.lines[e.cur.Line]))
	default:
		// On the last row: go to the end and scroll past the text.
		e.cur.Col = len(e.lines[e.cur.Line])
		e.afterMove(false)
		e.scrollPastEnd(1)
		return
	}
	e.afterMove(true)
}

// PageUp moves the cursor up by one screen.
func (e *Editor) PageUp(sel bool) {
	for i := 0; i < e.height-1; i++ {
		e.Up(sel)
	}
}

// PageDown moves the cursor down by one screen.
func (e *Editor) PageDown(sel bool) {
	e.downBy(e.height-1, sel)
}

// downBy moves the cursor n rows down. On the last row, Down scrolls
// past the end instead.
func (e *Editor) downBy(n int, sel bool) {
	for i := 0; i < n; i++ {
		e.Down(sel)
	}
}

// scrollPastEnd scrolls the view up to n rows down, leaving at most
// ScrollPastEnd empty rows below the text and keeping the cursor visible.
func (e *Editor) scrollPastEnd(n int) {
	// Rows from the top of the screen to the end of the text.
	left := len(e.rows(e.top.line)) - e.top.row
	for l := e.top.line + 1; l < len(e.lines); l++ {
		left += len(e.rows(l))
	}
	cr, _ := e.cursorRow()
	for ; n > 0 && left > e.height-e.ScrollPastEnd; n-- {
		if e.top == (rowPos{e.cur.Line, cr}) {
			return
		}
		if e.top.row+1 < len(e.rows(e.top.line)) {
			e.top.row++
		} else {
			e.top = rowPos{e.top.line + 1, 0}
		}
		left--
	}
}

// scrollToCursor scrolls just enough to keep the cursor on screen.
func (e *Editor) scrollToCursor() {
	e.top.line = clamp(e.top.line, 0, len(e.lines)-1)
	e.top.row = clamp(e.top.row, 0, len(e.rows(e.top.line))-1)
	cr, _ := e.cursorRow()
	if e.cur.Line < e.top.line || (e.cur.Line == e.top.line && cr < e.top.row) {
		e.top = rowPos{e.cur.Line, cr}
		return
	}

	// Rows from the top of the screen down to the cursor.
	n := cr - e.top.row
	for l := e.top.line; l < e.cur.Line && n < e.height; l++ {
		n += len(e.rows(l))
	}
	if n < e.height {
		return
	}

	// Put the cursor on the last row of the screen.
	need := e.height - 1 - cr
	if need < 0 {
		e.top = rowPos{e.cur.Line, cr - (e.height - 1)}
		return
	}
	e.top = rowPos{e.cur.Line, 0}
	for l := e.cur.Line - 1; need > 0 && l >= 0; l-- {
		r := len(e.rows(l))
		if r >= need {
			e.top = rowPos{l, r - need}
			return
		}
		need -= r
		e.top = rowPos{l, 0}
	}
}

func clamp(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	return min(max(v, lo), hi)
}
