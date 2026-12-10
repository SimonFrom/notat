package editor

import (
	"strings"

	"github.com/SimonFrom/notat/internal/links"
)

var missingLinkStyle = Style{FG: "8"}

// LinkAtCursor returns the link the cursor is on or just after.
func (e *Editor) LinkAtCursor() (links.Link, bool) {
	if e.lineKinds()[e.cur.Line] != kindText {
		return links.Link{}, false
	}
	return links.At(string(e.lines[e.cur.Line]), e.cur.Col)
}

// FindHeading returns the start of the heading called name, ignoring case
// and the markdown around it, like the #Heading part of a link.
func (e *Editor) FindHeading(name string) (Pos, bool) {
	want := normalizeHeading(name)
	kinds := e.lineKinds()
	for i, line := range e.lines {
		if level := headingLevel(line); level > 0 && kinds[i] == kindText &&
			normalizeHeading(string(line[level+1:])) == want {
			return Pos{Line: i}, true
		}
	}
	return Pos{}, false
}

func normalizeHeading(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.Join(strings.Fields(strings.Trim(s, "#")), " ")
}

// markMissing greys out links on line i that point to no note.
func (e *Editor) markMissing(i int, cells []cell) []cell {
	if e.LinkExists == nil {
		return cells
	}
	var missing []links.Link
	for _, l := range links.Parse(string(e.lines[i])) {
		if l.Target != "" && !e.LinkExists(l) {
			missing = append(missing, l)
		}
	}
	for _, l := range missing {
		for k := range cells {
			if r := cells[k].raw; r >= l.Start && r < l.End {
				cells[k].style.FG = missingLinkStyle.FG
			}
		}
	}
	return cells
}

// LinkQuery returns what is typed after an unclosed [[ before the cursor,
// and where it starts, while a wikilink is being typed.
func (e *Editor) LinkQuery() (query string, start Pos, ok bool) {
	if e.HasSelection() || e.lineKinds()[e.cur.Line] != kindText {
		return "", Pos{}, false
	}
	before := string(e.lines[e.cur.Line][:e.cur.Col])
	open := strings.LastIndex(before, "[[")
	if open < 0 {
		return "", Pos{}, false
	}
	query = before[open+2:]
	if strings.ContainsAny(query, "[]|#") {
		return "", Pos{}, false
	}
	if open > 0 && before[open-1] == '!' {
		return "", Pos{}, false // an embed
	}
	return query, Pos{e.cur.Line, len([]rune(before[:open+2]))}, true
}

// CompleteLink replaces what was typed from start to the cursor with name
// and closes the link with ]], unless ]] already follows.
func (e *Editor) CompleteLink(start Pos, name string) {
	end := e.cur
	line := e.lines[end.Line]
	if !strings.HasPrefix(string(line[end.Col:]), "]]") {
		e.change(start, end, name+"]]", editOther)
		return
	}
	e.change(start, end, name, editOther)
	e.cur.Col += 2
	e.afterMove(false)
}
