// Package keymap holds notat's keybinds: the defaults, the descriptions
// shown in the help, and the user's changes from config.toml.
package keymap

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Action is something a keybind does. Its name is the key used in the
// [keybinds] section of config.toml.
type Action string

const (
	Save           Action = "save"
	Quit           Action = "quit"
	ToggleFiletree Action = "toggle_filetree"
	SwitchFocus    Action = "switch_focus"
	OpenFolder     Action = "open_folder"
	Help           Action = "help"
	Cheatsheet     Action = "cheatsheet"
	FindNote       Action = "find_note"
	SearchNotes    Action = "search_notes"
	Backlinks      Action = "backlinks"
	CloseTab       Action = "close_tab"
	PrevTab        Action = "prev_tab"
	NextTab        Action = "next_tab"
	MoveTabLeft    Action = "move_tab_left"
	MoveTabRight   Action = "move_tab_right"
	ToggleSplit    Action = "toggle_split"
	OpenBeside     Action = "open_beside"
	ThemePicker    Action = "theme_picker"
	GitPull        Action = "git_pull"
	GitPush        Action = "git_push"

	TreeUp       Action = "tree_up"
	TreeDown     Action = "tree_down"
	TreeOpen     Action = "tree_open"
	TreeClose    Action = "tree_close"
	NewNote      Action = "new_note"
	NewFolder    Action = "new_folder"
	Rename       Action = "rename"
	DeleteItem   Action = "delete"
	CopyItem     Action = "copy_item"
	PasteItem    Action = "paste_item"
	Duplicate    Action = "duplicate_item"
	MoveItem     Action = "move_item"
	Undo         Action = "undo"
	Redo         Action = "redo"
	SelectAll    Action = "select_all"
	Copy         Action = "copy"
	WordLeft     Action = "word_left"
	WordRight    Action = "word_right"
	JumpUp       Action = "jump_up"
	JumpDown     Action = "jump_down"
	DeleteWord   Action = "delete_word"
	FollowLink   Action = "follow_link"
	DocStart     Action = "doc_start"
	DocEnd       Action = "doc_end"
	CursorAbove  Action = "cursor_above"
	CursorBelow  Action = "cursor_below"
	MoveLineUp   Action = "move_line_up"
	MoveLineDown Action = "move_line_down"
)

// TabActions go to tab 1 to 9, in order.
var TabActions = [9]Action{"tab_1", "tab_2", "tab_3", "tab_4", "tab_5", "tab_6", "tab_7", "tab_8", "tab_9"}

// Context is where a keybind works.
type Context int

const (
	General  Context = iota // everywhere in the main screen
	Tree                    // file tree has focus
	Editor                  // editor has focus
	Switcher                // folder switcher is open (fixed keys only)
	Finder                  // Find note or Search in notes is open (fixed keys only)
)

// Names of the contexts, as shown in the help.
var ContextNames = map[Context]string{
	General:  "General",
	Tree:     "File tree",
	Editor:   "Editor",
	Switcher: "Folder switcher",
	Finder:   "Find note and Search in notes",
}

// Binding is one row in the help: an action that can be changed, or a
// fixed key (Action is empty) that is only listed.
type Binding struct {
	Action      Action
	Context     Context
	Description string
	Keys        []string
}

// Defaults lists every keybind in the order the help shows them.
var Defaults = []Binding{
	{Save, General, "Save note", []string{"ctrl+s"}},
	{Quit, General, "Quit notat", []string{"ctrl+q"}},
	{ToggleFiletree, General, "Show or hide the file tree", []string{"ctrl+b"}},
	{SwitchFocus, General, "Switch between file tree and editor", []string{"ctrl+e"}},
	{OpenFolder, General, "Open another folder", []string{"ctrl+o"}},
	{Help, General, "Show keybinds", []string{"f1"}},
	{Cheatsheet, General, "Show markdown cheatsheet", []string{"f2"}},
	{FindNote, General, "Find note or folder by name", []string{"ctrl+p"}},
	// Not Ctrl+Shift+F: many terminals (Alacritty, GNOME Terminal, Konsole)
	// use it for their own search, so it never reaches notat.
	{SearchNotes, General, "Search words in all notes", []string{"ctrl+f"}},
	{Backlinks, General, "Show notes that link to this note", []string{"ctrl+l"}},
	{TabActions[0], General, "Go to tab 1", []string{"alt+1"}},
	{TabActions[1], General, "Go to tab 2", []string{"alt+2"}},
	{TabActions[2], General, "Go to tab 3", []string{"alt+3"}},
	{TabActions[3], General, "Go to tab 4", []string{"alt+4"}},
	{TabActions[4], General, "Go to tab 5", []string{"alt+5"}},
	{TabActions[5], General, "Go to tab 6", []string{"alt+6"}},
	{TabActions[6], General, "Go to tab 7", []string{"alt+7"}},
	{TabActions[7], General, "Go to tab 8", []string{"alt+8"}},
	{TabActions[8], General, "Go to tab 9", []string{"alt+9"}},
	{CloseTab, General, "Close tab", []string{"alt+q"}},
	{ThemePicker, General, "Pick a colour theme", []string{"f3"}},
	{GitPull, General, "Git: pull", []string{"alt+p"}},
	{GitPush, General, "Git: stage, commit and push", []string{"alt+shift+p"}},
	{PrevTab, General, "Go to the tab on the left, or the file tree", []string{"alt+left"}},
	{NextTab, General, "Go to the tab on the right; from the tree, tab 1", []string{"alt+right"}},
	{MoveTabLeft, General, "Move tab left", []string{"alt+shift+left"}},
	{MoveTabRight, General, "Move tab right", []string{"alt+shift+right"}},
	{ToggleSplit, General, "Show two tabs side by side, or one", []string{"alt+shift+t"}},

	{TreeUp, Tree, "Move up", []string{"up"}},
	{TreeDown, Tree, "Move down", []string{"down"}},
	{TreeOpen, Tree, "Open note / expand folder", []string{"enter", "right"}},
	{TreeClose, Tree, "Collapse folder / go to parent", []string{"left"}},
	{NewNote, Tree, "New note", []string{"f"}},
	{NewFolder, Tree, "New folder", []string{"F"}},
	{Rename, Tree, "Rename", []string{"r"}},
	{DeleteItem, Tree, "Move to trash", []string{"d"}},
	{CopyItem, Tree, "Copy note or folder", []string{"c"}},
	{PasteItem, Tree, "Paste the copied note or folder here", []string{"p"}},
	{Duplicate, Tree, "Duplicate note or folder", []string{"alt+d"}},
	{MoveItem, Tree, "Move note or folder to another folder", []string{"m"}},
	{OpenBeside, Tree, "Open note next to the open note (also in Find note)", []string{"alt+shift+enter"}},

	{Undo, Editor, "Undo", []string{"ctrl+z"}},
	{Redo, Editor, "Redo", []string{"ctrl+y", "ctrl+shift+z"}},
	{SelectAll, Editor, "Select all", []string{"ctrl+a"}},
	{Copy, Editor, "Copy selection", []string{"ctrl+c"}},
	{WordLeft, Editor, "Jump to previous word", []string{"ctrl+left"}},
	{WordRight, Editor, "Jump to next word", []string{"ctrl+right"}},
	{JumpUp, Editor, "Jump 10 lines up", []string{"ctrl+up"}},
	{JumpDown, Editor, "Jump 10 lines down", []string{"ctrl+down"}},
	{DocStart, Editor, "Go to the start of the note", []string{"ctrl+alt+up"}},
	{DocEnd, Editor, "Go to the end of the note", []string{"ctrl+alt+down"}},
	{MoveLineUp, Editor, "Move line or selected lines up", []string{"alt+up"}},
	{MoveLineDown, Editor, "Move line or selected lines down", []string{"alt+down"}},
	{CursorAbove, Editor, "Add a cursor on the line above", []string{"alt+shift+up"}},
	{CursorBelow, Editor, "Add a cursor on the line below", []string{"alt+shift+down"}},
	{DeleteWord, Editor, "Delete word before the cursor", []string{"ctrl+backspace", "ctrl+h"}},
	// Not Ctrl+Enter: many terminals send it as a plain Enter.
	{FollowLink, Editor, "Follow the link under the cursor", []string{"ctrl+g"}},
	{"", Editor, "Move cursor", []string{"up", "down", "left", "right"}},
	{"", Editor, "Start / end of line", []string{"home", "end"}},
	{"", Editor, "Page up / down", []string{"pgup", "pgdown"}},
	{"", Editor, "Select text (Shift works with every move key)", []string{"shift+arrows"}},
	{"", Editor, "New line", []string{"enter"}},
	{"", Editor, "Indent", []string{"tab"}},
	{"", Editor, "Pick a suggested note after [[", []string{"up", "down", "enter", "tab"}},
	{"", Editor, "Pick a correction for a misspelled word", []string{"up", "down", "enter"}},
	{"", Editor, "Ignore a misspelled word, when corrections are shown", []string{"alt+i"}},
	{"", Editor, "Delete character", []string{"backspace", "delete"}},
	{"", Editor, "Back to one cursor", []string{"esc"}},

	{"", Switcher, "Pick a folder", []string{"up", "down"}},
	{"", Switcher, "Open folder", []string{"enter"}},
	{"", Switcher, "Remove from list", []string{"delete"}},
	{"", Switcher, "Switch between list and path", []string{"tab"}},
	{"", Switcher, "Close", []string{"esc"}},

	{"", Finder, "Pick a result", []string{"up", "down", "pgup", "pgdown"}},
	{"", Finder, "Open note or folder", []string{"enter"}},
	{"", Finder, "Close", []string{"esc"}},
}

// reserved keys always keep their fixed meaning in dialogs and the editor.
var reserved = []string{
	"esc", "enter", "tab", "shift+tab", "backspace", "delete",
	"up", "down", "left", "right", "home", "end", "pgup", "pgdown",
	"shift+up", "shift+down", "shift+left", "shift+right",
	"shift+home", "shift+end", "shift+pgup", "shift+pgdown", "space",
}

// Keymap is the keybinds in use.
type Keymap struct {
	bindings []Binding
}

// New returns the default keymap with the user's changes applied. Changes
// that can't be used are reported and the default is kept.
func New(changes map[string]any) (Keymap, []error) {
	km := Keymap{bindings: slices.Clone(Defaults)}
	var errs []error

	names := make([]string, 0, len(changes))
	for name := range changes {
		names = append(names, name)
	}
	slices.Sort(names) // report errors in a stable order

	// Apply every change that can be read, then undo the ones that clash,
	// so swapping two keys works.
	changed := map[int]bool{}
	for _, name := range names {
		i := km.index(Action(name))
		if i < 0 {
			errs = append(errs, fmt.Errorf("keybind %q doesn't exist", name))
			continue
		}
		keys, err := parseValue(changes[name])
		if err != nil {
			errs = append(errs, fmt.Errorf("keybind %s: %v, using %s", name, err, Display(km.bindings[i].Keys)))
			continue
		}
		km.bindings[i].Keys = keys
		changed[i] = true
	}
	for clash := true; clash; {
		clash = false
		for i := range km.bindings {
			if !changed[i] {
				continue
			}
			if err := km.check(i, km.bindings[i].Keys); err != nil {
				km.bindings[i].Keys = Defaults[i].Keys
				delete(changed, i)
				errs = append(errs, fmt.Errorf("keybind %s: %v, using %s", km.bindings[i].Action, err, Display(Defaults[i].Keys)))
				clash = true
				break
			}
		}
	}
	return km, errs
}

func (km Keymap) index(a Action) int {
	if a == "" {
		return -1
	}
	for i, b := range km.bindings {
		if b.Action == a {
			return i
		}
	}
	return -1
}

// parseValue reads a config value: one key, or a list of keys.
func parseValue(v any) ([]string, error) {
	var raw []string
	switch v := v.(type) {
	case string:
		raw = []string{v}
	case []any:
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("%v isn't a key name", item)
			}
			raw = append(raw, s)
		}
	default:
		return nil, fmt.Errorf("%v isn't a key name", v)
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("no key given")
	}
	keys := make([]string, len(raw))
	for i, r := range raw {
		k, err := Normalize(r)
		if err != nil {
			return nil, err
		}
		keys[i] = k
	}
	return keys, nil
}

// check reports why binding i can't use keys.
func (km Keymap) check(i int, keys []string) error {
	ctx := km.bindings[i].Context
	for _, k := range keys {
		if ctx != Tree && slices.Contains(reserved, k) {
			return fmt.Errorf("%s is needed for editing and dialogs", Display([]string{k}))
		}
		if ctx != Tree && isTyping(k) {
			return fmt.Errorf("%s would stop that character from being typed", Display([]string{k}))
		}
		for j, other := range km.bindings {
			if j == i || !overlaps(ctx, other.Context) || !slices.Contains(other.Keys, k) {
				continue
			}
			by := string(other.Action)
			if by == "" {
				by = strings.ToLower(other.Description)
			}
			return fmt.Errorf("%s is already used by %s", Display([]string{k}), by)
		}
	}
	return nil
}

// overlaps reports whether keys in two contexts can clash. General keys
// work in the tree and the editor too.
func overlaps(a, b Context) bool {
	if a == Switcher || b == Switcher || a == Finder || b == Finder {
		return false
	}
	return a == b || a == General || b == General
}

// isTyping reports whether key is a plain character that the editor types.
func isTyping(key string) bool {
	return utf8.RuneCountInString(key) == 1
}

// Match returns the action that key does in ctx, checking General first.
func (km Keymap) Match(ctx Context, key string) Action {
	for _, c := range []Context{General, ctx} {
		for _, b := range km.bindings {
			if b.Action != "" && b.Context == c && slices.Contains(b.Keys, key) {
				return b.Action
			}
		}
	}
	return ""
}

// Keys returns the keys for an action.
func (km Keymap) Keys(a Action) []string {
	if i := km.index(a); i >= 0 {
		return km.bindings[i].Keys
	}
	return nil
}

// Bindings returns every keybind in help order.
func (km Keymap) Bindings() []Binding {
	return km.bindings
}

var keyNames = []string{
	"enter", "tab", "esc", "backspace", "delete", "insert", "space",
	"up", "down", "left", "right", "home", "end", "pgup", "pgdown",
	"f1", "f2", "f3", "f4", "f5", "f6", "f7", "f8", "f9", "f10", "f11", "f12",
}

// Normalize checks a key name like "Ctrl+S" and returns it the way the
// terminal reports it ("ctrl+s"). "shift+f" becomes "F".
func Normalize(key string) (string, error) {
	parts := strings.Split(strings.TrimSpace(key), "+")
	if len(parts) > 1 && parts[len(parts)-1] == "" && len(parts) > 2 && parts[len(parts)-2] == "" {
		parts = append(parts[:len(parts)-2], "+") // "ctrl++"
	}
	base := parts[len(parts)-1]
	var ctrl, alt, shift bool
	for _, p := range parts[:len(parts)-1] {
		switch strings.ToLower(p) {
		case "ctrl":
			ctrl = true
		case "alt":
			alt = true
		case "shift":
			shift = true
		default:
			return "", fmt.Errorf("%q isn't a key name (unknown modifier %q)", key, p)
		}
	}
	lower := strings.ToLower(base)
	switch {
	case slices.Contains(keyNames, lower):
		base = lower
	case utf8.RuneCountInString(base) == 1:
		if ctrl || alt {
			base = strings.ToLower(base)
		} else if shift {
			base, shift = strings.ToUpper(base), false
		}
	default:
		return "", fmt.Errorf("%q isn't a key name", key)
	}
	var b strings.Builder
	if ctrl {
		b.WriteString("ctrl+")
	}
	if alt {
		b.WriteString("alt+")
	}
	if shift {
		b.WriteString("shift+")
	}
	b.WriteString(base)
	return b.String(), nil
}

var displayNames = map[string]string{
	"pgup": "PgUp", "pgdown": "PgDn", "esc": "Esc", "f1": "F1", "f2": "F2",
	"f3": "F3", "f4": "F4", "f5": "F5", "f6": "F6", "f7": "F7", "f8": "F8",
	"f9": "F9", "f10": "F10", "f11": "F11", "f12": "F12",
	"up": "↑", "down": "↓", "left": "←", "right": "→",
}

// Display formats keys for people: "ctrl+shift+z" becomes "Ctrl+Shift+Z".
func Display(keys []string) string {
	out := make([]string, len(keys))
	for i, key := range keys {
		parts := strings.Split(key, "+")
		if strings.HasSuffix(key, "++") {
			parts = append(parts[:len(parts)-2], "+")
		}
		for j, p := range parts {
			switch {
			case displayNames[p] != "":
				parts[j] = displayNames[p]
			case j == len(parts)-1 && utf8.RuneCountInString(p) == 1 && len(parts) == 1:
				// A plain character stays as typed: f, F, ?
			default:
				parts[j] = strings.ToUpper(p[:1]) + p[1:]
			}
		}
		out[i] = strings.Join(parts, "+")
	}
	return strings.Join(out, " / ")
}

// ConfigTemplate is the [keybinds] section notat writes into a new
// config.toml: a short explanation and every keybind that can be changed,
// commented out, with its default key.
func ConfigTemplate() string {
	var b strings.Builder
	b.WriteString(`# Keybinds
# To change a keybind, remove the # in front of it and set a new key.
# Only the keybinds you change need to be here; the rest use the defaults.
#   One key:      save = "ctrl+w"
#   Several keys: redo = ["ctrl+y", "ctrl+shift+z"]
# Keys are written like ctrl+s, alt+enter, shift+f (or F), f1, up, pgdown.
# Restart notat after changing keybinds. Press F1 in notat to see them all.
[keybinds]
`)
	ctx := Context(-1)
	for _, bind := range Defaults {
		if bind.Action == "" {
			continue
		}
		if bind.Context != ctx {
			ctx = bind.Context
			fmt.Fprintf(&b, "\n# %s\n", ContextNames[ctx])
		}
		fmt.Fprintf(&b, "# %s = %s\n", bind.Action, tomlKeys(bind.Keys))
	}

	b.WriteString("\n# These keys can't be changed, because editing and dialogs need them:\n")
	ctx = Context(-1)
	for _, bind := range Defaults {
		if bind.Action != "" {
			continue
		}
		if bind.Context != ctx {
			ctx = bind.Context
			fmt.Fprintf(&b, "#\n# %s\n", ContextNames[ctx])
		}
		fmt.Fprintf(&b, "#   %-30s %s\n", Display(bind.Keys), bind.Description)
	}
	return b.String()
}

func tomlKeys(keys []string) string {
	quoted := make([]string, len(keys))
	for i, k := range keys {
		quoted[i] = fmt.Sprintf("%q", k)
	}
	if len(quoted) == 1 {
		return quoted[0]
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}
