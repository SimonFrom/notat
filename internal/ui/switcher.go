package ui

import (
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/collection"
	"github.com/SimonFrom/notat/internal/config"
)

// switcher is the modal for opening another notes folder.
type switcher struct {
	folders []string
	cursor  int
	inPath  bool // the path field has focus, not the list
	input   textinput.Model
}

func (m *Model) openSwitcher() {
	in := textinput.New()
	in.Prompt = "> "
	in.Placeholder = "~/path/to/folder"
	s := &switcher{folders: m.cfg.Recent(), input: in}
	for i, f := range s.folders {
		if f == m.root {
			s.cursor = i
		}
	}
	if len(s.folders) == 0 {
		s.inPath = true
		s.input.Focus()
	}
	m.switcher = s
}

func (m *Model) updateSwitcher(msg tea.KeyPressMsg) tea.Cmd {
	s := m.switcher
	key := msg.String()
	switch {
	case key == "esc":
		m.switcher = nil
	case key == "tab" || key == "shift+tab":
		s.inPath = !s.inPath || len(s.folders) == 0
		if s.inPath {
			return s.input.Focus()
		}
		s.input.Blur()
	case s.inPath && key == "enter":
		root, err := collection.OpenFolder(s.input.Value())
		if err != nil {
			m.fail(err)
			return nil
		}
		return m.switchFolder(root)
	case s.inPath:
		var cmd tea.Cmd
		s.input, cmd = s.input.Update(msg)
		return cmd
	case key == "up":
		s.cursor = max(0, s.cursor-1)
	case key == "down":
		s.cursor = min(len(s.folders)-1, s.cursor+1)
	case key == "enter" && len(s.folders) > 0:
		folder := s.folders[s.cursor]
		if !collection.IsFolder(folder) {
			m.info(tildePath(folder) + " doesn't exist anymore. Press Delete to remove it from the list.")
			return nil
		}
		return m.switchFolder(folder)
	case key == "delete" && len(s.folders) > 0:
		folder := s.folders[s.cursor]
		if folder == m.root {
			m.info("The open folder can't be removed from the list")
			return nil
		}
		m.cfg.Forget(folder)
		if err := config.Save(m.configPath, m.cfg); err != nil {
			m.fail(err)
			return nil
		}
		s.folders = m.cfg.Recent()
		s.cursor = clamp(s.cursor, 0, len(s.folders)-1)
		m.info("Removed from the list")
	}
	return nil
}

// switchFolder opens root as the notes folder, asking about unsaved
// changes first.
func (m *Model) switchFolder(root string) tea.Cmd {
	m.switcher = nil
	if root == m.root {
		m.info("That folder is already open")
		return nil
	}
	st := m.sessionState()
	return m.guardAllUnsaved(func(m *Model) tea.Cmd {
		if err := m.saveSession(st); err != nil {
			m.fail(err)
			return nil
		}
		m.cfg.Opened(root)
		if err := config.Save(m.configPath, m.cfg); err != nil {
			m.fail(err)
			return nil
		}
		m.closeAllTabs()
		m.tree = newFileTree()
		m.recent = nil
		m.treeHidden = false
		m.gitBusy = false // a running git command belongs to the old folder
		cmd := m.openCollection(root)
		m.info("Opened " + tildePath(root))
		return cmd
	})
}

func (s *switcher) view(width, height int, current string) string {
	w := max(20, min(70, width-8))
	lines := []string{styles.title.Render("Open folder"), ""}

	// Show a window of the list around the cursor if it's long.
	visible := max(1, min(len(s.folders), height-14))
	first := clamp(s.cursor-visible/2, 0, max(0, len(s.folders)-visible))
	if len(s.folders) == 0 {
		lines = append(lines, styles.faint.Render("No recent folders"))
	}
	for i := first; i < len(s.folders) && i < first+visible; i++ {
		f := s.folders[i]
		mark := "  "
		if f == current {
			mark = "● "
		}
		text := tildePath(f)
		missing := !collection.IsFolder(f)
		if missing {
			text += " (missing)"
		}
		line := pad(truncate(mark+text, w), w)
		switch {
		case i == s.cursor && !s.inPath:
			line = styles.treeCursor.Render(line)
		case i == s.cursor:
			line = styles.treeCursorBlurred.Render(line)
		case missing:
			line = styles.faint.Render(line)
		}
		lines = append(lines, line)
	}

	s.input.SetWidth(w - 8)
	label := "Path "
	if s.inPath {
		label = styles.title.Render(label)
	} else {
		label = styles.faint.Render(label)
	}
	lines = append(lines, "", label+inputView(s.input), "")
	hint := "↑↓ pick · Enter open · Del remove · Tab path · Esc close"
	if s.inPath {
		hint = "Enter open or create · Tab list · Esc close"
	}
	lines = append(lines, styles.faint.Render(truncate(hint, w)))

	for i := range lines {
		lines[i] = pad(lines[i], w)
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.border.GetForeground()).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

// tildePath shortens the home folder to ~ for display.
func tildePath(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if path == home {
		return "~"
	}
	if rel, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok {
		return "~/" + rel
	}
	return path
}
