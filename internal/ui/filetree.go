package ui

import (
	"path/filepath"
	"strings"

	"github.com/SimonFrom/notat/internal/vault"
)

// fileTree is the collapsible folder view on the left.
type fileTree struct {
	root     *vault.Node
	expanded map[string]bool // folder paths that are open
	rows     []treeRow       // visible rows, top to bottom
	cursor   int
	offset   int // first visible row when scrolled
}

type treeRow struct {
	node  *vault.Node
	depth int
}

func newFileTree() *fileTree {
	return &fileTree{expanded: map[string]bool{}}
}

// setRoot replaces the tree content and keeps the selection when possible.
func (t *fileTree) setRoot(root *vault.Node) {
	var prev string
	if n := t.selected(); n != nil {
		prev = n.Path
	}
	t.root = root
	t.rebuild()
	if prev != "" {
		t.selectPath(prev)
	}
}

func (t *fileTree) rebuild() {
	t.rows = t.rows[:0]
	if t.root != nil {
		t.addRows(t.root.Children, 0)
	}
	t.cursor = clamp(t.cursor, 0, len(t.rows)-1)
}

func (t *fileTree) addRows(nodes []*vault.Node, depth int) {
	for _, n := range nodes {
		t.rows = append(t.rows, treeRow{node: n, depth: depth})
		if n.IsDir && t.expanded[n.Path] {
			t.addRows(n.Children, depth+1)
		}
	}
}

func (t *fileTree) selected() *vault.Node {
	if t.cursor < 0 || t.cursor >= len(t.rows) {
		return nil
	}
	return t.rows[t.cursor].node
}

func (t *fileTree) up() {
	if t.cursor > 0 {
		t.cursor--
	}
}

func (t *fileTree) down() {
	if t.cursor < len(t.rows)-1 {
		t.cursor++
	}
}

// toggle opens or closes the selected folder.
func (t *fileTree) toggle() {
	if n := t.selected(); n != nil && n.IsDir {
		t.expanded[n.Path] = !t.expanded[n.Path]
		t.rebuild()
	}
}

// expand opens the selected folder, or moves into it if it's already open.
func (t *fileTree) expand() {
	n := t.selected()
	if n == nil || !n.IsDir {
		return
	}
	if t.expanded[n.Path] {
		if len(n.Children) > 0 {
			t.down()
		}
		return
	}
	t.expanded[n.Path] = true
	t.rebuild()
}

// collapse closes the selected folder, or moves to the parent folder.
func (t *fileTree) collapse() {
	n := t.selected()
	if n == nil {
		return
	}
	if n.IsDir && t.expanded[n.Path] {
		t.expanded[n.Path] = false
		t.rebuild()
		return
	}
	depth := t.rows[t.cursor].depth
	for i := t.cursor - 1; i >= 0; i-- {
		if t.rows[i].depth < depth {
			t.cursor = i
			return
		}
	}
}

// selectPath opens the folders above path and moves the cursor to it.
func (t *fileTree) selectPath(path string) {
	if t.root == nil {
		return
	}
	for dir := filepath.Dir(path); dir != t.root.Path && vault.IsInside(dir, t.root.Path); dir = filepath.Dir(dir) {
		t.expanded[dir] = true
	}
	t.rebuild()
	for i, r := range t.rows {
		if r.node.Path == path {
			t.cursor = i
			return
		}
	}
}

// targetDir is where new notes and folders go: the selected folder, or the
// folder of the selected note.
func (t *fileTree) targetDir() string {
	n := t.selected()
	switch {
	case n == nil:
		return t.root.Path
	case n.IsDir:
		return n.Path
	default:
		return filepath.Dir(n.Path)
	}
}

// renamed moves the open/closed state of folders from oldPath to newPath.
func (t *fileTree) renamed(oldPath, newPath string) {
	for p, open := range t.expanded {
		if vault.IsInside(p, oldPath) {
			delete(t.expanded, p)
			t.expanded[newPath+strings.TrimPrefix(p, oldPath)] = open
		}
	}
}

func (t *fileTree) view(width, height int, focused bool, openPath string) string {
	lines := []string{truncate(" "+t.root.Name, width), ""}
	lines[0] = styles.treeHeader.Render(pad(lines[0], width))

	visible := height - len(lines)
	if visible < 1 {
		visible = 1
	}
	if t.cursor < t.offset {
		t.offset = t.cursor
	}
	if t.cursor >= t.offset+visible {
		t.offset = t.cursor - visible + 1
	}
	t.offset = clamp(t.offset, 0, max(0, len(t.rows)-visible))

	if len(t.rows) == 0 {
		lines = append(lines, styles.faint.Render(truncate(" No notes yet. Press f.", width)))
	}
	for i := t.offset; i < len(t.rows) && i < t.offset+visible; i++ {
		r := t.rows[i]
		icon := "  "
		if r.node.IsDir {
			icon = "▸ "
			if t.expanded[r.node.Path] {
				icon = "▾ "
			}
		}
		line := pad(truncate(" "+strings.Repeat("  ", r.depth)+icon+vault.DisplayName(r.node.Name), width), width)
		switch {
		case i == t.cursor && focused:
			line = styles.treeCursor.Render(line)
		case i == t.cursor:
			line = styles.treeCursorBlurred.Render(line)
		case r.node.Path == openPath:
			line = styles.treeOpen.Render(line)
		case r.node.IsDir:
			line = styles.treeDir.Render(line)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
