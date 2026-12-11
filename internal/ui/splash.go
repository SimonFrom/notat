package ui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/collection"
	"github.com/SimonFrom/notat/internal/config"
	"github.com/SimonFrom/notat/internal/keymap"
)

// logo is the notat logo as text.
const logo = ` __   __     ______     ______   ______     ______
/\ "-.\ \   /\  __ \   /\__  _\ /\  __ \   /\__  _\
\ \ \-.  \  \ \ \/\ \  \/_/\ \/ \ \  __ \  \/_/\ \/
 \ \_\\"\_\  \ \_____\    \ \_\  \ \_\ \_\    \ \_\
  \/_/ \/_/   \/_____/     \/_/   \/_/\/_/     \/_/`

// logoView returns the logo in the theme's colour, or "" if it doesn't fit
// in width × height.
func logoView(width, height int) string {
	if lipgloss.Width(logo) > width || lipgloss.Height(logo) > height {
		return ""
	}
	return styles.logo.Render(logo)
}

// splash is the start screen when there are several collections to choose
// from. The row after the last collection is "+ New collection".
type splash struct {
	folders []string
	cursor  int
	naming  bool // typing the path of a new collection
	input   textinput.Model
}

func newSplash(folders []string) *splash {
	in := textinput.New()
	in.Prompt = "> "
	in.Placeholder = "~/path/to/new/folder"
	return &splash{folders: folders, input: in}
}

// startFolders returns the collections from the config that still exist, the
// last opened first.
func startFolders(cfg config.Config) []string {
	var out []string
	for _, f := range cfg.Recent() {
		if collection.IsFolder(f) {
			out = append(out, f)
		}
	}
	return out
}

func (m *Model) updateSplash(msg tea.KeyPressMsg) tea.Cmd {
	s := m.splash
	if m.keys.Match(keymap.General, msg.String()) == keymap.Quit {
		return tea.Quit
	}
	if s.naming {
		switch msg.String() {
		case "esc":
			s.naming = false
			s.input.Blur()
			return nil
		case "enter":
			root, err := collection.OpenFolder(s.input.Value())
			if err != nil {
				m.fail(err)
				return nil
			}
			return m.startIn(root)
		}
		var cmd tea.Cmd
		s.input, cmd = s.input.Update(msg)
		return cmd
	}
	switch msg.String() {
	case "up":
		s.cursor = max(0, s.cursor-1)
	case "down":
		s.cursor = min(len(s.folders), s.cursor+1)
	case "enter":
		if s.cursor == len(s.folders) {
			s.naming = true
			s.input.SetValue("")
			return s.input.Focus()
		}
		folder := s.folders[s.cursor]
		if !collection.IsFolder(folder) {
			m.info(tildePath(folder) + " doesn't exist anymore")
			return nil
		}
		return m.startIn(folder)
	}
	return nil
}

// startIn leaves the start screen and opens the collection at folder.
func (m *Model) startIn(folder string) tea.Cmd {
	m.splash = nil
	m.cfg.Opened(folder)
	if err := config.Save(m.configPath, m.cfg); err != nil {
		m.fail(err)
	}
	return m.openCollection(folder)
}

func (m Model) splashView() string {
	s := m.splash
	w := max(20, min(lipgloss.Width(logo), m.width-4))
	visible := max(1, min(len(s.folders), m.height-16))
	first := clamp(s.cursor-visible/2, 0, max(0, len(s.folders)-visible))

	parts := []string{}
	if l := logoView(m.width-2, m.height-8-visible); l != "" {
		parts = append(parts, l, "", "")
	}
	parts = append(parts, styles.title.Render("Open a collection"), "")
	for i := first; i < len(s.folders) && i < first+visible; i++ {
		line := pad("  "+truncateLeft(tildePath(s.folders[i]), w-2), w)
		if i == s.cursor {
			line = styles.treeCursor.Render(line)
		}
		parts = append(parts, line)
	}
	newRow := pad("  + New collection", w)
	switch {
	case s.cursor == len(s.folders) && !s.naming:
		newRow = styles.treeCursor.Render(newRow)
	case !s.naming:
		newRow = styles.faint.Render(newRow)
	}
	parts = append(parts, newRow)
	if s.naming {
		s.input.SetWidth(w - 4)
		parts = append(parts, "  "+inputView(s.input))
	}
	parts = append(parts, "")
	if m.message != "" {
		parts = append(parts, styles.errorMsg.Render(truncate(m.message, w)), "")
	}
	quit := keymap.Display(m.keys.Keys(keymap.Quit)[:1])
	hint := "↑↓ pick · Enter open · " + quit + " quit"
	if s.naming {
		hint = "New or existing folder · Enter open · Esc back"
	}
	parts = append(parts, styles.faint.Render(truncate(hint, w)))

	// The list is as wide as the logo, so they line up.
	for i, p := range parts {
		if !strings.Contains(p, "\n") {
			parts[i] = pad(p, w)
		}
	}
	box := lipgloss.JoinVertical(lipgloss.Left, parts...)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// truncateLeft cuts s from the start to fit width, so the end of a path,
// the folder's own name, stays visible.
func truncateLeft(s string, width int) string {
	r := []rune(s)
	if len(r) <= width {
		return s
	}
	if width < 1 {
		return ""
	}
	return "…" + string(r[len(r)-width+1:])
}
