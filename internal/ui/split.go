package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/editor"
)

// pane is a note on screen: where it is and which tab it shows.
type pane struct {
	x, width int // screen columns, including the one column of padding
	tab      int
	editor   *editor.Editor
}

// tabWith returns the index of the tab using editor e, or -1.
func (m *Model) tabWith(e *editor.Editor) int {
	if e == nil {
		return -1
	}
	for i, t := range m.tabs {
		if t.editor == e {
			return i
		}
	}
	return -1
}

// splitFits reports whether the editor area is wide enough for two notes.
func (m *Model) splitFits() bool {
	ew, _ := m.editorSize()
	return ew >= 2*(m.cfg.PaneWidth()+1)+1
}

// panes returns the notes on screen, left to right. With side by side on
// and room for it, that's the active tab and the one it's split with.
func (m *Model) panes() []pane {
	ew, _ := m.editorSize()
	x := m.editorLeft() - 1
	other := m.tabWith(m.splitWith)
	if other < 0 || other == m.active || !m.splitFits() {
		return []pane{{x: x, width: ew, tab: m.active, editor: m.editor}}
	}
	left := pane{tab: m.active, editor: m.editor}
	right := pane{tab: other, editor: m.splitWith}
	if other < m.active {
		left, right = right, left
	}
	lw := (ew - 1) / 2
	left.x, left.width = x, lw
	right.x, right.width = x+lw+1, ew-lw-1
	return []pane{left, right}
}

// toggleSplit shows the active tab next to another one, or only the
// active one again.
func (m *Model) toggleSplit() {
	if m.splitWith != nil {
		m.splitWith = nil
		return
	}
	if len(m.tabs) < 2 {
		m.info("Open two notes to show them side by side")
		return
	}
	m.storeTab()
	other := m.tabWith(m.lastEditor)
	if other < 0 || other == m.active {
		other = m.active + 1
		if other >= len(m.tabs) {
			other = m.active - 1
		}
	}
	m.splitWith = m.tabs[other].editor
	m.splitWith.Blur()
	m.warnIfNarrow()
}

// openBeside opens the note at path next to the open note.
func (m *Model) openBeside(path string) tea.Cmd {
	if m.openPath == "" {
		return m.openNoteIn(path, nil)
	}
	beside := func(m *Model) tea.Cmd {
		before := m.editor
		cmd := m.openNoteIn(path, nil)
		if m.editor != before && m.tabWith(before) >= 0 {
			m.splitWith = before
			before.Blur()
			m.warnIfNarrow()
		}
		return cmd
	}
	if m.tabOf(path) >= 0 {
		return beside(m)
	}
	if !m.leaveNote() {
		return nil
	}
	return m.withRoomForTab(beside)
}

func (m *Model) warnIfNarrow() {
	if !m.splitFits() {
		m.info(fmt.Sprintf("Side by side needs %d columns for each note; showing one until the window is wider",
			m.cfg.PaneWidth()))
	}
}
