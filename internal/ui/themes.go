package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/config"
	"github.com/SimonFrom/notat/internal/search"
	"github.com/SimonFrom/notat/internal/theme"
)

// themePicker is the F3 list of themes. Moving in it shows each theme.
type themePicker struct {
	names   []string // every theme
	shown   []string // the names that match the search
	cursor  int
	before  string // the theme in use when the picker opened
	input   textinput.Model
	problem string // what's wrong with the theme shown, if anything
}

// themeDir is the folder for the user's own themes, next to config.toml.
func (m *Model) themeDir() string {
	return filepath.Join(filepath.Dir(m.configPath), "themes")
}

// loadTheme colours the app with theme name. Mistakes in theme files are
// shown in the bottom bar, and returned.
func (m *Model) loadTheme(name string) string {
	t, errs := theme.Load(m.themeDir(), name)
	useTheme(t)
	if len(errs) == 0 {
		return ""
	}
	problem := fmt.Sprintf("theme: %v", errs[0])
	if n := len(errs) - 1; n > 0 {
		problem += fmt.Sprintf(" and %d more", n)
	}
	m.fail(errors.New(problem))
	return problem
}

// showTheme shows the picked theme while the picker is open, and keeps
// its problems in the bottom bar.
func (m *Model) showTheme(changed bool) {
	p := m.picker
	if changed && p.current() != "" {
		p.problem = m.loadTheme(p.current())
	}
	if m.message == "" && p.problem != "" {
		m.fail(errors.New(p.problem))
	}
}

func (m *Model) openThemePicker() {
	in := textinput.New()
	in.Prompt = "> "
	in.Placeholder = "type to search"
	in.Focus()
	current := m.cfg.Theme
	if current == "" {
		current = theme.Default
	}
	p := &themePicker{names: theme.Names(m.themeDir()), before: current, input: in}
	p.filter()
	for i, n := range p.shown {
		if n == current {
			p.cursor = i
		}
	}
	m.picker = p
	p.problem = m.loadTheme(current) // files may have changed since they were read
}

// filter keeps the names that match the search, best first.
func (p *themePicker) filter() {
	q := strings.TrimSpace(p.input.Value())
	p.shown = p.shown[:0]
	if q == "" {
		p.shown = append(p.shown, p.names...)
	} else {
		type hit struct {
			name  string
			score int
		}
		var hits []hit
		for _, n := range p.names {
			if score, _, ok := search.Fuzzy(q, n, 0); ok {
				hits = append(hits, hit{n, score})
			}
		}
		sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
		for _, h := range hits {
			p.shown = append(p.shown, h.name)
		}
	}
	p.cursor = clamp(p.cursor, 0, len(p.shown)-1)
}

func (p *themePicker) current() string {
	if len(p.shown) == 0 {
		return ""
	}
	return p.shown[p.cursor]
}

func (m *Model) updateThemePicker(msg tea.KeyPressMsg) tea.Cmd {
	p := m.picker
	switch msg.String() {
	case "esc":
		m.picker = nil
		m.loadTheme(p.before)
		return nil
	case "enter":
		name := p.current()
		if name == "" {
			return nil
		}
		m.picker = nil
		m.cfg.Theme = name
		if name == theme.Default {
			m.cfg.Theme = ""
		}
		if err := config.Save(m.configPath, m.cfg); err != nil {
			m.fail(err)
			return nil
		}
		m.loadTheme(name)
		if m.message == "" {
			m.info("Theme: " + name)
		}
		return nil
	case "ctrl+n":
		m.copyTheme(p.current())
		return nil
	}
	before := p.current()
	var cmd tea.Cmd
	switch msg.String() {
	case "up":
		p.cursor = max(0, p.cursor-1)
	case "down":
		p.cursor = min(len(p.shown)-1, p.cursor+1)
	case "pgup":
		p.cursor = max(0, p.cursor-10)
	case "pgdown":
		p.cursor = min(len(p.shown)-1, p.cursor+10)
	default:
		p.input, cmd = p.input.Update(msg)
		p.filter()
	}
	m.showTheme(p.current() != before)
	return cmd
}

// copyTheme writes a new theme file that starts from base, with every
// colour listed, for the user to change.
func (m *Model) copyTheme(base string) {
	if base == "" {
		return
	}
	dir := m.themeDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		m.fail(fmt.Errorf("create themes folder: %w", err))
		return
	}
	name := "my-" + strings.TrimPrefix(base, "my-")
	path := filepath.Join(dir, name+".toml")
	for i := 2; fileExists(path); i++ {
		path = filepath.Join(dir, fmt.Sprintf("%s-%d.toml", name, i))
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err == nil {
		_, err = f.WriteString(theme.Template(dir, base))
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil {
		m.fail(fmt.Errorf("write theme: %w", err))
		return
	}
	m.picker.names = theme.Names(dir)
	m.picker.filter()
	m.info("Made " + tildePath(path) + ". Change its colours, then pick it here.")
}

func (p *themePicker) view(width, height int, inUse string) string {
	w := max(24, min(50, width-8))
	p.input.SetWidth(w - 4)
	lines := []string{styles.title.Render("Theme"), inputView(p.input), ""}
	visible := max(1, min(len(p.shown), height-12))
	first := clamp(p.cursor-visible/2, 0, max(0, len(p.shown)-visible))
	if len(p.shown) == 0 {
		lines = append(lines, styles.faint.Render("No themes match"))
	}
	for i := first; i < len(p.shown) && i < first+visible; i++ {
		mark := "  "
		if p.shown[i] == inUse {
			mark = "● "
		}
		line := pad(truncate(mark+p.shown[i], w), w)
		if i == p.cursor {
			line = styles.popupSelected.Render(line)
		}
		lines = append(lines, line)
	}
	lines = append(lines, "", styles.faint.Render(truncate("↑↓ try · Enter keep · Esc undo · Ctrl+N copy to edit", w)))
	for i := range lines {
		lines[i] = pad(lines[i], w)
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.border.GetForeground()).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}
