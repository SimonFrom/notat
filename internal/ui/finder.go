package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/collection"
	"github.com/SimonFrom/notat/internal/editor"
	"github.com/SimonFrom/notat/internal/keymap"
	"github.com/SimonFrom/notat/internal/search"
)

const (
	maxFindResults   = 200
	maxSearchResults = 500
	maxRecent        = 50
)

type finderMode int

const (
	findNote    finderMode = iota // fuzzy search on note and folder names
	searchNotes                   // word search in the text of all notes
	backlinksOf                   // links to the open note from other notes
)

// finder is the modal for Find note and Search in notes.
type finder struct {
	mode   finderMode
	input  textinput.Model
	items  []finderItem
	cursor int // index in items; never a heading
	offset int // first visible item
	status string

	// Find note: every note and folder, and how each is shown.
	cands     []search.Candidate
	candItems []finderItem

	// Search in notes: the running search, so a newer one can replace it.
	searchID int
	cancel   context.CancelFunc
}

// finderItem is a row in the results.
type finderItem struct {
	path      string
	isDir     bool
	heading   bool     // Search in notes: a note name above its matches
	text      string   // what is shown
	nameStart int      // Find note: where the name starts in text
	marks     []int    // Find note: matched letters in text
	ranges    [][2]int // Search in notes: matched words in text
	line      int      // Search in notes: line of the match
	count     int      // heading: matches shown for this note
}

// searchDone carries the result of a background search.
type searchDone struct {
	id  int
	res search.Result
	err error
}

func (m *Model) openFinder(mode finderMode) tea.Cmd {
	in := textinput.New()
	in.Prompt = "> "
	in.Placeholder = "note or folder name"
	if mode == searchNotes {
		in.Placeholder = "words to find"
	}
	cmd := in.Focus()
	if mode == backlinksOf {
		in.Blur()
		cmd = nil
	}
	f := &finder{mode: mode, input: in}
	if mode == findNote && m.tree.root != nil {
		m.collectCandidates(f, m.tree.root)
	}
	m.finder = f
	return tea.Batch(cmd, m.refreshFinder())
}

// collectCandidates adds every note and folder under node to f.
func (m *Model) collectCandidates(f *finder, node *collection.Node) {
	for _, n := range node.Children {
		rel := m.relName(n.Path)
		if !n.IsDir {
			rel = strings.TrimSuffix(rel, filepath.Ext(rel))
		}
		start := strings.LastIndex(rel, "/") + 1
		f.cands = append(f.cands, search.Candidate{Text: rel, NameStart: start})
		f.candItems = append(f.candItems, finderItem{path: n.Path, isDir: n.IsDir, text: rel, nameStart: start})
		if n.IsDir {
			m.collectCandidates(f, n)
		}
	}
}

func (m *Model) closeFinder() {
	if m.finder != nil && m.finder.cancel != nil {
		m.finder.cancel()
	}
	m.finder = nil
}

// refreshFinder updates the results after the query changed.
func (m *Model) refreshFinder() tea.Cmd {
	f := m.finder
	query := strings.TrimSpace(f.input.Value())
	f.items, f.cursor, f.offset = nil, 0, 0

	if f.mode == findNote {
		if query == "" {
			for _, path := range m.recent {
				if collection.IsFolder(path) || !fileExists(path) {
					continue
				}
				rel := strings.TrimSuffix(m.relName(path), filepath.Ext(path))
				f.items = append(f.items, finderItem{path: path, text: rel, nameStart: strings.LastIndex(rel, "/") + 1})
			}
			f.status = "Recent notes"
			if len(f.items) == 0 {
				f.status = "No recent notes yet. Type to find a note or folder."
			}
			return nil
		}
		ranked := search.Rank(query, f.cands)
		for i, r := range ranked {
			if i == maxFindResults {
				break
			}
			item := f.candItems[r.Index]
			item.marks = r.Positions
			f.items = append(f.items, item)
		}
		f.status = fmt.Sprintf("%d found", len(ranked))
		if len(ranked) == 0 {
			f.status = "Nothing found"
		}
		return nil
	}

	// Search in notes runs in the background; a new query cancels the old one.
	if f.cancel != nil {
		f.cancel()
		f.cancel = nil
	}
	f.searchID++
	if f.mode == backlinksOf {
		f.status = "Finding backlinks…"
		ctx, cancel := context.WithCancel(context.Background())
		f.cancel = cancel
		id, root, path := f.searchID, m.root, m.openPath
		return func() tea.Msg {
			res, err := search.Backlinks(ctx, root, path, maxSearchResults)
			return searchDone{id: id, res: res, err: err}
		}
	}
	if query == "" {
		f.status = "Type to search all notes"
		return nil
	}
	f.status = "Searching…"
	ctx, cancel := context.WithCancel(context.Background())
	f.cancel = cancel
	id, root := f.searchID, m.root
	return func() tea.Msg {
		res, err := search.Notes(ctx, root, query, maxSearchResults)
		return searchDone{id: id, res: res, err: err}
	}
}

// searched shows the results of a background search, if still wanted.
func (m *Model) searched(msg searchDone) {
	f := m.finder
	if f == nil || f.mode == findNote || msg.id != f.searchID {
		return
	}
	f.cancel = nil
	if msg.err != nil {
		if !errors.Is(msg.err, context.Canceled) {
			f.status = "Search failed: " + msg.err.Error()
		}
		return
	}
	f.items, f.cursor, f.offset = nil, 0, 0
	heading := -1
	for _, h := range msg.res.Hits {
		if heading < 0 || f.items[heading].path != h.Path {
			f.items = append(f.items, finderItem{path: h.Path, heading: true, text: strings.TrimSuffix(m.relName(h.Path), filepath.Ext(h.Path))})
			heading = len(f.items) - 1
		}
		f.items[heading].count++
		f.items = append(f.items, finderItem{path: h.Path, text: h.Text, ranges: h.Ranges, line: h.Line})
	}
	f.cursor = f.next(0, 1)
	f.status = fmt.Sprintf("%d %s in %d %s", msg.res.Matches, plural(msg.res.Matches, "match", "matches"),
		msg.res.Notes, plural(msg.res.Notes, "note", "notes"))
	if f.mode == backlinksOf {
		f.status = fmt.Sprintf("Linked from %d %s", msg.res.Notes, plural(msg.res.Notes, "note", "notes"))
	}
	switch {
	case msg.res.Matches == 0 && f.mode == backlinksOf:
		f.status = "No other notes link here"
	case msg.res.Matches == 0:
		f.status = "No matches"
	case msg.res.Matches > len(msg.res.Hits):
		f.status += fmt.Sprintf(", showing the first %d", len(msg.res.Hits))
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// next returns the first pickable item from i going in direction dir, or
// i itself if there is none.
func (f *finder) next(i, dir int) int {
	for j := i; j >= 0 && j < len(f.items); j += dir {
		if !f.items[j].heading {
			return j
		}
	}
	return clamp(f.cursor, 0, max(0, len(f.items)-1))
}

func (m *Model) updateFinder(msg tea.KeyPressMsg) tea.Cmd {
	f := m.finder
	page := max(1, m.finderListHeight()-1)
	switch msg.String() {
	case "esc":
		m.closeFinder()
		return nil
	case "enter":
		return m.pickFinder(false)
	case "up":
		f.cursor = f.next(f.cursor-1, -1)
	case "down":
		f.cursor = f.next(f.cursor+1, 1)
	case "pgup":
		f.cursor = f.next(max(0, f.cursor-page), -1)
	case "pgdown":
		f.cursor = f.next(min(len(f.items)-1, f.cursor+page), 1)
	default:
		switch m.keys.Match(keymap.Tree, msg.String()) {
		case keymap.OpenInNewTab:
			return m.pickFinder(true)
		case keymap.OpenBeside:
			if f.cursor < len(f.items) && !f.items[f.cursor].heading && !f.items[f.cursor].isDir {
				path := f.items[f.cursor].path
				m.closeFinder()
				return m.openBeside(path)
			}
			return nil
		}
		if f.mode == backlinksOf {
			return nil
		}
		return m.updateFinderInput(msg)
	}
	return nil
}

// updateFinderInput passes a message to the query field and searches again
// if the query changed.
func (m *Model) updateFinderInput(msg tea.Msg) tea.Cmd {
	f := m.finder
	before := f.input.Value()
	var cmd tea.Cmd
	f.input, cmd = f.input.Update(msg)
	if f.input.Value() != before {
		return tea.Batch(cmd, m.refreshFinder())
	}
	return cmd
}

// selectAt returns a place func that puts the cursor at line and col.
func selectAt(line, col int) func(*Model) {
	return func(m *Model) {
		at := editor.Pos{Line: line, Col: col}
		m.editor.Select(at, at)
	}
}

// pickFinder opens the picked note or folder, in a new tab if newTab.
func (m *Model) pickFinder(newTab bool) tea.Cmd {
	f := m.finder
	if f.cursor >= len(f.items) || f.items[f.cursor].heading {
		return nil
	}
	item := f.items[f.cursor]
	m.closeFinder()
	switch {
	case item.isDir:
		m.tree.expanded[item.path] = true
		m.tree.selectPath(item.path)
		return m.setFocus(focusTree)
	case f.mode == backlinksOf && len(item.ranges) > 0:
		return m.openNoteIn(item.path, selectAt(item.line, item.ranges[0][0]), true)
	case f.mode == searchNotes && len(item.ranges) > 0:
		return m.openNoteIn(item.path, selectAt(item.line, item.ranges[0][0]), newTab)
	default:
		return m.openNoteIn(item.path, nil, newTab)
	}
}

// addRecent puts path first in this session's recent notes.
func (m *Model) addRecent(path string) {
	list := []string{path}
	for _, p := range m.recent {
		if p != path && len(list) < maxRecent {
			list = append(list, p)
		}
	}
	m.recent = list
}

func (m Model) finderWidth() int {
	return max(30, min(96, m.width-8))
}

func (m Model) finderListHeight() int {
	return max(3, m.height-12)
}

func (m Model) finderView() string {
	f := m.finder
	w := m.finderWidth()
	listHeight := m.finderListHeight()

	title := "Find note"
	input := ""
	switch f.mode {
	case searchNotes:
		title = "Search in notes"
	case backlinksOf:
		title = "Backlinks"
		input = truncate("Notes that link to "+strings.TrimSuffix(m.relName(m.openPath), filepath.Ext(m.openPath)), w)
	}
	if f.mode != backlinksOf {
		f.input.SetWidth(w - 4)
		input = inputView(f.input)
	}
	lines := []string{
		styles.title.Render(title),
		input,
		styles.faint.Render(truncate(f.status, w)),
		"",
	}

	// Keep the cursor visible.
	if f.cursor < f.offset {
		f.offset = f.cursor
		if f.offset > 0 && f.items[f.offset-1].heading {
			f.offset-- // show the note name above the first match
		}
	}
	if f.cursor >= f.offset+listHeight {
		f.offset = f.cursor - listHeight + 1
	}
	for i := f.offset; i < len(f.items) && i < f.offset+listHeight; i++ {
		lines = append(lines, m.finderRow(f.items[i], i == f.cursor, w))
	}
	for len(lines) < listHeight+4 {
		lines = append(lines, "")
	}
	newTab := keymap.Display(m.keys.Keys(keymap.OpenInNewTab))
	hint := "Type to search · ↑↓ PgUp PgDn pick · Enter open · " + newTab + " new tab · Esc close"
	if f.mode == backlinksOf {
		hint = "↑↓ PgUp PgDn pick · Enter open in a new tab · Esc close"
	}
	lines = append(lines, "", styles.faint.Render(truncate(hint, w)))

	for i := range lines {
		lines[i] = pad(lines[i], w)
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.border.GetForeground()).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

// finderRow draws one result, with matched letters or words highlighted.
func (m Model) finderRow(item finderItem, picked bool, w int) string {
	base := lipgloss.NewStyle()
	if picked {
		base = styles.popupSelected
	}
	faint := base.Inherit(styles.faint)
	match := base.Inherit(styles.match)

	switch {
	case item.heading:
		return styles.treeDir.Bold(true).Render(truncate(item.text, w-8)) +
			styles.faint.Render(fmt.Sprintf(" (%d)", item.count))

	case m.finder.mode == findNote:
		icon := "  "
		if item.isDir {
			icon = "▸ "
		}
		marked := map[int]bool{}
		for _, p := range item.marks {
			marked[p] = true
		}
		text := []rune(item.text)
		limit := w - 2
		var b strings.Builder
		b.WriteString(base.Render(icon))
		for i, r := range text {
			if i == limit-1 && len(text) > limit {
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

	default:
		num := fmt.Sprintf("%5d  ", item.line+1)
		text, ranges := excerpt(item.text, item.ranges, w-len(num))
		var b strings.Builder
		b.WriteString(faint.Render(num))
		inMatch := func(i int) bool {
			for _, r := range ranges {
				if i >= r[0] && i < r[1] {
					return true
				}
			}
			return false
		}
		for i, r := range []rune(text) {
			st := base
			if inMatch(i) {
				st = match
			}
			b.WriteString(st.Render(string(r)))
		}
		return padStyled(b.String(), w, base)
	}
}

// excerpt fits a matching line into width: leading indentation is dropped,
// and a line whose first match is far right is cut from the left.
func excerpt(line string, ranges [][2]int, width int) (string, [][2]int) {
	runes := []rune(strings.ReplaceAll(line, "\t", " "))
	shift := 0
	for shift < len(runes) && runes[shift] == ' ' {
		shift++
	}
	if len(ranges) > 0 && ranges[0][0]-shift > width-12 {
		shift = ranges[0][0] - 10
	}
	prefix := ""
	if shift > 0 && strings.TrimSpace(string(runes[:shift])) != "" {
		prefix = "…"
	}
	runes = append([]rune(prefix), runes[shift:]...)
	moved := make([][2]int, len(ranges))
	for i, r := range ranges {
		d := len([]rune(prefix)) - shift
		moved[i] = [2]int{r[0] + d, r[1] + d}
	}
	if len(runes) > width {
		runes = append(runes[:max(0, width-1)], '…')
	}
	return string(runes), moved
}

// padStyled fills a styled line with spaces in style up to width.
func padStyled(s string, width int, style lipgloss.Style) string {
	if w := lipgloss.Width(s); w < width {
		return s + style.Render(strings.Repeat(" ", width-w))
	}
	return s
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
