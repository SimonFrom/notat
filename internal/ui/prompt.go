package ui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// prompt is a question in a box in the centre of the screen: either a
// yes/no question or a text field.
type prompt struct {
	title   string // small label at the top of the border, if any
	text    string
	label   string // shown before the text field, if any
	hint    string
	problem string // why the last answer didn't work, shown before hint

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

// view draws the prompt as a box for the centre of the screen.
func (p *prompt) view(width int) string {
	w := max(30, min(70, width-8))
	lines := []string{styles.prompt.Width(w).Render(p.text), ""}
	if p.hasInput {
		label := ""
		if p.label != "" {
			label = styles.prompt.Render(p.label)
		}
		p.input.SetWidth(max(5, w-lipgloss.Width(label)-2))
		lines = append(lines, label+inputView(p.input), "")
	}
	if p.problem != "" {
		lines = append(lines, styles.errorMsg.Width(w).Render(p.problem), "")
	}
	lines = append(lines, styles.faint.Render(truncate(p.hint, w)))
	for i := range lines {
		lines[i] = pad(lines[i], w)
	}
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.border.GetForeground()).
		Padding(0, 1)
	if p.title == "" {
		return box.Render(strings.Join(lines, "\n"))
	}
	body := box.BorderTop(false).Render(strings.Join(lines, "\n"))
	return titledTop(p.title, w+2) + "\n" + body
}

// titledTop is the top border of a box that is inner columns wide, with
// title in the middle: ╭─── Copy ───╮.
func titledTop(title string, inner int) string {
	label := " " + truncate(title, max(1, inner-4)) + " "
	left := (inner - lipgloss.Width(label)) / 2
	right := inner - lipgloss.Width(label) - left
	border := lipgloss.NewStyle().Foreground(styles.border.GetForeground())
	return border.Render("╭"+strings.Repeat("─", left)) + styles.title.Render(label) +
		border.Render(strings.Repeat("─", right)+"╮")
}
