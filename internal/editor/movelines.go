package editor

import "strings"

// MoveLines moves the cursor's line, or every line the selection touches,
// one line up (dir -1) or down (dir 1). The cursor and selection move
// with the text. It reports whether there was room to move.
func (e *Editor) MoveLines(dir int) bool {
	e.extra = nil
	first, last := e.cur.Line, e.cur.Line
	if start, end, ok := e.selection(); ok {
		first, last = start.Line, end.Line
		if end.Col == 0 && end.Line > start.Line {
			last-- // a selection ending at a line start doesn't take that line
		}
	}
	if (dir < 0 && first == 0) || (dir > 0 && last == len(e.lines)-1) {
		return false
	}

	// The block and the line it jumps over swap places.
	from, to := first, last+1 // moving down: the line below goes up
	if dir < 0 {
		from, to = first-1, last
	}
	start, end := Pos{from, 0}, Pos{to, len(e.lines[to])}
	old := e.textRange(start, end)
	parts := strings.Split(old, "\n")
	var moved []string
	if dir < 0 {
		moved = append(parts[1:], parts[0])
	} else {
		moved = append([]string{parts[len(parts)-1]}, parts[:len(parts)-1]...)
	}

	ed := edit{start: start, old: old, new: strings.Join(moved, "\n"), before: e.cur, kind: editOther}
	if e.anchor != nil {
		a := *e.anchor
		ed.anchor = &a
		e.anchor.Line += dir
	}
	e.replace(start, end, ed.new)
	e.cur.Line += dir
	ed.after = e.cur
	e.hist.sealed = false
	e.hist.record(ed)
	e.hist.sealed = true // the next edit is a new undo step
	e.afterMove(true)
	return true
}
