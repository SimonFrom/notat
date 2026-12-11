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

// gitRepos makes a bare remote with two clones, other and notes, isolated
// from the user's git config.
func gitRepos(t *testing.T) (tmp, other, notes string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	tmp = t.TempDir()
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(tmp, "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for k, v := range map[string]string{
		"GIT_AUTHOR_NAME": "T", "GIT_AUTHOR_EMAIL": "t@example.com",
		"GIT_COMMITTER_NAME": "T", "GIT_COMMITTER_EMAIL": "t@example.com",
	} {
		t.Setenv(k, v)
	}
	remote := filepath.Join(tmp, "remote.git")
	other, notes = filepath.Join(tmp, "other"), filepath.Join(tmp, "notes")
	run := func(dir string, args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run(tmp, "init", "--quiet", "--bare", "-b", "main", remote)
	run(tmp, "clone", "--quiet", remote, other)
	writeFile(t, filepath.Join(other, "a.md"), "A")
	run(other, "add", ".")
	run(other, "commit", "--quiet", "-m", "first")
	run(other, "push", "--quiet", "-u", "origin", "main")
	run(tmp, "clone", "--quiet", remote, notes)
	// The other clone gets ahead, so opening notes has something to pull.
	writeFile(t, filepath.Join(other, "a.md"), "A changed")
	writeFile(t, filepath.Join(other, "new.md"), "N")
	run(other, "add", ".")
	run(other, "commit", "--quiet", "-m", "second")
	run(other, "push", "--quiet")
	return tmp, other, notes
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// startIn starts notat with notes as the notes folder and runs Init.
func startIn(t *testing.T, tmp, notes string) Model {
	t.Helper()
	cfgPath := filepath.Join(tmp, "config", "notat", "config.toml")
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, cfgPath, "base_folder = \""+notes+"\"\n")
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "data"))
	m := New(cfgPath)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(Model)
	return settle(t, m, m.Init())
}

func TestPullOnOpenAndPush(t *testing.T) {
	tmp, other, notes := gitRepos(t)
	m := startIn(t, tmp, notes)
	if m.message != "Pulled 2 changed files" {
		t.Fatalf("message = %q", m.message)
	}
	if m.gitBusy {
		t.Error("git should be done")
	}
	if !strings.Contains(m.View().Content, "new") {
		t.Error("the pulled note should be in the file tree")
	}

	// Push with an unsaved tab asks first.
	m = settle(t, m, m.openNoteIn(filepath.Join(notes, "a.md"), nil, true))
	m = typeIn(t, m, "end", "!", "alt+P")
	if m.prompt == nil || m.prompt.text != "Unsaved changes in a. Save before pushing?" {
		t.Fatalf("push should name the unsaved note: %+v", m.prompt)
	}
	m = typeIn(t, m, "y")
	if m.message != "Committed and pushed" || m.dirty() {
		t.Fatalf("message = %q, dirty %v", m.message, m.dirty())
	}
	out, err := exec.Command("git", "-C", notes, "log", "-1", "--format=%s").Output()
	if err != nil || !strings.HasPrefix(string(out), "collection backup: ") {
		t.Errorf("commit message = %q, %v", out, err)
	}

	// The other clone pulls it.
	cmd := exec.Command("git", "pull", "--quiet")
	cmd.Dir = other
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if data, _ := os.ReadFile(filepath.Join(other, "a.md")); string(data) != "A changed!" {
		t.Errorf("other a.md = %q", data)
	}

	m = typeIn(t, m, "alt+P")
	if m.message != "Nothing to push" {
		t.Errorf("message = %q", m.message)
	}
}

func TestPullRefreshesTabsAndReportsConflicts(t *testing.T) {
	tmp, other, notes := gitRepos(t)
	m := startIn(t, tmp, notes)
	m = settle(t, m, m.openNoteIn(filepath.Join(notes, "a.md"), nil, true))
	m = settle(t, m, m.openNoteIn(filepath.Join(notes, "new.md"), nil, true))

	commit := func(name, text string) {
		writeFile(t, filepath.Join(other, name), text)
		for _, args := range [][]string{{"add", "."}, {"commit", "--quiet", "-m", "x"}, {"push", "--quiet"}} {
			cmd := exec.Command("git", args...)
			cmd.Dir = other
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, out)
			}
		}
	}

	// A tab without unsaved changes is reloaded.
	commit("new.md", "N2")
	m = typeIn(t, m, "alt+p")
	if m.editor.Text() != "N2" || m.dirty() {
		t.Errorf("new.md tab = %q (dirty %v), message %q", m.editor.Text(), m.dirty(), m.message)
	}

	// Both sides change a.md: pushing is rejected, pulling conflicts.
	commit("a.md", "theirs")
	m = typeIn(t, m, "alt+1", "end", " mine", "ctrl+s", "alt+P")
	if !m.isError || !strings.Contains(m.message, "Pull first") {
		t.Fatalf("push: %q", m.message)
	}
	m = typeIn(t, m, "alt+p")
	if m.message != conflictMessage {
		t.Errorf("pull: %q", m.message)
	}
}

func TestNotARepo(t *testing.T) {
	m, _ := setUp(t)
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(m.root))
	// setUp doesn't run the pull it starts; finish it quietly.
	m = settle(t, m, func() tea.Msg { return gitDone{auto: true, root: m.root, err: git.ErrNotRepo} })
	if m.gitBusy || m.message != "" {
		t.Fatalf("the pull on open should say nothing here: %q", m.message)
	}
	m = typeIn(t, m, "alt+p")
	if m.message != "This folder isn't a git repo" {
		t.Errorf("message = %q", m.message)
	}
}

func TestDocStartEndKeys(t *testing.T) {
	m, root := notesFolder(t, map[string]string{"a.md": "one\ntwo\nthree"})
	m = settle(t, m, m.openNote(filepath.Join(root, "a.md")))
	m = typeIn(t, m, "ctrl+alt+down")
	if m.editor.Cursor().Line != 2 {
		t.Errorf("ctrl+alt+down: %v", m.editor.Cursor())
	}
	m = typeIn(t, m, "ctrl+alt+shift+up")
	if m.editor.Cursor().Line != 0 || m.editor.SelectedText() != "one\ntwo\nthree" {
		t.Errorf("ctrl+alt+shift+up: %v %q", m.editor.Cursor(), m.editor.SelectedText())
	}
}

func TestNameList(t *testing.T) {
	if got := nameList([]string{"a", "b"}, 3); got != "a, b" {
		t.Errorf("got %q", got)
	}
	if got := nameList([]string{"a", "b", "c", "d", "e"}, 3); got != "a, b, c and 2 more" {
		t.Errorf("got %q", got)
	}
}
