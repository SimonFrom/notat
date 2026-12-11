package ui

import (
	"path/filepath"
	"sort"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/session"
)

// sessionState captures where the user is in the open collection.
func (m *Model) sessionState() session.State {
	m.storeTab()
	st := session.State{Folder: m.root, Beside: -1, TreeHidden: m.treeHidden}
	index := map[int]int{} // tab → position in st.Tabs
	for i, t := range m.tabs {
		rel, err := filepath.Rel(m.root, t.path)
		if t.path == "" || err != nil {
			continue
		}
		c := t.editor.Cursor()
		index[i] = len(st.Tabs)
		st.Tabs = append(st.Tabs, session.Tab{Note: filepath.ToSlash(rel), Line: c.Line, Col: c.Col})
	}
	st.Active = index[m.active]
	if b, ok := index[m.tabWith(m.splitWith)]; ok && m.tabWith(m.splitWith) != m.active {
		st.Beside = b
	}
	for path, open := range m.tree.expanded {
		if rel, err := filepath.Rel(m.root, path); open && err == nil {
			st.Expanded = append(st.Expanded, filepath.ToSlash(rel))
		}
	}
	sort.Strings(st.Expanded)
	return st
}

// saveSession remembers st in session.toml.
func (m *Model) saveSession(st session.State) error {
	if st.Folder == "" {
		return nil
	}
	path := session.PathFor(m.configPath)
	all, err := session.Load(path)
	if err != nil {
		all = session.Sessions{} // a broken file is replaced
	}
	all.Set(st)
	return session.Save(path, all)
}

// restoreSession reopens the notes, cursors and file tree saved for the
// collection at root. Notes that are gone are skipped.
func (m *Model) restoreSession(root string) tea.Cmd {
	all, err := session.Load(session.PathFor(m.configPath))
	if err != nil {
		m.fail(err)
		return nil
	}
	st, ok := all.For(root)
	if !ok {
		return nil
	}

	opened := map[int]int{} // position in st.Tabs → tab
	for i, t := range st.Tabs {
		path := filepath.Join(root, filepath.FromSlash(t.Note))
		if !fileExists(path) {
			continue
		}
		m.addTab()
		m.loadNote(path, selectAt(t.Line, t.Col))
		if m.openPath != path { // couldn't be read
			m.removeTab(m.active)
			continue
		}
		opened[i] = m.active
	}

	// The file tree as it was, not unfolded to every reopened note.
	m.tree.expanded = map[string]bool{}
	for _, rel := range st.Expanded {
		m.tree.expanded[filepath.Join(root, filepath.FromSlash(rel))] = true
	}
	m.tree.rebuild()

	if len(m.tabs) == 0 {
		return nil
	}
	m.treeHidden = st.TreeHidden
	active, ok := opened[st.Active]
	if !ok {
		active = 0
	}
	m.showTab(active)
	m.tree.selectPath(m.openPath)
	if b, ok := opened[st.Beside]; ok && b != active {
		m.splitWith = m.tabs[b].editor
		m.splitWith.Blur()
	}
	return tea.Batch(m.setFocus(focusEditor), m.countBacklinks())
}
