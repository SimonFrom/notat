package search

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func cand(path string) Candidate {
	return Candidate{Text: path, NameStart: strings.LastIndex(path, "/") + 1}
}

func TestFuzzyMatches(t *testing.T) {
	cases := []struct {
		query, text string
		ok          bool
	}{
		{"mtg", "Meetings/2026-12 team", true},
		{"MTG", "meetings", true},
		{"team meet", "Meetings/2026-12 team", false}, // letters must be in order
		{"meet team", "Meetings/2026-12 team", true},
		{"xyz", "Meetings", false},
		{"", "anything", true},
		{"æø", "Bøger/æble og øl", true},
	}
	for _, c := range cases {
		if _, _, ok := Fuzzy(c.query, c.text, 0); ok != c.ok {
			t.Errorf("Fuzzy(%q, %q) ok = %v, want %v", c.query, c.text, ok, c.ok)
		}
	}
}

func TestFuzzyPositions(t *testing.T) {
	_, pos, ok := Fuzzy("tm", "Meetings/team", 9)
	if !ok || pos[0] != 9 || pos[1] != 12 {
		t.Errorf("positions = %v, want the match in the name [9 12]", pos)
	}
}

func TestRankOrder(t *testing.T) {
	notes := []Candidate{
		cand("Archive/old notes/plan"),
		cand("Projects/notat/Plan"),
		cand("plan"),
		cand("Planning/weekly"),
		cand("Explain lag notes"),
	}
	got := Rank("plan", notes)
	var order []string
	for _, r := range got {
		order = append(order, notes[r.Index].Text)
	}
	// Exact name first, then names that are "plan", then a folder match,
	// then a scattered match.
	want := "plan,Projects/notat/Plan,Archive/old notes/plan,Planning/weekly,Explain lag notes"
	if strings.Join(order, ",") != want {
		t.Errorf("order = %v\nwant    %s", order, want)
	}
}

func TestRankPrefersWordStartsAndRuns(t *testing.T) {
	notes := []Candidate{cand("abcxmxtxg"), cand("Meeting team group")}
	got := Rank("mtg", notes)
	if notes[got[0].Index].Text != "Meeting team group" {
		t.Errorf("word starts should win: %v", got)
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestNotes(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "a.md"), "Budget for the meeting\nnothing here\nmeeting only\r\nBUDGET MEETING again")
	write(t, filepath.Join(root, "sub", "b.md"), "the meeting budget")
	write(t, filepath.Join(root, ".obsidian", "c.md"), "meeting budget")
	write(t, filepath.Join(root, "d.txt"), "meeting budget")
	write(t, filepath.Join(root, "e.md"), "unrelated")

	res, err := Notes(context.Background(), root, "meeting budget", 100)
	if err != nil {
		t.Fatal(err)
	}
	if res.Matches != 3 || res.Notes != 2 || len(res.Hits) != 3 {
		t.Fatalf("result = %+v", res)
	}
	h := res.Hits[0]
	if filepath.Base(h.Path) != "a.md" || h.Line != 0 || h.Text != "Budget for the meeting" {
		t.Errorf("first hit = %+v", h)
	}
	if len(h.Ranges) != 2 || h.Ranges[0] != [2]int{0, 6} || h.Ranges[1] != [2]int{15, 22} {
		t.Errorf("ranges = %v", h.Ranges)
	}
	if res.Hits[1].Line != 3 {
		t.Errorf("windows line endings should not shift lines: %+v", res.Hits[1])
	}
}

func TestNotesLimitAndCancel(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "a.md"), strings.Repeat("word\n", 50))
	res, err := Notes(context.Background(), root, "word", 10)
	if err != nil || len(res.Hits) != 10 || res.Matches != 50 {
		t.Errorf("limit: %d hits, %d matches, %v", len(res.Hits), res.Matches, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Notes(ctx, root, "word", 10); err == nil {
		t.Error("a cancelled search should stop")
	}
	if res, _ := Notes(context.Background(), root, "   ", 10); res.Matches != 0 {
		t.Error("an empty query finds nothing")
	}
}

func TestMatchLineUnicode(t *testing.T) {
	ranges, ok := MatchLine("Ærø og ÆRØ", Words("ærø"))
	if !ok || len(ranges) != 2 || ranges[1] != [2]int{7, 10} {
		t.Errorf("ranges = %v, ok = %v", ranges, ok)
	}
}

func TestBacklinks(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"Target.md":     "[[Target]] links to itself",
		"a.md":          "see [[target]] and [[Other]]\nnothing\n[[Target#Plan|plan]] [[Target]]",
		"sub/b.md":      "[md link](../Target.md)",
		"c.md":          "```\n[[Target]]\n```\n`[[Target]]`",
		".hidden/d.md":  "[[Target]]",
		"sub/Target.md": "",
		"e.md":          "[[sub/Target]]",
	}
	for name, text := range files {
		p := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	res, err := Backlinks(context.Background(), root, filepath.Join(root, "Target.md"), 100)
	if err != nil {
		t.Fatal(err)
	}
	if res.Notes != 2 || res.Matches != 3 || len(res.Hits) != 3 {
		t.Fatalf("got %d notes, %d matches: %+v", res.Notes, res.Matches, res.Hits)
	}
	if h := res.Hits[1]; h.Line != 2 || len(h.Ranges) != 2 || h.Ranges[0] != [2]int{0, 20} {
		t.Errorf("hit = %+v", h)
	}
}
