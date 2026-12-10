package editor

import (
	"testing"

	"github.com/SimonFrom/notat/internal/links"
)

func TestFindHeading(t *testing.T) {
	e := newEditor("# Top\n```\n## Next steps\n```\n## Next   Steps ##", 40, 10)
	if pos, ok := e.FindHeading("next steps"); !ok || pos.Line != 4 {
		t.Errorf("FindHeading = %v, %v; want line 4 (not the one in code)", pos, ok)
	}
	if _, ok := e.FindHeading("missing"); ok {
		t.Error("missing heading found")
	}
}

func TestLinkQueryAndComplete(t *testing.T) {
	e := newEditor("", 40, 10)
	e.Insert("a [[Pl")
	q, start, ok := e.LinkQuery()
	if !ok || q != "Pl" || start != (Pos{0, 4}) {
		t.Fatalf("LinkQuery = %q %v %v", q, start, ok)
	}
	e.CompleteLink(start, "Plan")
	if e.Text() != "a [[Plan]]" || e.Cursor() != (Pos{0, 10}) {
		t.Errorf("Text = %q, cursor %v", e.Text(), e.Cursor())
	}
	if _, _, ok := e.LinkQuery(); ok {
		t.Error("a closed link has no query")
	}
	e.Undo()
	if e.Text() != "a [[Pl" {
		t.Errorf("undo: %q", e.Text())
	}

	// ]] typed already is reused.
	e = newEditor("[[]]", 40, 10)
	e.Right(false)
	e.Right(false)
	_, start, _ = e.LinkQuery()
	e.CompleteLink(start, "Note")
	if e.Text() != "[[Note]]" || e.Cursor() != (Pos{0, 8}) {
		t.Errorf("Text = %q, cursor %v", e.Text(), e.Cursor())
	}

	for _, text := range []string{"![[img", "[[a|b", "[[a#h"} {
		e = newEditor(text, 40, 10)
		e.End(false)
		if _, _, ok := e.LinkQuery(); ok {
			t.Errorf("%q should not suggest notes", text)
		}
	}
}

func TestMissingLinksGreyedOut(t *testing.T) {
	e := newEditor("x\n[[Here]] [[Gone]]", 40, 10)
	e.LinkExists = func(l links.Link) bool { return l.Target == "Here" }
	cells := e.cells(1)
	colour := map[string]string{}
	for _, c := range cells {
		colour[c.text] = c.style.FG
	}
	if colour["H"] != wikiStyle.FG || colour["G"] != missingLinkStyle.FG {
		t.Errorf("colours: Here %q, Gone %q", colour["H"], colour["G"])
	}
}

func TestLinkAtCursorSkipsCode(t *testing.T) {
	e := newEditor("```\n[[a]]\n```\n[[b]]", 40, 10)
	e.Down(false)
	if _, ok := e.LinkAtCursor(); ok {
		t.Error("links in code blocks can't be followed")
	}
	e.Down(false)
	e.Down(false)
	if l, ok := e.LinkAtCursor(); !ok || l.Target != "b" {
		t.Errorf("LinkAtCursor = %+v %v", l, ok)
	}
}
