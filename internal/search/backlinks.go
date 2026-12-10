package search

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/SimonFrom/notat/internal/links"
)

// Backlinks finds the links in other notes under root that point to the
// note at target. Each hit is a line with a link; Ranges marks the links.
// Links inside code blocks don't count. It stops early when ctx is
// cancelled and returns ctx.Err().
func Backlinks(ctx context.Context, root, target string, limit int) (Result, error) {
	var res Result
	paths, err := NotePaths(root)
	if err != nil {
		return res, err
	}
	rels := make([]string, len(paths))
	for i, p := range paths {
		rels[i] = relSlash(root, p)
	}
	ix := links.NewIndex(rels)
	want := relSlash(root, target)

	for i, path := range paths {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		if path == target {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		found := false
		inCode := false
		for n, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
			if t := strings.TrimLeft(line, " "); strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
				inCode = !inCode
				continue
			}
			if inCode {
				continue
			}
			var ranges [][2]int
			for _, l := range links.Parse(line) {
				if to, ok := ix.ResolveLink(l, rels[i]); ok && to == want {
					ranges = append(ranges, [2]int{l.Start, l.End})
				}
			}
			if len(ranges) == 0 {
				continue
			}
			found = true
			res.Matches++
			if len(res.Hits) < limit {
				res.Hits = append(res.Hits, Hit{Path: path, Line: n, Text: line, Ranges: ranges})
			}
		}
		if found {
			res.Notes++
		}
	}
	return res, nil
}

// relSlash returns path relative to root, with / between folders.
func relSlash(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}
