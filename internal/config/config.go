// Package config loads and saves notat's settings in ~/.config/notat/config.toml.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config holds the user's settings.
type Config struct {
	// BaseFolder is the absolute path of the notes folder.
	BaseFolder string `toml:"base_folder"`
	// RecentFolders are notes folders opened before, newest first.
	RecentFolders []string `toml:"recent_folders"`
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

// Save writes cfg to path, creating the folder if needed.
func Save(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config folder: %w", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	if err := toml.NewEncoder(f).Encode(cfg); err != nil {
		f.Close()
		return fmt.Errorf("write config: %w", err)
	}
	return f.Close()
}
