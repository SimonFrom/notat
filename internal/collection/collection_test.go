package collection

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func TestOpenFolderCreatesMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "notes")
	got, err := OpenFolder(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != path || !IsFolder(path) {
		t.Errorf("OpenFolder = %q, folder exists = %v", got, IsFolder(path))
	}
}

func TestOpenFolderKeepsExisting(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, ".obsidian", "app.json"), "{}")
	write(t, filepath.Join(root, "note.md"), "hi")
	if _, err := OpenFolder(root); err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(root, "note.md")) || !exists(filepath.Join(root, ".obsidian", "app.json")) {
		t.Error("existing collection content was changed")
	}
}

func TestOpenFolderRejects(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file.md")
	write(t, file, "")
	for _, path := range []string{"", "   ", file} {
		if _, err := OpenFolder(path); err == nil {
			t.Errorf("OpenFolder(%q) should fail", path)
		}
	}
}

func TestExpandHome(t *testing.T) {
	t.Setenv("HOME", "/home/test")
	cases := map[string]string{"~": "/home/test", "~/notes": "/home/test/notes", "/abs": "/abs", "~other": "~other"}
	for in, want := range cases {
		if got, _ := ExpandHome(in); got != want {
			t.Errorf("ExpandHome(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestReadTree(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "b.md"), "")
	write(t, filepath.Join(root, "A.md"), "")
	write(t, filepath.Join(root, "image.png"), "")
	write(t, filepath.Join(root, ".obsidian", "app.json"), "")
	write(t, filepath.Join(root, ".hidden.md"), "")
	write(t, filepath.Join(root, "zfolder", "inner.md"), "")
	write(t, filepath.Join(root, "Afolder", "x.txt"), "")

	tree, err := ReadTree(root)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, c := range tree.Children {
		names = append(names, c.Name)
	}
	if got, want := strings.Join(names, ","), "Afolder,zfolder,A.md,b.md"; got != want {
		t.Errorf("children = %s, want %s", got, want)
	}
	if len(tree.Children[0].Children) != 0 {
		t.Error("non-markdown file inside a folder should be hidden")
	}
	if len(tree.Children[1].Children) != 1 {
		t.Error("note inside a folder is missing")
	}
}

func TestCreateNoteAndFolder(t *testing.T) {
	dir := t.TempDir()
	path, err := CreateNote(dir, "todo")
	if err != nil || path != filepath.Join(dir, "todo.md") || !exists(path) {
		t.Fatalf("CreateNote = %q, %v", path, err)
	}
	if _, err := CreateNote(dir, "todo.md"); err == nil {
		t.Error("creating an existing note should fail")
	}
	folder, err := CreateFolder(dir, "Projects")
	if err != nil || !IsFolder(folder) {
		t.Fatalf("CreateFolder = %q, %v", folder, err)
	}
	if _, err := CreateFolder(dir, "Projects"); err == nil {
		t.Error("creating an existing folder should fail")
	}
}

func TestValidateName(t *testing.T) {
	for _, bad := range []string{"", "  ", ".", "..", "a/b", ".hidden"} {
		if ValidateName(bad) == nil {
			t.Errorf("ValidateName(%q) should fail", bad)
		}
	}
	if err := ValidateName("My note"); err != nil {
		t.Errorf("ValidateName(My note) = %v", err)
	}
}

func TestRename(t *testing.T) {
	dir := t.TempDir()
	note := filepath.Join(dir, "old.md")
	write(t, note, "content")
	write(t, filepath.Join(dir, "taken.md"), "keep me")

	got, err := Rename(note, "new")
	if err != nil || got != filepath.Join(dir, "new.md") || !exists(got) || exists(note) {
		t.Fatalf("Rename note = %q, %v", got, err)
	}
	if _, err := Rename(got, "taken"); err == nil {
		t.Error("renaming onto an existing note should fail")
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "taken.md")); string(data) != "keep me" {
		t.Error("existing note was overwritten")
	}

	folder := filepath.Join(dir, "Folder")
	write(t, filepath.Join(folder, "in.md"), "")
	newFolder, err := Rename(folder, "Renamed")
	if err != nil || !exists(filepath.Join(newFolder, "in.md")) {
		t.Fatalf("Rename folder = %q, %v", newFolder, err)
	}
	if filepath.Ext(newFolder) == ".md" {
		t.Error("folders should not get .md")
	}
}

func TestReadAndSaveNote(t *testing.T) {
	path := filepath.Join(t.TempDir(), "n.md")
	write(t, path, "a\r\nb\r\n")
	got, err := ReadNote(path)
	if err != nil || got != "a\nb\n" {
		t.Fatalf("ReadNote = %q, %v", got, err)
	}
	if err := SaveNote(path, "saved"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != "saved" {
		t.Errorf("file = %q", data)
	}
}

func TestIsInside(t *testing.T) {
	cases := []struct {
		path, base string
		want       bool
	}{
		{"/a/b/c.md", "/a/b", true},
		{"/a/b", "/a/b", true},
		{"/a/bc.md", "/a/b", false},
		{"/a", "/a/b", false},
	}
	for _, c := range cases {
		if got := IsInside(c.path, c.base); got != c.want {
			t.Errorf("IsInside(%q, %q) = %v", c.path, c.base, got)
		}
	}
}

func TestTrash(t *testing.T) {
	root := t.TempDir()
	trash := filepath.Join(t.TempDir(), "Trash")
	now := time.Date(2026, 12, 9, 22, 30, 0, 0, time.Local)

	note := filepath.Join(root, "my note.md")
	write(t, note, "1")
	if err := trashTo(note, trash, now); err != nil {
		t.Fatal(err)
	}
	if exists(note) || !exists(filepath.Join(trash, "files", "my note.md")) {
		t.Fatal("note was not moved to trash")
	}
	info, _ := os.ReadFile(filepath.Join(trash, "info", "my note.md.trashinfo"))
	want := "[Trash Info]\nPath=" + strings.ReplaceAll(note, " ", "%20") + "\nDeletionDate=2026-12-09T22:30:00\n"
	if string(info) != want {
		t.Errorf("trashinfo = %q, want %q", info, want)
	}

	// A second note with the same name gets a new name in the trash.
	write(t, note, "2")
	if err := trashTo(note, trash, now); err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(trash, "files", "my note 2.md")) || !exists(filepath.Join(trash, "info", "my note 2.md.trashinfo")) {
		t.Error("duplicate name was not handled")
	}

	folder := filepath.Join(root, "Folder")
	write(t, filepath.Join(folder, "a.md"), "")
	if err := trashTo(folder, trash, now); err != nil {
		t.Fatal(err)
	}
	if exists(folder) || !exists(filepath.Join(trash, "files", "Folder", "a.md")) {
		t.Error("folder was not moved to trash")
	}
}

func TestCounts(t *testing.T) {
	text := "Hello  world\n\nthis is æøå"
	if got := WordCount(text); got != 5 {
		t.Errorf("WordCount = %d, want 5", got)
	}
	if got := CharCount(text); got != 23 {
		t.Errorf("CharCount = %d, want 23", got)
	}
	if WordCount("") != 0 || CharCount("") != 0 {
		t.Error("empty text should count 0")
	}
}

func TestCreateNoteAt(t *testing.T) {
	root := t.TempDir()
	path, err := CreateNoteAt(root, "Projects/New idea")
	if err != nil || path != filepath.Join(root, "Projects", "New idea.md") {
		t.Fatalf("CreateNoteAt = %q, %v", path, err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"../outside", "a/../../b", ".hidden/x", ""} {
		if _, err := CreateNoteAt(root, bad); err == nil {
			t.Errorf("CreateNoteAt(%q) should fail", bad)
		}
	}
}

func TestNaturalOrder(t *testing.T) {
	names := []string{"Step 10 - b", "step 2 - a", "Step 1", "Step 9", "Week 10", "Week 9", "a", "B", "Step 02", "x100", "x20y", "x20"}
	slices.SortFunc(names, func(a, b string) int {
		switch {
		case NaturalLess(a, b):
			return -1
		case NaturalLess(b, a):
			return 1
		}
		return 0
	})
	want := []string{"a", "B", "Step 1", "Step 02", "step 2 - a", "Step 9", "Step 10 - b", "Week 9", "Week 10", "x20", "x20y", "x100"}
	if !slices.Equal(names, want) {
		t.Errorf("order = %q\nwant    %q", names, want)
	}
}

func TestTreeIsInNaturalOrder(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"Step 10.md", "Step 2.md", "Step 1.md"} {
		os.WriteFile(filepath.Join(dir, n), nil, 0o644)
	}
	os.Mkdir(filepath.Join(dir, "Z folder"), 0o755)
	tree, err := ReadTree(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range tree.Children {
		got = append(got, c.Name)
	}
	if want := []string{"Z folder", "Step 1.md", "Step 2.md", "Step 10.md"}; !slices.Equal(got, want) {
		t.Errorf("tree = %q, want %q", got, want)
	}
}
