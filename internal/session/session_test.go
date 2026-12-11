package session

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	path := PathFor(filepath.Join(t.TempDir(), "notat", "config.toml"))
	if s, err := Load(path); err != nil || len(s.Collections) != 0 {
		t.Fatalf("missing file: %v, %v", s, err)
	}
	var s Sessions
	work := State{Folder: "/notes/work", Tabs: []Tab{{"a.md", 3, 4}, {"sub/b.md", 0, 0}}, Active: 1, Beside: 0,
		Expanded: []string{"sub"}, TreeHidden: true}
	s.Set(work)
	s.Set(State{Folder: "/notes/home", Beside: -1})
	work.Active = 0
	s.Set(work) // replaces, doesn't add
	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, s) || len(got.Collections) != 2 {
		t.Errorf("got %+v\nwant %+v", got, s)
	}
	if st, ok := got.For("/notes/work"); !ok || st.Active != 0 || st.Tabs[0].Line != 3 {
		t.Errorf("For = %+v, %v", st, ok)
	}
	if _, ok := got.For("/elsewhere"); ok {
		t.Error("no state for an unknown folder")
	}
	data, _ := os.ReadFile(path)
	if !strings.HasPrefix(string(data), "# notat remembers") {
		t.Error("the file should explain itself")
	}
}

func TestLoadBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.toml")
	os.WriteFile(path, []byte("not = [toml"), 0o644)
	if _, err := Load(path); err == nil {
		t.Error("a broken file should give an error")
	}
}
