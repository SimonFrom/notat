package spell

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ignored is the words the user chose to ignore, kept in a text file with
// one word per line. Upper and lower case count as the same word.
type ignored struct {
	path  string
	words map[string]bool
}

// IgnoredPath returns the ignored words' file next to the config at
// configPath.
func IgnoredPath(configPath string) string {
	return filepath.Join(filepath.Dir(configPath), "ignored.txt")
}

func ignoreKey(word string) string { return strings.ToLower(normalize(strings.TrimSpace(word))) }

// loadIgnored reads the words at path. A missing file is no words. The
// result can be used even if there is an error.
func loadIgnored(path string) (*ignored, error) {
	ig := &ignored{path: path, words: map[string]bool{}}
	text, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ig, nil
	}
	if err != nil {
		return ig, fmt.Errorf("read ignored words: %w", err)
	}
	for line := range strings.Lines(string(text)) {
		if w := ignoreKey(line); w != "" {
			ig.words[w] = true
		}
	}
	return ig, nil
}

func (ig *ignored) has(word string) bool { return ig.words[ignoreKey(word)] }

// add ignores word and adds it to the end of the file.
func (ig *ignored) add(word string) error {
	if ig.has(word) {
		return nil
	}
	ig.words[ignoreKey(word)] = true
	if err := ig.write(word); err != nil {
		return fmt.Errorf("save ignored word: %w", err)
	}
	return nil
}

func (ig *ignored) write(word string) error {
	if err := os.MkdirAll(filepath.Dir(ig.path), 0o755); err != nil {
		return err
	}
	line := normalize(word) + "\n"
	// The file may have been edited by hand, without a last line break.
	if old, err := os.ReadFile(ig.path); err == nil && len(old) > 0 && old[len(old)-1] != '\n' {
		line = "\n" + line
	}
	f, err := os.OpenFile(ig.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(line); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
