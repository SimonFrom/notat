package editor

import (
	"strings"
	"testing"
)

// shownText is the text of line i as drawn, and the style of its first cell.
func shownText(e *Editor, i int) (string, Style) {
	var b strings.Builder
	cells := e.cells(i)
	for _, c := range cells {
		b.WriteString(c.text)
	}
	if len(cells) == 0 {
		return "", Style{}
	}
	return b.String(), cells[0].style
}

func TestSectionKinds(t *testing.T) {
	text := "```blue Title\n**hi**\n```\n```rust\nlet x\n```\n```Gray\ngrey\n```\n```purple\nx\n```"
	e := newEditor(text, 60, 20)
	want := []lineKind{kindSectionFence, kindSection, kindSectionFence, kindFence, kindCode, kindFence,
		kindSectionFence, kindSection, kindSectionFence, kindFence, kindCode, kindFence}
	got := e.lineKinds()
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d kind = %d, want %d", i, got[i], want[i])
		}
	}
	if e.sections[1] != sectionOf("blue") || e.sections[7] != sectionOf("grey") || e.sections[4] != 0 {
		t.Errorf("sections = %v", e.sections)
	}
}

func TestSectionLooks(t *testing.T) {
	useNord(t)
	text := "intro\n```red  My title  \nSome **bold** and [[Note]]\n`code` here\n```\n```blue\nx\n```"
	e := newEditor(text, 60, 20)
	e.Blur()
	red := sectionStyles[sectionOf("red")]
	if red.BG == "" || red.FG == "" {
		t.Fatal("nord should colour red sections")
	}

	title, st := shownText(e, 1)
	if title != "My title" || !st.Bold || st.BG != red.BG || st.FG != red.FG {
		t.Errorf("title = %q %+v", title, st)
	}
	body, st := shownText(e, 2)
	if body != "Some bold and Note" || st.BG != red.BG || st.FG != red.FG {
		t.Errorf("body = %q %+v, want markdown on the section colour", body, st)
	}
	for _, c := range e.cells(2) {
		if c.text == "N" && (!c.style.Underline || c.style.FG != red.FG) {
			t.Errorf("wikilink = %+v, want underlined in the text colour", c.style)
		}
		if c.text == "b" && !c.style.Bold {
			t.Error("bold should stay bold")
		}
	}
	if _, st := shownText(e, 3); st.BG != codeBG {
		t.Error("inline code keeps its own background")
	}
	if closing, _ := shownText(e, 4); closing != "" {
		t.Errorf("closing fence shows %q", closing)
	}
	if title, _ := shownText(e, 5); title != "" {
		t.Errorf("no title should show nothing, got %q", title)
	}

	// The cursor's fence shows as typed, faint, on the section colour.
	e.Focus()
	e.MoveTo(Pos{1, 0}, false)
	raw, st := shownText(e, 1)
	if raw != "```red  My title  " || !st.Faint || st.BG != red.BG {
		t.Errorf("raw fence = %q %+v", raw, st)
	}

	// Rows are filled with the section colour to the edge.
	out, _, _, _ := e.View()
	lines := strings.Split(out, "\n")
	if !strings.Contains(lines[2], "48;2;104;70;81m") {
		t.Errorf("section row should have the red background: %q", lines[2])
	}
}

func TestSectionsActLikeText(t *testing.T) {
	e := newEditor("```blue\n- one\n[[Other]] and [[Note\n```", 60, 20)
	e.MoveTo(Pos{1, 5}, false)
	e.Newline()
	if got := e.Text(); !strings.Contains(got, "- one\n- ") {
		t.Errorf("lists should continue in sections: %q", got)
	}
	e.MoveTo(Pos{3, 3}, false)
	if l, ok := e.LinkAtCursor(); !ok || l.Target != "Other" {
		t.Errorf("link at cursor = %+v %v", l, ok)
	}
}

func TestCodeBlocksStayTheSame(t *testing.T) {
	e := newEditor("```rust\nlet x = 1;\n```", 60, 20)
	e.Blur()
	if _, st := shownText(e, 1); st.BG != codeBG {
		t.Errorf("code = %+v", st)
	}
	if e.sections[1] != 0 {
		t.Error("code blocks are no sections")
	}
}
