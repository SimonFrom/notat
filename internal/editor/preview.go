package editor

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/SimonFrom/notat/internal/highlight"
	"github.com/SimonFrom/notat/internal/theme"
)

// Style is how a cell is drawn. It's a plain value so cells with the same
// style can be grouped when drawing.
type Style struct {
	Bold, Italic, Strike, Underline, Faint, Reverse bool
	Misspelled                                      bool   // a wavy underline
	FG, BG                                          string // colour numbers, "" for the default
}

// The editor's colours. SetTheme fills them in; until then they are the
// default theme's.
var (
	headingStyles    [6]Style
	codeBG           string
	markerStyle      Style // bullets, task boxes, list numbers
	quoteStyle       Style // quote bar
	ruleStyle        Style // horizontal rule
	linkStyle        Style
	wikiStyle        Style
	missingLinkStyle Style
	misspelledFG     string // the line under misspelled words, where terminals can colour it
	tagStyle         Style
	highlightBG      string
	highlightFG      string
	boldFG, italicFG string
	selectionBG      string // "" shows the selection reversed
	faintStyle       Style
	doneTaskStyle    Style
	codeFG           [highlight.Operator + 1]string // colour per kind of code
)

func init() {
	t, _ := theme.Load("", theme.Default)
	SetTheme(t)
}

// SetTheme colours every editor with t.
func SetTheme(t theme.Theme) {
	c := t.Color
	for i := range headingStyles {
		headingStyles[i] = Style{Bold: true, FG: c(fmt.Sprintf("heading%d", i+1))}
	}
	codeBG = c("code")
	markerStyle = Style{FG: c("list_marker")}
	quoteStyle = Style{FG: c("quote")}
	ruleStyle = Style{FG: c("separator")}
	linkStyle = Style{FG: c("link"), Underline: true}
	wikiStyle = Style{FG: c("wikilink")}
	missingLinkStyle = Style{FG: c("missing_link")}
	misspelledFG = c("error")
	tagStyle = Style{FG: c("tag")}
	highlightBG, highlightFG = c("highlight"), c("highlight_text")
	boldFG, italicFG = c("bold"), c("italic")
	selectionBG = c("selection")
	faintStyle = Style{Faint: true}
	if f := c("faint"); f != "" {
		faintStyle = Style{FG: f}
	}
	doneTaskStyle = faintStyle
	doneTaskStyle.Strike = true
	for k, role := range map[highlight.Kind]string{
		highlight.Keyword: "code_keyword", highlight.String: "code_string", highlight.Comment: "code_comment",
		highlight.Number: "code_number", highlight.Type: "code_type", highlight.Function: "code_function",
		highlight.Operator: "code_operator",
	} {
		codeFG[k] = c(role)
	}
	sectionStyles = make([]Style, len(theme.Sections)+1)
	for i, s := range theme.Sections {
		sectionStyles[i+1] = Style{FG: c("section_" + s + "_text"), BG: c("section_" + s)}
	}
	lineNumberStyle = Style{FG: c("line_number")}
	curLineNumberStyle = Style{FG: c("cursor_line")}
	clear(styleCache)
}

// selected is st drawn as part of the selection.
func selected(st Style) Style {
	if selectionBG == "" {
		st.Reverse = true
	} else {
		st.BG = selectionBG
	}
	return st
}

// lineKind is what kind of block a line belongs to.
type lineKind int

const (
	kindText         lineKind = iota
	kindFence                 // ``` line that opens or closes a code block
	kindCode                  // line inside a code block
	kindFrontmatter           // YAML properties at the top of the note
	kindSectionFence          // ```colour line that opens or closes a coloured section
	kindSection               // line inside a coloured section
)

// lineKinds works out the block kind of every line, the colour of
// coloured sections, and the syntax colours of code blocks in known
// languages. They are cached until the text changes.
func (e *Editor) lineKinds() []lineKind {
	if e.kinds != nil {
		return e.kinds
	}
	e.codeWin = nil // the text changed
	e.blocks = nil
	kinds := make([]lineKind, len(e.lines))
	e.sections = make([]section, len(e.lines))
	start := 0
	if len(e.lines) > 1 && string(e.lines[0]) == "---" {
		for i := 1; i < len(e.lines); i++ {
			if s := strings.TrimRight(string(e.lines[i]), " "); s == "---" || s == "..." {
				for j := 0; j <= i; j++ {
					kinds[j] = kindFrontmatter
				}
				start = i + 1
				break
			}
		}
	}
	open := -1 // first fence line of the block we're in
	var fence, lang string
	var sec section
	for i := start; i < len(e.lines); i++ {
		trimmed := strings.TrimLeft(string(e.lines[i]), " ")
		inCode := open >= 0
		switch {
		case !inCode && (strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")):
			open, fence, lang = i, trimmed[:3], ""
			info := strings.TrimLeft(trimmed, "`~")
			if f := strings.Fields(info); len(f) > 0 {
				lang = f[0]
			}
			sec = sectionOf(info)
			kinds[i] = kindFence
		case inCode && strings.HasPrefix(trimmed, fence):
			e.blocks = append(e.blocks, codeBlock{lang, open + 1, i - 1})
			open = -1
			kinds[i] = kindFence
		case inCode:
			kinds[i] = kindCode
		default:
			continue
		}
		if sec > 0 {
			e.sections[i] = sec
			if kinds[i] == kindFence {
				kinds[i] = kindSectionFence
			} else {
				kinds[i] = kindSection
			}
		}
	}
	if open >= 0 { // a block that is never closed runs to the end
		e.blocks = append(e.blocks, codeBlock{lang, open + 1, len(e.lines) - 1})
	}
	e.kinds = kinds
	return kinds
}

// blockStyle is the base style of a whole line of a given kind.
func blockStyle(kind lineKind) Style {
	switch kind {
	case kindFence, kindCode:
		return Style{BG: codeBG}
	case kindFrontmatter:
		return faintStyle
	}
	return Style{} // sections are tinted by the editor, which knows their colour
}

// rawCells shows a line as it is typed, one cell per character.
func rawCells(line []rune, kind lineKind) []cell {
	st := blockStyle(kind)
	cells := make([]cell, len(line))
	for i, r := range line {
		cells[i] = cell{text: string(r), style: st, raw: i}
	}
	return cells
}

// previewLine shows a line as live preview: markers hidden, text styled.
func previewLine(line []rune, kind lineKind, width int) []cell {
	switch kind {
	case kindCode, kindFrontmatter:
		return rawCells(line, kind)
	case kindSectionFence:
		return sectionTitle(line)
	case kindFence:
		// Hide the ``` and show the language name, if any.
		lang := strings.TrimLeft(string(line), " `~")
		start := len(line) - len([]rune(lang))
		st := faintStyle
		st.BG = codeBG
		var cells []cell
		for i, r := range []rune(lang) {
			cells = append(cells, cell{text: string(r), style: st, raw: start + i})
		}
		return cells
	}

	if isRule(line) {
		cells := make([]cell, max(1, width-1))
		for i := range cells {
			cells[i] = cell{text: "─", style: ruleStyle, raw: 0}
		}
		return cells
	}

	var cells []cell
	i := 0

	// Headings: hide "# " and style the rest.
	if level := headingLevel(line); level > 0 {
		return inline(line[level+1:], level+1, headingStyles[level-1])
	}

	// Quotes, possibly nested: "> " becomes a bar.
	for {
		j := i
		for j < len(line) && j-i < 3 && line[j] == ' ' {
			j++
		}
		if j >= len(line) || line[j] != '>' {
			break
		}
		cells = append(cells, cell{text: "│", style: quoteStyle, raw: j})
		i = j + 1
		if i < len(line) && line[i] == ' ' {
			cells = append(cells, cell{text: " ", raw: i})
			i++
		} else {
			cells = append(cells, cell{text: " ", raw: j})
		}
	}

	// Indentation is kept.
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		cells = append(cells, cell{text: string(line[i]), raw: i})
		i++
	}

	rest := line[i:]
	base := Style{}
	switch {
	case isTask(rest):
		box, st := "☐", markerStyle
		if rest[3] != ' ' {
			box, base = "☑", doneTaskStyle
		}
		cells = append(cells, cell{text: box, style: st, raw: i}, cell{text: " ", raw: i + 5})
		i += 6
	case isBullet(rest):
		cells = append(cells, cell{text: "•", style: markerStyle, raw: i}, cell{text: " ", raw: i + 1})
		i += 2
	default:
		if n := orderedMarker(rest); n > 0 {
			for k := 0; k < n; k++ {
				cells = append(cells, cell{text: string(line[i+k]), style: markerStyle, raw: i + k})
			}
			i += n
		}
	}
	return append(cells, inline(line[i:], i, base)...)
}

// headingLevel returns 1-6 for "# " to "###### ", or 0.
func headingLevel(line []rune) int {
	n := 0
	for n < len(line) && line[n] == '#' {
		n++
	}
	if n == 0 || n > 6 || n >= len(line) || line[n] != ' ' {
		return 0
	}
	return n
}

// isRule reports whether line is a horizontal rule like --- or * * *.
func isRule(line []rune) bool {
	var mark rune
	count := 0
	for _, r := range line {
		switch {
		case r == ' ':
		case (r == '-' || r == '*' || r == '_') && (mark == 0 || r == mark):
			mark = r
			count++
		default:
			return false
		}
	}
	return count >= 3
}

func isBullet(s []rune) bool {
	return len(s) >= 2 && (s[0] == '-' || s[0] == '*' || s[0] == '+') && s[1] == ' '
}

func isTask(s []rune) bool {
	return len(s) >= 6 && isBullet(s) && s[2] == '[' &&
		(s[3] == ' ' || s[3] == 'x' || s[3] == 'X') && s[4] == ']' && s[5] == ' '
}

// orderedMarker returns the length of "12. " or "3) ", or 0.
func orderedMarker(s []rune) int {
	n := 0
	for n < len(s) && n < 9 && unicode.IsDigit(s[n]) {
		n++
	}
	if n == 0 || n+1 >= len(s) || (s[n] != '.' && s[n] != ')') || s[n+1] != ' ' {
		return 0
	}
	return n + 2
}

// inline styles text within a line: emphasis, code, links and so on.
// off is the raw index of s[0] in the line.
func inline(s []rune, off int, base Style) []cell {
	var cells []cell
	emit := func(rs []rune, at int, st Style) {
		for k, r := range rs {
			cells = append(cells, cell{text: string(r), style: st, raw: at + k})
		}
	}
	i := 0
	for i < len(s) {
		r := s[i]
		switch {
		case r == '\\' && i+1 < len(s) && unicode.IsPunct(s[i+1]) || r == '\\' && i+1 < len(s) && unicode.IsSymbol(s[i+1]):
			emit(s[i+1:i+2], off+i+1, base)
			i += 2
			continue

		case r == '`':
			n := runLen(s, i)
			if j := findRun(s, i+n, '`', n, false); j >= 0 {
				st := base
				st.BG = codeBG
				emit(s[i+n:j], off+i+n, st)
				i = j + n
				continue
			}
			emit(s[i:i+n], off+i, base)
			i += n
			continue

		case r == '[' && i+1 < len(s) && s[i+1] == '[':
			if j := indexOf(s, i+2, "]]"); j > i+2 {
				inner := s[i+2 : j]
				at := off + i + 2
				if p := indexRune(inner, '|'); p >= 0 {
					inner, at = inner[p+1:], at+p+1
				}
				emit(inner, at, merge(base, wikiStyle))
				i = j + 2
				continue
			}

		case r == '[':
			if j := indexRune(s[i+1:], ']'); j >= 0 {
				close := i + 1 + j
				if close+1 < len(s) && s[close+1] == '(' {
					if k := indexRune(s[close+2:], ')'); k >= 0 {
						cells = append(cells, inline(s[i+1:close], off+i+1, merge(base, linkStyle))...)
						i = close + 2 + k + 1
						continue
					}
				}
			}

		case r == '*' || r == '_':
			n := runLen(s, i)
			if n <= 3 && opens(s, i, n) {
				if j := findRun(s, i+n, r, n, true); j >= 0 {
					st := base
					st.Italic = st.Italic || n != 2
					st.Bold = st.Bold || n >= 2
					if st.FG == "" && n >= 2 {
						st.FG = boldFG
					}
					if st.FG == "" && n != 2 {
						st.FG = italicFG
					}
					cells = append(cells, inline(s[i+n:j], off+i+n, st)...)
					i = j + n
					continue
				}
			}
			emit(s[i:i+n], off+i, base)
			i += n
			continue

		case r == '#' && (i == 0 || unicode.IsSpace(s[i-1])) && tagLen(s, i+1) > 0:
			n := 1 + tagLen(s, i+1)
			emit(s[i:i+n], off+i, merge(base, tagStyle))
			i += n
			continue

		case (r == '~' || r == '=') && runLen(s, i) == 2 && opens(s, i, 2):
			if j := findRun(s, i+2, r, 2, true); j >= 0 {
				st := base
				if r == '~' {
					st.Strike = true
				} else {
					st.BG, st.FG = highlightBG, highlightFG
				}
				cells = append(cells, inline(s[i+2:j], off+i+2, st)...)
				i = j + 2
				continue
			}
		}
		emit(s[i:i+1], off+i, base)
		i++
	}
	return cells
}

// tagLen is the length of the tag name starting at s[i], 0 if there is
// none. Like Obsidian, a tag needs one character that isn't a digit.
func tagLen(s []rune, i int) int {
	n, letters := 0, false
	for i+n < len(s) {
		r := s[i+n]
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("_-/", r) {
			break
		}
		letters = letters || !unicode.IsDigit(r)
		n++
	}
	if !letters {
		return 0
	}
	return n
}

// runLen counts how many times s[i] repeats from i.
func runLen(s []rune, i int) int {
	n := 1
	for i+n < len(s) && s[i+n] == s[i] {
		n++
	}
	return n
}

// opens reports whether a marker run of length n at i can open emphasis:
// it must be followed by a non-space, and _ must not be inside a word.
func opens(s []rune, i, n int) bool {
	if i+n >= len(s) || unicode.IsSpace(s[i+n]) {
		return false
	}
	if s[i] == '_' && i > 0 && isWordRune(s[i-1]) {
		return false
	}
	return true
}

// findRun finds the next run of exactly n times ch from i. For emphasis the
// run must follow a non-space, and _ must not be followed by a word.
func findRun(s []rune, i int, ch rune, n int, emphasis bool) int {
	for j := i; j < len(s); j++ {
		if s[j] != ch || (j > 0 && s[j-1] == ch) {
			continue
		}
		if runLen(s, j) != n {
			continue
		}
		if emphasis {
			if j == i || unicode.IsSpace(s[j-1]) {
				continue
			}
			if ch == '_' && j+n < len(s) && isWordRune(s[j+n]) {
				continue
			}
		}
		return j
	}
	return -1
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func indexRune(s []rune, r rune) int {
	for i, c := range s {
		if c == r {
			return i
		}
	}
	return -1
}

func indexOf(s []rune, from int, sub string) int {
	if from > len(s) {
		return -1
	}
	if k := strings.Index(string(s[from:]), sub); k >= 0 {
		return from + len([]rune(string(s[from:])[:k]))
	}
	return -1
}

// merge adds the visible parts of add on top of base.
func merge(base, add Style) Style {
	base.Bold = base.Bold || add.Bold
	base.Italic = base.Italic || add.Italic
	base.Strike = base.Strike || add.Strike
	base.Underline = base.Underline || add.Underline
	base.Faint = base.Faint || add.Faint
	if add.FG != "" {
		base.FG = add.FG
	}
	if add.BG != "" {
		base.BG = add.BG
	}
	return base
}
