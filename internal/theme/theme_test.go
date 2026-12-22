package theme

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuiltins(t *testing.T) {
	names := Names(t.TempDir())
	if names[0] != Default || len(names) != len(builtin) {
		t.Fatalf("names = %v", names)
	}
	for _, n := range names {
		th, errs := Load("", n)
		if len(errs) > 0 || th.Name != n {
			t.Errorf("%s: %v", n, errs)
		}
		for _, r := range Roles {
			if c := th.Color(r.Name); !validColor(c) {
				t.Errorf("%s %s = %q", n, r.Name, c)
			}
		}
	}
	if th, _ := Load("", ""); th.Color("heading1") != "13" || th.Color("background") != "" {
		t.Error("the default theme should be the old look")
	}
}

func TestOwnTheme(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "mine.toml"), []byte(strings.Join([]string{
		`# my theme`,
		`base = "nord"`,
		`heading = "#FF0000"   # all levels`,
		`heading2 = 4`,
		`link = "pink"`,
		`hedding = "#000000"`,
		`text = #ffffff`,
		`nonsense`,
	}, "\n")), 0o644)
	os.WriteFile(filepath.Join(dir, "loop.toml"), []byte(`base = "loop2"`), 0o644)
	os.WriteFile(filepath.Join(dir, "loop2.toml"), []byte(`base = "loop"`), 0o644)

	th, errs := Load(dir, "mine")
	if th.Color("heading1") != "#ff0000" || th.Color("heading2") != "4" {
		t.Errorf("headings: %q %q", th.Color("heading1"), th.Color("heading2"))
	}
	if th.Color("background") != "#2e3440" || th.Color("link") != "#81a1c1" {
		t.Error("colours left out should come from the base")
	}
	var msgs []string
	for _, e := range errs {
		msgs = append(msgs, e.Error())
	}
	all := strings.Join(msgs, "\n")
	for _, want := range []string{"mine.toml line 5:", `"pink" is not a colour`, `line 6: unknown colour name "hedding"`, "line 7: put the value in quotes", "line 8:"} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q in\n%s", want, all)
		}
	}
	if _, errs := Load(dir, "loop"); len(errs) != 1 || !strings.Contains(errs[0].Error(), "circle") {
		t.Errorf("loop: %v", errs)
	}
	if th, errs := Load(dir, "gone"); th.Name != Default || len(errs) != 1 {
		t.Errorf("unknown theme: %v %v", th.Name, errs)
	}
	if n := Names(dir); !strings.Contains(strings.Join(n, ","), "mine") {
		t.Errorf("names = %v", n)
	}
}

func TestTemplateLoads(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "copy.toml"), []byte(Template(dir, "gruvbox-dark")), 0o644)
	th, errs := Load(dir, "copy")
	if len(errs) > 0 || th.Color("background") != "#282828" {
		t.Errorf("template: %v %q", errs, th.Color("background"))
	}
	// Every line uncommented must load too.
	lines := strings.Split(Template(dir, "nord"), "\n")
	for i, l := range lines {
		if f := strings.Fields(l); len(f) > 1 && f[0] == "#" && isRole(f[1]) {
			lines[i] = strings.TrimPrefix(l, "# ")
		}
	}
	text := strings.Join(lines, "\n")
	os.WriteFile(filepath.Join(dir, "open.toml"), []byte(text), 0o644)
	if _, errs := Load(dir, "open"); len(errs) > 0 {
		t.Errorf("uncommented template: %v", errs)
	}
}

func TestSectionsAreReadable(t *testing.T) {
	for _, n := range Names(t.TempDir()) {
		th, _ := Load("", n)
		bgTheme := th.Color("background")
		for _, s := range Sections {
			bg, fg := th.Color("section_"+s), th.Color("section_"+s+"_text")
			if bg == "" || fg == "" {
				t.Errorf("%s: %s section has no colours", n, s)
				continue
			}
			if !strings.HasPrefix(bg, "#") {
				continue // terminal colours: picked by hand
			}
			if c := contrast(bg, fg); c < minContrast {
				t.Errorf("%s: %s text contrast %.1f", n, s, c)
			}
			if bg == bgTheme || bg == th.Color("code") {
				t.Errorf("%s: %s section looks like the background or code", n, s)
			}
		}
	}
}

func TestOwnThemeSections(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "mine.toml"), []byte("base = \"nord\"\nsection_blue = \"#0000ff\"\n"), 0o644)
	th, errs := Load(dir, "mine")
	nord, _ := Load("", "nord")
	if len(errs) > 0 || th.Color("section_blue") != "#0000ff" || th.Color("section_red") != nord.Color("section_red") {
		t.Errorf("own section colours: %v %q", errs, th.Color("section_red"))
	}
}

var notatThemes = []string{"notat-dark", "notat-grey"}

func TestNotatThemes(t *testing.T) {
	names := strings.Join(Names(t.TempDir()), ",")
	want := map[string]map[string]string{
		"notat-dark": {"background": "#000000", "text": "#e6e6e6", "heading1": "#f2c14e", "heading2": "#e07a2e", "heading3": "#3dbdb0"},
		"notat-grey": {"background": "#2e2e2e", "text": "#e6e6e6", "heading1": "#f2c14e", "heading2": "#f08c4a", "heading3": "#4cc9bb"},
	}
	for _, n := range notatThemes {
		if !strings.Contains(names, n) {
			t.Errorf("%s is not in the picker: %s", n, names)
		}
		th, errs := Load("", n)
		if len(errs) > 0 || th.Name != n {
			t.Fatalf("%s: %v", n, errs)
		}
		for role, c := range want[n] {
			if got := th.Color(role); got != c {
				t.Errorf("%s %s = %q, want %q", n, role, got, c)
			}
		}
		// Yellow leads, then burnt orange, then teal.
		for _, r := range []string{"border", "folder"} {
			if th.Color(r) != th.Color("heading1") {
				t.Errorf("%s %s should be yellow", n, r)
			}
		}
		for _, r := range []string{"tag", "list_marker"} {
			if th.Color(r) != th.Color("heading2") {
				t.Errorf("%s %s should be burnt orange", n, r)
			}
		}
		for _, r := range []string{"link", "wikilink"} {
			if th.Color(r) != th.Color("heading3") {
				t.Errorf("%s %s should be teal", n, r)
			}
		}
	}
}

func TestNotatThemesReadable(t *testing.T) {
	on := map[string][]string{
		"background": {"text", "faint", "heading1", "heading2", "heading3", "heading4", "heading5", "heading6",
			"link", "wikilink", "missing_link", "tag", "list_marker", "line_number", "cursor_line",
			"match", "folder", "open_note", "tab", "tab_beside"},
		"code": {"text", "code_keyword", "code_string", "code_comment", "code_number",
			"code_type", "code_function", "code_operator"},
		"bar":       {"bar_text", "saved", "unsaved", "message", "error"},
		"selection": {"text"},
	}
	for _, n := range notatThemes {
		th, _ := Load("", n)
		for bg, roles := range on {
			for _, r := range roles {
				if c := contrast(th.Color(bg), th.Color(r)); c < minContrast {
					t.Errorf("%s: %s on %s has contrast %.1f", n, r, bg, c)
				}
			}
		}
	}
}

func TestNotatThemeAsBase(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "mine.toml"), []byte("base = \"notat-grey\"\nlink = \"#ff0000\"\n"), 0o644)
	th, errs := Load(dir, "mine")
	if len(errs) > 0 || th.Color("background") != "#2e2e2e" || th.Color("link") != "#ff0000" {
		t.Errorf("base notat-grey: %v %q %q", errs, th.Color("background"), th.Color("link"))
	}
}
