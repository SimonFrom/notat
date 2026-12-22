package spell

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

var loadOnce = sync.OnceValues(func() (*Checker, error) { return Load(os.DevNull) })

// checker returns a checker with the real dictionaries and no ignored words.
func checker(t testing.TB) *Checker {
	t.Helper()
	c, err := loadOnce()
	if err != nil {
		t.Fatal(err)
	}
	return &Checker{dicts: c.dicts, known: map[string]bool{},
		ignored: &ignored{path: filepath.Join(t.TempDir(), "notat", "ignored.txt"), words: map[string]bool{}}}
}

func wrong(c *Checker, line string) string {
	r := []rune(line)
	var out []string
	for _, s := range c.Misspelled(r) {
		out = append(out, string(r[s[0]:s[1]]))
	}
	return strings.Join(out, " ")
}

func TestCorrectWords(t *testing.T) {
	c := checker(t)
	for _, line := range []string{
		"Jeg skriver en note om min cykel, og den blev gemt.",
		"huset husenes løbende dem denne findes gik har soldater forældre langsomt",
		"stavekontrol cykelservice noteprogram kundeservice programmeringssprog datamatikeruddannelsen",
		"Danmarks største by er København.",
		"Cykelservice åbner kl. 9, dvs. om lidt, f.eks. nu",
		"The colour of the color isn't organised or organized.",
		"I don’t think it's the children's.",
		"cykel-service og low-energy",
		"ind- og udgang",
		"**huset** _huset_ ~~huset~~ (huset) \"huset\" huset/hytte",
	} {
		if got := wrong(c, line); got != "" {
			t.Errorf("%q: marked %q", line, got)
		}
	}
}

func TestMisspelledWords(t *testing.T) {
	c := checker(t)
	for _, tt := range []struct{ line, want string }{
		{"en stavefejll i husset", "stavefejll husset"},
		{"Hvofor er cykkelen væk?", "Hvofor cykkelen"},
		{"I recieve teh letter", "recieve teh"},
		{"danmark", "danmark"}, // names need a capital
		{"en cykel-servise her", "servise"},
		{"**husset** og _husset_", "husset husset"},
		{"# Husset", "Husset"},
		{"- [ ] husset", "husset"},
		{"husset.", "husset"},
	} {
		if got := wrong(c, tt.line); got != tt.want {
			t.Errorf("%q: marked %q, want %q", tt.line, got, tt.want)
		}
	}
}

func TestNotChecked(t *testing.T) {
	c := checker(t)
	for _, line := range []string{
		"`husset` og ``husset ` husset``",
		"[[Husset]] [[Note|husset]] ![[husset.png]]",
		"[husset](Note.md) [husset](https://husset.dk/husset) ![husset](husset.png)",
		"https://husset.dk/husset <https://husset.dk> www.husset.dk mail@husset.dk",
		"~/husset/notat /husset/notat ./husset main.husset C:\\husset",
		"#husset #husset/notat",
		"<husset> </husset> <!-- husset -->",
		"GitHub HTML PDF'er husset2 husset_her iPhone",
		"πρόγραμμα",
		"---",
	} {
		if got := wrong(c, line); got != "" {
			t.Errorf("%q: marked %q", line, got)
		}
	}
	if got := wrong(c, "3 < 4 og husset > 2"); got != "husset" {
		t.Errorf("< isn't always a tag: marked %q", got)
	}
}

func TestSuggest(t *testing.T) {
	c := checker(t)
	for _, tt := range []struct{ word, want string }{
		{"hvofor", "hvorfor"},
		{"stavefejll", "stavefejl"},
		{"cykkelservice", "cykelservice"},
		{"recieve", "receive"},
		{"seperate", "separate"},
		{"teh", "the"},
		{"progrm", "program"},
		{"Hsu", "Hus"}, // capitals are kept
		{"københavn", "København"},
		{"dont", "don't"},
	} {
		got := c.Suggest(tt.word, time.Minute)
		if !slices.Contains(got, tt.want) {
			t.Errorf("Suggest(%q) = %q, want %q in it", tt.word, got, tt.want)
		}
		if len(got) > maxSuggestions {
			t.Errorf("Suggest(%q) gave %d words", tt.word, len(got))
		}
	}
	if got := c.Suggest("qqzzxxqq", time.Minute); len(got) != 0 {
		t.Errorf("nonsense gave %q", got)
	}
	if got := c.Suggest("dosen’t", time.Minute); !slices.Contains(got, "doesn’t") {
		t.Errorf("the ’ should be kept: %q", got)
	}
}

func TestSuggestStopsInTime(t *testing.T) {
	c := checker(t)
	start := time.Now()
	c.Suggest("datamatikeruddanelsensprogrammeringsprogg", 100*time.Millisecond)
	if took := time.Since(start); took > time.Second {
		t.Errorf("took %v", took)
	}
}

func TestIgnore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notat", "ignored.txt")
	c := checker(t)
	c.ignored.path = path
	if wrong(c, "filtræ") == "" {
		t.Fatal("filtræ should be marked")
	}
	for _, w := range []string{"filtræ", "Filtræ", "husset"} {
		if err := c.Ignore(w); err != nil {
			t.Fatal(err)
		}
	}
	if got := wrong(c, "filtræ Filtræ husset hvofor"); got != "hvofor" {
		t.Errorf("marked %q after ignoring", got)
	}
	text, _ := os.ReadFile(path)
	if string(text) != "filtræ\nhusset\n" {
		t.Errorf("file = %q", text)
	}

	// After a restart, with a line added by hand without a line break.
	os.WriteFile(path, append(text, "hvofor"...), 0o644)
	if c.ignored, _ = loadIgnored(path); wrong(c, "filtræ husset hvofor") != "" {
		t.Error("ignored words should be read from the file")
	}
	if err := c.Ignore("cykkel"); err != nil {
		t.Fatal(err)
	}
	if text, _ = os.ReadFile(path); !strings.HasSuffix(string(text), "\nhvofor\ncykkel\n") {
		t.Errorf("file = %q", text)
	}
}

func TestIgnoredFileProblem(t *testing.T) {
	c, err := Load(t.TempDir()) // a folder can't be read as a file
	if err == nil || c == nil {
		t.Fatalf("want a checker and an error, got %v, %v", c, err)
	}
	if err := c.Ignore("husset"); err == nil {
		t.Error("saving should fail")
	}
	if wrong(c, "husset") != "" {
		t.Error("the word should still be ignored until notat closes")
	}
}
