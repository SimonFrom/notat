package keymap

import (
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestDefaultsHaveNoClashes(t *testing.T) {
	km, errs := New(nil)
	if len(errs) > 0 {
		t.Fatalf("errors: %v", errs)
	}
	for i, b := range km.Bindings() {
		if b.Action == "" {
			continue
		}
		if err := km.check(i, b.Keys); err != nil {
			t.Errorf("default %s: %v", b.Action, err)
		}
	}
}

func TestMatch(t *testing.T) {
	km, _ := New(nil)
	cases := []struct {
		ctx  Context
		key  string
		want Action
	}{
		{Editor, "ctrl+s", Save},
		{Tree, "ctrl+s", Save},
		{Tree, "f", NewNote},
		{Editor, "f", ""}, // typed, not a keybind
		{Editor, "ctrl+z", Undo},
		{Tree, "ctrl+z", ""},
		{Tree, "enter", TreeOpen},
		{Tree, "right", TreeOpen},
		{Editor, "ctrl+shift+z", Redo},
		{Editor, "ctrl+backspace", DeleteWord},
		{Editor, "f1", Help},
		{Tree, "c", CopyItem},
		{Tree, "p", PasteItem},
		{Tree, "alt+d", Duplicate},
		{Tree, "m", MoveItem},
		{Editor, "m", ""},
	}
	for _, c := range cases {
		if got := km.Match(c.ctx, c.key); got != c.want {
			t.Errorf("Match(%v, %q) = %q, want %q", c.ctx, c.key, got, c.want)
		}
	}
}

func TestChanges(t *testing.T) {
	km, errs := New(map[string]any{
		"save":      "Ctrl+W",
		"redo":      []any{"ctrl+r"},
		"tree_up":   "k",
		"new_note":  "shift+n",
		"move_item": "shift+m",
	})
	if len(errs) > 0 {
		t.Fatalf("errors: %v", errs)
	}
	if km.Match(Editor, "ctrl+w") != Save || km.Match(Editor, "ctrl+s") != "" {
		t.Error("save should move to ctrl+w")
	}
	if km.Match(Editor, "ctrl+r") != Redo || km.Match(Editor, "ctrl+y") != "" {
		t.Error("redo should be only ctrl+r")
	}
	if km.Match(Tree, "k") != TreeUp || km.Match(Tree, "N") != NewNote {
		t.Error("tree keys should change")
	}
	if km.Match(Tree, "M") != MoveItem || km.Match(Tree, "m") != "" {
		t.Error("move_item should move to shift+m")
	}
}

func TestSwapKeys(t *testing.T) {
	km, errs := New(map[string]any{"save": "ctrl+q", "quit": "ctrl+s"})
	if len(errs) > 0 {
		t.Fatalf("errors: %v", errs)
	}
	if km.Match(Tree, "ctrl+q") != Save || km.Match(Tree, "ctrl+s") != Quit {
		t.Error("swapping two keys should work")
	}
}

func TestBadChangesKeepDefaults(t *testing.T) {
	cases := map[string]struct {
		changes map[string]any
		want    string // part of the error
		action  Action
		keys    string
	}{
		"unknown action": {map[string]any{"fly": "ctrl+f"}, `"fly" doesn't exist`, "", ""},
		"bad key name":   {map[string]any{"save": "ctrl+banana"}, "isn't a key name", Save, "ctrl+s"},
		"bad modifier":   {map[string]any{"save": "hyper+s"}, "unknown modifier", Save, "ctrl+s"},
		"not a string":   {map[string]any{"save": int64(5)}, "isn't a key name", Save, "ctrl+s"},
		"clash":          {map[string]any{"undo": "ctrl+s"}, "already used by save", Undo, "ctrl+z"},
		"clash general":  {map[string]any{"new_note": "ctrl+o"}, "already used by open_folder", NewNote, "f"},
		"typing":         {map[string]any{"copy": "c"}, "stop that character from being typed", Copy, "ctrl+c"},
		"reserved":       {map[string]any{"help": "esc"}, "needed for editing", Help, "f1"},
	}
	for name, c := range cases {
		km, errs := New(c.changes)
		if len(errs) != 1 || !strings.Contains(errs[0].Error(), c.want) {
			t.Errorf("%s: errors = %v, want one containing %q", name, errs, c.want)
		}
		if c.action != "" && strings.Join(km.Keys(c.action), ",") != c.keys {
			t.Errorf("%s: keys = %v, want default %s", name, km.Keys(c.action), c.keys)
		}
	}
}

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"Ctrl+S":       "ctrl+s",
		"ctrl+shift+Z": "ctrl+shift+z",
		"shift+ctrl+z": "ctrl+shift+z",
		"shift+f":      "F",
		"F":            "F",
		"F1":           "f1",
		"PgUp":         "pgup",
		"alt+Enter":    "alt+enter",
		" ? ":          "?",
	}
	for in, want := range cases {
		if got, err := Normalize(in); err != nil || got != want {
			t.Errorf("Normalize(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "ctrl+", "banana", "super+s"} {
		if _, err := Normalize(bad); err == nil {
			t.Errorf("Normalize(%q) should fail", bad)
		}
	}
}

func TestDisplay(t *testing.T) {
	cases := map[string]string{
		"ctrl+shift+z": "Ctrl+Shift+Z",
		"f1":           "F1",
		"F":            "F",
		"f":            "f",
		"pgup":         "PgUp",
		"ctrl+up":      "Ctrl+↑",
		"enter":        "Enter",
	}
	for in, want := range cases {
		if got := Display([]string{in}); got != want {
			t.Errorf("Display(%q) = %q, want %q", in, got, want)
		}
	}
	if got := Display([]string{"ctrl+y", "ctrl+shift+z"}); got != "Ctrl+Y / Ctrl+Shift+Z" {
		t.Errorf("Display list = %q", got)
	}
}

func TestConfigTemplate(t *testing.T) {
	tmpl := ConfigTemplate()
	for _, b := range Defaults {
		if b.Action == "" {
			continue
		}
		line := "# " + string(b.Action) + " = "
		i := strings.Index(tmpl, line)
		if i < 0 {
			t.Errorf("template is missing %s", b.Action)
			continue
		}
		// Uncommenting the line gives a working keybind.
		var changes map[string]any
		value := strings.SplitN(tmpl[i+len(line):], "\n", 2)[0]
		if _, err := toml.Decode(string(b.Action)+" = "+value, &changes); err != nil {
			t.Errorf("%s: %v", b.Action, err)
			continue
		}
		if _, errs := New(changes); len(errs) > 0 {
			t.Errorf("%s: %v", b.Action, errs)
		}
	}
	for _, b := range Defaults {
		if b.Action == "" && !strings.Contains(tmpl, b.Description) {
			t.Errorf("template doesn't list the fixed key %q", b.Description)
		}
	}
	var whole map[string]any
	if _, err := toml.Decode(tmpl, &whole); err != nil {
		t.Errorf("template isn't valid TOML: %v", err)
	}
}
