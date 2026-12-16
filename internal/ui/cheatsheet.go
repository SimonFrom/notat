package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/editor"
	"github.com/SimonFrom/notat/internal/keymap"
)

// mdItem is one entry in the markdown cheatsheet.
type mdItem struct {
	name     string
	syntax   string // what to type; may be several lines
	keywords string // extra words the search finds it by
}

// mdItems are the markdown items live preview supports.
var mdItems = []mdItem{
	{"Heading 1", "# Heading", "title h1 #"},
	{"Heading 2", "## Heading", "title h2 ##"},
	{"Heading 3", "### Heading", "title h3 ###"},
	{"Heading 4–6", "#### Heading", "title h4 h5 h6 ####"},
	{"Bold", "**bold**", "strong **"},
	{"Italic", "*italic* or _italic_", "emphasis cursive * _"},
	{"Bold italic", "***bold italic***", "strong emphasis ***"},
	{"Strikethrough", "~~done~~", "strike cross out ~~"},
	{"Highlight", "==important==", "mark =="},
	{"Inline code", "`code`", "monospace backtick `"},
	{"Code block", "```rust\nlet n = 42; // answer\n```", "fence monospace backtick ``` syntax highlighting colours"},
	{"Code languages", "After ```: cs, csharp, c#,\nrs, rust, ts, typescript, tsx", "syntax highlighting colours c# csharp rust typescript tsx language"},
	{"Coloured section", "```blue Title\nSome **text**\n```", "callout box block colour color background title ``` black grey gray blue red"},
	{"Section colours", "After ```: black, grey,\nblue, red", "coloured section callout box colour color background gray"},
	{"Bullet list", "- item", "unordered list - * +"},
	{"Numbered list", "1. first", "ordered list number 1."},
	{"Task", "- [ ] todo", "checkbox todo [ ]"},
	{"Done task", "- [x] done", "checkbox todo checked [x]"},
	{"Quote", "> quote", "blockquote citation >"},
	{"Horizontal rule", "---", "line divider separator --- *** ___"},
	{"Link", "[text](https://url)", "url web [] ()"},
	{"Wikilink", "[[Note name]]", "internal link note [[ ]] ctrl+g follow"},
	{"Link by path", "[[Folder/Note]]", "wikilink internal link folder same name"},
	{"Link, own text", "[[Note|shown text]]", "wikilink internal link alias label |"},
	{"Link to heading", "[[Note#Heading]]", "wikilink internal link section anchor #"},
	{"Link to note", "[text](Note.md)", "markdown link internal note .md"},
}

// cheatRow is one drawn line of the cheatsheet.
type cheatRow struct {
	name, syntax, looks string
}

func (m *Model) updateCheatsheet(msg tea.KeyPressMsg) tea.Cmd {
	if msg.String() == "esc" || m.keys.Match(keymap.General, msg.String()) == keymap.Cheatsheet {
		m.cheat = nil
		return nil
	}
	m.cheat.update(msg, max(1, m.cheatListHeight()-1))
	m.cheat.offset = clamp(m.cheat.offset, 0, max(0, len(m.cheatRows())-m.cheatListHeight()))
	return nil
}

// cheatRows returns the items that match the search, one row per line of
// their syntax.
func (m Model) cheatRows() []cheatRow {
	q := strings.ToLower(strings.TrimSpace(m.cheat.query))
	var rows []cheatRow
	for _, it := range mdItems {
		text := strings.ToLower(it.name + " " + it.syntax + " " + it.keywords)
		if !strings.Contains(text, q) {
			continue
		}
		syntax := strings.Split(it.syntax, "\n")
		example := strings.ReplaceAll(it.syntax, " or ", "\n")
		looks := strings.Split(editor.Render(example, cheatLooksWidth), "\n")
		for i := range max(len(syntax), len(looks)) {
			var r cheatRow
			if i == 0 {
				r.name = it.name
			}
			if i < len(syntax) {
				r.syntax = syntax[i]
			}
			if i < len(looks) {
				r.looks = looks[i]
			}
			rows = append(rows, r)
		}
	}
	return rows
}

const (
	cheatNameWidth   = 18
	cheatSyntaxWidth = 26
	cheatLooksWidth  = 22
)

func (m Model) cheatWidth() int {
	return max(30, min(cheatNameWidth+cheatSyntaxWidth+cheatLooksWidth, m.width-8))
}

// cheatListHeight is how many rows fit in the modal.
func (m Model) cheatListHeight() int {
	return max(3, m.height-4-8) // title, search, headings, footer, borders
}

func (m Model) cheatsheetView() string {
	w := m.cheatWidth()
	c := m.cheat
	rows := m.cheatRows()
	listHeight := m.cheatListHeight()

	search := styles.faint.Render("type to search")
	if c.query != "" {
		search = c.query + "▏"
	}
	lines := []string{
		styles.title.Render("Markdown cheatsheet"),
		styles.faint.Render("Search ") + search,
		"",
		styles.treeDir.Bold(true).Render(pad("Item", cheatNameWidth) + pad("Type this", cheatSyntaxWidth) + "Looks like"),
	}
	end := min(len(rows), c.offset+listHeight)
	if len(rows) == 0 {
		lines = append(lines, styles.faint.Render("Nothing matches"))
	}
	for _, r := range rows[c.offset:end] {
		lines = append(lines, pad(truncate(r.name, cheatNameWidth-1), cheatNameWidth)+
			styles.title.Render(pad(truncate(r.syntax, cheatSyntaxWidth-1), cheatSyntaxWidth))+r.looks)
	}
	for len(lines) < listHeight+4 {
		lines = append(lines, "")
	}

	scroll := ""
	if len(rows) > listHeight {
		scroll = fmt.Sprintf("%d–%d of %d · ", c.offset+1, end, len(rows))
	}
	lines = append(lines, "",
		styles.faint.Render(truncate(scroll+"Type to search · ↑↓ PgUp PgDn scroll · Esc close", w)))
	fit := lipgloss.NewStyle().MaxWidth(w)
	for i := range lines {
		lines[i] = pad(fit.Render(lines[i]), w)
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.border.GetForeground()).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}
