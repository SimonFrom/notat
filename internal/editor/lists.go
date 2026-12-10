package editor

import (
	"strconv"
	"strings"
)

// Newline breaks the line at the cursor. On a list item the new line
// starts with the next marker: "2. " after "1. ", "- " after "- " and
// "- [ ] " after a task.
func (e *Editor) Newline() {
	if e.HasSelection() {
		e.Insert("\n")
		return
	}
	marker, n := e.nextListMarker(e.cur.Line)
	if n == 0 || e.cur.Col < n {
		e.Insert("\n")
		return
	}
	e.change(e.cur, e.cur, "\n"+marker, editOther)
}

// nextListMarker returns the marker a new item after line i starts with,
// and the length of line i's own marker. n is 0 if line i is no list item.
func (e *Editor) nextListMarker(i int) (marker string, n int) {
	if e.lineKinds()[i] != kindText {
		return "", 0
	}
	line := e.lines[i]

	// Quotes and indentation are kept.
	n = 0
	for n < len(line) && (line[n] == ' ' || line[n] == '\t' || line[n] == '>') {
		n++
	}
	prefix := string(line[:n])
	rest := line[n:]
	switch {
	case isRule(rest):
		return "", 0
	case isTask(rest):
		return prefix + string(rest[:2]) + "[ ] ", n + 6
	case isBullet(rest):
		return prefix + string(rest[:2]), n + 2
	}
	m := orderedMarker(rest)
	if m == 0 {
		return "", 0
	}
	num, err := strconv.Atoi(string(rest[:m-2]))
	if err != nil {
		return "", 0
	}
	width := len(strconv.Itoa(num + 1))
	pad := strings.Repeat("0", max(0, m-2-width)) // keep "01." as "02."
	return prefix + pad + strconv.Itoa(num+1) + string(rest[m-2:m]), n + m
}
