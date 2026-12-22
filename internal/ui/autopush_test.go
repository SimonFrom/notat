package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/git"
)

// startWithAutoPush starts notat on notes with auto_push = true.
func startWithAutoPush(t *testing.T, tmp, notes string) Model {
	t.Helper()
	cfgPath := filepath.Join(tmp, "config", "notat", "config.toml")
	os.MkdirAll(filepath.Dir(cfgPath), 0o755)
	writeFile(t, cfgPath, "base_folder = \""+notes+"\"\nauto_push = true\n")
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "data"))
	m := New(cfgPath)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(Model)
	return settle(t, m, m.Init())
}

func lastRemoteCommit(t *testing.T, notes string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", notes, "log", "-1", "--format=%s", "origin/main").CombinedOutput()
	if err != nil {
		t.Fatalf("git log: %v\n%s", err, out)
	}
	return strings.TrimSpace(string(out))
}

// runPush feeds the auto push wait for the current save, as if it ran out.
func runPush(t *testing.T, m Model) Model {
	t.Helper()
	next, cmd := m.Update(autoPushDue{saves: m.push.saves, root: m.root})
	return settle(t, next.(Model), cmd)
}

func TestAutoPushAfterSavesSettle(t *testing.T) {
	tmp, _, notes := gitRepos(t)
	m := startWithAutoPush(t, tmp, notes)
	m = settle(t, m, m.openNote(filepath.Join(notes, "a.md")))
	m = typeIn(t, m, "end", "1", "ctrl+s", "2", "ctrl+e") // a save by hand, then one on leaving
	if !m.push.unpushed || m.push.saves != 2 {
		t.Fatalf("unpushed %v, saves %d", m.push.unpushed, m.push.saves)
	}
	// The wait for the first save is out of date: a newer save came.
	next, cmd := m.Update(autoPushDue{saves: 1, root: m.root})
	if m = next.(Model); cmd != nil || m.gitBusy {
		t.Fatal("an older wait should not push")
	}
	m = runPush(t, m)
	if m.message != "Committed and pushed" || m.push.unpushed {
		t.Fatalf("message %q, unpushed %v", m.message, m.push.unpushed)
	}
	if got := lastRemoteCommit(t, notes); !strings.HasPrefix(got, "collection backup") {
		t.Errorf("remote commit = %q", got)
	}
}

func TestNoAutoPushByDefault(t *testing.T) {
	tmp, _, notes := gitRepos(t)
	m := startIn(t, tmp, notes)
	m = settle(t, m, m.openNote(filepath.Join(notes, "a.md")))
	m = typeIn(t, m, "end", "1", "ctrl+s")
	if m.push.unpushed || m.schedulePush() != nil {
		t.Error("saving without auto_push should not push")
	}
}

func TestAutoPushOutsideGit(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "A"})
	m.cfg.AutoPush = true
	// The opening pull finds no repo; forget that, to test the push's own check.
	m = settle(t, m, func() tea.Msg { return gitDone{auto: true, root: m.root, err: git.ErrNotRepo} })
	m.push.notRepo = false
	m = settle(t, m, m.openNote(filepath.Join(root, "a.md")))
	m = typeIn(t, m, "end", "1", "ctrl+s")
	m = runPush(t, m)
	if m.push.unpushed || !m.push.notRepo || m.message != "" {
		t.Errorf("outside git: unpushed %v, message %q", m.push.unpushed, m.message)
	}
	m = typeIn(t, m, "2", "ctrl+s")
	if m.push.unpushed {
		t.Error("once known not to be a repo, saves aren't counted")
	}
	if _, cmd := press(t, m, "ctrl+q"); !isQuit(cmd) {
		t.Error("quitting outside git should not ask about pushing")
	}
}

func TestQuitAsksToPush(t *testing.T) {
	tmp, _, notes := gitRepos(t)
	m := startWithAutoPush(t, tmp, notes)
	m = settle(t, m, m.openNote(filepath.Join(notes, "a.md")))
	m = typeIn(t, m, "end", "1", "ctrl+s")

	// n quits without pushing.
	m2, _ := press(t, m, "ctrl+q")
	if m2.prompt == nil || !strings.Contains(m2.prompt.text, "aren't pushed") {
		t.Fatal("quitting with unpushed saves should ask")
	}
	if _, cmd := press(t, m2, "n"); !isQuit(cmd) {
		t.Error("n should quit")
	}

	// y pushes, then quits.
	m2, _ = press(t, m, "ctrl+q")
	m2, cmd := press(t, m2, "y")
	if _, cmd = m2.Update(cmd()); !isQuit(cmd) {
		t.Errorf("y should quit after the push; message %q", m2.message)
	}
	if got := lastRemoteCommit(t, notes); !strings.HasPrefix(got, "collection backup") {
		t.Errorf("remote commit = %q", got)
	}
}

func TestQuitStaysWhenPushFails(t *testing.T) {
	tmp, _, notes := gitRepos(t)
	m := startWithAutoPush(t, tmp, notes)
	m = settle(t, m, m.openNote(filepath.Join(notes, "a.md")))
	m = typeIn(t, m, "end", "1", "ctrl+s")
	os.RemoveAll(filepath.Join(tmp, "remote.git"))

	m, _ = press(t, m, "ctrl+q")
	m, cmd := press(t, m, "y")
	next, cmd := m.Update(cmd())
	m = next.(Model)
	if isQuit(cmd) {
		t.Fatal("a failed push should keep notat open")
	}
	if !strings.Contains(m.message, "push failed") || !m.push.unpushed {
		t.Errorf("message %q, unpushed %v", m.message, m.push.unpushed)
	}
}
