package editor

import "unicode"

// jumpLines is how far Ctrl+Up/Down moves.
const jumpLines = 10

// charClass groups characters into words: letters and digits, spaces,
// and other symbols.
func charClass(r rune) int {
	switch {
	case unicode.IsSpace(r):
		return 0
	case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
		return 1
	}
	return 2
}

// wordStart is where the word before p starts, skipping spaces. At the
// start of a line it is the end of the line above.
func (e *Editor) wordStart(p Pos) Pos {
	if p.Col == 0 {
		if p.Line == 0 {
			return p
		}
		return Pos{p.Line - 1, len(e.lines[p.Line-1])}
	}
	line := e.lines[p.Line]
	i := p.Col
	for i > 0 && charClass(line[i-1]) == 0 {
		i--
	}
	if i > 0 {
		c := charClass(line[i-1])
		for i > 0 && charClass(line[i-1]) == c {
			i--
		}
	}
	return Pos{p.Line, i}
}

// wordEnd is where the word after p ends, skipping spaces. At the end of a
// line it is the start of the line below.
func (e *Editor) wordEnd(p Pos) Pos {
	line := e.lines[p.Line]
	if p.Col == len(line) {
		if p.Line == len(e.lines)-1 {
			return p
		}
		return Pos{p.Line + 1, 0}
	}
	i := p.Col
	for i < len(line) && charClass(line[i]) == 0 {
		i++
	}
	if i < len(line) {
		c := charClass(line[i])
		for i < len(line) && charClass(line[i]) == c {
			i++
		}
	}
	return Pos{p.Line, i}
}

// WordLeft moves the cursor to the start of the previous word.
func (e *Editor) WordLeft(sel bool) {
	if e.MultiCursor() && !sel {
		e.multiMove(func(line []rune, col int, _ Pos) int { return wordStartIn(line, col) })
		return
	}
	e.startMove(sel)
	e.cur = e.wordStart(e.cur)
	e.afterMove(false)
}

// WordRight moves the cursor to the end of the next word.
func (e *Editor) WordRight(sel bool) {
	if e.MultiCursor() && !sel {
		e.multiMove(func(line []rune, col int, _ Pos) int { return wordEndIn(line, col) })
		return
	}
	e.startMove(sel)
	e.cur = e.wordEnd(e.cur)
	e.afterMove(false)
}

// DeleteWord deletes the selection, or the word before the cursor. It is
// one undo step.
func (e *Editor) DeleteWord() {
	if e.MultiCursor() {
		e.multiDeleteWord()
		return
	}
	if start, end, ok := e.selection(); ok {
		e.change(start, end, "", editOther)
		return
	}
	if start := e.wordStart(e.cur); start != e.cur {
		e.change(start, e.cur, "", editOther)
	}
}

// JumpUp moves the cursor 10 rows up.
func (e *Editor) JumpUp(sel bool) {
	for i := 0; i < jumpLines; i++ {
		e.Up(sel)
	}
}

// JumpDown moves the cursor 10 rows down.
func (e *Editor) JumpDown(sel bool) {
	e.downBy(jumpLines, sel)
}

// DocStart moves the cursor to the start of the text.
func (e *Editor) DocStart(sel bool) {
	e.startMove(sel)
	e.cur = Pos{}
	e.afterMove(false)
}

// DocEnd moves the cursor to the end of the text.
func (e *Editor) DocEnd(sel bool) {
	e.startMove(sel)
	last := len(e.lines) - 1
	e.cur = Pos{last, len(e.lines[last])}
	e.afterMove(false)
}
