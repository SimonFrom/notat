package ui

import (
	"strings"
	"testing"
)

func TestCheatsheet(t *testing.T) {
	m, _ := setUp(t)
	m, _ = press(t, m, "f2")
	if m.cheat == nil {
		t.Fatal("F2 should open the cheatsheet")
	}
	if !strings.Contains(m.cheatsheetView(), "Markdown cheatsheet") {
		t.Error("cheatsheet not drawn")
	}
	names := map[string]bool{}
	for _, r := range m.cheatRows() {
		names[r.name] = true
	}
	for _, it := range mdItems {
		if !names[it.name] {
			t.Errorf("cheatsheet is missing %q", it.name)
		}
	}
	m, _ = press(t, m, "f2")
	if m.cheat != nil {
		t.Fatal("F2 should close the cheatsheet")
	}

	// Opens from the editor too, and Esc closes it.
	m, _ = press(t, m, "f", "n", "enter", "f2")
	if m.cheat == nil {
		t.Fatal("F2 should open the cheatsheet from the editor")
	}
	if m.View().Cursor != nil {
		t.Error("no editor cursor while the cheatsheet is open")
	}
	m, _ = press(t, m, "esc")
	if m.cheat != nil {
		t.Fatal("Esc should close the cheatsheet")
	}
	if m.editor.Text() != "" {
		t.Errorf("keys reached the editor: %q", m.editor.Text())
	}
}

func TestCheatsheetSearch(t *testing.T) {
	m, _ := setUp(t)
	m, _ = press(t, m, "f2", "~~")
	rows := m.cheatRows()
	if len(rows) != 1 || rows[0].name != "Strikethrough" {
		t.Errorf("search ~~: %+v", rows)
	}
	m, _ = press(t, m, "backspace", "backspace", "checkbox")
	if rows := m.cheatRows(); len(rows) != 2 {
		t.Errorf("search checkbox: %d rows", len(rows))
	}
}
