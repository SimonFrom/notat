package editor

import "unicode"

// typing reports whether the cursor is still in the word it last edited.
// Such a word isn't finished, so it isn't marked as misspelled.
func (e *Editor) typing() bool {
	if e.typed == nil {
		return false
	}
	from, to := min(e.typed.Col, e.cur.Col), max(e.typed.Col, e.cur.Col)
	if e.typed.Line != e.cur.Line || to > len(e.lines[e.cur.Line]) {
		e.typed = nil
		return false
	}
	for _, r := range e.lines[e.cur.Line][from:to] {
		if !isWordRune(r) && !unicode.IsMark(r) && r != '\'' && r != '’' && r != '-' && r != '_' {
			e.typed = nil
			return false
		}
	}
	return true
}

// misspelled returns the misspelled words on line i, without the one
// being typed.
func (e *Editor) misspelled(i int) [][2]int {
	if e.Misspelled == nil || !isText(e.lineKinds()[i]) {
		return nil
	}
	words := e.Misspelled(e.lines[i])
	if i != e.cur.Line || !e.typing() {
		return words
	}
	var out [][2]int
	for _, w := range words {
		if e.cur.Col < w[0] || e.cur.Col > w[1] {
			out = append(out, w)
		}
	}
	return out
}

// markMisspelled underlines the misspelled words in rows, which is line i
// as it's drawn.
func (e *Editor) markMisspelled(i int, rows [][]cell) {
	words := e.misspelled(i)
	if len(words) == 0 {
		return
	}
	for _, row := range rows {
		for k := range row {
			for _, w := range words {
				if row[k].raw >= w[0] && row[k].raw < w[1] {
					row[k].style.Misspelled = true
				}
			}
		}
	}
}

// MisspelledAtCursor returns the misspelled word the cursor is on or just
// after, and where it starts. There is none while a word is being typed,
// or with a selection or several cursors.
func (e *Editor) MisspelledAtCursor() (word string, start Pos, ok bool) {
	if !e.focused || e.HasSelection() || e.MultiCursor() {
		return "", Pos{}, false
	}
	for _, w := range e.misspelled(e.cur.Line) {
		if e.cur.Col >= w[0] && e.cur.Col <= w[1] {
			return string(e.lines[e.cur.Line][w[0]:w[1]]), Pos{e.cur.Line, w[0]}, true
		}
	}
	return "", Pos{}, false
}

// ReplaceWord replaces word, which starts at start, with s. It is one
// undo step.
func (e *Editor) ReplaceWord(start Pos, word, s string) {
	e.change(start, Pos{start.Line, start.Col + len([]rune(word))}, s, editOther)
}
