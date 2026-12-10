// Package git pulls and pushes a notes folder by running the git command
// in the background. It never asks for input: anything that would need a
// password or passphrase fails with an error instead.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ErrConflict means the repo has merge conflicts to resolve.
var ErrConflict = errors.New("there are conflicts in the git repo. Resolve them outside of notat")

// ErrNotRepo means the folder isn't in a git repo.
var ErrNotRepo = errors.New("this folder isn't a git repo")

// IsRepo reports whether dir is inside a git work tree.
func IsRepo(ctx context.Context, dir string) bool {
	out, err := run(ctx, dir, "rev-parse", "--is-inside-work-tree")
	return err == nil && strings.TrimSpace(out) == "true"
}

// PullResult is what a pull did.
type PullResult struct {
	Changed []string // files the pull changed, relative to the repo root
}

// Pull pulls the current branch, merging if the branches have diverged.
func Pull(ctx context.Context, dir string) (PullResult, error) {
	var res PullResult
	if !IsRepo(ctx, dir) {
		return res, ErrNotRepo
	}
	if conflicted(ctx, dir) {
		return res, ErrConflict
	}
	before, _ := run(ctx, dir, "rev-parse", "HEAD")
	if _, err := run(ctx, dir, "pull", "--no-rebase", "--no-edit"); err != nil {
		if conflicted(ctx, dir) {
			return res, ErrConflict
		}
		return res, err
	}
	after, _ := run(ctx, dir, "rev-parse", "HEAD")
	before, after = strings.TrimSpace(before), strings.TrimSpace(after)
	if before != "" && before != after {
		out, err := run(ctx, dir, "diff", "--name-only", before, after)
		if err == nil {
			res.Changed = lines(out)
		}
	}
	return res, nil
}

// PushResult is what a push did.
type PushResult struct {
	Committed bool // there were changes, and they were committed
	UpToDate  bool // the remote already had everything
}

// Push stages every change in dir, commits it with message if there is
// anything to commit, and pushes.
func Push(ctx context.Context, dir, message string) (PushResult, error) {
	var res PushResult
	if !IsRepo(ctx, dir) {
		return res, ErrNotRepo
	}
	if conflicted(ctx, dir) {
		return res, ErrConflict
	}
	if _, err := run(ctx, dir, "add", "--all", "--", "."); err != nil {
		return res, err
	}
	if _, err := run(ctx, dir, "diff", "--cached", "--quiet"); err != nil {
		var exit *exec.ExitError
		if !errors.As(errors.Unwrap(err), &exit) {
			return res, err
		}
		// Exit code 1: there are staged changes.
		if _, err := run(ctx, dir, "commit", "--quiet", "-m", message); err != nil {
			return res, err
		}
		res.Committed = true
	}
	out, err := run(ctx, dir, "push")
	if err != nil {
		if strings.Contains(out, "[rejected]") || strings.Contains(out, "fetch first") {
			return res, errors.New("push rejected: the remote has changes you don't have. Pull first")
		}
		return res, err
	}
	res.UpToDate = strings.Contains(out, "Everything up-to-date")
	return res, nil
}

// conflicted reports whether the repo has unmerged files.
func conflicted(ctx context.Context, dir string) bool {
	out, err := run(ctx, dir, "diff", "--name-only", "--diff-filter=U")
	return err == nil && strings.TrimSpace(out) != ""
}

func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// run runs git in dir and returns its output. On failure the error holds
// git's message.
func run(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Stdin = nil
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	if os.Getenv("GIT_SSH_COMMAND") == "" {
		cmd.Env = append(cmd.Env, "GIT_SSH_COMMAND=ssh -o BatchMode=yes")
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	switch {
	case errors.Is(err, exec.ErrNotFound):
		return "", errors.New("git isn't installed")
	case ctx.Err() != nil:
		return out.String(), fmt.Errorf("git %s took too long", args[0])
	case err != nil:
		return out.String(), fmt.Errorf("git %s: %s: %w", args[0], lastLine(out.String()), err)
	}
	return out.String(), nil
}

// lastLine returns git's most useful line: the last one starting with
// "fatal:" or "error:", or else the last that isn't a hint.
func lastLine(s string) string {
	ls := lines(s)
	for i := len(ls) - 1; i >= 0; i-- {
		l := ls[i]
		for _, p := range []string{"fatal: ", "error: "} {
			if strings.HasPrefix(l, p) {
				return strings.TrimPrefix(l, p)
			}
		}
	}
	for i := len(ls) - 1; i >= 0; i-- {
		if !strings.HasPrefix(ls[i], "hint:") {
			return ls[i]
		}
	}
	return "failed"
}
