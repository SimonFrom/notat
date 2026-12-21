package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notat", "config.toml")
	want := Config{BaseFolder: "/home/test/notes"}

	if err := Save(path, want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.BaseFolder != want.BaseFolder {
		t.Errorf("Load = %+v, want %+v", got, want)
	}
}

func TestLoadMissing(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "missing.toml"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Load missing file: err = %v, want os.ErrNotExist", err)
	}
}

func TestDefaultPathUsesXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg")
	got, err := DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	if want := "/tmp/xdg/notat/config.toml"; got != want {
		t.Errorf("DefaultPath = %q, want %q", got, want)
	}
}

func TestRecentFolders(t *testing.T) {
	var c Config
	c.Opened("/a")
	c.Opened("/b")
	c.Opened("/a")
	if c.BaseFolder != "/a" || strings.Join(c.RecentFolders, ",") != "/a,/b" {
		t.Errorf("after opening: %+v", c)
	}
	c.Forget("/b")
	if strings.Join(c.RecentFolders, ",") != "/a" {
		t.Errorf("after forget: %v", c.RecentFolders)
	}
	for i := 0; i < maxRecent+5; i++ {
		c.Opened(fmt.Sprintf("/f%d", i))
	}
	if len(c.RecentFolders) != maxRecent {
		t.Errorf("kept %d folders, want %d", len(c.RecentFolders), maxRecent)
	}
}

func TestRecentIncludesCurrentFromOldConfig(t *testing.T) {
	c := Config{BaseFolder: "/old"} // written by step 0, no recent list
	if got := strings.Join(c.Recent(), ","); got != "/old" {
		t.Errorf("Recent = %q", got)
	}
}

func TestRecentFoldersSaved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	var c Config
	c.Opened("/x")
	c.Opened("/y")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || strings.Join(got.RecentFolders, ",") != "/y,/x" || got.BaseFolder != "/y" {
		t.Errorf("Load = %+v, %v", got, err)
	}
}

func TestOpenedKeepsFolderFromOldConfig(t *testing.T) {
	c := Config{BaseFolder: "/old"} // written by step 0, no recent list
	c.Opened("/new")
	if got := strings.Join(c.RecentFolders, ","); got != "/new,/old" {
		t.Errorf("RecentFolders = %q, want /new,/old", got)
	}
}

func TestSaveKeepsUserText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	user := `# My notat settings
base_folder = "/old"
recent_folders = [
  "/old",
  "/older",
]

[keybinds]
# I like ctrl+w for saving
save = "ctrl+w"
redo = ["ctrl+r", "ctrl+y"]
`
	if err := os.WriteFile(path, []byte(user), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Keybinds["save"] != "ctrl+w" {
		t.Errorf("keybinds = %v", cfg.Keybinds)
	}
	cfg.Opened("/new")
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	text := string(data)
	for _, keep := range []string{"# My notat settings", "[keybinds]", "# I like ctrl+w for saving", `save = "ctrl+w"`, `redo = ["ctrl+r", "ctrl+y"]`} {
		if !strings.Contains(text, keep) {
			t.Errorf("lost %q:\n%s", keep, text)
		}
	}
	if strings.Count(text, "base_folder") != 1 || strings.Count(text, "recent_folders") != 1 || strings.Contains(text, `"/older",`) {
		t.Errorf("old values not replaced cleanly:\n%s", text)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("saved file can't be read: %v\n%s", err, text)
	}
	if got.BaseFolder != "/new" || strings.Join(got.RecentFolders, ",") != "/new,/old,/older" || got.Keybinds["save"] != "ctrl+w" {
		t.Errorf("Load = %+v", got)
	}
}

func TestSaveDoesNotWriteKeybinds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	cfg := Config{BaseFolder: "/a", Keybinds: map[string]any{"save": "ctrl+w"}}
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Keybinds) != 0 {
		t.Errorf("notat should never set keybinds itself, got %v", got.Keybinds)
	}
}

func TestNewConfigGetsKeybindsHelp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notat", "config.toml")
	if err := Save(path, Config{BaseFolder: "/a"}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	text := string(data)
	for _, want := range []string{"[keybinds]", "# To change a keybind", `# save = "ctrl+s"`, "# Editor"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	// Saving again doesn't add it twice.
	if err := Save(path, Config{BaseFolder: "/b"}); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(path)
	if n := strings.Count(string(data), "[keybinds]"); n != 1 {
		t.Errorf("[keybinds] appears %d times", n)
	}
	if !strings.HasPrefix(string(data), `base_folder = "/b"`) {
		t.Errorf("base_folder should stay at the top:\n%s", data)
	}
}

func TestAddKeybindsHelp(t *testing.T) {
	dir := t.TempDir()

	old := filepath.Join(dir, "old.toml")
	if err := os.WriteFile(old, []byte(`base_folder = "/a"`), 0o644); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := AddKeybindsHelp(old); err != nil {
			t.Fatal(err)
		}
	}
	data, _ := os.ReadFile(old)
	if strings.Count(string(data), "[keybinds]") != 1 || !strings.HasPrefix(string(data), "base_folder = \"/a\"\n\n# Keybinds") {
		t.Errorf("old config:\n%s", data)
	}
	if cfg, err := Load(old); err != nil || cfg.BaseFolder != "/a" {
		t.Errorf("Load = %+v, %v", cfg, err)
	}

	mine := filepath.Join(dir, "mine.toml")
	user := "base_folder = \"/a\"\n[keybinds]\nsave = \"ctrl+w\"\n"
	if err := os.WriteFile(mine, []byte(user), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AddKeybindsHelp(mine); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(mine); string(data) != user {
		t.Errorf("a config with [keybinds] must not change:\n%s", data)
	}

	if err := AddKeybindsHelp(filepath.Join(dir, "missing.toml")); err != nil {
		t.Errorf("missing file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "missing.toml")); err == nil {
		t.Error("a missing config should not be created")
	}
}

func TestEditorSettings(t *testing.T) {
	var c Config
	if !c.ShowLineNumbers() || c.PastEnd() != DefaultScrollPastEnd {
		t.Errorf("defaults: line numbers %v, past end %d", c.ShowLineNumbers(), c.PastEnd())
	}
	path := filepath.Join(t.TempDir(), "config.toml")
	text := "base_folder = \"/n\"\nline_numbers = false\nscroll_past_end = 10\n"
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.ShowLineNumbers() || c.PastEnd() != 10 {
		t.Errorf("loaded: line numbers %v, past end %d", c.ShowLineNumbers(), c.PastEnd())
	}
	// Saving keeps the user's settings.
	c.Opened("/other")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	saved, _ := os.ReadFile(path)
	if !strings.Contains(string(saved), "line_numbers = false") || !strings.Contains(string(saved), "scroll_past_end = 10") {
		t.Errorf("settings lost:\n%s", saved)
	}
	neg := -3
	if (Config{ScrollPastEnd: &neg}).PastEnd() != 0 {
		t.Error("negative scroll_past_end should count as 0")
	}
}

func TestPaneWidth(t *testing.T) {
	if (Config{}).PaneWidth() != DefaultMinPaneWidth {
		t.Error("default")
	}
	for in, want := range map[int]int{60: 60, 5: 20} {
		v := in
		if got := (Config{MinPaneWidth: &v}).PaneWidth(); got != want {
			t.Errorf("PaneWidth(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestTreeCols(t *testing.T) {
	if (Config{}).TreeCols() != DefaultTreeWidth {
		t.Error("default")
	}
	for in, want := range map[int]int{45: 45, 3: 10, -1: 10} {
		v := in
		if got := (Config{TreeWidth: &v}).TreeCols(); got != want {
			t.Errorf("TreeCols(%d) = %d, want %d", in, got, want)
		}
	}
}
