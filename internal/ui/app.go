// Package ui holds the Bubble Tea models that make up the notat interface.
package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/config"
	"github.com/SimonFrom/notat/internal/vault"
)

const (
	defaultFolder = "~/notat"
	treeWidth     = 30
)

type screen int

const (
	screenSetup screen = iota // choosing the notes folder
	screenMain                // file tree and editor
)

type focus int

const (
	focusTree focus = iota
	focusEditor
)

// Model is the root model of the app.
type Model struct {
	configPath    string
	screen        screen
	width, height int

	setupInput textinput.Model
	setupText  string // explanation above the folder input

	root       string // notes folder
	tree       *fileTree
	treeHidden bool
	focus      focus

	editor   textarea.Model
	openPath string // note in the editor, "" if none
	saved    string // editor content as last saved

	prompt  *prompt
	message string // one-line feedback, cleared on the next key
	isError bool
}

// New returns the root model. It opens the notes folder from the config at
// configPath, or asks for one if there is none yet.
func New(configPath string) Model {
	m := Model{configPath: configPath, tree: newFileTree(), editor: newEditor()}

	m.setupInput = textinput.New()
	m.setupInput.Prompt = "> "
	m.setupInput.SetValue(defaultFolder)
	m.setupInput.CursorEnd()
	m.setupInput.Focus()
	m.setupText = "Where should your notes live? Type a new folder, or an existing one such as an Obsidian vault."

	cfg, err := config.Load(configPath)
	switch {
	case errors.Is(err, os.ErrNotExist):
		// First launch: ask for a folder.
	case err != nil:
		m.setupText = fmt.Sprintf("Couldn't read %s (%v). Choose your notes folder again:", configPath, err)
	case !vault.IsFolder(cfg.BaseFolder):
		m.setupText = fmt.Sprintf("Your notes folder %s doesn't exist anymore. Choose a folder:", cfg.BaseFolder)
		m.setupInput.SetValue(cfg.BaseFolder)
		m.setupInput.CursorEnd()
	default:
		m.openVault(cfg.BaseFolder)
	}
	return m
}

func newEditor() textarea.Model {
	ta := textarea.New()
	ta.ShowLineNumbers = false
	ta.Prompt = ""
	ta.CharLimit = 0
	ta.MaxHeight = 0
	ta.Placeholder = "Start writing…"
	return ta
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.update(msg)
	m.layout()
	return m, cmd
}

func (m *Model) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return nil
	case tea.KeyPressMsg:
		m.message = ""
		if m.screen == screenSetup {
			return m.updateSetup(msg)
		}
		if m.prompt != nil {
			return m.updatePrompt(msg)
		}
		return m.updateMain(msg)
	}

	// Other messages (cursor blink, paste) go to whatever has focus.
	var cmd tea.Cmd
	switch {
	case m.screen == screenSetup:
		m.setupInput, cmd = m.setupInput.Update(msg)
	case m.prompt != nil && m.prompt.hasInput:
		m.prompt.input, cmd = m.prompt.input.Update(msg)
	case m.focus == focusEditor:
		m.editor, cmd = m.editor.Update(msg)
	}
	return cmd
}

func (m *Model) updateSetup(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "ctrl+q":
		return tea.Quit
	case "enter":
		root, err := vault.OpenFolder(m.setupInput.Value())
		if err != nil {
			m.fail(err)
			return nil
		}
		if err := config.Save(m.configPath, config.Config{BaseFolder: root}); err != nil {
			m.fail(err)
			return nil
		}
		m.openVault(root)
		return nil
	}
	var cmd tea.Cmd
	m.setupInput, cmd = m.setupInput.Update(msg)
	return cmd
}

func (m *Model) openVault(root string) {
	m.root = root
	m.screen = screenMain
	m.focus = focusTree
	m.reloadTree("")
}

func (m *Model) updateMain(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "ctrl+q":
		return m.guardUnsaved(func(*Model) tea.Cmd { return tea.Quit })
	case "ctrl+s":
		if m.openPath != "" {
			if err := m.save(); err != nil {
				m.fail(err)
			}
		}
		return nil
	case "ctrl+b":
		m.treeHidden = !m.treeHidden
		if m.treeHidden && m.focus == focusTree && m.openPath != "" {
			return m.setFocus(focusEditor)
		}
		return nil
	case "ctrl+e":
		if m.focus == focusTree {
			return m.setFocus(focusEditor)
		}
		return m.setFocus(focusTree)
	}

	if m.focus == focusEditor {
		var cmd tea.Cmd
		m.editor, cmd = m.editor.Update(msg)
		return cmd
	}
	if m.treeHidden {
		return nil
	}
	return m.updateTree(msg)
}

func (m *Model) updateTree(msg tea.KeyPressMsg) tea.Cmd {
	t := m.tree
	switch msg.String() {
	case "up":
		t.up()
	case "down":
		t.down()
	case "left":
		t.collapse()
	case "right", "enter":
		n := t.selected()
		switch {
		case n == nil:
		case !n.IsDir:
			return m.openNote(n.Path)
		case msg.String() == "enter":
			t.toggle()
		default:
			t.expand()
		}
	case "f":
		dir := t.targetDir()
		m.askName("New note in "+m.relName(dir)+":", "", func(m *Model, name string) tea.Cmd {
			path, err := vault.CreateNote(dir, name)
			if err != nil {
				m.fail(err)
				return nil
			}
			m.reloadTree(path)
			return m.openNote(path)
		})
	case "F":
		dir := t.targetDir()
		m.askName("New folder in "+m.relName(dir)+":", "", func(m *Model, name string) tea.Cmd {
			path, err := vault.CreateFolder(dir, name)
			if err != nil {
				m.fail(err)
				return nil
			}
			m.tree.expanded[path] = true
			m.reloadTree(path)
			return nil
		})
	case "r":
		n := t.selected()
		if n == nil {
			return nil
		}
		old := n.Path
		m.askName("Rename "+m.relName(old)+" to:", vault.DisplayName(n.Name), func(m *Model, name string) tea.Cmd {
			path, err := vault.Rename(old, name)
			if err != nil {
				m.fail(err)
				return nil
			}
			if m.openPath != "" && vault.IsInside(m.openPath, old) {
				m.openPath = path + strings.TrimPrefix(m.openPath, old)
			}
			m.tree.renamed(old, path)
			m.reloadTree(path)
			return nil
		})
	case "d":
		n := t.selected()
		if n == nil {
			return nil
		}
		path := n.Path
		text := fmt.Sprintf("Move %s to the trash?", m.relName(path))
		if m.dirty() && vault.IsInside(m.openPath, path) {
			text += " Unsaved changes will be lost."
		}
		m.prompt = &prompt{text: text, hint: "[y] yes  [n] no", onYes: func(m *Model) tea.Cmd {
			if err := vault.Trash(path); err != nil {
				m.fail(err)
				return nil
			}
			if m.openPath != "" && vault.IsInside(m.openPath, path) {
				m.closeNote()
			}
			m.reloadTree("")
			m.info("Moved to the trash")
			return nil
		}}
	}
	return nil
}

// openNote loads the note at path into the editor and focuses it.
func (m *Model) openNote(path string) tea.Cmd {
	if path == m.openPath {
		return m.setFocus(focusEditor)
	}
	return m.guardUnsaved(func(m *Model) tea.Cmd {
		content, err := vault.ReadNote(path)
		if err != nil {
			m.fail(err)
			return nil
		}
		m.editor.SetValue(content)
		m.editor.MoveToBegin()
		m.openPath = path
		// Compare against the editor's version of the text, which may differ
		// slightly from the file (tabs become spaces).
		m.saved = m.editor.Value()
		return m.setFocus(focusEditor)
	})
}

func (m *Model) closeNote() {
	m.openPath = ""
	m.saved = ""
	m.editor.Reset()
	m.setFocus(focusTree)
}

func (m *Model) save() error {
	content := m.editor.Value()
	if err := vault.SaveNote(m.openPath, content); err != nil {
		return err
	}
	m.saved = content
	return nil
}

func (m *Model) dirty() bool {
	return m.openPath != "" && m.editor.Value() != m.saved
}

// guardUnsaved runs then right away, or first asks whether to save the open
// note if it has unsaved changes.
func (m *Model) guardUnsaved(then func(*Model) tea.Cmd) tea.Cmd {
	if !m.dirty() {
		return then(m)
	}
	m.prompt = &prompt{
		text: fmt.Sprintf("Save changes to %s?", m.relName(m.openPath)),
		hint: "[y] save  [n] don't save  [esc] cancel",
		onYes: func(m *Model) tea.Cmd {
			if err := m.save(); err != nil {
				m.fail(err)
				return nil
			}
			return then(m)
		},
		onNo: then,
	}
	return nil
}

func (m *Model) setFocus(f focus) tea.Cmd {
	if f == focusEditor && m.openPath == "" {
		m.info("Open a note first")
		return nil
	}
	m.focus = f
	if f == focusTree {
		m.treeHidden = false
		m.editor.Blur()
		return nil
	}
	return m.editor.Focus()
}

// reloadTree rereads the notes folder and selects path if given.
func (m *Model) reloadTree(path string) {
	root, err := vault.ReadTree(m.root)
	if err != nil {
		m.fail(err)
		return
	}
	m.tree.setRoot(root)
	if path != "" {
		m.tree.selectPath(path)
	}
}

// relName is path relative to the notes folder, for messages.
func (m *Model) relName(path string) string {
	rel, err := filepath.Rel(m.root, path)
	if err != nil || rel == "." {
		return filepath.Base(m.root)
	}
	return rel
}

func (m *Model) fail(err error) {
	m.message, m.isError = err.Error(), true
}

func (m *Model) info(text string) {
	m.message, m.isError = text, false
}

// layout sizes the editor to the space it has.
func (m *Model) layout() {
	w, h := m.editorSize()
	m.editor.SetWidth(max(1, w-1))
	m.editor.SetHeight(max(1, h))
}

func (m *Model) treeSize() int {
	if m.treeHidden {
		return 0
	}
	return min(treeWidth, m.width/2)
}

// editorSize is the width and height of the editor area.
func (m *Model) editorSize() (int, int) {
	w := m.width
	if tw := m.treeSize(); tw > 0 {
		w -= tw + 1 // tree and separator
	}
	return w, m.bodyHeight()
}

func (m *Model) bodyHeight() int {
	h := m.height - 1 // status bar
	if m.prompt != nil || m.message != "" {
		h--
	}
	return max(1, h)
}

func (m Model) View() tea.View {
	var content string
	if m.width > 0 {
		if m.screen == screenSetup {
			content = m.setupView()
		} else {
			content = m.mainView()
		}
	}
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func (m Model) setupView() string {
	width := min(70, m.width-4)
	m.setupInput.SetWidth(width - 2)
	parts := []string{
		styles.title.Render("Welcome to notat"),
		"",
		lipgloss.NewStyle().Width(width).Render(m.setupText),
		"",
		m.setupInput.View(),
		"",
	}
	if m.message != "" {
		parts = append(parts, styles.errorMsg.Width(width).Render(m.message), "")
	}
	parts = append(parts, styles.faint.Render("Enter to continue · Ctrl+Q to quit"))
	box := lipgloss.JoinVertical(lipgloss.Left, parts...)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func (m Model) mainView() string {
	h := m.bodyHeight()
	ew, _ := m.editorSize()

	var editor string
	if m.openPath == "" {
		editor = lipgloss.Place(ew, h, lipgloss.Center, lipgloss.Center,
			styles.faint.Render("No note open. Pick one in the file tree, or press f to create one."))
	} else {
		editor = lipgloss.NewStyle().PaddingLeft(1).Render(m.editor.View())
	}

	body := editor
	if tw := m.treeSize(); tw > 0 {
		tree := m.tree.view(tw, h, m.focus == focusTree, m.openPath)
		sep := styles.separator.Render(strings.TrimSuffix(strings.Repeat("│\n", h), "\n"))
		body = lipgloss.JoinHorizontal(lipgloss.Top, fixHeight(tree, h), sep, editor)
	}

	lines := []string{fixHeight(body, h)}
	switch {
	case m.prompt != nil:
		lines = append(lines, m.prompt.view(m.width))
	case m.message != "":
		style := styles.message
		if m.isError {
			style = styles.errorMsg
		}
		lines = append(lines, style.Render(truncate(" "+m.message, m.width)))
	}
	lines = append(lines, m.statusBar())
	return strings.Join(lines, "\n")
}

func (m Model) statusBar() string {
	left := " No note open"
	state := ""
	if m.openPath != "" {
		left = " " + m.relName(m.openPath)
		if m.dirty() {
			state = styles.unsaved.Render("  ● Unsaved")
		} else {
			state = styles.saved.Render("  ✓ Saved")
		}
	}
	right := ""
	if m.openPath != "" {
		text := m.editor.Value()
		right = fmt.Sprintf("%d words · %d characters ", vault.WordCount(text), vault.CharCount(text))
	}
	space := m.width - lipgloss.Width(left) - lipgloss.Width(state) - lipgloss.Width(right)
	if space < 1 {
		left = truncate(left, max(0, lipgloss.Width(left)+space-1))
		space = 1
	}
	return styles.statusBar.Render(left) + state + styles.statusBar.Render(strings.Repeat(" ", space)+right)
}

// fixHeight pads or cuts s to exactly h lines.
func fixHeight(s string, h int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	for len(lines) < h {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}
