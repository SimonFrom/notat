// Package theme holds notat's colour themes: the built-in ones and the
// user's own TOML files in the themes folder.
package theme

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Default is the theme used when none is chosen: the terminal's colours.
const Default = "terminal"

// Role is what a colour is used for.
type Role struct {
	Name, About string
}

// Roles lists every colour a theme can set, in the order they're shown.
var Roles = []Role{
	{"text", "normal text"},
	{"background", "background of the whole app"},
	{"faint", "hints, front matter, done tasks (empty: dimmed text)"},
	{"separator", "lines between panes, rules"},
	{"heading", "all heading levels at once"},
	{"heading1", "level 1 headings"},
	{"heading2", "level 2 headings"},
	{"heading3", "level 3 headings"},
	{"heading4", "level 4 headings"},
	{"heading5", "level 5 headings"},
	{"heading6", "level 6 headings"},
	{"bold", "bold text"},
	{"italic", "italic text"},
	{"highlight", "background of ==highlights=="},
	{"highlight_text", "text of ==highlights=="},
	{"code", "background of code"},
	{"code_keyword", "keywords in code blocks"},
	{"code_string", "strings in code blocks"},
	{"code_comment", "comments in code blocks"},
	{"code_number", "numbers in code blocks"},
	{"code_type", "types and class names in code blocks"},
	{"code_function", "function names in code blocks"},
	{"code_operator", "operators in code blocks"},
	{"section_black", "background of ```black sections"},
	{"section_black_text", "text of ```black sections"},
	{"section_grey", "background of ```grey sections"},
	{"section_grey_text", "text of ```grey sections"},
	{"section_blue", "background of ```blue sections"},
	{"section_blue_text", "text of ```blue sections"},
	{"section_red", "background of ```red sections"},
	{"section_red_text", "text of ```red sections"},
	{"quote", "the bar in front of quotes"},
	{"list_marker", "bullets, numbers and task boxes"},
	{"link", "markdown links"},
	{"wikilink", "[[wikilinks]]"},
	{"missing_link", "links to notes that don't exist"},
	{"tag", "#tags"},
	{"selection", "background of selected text (empty: reversed)"},
	{"line_number", "line numbers"},
	{"cursor_line", "the cursor line's number"},
	{"match", "matched letters in search results"},
	{"folder", "folders in the file tree, section titles"},
	{"open_note", "the open note in the file tree"},
	{"tree_selected", "background of the selected row (empty: reversed)"},
	{"unfocused_selected", "background of the selected row when another part has focus"},
	{"tab_active", "background of the active tab (empty: reversed)"},
	{"tab", "other tabs"},
	{"tab_beside", "the tab shown beside the active one"},
	{"bar", "background of the bottom bar"},
	{"bar_text", "text in the bottom bar"},
	{"saved", "✓ Saved"},
	{"unsaved", "● Unsaved"},
	{"message", "messages"},
	{"error", "errors"},
	{"border", "borders of popups"},
	{"popup_selected", "background of the selected row in popups (empty: reversed)"},
}

func isRole(name string) bool {
	return slices.ContainsFunc(Roles, func(r Role) bool { return r.Name == name })
}

// Theme is a set of colours, each a hex colour ("#rrggbb"), a terminal
// colour number ("0"-"255") or "" for the terminal's default.
type Theme struct {
	Name   string
	colors map[string]string
}

// Color returns the colour for role, "" if it has none.
func (t Theme) Color(role string) string {
	return t.colors[role]
}

// terminal is the look notat had before themes: the terminal's palette.
var terminal = map[string]string{
	"heading1": "13", "heading2": "12", "heading3": "14",
	"heading4": "10", "heading5": "11", "heading6": "9",
	"separator": "8", "highlight": "3", "highlight_text": "0", "code": "236",
	"quote": "8", "list_marker": "12", "link": "12", "wikilink": "14",
	"missing_link": "8", "line_number": "8", "cursor_line": "12", "match": "11",
	"folder": "12", "unfocused_selected": "8",
	"bar": "8", "bar_text": "15", "saved": "10", "unsaved": "11",
	"message": "10", "error": "9", "border": "12",
	"code_keyword": "13", "code_string": "10", "code_comment": "8", "code_number": "11",
	"code_type": "14", "code_function": "12",
}

func init() {
	for k, v := range terminalSections {
		terminal[k] = v
	}
}

// palette is the handful of colours a built-in theme is made from.
type palette struct {
	bg, bgAlt, bgSel, fg, faint                    string
	red, orange, yellow, green, cyan, blue, purple string
}

func (p palette) colors() map[string]string {
	colors := map[string]string{
		"text": p.fg, "background": p.bg, "faint": p.faint, "separator": p.bgSel,
		"heading1": p.purple, "heading2": p.blue, "heading3": p.cyan,
		"heading4": p.green, "heading5": p.yellow, "heading6": p.red,
		"bold": "", "italic": "", "highlight": p.yellow, "highlight_text": p.bg,
		"code": p.bgAlt, "quote": p.faint, "list_marker": p.blue,
		"link": p.blue, "wikilink": p.cyan, "missing_link": p.faint, "tag": p.orange,
		"selection": p.bgSel, "line_number": p.faint, "cursor_line": p.orange, "match": p.yellow,
		"folder": p.blue, "open_note": p.fg, "tree_selected": p.bgSel, "unfocused_selected": p.bgAlt,
		"tab_active": p.bgSel, "tab": p.faint, "tab_beside": p.fg,
		"bar": p.bgAlt, "bar_text": p.fg, "saved": p.green, "unsaved": p.yellow,
		"message": p.green, "error": p.red, "border": p.blue, "popup_selected": p.bgSel,
		"code_keyword": p.purple, "code_string": p.green, "code_comment": p.faint, "code_number": p.orange,
		"code_type": p.yellow, "code_function": p.blue, "code_operator": p.cyan,
	}
	for k, v := range p.sections() {
		colors[k] = v
	}
	return colors
}

// withRoles puts own over colors, for a theme whose accents don't follow
// palette's usual roles.
func withRoles(colors, own map[string]string) map[string]string {
	maps.Copy(colors, own)
	return colors
}

// notatRoles gives notat's own themes their accents: yellow leads, then
// burnt orange, then teal.
func notatRoles(p palette, teal string) map[string]string {
	return withRoles(p.colors(), map[string]string{
		"heading1": p.yellow, "border": p.yellow, "folder": p.yellow, "cursor_line": p.yellow,
		"heading2": p.orange, "list_marker": p.orange, "tag": p.orange,
		"heading3": teal, "link": teal, "wikilink": teal, "code_function": teal,
	})
}

// notatDark and notatGrey keep a real blue for ```blue sections; purple
// is burnt orange, so code keywords stay in the accents.
var (
	notatDark = palette{
		bg: "#000000", bgAlt: "#1a1a1a", bgSel: "#333333", fg: "#e6e6e6", faint: "#8a8a8a",
		red: "#e5605c", orange: "#e07a2e", yellow: "#f2c14e", green: "#8cc06a",
		cyan: "#3dbdb0", blue: "#5b8fd9", purple: "#e07a2e",
	}
	notatGrey = palette{
		bg: "#2e2e2e", bgAlt: "#3a3a3a", bgSel: "#4a4a4a", fg: "#e6e6e6", faint: "#ababab",
		red: "#f58a84", orange: "#f08c4a", yellow: "#f2c14e", green: "#8cc06a",
		cyan: "#4cc9bb", blue: "#5b8fd9", purple: "#f08c4a",
	}
)

var builtin = map[string]map[string]string{
	Default: terminal,
	// A black section can't be darker than a black background, so it is
	// lifted above the code background instead.
	"notat-dark": withRoles(notatRoles(notatDark, notatDark.cyan), map[string]string{"section_black": "#262626"}),
	"notat-grey": notatRoles(notatGrey, notatGrey.cyan),
	"catppuccin-mocha": palette{
		bg: "#1e1e2e", bgAlt: "#313244", bgSel: "#45475a", fg: "#cdd6f4", faint: "#7f849c",
		red: "#f38ba8", orange: "#fab387", yellow: "#f9e2af", green: "#a6e3a1",
		cyan: "#94e2d5", blue: "#89b4fa", purple: "#cba6f7",
	}.colors(),
	"catppuccin-latte": palette{
		bg: "#eff1f5", bgAlt: "#dce0e8", bgSel: "#bcc0cc", fg: "#4c4f69", faint: "#8c8fa1",
		red: "#d20f39", orange: "#fe640b", yellow: "#df8e1d", green: "#40a02b",
		cyan: "#179299", blue: "#1e66f5", purple: "#8839ef",
	}.colors(),
	"gruvbox-dark": palette{
		bg: "#282828", bgAlt: "#3c3836", bgSel: "#504945", fg: "#ebdbb2", faint: "#928374",
		red: "#fb4934", orange: "#fe8019", yellow: "#fabd2f", green: "#b8bb26",
		cyan: "#8ec07c", blue: "#83a598", purple: "#d3869b",
	}.colors(),
	"gruvbox-light": palette{
		bg: "#fbf1c7", bgAlt: "#ebdbb2", bgSel: "#d5c4a1", fg: "#3c3836", faint: "#928374",
		red: "#9d0006", orange: "#af3a03", yellow: "#b57614", green: "#79740e",
		cyan: "#427b58", blue: "#076678", purple: "#8f3f71",
	}.colors(),
	"nord": palette{
		bg: "#2e3440", bgAlt: "#3b4252", bgSel: "#434c5e", fg: "#d8dee9", faint: "#7b88a1",
		red: "#bf616a", orange: "#d08770", yellow: "#ebcb8b", green: "#a3be8c",
		cyan: "#88c0d0", blue: "#81a1c1", purple: "#b48ead",
	}.colors(),
	"tokyo-night": palette{
		bg: "#1a1b26", bgAlt: "#24283b", bgSel: "#33467c", fg: "#c0caf5", faint: "#565f89",
		red: "#f7768e", orange: "#ff9e64", yellow: "#e0af68", green: "#9ece6a",
		cyan: "#7dcfff", blue: "#7aa2f7", purple: "#bb9af7",
	}.colors(),
	"solarized-dark": palette{
		bg: "#002b36", bgAlt: "#073642", bgSel: "#0e4a59", fg: "#93a1a1", faint: "#657b83",
		red: "#dc322f", orange: "#cb4b16", yellow: "#b58900", green: "#859900",
		cyan: "#2aa198", blue: "#268bd2", purple: "#6c71c4",
	}.colors(),
	"solarized-light": palette{
		bg: "#fdf6e3", bgAlt: "#eee8d5", bgSel: "#ddd6c1", fg: "#586e75", faint: "#93a1a1",
		red: "#dc322f", orange: "#cb4b16", yellow: "#b58900", green: "#859900",
		cyan: "#2aa198", blue: "#268bd2", purple: "#6c71c4",
	}.colors(),
}

// Names lists the built-in themes and the themes in dir, sorted, with the
// default first. A missing dir has no themes.
func Names(dir string) []string {
	set := map[string]bool{}
	for n := range builtin {
		set[n] = true
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if n, ok := strings.CutSuffix(e.Name(), ".toml"); ok && !e.IsDir() && n != "" {
			set[n] = true
		}
	}
	var names []string
	for n := range set {
		if n != Default {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return append([]string{Default}, names...)
}

// Load returns the theme called name: a file in dir, or a built-in one.
// Mistakes in theme files are returned as problems; the theme still
// loads without the bad lines. An unknown name gives the default theme.
func Load(dir, name string) (Theme, []error) {
	if name == "" {
		name = Default
	}
	l := loader{dir: dir}
	colors := map[string]string{}
	for k, v := range terminal {
		colors[k] = v
	}
	if !l.apply(name, colors) {
		l.errs = append(l.errs, fmt.Errorf("there is no theme called %q", name))
		return Theme{Name: Default, colors: colors}, l.errs
	}
	return Theme{Name: name, colors: colors}, l.errs
}

type loader struct {
	dir     string
	errs    []error
	loading []string // names being loaded, to catch base loops
}

// apply puts the colours of theme name, after those of its base, into
// colors. It reports false if there is no such theme.
func (l *loader) apply(name string, colors map[string]string) bool {
	if slices.Contains(l.loading, name) {
		l.errs = append(l.errs, fmt.Errorf("%s.toml: base %q goes in a circle", l.loading[len(l.loading)-1], name))
		return true
	}
	l.loading = append(l.loading, name)
	defer func() { l.loading = l.loading[:len(l.loading)-1] }()

	file := filepath.Join(l.dir, name+".toml")
	data, err := os.ReadFile(file)
	switch {
	case err == nil:
		base, own := l.parse(name+".toml", string(data))
		if base != "" && !l.apply(base, colors) {
			l.errs = append(l.errs, fmt.Errorf("%s.toml: there is no base theme called %q", name, base))
		}
		layer(colors, own)
		return true
	case !errors.Is(err, os.ErrNotExist) && l.dir != "":
		l.errs = append(l.errs, fmt.Errorf("read %s: %w", file, err))
	}
	if b, ok := builtin[name]; ok {
		layer(colors, b)
		return true
	}
	return false
}

// layer puts own over colors. A heading colour colours every level the
// layer doesn't set itself.
func layer(colors, own map[string]string) {
	if h, ok := own["heading"]; ok {
		for i := 1; i <= 6; i++ {
			colors[fmt.Sprintf("heading%d", i)] = h
		}
	}
	for k, v := range own {
		if k != "heading" {
			colors[k] = v
		}
	}
}

// parse reads a theme file: key = "value" lines, # comments. Bad lines
// are skipped and reported.
func (l *loader) parse(file, text string) (base string, colors map[string]string) {
	colors = map[string]string{}
	bad := func(n int, format string, a ...any) {
		l.errs = append(l.errs, fmt.Errorf("%s line %d: %s", file, n, fmt.Sprintf(format, a...)))
	}
	for i, line := range strings.Split(text, "\n") {
		n := i + 1
		line = strings.TrimSpace(stripComment(line))
		if line == "" || line == "[colors]" {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			bad(n, "expected name = \"colour\"")
			continue
		}
		key = strings.TrimSpace(key)
		value, err := unquote(strings.TrimSpace(value))
		if err != nil {
			bad(n, "%v", err)
			continue
		}
		switch {
		case key == "base":
			base = value
		case !isRole(key):
			bad(n, "unknown colour name %q", key)
		case !validColor(value):
			bad(n, "%q is not a colour (use \"#rrggbb\" or a number 0-255)", value)
		default:
			colors[key] = strings.ToLower(value)
		}
	}
	return base, colors
}

// stripComment removes a # comment that isn't inside quotes.
func stripComment(line string) string {
	var quote rune
	for i, r := range line {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote == 0 && (r == '"' || r == '\''):
			quote = r
		case quote == 0 && r == '#':
			return line[:i]
		}
	}
	return line
}

func unquote(v string) (string, error) {
	if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
		return v[1 : len(v)-1], nil
	}
	if _, err := strconv.Atoi(v); err == nil {
		return v, nil
	}
	return "", fmt.Errorf("put the value in quotes, like \"#ff8800\"")
}

// validColor accepts "", #rgb, #rrggbb and terminal colours 0-255.
func validColor(c string) bool {
	if c == "" {
		return true
	}
	if h, ok := strings.CutPrefix(c, "#"); ok {
		if len(h) != 3 && len(h) != 6 {
			return false
		}
		_, err := strconv.ParseUint(h, 16, 32)
		return err == nil
	}
	n, err := strconv.Atoi(c)
	return err == nil && n >= 0 && n <= 255
}

// Template is a theme file that starts from base, with every colour
// listed as a comment, ready to change.
func Template(dir, base string) string {
	t, _ := Load(dir, base)
	var b strings.Builder
	fmt.Fprintf(&b, "# A notat theme. Its name is the file name. Pick it with F3.\n")
	fmt.Fprintf(&b, "# Colours are \"#rrggbb\", a terminal colour number 0-255, or \"\" for\n")
	fmt.Fprintf(&b, "# the terminal's default. Remove the # in front of a line to change it.\n\n")
	fmt.Fprintf(&b, "base = %q\n\n", base)
	for _, r := range Roles {
		v := t.Color(r.Name)
		if r.Name == "heading" {
			v = t.Color("heading1")
		}
		fmt.Fprintf(&b, "# %-18s = %-10s # %s\n", r.Name, strconv.Quote(v), r.About)
	}
	return b.String()
}
