package git

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// setUp makes a bare remote and two clones of it, a and b, isolated from
// the user's git config.
func setUp(t *testing.T) (a, b string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	tmp := t.TempDir()
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(tmp, "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for k, v := range map[string]string{
		"GIT_AUTHOR_NAME": "Test", "GIT_AUTHOR_EMAIL": "test@example.com",
		"GIT_COMMITTER_NAME": "Test", "GIT_COMMITTER_EMAIL": "test@example.com",
	} {
		t.Setenv(k, v)
	}
	remote := filepath.Join(tmp, "remote.git")
	a, b = filepath.Join(tmp, "a"), filepath.Join(tmp, "b")
	gitT(t, tmp, "init", "--quiet", "--bare", "-b", "main", remote)
	gitT(t, tmp, "clone", "--quiet", remote, a)
	write(t, a, "first.md", "hello")
	gitT(t, a, "add", ".")
	gitT(t, a, "commit", "--quiet", "-m", "first")
	gitT(t, a, "push", "--quiet", "-u", "origin", "main")
	gitT(t, tmp, "clone", "--quiet", remote, b)
	return a, b
}

func gitT(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestPushAndPull(t *testing.T) {
	a, b := setUp(t)
	ctx := context.Background()

	write(t, a, "note.md", "from a")
	res, err := Push(ctx, a, "collection backup: test")
	if err != nil || !res.Committed {
		t.Fatalf("Push = %+v, %v", res, err)
	}
	res, err = Push(ctx, a, "collection backup: test")
	if err != nil || res.Committed || !res.UpToDate {
		t.Errorf("second Push = %+v, %v", res, err)
	}

	pull, err := Pull(ctx, b)
	if err != nil || len(pull.Changed) != 1 || pull.Changed[0] != "note.md" {
		t.Fatalf("Pull = %+v, %v", pull, err)
	}
	if data, _ := os.ReadFile(filepath.Join(b, "note.md")); string(data) != "from a" {
		t.Errorf("note.md = %q", data)
	}
	pull, err = Pull(ctx, b)
	if err != nil || len(pull.Changed) != 0 {
		t.Errorf("second Pull = %+v, %v", pull, err)
	}
}

func TestPushRejectedAndConflict(t *testing.T) {
	a, b := setUp(t)
	ctx := context.Background()
	write(t, a, "first.md", "a's version")
	if _, err := Push(ctx, a, "a"); err != nil {
		t.Fatal(err)
	}
	write(t, b, "first.md", "b's version")
	_, err := Push(ctx, b, "b")
	if err == nil || !strings.Contains(err.Error(), "Pull first") {
		t.Fatalf("Push should be rejected: %v", err)
	}
	if _, err := Pull(ctx, b); !errors.Is(err, ErrConflict) {
		t.Fatalf("Pull = %v, want a conflict", err)
	}
	if _, err := Push(ctx, b, "b"); !errors.Is(err, ErrConflict) {
		t.Errorf("Push during a conflict = %v", err)
	}
}

func TestNotRepo(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	if IsRepo(context.Background(), dir) {
		t.Fatal("temp dir is no repo")
	}
	if _, err := Pull(context.Background(), dir); !errors.Is(err, ErrNotRepo) {
		t.Errorf("Pull = %v", err)
	}
}
