package spell

import (
	"strings"
	"unicode"

	"github.com/SimonFrom/notat/internal/links"
)

// span is a range of characters in a line.
type span struct {
	start, end int
}

// isWordChar reports whether r can be anywhere in a word.
func isWordChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '_'
}

// isJoiner reports whether r can join two parts of a word.
func isJoiner(r rune) bool { return r == '\'' || r == '’' || r == '-' }

// words returns the words to check in line. Code, links, web addresses,
// paths, HTML tags and #tags are left out.
func words(line []rune) []span {
	skip := skipped(line)
	var out []span
	for i := 0; i < len(line); {
		if skip[i] || !isWordChar(line[i]) {
			i++
			continue
		}
		start := i
		for i < len(line) && !skip[i] && (isWordChar(line[i]) ||
			(isJoiner(line[i]) || line[i] == '.') && i+1 < len(line) && isWordChar(line[i+1]) && !skip[i+1]) {
			i++
		}
		// _ around a word is emphasis.
		w := span{start, i}
		for w.start < w.end && line[w.start] == '_' {
			w.start++
		}
		for w.end > w.start && line[w.end-1] == '_' {
			w.end--
		}
		if w.start < w.end {
			out = append(out, w)
		}
	}
	return out
}

// skipped marks the characters of line that aren't prose.
func skipped(line []rune) []bool {
	skip := make([]bool, len(line))
	mark := func(from, to int) {
		for i := from; i < min(to, len(line)); i++ {
			skip[i] = true
		}
	}
	for _, s := range links.Spans(string(line)) {
		mark(s[0], s[1])
	}
	for i := 0; i < len(line); i++ {
		if skip[i] {
			continue
		}
		switch r := line[i]; {
		case r == '<':
			// <b>, </b>, <!-- and <https://…>, but not a < b.
			if i+1 < len(line) && (unicode.IsLetter(line[i+1]) || line[i+1] == '/' || line[i+1] == '!') {
				for j := i + 1; j < len(line); j++ {
					if line[j] == '>' {
						mark(i, j+1)
						break
					}
				}
			}
		case !unicode.IsSpace(r) && (i == 0 || unicode.IsSpace(line[i-1])):
			end := i
			for end < len(line) && !unicode.IsSpace(line[end]) {
				end++
			}
			if notProse(strings.TrimLeft(string(line[i:end]), "(\"'*_")) {
				mark(i, end)
			}
		}
	}
	return skip
}

// notProse reports whether chunk, text without spaces, is a tag, a web or
// mail address, or a path.
func notProse(chunk string) bool {
	if name, ok := strings.CutPrefix(chunk, "#"); ok {
		return strings.TrimLeft(name, "#") != "" // ## is a heading
	}
	for _, p := range []string{"/", "~/", "./", "../", "www.", "mailto:"} {
		if strings.HasPrefix(chunk, p) {
			return true
		}
	}
	return strings.Contains(chunk, "://") || strings.Contains(chunk, "@") || strings.Contains(chunk, `:\`)
}
