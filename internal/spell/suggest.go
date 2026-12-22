package spell

import (
	"slices"
	"strings"
	"time"
	"unicode"
)

// maxSuggestions is how many corrections Suggest returns at most.
const maxSuggestions = 5

const (
	letters = "esrntliadkogmufbvphæøyjåcwxzqé"
	vowels  = "aeiouyæøåé"
)

// guess is a word close to a misspelled one. The lower its cost, the more
// likely the mistake it corrects.
type guess struct {
	word string
	cost int
}

// Suggest returns the correct words closest to word, the likeliest first.
// It looks for at most limit, and then returns what it has found.
func (c *Checker) Suggest(word string, limit time.Duration) []string {
	deadline := time.Now().Add(limit)
	curly := strings.Contains(word, "’")
	word = normalize(word)
	lower := withFirst(word, unicode.ToLower)
	capital := lower != word
	guesses := c.guesses(lower)

	var out []string
	add := func(w string) {
		if capital {
			w = withFirst(w, unicode.ToUpper)
		}
		if curly {
			w = strings.ReplaceAll(w, "'", "’")
		}
		if !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	// Words in the dictionary first, then names, then compounds, which are
	// often made up by chance.
	lookups := []func(string) (string, bool){
		func(w string) (string, bool) { return w, c.any(func(d *dict) bool { return d.hasWord(w, true) }) },
		func(w string) (string, bool) {
			name := withFirst(w, unicode.ToUpper)
			return name, c.any(func(d *dict) bool { return d.hasWord(name, true) })
		},
		func(w string) (string, bool) { return w, c.any(func(d *dict) bool { return d.hasCompound(w) }) },
	}
	for _, look := range lookups {
		for _, g := range guesses {
			if len(out) == maxSuggestions || time.Now().After(deadline) {
				return out
			}
			if w, ok := look(g.word); ok {
				add(w)
			}
		}
	}
	return out
}

func (c *Checker) any(ok func(*dict) bool) bool { return slices.ContainsFunc(c.dicts, ok) }

// guesses is word and every text one change away from it, the likeliest
// first.
func (c *Checker) guesses(word string) []guess {
	var out []guess
	seen := map[string]bool{"": true}
	add := func(w string, cost int) {
		out = append(out, guess{w, cost})
	}
	r := []rune(word)
	with := func(from, to int, mid ...rune) string {
		return string(r[:from]) + string(mid) + string(r[to:])
	}
	add(word, -1) // a name without its capital
	for _, d := range c.dicts {
		for _, w := range d.corrections(word) {
			add(w, 1)
		}
	}
	for i := range r {
		if i+1 < len(r) {
			add(with(i, i+2, r[i+1], r[i]), 0) // swapped
		}
		if i > 0 && r[i] == r[i-1] {
			add(with(i, i+1), 0) // doubled
		} else {
			add(with(i, i+1), 3)
		}
		add(with(i, i, r[i]), 1) // should be doubled
		if i > 0 {
			add(with(i, i, '\''), 1) // dont
		}
	}
	for _, l := range letters {
		vowel := strings.ContainsRune(vowels, l)
		for i := 0; i <= len(r); i++ {
			add(with(i, i, l), 2) // missing
			if i < len(r) {
				cost := 4
				if vowel && strings.ContainsRune(vowels, r[i]) {
					cost = 2
				}
				add(with(i, i+1, l), cost) // wrong
			}
		}
	}
	slices.SortStableFunc(out, func(a, b guess) int { return a.cost - b.cost })
	return slices.DeleteFunc(out, func(g guess) bool {
		dup := seen[g.word]
		seen[g.word] = true
		return dup
	})
}
