package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/editor"
	"github.com/SimonFrom/notat/internal/vault"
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
func (m *Model) useTab(i int) {
	m.active = i
	t := m.tabs[i]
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

// openNoteIn opens the note at path: in its tab if it's open already, in
// a new tab if newTab is set or no note is open, or else in the active
// tab, asking about unsaved changes first. place then moves the cursor.
func (m *Model) openNoteIn(path string, place func(*Model), newTab bool) tea.Cmd {
	if i := m.tabOf(path); i >= 0 {
		m.showTab(i)
		return m.loadNote(path, place)
	}
	if newTab || len(m.tabs) == 0 {
		m.addTab()
		cmd := m.loadNote(path, place)
		if m.openPath == "" { // couldn't be read
			m.removeTab(m.active)
		}
		return cmd
	}
	return m.guardUnsaved(func(m *Model) tea.Cmd { return m.loadNote(path, place) })
}

// switchTab goes to tab i, counted from 0.
func (m *Model) switchTab(i int) tea.Cmd {
	if i >= len(m.tabs) {
		m.info(fmt.Sprintf("There is no tab %d", i+1))
		return nil
	}
	m.showTab(i)
	return tea.Batch(m.setFocus(focusEditor), m.countBacklinks())
}

// closeTab closes the active tab, asking about unsaved changes first.
func (m *Model) closeTab() tea.Cmd {
	if len(m.tabs) == 0 {
		m.info("No tab to close")
		return nil
	}
	return m.guardUnsaved(func(m *Model) tea.Cmd {
		m.removeTab(m.active)
		if m.openPath == "" {
			return nil
		}
		return tea.Batch(m.setFocus(m.focus), m.countBacklinks())
	})
}

// removeTab closes tab i without asking. The tab to its left, or else the
// right, becomes active.
func (m *Model) removeTab(i int) {
	m.storeTab()
	m.tabs = append(m.tabs[:i], m.tabs[i+1:]...)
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
		if vault.IsInside(m.tabs[i].path, path) {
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
		if t.dirty() && vault.IsInside(t.path, path) {
			return true
		}
	}
	return false
}

// renamedTabs moves tabs of notes under oldPath to newPath.
func (m *Model) renamedTabs(oldPath, newPath string) {
	m.storeTab()
	for i, t := range m.tabs {
		if vault.IsInside(t.path, oldPath) {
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

// tabBar draws the tabs: number, name and ● when unsaved. If they don't
// fit, tabs far from the active one are left out.
func (m Model) tabBar(width int) string {
	m.storeTab()
	labels := make([]string, len(m.tabs))
	for i, t := range m.tabs {
		name := vault.DisplayName(filepath.Base(t.path))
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
	// Widen the window around the active tab while it fits.
	first, last := m.active, m.active
	used := lipgloss.Width(labels[m.active])
	for {
		grew := false
		if last+1 < len(labels) && used+lipgloss.Width(labels[last+1])+1 <= width-2 {
			last++
			used += lipgloss.Width(labels[last]) + 1
			grew = true
		}
		if first > 0 && used+lipgloss.Width(labels[first-1])+1 <= width-2 {
			first--
			used += lipgloss.Width(labels[first]) + 1
			grew = true
		}
		if !grew {
			break
		}
	}
	var b strings.Builder
	if first > 0 {
		b.WriteString(styles.faint.Render("‹"))
	}
	for i := first; i <= last; i++ {
		if i > first {
			b.WriteString(styles.separator.Render("│"))
		}
		switch {
		case i == m.active && m.focus == focusEditor:
			b.WriteString(styles.treeCursor.Render(labels[i]))
		case i == m.active:
			b.WriteString(styles.treeCursorBlurred.Render(labels[i]))
		default:
			b.WriteString(styles.faint.Render(labels[i]))
		}
	}
	if last < len(labels)-1 {
		b.WriteString(styles.faint.Render("›"))
	}
	return truncateStyled(b.String(), width)
}

func truncateStyled(s string, width int) string {
	return lipgloss.NewStyle().MaxWidth(width).Render(s)
}
