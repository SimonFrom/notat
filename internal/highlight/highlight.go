// Package highlight colours code by language with Chroma. It only says
// what kind each character is; the editor turns kinds into theme colours.
package highlight

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// Kind is what a piece of code is.
type Kind uint8

const (
	Plain Kind = iota
	Keyword
	String
	Comment
	Number
	Type
	Function
	Operator
)

// languages maps the names allowed after ``` to Chroma's lexer names.
// Step 15 starts with C#, Rust and TypeScript.
var languages = map[string]string{
	"cs": "C#", "csharp": "C#", "c#": "C#",
	"rs": "Rust", "rust": "Rust",
	"ts": "TypeScript", "typescript": "TypeScript", "tsx": "TypeScript",
}

// Supported reports whether code in lang is highlighted. lang is the word
// after the opening fence, in any case.
func Supported(lang string) bool {
	_, ok := languages[strings.ToLower(lang)]
	return ok
}

// Lines returns the kind of every rune of code, one slice per line. Code
// spanning lines, like block comments, is coloured as a whole. It returns
// nil if lang isn't supported.
func Lines(lang, code string) [][]Kind {
	name, ok := languages[strings.ToLower(lang)]
	if !ok {
		return nil
	}
	lexer := lexers.Get(name)
	if lexer == nil {
		return nil
	}
	lines := strings.Split(code, "\n")
	out := make([][]Kind, len(lines))
	for i, l := range lines {
		out[i] = make([]Kind, len([]rune(l)))
	}
	it, err := chroma.Coalesce(lexer).Tokenise(&chroma.TokeniseOptions{State: "root", EnsureLF: false}, code)
	if err != nil {
		return out
	}
	line, col := 0, 0
	for tok := it(); tok != chroma.EOF; tok = it() {
		k := kindOf(tok.Type)
		for _, r := range tok.Value {
			if r == '\n' {
				line, col = line+1, 0
				continue
			}
			if line < len(out) && col < len(out[line]) {
				out[line][col] = k
			}
			col++
		}
	}
	return out
}

func kindOf(t chroma.TokenType) Kind {
	switch {
	case t == chroma.KeywordType, t == chroma.NameClass, t == chroma.NameBuiltin,
		t == chroma.NameNamespace:
		return Type
	case t.InCategory(chroma.Keyword):
		return Keyword
	case t.InSubCategory(chroma.LiteralString):
		return String
	case t.InCategory(chroma.Comment):
		return Comment
	case t.InSubCategory(chroma.LiteralNumber):
		return Number
	case t == chroma.NameFunction, t == chroma.NameFunctionMagic:
		return Function
	case t.InCategory(chroma.Operator):
		return Operator
	}
	return Plain
}
