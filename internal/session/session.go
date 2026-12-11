// Package session remembers where the user left off in each collection:
// open notes, cursors and the file tree. It's kept in session.toml next to
// config.toml, so config.toml stays the user's own file.
package session

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Tab is an open note.
type Tab struct {
	Note string `toml:"note"` // path relative to the collection
	Line int    `toml:"line"`
	Col  int    `toml:"col"`
}

// State is where the user left off in one collection.
type State struct {
	Folder     string   `toml:"folder"`
	Tabs       []Tab    `toml:"tabs"`
	Active     int      `toml:"active"`
	Beside     int      `toml:"beside"` // tab shown next to the active one, -1 if none
	Expanded   []string `toml:"expanded"`
	TreeHidden bool     `toml:"tree_hidden"`
}

// Sessions holds the state of every collection.
type Sessions struct {
	Collections []State `toml:"collection"`
}

const header = `# notat remembers where you left off in each collection here: open notes,
# cursors and the file tree. It's rewritten when notat closes or switches
# collection. Delete this file to start fresh.

`

// PathFor returns session.toml's path next to the config at configPath.
func PathFor(configPath string) string {
	return filepath.Join(filepath.Dir(configPath), "session.toml")
}

// Load reads the sessions at path. A missing file is no sessions.
func Load(path string) (Sessions, error) {
	var s Sessions
	_, err := toml.DecodeFile(path, &s)
	if errors.Is(err, os.ErrNotExist) {
		return Sessions{}, nil
	}
	if err != nil {
		return Sessions{}, fmt.Errorf("read %s: %w", filepath.Base(path), err)
	}
	return s, nil
}

// For returns the state saved for folder.
func (s Sessions) For(folder string) (State, bool) {
	for _, st := range s.Collections {
		if st.Folder == folder {
			return st, true
		}
	}
	return State{}, false
}

// Set stores st, replacing any earlier state for the same folder.
func (s *Sessions) Set(st State) {
	for i := range s.Collections {
		if s.Collections[i].Folder == st.Folder {
			s.Collections[i] = st
			return
		}
	}
	s.Collections = append(s.Collections, st)
}

// Save writes the sessions to path, replacing the file in one step.
func Save(path string, s Sessions) error {
	var buf bytes.Buffer
	buf.WriteString(header)
	if err := toml.NewEncoder(&buf).Encode(s); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
