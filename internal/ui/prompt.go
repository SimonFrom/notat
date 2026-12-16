package ui

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

// prompt is a question shown above the status bar: either a yes/no
// question or a text field.
type prompt struct {
	text string
	hint string

	hasInput bool
	input    textinput.Model
	onInput  func(m *Model, value string) tea.Cmd

	onYes func(m *Model) tea.Cmd
	onNo  func(m *Model) tea.Cmd // nil: "n" cancels

	onCancel func(m *Model) tea.Cmd // run on Esc, if set
}

// askName shows a text field prefilled with value and calls onInput with the
// entered text.
func (m *Model) askName(text, value string, onInput func(m *Model, value string) tea.Cmd) {
	in := textinput.New()
	in.Prompt = " "
	in.SetValue(value)
	in.CursorEnd()
	in.Focus()
	in.SetWidth(max(10, m.width-len(text)-20))
	m.prompt = &prompt{text: text, hint: "[enter] ok  [esc] cancel", hasInput: true, input: in, onInput: onInput}
}

func (m *Model) updatePrompt(msg tea.KeyPressMsg) tea.Cmd {
	p := m.prompt
	key := msg.String()
	if key == "esc" {
		m.prompt = nil
		if p.onCancel != nil {
			return p.onCancel(m)
		}
		return nil
	}
	if p.hasInput {
		if key == "enter" {
			m.prompt = nil
			return p.onInput(m, p.input.Value())
		}
		var cmd tea.Cmd
		p.input, cmd = p.input.Update(msg)
		return cmd
	}
	switch key {
	case "y", "Y":
		m.prompt = nil
		return p.onYes(m)
	case "n", "N":
		m.prompt = nil
		if p.onNo != nil {
			return p.onNo(m)
		}
	}
	return nil
}

func (p *prompt) view(width int) string {
	line := styles.prompt.Render(" " + p.text)
	if p.hasInput {
		line += inputView(p.input)
	}
	return line + "  " + styles.faint.Render(p.hint)
}
