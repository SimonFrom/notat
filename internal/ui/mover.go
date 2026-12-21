package ui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/collection"
	"github.com/SimonFrom/notat/internal/search"
)

// mover is the modal that picks the folder to move a note or folder to.
type mover struct {
	item    string // the note or folder being moved
	folders []string
	cands   []search.Candidate // folders as shown, for fuzzy search
	shown   []search.Ranked    // folders matching the query, best first
	cursor  int
	offset  int
	input   textinput.Model
}

// rootLabel is how the top of the notes folder is shown in the list.
const rootLabel = "/"

func (m *Model) openMover(item string) tea.Cmd {
	in := textinput.New()
	in.Prompt = "> "
	in.Placeholder = "folder name"
	mv := &mover{item: item, input: in, folders: collection.MoveTargets(m.tree.root, item)}
	if len(mv.folders) == 0 {
		m.info("There is no other folder to move " + m.relName(item) + " to")
		return nil
	}
	for _, f := range mv.folders {
		text := rootLabel
		if f != m.root {
			text = m.rel(f)
		}
		mv.cands = append(mv.cands, search.Candidate{Text: text, NameStart: strings.LastIndex(text, "/") + 1})
	}
	mv.filter()
	m.mover = mv
	return mv.input.Focus()
}

// filter lists the folders that match the query; all of them, in tree
// order, when it is empty.
func (mv *mover) filter() {
	mv.cursor, mv.offset = 0, 0
	query := strings.TrimSpace(mv.input.Value())
	if query == "" {
		mv.shown = mv.shown[:0]
		for i := range mv.cands {
			mv.shown = append(mv.shown, search.Ranked{Index: i})
		}
		return
	}
	mv.shown = search.Rank(query, mv.cands)
}

func (m *Model) updateMover(msg tea.KeyPressMsg) tea.Cmd {
	mv := m.mover
	switch msg.String() {
	case "esc":
		m.mover = nil
	case "enter":
		if len(mv.shown) == 0 {
			return nil
		}
		m.mover = nil
		return m.moveItem(mv.item, mv.folders[mv.shown[mv.cursor].Index])
	case "up":
		mv.cursor = max(0, mv.cursor-1)
	case "down":
		mv.cursor = max(0, min(len(mv.shown)-1, mv.cursor+1))
	case "pgup":
		mv.cursor = max(0, mv.cursor-m.moverListHeight())
	case "pgdown":
		mv.cursor = max(0, min(len(mv.shown)-1, mv.cursor+m.moverListHeight()))
	default:
		before := mv.input.Value()
		var cmd tea.Cmd
		mv.input, cmd = mv.input.Update(msg)
		if mv.input.Value() != before {
			mv.filter()
		}
		return cmd
	}
	return nil
}

func (m Model) moverListHeight() int {
	return max(3, min(20, m.height-12))
}

func (m Model) moverView() string {
	mv := m.mover
	w := max(30, min(70, m.width-8))
	height := m.moverListHeight()
	mv.input.SetWidth(w - 4)
	lines := []string{
		styles.title.Render(truncate("Move "+m.relName(mv.item)+" to", w)),
		inputView(mv.input),
		"",
	}

	if mv.cursor < mv.offset {
		mv.offset = mv.cursor
	}
	if mv.cursor >= mv.offset+height {
		mv.offset = mv.cursor - height + 1
	}
	if len(mv.shown) == 0 {
		lines = append(lines, styles.faint.Render("No folder matches"))
	}
	for i := mv.offset; i < len(mv.shown) && i < mv.offset+height; i++ {
		lines = append(lines, moverRow(mv.cands[mv.shown[i].Index], mv.shown[i].Positions, i == mv.cursor, w))
	}
	for len(lines) < height+3 {
		lines = append(lines, "")
	}
	lines = append(lines, "", styles.faint.Render(truncate("Type to search · ↑↓ pick · Enter move · Esc close", w)))

	for i := range lines {
		lines[i] = pad(lines[i], w)
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.border.GetForeground()).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

// moverRow draws a folder path with the matched letters marked and the
// folders above it faint.
func moverRow(c search.Candidate, marks []int, picked bool, w int) string {
	base := lipgloss.NewStyle()
	if picked {
		base = styles.popupSelected
	}
	faint := base.Inherit(styles.faint)
	match := base.Inherit(styles.match)
	marked := map[int]bool{}
	for _, p := range marks {
		marked[p] = true
	}
	text := []rune(c.Text)
	limit := w - 2
	var b strings.Builder
	b.WriteString(base.Render("▸ "))
	for i, r := range text {
		if i == limit-1 && len(text) > limit {
			b.WriteString(faint.Render("…"))
			break
		}
		st := base
		switch {
		case marked[i]:
			st = match
		case i < c.NameStart:
			st = faint
		}
		b.WriteString(st.Render(string(r)))
	}
	return padStyled(b.String(), w, base)
}
