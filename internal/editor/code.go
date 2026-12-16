package editor

import (
	"strings"

	"github.com/SimonFrom/notat/internal/highlight"
)

// Code blocks are coloured while drawing, a window of lines at a time:
// Chroma takes about 0.1 ms a line, so colouring a whole long block on
// every key press would make typing lag.
const (
	codeContext = 50 // lines lexed above the first one drawn, for comments and strings that started there
	codeAhead   = 20 // lines lexed below the screen, so scrolling doesn't relex every row
)

// codeBlock is a fenced code block: its language and the lines between
// the fences.
type codeBlock struct {
	lang        string
	first, last int // inside the fences; last < first when empty
}

// codeWindow is the syntax colours of lines from..to of one block.
type codeWindow struct {
	block    codeBlock
	from, to int
	kinds    [][]highlight.Kind
}

// findCodeBlocks finds the fenced code blocks after the front matter, as
// lineKinds does. A block that is never closed runs to the end.
func (e *Editor) findCodeBlocks(start int) []codeBlock {
	var blocks []codeBlock
	var fence, lang string
	open := -1
	for i := start; i < len(e.lines); i++ {
		trimmed := strings.TrimLeft(string(e.lines[i]), " ")
		switch {
		case open < 0 && (strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")):
			open, fence, lang = i, trimmed[:3], ""
			if f := strings.Fields(strings.TrimLeft(trimmed, "`~")); len(f) > 0 {
				lang = f[0]
			}
		case open >= 0 && strings.HasPrefix(trimmed, fence):
			blocks = append(blocks, codeBlock{lang, open + 1, i - 1})
			open = -1
		}
	}
	if open >= 0 {
		blocks = append(blocks, codeBlock{lang, open + 1, len(e.lines) - 1})
	}
	return blocks
}

// codeKinds returns the syntax colours of line i, or nil if it isn't
// code in a known language.
func (e *Editor) codeKinds(i int) []highlight.Kind {
	e.lineKinds() // finds the blocks
	var block *codeBlock
	for j := range e.blocks {
		if b := &e.blocks[j]; i >= b.first && i <= b.last {
			block = b
			break
		}
	}
	if block == nil || !highlight.Supported(block.lang) {
		return nil
	}
	w := e.codeWin
	if w == nil || w.block != *block || i < w.from || i > w.to {
		w = &codeWindow{block: *block, from: max(block.first, i-codeContext), to: min(block.last, i+codeAhead+e.height)}
		var text strings.Builder
		for l := w.from; l <= w.to; l++ {
			if l > w.from {
				text.WriteByte('\n')
			}
			text.WriteString(string(e.lines[l]))
		}
		w.kinds = highlight.Lines(block.lang, text.String())
		e.codeWin = w
	}
	return w.kinds[i-w.from]
}

// colorCode gives the drawn rows of code line i their syntax colours.
func (e *Editor) colorCode(i int, rows [][]cell) {
	kinds := e.codeKinds(i)
	if kinds == nil {
		return
	}
	for _, row := range rows {
		for j := range row {
			if r := row[j].raw; r >= 0 && r < len(kinds) && kinds[r] != highlight.Plain {
				if fg := codeFG[kinds[r]]; fg != "" {
					row[j].style.FG = fg
				}
			}
		}
	}
}
