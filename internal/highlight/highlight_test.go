package highlight

import (
	"strings"
	"testing"
)

// kinds returns the kind of the first rune of word on line n.
func kindAt(t *testing.T, got [][]Kind, code string, n int, word string) Kind {
	t.Helper()
	line := strings.Split(code, "\n")[n]
	i := strings.Index(line, word)
	if i < 0 {
		t.Fatalf("%q not on line %d", word, n)
	}
	return got[n][len([]rune(line[:i]))]
}

func TestLanguages(t *testing.T) {
	for _, lang := range []string{"cs", "CSharp", "c#", "rs", "rust", "ts", "typescript", "tsx"} {
		if !Supported(lang) {
			t.Errorf("%s should be supported", lang)
		}
	}
	for _, lang := range []string{"", "go", "python", "text"} {
		if Supported(lang) || Lines(lang, "x") != nil {
			t.Errorf("%q isn't part of step 15", lang)
		}
	}
}

func TestCSharp(t *testing.T) {
	code := "public class Hello {\n  // greet\n  string s = @\"two\nlines\";\n  int n = 42;\n}"
	got := Lines("cs", code)
	checks := []struct {
		line int
		word string
		want Kind
	}{
		{0, "public", Keyword}, {0, "Hello", Type}, {1, "// greet", Comment},
		{2, "@\"two", String}, {3, "lines", String}, // a verbatim string spans lines
		{4, "int", Type}, {4, "42", Number},
	}
	for _, c := range checks {
		if k := kindAt(t, got, code, c.line, c.word); k != c.want {
			t.Errorf("line %d %q = %d, want %d", c.line, c.word, k, c.want)
		}
	}
}

func TestRust(t *testing.T) {
	code := "fn main() {\n    /* block\n       comment */\n    let x = \"hi\";\n}"
	got := Lines("rust", code)
	for _, c := range []struct {
		line int
		word string
		want Kind
	}{{0, "fn", Keyword}, {0, "main", Function}, {2, "comment", Comment}, {3, "let", Keyword}, {3, "\"hi\"", String}} {
		if k := kindAt(t, got, code, c.line, c.word); k != c.want {
			t.Errorf("line %d %q = %d, want %d", c.line, c.word, k, c.want)
		}
	}
}

func TestTypeScript(t *testing.T) {
	code := "const s = `a\nb ${x}`;\nfunction f(): number { return 1; }"
	got := Lines("ts", code)
	for _, c := range []struct {
		line int
		word string
		want Kind
	}{{0, "const", Keyword}, {0, "`a", String}, {1, "b", String}, {2, "function", Keyword}, {2, "1", Number}} {
		if k := kindAt(t, got, code, c.line, c.word); k != c.want {
			t.Errorf("line %d %q = %d, want %d", c.line, c.word, k, c.want)
		}
	}
	if len(got) != 3 || len(got[1]) != len([]rune("b ${x}`;")) {
		t.Errorf("one kind per rune per line: %d lines", len(got))
	}
}

func TestUnicodeAndUnfinished(t *testing.T) {
	code := "let s = \"blåbær\"; // æøå\nlet t = \"not closed"
	got := Lines("rs", code)
	if k := kindAt(t, got, code, 0, "// æøå"); k != Comment {
		t.Errorf("comment after unicode = %d", k)
	}
	if len(got[0]) != len([]rune(strings.Split(code, "\n")[0])) {
		t.Error("kinds should count runes, not bytes")
	}
}
