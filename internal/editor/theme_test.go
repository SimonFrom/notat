package editor

import (
	"strings"
	"testing"

	"github.com/SimonFrom/notat/internal/theme"
)

func useNord(t *testing.T) {
	th, _ := theme.Load("", "nord")
	SetTheme(th)
	t.Cleanup(func() {
		d, _ := theme.Load("", theme.Default)
		SetTheme(d)
	})
}

func TestTags(t *testing.T) {
	useNord(t)
	for _, c := range []struct {
		line string
		tags []string
	}{
		{"a #tag and #two/sub-x", []string{"#tag", "#two/sub-x"}},
		{"#123 issue#5 #", nil},
		{"# not a tag", nil},
		{"#1st", []string{"#1st"}},
	} {
		var got []string
		cur := ""
		for _, cl := range previewLine([]rune(c.line), kindText, 80) {
			if cl.style == tagStyle {
				cur += cl.text
			} else if cur != "" {
				got, cur = append(got, cur), ""
			}
		}
		if cur != "" {
			got = append(got, cur)
		}
		if strings.Join(got, ",") != strings.Join(c.tags, ",") {
			t.Errorf("%q: tags %v, want %v", c.line, got, c.tags)
		}
	}
}

func TestThemedSelection(t *testing.T) {
	useNord(t)
	e := New()
	e.SetText("hello")
	e.SetSize(20, 3)
	e.Focus()
	e.MoveTo(Pos{0, 0}, false)
	e.MoveTo(Pos{0, 3}, true)
	out, _, _, _ := e.View()
	if !strings.Contains(out, "48;2;67;76;94mhel") {
		t.Errorf("selection should use the theme's background: %q", out)
	}
}
