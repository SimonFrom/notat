package ui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/editor"
	"github.com/SimonFrom/notat/internal/spell"
)

const (
	// spellDelay is how long the cursor rests on a misspelled word before
	// the box opens.
	spellDelay = 500 * time.Millisecond
	// suggestLimit is the longest it looks for suggestions.
	suggestLimit = 300 * time.Millisecond
)

// spelling is the state of the spellchecker.
type spelling struct {
	// checker is nil until the dictionaries are loaded, and always when
	// spellcheck = false. The pointer is shared by every copy of the model,
	// so editors see it when it's set.
	checker **spell.Checker
	box     *spellBox   // corrections for the word at the cursor, nil when closed
	off     *editor.Pos // the word where the box was closed with Esc
	rest    int         // counts cursor moves, so an older wait can be dropped
}

// spellBox is the list of corrections shown by a misspelled word. After
// the corrections comes a row that ignores the word.
type spellBox struct {
	word   string
	start  editor.Pos
	items  []string
	cursor int // the row picked, -1 for none
}

// spellLoaded brings the dictionaries.
type spellLoaded struct {
	checker *spell.Checker
	err     error
}

// spellRested fires when the cursor may have rested on a word.
type spellRested struct{ rest int }

// spellSuggested brings the corrections for a word.
type spellSuggested struct {
	rest  int
	word  string
	start editor.Pos
	items []string
}

// loadSpelling reads the dictionaries in the background, unless spell
// checking is turned off.
func (m *Model) loadSpelling() tea.Cmd {
	if !m.cfg.SpellcheckOn() {
		return nil
	}
	path := spell.IgnoredPath(m.configPath)
	return func() tea.Msg {
		c, err := spell.Load(path)
		return spellLoaded{c, err}
	}
}

func (m *Model) spellingLoaded(msg spellLoaded) {
	*m.spelling.checker = msg.checker
	if msg.err != nil {
		m.fail(msg.err)
	}
}

// checkSpelling makes e mark misspelled words once the dictionaries are
// loaded.
func (m *Model) checkSpelling(e *editor.Editor) {
	checker := m.spelling.checker
	e.Misspelled = func(line []rune) [][2]int {
		if *checker == nil {
			return nil
		}
		return (*checker).Misspelled(line)
	}
}

// cursorState is what decides if the cursor moved without an edit.
type cursorState struct {
	editor *editor.Editor
	pos    editor.Pos
	edits  int
}

func (m *Model) cursorState() cursorState {
	return cursorState{m.editor, m.editor.Cursor(), m.editor.Edits()}
}

// followCursor opens, keeps or closes the box after msg, given where the
// cursor was before it. Only moving the cursor there with a key or a click
// opens the box.
func (m *Model) followCursor(before cursorState, msg tea.Msg) tea.Cmd {
	s := &m.spelling
	now := m.cursorState()
	_, key := msg.(tea.KeyPressMsg)
	_, click := msg.(tea.MouseClickMsg)
	if now == before {
		if key {
			s.box = nil // a key that did something else
			s.rest++
		}
		return nil
	}
	s.rest++
	word, start, ok := m.editor.MisspelledAtCursor()
	if !ok || now.editor != before.editor || now.edits != before.edits || !key && !click {
		s.box, s.off = nil, nil
		return nil
	}
	if s.box != nil && s.box.start == start && s.box.word == word {
		return nil // still in the word
	}
	s.box = nil
	if s.off != nil && *s.off == start {
		return nil // closed with Esc
	}
	s.off = nil
	rest := s.rest
	return tea.Tick(spellDelay, func(time.Time) tea.Msg { return spellRested{rest} })
}

// spellRested looks for corrections if the cursor hasn't moved since.
func (m *Model) spellRested(msg spellRested) tea.Cmd {
	checker := *m.spelling.checker
	if msg.rest != m.spelling.rest || checker == nil {
		return nil
	}
	word, start, ok := m.editor.MisspelledAtCursor()
	if off := m.spelling.off; !ok || off != nil && *off == start {
		return nil
	}
	return func() tea.Msg {
		return spellSuggested{msg.rest, word, start, checker.Suggest(word, suggestLimit)}
	}
}

func (m *Model) spellSuggested(msg spellSuggested) {
	if msg.rest != m.spelling.rest || m.dialogOpen() || m.complete != nil {
		return
	}
	box := &spellBox{word: msg.word, start: msg.start, items: msg.items}
	if len(msg.items) == 0 {
		box.cursor = -1 // so Enter still makes a new line
	}
	m.spelling.box = box
}

// updateSpellBox handles a key while the box is shown. It reports whether
// the key was used.
func (m *Model) updateSpellBox(msg tea.KeyPressMsg) bool {
	box := m.spelling.box
	if box == nil || m.dialogOpen() || m.focus != focusEditor {
		return false
	}
	m.message = ""
	ignoreRow := len(box.items)
	switch msg.String() {
	case "up":
		box.cursor = max(min(0, box.cursor), box.cursor-1)
	case "down":
		box.cursor = min(ignoreRow, box.cursor+1)
	case "enter":
		switch box.cursor {
		case -1:
			return false
		case ignoreRow:
			m.ignoreWord()
		default:
			m.editor.ReplaceWord(box.start, box.word, box.items[box.cursor])
			m.spelling.box = nil
		}
	case "alt+i":
		m.ignoreWord()
	case "esc":
		m.spelling.box, m.spelling.off = nil, &box.start
	default:
		return false
	}
	return true
}

// ignoreWord stops marking the word in the box, for good.
func (m *Model) ignoreWord() {
	if err := (*m.spelling.checker).Ignore(m.spelling.box.word); err != nil {
		m.fail(err)
	}
	m.spelling.box = nil
}

// spellBoxView draws the box.
func (m Model) spellBoxView() string {
	const ignore, key, none = "Ignore", "Alt+I", "No suggestions"
	box := m.spelling.box
	w := max(len(ignore)+2+len(key), len(none))
	for _, it := range box.items {
		w = max(w, lipgloss.Width(it))
	}
	w = min(w, max(10, m.width-6))

	var lines []string
	row := func(i int, text, hint string) {
		base := lipgloss.NewStyle()
		if i == box.cursor {
			base = styles.popupSelected
		}
		text = truncate(text, w)
		gap := strings.Repeat(" ", max(0, w-lipgloss.Width(text)-lipgloss.Width(hint)))
		lines = append(lines, base.Render(" "+text+gap)+base.Inherit(styles.faint).Render(hint)+base.Render(" "))
	}
	for i, it := range box.items {
		row(i, it, "")
	}
	if len(box.items) == 0 {
		lines = append(lines, styles.faint.Render(pad(" "+truncate(none, w), w+2)))
	}
	row(len(box.items), ignore, key)
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.border.GetForeground()).
		Render(strings.Join(lines, "\n"))
}
