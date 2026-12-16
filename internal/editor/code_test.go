package editor

import (
	"strings"
	"testing"

	"github.com/SimonFrom/notat/internal/highlight"
)

func codeColor(e *Editor, line, col int) string {
	rows := e.rows(line)
	e.colorCode(line, rows)
	for _, row := range rows {
		for _, c := range row {
			if c.raw == col {
				return c.style.FG
			}
		}
	}
	return "?"
}

func TestCodeBlocksAreColoured(t *testing.T) {
	text := "# Note\n```rust\nlet x = 1; // one\n```\n```\nlet y = 2;\n```\n```python\nlet z = 3\n```"
	e := newEditor(text, 60, 20)
	e.lineKinds()
	if got := codeColor(e, 2, 0); got != codeFG[highlight.Keyword] || got == "" {
		t.Errorf("let in rust = %q, want the keyword colour", got)
	}
	if got := codeColor(e, 2, 11); got != codeFG[highlight.Comment] {
		t.Errorf("comment = %q", got)
	}
	if got := codeColor(e, 5, 0); got != "" {
		t.Errorf("a block without a language stays plain, got %q", got)
	}
	if got := codeColor(e, 8, 0); got != "" {
		t.Errorf("other languages stay plain, got %q", got)
	}
	e.Focus()
	e.Select(Pos{2, 3}, Pos{2, 3}) // the cursor's line is coloured too
	if got := codeColor(e, 2, 0); got != codeFG[highlight.Keyword] {
		t.Errorf("cursor line = %q", got)
	}
}

func TestCodeColoursFollowEdits(t *testing.T) {
	e := newEditor("```ts\nx\n```\n```cs\nint a;\n```", 60, 20)
	if got := codeColor(e, 4, 0); got != codeFG[highlight.Type] {
		t.Errorf("int in C# = %q", got)
	}
	e.Select(Pos{1, 0}, Pos{1, 1})
	e.Insert("const")
	if got := codeColor(e, 1, 0); got != codeFG[highlight.Keyword] {
		t.Errorf("typed keyword = %q", got)
	}
	e.SetText("```rust\nunclosed /* comment")
	e.lineKinds()
	if got := codeColor(e, 1, 9); got != codeFG[highlight.Comment] {
		t.Errorf("an unclosed block runs to the end: %q", got)
	}
}

func TestLongBlockColoursAWindow(t *testing.T) {
	text := "```rust\n/* starts far above\n" + strings.Repeat("x\n", 300) + "*/ let a = 1;\n```"
	e := newEditor(text, 60, 20)
	e.lineKinds()
	if got := codeColor(e, 302, 3); got != codeFG[highlight.Keyword] {
		t.Errorf("let after the comment = %q", got)
	}
	if w := e.codeWin; w == nil || w.to-w.from > codeContext+codeAhead+20 {
		t.Errorf("only a window of the block should be lexed: %+v", w)
	}
	if got := codeColor(e, 2, 0); got != codeFG[highlight.Comment] {
		t.Errorf("near the top the comment is known: %q", got)
	}
}
