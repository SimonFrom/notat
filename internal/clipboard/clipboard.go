// Package clipboard copies text to the system clipboard with a desktop
// clipboard tool (wl-copy, xclip or xsel).
package clipboard

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ErrNoTool means no clipboard tool was found. Callers can then copy
// through the terminal instead (OSC 52).
var ErrNoTool = errors.New("no clipboard tool found")

// tool returns the command for the first available clipboard tool.
func tool(getenv func(string) string, lookPath func(string) (string, error)) []string {
	var candidates [][]string
	if getenv("WAYLAND_DISPLAY") != "" {
		candidates = append(candidates, []string{"wl-copy"})
	}
	if getenv("DISPLAY") != "" {
		candidates = append(candidates,
			[]string{"xclip", "-selection", "clipboard"},
			[]string{"xsel", "--clipboard", "--input"})
	}
	for _, c := range candidates {
		if _, err := lookPath(c[0]); err == nil {
			return c
		}
	}
	return nil
}

// Copy puts text on the system clipboard. It returns ErrNoTool if no
// clipboard tool is available.
func Copy(text string) error {
	args := tool(os.Getenv, exec.LookPath)
	if args == nil {
		return ErrNoTool
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin = strings.NewReader(text)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("copy with %s: %v %s", args[0], err, strings.TrimSpace(string(out)))
	}
	return nil
}
