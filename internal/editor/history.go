package editor

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// editKind decides which edits can be undone together.
type editKind int

const (
	editOther     editKind = iota // paste, Enter, replacing a selection: always its own step
	editType                      // typing one character
	editBackspace                 // Backspace without a selection
	editDelete                    // Delete without a selection
	editMulti                     // typing or deleting with several cursors
)

// edit is one undoable change: the text at start was old and became new.
type edit struct {
	start         Pos
	old, new      string
	before, after Pos  // cursor before and after the change
	anchor        *Pos // selection anchor before the change, if any
	kind          editKind
}

// maxUndo is how many steps are kept per note.
const maxUndo = 1000

type history struct {
	undo, redo []edit
	sealed     bool // set by undo, redo and cursor moves: the next edit starts a new step
}

// record adds an edit, joining it with the previous one when they belong to
// the same chunk of typing or deleting.
func (h *history) record(ed edit) {
	h.redo = nil
	if n := len(h.undo); n > 0 && !h.sealed && canMerge(h.undo[n-1], ed) {
		prev := &h.undo[n-1]
		switch ed.kind {
		case editType:
			prev.new += ed.new
		case editBackspace:
			prev.start = ed.start
			prev.old = ed.old + prev.old
		case editDelete:
			prev.old += ed.old
		case editMulti:
			prev.new = ed.new
		}
		prev.after = ed.after
		return
	}
	h.sealed = false
	h.undo = append(h.undo, ed)
	if len(h.undo) > maxUndo {
		h.undo = h.undo[len(h.undo)-maxUndo:]
	}
}

// canMerge reports whether ed continues prev: same kind, nothing else
// happened in between, and for typing, no new word was started.
func canMerge(prev, ed edit) bool {
	if ed.kind == editOther || ed.kind != prev.kind || ed.before != prev.after || prev.anchor != nil {
		return false
	}
	if ed.kind == editMulti {
		return ed.start == prev.start && ed.old == prev.new
	}
	if ed.kind == editType {
		last, _ := utf8.DecodeLastRuneInString(prev.new)
		first, _ := utf8.DecodeRuneInString(ed.new)
		return !unicode.IsSpace(first) || unicode.IsSpace(last)
	}
	return true
}

// endOf returns the position just after s when it starts at start.
func endOf(start Pos, s string) Pos {
	lines := strings.Split(s, "\n")
	last := len(lines) - 1
	if last == 0 {
		return Pos{start.Line, start.Col + utf8.RuneCountInString(s)}
	}
	return Pos{start.Line + last, utf8.RuneCountInString(lines[last])}
}

// Undo reverts the last change. It reports whether there was one.
func (e *Editor) Undo() bool {
	h := &e.hist
	n := len(h.undo)
	if n == 0 {
		return false
	}
	ed := h.undo[n-1]
	h.undo = h.undo[:n-1]
	e.extra = nil
	e.replace(ed.start, endOf(ed.start, ed.new), ed.old)
	e.cur, e.anchor = ed.before, nil
	if ed.anchor != nil {
		a := *ed.anchor
		e.anchor = &a
	}
	h.redo = append(h.redo, ed)
	h.sealed = true
	e.afterMove(false)
	return true
}

// Redo applies the last undone change again. It reports whether there was one.
func (e *Editor) Redo() bool {
	h := &e.hist
	n := len(h.redo)
	if n == 0 {
		return false
	}
	ed := h.redo[n-1]
	h.redo = h.redo[:n-1]
	e.extra = nil
	e.replace(ed.start, endOf(ed.start, ed.old), ed.new)
	e.cur, e.anchor = ed.after, nil
	h.undo = append(h.undo, ed)
	h.sealed = true
	e.afterMove(false)
	return true
}
