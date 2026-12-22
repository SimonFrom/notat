// Package config loads and saves notat's settings in ~/.config/notat/config.toml.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/SimonFrom/notat/internal/keymap"
)

// Config holds the user's settings.
type Config struct {
	// BaseFolder is the absolute path of the notes folder.
	BaseFolder string `toml:"base_folder"`
	// RecentFolders are notes folders opened before, newest first.
	RecentFolders []string `toml:"recent_folders"`
	// Keybinds are the user's changed keybinds, action name to key or keys.
	// notat only reads them; the user edits them by hand.
	Keybinds map[string]any `toml:"keybinds"`
	// LineNumbers shows line numbers in the editor. Unset means on.
	LineNumbers *bool `toml:"line_numbers"`
	// ScrollPastEnd is how many empty rows the editor can scroll past the
	// last line. Unset means DefaultScrollPastEnd.
	ScrollPastEnd *int `toml:"scroll_past_end"`
	// MinPaneWidth is the fewest columns each note needs side by side.
	// Unset means DefaultMinPaneWidth.
	MinPaneWidth *int `toml:"min_pane_width"`
	// TreeWidth is the file tree's width in columns. Unset means
	// DefaultTreeWidth.
	TreeWidth *int `toml:"tree_width"`
	// AutoPush commits and pushes the notes folder after saves settle,
	// when it is a git repo. Off unless set.
	AutoPush bool `toml:"auto_push"`
	// Spellcheck marks misspelled words. Unset means on.
	Spellcheck *bool `toml:"spellcheck"`
	// Theme is the colour theme's name. Empty means the terminal's colours.
	// notat saves it when a theme is picked.
	Theme string `toml:"theme"`
}

// DefaultMinPaneWidth is used when min_pane_width isn't set.
const DefaultMinPaneWidth = 40

// PaneWidth returns the fewest columns each note needs side by side.
func (c Config) PaneWidth() int {
	if c.MinPaneWidth == nil {
		return DefaultMinPaneWidth
	}
	return max(20, *c.MinPaneWidth)
}

// DefaultTreeWidth is used when tree_width isn't set.
const DefaultTreeWidth = 30

// TreeCols returns the file tree's width in columns, at least 10.
func (c Config) TreeCols() int {
	if c.TreeWidth == nil {
		return DefaultTreeWidth
	}
	return max(10, *c.TreeWidth)
}

// DefaultScrollPastEnd is used when scroll_past_end isn't set.
const DefaultScrollPastEnd = 25

// ShowLineNumbers reports whether the editor shows line numbers.
func (c Config) ShowLineNumbers() bool {
	return c.LineNumbers == nil || *c.LineNumbers
}

// SpellcheckOn reports whether misspelled words are marked.
func (c Config) SpellcheckOn() bool {
	return c.Spellcheck == nil || *c.Spellcheck
}

// PastEnd returns how many empty rows the editor can scroll past the end.
func (c Config) PastEnd() int {
	if c.ScrollPastEnd == nil {
		return DefaultScrollPastEnd
	}
	return max(0, *c.ScrollPastEnd)
}

// maxRecent is how many recent folders are remembered.
const maxRecent = 20

// Opened makes folder the notes folder and moves it to the top of the
// recent folders.
func (c *Config) Opened(folder string) {
	c.RecentFolders = append([]string{folder}, without(c.Recent(), folder)...)
	c.BaseFolder = folder
	if len(c.RecentFolders) > maxRecent {
		c.RecentFolders = c.RecentFolders[:maxRecent]
	}
}

// Forget removes folder from the recent folders. The folder itself is
// not touched.
func (c *Config) Forget(folder string) {
	c.RecentFolders = without(c.RecentFolders, folder)
}

// Recent returns the recent folders, including the current one even if
// the config was written before recent folders were saved.
func (c *Config) Recent() []string {
	if c.BaseFolder == "" {
		return c.RecentFolders
	}
	return append([]string{c.BaseFolder}, without(c.RecentFolders, c.BaseFolder)...)
}

func without(list []string, s string) []string {
	var out []string
	for _, v := range list {
		if v != s {
			out = append(out, v)
		}
	}
	return out
}

// DefaultPath returns $XDG_CONFIG_HOME/notat/config.toml, normally ~/.config/notat/config.toml.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find config folder: %w", err)
	}
	return filepath.Join(dir, "notat", "config.toml"), nil
}

// Load reads the config at path. A missing file returns an error that
// matches os.ErrNotExist.
func Load(path string) (Config, error) {
	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	return cfg, nil
}

// Save writes notat's own settings (base_folder, recent_folders and
// theme) to
// path, creating the file if needed. Everything else in the file, such as
// comments and [keybinds], is kept exactly as the user wrote it.
func Save(path string, cfg Config) error {
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read config: %w", err)
	}
	var own strings.Builder
	err = toml.NewEncoder(&own).Encode(struct {
		BaseFolder    string   `toml:"base_folder"`
		RecentFolders []string `toml:"recent_folders,omitempty"`
		Theme         string   `toml:"theme,omitempty"`
	}{cfg.BaseFolder, cfg.RecentFolders, cfg.Theme})
	if err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	text := replaceTopLevel(string(old), own.String(), "base_folder", "recent_folders", "theme")
	return writeFile(path, withKeybindsHelp(text))
}

// AddKeybindsHelp adds the commented-out keybind list to the config at
// path if it has no [keybinds] section yet. A missing file is left alone.
func AddKeybindsHelp(path string) error {
	old, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	if text := withKeybindsHelp(string(old)); text != string(old) {
		return writeFile(path, text)
	}
	return nil
}

// withKeybindsHelp appends the keybind template unless the document
// already has a [keybinds] section.
func withKeybindsHelp(doc string) string {
	for _, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "[keybinds]") {
			return doc
		}
	}
	if doc != "" && !strings.HasSuffix(doc, "\n") {
		doc += "\n"
	}
	return doc + "\n" + keymap.ConfigTemplate()
}

// writeFile replaces the file at path in one step, so it's never half written.
func writeFile(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config folder: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(text), 0o644); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// replaceTopLevel removes the given top-level keys from a TOML document and
// puts lines in their place (or at the top), leaving the rest untouched.
func replaceTopLevel(doc, lines string, keys ...string) string {
	src := strings.Split(doc, "\n")
	var out []string
	insertAt := -1
	inTable := false
	for i := 0; i < len(src); i++ {
		line := src[i]
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") {
			inTable = true
		}
		key, value, isPair := strings.Cut(trimmed, "=")
		if !inTable && isPair && slices.Contains(keys, strings.TrimSpace(key)) {
			if insertAt < 0 {
				insertAt = len(out)
			}
			// Skip the rest of an array written over several lines.
			value = strings.TrimSpace(value)
			if strings.HasPrefix(value, "[") && !strings.Contains(value, "]") {
				for i+1 < len(src) && !strings.Contains(src[i], "]") {
					i++
				}
			}
			continue
		}
		out = append(out, line)
	}
	if insertAt < 0 {
		insertAt = 0
	}
	own := strings.Split(strings.TrimRight(lines, "\n"), "\n")
	out = append(out[:insertAt], append(own, out[insertAt:]...)...)
	text := strings.Join(out, "\n")
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text
}
