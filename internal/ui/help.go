package ui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/keymap"
)

// help is the keybind help modal. The markdown cheatsheet uses it too.
type help struct {
	query  string
	offset int // first visible row
}

// helpRow is a line in the help list: a group heading or a keybind.
type helpRow struct {
	heading string
	binding keymap.Binding
}

func (m *Model) updateHelp(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if key == "esc" || m.keys.Match(keymap.General, key) == keymap.Help {
		m.help = nil
		return nil
	}
	m.help.update(msg, max(1, m.helpListHeight()-1))
	m.help.offset = clamp(m.help.offset, 0, max(0, len(m.helpRows())-m.helpListHeight()))
	return nil
}

// update handles searching and scrolling in a searchable list modal. The
// caller clamps offset to the list.
func (h *help) update(msg tea.KeyPressMsg, page int) {
	switch key := msg.String(); {
	case key == "backspace":
		if r := []rune(h.query); len(r) > 0 {
			h.query = string(r[:len(r)-1])
			h.offset = 0
		}
	case key == "up":
		h.offset--
	case key == "down":
		h.offset++
	case key == "pgup":
		h.offset -= page
	case key == "pgdown":
		h.offset += page
	case msg.Text != "" && !msg.Mod.Contains(tea.ModCtrl) && !msg.Mod.Contains(tea.ModAlt):
		h.query += msg.Text
		h.offset = 0
	}
}

// helpRows returns the keybinds that match the search, grouped. The
// search looks at the group name, description, config name and keys.
func (m Model) helpRows() []helpRow {
	q := strings.ToLower(strings.TrimSpace(m.help.query))
	var rows []helpRow
	for _, ctx := range []keymap.Context{keymap.General, keymap.Tree, keymap.Editor, keymap.Switcher, keymap.Finder} {
		var group []helpRow
		for _, b := range m.keys.Bindings() {
			if b.Context == ctx && matchesHelp(b, q) {
				group = append(group, helpRow{binding: b})
			}
		}
		group = mergeTabRows(group)
		if len(group) > 0 {
			rows = append(rows, helpRow{heading: keymap.ContextNames[ctx]})
			rows = append(rows, group...)
		}
	}
	return rows
}

func matchesHelp(b keymap.Binding, q string) bool {
	if q == "" {
		return true
	}
	text := strings.ToLower(strings.Join([]string{
		keymap.ContextNames[b.Context], b.Description, string(b.Action),
		keymap.Display(b.Keys), strings.Join(b.Keys, " "),
	}, " "))
	return strings.Contains(text, q)
}

func (m Model) helpWidth() int {
	return max(30, min(84, m.width-8))
}

// helpListHeight is how many rows of keybinds fit in the modal.
func (m Model) helpListHeight() int {
	extra := 9 + len(m.keyErrors) // title, search, footer, borders
	if len(m.keyErrors) > 0 {
		extra++
	}
	return max(3, m.height-4-extra)
}

func (m Model) helpView() string {
	w := m.helpWidth()
	h := m.help
	rows := m.helpRows()
	listHeight := m.helpListHeight()

	search := styles.faint.Render("type to search")
	if h.query != "" {
		search = h.query + "▏"
	}
	lines := []string{
		styles.title.Render("Keybinds"),
		styles.faint.Render("Search ") + search,
		"",
	}

	keyWidth := 26
	end := min(len(rows), h.offset+listHeight)
	if len(rows) == 0 {
		lines = append(lines, styles.faint.Render("No keybinds match"))
	}
	for _, r := range rows[h.offset:end] {
		if r.heading != "" {
			lines = append(lines, styles.treeDir.Bold(true).Render(r.heading))
			continue
		}
		b := r.binding
		keys := pad(truncate(" "+keymap.Display(b.Keys), keyWidth), keyWidth)
		name := ""
		if b.Action != "" {
			name = string(b.Action)
		}
		descWidth := w - keyWidth - len(name) - 1
		desc := pad(truncate(b.Description, descWidth), descWidth)
		lines = append(lines, styles.title.Render(keys)+desc+" "+styles.faint.Render(name))
	}
	for len(lines) < listHeight+3 {
		lines = append(lines, "")
	}

	scroll := ""
	if len(rows) > listHeight {
		scroll = fmt.Sprintf("  %d–%d of %d", h.offset+1, end, len(rows))
	}
	if len(m.keyErrors) > 0 {
		lines = append(lines, "")
		for _, e := range m.keyErrors {
			lines = append(lines, styles.errorMsg.Render(truncate(e, w)))
		}
	}
	lines = append(lines,
		"",
		truncate("Change keybinds in "+tildePath(m.configPath)+" under [keybinds], then restart notat.", w),
		styles.faint.Render(truncate("Grey names go in the config, e.g. save = \"ctrl+w\""+scroll, w)),
		styles.faint.Render(truncate("Type to search · ↑↓ PgUp PgDn scroll · Esc close", w)),
	)
	for i := range lines {
		lines[i] = pad(lines[i], w)
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.border.GetForeground()).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

// mergeTabRows shows the "Go to tab" keybinds as one row.
func mergeTabRows(rows []helpRow) []helpRow {
	var out []helpRow
	var keys []string
	at := -1
	for _, r := range rows {
		if !slices.Contains(keymap.TabActions[:], r.binding.Action) {
			out = append(out, r)
			continue
		}
		if at < 0 {
			at = len(out)
			out = append(out, r)
		}
		keys = append(keys, r.binding.Keys...)
	}
	if at >= 0 && len(keys) > 1 {
		out[at].binding = keymap.Binding{
			Action: "tab_1…tab_9", Context: out[at].binding.Context,
			Description: "Go to tab 1–9",
			Keys:        []string{keys[0], "…", keys[len(keys)-1]},
		}
	}
	return out
}
