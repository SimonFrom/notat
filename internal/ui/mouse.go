package ui

import (
	tea "charm.land/bubbletea/v2"
)

const wheelRows = 3

// updateMouse handles clicks, drags and the wheel on the main screen.
// While a dialog is open the mouse does nothing.
func (m *Model) updateMouse(msg tea.MouseMsg) tea.Cmd {
	if m.screen != screenMain || m.prompt != nil || m.switcher != nil ||
		m.mover != nil || m.help != nil || m.cheat != nil || m.finder != nil || m.picker != nil {
		m.dragging = false
		return nil
	}
	mouse := msg.Mouse()
	switch msg.(type) {
	case tea.MouseWheelMsg:
		dir := 0
		switch mouse.Button {
		case tea.MouseWheelUp:
			dir = -1
		case tea.MouseWheelDown:
			dir = 1
		}
		return m.wheel(mouse.X, mouse.Y, dir)
	case tea.MouseClickMsg:
		if mouse.Button != tea.MouseLeft {
			return nil
		}
		m.message = ""
		m.complete = nil
		return m.click(mouse.X, mouse.Y, mouse.Mod.Contains(tea.ModShift))
	case tea.MouseMotionMsg:
		if m.dragging && mouse.Button == tea.MouseLeft {
			m.dragTo(mouse.X, mouse.Y)
		}
	case tea.MouseReleaseMsg:
		m.dragging = false
	}
	return nil
}

// inTree reports whether column x is in the file tree.
func (m *Model) inTree(x int) bool {
	tw := m.treeSize()
	return tw > 0 && x < tw
}

// paneAt returns the pane at column x, if any.
func (m *Model) paneAt(x int) (pane, bool) {
	if m.openPath == "" {
		return pane{}, false
	}
	for _, p := range m.panes() {
		if x >= p.x && x < p.x+p.width {
			return p, true
		}
	}
	return pane{}, false
}

func (m *Model) click(x, y int, shift bool) tea.Cmd {
	switch {
	case m.inTree(x):
		return m.clickTree(y)
	case m.tabBarHeight() > 0 && y == 0:
		for _, g := range m.tabGroups() {
			spans, _, _ := m.tabSpans(g.width, g.from, g.to, g.tab)
			for _, sp := range spans {
				if x-g.x >= sp.x && x-g.x < sp.x+sp.width {
					return m.switchTab(sp.tab)
				}
			}
		}
		return nil
	}
	p, ok := m.paneAt(x)
	if !ok || y >= m.bodyHeight() {
		return nil
	}
	var cmd tea.Cmd
	if p.tab != m.active || m.focus != focusEditor {
		cmd = m.switchTab(p.tab)
	}
	m.editor.MoveTo(m.editor.PosAt(x-p.x-1, y-m.tabBarHeight()), shift)
	m.dragging = true
	return cmd
}

// dragTo extends the selection to the point under the mouse, in the
// active note.
func (m *Model) dragTo(x, y int) {
	for _, p := range m.panes() {
		if p.editor != m.editor {
			continue
		}
		_, h := m.editorSize()
		tx := min(max(0, x-p.x-1), p.width-1)
		ty := min(max(0, y-m.tabBarHeight()), h-m.tabBarHeight()-1)
		m.editor.MoveTo(m.editor.PosAt(tx, ty), true)
	}
}

// clickTree selects the row under the mouse: notes open, folders fold.
func (m *Model) clickTree(y int) tea.Cmd {
	t := m.tree
	i := t.offset + y - 2 // name of the folder and a blank line first
	if y < 2 || i >= len(t.rows) {
		return nil
	}
	if m.focus == focusEditor && !m.leaveNote() {
		return nil
	}
	m.focus = focusTree
	m.editor.Blur()
	t.cursor = i
	n := t.selected()
	if n.IsDir {
		t.toggle()
		return nil
	}
	return m.openNote(n.Path)
}

// wheel scrolls the note or file tree under the mouse.
func (m *Model) wheel(x, y, dir int) tea.Cmd {
	if dir == 0 {
		return nil
	}
	if m.inTree(x) {
		m.tree.scroll(dir * wheelRows)
		return nil
	}
	if p, ok := m.paneAt(x); ok && y >= m.tabBarHeight() {
		p.editor.ScrollBy(dir * wheelRows)
	}
	return nil
}
