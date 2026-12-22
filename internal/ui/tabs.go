package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/collection"
	"github.com/SimonFrom/notat/internal/editor"
)

// tab is an open note. The active tab's note lives in m.editor,
// m.openPath and m.saved; storeTab copies them back into m.tabs.
type tab struct {
	path   string
	editor *editor.Editor // keeps its own cursor and undo history
	saved  string
}

func (t tab) dirty() bool {
	return t.path != "" && t.editor.Text() != t.saved
}

// makeEditor returns an editor with the user's settings.
func (m *Model) makeEditor() *editor.Editor {
	e := newEditor()
	e.LineNumbers = m.cfg.ShowLineNumbers()
	e.ScrollPastEnd = m.cfg.PastEnd()
	m.checkSpelling(e)
	return e
}

// storeTab saves the active note's state into its tab.
func (m *Model) storeTab() {
	if m.active < len(m.tabs) {
		m.tabs[m.active] = tab{m.openPath, m.editor, m.saved}
	}
}

// showTab makes tab i the active one.
func (m *Model) showTab(i int) {
	m.storeTab()
	m.useTab(i)
}

// useTab loads tab i into the active fields without storing the old one.
// Going to the note shown side by side swaps the two.
func (m *Model) useTab(i int) {
	t := m.tabs[i]
	if old := m.editor; old != t.editor {
		if m.splitWith == t.editor {
			m.splitWith = old
		}
		if m.tabWith(old) >= 0 {
			m.lastEditor = old
		}
		old.Blur()
		if m.focus == focusEditor {
			t.editor.Focus()
		}
	}
	m.active = i
	m.editor, m.openPath, m.saved = t.editor, t.path, t.saved
	m.complete, m.completeOff = nil, nil
	m.updateLinkCheck()
}

// addTab opens a new, empty tab at the end and makes it active.
func (m *Model) addTab() {
	m.storeTab()
	m.tabs = append(m.tabs, tab{editor: m.makeEditor()})
	m.useTab(len(m.tabs) - 1)
}

// tabOf returns the tab that has path open, or -1.
func (m *Model) tabOf(path string) int {
	m.storeTab()
	for i, t := range m.tabs {
		if t.path == path {
			return i
		}
	}
	return -1
}

// maxTabs is the most tabs open at once, one for each Alt+number.
const maxTabs = 9

// openNoteIn opens the note at path: in its tab if it's open already, or
// else in a new tab. The note being left is saved first. place then moves
// the cursor.
func (m *Model) openNoteIn(path string, place func(*Model)) tea.Cmd {
	if i := m.tabOf(path); i >= 0 {
		if i != m.active && !m.leaveNote() {
			return nil
		}
		m.showTab(i)
		return m.loadNote(path, place)
	}
	if !m.leaveNote() {
		return nil
	}
	return m.withRoomForTab(func(m *Model) tea.Cmd {
		m.addTab()
		cmd := m.loadNote(path, place)
		if m.openPath == "" { // couldn't be read
			m.removeTab(m.active)
		}
		return cmd
	})
}

// leaveNote saves the active note before moving away from it. If that
// fails it shows the error and reports false, and the move should stop.
func (m *Model) leaveNote() bool {
	if !m.dirty() {
		return true
	}
	if err := m.save(); err != nil {
		m.fail(err)
		return false
	}
	return true
}

// switchTab goes to tab i, counted from 0, saving the note it leaves.
func (m *Model) switchTab(i int) tea.Cmd {
	if i >= len(m.tabs) {
		m.info(fmt.Sprintf("There is no tab %d", i+1))
		return nil
	}
	if i != m.active && !m.leaveNote() {
		return nil
	}
	m.showTab(i)
	return tea.Batch(m.setFocus(focusEditor), m.countBacklinks())
}

// closeTab saves and closes the active tab.
func (m *Model) closeTab() tea.Cmd {
	if len(m.tabs) == 0 {
		m.info("No tab to close")
		return nil
	}
	if !m.leaveNote() {
		return nil
	}
	m.removeTab(m.active)
	if m.openPath == "" {
		return nil
	}
	return tea.Batch(m.setFocus(m.focus), m.countBacklinks())
}

// removeTab closes tab i without asking. The tab to its left, or else the
// right, becomes active.
func (m *Model) removeTab(i int) {
	m.storeTab()
	gone := m.tabs[i].editor
	m.tabs = append(m.tabs[:i], m.tabs[i+1:]...)
	if gone == m.splitWith {
		m.splitWith = nil
	}
	if i == m.active && m.splitWith != nil {
		// The note next to it takes its place.
		next := m.tabWith(m.splitWith)
		m.splitWith = nil
		m.active = next
		m.useTab(next)
		return
	}
	if len(m.tabs) == 0 {
		m.active = 0
		m.editor, m.openPath, m.saved = m.makeEditor(), "", ""
		m.complete, m.completeOff = nil, nil
		m.countBacklinks()
		m.setFocus(focusTree)
		return
	}
	switch {
	case m.active > i:
		m.active--
	case m.active == i:
		m.active = max(0, i-1)
	}
	m.useTab(m.active)
}

// closeTabsInside closes, without asking, the tabs of notes under path.
func (m *Model) closeTabsInside(path string) {
	m.storeTab()
	for i := len(m.tabs) - 1; i >= 0; i-- {
		if collection.IsInside(m.tabs[i].path, path) {
			m.removeTab(i)
		}
	}
	if len(m.tabs) > 0 {
		m.countBacklinks()
	}
}

// moveTab moves the active tab one place left (-1) or right (1).
func (m *Model) moveTab(dir int) {
	j := m.active + dir
	if len(m.tabs) < 2 || j < 0 || j >= len(m.tabs) {
		return
	}
	m.storeTab()
	m.tabs[m.active], m.tabs[j] = m.tabs[j], m.tabs[m.active]
	m.active = j
}

// tabsInside reports whether a tab under path has unsaved changes.
func (m *Model) unsavedInside(path string) bool {
	m.storeTab()
	for _, t := range m.tabs {
		if t.dirty() && collection.IsInside(t.path, path) {
			return true
		}
	}
	return false
}

// renamedTabs moves tabs of notes under oldPath to newPath.
func (m *Model) renamedTabs(oldPath, newPath string) {
	m.storeTab()
	for i, t := range m.tabs {
		if collection.IsInside(t.path, oldPath) {
			m.tabs[i].path = newPath + strings.TrimPrefix(t.path, oldPath)
		}
	}
	if len(m.tabs) > 0 {
		m.useTab(m.active)
	}
}

// guardAllUnsaved runs then, first asking about every tab with unsaved
// changes, one at a time. Esc cancels.
func (m *Model) guardAllUnsaved(then func(*Model) tea.Cmd) tea.Cmd {
	return m.guardTabs(map[string]bool{}, then)
}

func (m *Model) guardTabs(skip map[string]bool, then func(*Model) tea.Cmd) tea.Cmd {
	m.storeTab()
	for i, t := range m.tabs {
		if !t.dirty() || skip[t.path] {
			continue
		}
		m.showTab(i)
		m.setFocus(focusEditor)
		path := t.path
		m.prompt = &prompt{
			text: fmt.Sprintf("Save changes to %s?", m.relName(path)),
			hint: "[y] save  [n] don't save  [esc] cancel",
			onYes: func(m *Model) tea.Cmd {
				if err := m.save(); err != nil {
					m.fail(err)
					return nil
				}
				return m.guardTabs(skip, then)
			},
			onNo: func(m *Model) tea.Cmd {
				skip[path] = true
				return m.guardTabs(skip, then)
			},
		}
		return nil
	}
	return then(m)
}

// closeAllTabs closes every tab without asking.
func (m *Model) closeAllTabs() {
	m.tabs, m.active = nil, 0
	m.splitWith, m.lastEditor = nil, nil
	m.editor, m.openPath, m.saved = m.makeEditor(), "", ""
	m.complete, m.completeOff = nil, nil
	m.countBacklinks()
	m.setFocus(focusTree)
}

// tabBarHeight is the rows the tab bar takes above the editor.
func (m Model) tabBarHeight() int {
	if len(m.tabs) == 0 {
		return 0
	}
	return 1
}

const maxTabWidth = 24

// tabSpan is where a tab is drawn in the tab bar.
type tabSpan struct {
	x, width, tab int
	label         string
}

// tabSpans lays out tabs from up to to: number, name and ● when unsaved.
// If they don't fit, tabs far from center are left out; more reports
// whether tabs are hidden on the left and right.
func (m Model) tabSpans(width, from, to, center int) (spans []tabSpan, moreLeft, moreRight bool) {
	m.storeTab()
	labels := make([]string, len(m.tabs))
	for i, t := range m.tabs {
		name := collection.DisplayName(filepath.Base(t.path))
		mark := ""
		if t.dirty() {
			mark = " ●"
		}
		num := ""
		if i < 9 {
			num = fmt.Sprintf("%d ", i+1)
		}
		labels[i] = " " + num + truncate(name, maxTabWidth-len(num)-len(mark)-2) + mark + " "
	}
	// Widen the window around the center tab while it fits.
	first, last := center, center
	used := lipgloss.Width(labels[center])
	for {
		grew := false
		if last+1 < to && used+lipgloss.Width(labels[last+1])+1 <= width-2 {
			last++
			used += lipgloss.Width(labels[last]) + 1
			grew = true
		}
		if first > from && used+lipgloss.Width(labels[first-1])+1 <= width-2 {
			first--
			used += lipgloss.Width(labels[first]) + 1
			grew = true
		}
		if !grew {
			break
		}
	}
	x := 0
	if first > from {
		x = 1 // ‹
	}
	for i := first; i <= last; i++ {
		if i > first {
			x++ // │
		}
		w := lipgloss.Width(labels[i])
		spans = append(spans, tabSpan{x: x, width: w, tab: i, label: labels[i]})
		x += w
	}
	return spans, first > from, last < to-1
}

// tabGroup is the tabs shown over a pane.
type tabGroup struct {
	pane
	from, to int // tabs from up to to
}

// tabGroups splits the tabs between the panes: with two notes side by
// side, the right one gets its own tab and the tabs after it.
func (m *Model) tabGroups() []tabGroup {
	ps := m.panes()
	if len(ps) == 1 {
		return []tabGroup{{ps[0], 0, len(m.tabs)}}
	}
	return []tabGroup{{ps[0], 0, ps[1].tab}, {ps[1], ps[1].tab, len(m.tabs)}}
}

// tabBar draws the tabs over each pane. The active tab is highlighted,
// and the note shown next to it is marked too.
func (m Model) tabBar() string {
	groups := m.tabGroups()
	var bars []string
	for i, g := range groups {
		if i > 0 {
			bars = append(bars, styles.separator.Render("│"))
		}
		bars = append(bars, pad(m.drawTabs(g), g.width))
	}
	return strings.Join(bars, "")
}

func (m Model) drawTabs(g tabGroup) string {
	spans, moreLeft, moreRight := m.tabSpans(g.width, g.from, g.to, g.tab)
	beside := -1
	if len(m.panes()) > 1 {
		beside = m.tabWith(m.splitWith)
	}
	var b strings.Builder
	if moreLeft {
		b.WriteString(styles.faint.Render("‹"))
	}
	for k, sp := range spans {
		if k > 0 {
			b.WriteString(styles.separator.Render("│"))
		}
		switch {
		case sp.tab == m.active && m.focus == focusEditor:
			b.WriteString(styles.tabActive.Render(sp.label))
		case sp.tab == m.active:
			b.WriteString(styles.treeCursorBlurred.Render(sp.label))
		case sp.tab == beside:
			b.WriteString(styles.tabBeside.Render(sp.label))
		default:
			b.WriteString(styles.tab.Render(sp.label))
		}
	}
	if moreRight {
		b.WriteString(styles.faint.Render("›"))
	}
	return truncateStyled(b.String(), g.width)
}

func truncateStyled(s string, width int) string {
	return lipgloss.NewStyle().MaxWidth(width).Render(s)
}
