package editor

import (
	"strings"

	"github.com/SimonFrom/notat/internal/theme"
)

// section is the colour of a ```colour section: an index into
// theme.Sections plus one, or 0 for none.
type section int

// sectionStyles are the text and background of each section colour.
// SetTheme fills them in; index 0 is no section.
var sectionStyles []Style

// sectionOf returns the section an opening fence's info string starts,
// or 0 if it is a code block.
func sectionOf(info string) section {
	f := strings.Fields(info)
	if len(f) == 0 {
		return 0
	}
	name := strings.ToLower(f[0])
	if name == "gray" {
		name = "grey"
	}
	for i, s := range theme.Sections {
		if s == name {
			return section(i + 1)
		}
	}
	return 0
}

// isText reports whether lines of kind are notes text, shown as markdown.
func isText(kind lineKind) bool {
	return kind == kindText || kind == kindSection
}

// sectionTitle shows a section's fence as its title, in bold. The fences
// and the colour name are hidden; a closing fence shows nothing.
func sectionTitle(line []rune) []cell {
	i := 0
	skip := func(f func(rune) bool) {
		for i < len(line) && f(line[i]) {
			i++
		}
	}
	space := func(r rune) bool { return r == ' ' || r == '\t' }
	skip(space)
	skip(func(r rune) bool { return r == '`' || r == '~' })
	skip(space)
	skip(func(r rune) bool { return !space(r) }) // the colour name
	skip(space)
	end := len(line)
	for end > i && space(line[end-1]) {
		end--
	}
	cells := make([]cell, 0, end-i)
	for k := i; k < end; k++ {
		cells = append(cells, cell{text: string(line[k]), style: Style{Bold: true}, raw: k})
	}
	return cells
}

// tint colours the cells of a section line. Inline code and highlights
// keep their own colours; other text takes the section's text colour, so
// it stays readable, and wikilinks are underlined so they still show.
func tint(cells []cell, sec section, faint bool) []cell {
	st := sectionStyles[sec]
	for i := range cells {
		c := &cells[i].style
		if c.BG != "" {
			continue
		}
		if c.FG != "" && (c.FG == wikiStyle.FG || c.FG == missingLinkStyle.FG) {
			c.Underline = true
		}
		c.FG, c.BG = st.FG, st.BG
		c.Faint = c.Faint || faint
	}
	return cells
}
