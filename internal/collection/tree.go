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
		return NaturalLess(a.Name, b.Name)
	})
	return nil
}

// NaturalLess orders names like Obsidian and file managers do: not case
// sensitive, and numbers by value, so "Step 2" comes before "Step 10".
// Names that only differ in case or leading zeros are ordered as text.
func NaturalLess(a, b string) bool {
	la, lb := strings.ToLower(a), strings.ToLower(b)
	i, j := 0, 0
	for i < len(la) && j < len(lb) {
		if isDigit(la[i]) && isDigit(lb[j]) {
			si, sj := i, j
			for i < len(la) && isDigit(la[i]) {
				i++
			}
			for j < len(lb) && isDigit(lb[j]) {
				j++
			}
			na, nb := strings.TrimLeft(la[si:i], "0"), strings.TrimLeft(lb[sj:j], "0")
			if len(na) != len(nb) {
				return len(na) < len(nb)
			}
			if na != nb {
				return na < nb
			}
			continue
		}
		if la[i] != lb[j] {
			return la[i] < lb[j]
		}
		i++
		j++
	}
	if len(la)-i != len(lb)-j {
		return len(la)-i < len(lb)-j
	}
	return a < b
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
