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
	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), "keybinds") {
		t.Errorf("notat should never write keybinds itself:\n%s", data)
	}
}
