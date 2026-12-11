package collection

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ValidateName checks that name can be used as a file or folder name.
func ValidateName(name string) error {
	switch {
	case strings.TrimSpace(name) == "":
		return errors.New("name can't be empty")
	case name == "." || name == "..":
		return errors.New("name can't be . or ..")
	case strings.ContainsRune(name, '/'):
		return errors.New("name can't contain /")
	case strings.HasPrefix(name, "."):
		return errors.New("name can't start with . (hidden files aren't shown)")
	}
	return nil
}

// NoteFileName adds .md to name unless it already ends with it.
func NoteFileName(name string) string {
	name = strings.TrimSpace(name)
	if IsNote(name) {
		return name
	}
	return name + ".md"
}

// DisplayName is the name shown for a node: notes without .md.
func DisplayName(name string) string {
	if IsNote(name) {
		return strings.TrimSuffix(name, filepath.Ext(name))
	}
	return name
}

// CreateNote creates an empty note called name in dir and returns its path.
func CreateNote(dir, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	path := filepath.Join(dir, NoteFileName(name))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if errors.Is(err, os.ErrExist) {
		return "", fmt.Errorf("%s already exists", filepath.Base(path))
	}
	if err != nil {
		return "", err
	}
	return path, f.Close()
}

// CreateFolder creates a folder called name in dir and returns its path.
func CreateFolder(dir, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	path := filepath.Join(dir, strings.TrimSpace(name))
	err := os.Mkdir(path, 0o755)
	if errors.Is(err, os.ErrExist) {
		return "", fmt.Errorf("%s already exists", filepath.Base(path))
	}
	return path, err
}

// Rename gives the note or folder at path a new name in the same folder and
// returns the new path. Notes keep the .md extension. Existing files are
// never overwritten.
func Rename(path, newName string) (string, error) {
	if err := ValidateName(newName); err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(newName)
	if !info.IsDir() {
		name = NoteFileName(name)
	}
	newPath := filepath.Join(filepath.Dir(path), name)
	if newPath == path {
		return path, nil
	}
	// Allow changing only the case of a name, which some file systems
	// report as already existing.
	if _, err := os.Lstat(newPath); err == nil && !strings.EqualFold(newPath, path) {
		return "", fmt.Errorf("%s already exists", name)
	}
	if err := os.Rename(path, newPath); err != nil {
		return "", err
	}
	return newPath, nil
}

// ReadNote returns the content of the note at path, with Windows line
// endings turned into plain newlines.
func ReadNote(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n"), nil
}

// SaveNote writes content to the note at path.
func SaveNote(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}

// IsInside reports whether path is base itself or somewhere inside it.
func IsInside(path, base string) bool {
	rel, err := filepath.Rel(base, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, "../")
}

// CreateNoteAt creates an empty note at rel, a path inside root with /
// between folders, making any folders it needs. Used for links to notes
// that don't exist yet. It returns the note's path.
func CreateNoteAt(root, rel string) (string, error) {
	parts := strings.Split(strings.Trim(filepath.ToSlash(rel), "/"), "/")
	for _, p := range parts {
		if err := ValidateName(p); err != nil {
			return "", fmt.Errorf("can't create %q: %w", rel, err)
		}
	}
	dir := filepath.Join(append([]string{root}, parts[:len(parts)-1]...)...)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return CreateNote(dir, parts[len(parts)-1])
}
