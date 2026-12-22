// Package links finds links between notes, wikilinks like [[Note]] and
// markdown links like [text](Note.md), and works out which note a link
// points to, the way Obsidian does.
package links

import (
	"net/url"
	"path"
	"sort"
	"strings"
	"unicode"
)

// Link is a link in a line of text.
type Link struct {
	Start, End int    // rune range of the whole link, [[ to ]] or [ to )
	Target     string // the note part: "Note", "Folder/Note" or "Note.md"
	Heading    string // the part after #, if any
	Wiki       bool   // [[wikilink]] rather than [text](target)
	Embed      bool   // ![text](target); only ParseAll returns these
	// TargetStart and TargetEnd are the rune range of the target as
	// written: without #heading, |alias, <> and spaces, and still
	// %-encoded in markdown links.
	TargetStart, TargetEnd int
	// TextStart and TextEnd are the rune range shown in live preview of a
	// wikilink: the name, or the text after |.
	TextStart, TextEnd int
}

// Parse returns the links in line, left to right. Embeds (![[Note]]) and
// web links are left out.
func Parse(line string) []Link { return parse(line, false) }

// ParseAll is Parse, plus markdown embeds like ![alt](image.png).
func ParseAll(line string) []Link { return parse(line, true) }

// Spans returns the rune ranges, start and end, of everything in line that
// is inline code or a link of any kind: wikilinks, markdown links to notes
// or the web, and embeds.
func Spans(line string) [][2]int {
	s := []rune(line)
	var out [][2]int
	for i := 0; i < len(s); i++ {
		end := -1
		switch {
		case s[i] == '`':
			n := runLen(s, i)
			if j := findRun(s, i+n, '`', n); j >= 0 {
				end = j + n
			} else {
				i += n - 1
			}
		case s[i] == '[' && i+1 < len(s) && s[i+1] == '[':
			if j := index(s, i+2, "]]"); j >= 0 {
				end = j + 2
			}
		case s[i] == '[':
			if j := indexRuneFrom(s, i+1, ']'); j >= 0 && j+1 < len(s) && s[j+1] == '(' {
				if k := indexRuneFrom(s, j+2, ')'); k >= 0 {
					end = k + 1
				}
			}
		}
		if end >= 0 {
			out = append(out, [2]int{i, end})
			i = end - 1
		}
	}
	return out
}

func parse(line string, embeds bool) []Link {
	s := []rune(line)
	var out []Link
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '`':
			// Skip inline code.
			n := runLen(s, i)
			if j := findRun(s, i+n, '`', n); j >= 0 {
				i = j + n - 1
			} else {
				i += n - 1
			}

		case s[i] == '[' && i+1 < len(s) && s[i+1] == '[':
			end := index(s, i+2, "]]")
			if end <= i+2 {
				continue
			}
			if i > 0 && s[i-1] == '!' {
				i = end + 1
				continue
			}
			inner := s[i+2 : end]
			l := Link{Start: i, End: end + 2, Wiki: true, TextStart: i + 2, TextEnd: end}
			target := inner
			if p := indexRune(inner, '|'); p >= 0 {
				target = inner[:p]
				l.TextStart = i + 2 + p + 1
				// In tables the | is written \| so it doesn't end the cell.
				if len(target) > 0 && target[len(target)-1] == '\\' {
					target = target[:len(target)-1]
				}
			}
			l.Target, l.Heading = splitHeading(string(target))
			l.TargetStart, l.TargetEnd = targetRange(s, i+2, i+2+len(target))
			out = append(out, l)
			i = end + 1

		case s[i] == '[':
			close := indexRuneFrom(s, i+1, ']')
			if close < 0 || close+1 >= len(s) || s[close+1] != '(' {
				continue
			}
			end := indexRuneFrom(s, close+2, ')')
			if end < 0 {
				continue
			}
			embed := i > 0 && s[i-1] == '!'
			if embed && !embeds {
				i = end
				continue
			}
			dest := strings.TrimSpace(string(s[close+2 : end]))
			dest = strings.TrimSuffix(strings.TrimPrefix(dest, "<"), ">")
			if isNoteDest(dest) {
				if d, err := url.PathUnescape(dest); err == nil {
					dest = d
				}
				target, heading := splitHeading(dest)
				l := Link{Start: i, End: end + 1, Target: target, Heading: heading, Embed: embed,
					TextStart: i + 1, TextEnd: close}
				from, to := close+2, end
				for from < to && unicode.IsSpace(s[from]) {
					from++
				}
				for to > from && unicode.IsSpace(s[to-1]) {
					to--
				}
				if from < to && s[from] == '<' {
					from++
				}
				if to > from && s[to-1] == '>' {
					to--
				}
				l.TargetStart, l.TargetEnd = targetRange(s, from, to)
				if embed {
					l.Start--
				}
				out = append(out, l)
			}
			i = end
		}
	}
	return out
}

// At returns the link that holds column col, counting the column just
// after it.
func At(line string, col int) (Link, bool) {
	for _, l := range Parse(line) {
		if col >= l.Start && col <= l.End {
			return l, true
		}
	}
	return Link{}, false
}

// isNoteDest reports whether a markdown link destination can be a note:
// not a web address, mail link or a link to a heading in the same note.
func isNoteDest(dest string) bool {
	if dest == "" || strings.HasPrefix(dest, "#") || strings.Contains(dest, "://") {
		return false
	}
	lower := strings.ToLower(dest)
	return !strings.HasPrefix(lower, "mailto:") && !strings.HasPrefix(lower, "www.")
}

// targetRange is the part of s[from:to] before any #, without spaces
// around it.
func targetRange(s []rune, from, to int) (int, int) {
	if h := indexRuneFrom(s[:to], from, '#'); h >= 0 {
		to = h
	}
	for from < to && unicode.IsSpace(s[from]) {
		from++
	}
	for to > from && unicode.IsSpace(s[to-1]) {
		to--
	}
	return from, to
}

func splitHeading(target string) (string, string) {
	name, heading, _ := strings.Cut(target, "#")
	return strings.TrimSpace(name), strings.TrimSpace(heading)
}

// Index knows every note in a notes folder, so links can be resolved
// without reading the disk.
type Index struct {
	notes  []string            // paths relative to the folder, with .md, using /
	byName map[string][]string // lower-case name without .md -> notes
	byPath map[string]string   // lower-case path without .md -> note
}

// NewIndex builds an index of notes, given as paths relative to the notes
// folder using / between folders.
func NewIndex(notes []string) *Index {
	ix := &Index{notes: notes, byName: map[string][]string{}, byPath: map[string]string{}}
	for _, n := range notes {
		key := strings.ToLower(trimMD(n))
		ix.byPath[key] = n
		name := path.Base(key)
		ix.byName[name] = append(ix.byName[name], n)
	}
	for _, list := range ix.byName {
		sort.Slice(list, func(i, j int) bool { return closer(list[i], list[j]) })
	}
	return ix
}

// Notes returns every note in the index.
func (ix *Index) Notes() []string { return ix.notes }

// closer orders notes nearest the base folder first, then by path.
func closer(a, b string) bool {
	da, db := strings.Count(a, "/"), strings.Count(b, "/")
	if da != db {
		return da < db
	}
	return strings.ToLower(a) < strings.ToLower(b)
}

// Resolve returns the note a link target points to. For a markdown link,
// from is the note the link is in, and the target is first tried relative
// to it; wikilinks pass "". Matching ignores case
// and .md. A bare name matches a note with that name anywhere; when several
// do, the one nearest the base folder wins.
func (ix *Index) Resolve(target, from string) (string, bool) {
	clean := strings.ToLower(strings.Trim(path.Clean("/"+target), "/"))
	if clean == "" || clean == "." {
		return "", false
	}
	// "Note.md" is the note Note.md, or else a note named Note.md.md.
	keys := []string{trimMD(clean)}
	if keys[0] != clean {
		keys = append(keys, clean)
	}
	if from != "" {
		rel := strings.ToLower(path.Join(path.Dir(from), target))
		for _, key := range []string{trimMD(rel), rel} {
			if n, ok := ix.byPath[key]; ok {
				return n, true
			}
		}
	}
	for _, key := range keys {
		if n, ok := ix.resolveKey(key); ok {
			return n, true
		}
	}
	return "", false
}

// resolveKey finds the note for a lower-case target without .md.
func (ix *Index) resolveKey(key string) (string, bool) {
	if n, ok := ix.byPath[key]; ok {
		return n, true
	}
	if !strings.Contains(key, "/") {
		if list := ix.byName[key]; len(list) > 0 {
			return list[0], true
		}
		return "", false
	}
	// A partial path, like "Sub/Note" for "Projects/Sub/Note".
	var best string
	for p, n := range ix.byPath {
		if strings.HasSuffix(p, "/"+key) && (best == "" || closer(n, best)) {
			best = n
		}
	}
	return best, best != ""
}

// attachments are file types a link can point to that aren't notes.
var attachments = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true, ".webp": true,
	".bmp": true, ".avif": true, ".pdf": true, ".mp3": true, ".wav": true, ".ogg": true,
	".m4a": true, ".flac": true, ".mp4": true, ".webm": true, ".mov": true, ".mkv": true,
	".canvas": true, ".base": true,
}

// IsAttachment reports whether a link target is a file like an image or
// PDF rather than a note.
func IsAttachment(target string) bool {
	return attachments[strings.ToLower(path.Ext(target))]
}

// NoteName is the path, without .md, of the note a link to a missing note
// creates: "Ideas/New.md" becomes "Ideas/New".
func NoteName(target string) string {
	return trimMD(strings.Trim(target, "/ "))
}

// ResolveLink resolves l, which is in the note from.
func (ix *Index) ResolveLink(l Link, from string) (string, bool) {
	if l.Wiki {
		from = ""
	}
	return ix.Resolve(l.Target, from)
}

// LinkName is what a wikilink to note should say: its name, or its path
// when other notes share the name.
func (ix *Index) LinkName(note string) string {
	name := trimMD(note)
	if len(ix.byName[strings.ToLower(path.Base(name))]) > 1 {
		return name
	}
	return path.Base(name)
}

func trimMD(p string) string {
	if strings.EqualFold(path.Ext(p), ".md") {
		return p[:len(p)-3]
	}
	return p
}

func runLen(s []rune, i int) int {
	n := 1
	for i+n < len(s) && s[i+n] == s[i] {
		n++
	}
	return n
}

func findRun(s []rune, from int, ch rune, n int) int {
	for j := from; j < len(s); j++ {
		if s[j] == ch && (j == 0 || s[j-1] != ch) && runLen(s, j) == n {
			return j
		}
	}
	return -1
}

func indexRune(s []rune, r rune) int { return indexRuneFrom(s, 0, r) }

func indexRuneFrom(s []rune, from int, r rune) int {
	for i := from; i < len(s); i++ {
		if s[i] == r {
			return i
		}
	}
	return -1
}

func index(s []rune, from int, sub string) int {
	sr := []rune(sub)
	for i := from; i+len(sr) <= len(s); i++ {
		if string(s[i:i+len(sr)]) == sub {
			return i
		}
	}
	return -1
}
