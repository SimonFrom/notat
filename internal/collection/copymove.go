package collection

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// CopyName is the name a copy of name starts with: "Copy " and the name
// as the tree shows it, so "Step.md" gives "Copy Step".
func CopyName(name string) string {
	return "Copy " + DisplayName(name)
}

// takenError says that an item called name is already in the target folder.
type takenError struct{ name string }

func (e takenError) Error() string { return e.name + " already exists" }

// targetPath is where an item called name ends up in dir. Notes keep .md.
func targetPath(src, dir, name string, isDir bool) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	name = strings.TrimSpace(name)
	if !isDir {
		name = NoteFileName(name)
	}
	if isDir && IsInside(dir, src) {
		return "", errors.New("a folder can't go inside itself")
	}
	dst := filepath.Join(dir, name)
	if _, err := os.Lstat(dst); err == nil {
		return "", takenError{name}
	}
	return dst, nil
}

// Copy copies the note or folder at src into dir under name and returns
// the new path. Folders are copied with everything inside them. Existing
// files are never overwritten; a copy that fails halfway is removed.
func Copy(src, dir, name string) (string, error) {
	info, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	dst, err := targetPath(src, dir, name, info.IsDir())
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		err = copyFile(src, dst, info.Mode())
	} else {
		err = copyDir(src, dst)
	}
	if err != nil {
		os.RemoveAll(dst)
		return "", err
	}
	return dst, nil
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		to := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.Mkdir(to, info.Mode().Perm())
		case d.Type()&fs.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, to)
		case d.Type().IsRegular():
			return copyFile(path, to, info.Mode())
		}
		return nil // sockets, devices and such aren't copied
	})
}

func copyFile(src, dst string, mode fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode.Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// Move moves the note or folder at src into dir, keeping its name, and
// returns the new path. Existing files are never overwritten.
func Move(src, dir string) (string, error) {
	info, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	name := filepath.Base(src)
	if filepath.Dir(src) == filepath.Clean(dir) {
		return "", fmt.Errorf("%s is already in that folder", name)
	}
	dst, err := targetPath(src, dir, name, info.IsDir())
	if err != nil {
		if errors.As(err, new(takenError)) {
			return "", fmt.Errorf("%s already exists in %s", name, filepath.Base(dir))
		}
		return "", err
	}
	if err := os.Rename(src, dst); err != nil {
		return "", err
	}
	return dst, nil
}

// MoveTargets lists the folders item can be moved to, the root first and
// then in tree order. The item's own folder, the item itself and folders
// inside it are left out.
func MoveTargets(root *Node, item string) []string {
	parent := filepath.Dir(item)
	var out []string
	var walk func(n *Node)
	walk = func(n *Node) {
		if IsInside(n.Path, item) {
			return
		}
		if n.Path != parent {
			out = append(out, n.Path)
		}
		for _, c := range n.Children {
			if c.IsDir {
				walk(c)
			}
		}
	}
	if root != nil {
		walk(root)
	}
	return out
}
