package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/collection"
)

// tabPicker asks which tab to close when all maxTabs are open.
type tabPicker struct {
	cursor int
	then   func(*Model) tea.Cmd // opens the new note once a tab is closed
}

// withRoomForTab runs then if another tab fits, or else first asks which
// tab to close.
func (m *Model) withRoomForTab(then func(*Model) tea.Cmd) tea.Cmd {
	if len(m.tabs) < maxTabs {
		return then(m)
	}
	m.storeTab()
	m.tabPick = &tabPicker{cursor: m.active, then: then}
	return nil
}

func (m *Model) updateTabPicker(msg tea.KeyPressMsg) tea.Cmd {
	p := m.tabPick
	switch key := msg.String(); key {
	case "esc":
		m.tabPick = nil
	case "up":
		p.cursor = max(0, p.cursor-1)
	case "down":
		p.cursor = min(len(m.tabs)-1, p.cursor+1)
	case "enter":
		m.tabPick = nil
		if err := m.saveTab(p.cursor); err != nil {
			m.fail(err)
			return nil
		}
		m.removeTab(p.cursor)
		return p.then(m)
	default:
		if len(key) == 1 && key >= "1" && key <= "9" {
			if i := int(key[0] - '1'); i < len(m.tabs) {
				p.cursor = i
			}
		}
	}
	return nil
}

// saveTab saves tab i if it has unsaved changes.
func (m *Model) saveTab(i int) error {
	if i == m.active {
		if m.dirty() {
			return m.save()
		}
		return nil
	}
	m.storeTab()
	t := m.tabs[i]
	if !t.dirty() {
		return nil
	}
	text := t.editor.Text()
	m.diskSeq++
	if err := collection.SaveNote(t.path, text); err != nil {
		return err
	}
	m.tabs[i].saved = text
	m.noteSaved()
	return nil
}

func (m *Model) tabPickerView() string {
	p := m.tabPick
	w := max(30, min(60, m.width-8))
	lines := []string{styles.title.Render(fmt.Sprintf("%d tabs are open. Close one to open the note:", maxTabs)), ""}
	for i, t := range m.tabs {
		name := collection.DisplayName(filepath.Base(t.path))
		if t.dirty() {
			name += " ●"
		}
		line := pad(truncate(fmt.Sprintf(" %d  %s", i+1, name), w), w)
		if i == p.cursor {
			line = styles.popupSelected.Render(line)
		}
		lines = append(lines, line)
	}
	lines = append(lines, "", styles.faint.Render(truncate("↑↓ 1–9 pick · Enter save and close it · Esc cancel", w)))
	for i := range lines {
		lines[i] = pad(lines[i], w)
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.border.GetForeground()).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}
