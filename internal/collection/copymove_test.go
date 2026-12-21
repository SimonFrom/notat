package collection

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCopyName(t *testing.T) {
	for in, want := range map[string]string{"Step.md": "Copy Step", "Notes": "Copy Notes", "a.MD": "Copy a"} {
		if got := CopyName(in); got != want {
			t.Errorf("CopyName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCopyNote(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "Templates", "Step.md")
	write(t, src, "# Step")
	dir := filepath.Join(root, "Steps")
	os.Mkdir(dir, 0o755)

	got, err := Copy(src, dir, "Copy Step")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "Copy Step.md"); got != want {
		t.Errorf("Copy = %q, want %q", got, want)
	}
	if read(t, got) != "# Step" || read(t, src) != "# Step" {
		t.Error("copy and original should both hold the text")
	}
}

func TestCopyFolder(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "Project")
	write(t, filepath.Join(src, "a.md"), "a")
	write(t, filepath.Join(src, "Sub", "b.md"), "b")
	write(t, filepath.Join(src, "img.png"), "png")
	write(t, filepath.Join(src, ".hidden"), "h")

	got, err := Copy(src, root, "Copy Project")
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"a.md", "Sub/b.md", "img.png", ".hidden"} {
		if !exists(filepath.Join(got, rel)) {
			t.Errorf("%s missing in the copy", rel)
		}
	}
	if read(t, filepath.Join(got, "Sub", "b.md")) != "b" {
		t.Error("copied note has the wrong text")
	}
}

func TestCopyRefuses(t *testing.T) {
	root := t.TempDir()
	note := filepath.Join(root, "Step.md")
	write(t, note, "new")
	write(t, filepath.Join(root, "Copy Step.md"), "old")
	folder := filepath.Join(root, "F")
	write(t, filepath.Join(folder, "Sub", "x.md"), "")

	if _, err := Copy(note, root, "Copy Step"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("taken name: err = %v", err)
	}
	if read(t, filepath.Join(root, "Copy Step.md")) != "old" {
		t.Error("an existing note was overwritten")
	}
	for _, dir := range []string{folder, filepath.Join(folder, "Sub")} {
		if _, err := Copy(folder, dir, "Copy F"); err == nil {
			t.Errorf("copying a folder into %s should fail", dir)
		}
		if exists(filepath.Join(dir, "Copy F")) {
			t.Error("a refused copy left a folder behind")
		}
	}
	if _, err := Copy(note, root, " "); err == nil {
		t.Error("an empty name should fail")
	}
}

func TestMove(t *testing.T) {
	root := t.TempDir()
	note := filepath.Join(root, "A", "n.md")
	write(t, note, "text")
	dir := filepath.Join(root, "B")
	os.Mkdir(dir, 0o755)

	got, err := Move(note, dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(dir, "n.md") || read(t, got) != "text" || exists(note) {
		t.Errorf("Move = %q; old still there = %v", got, exists(note))
	}

	folder := filepath.Join(root, "A")
	write(t, filepath.Join(folder, "x.md"), "x")
	got, err = Move(folder, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(got, "x.md")) {
		t.Error("folder content didn't move along")
	}
}

func TestMoveRefuses(t *testing.T) {
	root := t.TempDir()
	note := filepath.Join(root, "n.md")
	write(t, note, "mine")
	write(t, filepath.Join(root, "B", "n.md"), "theirs")
	folder := filepath.Join(root, "F")
	write(t, filepath.Join(folder, "Sub", "x.md"), "")

	_, err := Move(note, filepath.Join(root, "B"))
	if err == nil || err.Error() != "n.md already exists in B" {
		t.Errorf("taken name: err = %v", err)
	}
	if read(t, filepath.Join(root, "B", "n.md")) != "theirs" || !exists(note) {
		t.Error("a refused move changed files")
	}
	if _, err := Move(note, root); err == nil {
		t.Error("moving into its own folder should fail")
	}
	for _, dir := range []string{folder, filepath.Join(folder, "Sub")} {
		if _, err := Move(folder, dir); err == nil {
			t.Errorf("moving a folder into %s should fail", dir)
		}
	}
	if !exists(filepath.Join(folder, "Sub", "x.md")) {
		t.Error("a refused move changed the folder")
	}
}

func TestMoveTargets(t *testing.T) {
	root := t.TempDir()
	for _, rel := range []string{"A/n.md", "A/Sub/x.md", "B/y.md", "C/D/z.md", ".obsidian/app.json"} {
		write(t, filepath.Join(root, rel), "")
	}
	tree, err := ReadTree(root)
	if err != nil {
		t.Fatal(err)
	}
	rels := func(paths []string) []string {
		var out []string
		for _, p := range paths {
			r, _ := filepath.Rel(root, p)
			out = append(out, filepath.ToSlash(r))
		}
		return out
	}

	if got, want := rels(MoveTargets(tree, filepath.Join(root, "A", "n.md"))), []string{".", "A/Sub", "B", "C", "C/D"}; !slices.Equal(got, want) {
		t.Errorf("targets for a note = %v, want %v", got, want)
	}
	if got, want := rels(MoveTargets(tree, filepath.Join(root, "A"))), []string{"B", "C", "C/D"}; !slices.Equal(got, want) {
		t.Errorf("targets for a folder = %v, want %v", got, want)
	}
}
