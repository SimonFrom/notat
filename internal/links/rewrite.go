package links

import (
	"path"
	"strings"
)

// Moved is a note or folder that moved, as paths relative to the notes
// folder with / between folders.
type Moved struct {
	From, To string
}

// Map returns where p is after the move: p itself if it wasn't moved.
func (mv Moved) Map(p string) string {
	switch {
	case p == mv.From:
		return mv.To
	case strings.HasPrefix(p, mv.From+"/"):
		return mv.To + p[len(mv.From):]
	}
	return p
}

// Rewrite updates the links in text, the note that was at from, after mv.
// ix is the index from before the move, so links resolve as they did.
// exists reports whether a file is at a path after the move; it is used
// for links to files that aren't notes, like images.
//
// Wikilinks with a path and markdown links to moved notes get the new
// path. When the note itself moved, its relative markdown links are
// changed so they still point to the same files. Bare [[Note]] links,
// headings, aliases and links in code are left as they are. Rewrite
// returns the new text and how many links changed.
func Rewrite(text, from string, mv Moved, ix *Index, exists func(rel string) bool) (string, int) {
	lines := strings.Split(text, "\n")
	count := 0
	inCode := false
	for n, line := range lines {
		if t := strings.TrimLeft(line, " "); strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		s := []rune(line)
		ls := ParseAll(line)
		changed := false
		// Right to left, so earlier ranges stay valid.
		for i := len(ls) - 1; i >= 0; i-- {
			l := ls[i]
			written := string(s[l.TargetStart:l.TargetEnd])
			var repl string
			var ok bool
			if l.Wiki {
				repl, ok = rewriteWiki(l, mv, ix)
			} else {
				repl, ok = rewriteMarkdown(l, written, from, mv, ix, exists)
			}
			if !ok || repl == written {
				continue
			}
			s = append(s[:l.TargetStart], append([]rune(repl), s[l.TargetEnd:]...)...)
			changed = true
			count++
		}
		if changed {
			lines[n] = string(s)
		}
	}
	return strings.Join(lines, "\n"), count
}

// rewriteWiki gives a wikilink with a path the new path of its note.
func rewriteWiki(l Link, mv Moved, ix *Index) (string, bool) {
	if !strings.Contains(l.Target, "/") {
		return "", false
	}
	note, ok := ix.Resolve(l.Target, "")
	if !ok || mv.Map(note) == note {
		return "", false
	}
	return withExt(trimMD(mv.Map(note)), l.Target), true
}

// rewriteMarkdown updates a markdown link's target. Relative targets are
// tried first, like Resolve does.
func rewriteMarkdown(l Link, written, from string, mv Moved, ix *Index, exists func(string) bool) (string, bool) {
	newFrom := mv.Map(from)
	if target, ok := relativeTarget(l.Target, from, mv, ix, exists); ok {
		moved := mv.Map(target)
		if newFrom == from && moved == target {
			return "", false
		}
		if IsNoteTarget(moved) {
			moved = withExt(trimMD(moved), l.Target)
		}
		out := relPath(path.Dir(newFrom), moved)
		if strings.HasPrefix(l.Target, "./") && !strings.HasPrefix(out, "../") {
			out = "./" + out
		}
		return encodeLike(out, written), true
	}
	if !strings.Contains(l.Target, "/") {
		return "", false
	}
	// A path from the notes folder; it doesn't depend on from.
	note, ok := ix.Resolve(l.Target, "")
	if !ok || mv.Map(note) == note {
		return "", false
	}
	return encodeLike(withExt(trimMD(mv.Map(note)), l.Target), written), true
}

// relativeTarget is the note or file a markdown link in from points to,
// read as a path from from's folder, as it was before the move.
func relativeTarget(target, from string, mv Moved, ix *Index, exists func(string) bool) (string, bool) {
	rel := path.Join(path.Dir(from), target)
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return "", false
	}
	for _, key := range []string{trimMD(rel), rel} {
		if n, ok := ix.byPath[strings.ToLower(key)]; ok {
			return n, true
		}
	}
	if !IsNoteTarget(target) && exists(mv.Map(rel)) {
		return rel, true
	}
	return "", false
}

// IsNoteTarget reports whether a link target names a note: no extension,
// or .md.
func IsNoteTarget(target string) bool {
	ext := path.Ext(target)
	return ext == "" || strings.EqualFold(ext, ".md")
}

// withExt adds .md to p if target was written with it.
func withExt(p, target string) string {
	if ext := path.Ext(target); strings.EqualFold(ext, ".md") {
		return p + ext
	}
	return p
}

// encodeLike writes spaces as %20 when written did.
func encodeLike(p, written string) string {
	if strings.Contains(written, "%20") {
		return strings.ReplaceAll(p, " ", "%20")
	}
	return p
}

// relPath is the path from folder dir to p, both relative to the notes
// folder with /.
func relPath(dir, p string) string {
	if dir == "." {
		return p
	}
	ds, ps := strings.Split(dir, "/"), strings.Split(p, "/")
	i := 0
	for i < len(ds) && i < len(ps)-1 && ds[i] == ps[i] {
		i++
	}
	return strings.Repeat("../", len(ds)-i) + strings.Join(ps[i:], "/")
}
