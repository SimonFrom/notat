// Package search finds notes: fuzzy matching on names for Find note, and
// word search through the text of every note for Search in notes.
package search

import (
	"sort"
	"strings"
	"unicode"
)

// Scores for one matched character. Higher is better.
const (
	scoreChar        = 1
	bonusWordStart   = 8 // first letter of a word, path part or the name
	bonusFirstStart  = 8 // extra when the query's first letter starts a word
	bonusConsecutive = 5 // right after the previous matched letter
	bonusInName      = 2 // in the name rather than the folder path
	bonusAllInName   = 4 // the whole query matched in the name
	gapPenalty       = 2 // per skipped character between two matched letters
)

// Fuzzy reports whether every letter of query appears in text in order,
// not necessarily next to each other. Spaces in the query are ignored and
// case doesn't matter. nameStart is where the name begins in text (after
// the folder path); matches there score higher. It returns the score and
// the rune positions in text of the matched letters, for highlighting.
func Fuzzy(query, text string, nameStart int) (score int, positions []int, ok bool) {
	var q []rune
	for _, r := range query {
		if !unicode.IsSpace(r) {
			q = append(q, unicode.ToLower(r))
		}
	}
	t := []rune(text)
	if len(q) == 0 {
		return 0, nil, true
	}
	if len(q) > len(t) {
		return 0, nil, false
	}
	lower := make([]rune, len(t))
	for i, r := range t {
		lower[i] = unicode.ToLower(r)
	}

	charScore := func(i, j int) int {
		s := scoreChar
		if isWordStart(t, j) || j == nameStart {
			s += bonusWordStart
			if i == 0 {
				s += bonusFirstStart
			}
		}
		if j >= nameStart {
			s += bonusInName
		}
		return s
	}

	// best[i][j] is the best score for matching q[:i+1] with q[i] at t[j];
	// from[i][j] is where q[i-1] was matched for that score.
	//
	// Jumping from k to j skips j-k-1 characters, costing
	// gapPenalty*(j-1) - gapPenalty*k. Keeping the best of
	// best[i-1][k] + gapPenalty*k as j moves right makes this one pass.
	const none = -1 << 30
	best := make([][]int, len(q))
	from := make([][]int, len(q))
	for i := range q {
		best[i] = make([]int, len(t))
		from[i] = make([]int, len(t))
		gapBest, gapFrom := none, -1 // best of best[i-1][k] + gapPenalty*k for k < j-1
		for j := range t {
			if i > 0 && j >= 2 && best[i-1][j-2] > none && best[i-1][j-2]+gapPenalty*(j-2) > gapBest {
				gapBest, gapFrom = best[i-1][j-2]+gapPenalty*(j-2), j-2
			}
			best[i][j] = none
			if lower[j] != q[i] {
				continue
			}
			cs := charScore(i, j)
			if i == 0 {
				best[i][j], from[i][j] = cs, -1
				continue
			}
			if gapBest > none {
				best[i][j], from[i][j] = gapBest-gapPenalty*(j-1)+cs, gapFrom
			}
			if j >= 1 && best[i-1][j-1] > none {
				if s := best[i-1][j-1] + cs + bonusConsecutive; s > best[i][j] {
					best[i][j], from[i][j] = s, j-1
				}
			}
		}
	}

	last := len(q) - 1
	end := -1
	for j := range t {
		if best[last][j] > none && (end < 0 || best[last][j] > best[last][end]) {
			end = j
		}
	}
	if end < 0 {
		return 0, nil, false
	}
	score = best[last][end]
	positions = make([]int, len(q))
	for i, j := last, end; i >= 0; i-- {
		positions[i] = j
		j = from[i][j]
	}
	if positions[0] >= nameStart {
		score += bonusAllInName
	}
	return score, positions, true
}

// isWordStart reports whether t[j] starts a word: the first character, or
// after a separator, or an upper-case letter after a lower-case one.
func isWordStart(t []rune, j int) bool {
	if j == 0 {
		return true
	}
	prev := t[j-1]
	switch prev {
	case '/', ' ', '-', '_', '.', '(', '[':
		return true
	}
	return unicode.IsLower(prev) && unicode.IsUpper(t[j])
}

// Candidate is something Find note can find: a note or folder path shown
// as Text, with the name starting at NameStart.
type Candidate struct {
	Text      string
	NameStart int
}

// Ranked is a matching candidate: its index in the list given to Rank,
// its score and the matched positions in its Text.
type Ranked struct {
	Index     int
	Score     int
	Positions []int
}

// Rank returns the candidates that match query, best first. Equal scores
// put shorter paths first, then sort by name.
func Rank(query string, candidates []Candidate) []Ranked {
	var out []Ranked
	for i, c := range candidates {
		if score, pos, ok := Fuzzy(query, c.Text, c.NameStart); ok {
			out = append(out, Ranked{Index: i, Score: score, Positions: pos})
		}
	}
	sort.SliceStable(out, func(a, b int) bool {
		ra, rb := out[a], out[b]
		if ra.Score != rb.Score {
			return ra.Score > rb.Score
		}
		ta, tb := candidates[ra.Index].Text, candidates[rb.Index].Text
		if len(ta) != len(tb) {
			return len(ta) < len(tb)
		}
		return strings.ToLower(ta) < strings.ToLower(tb)
	})
	return out
}
