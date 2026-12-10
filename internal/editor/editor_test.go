package editor

import (
	"strings"
	"testing"
)

func newEditor(text string, width, height int) *Editor {
	e := New()
	e.SetText(text)
	e.SetSize(width, height)
	e.Focus()
	return e
}

// shown is the plain text a line shows as live preview.
func shown(line string) string {
	var b strings.Builder
	for _, c := range previewLine([]rune(line), kindText, 20) {
		b.WriteString(c.text)
	}
	return b.String()
}

func TestTextRoundTripKeepsTabs(t *testing.T) {
	in := "# Title\n\n\tindented with a tab\n- item\n"
	e := newEditor(in, 40, 10)
	if got := e.Text(); got != in {
		t.Errorf("Text = %q, want %q", got, in)
	}
}

func TestInsertAndNewline(t *testing.T) {
	e := newEditor("", 40, 10)
	e.Insert("hello")
	e.Insert("\n")
	e.Insert("world")
	if got := e.Text(); got != "hello\nworld" {
		t.Errorf("Text = %q", got)
	}
	if e.Cursor() != (Pos{1, 5}) {
		t.Errorf("cursor = %v", e.Cursor())
	}
	e.Left(false)
	e.Left(false)
	e.Insert("\n")
	if got := e.Text(); got != "hello\nwor\nld" {
		t.Errorf("split line: Text = %q", got)
	}
}

func TestPasteMultipleLines(t *testing.T) {
	e := newEditor("ab", 40, 10)
	e.Right(false)
	e.Insert("1\r\n2\r\n3")
	if got := e.Text(); got != "a1\n2\n3b" {
		t.Errorf("Text = %q", got)
	}
	if e.Cursor() != (Pos{2, 1}) {
		t.Errorf("cursor = %v", e.Cursor())
	}
}

func TestBackspaceAndDelete(t *testing.T) {
	e := newEditor("ab\ncd", 40, 10)
	e.Down(false)
	e.Home(false)
	e.Backspace() // joins lines
	if got := e.Text(); got != "abcd" || e.Cursor() != (Pos{0, 2}) {
		t.Fatalf("join: %q at %v", got, e.Cursor())
	}
	e.Backspace()
	e.Delete()
	if got := e.Text(); got != "ad" {
		t.Errorf("Text = %q, want ad", got)
	}
	e.End(false)
	e.Delete() // nothing after the last character
	e.Home(false)
	e.Backspace() // nothing before the first
	if got := e.Text(); got != "ad" {
		t.Errorf("Text = %q, want ad", got)
	}
}

func TestDeleteAtLineEndJoinsNextLine(t *testing.T) {
	e := newEditor("ab\ncd", 40, 10)
	e.End(false)
	e.Delete()
	if got := e.Text(); got != "abcd" {
		t.Errorf("Text = %q", got)
	}
}

func TestSelection(t *testing.T) {
	e := newEditor("hello world\nsecond line", 40, 10)
	for i := 0; i < 6; i++ {
		e.Right(false)
	}
	e.End(true)
	if got := e.SelectedText(); got != "world" {
		t.Errorf("SelectedText = %q", got)
	}
	e.Down(true)
	if got := e.SelectedText(); got != "world\nsecond line" {
		t.Errorf("SelectedText over lines = %q", got)
	}
	e.Insert("X")
	if got := e.Text(); got != "hello X" {
		t.Errorf("typing should replace the selection: %q", got)
	}
	if e.HasSelection() {
		t.Error("selection should be gone after typing")
	}
}

func TestSelectBackwardsAndCollapse(t *testing.T) {
	e := newEditor("abcdef", 40, 10)
	e.End(false)
	e.Left(true)
	e.Left(true)
	if got := e.SelectedText(); got != "ef" {
		t.Errorf("SelectedText = %q", got)
	}
	e.Left(false) // collapses to the start of the selection
	if e.HasSelection() || e.Cursor() != (Pos{0, 4}) {
		t.Errorf("cursor = %v, selection = %v", e.Cursor(), e.HasSelection())
	}
}

func TestSelectAllAndReplace(t *testing.T) {
	e := newEditor("one\ntwo\nthree", 40, 10)
	e.SelectAll()
	if got := e.SelectedText(); got != "one\ntwo\nthree" {
		t.Errorf("SelectedText = %q", got)
	}
	e.Backspace()
	if got := e.Text(); got != "" {
		t.Errorf("Text = %q", got)
	}
	e.SelectAll()
	e.Delete()
	e.Insert("\n")
	if got := e.Text(); got != "\n" {
		t.Errorf("Text = %q", got)
	}
}

func TestWrapBreaksAfterSpaces(t *testing.T) {
	rows := wrap(rawCells([]rune("aaa bbb ccc"), kindText), 9) // 8 usable columns
	var got []string
	for _, r := range rows {
		var b strings.Builder
		for _, c := range r {
			b.WriteString(c.text)
		}
		got = append(got, b.String())
	}
	if strings.Join(got, "|") != "aaa bbb |ccc" {
		t.Errorf("rows = %q", got)
	}
	if long := wrap(rawCells([]rune("abcdefghij"), kindText), 5); len(long) != 3 {
		t.Errorf("a long word should be cut: %d rows", len(long))
	}
}

func TestUpDownFollowWrappedRows(t *testing.T) {
	// Width 9 leaves 8 columns: "aaa bbb " | "ccc".
	e := newEditor("aaa bbb ccc\nxy", 9, 10)
	e.Down(false)
	if e.Cursor() != (Pos{0, 8}) {
		t.Fatalf("down into the wrapped row: cursor = %v", e.Cursor())
	}
	e.Down(false)
	if e.Cursor() != (Pos{1, 0}) {
		t.Fatalf("down to next line: cursor = %v", e.Cursor())
	}
	e.Up(false)
	e.Up(false)
	if e.Cursor() != (Pos{0, 0}) {
		t.Errorf("back up: cursor = %v", e.Cursor())
	}
	e.End(false)
	e.Down(false)
	if e.Cursor() != (Pos{1, 2}) {
		t.Errorf("down from a long column stops at the line end: %v", e.Cursor())
	}
}

func TestUpDownKeepColumn(t *testing.T) {
	e := newEditor("abcdef\nab\nabcdef", 40, 10)
	for i := 0; i < 5; i++ {
		e.Right(false)
	}
	e.Down(false)
	e.Down(false)
	if e.Cursor() != (Pos{2, 5}) {
		t.Errorf("cursor = %v, want column kept through a short line", e.Cursor())
	}
}

func TestScrollKeepsCursorVisible(t *testing.T) {
	var lines []string
	for i := 0; i < 50; i++ {
		lines = append(lines, "line")
	}
	e := newEditor(strings.Join(lines, "\n"), 20, 10)
	for i := 0; i < 30; i++ {
		e.Down(false)
	}
	_, _, y, ok := e.View()
	if !ok || y != 9 {
		t.Errorf("cursor row = %d (shown %v), want last row 9", y, ok)
	}
	e.PageUp(false)
	_, _, y, _ = e.View()
	if e.Cursor().Line != 21 || y != 0 {
		t.Errorf("after page up: line %d at row %d", e.Cursor().Line, y)
	}
	e.PageDown(false)
	if e.Cursor().Line != 30 {
		t.Errorf("after page down: line %d", e.Cursor().Line)
	}
}

func TestViewHeightAndCursorPosition(t *testing.T) {
	e := newEditor("# Title\n**bold** text", 30, 5)
	e.Down(false)
	e.End(false)
	content, x, y, ok := e.View()
	if n := strings.Count(content, "\n") + 1; n != 5 {
		t.Errorf("view has %d rows, want 5", n)
	}
	if !ok || y != 1 || x != len("**bold** text") {
		t.Errorf("cursor at %d,%d (%v)", x, y, ok)
	}
}

func TestCursorLineShowsRawMarkdown(t *testing.T) {
	e := newEditor("# Title\n**bold**", 30, 5)
	text := func(i int) string {
		var b strings.Builder
		for _, c := range e.cells(i) {
			b.WriteString(c.text)
		}
		return b.String()
	}
	if text(0) != "# Title" || text(1) != "bold" {
		t.Errorf("cursor on line 0: %q / %q", text(0), text(1))
	}
	e.Down(false)
	if text(0) != "Title" || text(1) != "**bold**" {
		t.Errorf("cursor on line 1: %q / %q", text(0), text(1))
	}
	e.Blur()
	if text(1) != "bold" {
		t.Error("without focus every line should be live preview")
	}
}

func TestPreview(t *testing.T) {
	cases := map[string]string{
		"# Title":                     "Title",
		"###### Small":                "Small",
		"#NoSpace":                    "#NoSpace",
		"**bold** and *italic*":       "bold and italic",
		"***both*** _under_":          "both under",
		"snake_case_name":             "snake_case_name",
		"~~gone~~ ==marked==":         "gone marked",
		"`code` here":                 "code here",
		"``a ` b``":                   "a ` b",
		"[text](https://x.y)":         "text",
		"[[Note]] and [[Note|alias]]": "Note and alias",
		"- item":                      "• item",
		"* item":                      "• item",
		"  - nested":                  "  • nested",
		"- [ ] todo":                  "☐ todo",
		"- [x] done":                  "☑ done",
		"1. first":                    "1. first",
		"> quote":                     "│ quote",
		"> > nested":                  "│ │ nested",
		"> - list in quote":           "│ • list in quote",
		`\*not italic\*`:              "*not italic*",
		"**unclosed":                  "**unclosed",
		"2 * 3 * 4":                   "2 * 3 * 4",
		"a ** b":                      "a ** b",
	}
	for in, want := range cases {
		if got := shown(in); got != want {
			t.Errorf("preview %q = %q, want %q", in, got, want)
		}
	}
	if got := shown("---"); got != strings.Repeat("─", 19) {
		t.Errorf("rule = %q", got)
	}
}

func TestPreviewStyles(t *testing.T) {
	cells := previewLine([]rune("a **b** `c`"), kindText, 40)
	style := map[string]Style{}
	for _, c := range cells {
		style[c.text] = c.style
	}
	if !style["b"].Bold || style["a"].Bold {
		t.Error("only b should be bold")
	}
	if style["c"].BG != codeBG {
		t.Error("inline code should have a background")
	}
	// Raw positions point back at the source characters.
	for _, c := range cells {
		if c.text == "b" && c.raw != 4 {
			t.Errorf("b raw = %d, want 4", c.raw)
		}
	}
}

func TestBlockKinds(t *testing.T) {
	e := newEditor("---\ntags: x\n---\ntext\n```go\ncode **x**\n```\nafter", 40, 20)
	want := []lineKind{kindFrontmatter, kindFrontmatter, kindFrontmatter, kindText, kindFence, kindCode, kindFence, kindText}
	got := e.lineKinds()
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d kind = %d, want %d", i, got[i], want[i])
		}
	}
	// Code isn't styled as markdown.
	var b strings.Builder
	for _, c := range previewLine([]rune("code **x**"), kindCode, 40) {
		b.WriteString(c.text)
	}
	if b.String() != "code **x**" {
		t.Errorf("code line = %q", b.String())
	}
	// Typing a fence turns the following lines into code.
	e2 := newEditor("a\nb", 40, 10)
	e2.Insert("```\n")
	if e2.lineKinds()[1] != kindCode {
		t.Error("kinds should update after an edit")
	}
}

func TestSelectRange(t *testing.T) {
	var lines []string
	for i := 0; i < 40; i++ {
		lines = append(lines, "line")
	}
	lines[30] = "find the word here"
	e := newEditor(strings.Join(lines, "\n"), 40, 10)
	e.Select(Pos{30, 9}, Pos{30, 13})
	if got := e.SelectedText(); got != "word" {
		t.Errorf("selected %q", got)
	}
	if _, _, y, ok := e.View(); !ok || y > 9 {
		t.Errorf("selected line should be scrolled into view, row %d", y)
	}
	e.Select(Pos{99, 99}, Pos{99, 99})
	if e.Cursor() != (Pos{39, 4}) || e.HasSelection() {
		t.Errorf("out of range: %v", e.Cursor())
	}
}

func TestDocStartAndEnd(t *testing.T) {
	e := newEditor("one\ntwo\nthree", 20, 2)
	e.DocEnd(false)
	if e.Cursor() != (Pos{2, 5}) {
		t.Errorf("DocEnd: %v", e.Cursor())
	}
	if _, _, y, ok := e.View(); !ok || y != 1 {
		t.Errorf("cursor row %d (%v), want it scrolled into view", y, ok)
	}
	e.DocStart(true)
	if e.Cursor() != (Pos{}) || e.SelectedText() != "one\ntwo\nthree" {
		t.Errorf("DocStart with select: %v %q", e.Cursor(), e.SelectedText())
	}
}
