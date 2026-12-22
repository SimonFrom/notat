// Package spell finds misspelled words in Danish and English notes and
// suggests corrections.
package spell

import (
	"strings"
	"unicode"
)

// languages are the built-in dictionaries. A word is correct if any of
// them has it.
var languages = []string{"da_DK", "en_US", "en_GB-ise"}

// Checker checks words. Only Suggest may run at the same time as another
// method.
type Checker struct {
	dicts   []*dict
	ignored *ignored
	known   map[string]bool // answers so far, so drawing a note again is fast
}

// Load reads the dictionaries, and the ignored words in the file at
// ignoredPath. If only the ignored words can't be read, it returns a
// checker without them along with the error.
func Load(ignoredPath string) (*Checker, error) {
	c := &Checker{known: map[string]bool{}}
	for _, name := range languages {
		d, err := loadDict(name)
		if err != nil {
			return nil, err
		}
		c.dicts = append(c.dicts, d)
	}
	var err error
	c.ignored, err = loadIgnored(ignoredPath)
	return c, err
}

// Ignore stops marking word, now and after a restart. If it can't be
// saved, it's still ignored until notat closes.
func (c *Checker) Ignore(word string) error {
	return c.ignored.add(word)
}

// Misspelled returns the misspelled words in a line of text. Of words
// joined with a hyphen, only the wrong ones are returned. Each is given as
// its start and end.
func (c *Checker) Misspelled(line []rune) [][2]int {
	var out [][2]int
	for _, w := range words(line) {
		dot := w.end < len(line) && line[w.end] == '.'
		if c.correct(line[w.start:w.end], dot) {
			continue
		}
		start := w.start
		for i := w.start; i <= w.end; i++ {
			if i < w.end && line[i] != '-' {
				continue
			}
			// "ind- og udgang": a word cut off at a hyphen can't be checked.
			cut := i == w.end && i < len(line) && line[i] == '-' || start == w.start && start > 0 && line[start-1] == '-'
			if !cut && !c.correct(line[start:i], dot && i == w.end) {
				out = append(out, [2]int{start, i})
			}
			start = i + 1
		}
	}
	return out
}

// correct reports whether word is correct or shouldn't be checked. dot
// means a full stop follows, so abbreviations count too.
func (c *Checker) correct(word []rune, dot bool) bool {
	if skipWord(word) {
		return true
	}
	w := normalize(string(word))
	if c.ignored.has(w) {
		return true
	}
	key := w
	if dot {
		key += "."
	}
	ok, seen := c.known[key]
	if !seen {
		ok = c.check(w) || dot && c.check(w+".")
		c.known[key] = ok
	}
	return ok
}

// skipWord reports whether word is more likely a name or code than prose:
// one letter, or with digits, _, a full stop or capitals inside, or with
// letters that aren't Latin.
func skipWord(word []rune) bool {
	if len(word) < 2 {
		return true
	}
	for i, r := range word {
		if isJoiner(r) {
			continue
		}
		if !unicode.Is(unicode.Latin, r) || i > 0 && unicode.IsUpper(r) && word[i-1] != '-' {
			return true
		}
	}
	return false
}

// normalize writes word the way the dictionaries do.
func normalize(word string) string { return strings.ReplaceAll(word, "’", "'") }

// check looks word up in every language, also as if its first letter were
// small, since any word can start a sentence.
func (c *Checker) check(word string) bool {
	lower := withFirst(word, unicode.ToLower)
	for _, compounds := range []bool{false, true} { // compounds are slower
		for _, d := range c.dicts {
			look := func(w string) bool {
				if compounds {
					return d.hasCompound(w)
				}
				return d.hasWord(w, false)
			}
			if look(word) || lower != word && look(lower) {
				return true
			}
		}
	}
	return false
}

// withFirst is word with f used on its first letter.
func withFirst(word string, f func(rune) rune) string {
	r := []rune(word)
	if len(r) == 0 {
		return word
	}
	r[0] = f(r[0])
	return string(r)
}
