package ui

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/collection"
	"github.com/SimonFrom/notat/internal/git"
)

const gitTimeout = 2 * time.Minute

// conflictMessage is shown when the repo has merge conflicts.
const conflictMessage = "There are conflicts in the git repo. Resolve them outside of notat."

// gitDone carries the result of a background pull or push.
type gitDone struct {
	push   bool // a push; else a pull
	auto   bool // the pull when a folder is opened
	root   string
	pull   git.PullResult
	pushed git.PushResult
	err    error
}

// gitPull pulls the notes folder in the background. auto is the pull when
// a folder is opened: it says nothing if the folder isn't a git repo.
func (m *Model) gitPull(auto bool) tea.Cmd {
	if m.gitBusy {
		if !auto {
			m.info("Git is still busy")
		}
		return nil
	}
	m.gitBusy = true
	if !auto {
		m.info("Pulling…")
	}
	root := m.root
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
		defer cancel()
		if auto && !git.IsRepo(ctx, root) {
			return gitDone{auto: true, root: root, err: git.ErrNotRepo}
		}
		res, err := git.Pull(ctx, root)
		return gitDone{auto: auto, root: root, pull: res, err: err}
	}
}

// gitPush stages, commits and pushes, first asking whether to save notes
// with unsaved changes.
func (m *Model) gitPush() tea.Cmd {
	if m.gitBusy {
		m.info("Git is still busy")
		return nil
	}
	m.storeTab()
	var names []string
	for _, t := range m.tabs {
		if t.dirty() {
			names = append(names, collection.DisplayName(filepath.Base(t.path)))
		}
	}
	if len(names) == 0 {
		return m.startPush(false)
	}
	m.prompt = &prompt{
		text: fmt.Sprintf("Unsaved changes in %s. Save before pushing?", nameList(names, 3)),
		hint: "[y] save and push  [n] push without them  [esc] cancel",
		onYes: func(m *Model) tea.Cmd {
			if err := m.saveAll(); err != nil {
				m.fail(err)
				return nil
			}
			return tea.Batch(m.startPush(false), m.countBacklinks())
		},
		onNo: func(m *Model) tea.Cmd { return m.startPush(false) },
	}
	return nil
}

// startPush commits and pushes in the background. auto is the push after
// saves: it says nothing if the folder isn't a git repo.
func (m *Model) startPush(auto bool) tea.Cmd {
	m.gitBusy = true
	m.push.unpushed, m.push.running = false, true
	m.info("Pushing…")
	root := m.root
	message := "collection backup: " + time.Now().Format("2006-01-02 15:04:05")
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
		defer cancel()
		if auto && !git.IsRepo(ctx, root) {
			return gitDone{push: true, auto: true, root: root, err: git.ErrNotRepo}
		}
		res, err := git.Push(ctx, root, message)
		return gitDone{push: true, auto: auto, root: root, pushed: res, err: err}
	}
}

// saveAll saves every tab with unsaved changes.
func (m *Model) saveAll() error {
	m.storeTab()
	for i, t := range m.tabs {
		if !t.dirty() {
			continue
		}
		text := t.editor.Text()
		m.diskSeq++
		if err := collection.SaveNote(t.path, text); err != nil {
			return err
		}
		m.tabs[i].saved = text
		m.noteSaved()
	}
	if len(m.tabs) > 0 {
		m.useTab(m.active)
	}
	return nil
}

// gitFinished shows the result of a pull or push, and goes on with
// quitting if that waits for git.
func (m *Model) gitFinished(msg gitDone) tea.Cmd {
	m.gitBusy = false
	if msg.root != m.root {
		return nil // another folder was opened meanwhile
	}
	if msg.push {
		if cmd, done := m.pushFinished(msg); done {
			return cmd
		}
	}
	cmd := m.gitResult(msg)
	if !msg.push && m.push.quitAfter != nil { // quitting waited for this pull
		return tea.Batch(cmd, m.startPush(false))
	}
	return cmd
}

// gitResult shows the result of a pull or push.
func (m *Model) gitResult(msg gitDone) tea.Cmd {
	op := "pull"
	if msg.push {
		op = "push"
	}
	switch {
	case msg.auto && errors.Is(msg.err, git.ErrNotRepo):
		m.push.notRepo, m.push.unpushed = true, false
		if m.message == "Pushing…" {
			m.message = ""
		}
		return nil
	case errors.Is(msg.err, git.ErrConflict):
		m.fail(errors.New(conflictMessage))
		return nil
	case errors.Is(msg.err, git.ErrNotRepo):
		m.fail(errors.New("This folder isn't a git repo"))
		return nil
	case msg.err != nil:
		m.fail(fmt.Errorf("Git %s failed: %v", op, msg.err))
		return nil
	case msg.push && msg.pushed.Committed:
		m.info("Committed and pushed")
	case msg.push && msg.pushed.UpToDate:
		m.info("Nothing to push")
	case msg.push:
		m.info("Pushed")
	case len(msg.pull.Changed) == 0:
		m.info("Git: up to date")
	default:
		n := len(msg.pull.Changed)
		m.info(fmt.Sprintf("Pulled %d changed %s", n, plural(n, "file", "files")))
		var sel string
		if n := m.tree.selected(); n != nil {
			sel = n.Path
		}
		m.reloadTree(sel)
		m.refreshTabs()
		return m.countBacklinks()
	}
	return nil
}

// refreshTabs reloads tabs whose notes changed on disk. Tabs with unsaved
// changes are kept as they are, and named in a message.
func (m *Model) refreshTabs() {
	m.storeTab()
	var kept []string
	for i := len(m.tabs) - 1; i >= 0; i-- {
		t := m.tabs[i]
		text, err := collection.ReadNote(t.path)
		switch {
		case err != nil && !t.dirty():
			m.removeTab(i) // deleted by the pull
		case err != nil || text == t.saved:
		case t.dirty():
			kept = append(kept, m.relName(t.path))
		default:
			pos := t.editor.Cursor()
			t.editor.SetText(text)
			t.editor.Select(pos, pos)
			m.tabs[i].saved = text
		}
	}
	if len(m.tabs) > 0 {
		m.useTab(m.active)
	}
	if len(kept) > 0 {
		m.fail(fmt.Errorf("Changed by the pull but you have unsaved edits, kept yours: %s", strings.Join(kept, ", ")))
	}
}

// nameList joins names, showing at most max of them: "a, b, c and 2 more".
func nameList(names []string, max int) string {
	if len(names) <= max {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(names[:max], ", "), len(names)-max)
}
