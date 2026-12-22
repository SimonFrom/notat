package editor

import (
	"strings"
	"testing"

	"github.com/SimonFrom/notat/internal/theme"
)

// spellEditor is an editor where every "xx…" word is misspelled.
func spellEditor(text string) *Editor {
	e := newEditor(text, 40, 10)
	e.Misspelled = func(line []rune) [][2]int {
		var out [][2]int
		for i := 0; i < len(line); i++ {
			start := i
			for i < len(line) && isWordRune(line[i]) {
				i++
			}
			if strings.HasPrefix(string(line[start:i]), "xx") {
				out = append(out, [2]int{start, i})
			}
		}
		return out
	}
	e.Focus()
	return e
}

// marked returns the underlined text on each line as it's drawn.
func marked(e *Editor) string {
	var out []string
	for i := range e.lines {
		rows := e.rows(i)
		e.markMisspelled(i, rows)
		for _, row := range rows {
			word := ""
			for _, c := range append(row, cell{}) {
				if c.style.Misspelled {
					word += c.text
				} else if word != "" {
					out, word = append(out, word), ""
				}
			}
		}
	}
	return strings.Join(out, " ")
}

func TestMarksMisspelledWords(t *testing.T) {
	e := spellEditor("ok xxa ok\n# xxb\n**xxc** ok\n```\nxxcode\n```\n```blue xxtitle\nxxd\n```")
	if got := marked(e); got != "xxa xxb xxc xxd" {
		t.Errorf("marked %q", got)
	}
	e = spellEditor("---\ntags: xxa\n---\nxxb")
	if got := marked(e); got != "xxb" {
		t.Errorf("frontmatter: marked %q", got)
	}
	e.Misspelled = nil
	if got := marked(e); got != "" {
		t.Errorf("turned off: marked %q", got)
	}
}

func TestMarkIsAWavyLineInTheWordsOwnColour(t *testing.T) {
	useNord(t)
	e := spellEditor("ok\nxxa ok")
	out, _, _, _ := e.View()
	if !strings.Contains(out, "4:3") {
		t.Errorf("no wavy underline: %q", out)
	}
	if !strings.Contains(out, "58;2;") {
		t.Errorf("no underline colour: %q", out)
	}
	line := strings.Split(out, "\n")[1]
	if strings.Contains(line, "38;2;191;97;106") { // nord's red
		t.Errorf("the text should keep its colour: %q", line)
	}
}

func TestWordBeingTypedIsNotMarked(t *testing.T) {
	e := spellEditor("")
	for _, r := range "xxa" {
		e.Insert(string(r))
		if got := marked(e); got != "" {
			t.Fatalf("marked %q while typing", got)
		}
	}
	e.Left(false) // still in the word
	if got := marked(e); got != "" {
		t.Errorf("marked %q before the cursor left the word", got)
	}
	e.Right(false)
	e.Insert(" ")
	if got := marked(e); got != "xxa" {
		t.Errorf("marked %q after a space", got)
	}
	// Going back without typing leaves it marked.
	e.Left(false)
	if got := marked(e); got != "xxa" {
		t.Errorf("marked %q after going back", got)
	}
	// So does leaving with the arrows or for the file tree.
	e = spellEditor("ok\n")
	e.DocEnd(false)
	e.Insert("xxb")
	e.Up(false)
	if got := marked(e); got != "xxb" {
		t.Errorf("marked %q after moving up", got)
	}
	e.Down(false)
	e.End(false)
	e.Insert("c")
	e.Blur()
	if got := marked(e); got != "xxbc" {
		t.Errorf("marked %q without focus", got)
	}
}

func TestMisspelledAtCursorAndReplace(t *testing.T) {
	e := spellEditor("ok xxa ok")
	if _, _, ok := e.MisspelledAtCursor(); ok {
		t.Error("the cursor isn't on a misspelled word")
	}
	for col := 3; col <= 6; col++ {
		e.MoveTo(Pos{0, col}, false)
		if w, start, ok := e.MisspelledAtCursor(); !ok || w != "xxa" || start != (Pos{0, 3}) {
			t.Errorf("col %d: %q %v %v", col, w, start, ok)
		}
	}
	e.MoveTo(Pos{0, 4}, true)
	if _, _, ok := e.MisspelledAtCursor(); ok {
		t.Error("not with a selection")
	}
	e.MoveTo(Pos{0, 4}, false)
	e.ReplaceWord(Pos{0, 3}, "xxa", "hej")
	if e.Text() != "ok hej ok" || e.Cursor() != (Pos{0, 6}) {
		t.Errorf("text %q, cursor %v", e.Text(), e.Cursor())
	}
	e.Undo()
	if e.Text() != "ok xxa ok" {
		t.Errorf("undo: %q", e.Text())
	}
}

func TestMarkShowsInEveryTheme(t *testing.T) {
	t.Cleanup(func() {
		d, _ := theme.Load("", theme.Default)
		SetTheme(d)
	})
	for _, name := range theme.Names("") {
		th, err := theme.Load("", name)
		if err != nil {
			t.Fatal(err)
		}
		SetTheme(th)
		e := spellEditor("ok\nxxa\n# xxb\n```blue\nxxc\n```")
		out, _, _, _ := e.View()
		for _, i := range []int{1, 2, 4} {
			line := strings.Split(out, "\n")[i]
			if !strings.Contains(line, "4:3") || !strings.Contains(line, "58;") {
				t.Errorf("%s, line %d: no coloured wavy underline: %q", name, i, line)
			}
		}
	}
}
