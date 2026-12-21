package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/collection"
	"github.com/SimonFrom/notat/internal/keymap"
	"github.com/SimonFrom/notat/internal/links"
)

// copyItem remembers the selected note or folder for pasting.
func (m *Model) copyItem() {
	if n := m.tree.selected(); n != nil {
		m.treeClip = n.Path
		m.info("Copied " + collection.DisplayName(n.Name))
	}
}

// pasteItem asks for a name for a copy of the copied item in the selected
// folder.
func (m *Model) pasteItem() {
	_, err := os.Stat(m.treeClip)
	switch {
	case m.treeClip == "":
		m.info("Nothing copied yet. Press " + keymap.Display(m.keys.Keys(keymap.CopyItem)) + " on a note or folder first.")
	case err != nil:
		m.fail(fmt.Errorf("%s doesn't exist anymore", m.relName(m.treeClip)))
	default:
		m.askCopy("Copy", m.treeClip, m.tree.targetDir())
	}
}

// askCopy shows the box for a copy of src in dir, titled title, with the
// name prefilled as "Copy <name>". The copy is made on Enter; a taken name
// keeps the box open.
func (m *Model) askCopy(title, src, dir string) {
	m.askCopyNamed(title, src, dir, collection.CopyName(filepath.Base(src)), "")
}

func (m *Model) askCopyNamed(title, src, dir, name, problem string) {
	text := "File: " + filepath.Base(src) +
		"\nFrom: " + m.relName(filepath.Dir(src)) +
		"\nTo: " + m.relName(dir)
	m.askName(text, name, func(m *Model, name string) tea.Cmd {
		path, err := collection.Copy(src, dir, name)
		if err != nil {
			m.askCopyNamed(title, src, dir, name, err.Error())
			return nil
		}
		m.reloadTree(path)
		m.info("Copied to " + m.relName(path))
		return nil
	})
	m.prompt.title, m.prompt.label, m.prompt.problem = title, "New name:", problem
}

// moveItem moves src into dir and updates open tabs and links.
func (m *Model) moveItem(src, dir string) tea.Cmd {
	m.storeTab()
	before := m.index
	dst, err := collection.Move(src, dir)
	if err != nil {
		m.fail(err)
		return nil
	}
	mv := links.Moved{From: m.rel(src), To: m.rel(dst)}
	fixed, notes, err := m.rewriteLinks(mv, before)
	m.rewriteTabs(mv, before)
	m.renamedTabs(src, dst)
	m.renamedRecent(src, dst)
	m.tree.renamed(src, dst)
	m.reloadTree(dst)
	text := fmt.Sprintf("Moved %s to %s", collection.DisplayName(filepath.Base(dst)), m.relName(dir))
	if fixed > 0 {
		text += fmt.Sprintf(". Updated %d %s in %d %s", fixed, plural(fixed, "link", "links"), notes, plural(notes, "note", "notes"))
	}
	if err != nil {
		m.fail(fmt.Errorf("%s, but some links couldn't be updated: %w", text, err))
	} else {
		m.info(text)
	}
	return m.countBacklinks()
}

// rewriteLinks updates links in every note on disk after mv. before is the
// index from before the move. It returns the links and notes changed and
// the first error, after trying every note.
func (m *Model) rewriteLinks(mv links.Moved, before *links.Index) (fixed, notes int, firstErr error) {
	for _, from := range before.Notes() {
		path := filepath.Join(m.root, filepath.FromSlash(mv.Map(from)))
		info, err := os.Stat(path)
		if err != nil {
			continue // gone since the tree was read
		}
		data, err := os.ReadFile(path)
		if err == nil {
			text, n := links.Rewrite(string(data), from, mv, before, m.existsRel)
			if n == 0 {
				continue
			}
			if err = os.WriteFile(path, []byte(text), info.Mode().Perm()); err == nil {
				fixed += n
				notes++
				continue
			}
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	return fixed, notes, firstErr
}

// rewriteTabs makes the same link changes in open notes, as one undo step,
// so unsaved edits are kept and the notes don't look changed outside
// notat. Call it after storeTab, before the tab paths change.
func (m *Model) rewriteTabs(mv links.Moved, before *links.Index) {
	for i, t := range m.tabs {
		if t.path == "" {
			continue
		}
		from := m.rel(t.path)
		if text, n := links.Rewrite(t.editor.Text(), from, mv, before, m.existsRel); n > 0 {
			t.editor.Reload(text)
		}
		m.tabs[i].saved, _ = links.Rewrite(t.saved, from, mv, before, m.existsRel)
	}
	if len(m.tabs) > 0 {
		m.useTab(m.active)
	}
}

// existsRel reports whether a file or folder is at rel, a path in the
// notes folder with /.
func (m *Model) existsRel(rel string) bool {
	_, err := os.Lstat(filepath.Join(m.root, filepath.FromSlash(rel)))
	return err == nil
}

// renamedRecent updates recent notes and the copied item under oldPath to
// newPath.
func (m *Model) renamedRecent(oldPath, newPath string) {
	for i, p := range m.recent {
		if collection.IsInside(p, oldPath) {
			m.recent[i] = newPath + strings.TrimPrefix(p, oldPath)
		}
	}
	if m.treeClip != "" && collection.IsInside(m.treeClip, oldPath) {
		m.treeClip = newPath + strings.TrimPrefix(m.treeClip, oldPath)
	}
}
