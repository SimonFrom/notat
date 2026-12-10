package editor

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

func strWidth(s string) int {
	return lipgloss.Width(s)
}

var styleCache = map[Style]lipgloss.Style{}

func (s Style) lipgloss() lipgloss.Style {
	if ls, ok := styleCache[s]; ok {
		return ls
	}
	ls := lipgloss.NewStyle().Bold(s.Bold).Italic(s.Italic).Strikethrough(s.Strike).
		Underline(s.Underline).Faint(s.Faint).Reverse(s.Reverse)
	if s.FG != "" {
		ls = ls.Foreground(lipgloss.Color(s.FG))
	}
	if s.BG != "" {
		ls = ls.Background(lipgloss.Color(s.BG))
	}
	styleCache[s] = ls
	return ls
}

// View draws the visible part of the text. It returns the screen content
// and, when the editor is focused, the cursor's column and row in it.
func (e *Editor) View() (content string, cursorX, cursorY int, showCursor bool) {
	if len(e.lines) == 1 && len(e.lines[0]) == 0 && e.Placeholder != "" {
		out := e.gutter(0, true) + faintStyle.lipgloss().Render(e.Placeholder)
		return out + strings.Repeat("\n", e.height-1), e.gutterWidth(), 0, e.focused
	}

	kinds := e.lineKinds()
	selStart, selEnd, hasSel := e.selection()
	inSel := func(line, col int) bool {
		p := Pos{line, col}
		return hasSel && !p.before(selStart) && p.before(selEnd)
	}
	cr, cx := e.cursorRow()

	out := make([]string, 0, e.height)
	for l, r := e.top.line, e.top.row; l < len(e.lines) && len(out) < e.height; l, r = l+1, 0 {
		rows := e.rows(l)
		var fill *Style
		if kinds[l] == kindCode || kinds[l] == kindFence {
			st := blockStyle(kinds[l])
			fill = &st
		}
		for ; r < len(rows) && len(out) < e.height; r++ {
			// A selected line break shows as one selected space.
			selectedBreak := r == len(rows)-1 && inSel(l, len(e.lines[l]))
			row := drawRow(rows[r], l, inSel, fill, selectedBreak, e.textWidth())
			out = append(out, e.gutter(l, r == 0)+row)
			if e.focused && l == e.cur.Line && r == cr {
				cursorX, cursorY, showCursor = e.gutterWidth()+cx, len(out)-1, true
			}
		}
	}
	for len(out) < e.height {
		out = append(out, "")
	}
	return strings.Join(out, "\n"), cursorX, cursorY, showCursor
}

var (
	lineNumberStyle    = Style{FG: "8"}
	curLineNumberStyle = Style{FG: "12"}
)

// gutter returns the line number shown in front of a row of line l: the
// number on its first row, blank on wrapped rows.
func (e *Editor) gutter(l int, first bool) string {
	w := e.gutterWidth()
	if w == 0 {
		return ""
	}
	if !first {
		return strings.Repeat(" ", w)
	}
	st := lineNumberStyle
	if l == e.cur.Line {
		st = curLineNumberStyle
	}
	return st.lipgloss().Render(fmt.Sprintf("%*d", w-1, l+1)) + " "
}

func drawRow(row []cell, line int, inSel func(int, int) bool, fill *Style, selectedBreak bool, width int) string {
	var b strings.Builder
	var group strings.Builder
	var groupStyle Style
	x := 0
	flush := func() {
		if group.Len() > 0 {
			b.WriteString(groupStyle.lipgloss().Render(group.String()))
			group.Reset()
		}
	}
	add := func(text string, st Style) {
		if st != groupStyle {
			flush()
			groupStyle = st
		}
		group.WriteString(text)
	}
	for _, c := range row {
		st := c.style
		if c.raw >= 0 && inSel(line, c.raw) {
			st.Reverse = true
		}
		text := c.text
		if text == "\t" {
			text = strings.Repeat(" ", c.w)
		}
		add(text, st)
		x += c.w
	}
	if selectedBreak {
		add(" ", Style{Reverse: true})
		x++
	}
	if fill != nil && x < width {
		add(strings.Repeat(" ", width-x), *fill)
	}
	flush()
	return b.String()
}

// Render returns text as live preview, one row per line, width columns
// wide. It's used to show markdown outside the editor.
func Render(text string, width int) string {
	e := New()
	e.SetText(text)
	e.SetSize(width, len(e.lines))
	content, _, _, _ := e.View()
	return content
}
