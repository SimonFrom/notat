package editor

import "strings"

// Reload replaces all text with s, from a change made outside notat. It is
// one undo step, earlier history is kept, and the cursor and scroll stay
// where they were, or as close as the new text allows.
func (e *Editor) Reload(s string) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if s == e.Text() {
		return
	}
	cur, top := e.cur, e.top
	last := len(e.lines) - 1
	e.hist.sealed = true
	e.change(Pos{}, Pos{last, len(e.lines[last])}, s, editOther)
	e.hist.sealed = true
	e.cur = e.clampPos(cur)
	e.top.line = clamp(top.line, 0, len(e.lines)-1)
	e.top.row = top.row
	e.afterMove(false)
}
