package spell

import (
	"bytes"
	"compress/gzip"
	"embed"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The dictionaries are Hunspell files. scripts/dictionaries.sh fetches them.
//
//go:embed dict/*.gz
var files embed.FS

// dict is one language: its words, and the rules for the endings,
// prefixes and compounds they can take. It never changes once loaded.
type dict struct {
	stems map[string][]uint16 // word -> its flag sets, as indexes in sets
	sets  [][]int
	sfx   map[string][]affix // by the text the ending adds
	pfx   map[string][]affix
	// The longest ending and prefix, in bytes.
	maxSfx, maxPfx int

	numFlags bool // flags are written 12,7 rather than as letters

	// Flags with a special meaning, 0 if the language has none.
	needAffix, onlyCompound, forbidden, noSuggest int
	compoundBegin, compoundMiddle, compoundEnd    int
	compoundMin, compoundMax                      int // letters per part, parts per word
	checkRep                                      bool
	rep                                           [][2]string // common mistakes and their corrections
}

// affix is an ending or prefix: words with flag can have strip replaced by
// add, if the word matches cond. The new form gets the flags in cont.
type affix struct {
	flag       int
	strip, add string
	cont       []int
	cond       []charSet
}

// charSet is one character of an affix condition, like e, [sxz] or [^e].
type charSet struct {
	not   bool
	chars string
}

func (c charSet) has(r rune) bool { return strings.ContainsRune(c.chars, r) != c.not }

// morph is where the notes about a word start in a .dic line, like " st:gå".
var morph = regexp.MustCompile(`\s[a-z]{2}:`)

func loadDict(name string) (*dict, error) {
	aff, err := readFile(name + ".aff.gz")
	if err != nil {
		return nil, err
	}
	dic, err := readFile(name + ".dic.gz")
	if err != nil {
		return nil, err
	}
	return parseDict(aff, dic), nil
}

func readFile(name string) (string, error) {
	b, err := files.ReadFile("dict/" + name)
	if err != nil {
		return "", fmt.Errorf("read dictionary: %w", err)
	}
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return "", fmt.Errorf("read dictionary %s: %w", name, err)
	}
	text, err := io.ReadAll(z)
	if err != nil {
		return "", fmt.Errorf("read dictionary %s: %w", name, err)
	}
	return strings.TrimPrefix(string(text), "\ufeff"), nil
}

// parseDict reads the parts of the Hunspell format that the Danish and
// English dictionaries use.
func parseDict(aff, dic string) *dict {
	d := &dict{stems: map[string][]uint16{}, sfx: map[string][]affix{}, pfx: map[string][]affix{},
		compoundMin: 3, compoundMax: 10}
	d.numFlags = strings.Contains(aff, "\nFLAG num")
	for line := range strings.Lines(aff) {
		d.parseRule(strings.Fields(line))
	}

	ids := map[string]uint16{}
	first := true
	for line := range strings.Lines(dic) {
		if first { // the number of words
			first = false
			continue
		}
		if at := morph.FindStringIndex(line); at != nil {
			line = line[:at[0]]
		}
		word, flags, _ := strings.Cut(strings.TrimSpace(line), "/")
		if word == "" {
			continue
		}
		id, ok := ids[flags]
		if !ok {
			id = uint16(len(d.sets))
			ids[flags] = id
			d.sets = append(d.sets, d.parseFlags(flags))
		}
		d.stems[word] = append(d.stems[word], id)
	}
	return d
}

// parseRule reads one line of the .aff file. Unknown lines are skipped.
func (d *dict) parseRule(f []string) {
	if len(f) == 0 {
		return
	}
	if f[0] == "CHECKCOMPOUNDREP" {
		d.checkRep = true
	}
	if len(f) < 2 {
		return
	}
	flag := func() int {
		if fl := d.parseFlags(f[1]); len(fl) > 0 {
			return fl[0]
		}
		return 0
	}
	number := func(old int) int {
		if n, err := strconv.Atoi(f[1]); err == nil {
			return n
		}
		return old
	}
	switch f[0] {
	case "NEEDAFFIX":
		d.needAffix = flag()
	case "ONLYINCOMPOUND":
		d.onlyCompound = flag()
	case "FORBIDDENWORD":
		d.forbidden = flag()
	case "NOSUGGEST":
		d.noSuggest = flag()
	case "COMPOUNDBEGIN":
		d.compoundBegin = flag()
	case "COMPOUNDMIDDLE":
		d.compoundMiddle = flag()
	case "COMPOUNDEND":
		d.compoundEnd = flag()
	case "COMPOUNDMIN":
		d.compoundMin = number(d.compoundMin)
	case "COMPOUNDWORDMAX":
		d.compoundMax = number(d.compoundMax)
	case "REP":
		if len(f) >= 3 && !strings.ContainsAny(f[1], "^$") && !strings.Contains(f[2], "_") {
			d.rep = append(d.rep, [2]string{f[1], f[2]})
		}
	case "SFX", "PFX":
		if len(f) < 5 { // the line that says how many follow
			return
		}
		add, cont, _ := strings.Cut(f[3], "/")
		a := affix{flag: flag(), strip: orEmpty(f[2]), add: orEmpty(add), cont: d.parseFlags(cont), cond: parseCond(f[4])}
		if f[0] == "SFX" {
			d.sfx[a.add] = append(d.sfx[a.add], a)
			d.maxSfx = max(d.maxSfx, len(a.add))
		} else {
			d.pfx[a.add] = append(d.pfx[a.add], a)
			d.maxPfx = max(d.maxPfx, len(a.add))
		}
	}
}

// orEmpty is s, where 0 means nothing.
func orEmpty(s string) string {
	if s == "0" {
		return ""
	}
	return s
}

func (d *dict) parseFlags(s string) []int {
	var out []int
	if d.numFlags {
		for _, p := range strings.Split(s, ",") {
			if n, err := strconv.Atoi(p); err == nil {
				out = append(out, n)
			}
		}
		return out
	}
	for _, r := range s {
		out = append(out, int(r))
	}
	return out
}

func parseCond(s string) []charSet {
	var out []charSet
	for s != "" {
		if end := strings.IndexByte(s, ']'); s[0] == '[' && end > 0 {
			chars, not := strings.CutPrefix(s[1:end], "^")
			out = append(out, charSet{not: not, chars: chars})
			s = s[end+1:]
			continue
		}
		r := []rune(s)[0]
		if r == '.' {
			out = append(out, charSet{not: true}) // not nothing: any character
		} else {
			out = append(out, charSet{chars: string(r)})
		}
		s = s[len(string(r)):]
	}
	if len(out) == 1 && out[0] == (charSet{not: true}) {
		return nil
	}
	return out
}

// matches reports whether word starts, or with atEnd ends, with cond.
func matches(cond []charSet, word string, atEnd bool) bool {
	if len(cond) == 0 {
		return true
	}
	r := []rune(word)
	if len(r) < len(cond) {
		return false
	}
	if atEnd {
		r = r[len(r)-len(cond):]
	}
	for i, c := range cond {
		if !c.has(r[i]) {
			return false
		}
	}
	return true
}

// form is a way to make a word: the flags of the word in the dictionary,
// of the outer affix and of the one inside it.
type form struct {
	stem, outer, inner []int
}

func has(flags []int, flag int) bool { return flag != 0 && slices.Contains(flags, flag) }

func (f form) has(flag int) bool {
	return has(f.stem, flag) || has(f.outer, flag) || has(f.inner, flag)
}

// anyForm reports whether ok holds for any way to make word.
func (d *dict) anyForm(word string, ok func(form) bool) bool {
	for _, id := range d.stems[word] {
		if stem := d.sets[id]; !has(stem, d.needAffix) && ok(form{stem: stem}) {
			return true
		}
	}
	if d.anySuffixed(word, 0, ok) {
		return true
	}
	for n := 1; n <= d.maxPfx && n < len(word); n++ {
		for _, a := range d.pfx[word[:n]] {
			base := a.strip + word[n:]
			if !matches(a.cond, base, false) {
				continue
			}
			for _, id := range d.stems[base] {
				if stem := d.sets[id]; has(stem, a.flag) && ok(form{stem: stem, outer: a.cont}) {
					return true
				}
			}
			if d.anySuffixed(base, 0, func(f form) bool {
				return (has(f.stem, a.flag) || has(f.outer, a.flag)) && ok(form{f.stem, f.outer, a.cont})
			}) {
				return true
			}
		}
	}
	return false
}

// anySuffixed is anyForm for words made with one ending, or two when next
// is 0. Otherwise only endings that can be followed by next count.
func (d *dict) anySuffixed(word string, next int, ok func(form) bool) bool {
	for n := 0; n <= d.maxSfx && n < len(word); n++ {
		rules := d.sfx[word[len(word)-n:]]
		for i := range rules {
			a := &rules[i]
			if next != 0 && !has(a.cont, next) {
				continue
			}
			base := word[:len(word)-n] + a.strip
			if !matches(a.cond, base, true) {
				continue
			}
			for _, id := range d.stems[base] {
				if stem := d.sets[id]; has(stem, a.flag) && ok(form{stem: stem, outer: a.cont}) {
					return true
				}
			}
			if next == 0 && d.anySuffixed(base, a.flag, func(f form) bool {
				return ok(form{f.stem, a.cont, f.outer})
			}) {
				return true
			}
		}
	}
	return false
}

// hasWord reports whether word is in the dictionary, with its endings but
// without making compounds. forSuggest leaves out words that shouldn't be
// suggested, such as swear words.
func (d *dict) hasWord(word string, forSuggest bool) bool {
	return d.anyForm(word, func(f form) bool {
		return !has(f.outer, d.needAffix) && !f.has(d.onlyCompound) && !has(f.stem, d.forbidden) &&
			!(forSuggest && has(f.stem, d.noSuggest))
	})
}

// longestCompound is the most letters a compound can have, so a long run
// of letters that isn't a word can't slow typing down.
const longestCompound = 50

// hasCompound reports whether word is made of several words that may be
// joined, like cykelservice.
func (d *dict) hasCompound(word string) bool {
	if d.compoundBegin == 0 || len([]rune(word)) > longestCompound {
		return false
	}
	return d.joined(word, 0, map[int]bool{}) && !(d.checkRep && d.misspelledWord(word))
}

// joined reports whether word can be split in parts, when part of them
// have been split off already. failed holds the lengths that can't.
func (d *dict) joined(word string, parts int, failed map[int]bool) bool {
	if parts+1 >= d.compoundMax || failed[len(word)] {
		return false
	}
	flag := d.compoundMiddle
	if parts == 0 {
		flag = d.compoundBegin
	}
	left, letters := len([]rune(word)), 0
	for i := range word {
		if letters >= d.compoundMin && left-letters >= d.compoundMin && d.isPart(word[:i], flag) &&
			(d.isPart(word[i:], d.compoundEnd) || d.joined(word[i:], parts+1, failed)) {
			return true
		}
		letters++
	}
	failed[len(word)] = true
	return false
}

func (d *dict) isPart(word string, flag int) bool {
	return d.anyForm(word, func(f form) bool {
		return !has(f.outer, d.needAffix) && !has(f.stem, d.forbidden) && f.has(flag)
	})
}

// misspelledWord reports whether correcting one common mistake in word
// gives a word in the dictionary. Then it isn't meant as a compound.
func (d *dict) misspelledWord(word string) bool {
	for _, c := range d.corrections(word) {
		if d.hasWord(c, false) {
			return true
		}
	}
	return false
}

// corrections is word with each common mistake in it corrected.
func (d *dict) corrections(word string) []string {
	var out []string
	for _, r := range d.rep {
		for i := 0; ; {
			k := strings.Index(word[i:], r[0])
			if k < 0 {
				break
			}
			i += k
			out = append(out, word[:i]+r[1]+word[i+len(r[0]):])
			i++
			for i < len(word) && word[i]&0xC0 == 0x80 { // stay between letters
				i++
			}
		}
	}
	return out
}
