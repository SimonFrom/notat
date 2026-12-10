package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/config"
	"github.com/SimonFrom/notat/internal/keymap"
	"github.com/SimonFrom/notat/internal/vault"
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

// splash is the start screen when there are several vaults to choose from.
type splash struct {
	folders []string
	cursor  int
}

// startFolders returns the vaults from the config that still exist, the
// last opened first.
func startFolders(cfg config.Config) []string {
	var out []string
	for _, f := range cfg.Recent() {
		if vault.IsFolder(f) {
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
	switch msg.String() {
	case "up":
		s.cursor = max(0, s.cursor-1)
	case "down":
		s.cursor = min(len(s.folders)-1, s.cursor+1)
	case "enter":
		folder := s.folders[s.cursor]
		if !vault.IsFolder(folder) {
			m.info(tildePath(folder) + " doesn't exist anymore")
			return nil
		}
		m.splash = nil
		m.cfg.Opened(folder)
		if err := config.Save(m.configPath, m.cfg); err != nil {
			m.fail(err)
		}
		return m.openVault(folder)
	}
	return nil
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
	parts = append(parts, styles.title.Render("Open a vault"), "")
	for i := first; i < len(s.folders) && i < first+visible; i++ {
		line := pad(truncate("  "+tildePath(s.folders[i]), w), w)
		if i == s.cursor {
			line = styles.treeCursor.Render(line)
		}
		parts = append(parts, line)
	}
	parts = append(parts, "")
	if m.message != "" {
		parts = append(parts, styles.errorMsg.Render(truncate(m.message, w)), "")
	}
	quit := keymap.Display(m.keys.Keys(keymap.Quit)[:1])
	parts = append(parts, styles.faint.Render(truncate("↑↓ pick · Enter open · "+quit+" quit", w)))

	// The list is as wide as the logo, so they line up.
	for i, p := range parts {
		if !strings.Contains(p, "\n") {
			parts[i] = pad(p, w)
		}
	}
	box := lipgloss.JoinVertical(lipgloss.Left, parts...)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}
