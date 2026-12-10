package ui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/editor"
	"github.com/SimonFrom/notat/internal/links"
	"github.com/SimonFrom/notat/internal/search"
	"github.com/SimonFrom/notat/internal/vault"
)

// place is a note and a cursor position in it, for back and forward.
type place struct {
	path string
	pos  editor.Pos
}

// linkHistory holds the notes to go back and forward to.
type linkHistory struct {
	back, forward []place
}

// here is the open note and cursor, or false if no note is open.
func (m *Model) here() (place, bool) {
	if m.openPath == "" {
		return place{}, false
	}
	return place{m.openPath, m.editor.Cursor()}, true
}

// rel returns path relative to the notes folder, with / between folders.
func (m *Model) rel(path string) string {
	return filepath.ToSlash(m.relName(path))
}

// rebuildIndex lists every note for resolving links. It runs after the
// file tree is read.
func (m *Model) rebuildIndex() {
	var notes []string
	var walk func(n *vault.Node)
	walk = func(n *vault.Node) {
		for _, c := range n.Children {
			if c.IsDir {
				walk(c)
			} else {
				notes = append(notes, m.rel(c.Path))
			}
		}
	}
	if m.tree.root != nil {
		walk(m.tree.root)
	}
	m.index = links.NewIndex(notes)
	m.updateLinkCheck()
}

// updateLinkCheck tells the editor how to spot links to missing notes.
func (m *Model) updateLinkCheck() {
	ix, from := m.index, ""
	if m.openPath != "" {
		from = m.rel(m.openPath)
	}
	m.editor.LinkExists = func(l links.Link) bool {
		_, ok := ix.ResolveLink(l, from)
		return ok
	}
}

// followLink opens the note the link under the cursor points to, creating
// it if it doesn't exist.
func (m *Model) followLink() tea.Cmd {
	l, ok := m.editor.LinkAtCursor()
	if !ok {
		m.info("No link under the cursor")
		return nil
	}
	from, _ := m.here()
	jump := func(m *Model) {
		if l.Heading == "" {
			return
		}
		if pos, ok := m.editor.FindHeading(l.Heading); ok {
			m.editor.Select(pos, pos)
		} else {
			m.info("No heading \"" + l.Heading + "\" in this note")
		}
	}
	if l.Target == "" { // [[#Heading]]: a heading in this note
		m.history.visit(from)
		jump(m)
		return nil
	}
	target, found := m.index.ResolveLink(l, m.rel(m.openPath))
	if !found && links.IsAttachment(l.Target) {
		m.info("notat can only open notes, not " + l.Target)
		return nil
	}
	path := filepath.Join(m.root, filepath.FromSlash(target))
	open := func(m *Model) tea.Cmd {
		if !found {
			var err error
			path, err = vault.CreateNoteAt(m.root, links.NoteName(l.Target))
			if err != nil {
				m.fail(err)
				return nil
			}
			m.reloadTree("")
		}
		m.history.visit(from)
		cmd := m.loadNote(path, jump)
		if !found {
			m.info("Created " + m.relName(path))
		}
		return cmd
	}
	if found && path == m.openPath {
		return open(m)
	}
	return m.guardUnsaved(open)
}

// visit records from before a link is followed, and forgets forward.
func (h *linkHistory) visit(from place) {
	if from.path != "" {
		h.back = append(h.back, from)
	}
	h.forward = nil
}

// goBack opens the note before the last followed link, or forward again.
func (m *Model) goBack(forward bool) tea.Cmd {
	stacks := func(m *Model) (stack, other *[]place) {
		if forward {
			return &m.history.forward, &m.history.back
		}
		return &m.history.back, &m.history.forward
	}
	stack, _ := stacks(m)
	if len(*stack) == 0 {
		if forward {
			m.info("Nothing to go forward to")
		} else {
			m.info("Nothing to go back to")
		}
		return nil
	}
	to := (*stack)[len(*stack)-1]
	from, _ := m.here()
	// The prompt about unsaved changes may run this on a later copy of the
	// model, so it looks up the history again.
	open := func(m *Model) tea.Cmd {
		stack, other := stacks(m)
		*stack = (*stack)[:len(*stack)-1]
		if !fileExists(to.path) {
			m.fail(fmt.Errorf("%s no longer exists", m.relName(to.path)))
			return nil
		}
		if from.path != "" {
			*other = append(*other, from)
		}
		return m.loadNote(to.path, func(m *Model) { m.editor.Select(to.pos, to.pos) })
	}
	if to.path == m.openPath {
		return open(m)
	}
	return m.guardUnsaved(open)
}

// renamedInHistory moves history entries under oldPath to newPath.
func (h *linkHistory) renamed(oldPath, newPath string) {
	for _, list := range [][]place{h.back, h.forward} {
		for i, p := range list {
			if vault.IsInside(p.path, oldPath) {
				list[i].path = newPath + strings.TrimPrefix(p.path, oldPath)
			}
		}
	}
}

// backlinksCounted carries the number of notes linking to a note.
type backlinksCounted struct {
	id    int
	notes int
	err   error
}

// countBacklinks counts, in the background, the notes that link to the
// open note. A newer count cancels an older one.
func (m *Model) countBacklinks() tea.Cmd {
	if m.backlinkCancel != nil {
		m.backlinkCancel()
		m.backlinkCancel = nil
	}
	m.backlinkID++
	m.backlinks = -1
	if m.openPath == "" {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.backlinkCancel = cancel
	id, root, path := m.backlinkID, m.root, m.openPath
	return func() tea.Msg {
		res, err := search.Backlinks(ctx, root, path, 0)
		return backlinksCounted{id: id, notes: res.Notes, err: err}
	}
}

func (m *Model) backlinksCounted(msg backlinksCounted) {
	if msg.id != m.backlinkID || msg.err != nil {
		return
	}
	m.backlinkCancel = nil
	m.backlinks = msg.notes
}

// backlinkStatus is the backlink count for the bottom bar.
func (m Model) backlinkStatus() string {
	if m.openPath == "" || m.backlinks < 0 {
		return ""
	}
	return fmt.Sprintf("%d %s · ", m.backlinks, plural(m.backlinks, "backlink", "backlinks"))
}

// linkComplete is the list of notes shown while a [[link is typed.
type linkComplete struct {
	start  editor.Pos // where the typed name starts, after [[
	query  string
	items  []finderItem
	cursor int
	offset int
}

const completeRows = 8

// updateCompletion shows, updates or hides the note list after the
// editor changed.
func (m *Model) updateCompletion() {
	query, start, ok := m.editor.LinkQuery()
	if !ok {
		m.complete, m.completeOff = nil, nil
		return
	}
	if m.completeOff != nil && *m.completeOff == start {
		return // closed with Esc
	}
	m.completeOff = nil
	if c := m.complete; c != nil && c.start == start && c.query == query {
		return
	}
	c := &linkComplete{start: start, query: query}
	notes := m.index.Notes()
	if strings.TrimSpace(query) == "" {
		// Recent notes first, then the rest.
		seen := map[string]bool{}
		for _, p := range m.recent {
			if r := m.rel(p); !seen[r] && fileExists(p) {
				seen[r] = true
				c.items = append(c.items, noteItem(r, nil))
			}
		}
		for _, r := range notes {
			if !seen[r] {
				c.items = append(c.items, noteItem(r, nil))
			}
		}
	} else {
		cands := make([]search.Candidate, len(notes))
		for i, r := range notes {
			text := strings.TrimSuffix(r, filepath.Ext(r))
			cands[i] = search.Candidate{Text: text, NameStart: strings.LastIndex(text, "/") + 1}
		}
		for i, r := range search.Rank(query, cands) {
			if i == maxFindResults {
				break
			}
			c.items = append(c.items, noteItem(notes[r.Index], r.Positions))
		}
	}
	m.complete = c
}

func noteItem(rel string, marks []int) finderItem {
	text := strings.TrimSuffix(rel, filepath.Ext(rel))
	return finderItem{path: rel, text: text, nameStart: strings.LastIndex(text, "/") + 1, marks: marks}
}

// updateComplete handles a key while the note list is shown. It reports
// whether the key was used.
func (m *Model) updateComplete(msg tea.KeyPressMsg) bool {
	c := m.complete
	switch msg.String() {
	case "up":
		c.cursor = max(0, c.cursor-1)
	case "down":
		c.cursor = min(len(c.items)-1, c.cursor+1)
	case "enter", "tab":
		if len(c.items) == 0 {
			return false
		}
		m.editor.CompleteLink(c.start, m.index.LinkName(c.items[c.cursor].path))
		m.complete = nil
	case "esc":
		start := c.start
		m.complete, m.completeOff = nil, &start
	default:
		return false
	}
	c.cursor = max(0, c.cursor)
	if c.cursor < c.offset {
		c.offset = c.cursor
	}
	if c.cursor >= c.offset+completeRows {
		c.offset = c.cursor - completeRows + 1
	}
	return true
}

// completeView draws the note list.
func (m Model) completeView() string {
	c := m.complete
	w := min(48, max(20, m.width/2))
	var lines []string
	if len(c.items) == 0 {
		lines = append(lines, styles.faint.Render(pad("No notes match", w)))
	}
	for i := c.offset; i < len(c.items) && i < c.offset+completeRows; i++ {
		lines = append(lines, completeRow(c.items[i], i == c.cursor, w))
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("12")).
		Render(strings.Join(lines, "\n"))
}

// completeRow draws a note name with matched letters highlighted and its
// folder faint.
func completeRow(item finderItem, picked bool, w int) string {
	base := lipgloss.NewStyle()
	if picked {
		base = base.Reverse(true)
	}
	faint := base.Faint(true)
	match := base.Bold(true).Foreground(lipgloss.Color("11"))
	marked := map[int]bool{}
	for _, p := range item.marks {
		marked[p] = true
	}
	text := []rune(item.text)
	var b strings.Builder
	b.WriteString(base.Render(" "))
	for i, r := range text {
		if i == w-3 && len(text) > w-2 {
			b.WriteString(faint.Render("…"))
			break
		}
		st := base
		switch {
		case marked[i]:
			st = match
		case i < item.nameStart:
			st = faint
		}
		b.WriteString(st.Render(string(r)))
	}
	return padStyled(b.String(), w, base)
}
