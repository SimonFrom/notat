package ui

import (
	"errors"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/clipboard"
)

// updateEditor handles a key press while the editor has focus.
func (m *Model) updateEditor(msg tea.KeyPressMsg) tea.Cmd {
	e := m.editor
	switch msg.String() {
	case "enter":
		e.Insert("\n")
	case "tab":
		e.Insert("\t")
	case "backspace":
		e.Backspace()
	case "delete":
		e.Delete()
	case "left", "shift+left":
		e.Left(msg.Mod.Contains(tea.ModShift))
	case "right", "shift+right":
		e.Right(msg.Mod.Contains(tea.ModShift))
	case "up", "shift+up":
		e.Up(msg.Mod.Contains(tea.ModShift))
	case "down", "shift+down":
		e.Down(msg.Mod.Contains(tea.ModShift))
	case "home", "shift+home":
		e.Home(msg.Mod.Contains(tea.ModShift))
	case "end", "shift+end":
		e.End(msg.Mod.Contains(tea.ModShift))
	case "pgup", "shift+pgup":
		e.PageUp(msg.Mod.Contains(tea.ModShift))
	case "pgdown", "shift+pgdown":
		e.PageDown(msg.Mod.Contains(tea.ModShift))
	case "ctrl+a":
		e.SelectAll()
	case "ctrl+z":
		if !e.Undo() {
			m.info("Nothing to undo")
		}
	case "ctrl+y", "ctrl+shift+z":
		if !e.Redo() {
			m.info("Nothing to redo")
		}
	case "ctrl+c":
		return m.copySelection()
	default:
		if msg.Text != "" && !msg.Mod.Contains(tea.ModCtrl) && !msg.Mod.Contains(tea.ModAlt) {
			e.Insert(msg.Text)
		}
	}
	return nil
}

// updateEditorMsg handles messages other than key presses for the editor.
func (m *Model) updateEditorMsg(msg tea.Msg) tea.Cmd {
	if paste, ok := msg.(tea.PasteMsg); ok {
		m.editor.Insert(paste.Content)
	}
	return nil
}

// copied reports the result of copySelection.
func (m *Model) copied(msg copyResult) tea.Cmd {
	switch {
	case errors.Is(msg.err, clipboard.ErrNoTool):
		// No clipboard tool: ask the terminal to copy instead.
		m.info("Copied")
		return tea.SetClipboard(msg.text)
	case msg.err != nil:
		m.fail(msg.err)
	default:
		m.info("Copied")
	}
	return nil
}

type copyResult struct {
	text string
	err  error
}

// copySelection copies the selected text to the system clipboard.
func (m *Model) copySelection() tea.Cmd {
	text := m.editor.SelectedText()
	if text == "" {
		m.info("Nothing selected")
		return nil
	}
	return func() tea.Msg {
		return copyResult{text: text, err: clipboard.Copy(text)}
	}
}
