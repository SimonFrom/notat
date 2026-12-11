package collection

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Node is a folder or note in the notes folder.
type Node struct {
	Name     string
	Path     string
	IsDir    bool
	Children []*Node
}

// IsNote reports whether name is a markdown file.
func IsNote(name string) bool {
	return strings.EqualFold(filepath.Ext(name), ".md")
}

// ReadTree reads the folders and notes under root. Hidden entries (such as
// .obsidian and .git) and non-markdown files are left out. Folders come
// first, then notes, each sorted by name.
func ReadTree(root string) (*Node, error) {
	node := &Node{Name: filepath.Base(root), Path: root, IsDir: true}
	return node, readChildren(node)
}

func readChildren(dir *Node) error {
	entries, err := os.ReadDir(dir.Path)
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		child := &Node{Name: name, Path: filepath.Join(dir.Path, name), IsDir: e.IsDir()}
		if child.IsDir {
			if err := readChildren(child); err != nil {
				return err
			}
		} else if !IsNote(name) {
			continue
		}
		dir.Children = append(dir.Children, child)
	}
	sort.Slice(dir.Children, func(i, j int) bool {
		a, b := dir.Children[i], dir.Children[j]
		if a.IsDir != b.IsDir {
			return a.IsDir
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	return nil
}
