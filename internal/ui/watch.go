package ui

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/collection"
)

// Notes changed outside notat (by another editor, git or Claude) are
// picked up by a check that runs in the background every watchEvery, and
// when the terminal gives notat focus.
const watchEvery = 2 * time.Second

// watchTick starts the next timed check.
type watchTick struct{}

func tickWatch() tea.Cmd {
	return tea.Tick(watchEvery, func(time.Time) tea.Msg { return watchTick{} })
}

// diskState is what the background check found.
type diskState struct {
	root  string
	seq   int               // m.diskSeq when the check started
	tree  *collection.Node  // nil if it couldn't be read
	notes map[string]string // open notes' text on disk
	gone  map[string]bool   // open notes that no longer exist
	stamp string            // changes when any note in the folder changes
}

// startCheck starts a background check, unless one is running or there is
// nothing to check.
func (m *Model) startCheck() tea.Cmd {
	if m.checking || m.gitBusy || m.root == "" || m.screen != screenMain {
		return nil
	}
	m.checking = true
	m.storeTab()
	var paths []string
	for _, t := range m.tabs {
		if t.path != "" {
			paths = append(paths, t.path)
		}
	}
	root, seq := m.root, m.diskSeq
	return func() tea.Msg { return readDisk(root, seq, paths) }
}

// readDisk reads the tree and the open notes. It runs outside the UI.
func readDisk(root string, seq int, paths []string) diskState {
	st := diskState{root: root, seq: seq, notes: map[string]string{}, gone: map[string]bool{}}
	st.tree, _ = collection.ReadTree(root)
	for _, p := range paths {
		text, err := collection.ReadNote(p)
		switch {
		case err == nil:
			st.notes[p] = text
		case errors.Is(err, fs.ErrNotExist):
			st.gone[p] = true
		}
	}
	if st.tree != nil {
		st.stamp = stamp(st.tree)
	}
	return st
}

// stamp sums up every note's path, size and change time, so any change
// to any note gives a different stamp.
func stamp(n *collection.Node) string {
	var s []byte
	var walk func(n *collection.Node)
	walk = func(n *collection.Node) {
		for _, c := range n.Children {
			if c.IsDir {
				s = fmt.Appendf(s, "%s/\n", c.Path)
				walk(c)
			} else if info, err := os.Stat(c.Path); err == nil {
				s = fmt.Appendf(s, "%s %d %d\n", c.Path, info.Size(), info.ModTime().UnixNano())
			}
		}
	}
	walk(n)
	return string(s)
}

// treePaths lists every folder and note in a tree.
func treePaths(n *collection.Node) []string {
	var out []string
	var walk func(n *collection.Node)
	walk = func(n *collection.Node) {
		for _, c := range n.Children {
			out = append(out, c.Path)
			if c.IsDir {
				walk(c)
			}
		}
	}
	if n != nil {
		walk(n)
	}
	return out
}

// diskChanged puts changes from outside notat into the tree and the open
// notes. A result that is older than notat's own last write, or from
// another collection, is dropped: the next check will be up to date.
func (m *Model) diskChanged(st diskState) tea.Cmd {
	m.checking = false
	if st.root != m.root || st.seq != m.diskSeq || m.gitBusy || st.tree == nil {
		return nil
	}
	first := m.diskStamp == ""
	changed := st.stamp != m.diskStamp
	m.diskStamp = st.stamp
	if first || !changed {
		return nil
	}

	if !slices.Equal(treePaths(st.tree), treePaths(m.tree.root)) {
		m.tree.setRoot(st.tree)
		m.rebuildIndex()
	}

	m.storeTab()
	var closed, kept []string
	for i := len(m.tabs) - 1; i >= 0; i-- {
		t := m.tabs[i]
		switch {
		case t.path == "":
		case st.gone[t.path] && !t.dirty():
			closed = append(closed, m.relName(t.path))
			m.removeTab(i)
		case st.gone[t.path]:
			if m.keptOutside[t.path] != goneMark {
				m.keptOutside[t.path] = goneMark
				kept = append(kept, m.relName(t.path))
			}
		default:
			disk, ok := st.notes[t.path]
			if !ok || disk == t.saved || disk == m.keptOutside[t.path] {
				continue
			}
			if !t.dirty() {
				m.reloadTab(i, disk)
				continue
			}
			if !slices.Contains(m.outsideQueue, t.path) {
				m.outsideQueue = append(m.outsideQueue, t.path)
			}
		}
	}
	if len(m.tabs) > 0 {
		m.useTab(m.active)
	}
	switch {
	case len(kept) > 0:
		msg := fmt.Sprintf("Deleted outside notat, but has unsaved edits (save to keep it): %s", nameList(kept, 3))
		if len(closed) > 0 {
			msg += fmt.Sprintf(". Closed: %s", nameList(closed, 3))
		}
		m.fail(errors.New(msg))
	case len(closed) > 0:
		m.info(fmt.Sprintf("Deleted outside notat, closed: %s", nameList(closed, 3)))
	}
	return m.countBacklinks()
}

// goneMark in keptOutside means a deleted note's tab was kept.
const goneMark = "\x00gone"

// askOutside asks about the next note that changed outside notat while
// it had unsaved edits. It waits while another prompt or screen is open.
func (m *Model) askOutside() {
	if len(m.outsideQueue) == 0 || m.prompt != nil || m.screen != screenMain {
		return
	}
	path := m.outsideQueue[0]
	m.outsideQueue = m.outsideQueue[1:]
	m.storeTab()
	i := slices.IndexFunc(m.tabs, func(t tab) bool { return t.path == path })
	if i < 0 {
		m.askOutside()
		return
	}
	disk, err := collection.ReadNote(path)
	if err != nil || disk == m.tabs[i].saved {
		m.askOutside()
		return
	}
	keep := func(m *Model) tea.Cmd {
		m.keptOutside[path] = disk
		return nil
	}
	m.prompt = &prompt{
		text: fmt.Sprintf("%s changed outside notat. Load the new version?", m.relName(path)),
		hint: "[y] load it  [n] keep mine",
		onYes: func(m *Model) tea.Cmd {
			m.storeTab()
			if i := slices.IndexFunc(m.tabs, func(t tab) bool { return t.path == path }); i >= 0 {
				m.reloadTab(i, disk)
				m.useTab(m.active)
			}
			delete(m.keptOutside, path)
			return m.countBacklinks()
		},
		onNo:     keep,
		onCancel: keep,
	}
}

// reloadTab loads text from disk into tab i, as one undo step. The active
// tab's fields are kept in step, so storing it later doesn't undo this.
func (m *Model) reloadTab(i int, text string) {
	m.tabs[i].editor.Reload(text)
	m.tabs[i].saved = text
	if i == m.active {
		m.saved = text
	}
}
