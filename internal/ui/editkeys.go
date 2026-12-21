package ui

import (
	"errors"

	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/clipboard"
	"github.com/SimonFrom/notat/internal/keymap"
)

// updateEditor handles a key press while the editor has focus. action is
// the keybind the key matched, if any.
func (m *Model) updateEditor(msg tea.KeyPressMsg, action keymap.Action) tea.Cmd {
	if m.complete != nil && m.updateComplete(msg) {
		return nil
	}
	edits := m.editor.Edits()
	cmd := m.editKey(msg, action)
	m.updateCompletion(m.editor.Edits() != edits)
	return cmd
}

func (m *Model) editKey(msg tea.KeyPressMsg, action keymap.Action) tea.Cmd {
	e := m.editor

	// Shift plus a movement keybind selects, e.g. Ctrl+Shift+Left.
	sel := false
	if key := msg.String(); action == "" && strings.Contains(key, "shift+") {
		switch a := m.keys.Match(keymap.Editor, strings.Replace(key, "shift+", "", 1)); a {
		case keymap.WordLeft, keymap.WordRight, keymap.JumpUp, keymap.JumpDown, keymap.DocStart, keymap.DocEnd:
			action, sel = a, true
		}
	}

	switch action {
	case keymap.MoveLineUp, keymap.MoveLineDown:
		dir := 1
		if action == keymap.MoveLineUp {
			dir = -1
		}
		e.MoveLines(dir)
		return nil
	case keymap.CursorAbove:
		if !e.AddCursorAbove() {
			m.info("No line above")
		}
		return nil
	case keymap.CursorBelow:
		if !e.AddCursorBelow() {
			m.info("No line below")
		}
		return nil
	case keymap.Undo:
		if !e.Undo() {
			m.info("Nothing to undo")
		}
		return nil
	case keymap.Redo:
		if !e.Redo() {
			m.info("Nothing to redo")
		}
		return nil
	case keymap.SelectAll:
		e.SelectAll()
		return nil
	case keymap.Copy:
		return m.copySelection()
	case keymap.WordLeft:
		e.WordLeft(sel)
		return nil
	case keymap.WordRight:
		e.WordRight(sel)
		return nil
	case keymap.JumpUp:
		e.JumpUp(sel)
		return nil
	case keymap.JumpDown:
		e.JumpDown(sel)
		return nil
	case keymap.DocStart:
		e.DocStart(sel)
		return nil
	case keymap.DocEnd:
		e.DocEnd(sel)
		return nil
	case keymap.DeleteWord:
		e.DeleteWord()
		return nil
	case keymap.FollowLink:
		return m.followLink()
	}

	switch msg.String() {
	case "esc":
		e.SingleCursor()
	case "enter":
		e.Newline()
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
		m.updateCompletion(true)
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
