package collection

import (
	"strings"
	"unicode/utf8"
)

// WordCount counts words separated by whitespace.
func WordCount(s string) int {
	return len(strings.Fields(s))
}

// CharCount counts characters, not counting line breaks.
func CharCount(s string) int {
	return utf8.RuneCountInString(s) - strings.Count(s, "\n")
}
