package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// spellNote opens a note with text and the spellchecker loaded.
func spellNote(t *testing.T, text string) Model {
	t.Helper()
	m, root := notesFolder(t, map[string]string{"n.md": text, "other.md": "husset"})
	m = send(t, m, m.loadSpelling()())
	return openIn(t, m, root, "n.md")
}

// rest lets the cursor's wait run out and the suggestions arrive.
func rest(t *testing.T, m Model) Model {
	t.Helper()
	next, cmd := m.Update(spellRested{m.spelling.rest})
	m = next.(Model)
	if cmd == nil {
		return m
	}
	next, _ = m.Update(cmd())
	return next.(Model)
}

func screenText(m Model) string { return stripANSI(m.View().Content) }

func TestSpellBoxOpensAfterResting(t *testing.T) {
	m := spellNote(t, "en hvofor her")
	m, cmd := press(t, m, "ctrl+right", "ctrl+right") // after hvofor
	if cmd == nil || m.spelling.box != nil {
		t.Fatal("the box should wait")
	}
	start := time.Now()
	if msg, ok := cmd().(spellRested); !ok || msg.rest != m.spelling.rest {
		t.Fatalf("want a wait for the cursor, got %v", msg)
	}
	if took := time.Since(start); took < 400*time.Millisecond || took > 900*time.Millisecond {
		t.Errorf("waited %v, want about half a second", took)
	}
	m = rest(t, m)
	if m.spelling.box == nil {
		t.Fatal("the box should be open")
	}
	out := screenText(m)
	for _, want := range []string{"hvorfor", "Ignore", "Alt+I"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q isn't on the screen:\n%s", want, out)
		}
	}
}

func TestSpellBoxDoesNotOpenWhenPassing(t *testing.T) {
	m := spellNote(t, "en hvofor her")
	m, _ = press(t, m, "ctrl+right", "ctrl+right")
	old := spellRested{m.spelling.rest}
	m, _ = press(t, m, "ctrl+right") // moved on before the wait ran out
	next, cmd := m.Update(old)
	if m = next.(Model); cmd != nil || m.spelling.box != nil {
		t.Error("an older wait shouldn't open the box")
	}
	if m = rest(t, m); m.spelling.box != nil {
		t.Error("no box on a correct word")
	}

	// Suggestions that arrive after the cursor has moved are dropped.
	m, _ = press(t, m, "ctrl+left", "ctrl+left")
	next, cmd = m.Update(spellRested{m.spelling.rest})
	if cmd == nil {
		t.Fatal("want suggestions")
	}
	m, _ = press(t, next.(Model), "home")
	next, _ = m.Update(cmd())
	if next.(Model).spelling.box != nil {
		t.Error("late suggestions shouldn't open the box")
	}
}

func TestSpellBoxNeverOpensWhileTyping(t *testing.T) {
	m := spellNote(t, "")
	for _, k := range strings.Split("en hvofor", "") {
		var cmd tea.Cmd
		m, cmd = press(t, m, k)
		if cmd != nil {
			t.Fatalf("typing %q started a wait", k)
		}
		if m = rest(t, m); m.spelling.box != nil {
			t.Fatalf("the box opened after typing %q", k)
		}
	}
	m, _ = press(t, m, "left") // still the word being typed
	if m = rest(t, m); m.spelling.box != nil {
		t.Error("the word isn't finished yet")
	}
}

func TestSpellBoxOpensOnClick(t *testing.T) {
	m := spellNote(t, "en hvofor her")
	x := m.panes()[0].x + 1 + 3 + 5 // borders, line number, inside hvofor
	next, cmd := m.Update(tea.MouseClickMsg{X: x, Y: 1, Button: tea.MouseLeft})
	if m = rest(t, next.(Model)); cmd == nil || m.spelling.box == nil {
		t.Errorf("a click on the word should open the box; cursor %v", m.editor.Cursor())
	}
}

func openSpellBox(t *testing.T, text string) Model {
	t.Helper()
	m, _ := press(t, spellNote(t, text), "ctrl+right")
	m = rest(t, m)
	if m.spelling.box == nil {
		t.Fatalf("no box for %q", text)
	}
	return m
}

func TestSpellBoxReplaces(t *testing.T) {
	m := openSpellBox(t, "Hvofor nu")
	m, _ = press(t, m, "enter")
	if m.editor.Text() != "Hvorfor nu" || m.spelling.box != nil {
		t.Fatalf("text %q, box %v", m.editor.Text(), m.spelling.box)
	}
	m, _ = press(t, m, "ctrl+z")
	if m.editor.Text() != "Hvofor nu" {
		t.Errorf("undo gave %q", m.editor.Text())
	}

	m = openSpellBox(t, "teh end")
	second := m.spelling.box.items[1]
	m, _ = press(t, m, "down", "enter")
	if m.editor.Text() != second+" end" {
		t.Errorf("text %q, want %q first", m.editor.Text(), second)
	}
	m = openSpellBox(t, "teh end")
	first := m.spelling.box.items[0]
	m, _ = press(t, m, "down", "up", "up", "enter")
	if m.editor.Text() != first+" end" {
		t.Errorf("text %q, want %q first", m.editor.Text(), first)
	}
}

func TestSpellBoxCloses(t *testing.T) {
	m := openSpellBox(t, "hvofor nu")
	m, _ = press(t, m, "left") // inside the word
	if m.spelling.box == nil {
		t.Error("the box should stay open inside the word")
	}
	m, _ = press(t, m, "ctrl+right", "right")
	if m.spelling.box != nil {
		t.Error("the box should close when the cursor leaves")
	}

	m = openSpellBox(t, "hvofor nu")
	m, _ = press(t, m, "i")
	if m.spelling.box != nil || m.editor.Text() != "hvofori nu" {
		t.Errorf("typing should close the box and go into the note: %q", m.editor.Text())
	}

	// Esc keeps it closed until the cursor has left the word.
	m = openSpellBox(t, "hvofor nu")
	m, _ = press(t, m, "esc", "left")
	if m = rest(t, m); m.spelling.box != nil {
		t.Error("Esc should keep the box closed in the word")
	}
	m, _ = press(t, m, "end", "home")
	if m = rest(t, m); m.spelling.box == nil {
		t.Error("the box should open again after leaving")
	}

	// Other keys do what they normally do.
	m, _ = press(t, m, "ctrl+s")
	if m.spelling.box != nil {
		t.Error("saving should close the box")
	}
	m = openSpellBox(t, "hvofor nu")
	m, _ = press(t, m, "f1")
	if m.help == nil || m.spelling.box != nil {
		t.Error("F1 should open the help and close the box")
	}
}

func TestSpellBoxIgnores(t *testing.T) {
	for name, keys := range map[string][]string{
		"alt+i": {"alt+i"},
		"row":   {"down", "down", "down", "down", "down", "down", "enter"},
	} {
		m := openSpellBox(t, "hvofor nu")
		m, _ = press(t, m, keys...)
		if m.spelling.box != nil || m.editor.Text() != "hvofor nu" {
			t.Fatalf("%s: box %v, text %q", name, m.spelling.box, m.editor.Text())
		}
		m, _ = press(t, m, "end")
		if strings.Contains(m.View().Content, "4:3") {
			t.Errorf("%s: the word is still marked", name)
		}
		text, _ := os.ReadFile(filepath.Join(filepath.Dir(m.configPath), "ignored.txt"))
		if string(text) != "hvofor\n" {
			t.Errorf("%s: ignored.txt = %q", name, text)
		}
		// After a restart.
		m = send(t, m, m.loadSpelling()())
		if strings.Contains(m.View().Content, "4:3") {
			t.Errorf("%s: marked again after a restart", name)
		}
	}
}

func TestSpellBoxShowsIgnoreError(t *testing.T) {
	m := openSpellBox(t, "hvofor nu")
	if err := os.Mkdir(filepath.Join(filepath.Dir(m.configPath), "ignored.txt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if m, _ = press(t, m, "alt+i"); !m.isError || m.message == "" {
		t.Errorf("message %q", m.message)
	}
}

func TestSpellBoxWithoutSuggestions(t *testing.T) {
	m := openSpellBox(t, "qqzzxxqq nu")
	if out := screenText(m); !strings.Contains(out, "No suggestions") {
		t.Errorf("screen:\n%s", out)
	}
	m, _ = press(t, m, "enter")
	if m.editor.Text() != "qqzzxxqq\n nu" {
		t.Errorf("Enter should make a new line: %q", m.editor.Text())
	}
	m = openSpellBox(t, "qqzzxxqq nu")
	m, _ = press(t, m, "down", "enter", "end")
	if m.editor.Text() != "qqzzxxqq nu" || strings.Contains(m.View().Content, "4:3") {
		t.Errorf("the word should be ignored: %q", m.editor.Text())
	}
}

func TestSpellcheckSetting(t *testing.T) {
	m, _ := withConfig(t, "spellcheck = false\n")
	if m.loadSpelling() != nil {
		t.Error("spellcheck = false should load nothing")
	}
	m = send(t, m, windowSize(100, 30))
	m = openIn(t, m, m.root, "n.md")
	m, _ = press(t, m, "husset ", "left")
	if m = rest(t, m); m.spelling.box != nil || strings.Contains(m.View().Content, "4:3") {
		t.Error("nothing should be marked")
	}

	m, _ = withConfig(t, "")
	m = send(t, m, windowSize(100, 30))
	m = openIn(t, m, m.root, "n.md") // opened before the dictionaries are ready
	m, _ = press(t, m, "husset ")
	if strings.Contains(m.View().Content, "4:3") {
		t.Error("nothing is marked before the dictionaries are loaded")
	}
	m = send(t, m, m.loadSpelling()())
	if !strings.Contains(m.View().Content, "4:3") {
		t.Error("the word should be marked by default")
	}
}

// BenchmarkTyping types and draws in the middle of a long note, with the
// spellchecker on and off.
func BenchmarkTyping(b *testing.B) {
	line := "Jeg skriver en lang note om cykelservice og programmeringssprog, med en stavefejll i hver linje og et link til [[Noten]].\n"
	for name, on := range map[string]bool{"on": true, "off": false} {
		b.Run(name, func(b *testing.B) {
			m := New(filepath.Join(b.TempDir(), "notat", "config.toml"))
			m.screen, m.treeHidden = screenMain, true
			m.addTab()
			m.openPath = "n.md"
			m.editor.SetText(strings.Repeat(line, 5000))
			m.setFocus(focusEditor)
			if on {
				m.spellingLoaded(m.loadSpelling()().(spellLoaded))
			}
			next, _ := m.Update(windowSize(120, 50))
			m = next.(Model)
			m.editor.MoveTo(editorPos(2500, 20), false)
			for i := 0; b.Loop(); i++ {
				r := rune('a' + i%26)
				if i%7 == 6 {
					r = ' '
				}
				next, _ := m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
				m = next.(Model)
				_ = m.View()
			}
		})
	}
}
