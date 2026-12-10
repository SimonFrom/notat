package search

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// Hit is a line in a note that matches a search.
type Hit struct {
	Path   string   // note file
	Line   int      // line index, from 0
	Text   string   // the whole line
	Ranges [][2]int // matched rune ranges in Text, start and end
}

// Result is what a search in notes found.
type Result struct {
	Hits    []Hit // up to the limit, grouped by note
	Matches int   // all matching lines, even past the limit
	Notes   int   // notes with at least one match
}

// Words splits a query into the lower-case words a line must contain.
func Words(query string) []string {
	return strings.Fields(strings.ToLower(query))
}

// Notes searches every markdown note under root for lines that contain all
// words of query, in any order and ignoring case. Hidden folders and files
// are skipped. At most limit hits are kept. It stops early when ctx is
// cancelled and returns ctx.Err().
func Notes(ctx context.Context, root, query string, limit int) (Result, error) {
	var res Result
	words := Words(query)
	if len(words) == 0 {
		return res, nil
	}
	paths, err := NotePaths(root)
	if err != nil {
		return res, err
	}

	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		found := false
		for i, line := range strings.Split(text, "\n") {
			ranges, ok := MatchLine(line, words)
			if !ok {
				continue
			}
			found = true
			res.Matches++
			if len(res.Hits) < limit {
				res.Hits = append(res.Hits, Hit{Path: path, Line: i, Text: line, Ranges: ranges})
			}
		}
		if found {
			res.Notes++
		}
	}
	return res, nil
}

// NotePaths returns every markdown note under root, sorted. Hidden folders
// and files are skipped.
func NotePaths(root string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip what can't be read
		}
		if path != root && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.IsDir() && strings.EqualFold(filepath.Ext(path), ".md") {
			paths = append(paths, path)
		}
		return nil
	})
	sort.Slice(paths, func(i, j int) bool { return strings.ToLower(paths[i]) < strings.ToLower(paths[j]) })
	return paths, err
}

// MatchLine reports whether line contains every word, and returns the rune
// ranges of all their occurrences, sorted.
func MatchLine(line string, words []string) ([][2]int, bool) {
	runes := []rune(line)
	lower := make([]rune, len(runes))
	for i, r := range runes {
		lower[i] = unicode.ToLower(r)
	}
	var ranges [][2]int
	for _, w := range words {
		wr := []rune(w)
		n := 0
		for i := 0; i+len(wr) <= len(lower); i++ {
			if equalRunes(lower[i:i+len(wr)], wr) {
				ranges = append(ranges, [2]int{i, i + len(wr)})
				n++
			}
		}
		if n == 0 {
			return nil, false
		}
	}
	sort.Slice(ranges, func(i, j int) bool { return ranges[i][0] < ranges[j][0] })
	return ranges, true
}

func equalRunes(a, b []rune) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
