// Package ui holds the Bubble Tea models that make up the notat interface.
package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SimonFrom/notat/internal/collection"
	"github.com/SimonFrom/notat/internal/config"
	"github.com/SimonFrom/notat/internal/editor"
	"github.com/SimonFrom/notat/internal/keymap"
	"github.com/SimonFrom/notat/internal/links"
	"github.com/SimonFrom/notat/internal/spell"
	"github.com/SimonFrom/notat/internal/theme"
)

const (
	defaultFolder = "~/notat"
)

type screen int

const (
	screenSetup  screen = iota // choosing the notes folder
	screenMain                 // file tree and editor
	screenSplash               // logo and a list of collections to open
)

type focus int

const (
	focusTree focus = iota
	focusEditor
)

// Model is the root model of the app.
type Model struct {
	configPath    string
	cfg           config.Config
	keys          keymap.Keymap
	keyErrors     []string     // problems with keybinds in config.toml
	picker        *themePicker // the F3 theme list, nil when closed
	tabPick       *tabPicker   // which tab to close for a new one, nil when closed
	screen        screen
	width, height int

	setupInput textinput.Model
	setupText  string // explanation above the folder input

	root       string // notes folder
	tree       *fileTree
	treeHidden bool
	focus      focus

	editor   *editor.Editor
	openPath string // note in the editor, "" if none
	saved    string // editor content as last saved

	index          *links.Index   // every note, for resolving links
	tabs           []tab          // open notes; the active one is in the fields above
	active         int            // index of the active tab
	splitWith      *editor.Editor // the note shown next to the active one, nil if none
	lastEditor     *editor.Editor // the note active before the current one
	dragging       bool           // the mouse is selecting text
	gitBusy        bool           // a git pull or push is running
	push           autoPush       // auto push after saves
	initCmd        tea.Cmd        // run at startup: the first git pull
	complete       *linkComplete  // notes suggested after [[, nil when hidden
	completeOff    *editor.Pos    // [[ where the suggestions were closed with Esc
	spelling       spelling       // the spellchecker (spellbox.go)
	backlinks      int            // notes linking to the open note, -1 while counting
	backlinkID     int            // the newest backlink count
	backlinkCancel context.CancelFunc

	prompt   *prompt
	switcher *switcher // folder switcher, nil when closed
	splash   *splash   // start screen, nil when not shown
	help     *help     // keybind help, nil when closed
	cheat    *help     // markdown cheatsheet, nil when closed
	finder   *finder   // Find note / Search in notes, nil when closed
	mover    *mover    // the folder list for moving a note, nil when closed
	treeClip string    // note or folder copied in the tree, "" if none
	recent   []string  // notes opened this session, newest first
	message  string    // one-line feedback, cleared on the next key
	isError  bool

	// Changes from outside notat (watch.go).
	checking     bool              // a background check is running
	diskSeq      int               // counts notat's own writes; older checks are dropped
	diskStamp    string            // what the last check saw, to spot changes
	keptOutside  map[string]string // per note: the outside version the user chose not to load
	outsideQueue []string          // notes to ask about, changed outside with unsaved edits
}

// New returns the root model. It opens the notes folder from the config at
// configPath, or asks for one if there is none yet.
func New(configPath string) Model {
	m := Model{configPath: configPath, tree: newFileTree(), editor: newEditor(),
		index: links.NewIndex(nil), backlinks: -1, keptOutside: map[string]string{},
		spelling: spelling{checker: new(*spell.Checker)}}

	m.setupInput = textinput.New()
	m.setupInput.Prompt = "> "
	m.setupInput.SetValue(defaultFolder)
	m.setupInput.CursorEnd()
	m.setupInput.Focus()
	m.setupText = "Where should your notes live? Type a new folder, or an existing one such as an Obsidian vault."

	cfg, err := config.Load(configPath)
	if err == nil {
		m.cfg = cfg
		if err := config.AddKeybindsHelp(configPath); err != nil {
			m.fail(err)
		}
	}
	m.loadKeys()
	m.loadTheme(m.cfg.Theme)
	m.editor.LineNumbers = m.cfg.ShowLineNumbers()
	m.editor.ScrollPastEnd = m.cfg.PastEnd()
	m.checkSpelling(m.editor)
	switch {
	case errors.Is(err, os.ErrNotExist):
		// First launch: ask for a folder.
	case err != nil:
		m.setupText = fmt.Sprintf("Couldn't read %s (%v). Choose your notes folder again:", configPath, err)
	case !collection.IsFolder(cfg.BaseFolder):
		m.setupText = fmt.Sprintf("Your notes folder %s doesn't exist anymore. Choose a folder:", cfg.BaseFolder)
		m.setupInput.SetValue(cfg.BaseFolder)
		m.setupInput.CursorEnd()
	case len(startFolders(cfg)) > 1:
		m.screen = screenSplash
		m.splash = newSplash(startFolders(cfg))
	default:
		m.initCmd = m.openCollection(cfg.BaseFolder)
	}
	if len(m.keyErrors) > 0 {
		m.fail(fmt.Errorf("config.toml: %s (%s shows all)", m.keyErrors[0], keymap.Display(m.keys.Keys(keymap.Help)[:1])))
		if n := len(m.keyErrors) - 1; n > 0 {
			m.message += fmt.Sprintf(" and %d more", n)
		}
	}
	return m
}

// loadKeys builds the keymap from the [keybinds] in the config.
func (m *Model) loadKeys() {
	km, errs := keymap.New(m.cfg.Keybinds)
	m.keys, m.keyErrors = km, nil
	for _, err := range errs {
		m.keyErrors = append(m.keyErrors, err.Error())
	}
}

func newEditor() *editor.Editor {
	e := editor.New()
	e.Placeholder = "Start writing…"
	return e
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.initCmd, m.loadSpelling(), tickWatch())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	before := m.cursorState()
	var cmd tea.Cmd
	if key, ok := msg.(tea.KeyPressMsg); !ok || !m.updateSpellBox(key) {
		cmd = m.update(msg)
		if wait := m.followCursor(before, msg); wait != nil {
			cmd = tea.Batch(cmd, wait)
		}
	}
	if wait := m.schedulePush(); wait != nil {
		cmd = tea.Batch(cmd, wait)
	}
	m.askOutside()
	m.layout()
	return m, cmd
}

// dialogOpen reports whether a dialog covers the main screen.
func (m *Model) dialogOpen() bool {
	return m.prompt != nil || m.switcher != nil || m.mover != nil || m.help != nil || m.cheat != nil ||
		m.finder != nil || m.picker != nil || m.tabPick != nil
}

func (m *Model) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return nil
	case copyResult:
		return m.copied(msg)
	case tea.MouseMsg:
		return m.updateMouse(msg)
	case searchDone:
		m.searched(msg)
		return nil
	case backlinksCounted:
		m.backlinksCounted(msg)
		return nil
	case gitDone:
		return m.gitFinished(msg)
	case autoPushDue:
		return m.autoPushDue(msg)
	case spellLoaded:
		m.spellingLoaded(msg)
		return nil
	case spellRested:
		return m.spellRested(msg)
	case spellSuggested:
		m.spellSuggested(msg)
		return nil
	case watchTick:
		return tea.Batch(m.startCheck(), tickWatch())
	case tea.FocusMsg:
		return m.startCheck()
	case diskState:
		return m.diskChanged(msg)
	case tea.KeyPressMsg:
		m.message = ""
		if m.screen == screenSetup {
			return m.updateSetup(msg)
		}
		if m.screen == screenSplash {
			return m.updateSplash(msg)
		}
		if m.help != nil {
			return m.updateHelp(msg)
		}
		if m.cheat != nil {
			return m.updateCheatsheet(msg)
		}
		if m.picker != nil {
			return m.updateThemePicker(msg)
		}
		if m.prompt != nil {
			return m.updatePrompt(msg)
		}
		if m.tabPick != nil {
			return m.updateTabPicker(msg)
		}
		switch m.keys.Match(keymap.General, msg.String()) {
		case keymap.Help:
			m.help = &help{}
			return nil
		case keymap.Cheatsheet:
			m.cheat = &help{}
			return nil
		case keymap.ThemePicker:
			m.openThemePicker()
			return nil
		}
		if m.finder != nil {
			return m.updateFinder(msg)
		}
		if m.switcher != nil {
			return m.updateSwitcher(msg)
		}
		if m.mover != nil {
			return m.updateMover(msg)
		}
		return m.updateMain(msg)
	}

	// Other messages (cursor blink, paste) go to whatever has focus.
	var cmd tea.Cmd
	switch {
	case m.screen == screenSetup:
		m.setupInput, cmd = m.setupInput.Update(msg)
	case m.screen == screenSplash:
		if m.splash.naming {
			m.splash.input, cmd = m.splash.input.Update(msg)
		}
	case m.prompt != nil && m.prompt.hasInput:
		m.prompt.input, cmd = m.prompt.input.Update(msg)
	case m.picker != nil:
		m.picker.input, cmd = m.picker.input.Update(msg)
	case m.prompt != nil, m.help != nil, m.cheat != nil, m.tabPick != nil:
	case m.finder != nil:
		cmd = m.updateFinderInput(msg)
	case m.switcher != nil:
		if m.switcher.inPath {
			m.switcher.input, cmd = m.switcher.input.Update(msg)
		}
	case m.mover != nil:
		m.mover.input, cmd = m.mover.input.Update(msg)
	case m.focus == focusEditor:
		cmd = m.updateEditorMsg(msg)
	}
	return cmd
}

func (m *Model) updateSetup(msg tea.KeyPressMsg) tea.Cmd {
	if m.keys.Match(keymap.General, msg.String()) == keymap.Quit {
		return tea.Quit
	}
	switch msg.String() {
	case "enter":
		root, err := collection.OpenFolder(m.setupInput.Value())
		if err != nil {
			m.fail(err)
			return nil
		}
		m.cfg.Opened(root)
		if err := config.Save(m.configPath, m.cfg); err != nil {
			m.fail(err)
			return nil
		}
		return m.openCollection(root)
	}
	var cmd tea.Cmd
	m.setupInput, cmd = m.setupInput.Update(msg)
	return cmd
}

// openCollection shows the notes folder at root and pulls it if it's a git repo.
func (m *Model) openCollection(root string) tea.Cmd {
	m.root = root
	m.screen = screenMain
	m.focus = focusTree
	m.diskStamp, m.outsideQueue, m.keptOutside = "", nil, map[string]string{}
	m.push = autoPush{}
	m.reloadTree("")
	return tea.Batch(m.restoreSession(root), m.gitPull(true))
}

func (m *Model) updateMain(msg tea.KeyPressMsg) tea.Cmd {
	ctx := keymap.Tree
	if m.focus == focusEditor {
		ctx = keymap.Editor
	}
	key := msg.String()
	action := m.keys.Match(ctx, key)

	switch action {
	case keymap.Quit:
		st := m.sessionState()
		return m.guardAllUnsaved(func(m *Model) tea.Cmd {
			return m.askPushBeforeQuit(st)
		})
	case keymap.Save:
		if m.openPath != "" {
			if err := m.save(); err != nil {
				m.fail(err)
				return nil
			}
			return m.countBacklinks()
		}
		return nil
	case keymap.ToggleFiletree:
		m.treeHidden = !m.treeHidden
		if m.treeHidden && m.focus == focusTree && m.openPath != "" {
			return m.setFocus(focusEditor)
		}
		return nil
	case keymap.OpenFolder:
		m.openSwitcher()
		return nil
	case keymap.FindNote:
		return m.openFinder(findNote)
	case keymap.SearchNotes:
		return m.openFinder(searchNotes)
	case keymap.Backlinks:
		if m.openPath == "" {
			m.info("Open a note first")
			return nil
		}
		return m.openFinder(backlinksOf)
	case keymap.CloseTab:
		return m.closeTab()
	case keymap.ToggleSplit:
		m.toggleSplit()
		return nil
	case keymap.GitPull:
		return m.gitPull(false)
	case keymap.GitPush:
		return m.gitPush()
	case keymap.PrevTab:
		return m.moveAlongRow(-1)
	case keymap.NextTab:
		return m.moveAlongRow(1)
	case keymap.MoveTabLeft:
		m.moveTab(-1)
		return nil
	case keymap.MoveTabRight:
		m.moveTab(1)
		return nil
	}
	for i, a := range keymap.TabActions {
		if action == a {
			return m.switchTab(i)
		}
	}
	switch action {
	case keymap.SwitchFocus:
		if m.focus == focusTree {
			return m.setFocus(focusEditor)
		}
		return m.setFocus(focusTree)
	}

	if m.focus == focusEditor {
		return m.updateEditor(msg, action)
	}
	if m.treeHidden {
		return nil
	}
	return m.updateTree(key, action)
}

func (m *Model) updateTree(key string, action keymap.Action) tea.Cmd {
	t := m.tree
	switch action {
	case keymap.TreeUp:
		t.up()
	case keymap.TreeDown:
		t.down()
	case keymap.TreeClose:
		t.collapse()
	case keymap.TreeOpen:
		n := t.selected()
		switch {
		case n == nil:
		case !n.IsDir:
			return m.openNote(n.Path)
		case key == "right":
			t.expand()
		default:
			t.toggle()
		}
	case keymap.OpenBeside:
		if n := t.selected(); n != nil && !n.IsDir {
			return m.openBeside(n.Path)
		}
	case keymap.NewNote:
		dir := t.targetDir()
		m.askName("New note in "+m.relName(dir)+":", "", func(m *Model, name string) tea.Cmd {
			path, err := collection.CreateNote(dir, name)
			if err != nil {
				m.fail(err)
				return nil
			}
			m.reloadTree(path)
			return m.openNote(path)
		})
	case keymap.NewFolder:
		dir := t.targetDir()
		m.askName("New folder in "+m.relName(dir)+":", "", func(m *Model, name string) tea.Cmd {
			path, err := collection.CreateFolder(dir, name)
			if err != nil {
				m.fail(err)
				return nil
			}
			m.tree.expanded[path] = true
			m.reloadTree(path)
			return nil
		})
	case keymap.Rename:
		n := t.selected()
		if n == nil {
			return nil
		}
		old := n.Path
		m.askName("Rename "+m.relName(old)+" to:", collection.DisplayName(n.Name), func(m *Model, name string) tea.Cmd {
			path, err := collection.Rename(old, name)
			if err != nil {
				m.fail(err)
				return nil
			}
			m.renamedTabs(old, path)
			m.renamedRecent(old, path)
			m.tree.renamed(old, path)
			m.reloadTree(path)
			return nil
		})
	case keymap.CopyItem:
		m.copyItem()
	case keymap.PasteItem:
		m.pasteItem()
	case keymap.Duplicate:
		if n := t.selected(); n != nil {
			m.askCopy("Duplicate", n.Path, filepath.Dir(n.Path))
		}
	case keymap.MoveItem:
		if n := t.selected(); n != nil {
			return m.openMover(n.Path)
		}
	case keymap.DeleteItem:
		n := t.selected()
		if n == nil {
			return nil
		}
		path := n.Path
		text := fmt.Sprintf("Move %s to the trash?", m.relName(path))
		if m.unsavedInside(path) {
			text += " Unsaved changes will be lost."
		}
		m.prompt = &prompt{text: text, hint: "[y] yes  [n] no", onYes: func(m *Model) tea.Cmd {
			if err := collection.Trash(path); err != nil {
				m.fail(err)
				return nil
			}
			m.closeTabsInside(path)
			m.reloadTree("")
			m.info("Moved to the trash")
			return nil
		}}
	}
	return nil
}

// moveAlongRow moves one step along the row made of the file tree and
// the tabs: left of tab 1 is the tree, right of the tree is tab 1.
func (m *Model) moveAlongRow(dir int) tea.Cmd {
	if len(m.tabs) == 0 {
		return nil
	}
	if m.focus == focusTree {
		if dir > 0 {
			return m.switchTab(0)
		}
		return nil
	}
	if m.active == 0 && dir < 0 {
		return m.setFocus(focusTree)
	}
	if i := m.active + dir; i >= 0 && i < len(m.tabs) {
		return m.switchTab(i)
	}
	return nil
}

// openNote loads the note at path into the editor and focuses it.
func (m *Model) openNote(path string) tea.Cmd {
	return m.openNoteAt(path, nil)
}

// openNoteAt opens a note like openNote and, if at is given, puts the
// cursor there, for example at the start of a search match.
func (m *Model) openNoteAt(path string, at *editor.Pos) tea.Cmd {
	var place func(*Model)
	if at != nil {
		place = selectAt(at.Line, at.Col)
	}
	return m.openNoteIn(path, place)
}

// loadNote shows the note at path in the active tab without asking about
// unsaved changes; callers do that first. place, if given, then moves the
// cursor. The file tree unfolds to the note.
func (m *Model) loadNote(path string, place func(*Model)) tea.Cmd {
	if len(m.tabs) == 0 {
		m.addTab()
	}
	if path != m.openPath {
		content, err := collection.ReadNote(path)
		if err != nil {
			m.fail(err)
			return nil
		}
		m.editor.SetText(content)
		m.openPath = path
		m.saved = content
		m.complete, m.completeOff = nil, nil
		m.updateLinkCheck()
	}
	m.addRecent(path)
	m.tree.selectPath(path)
	if place != nil {
		place(m)
	}
	return tea.Batch(m.setFocus(focusEditor), m.countBacklinks())
}

func (m *Model) save() error {
	content := m.editor.Text()
	m.diskSeq++
	if err := collection.SaveNote(m.openPath, content); err != nil {
		return err
	}
	m.saved = content
	m.noteSaved()
	return nil
}

func (m *Model) dirty() bool {
	return m.openPath != "" && m.editor.Text() != m.saved
}

func (m *Model) setFocus(f focus) tea.Cmd {
	if f == focusEditor && m.openPath == "" {
		m.info("Open a note first")
		return nil
	}
	if f == focusTree && m.focus == focusEditor && !m.leaveNote() {
		return nil
	}
	m.focus = f
	if f == focusTree {
		m.treeHidden = false
		m.editor.Blur()
		return nil
	}
	m.editor.Focus()
	return nil
}

// reloadTree rereads the notes folder and selects path if given.
func (m *Model) reloadTree(path string) {
	m.diskSeq++
	root, err := collection.ReadTree(m.root)
	if err != nil {
		m.fail(err)
		return
	}
	m.tree.setRoot(root)
	m.rebuildIndex()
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

// layout sizes the editor to the space it has. The editor has one column
// of padding on the left.
func (m *Model) layout() {
	_, h := m.editorSize()
	for _, p := range m.panes() {
		p.editor.SetSize(max(1, p.width-1), max(1, h-m.tabBarHeight()))
	}
}

// editorLeft is the screen column where editor text starts.
func (m *Model) editorLeft() int {
	x := 1 // padding
	if tw := m.treeSize(); tw > 0 {
		x += tw + 1
	}
	return x
}

func (m *Model) treeSize() int {
	if m.treeHidden {
		return 0
	}
	return min(m.cfg.TreeCols(), m.width/2)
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
	if m.message != "" {
		h--
	}
	return max(1, h)
}

func (m Model) View() tea.View {
	var content string
	var cursor *tea.Cursor
	if m.width > 0 {
		switch m.screen {
		case screenSetup:
			content = m.setupView()
		case screenSplash:
			content = m.splashView()
		default:
			content, cursor = m.mainView()
		}
	}
	v := tea.NewView(content)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.ReportFocus = true // checks for outside changes on focus (watch.go)
	v.Cursor = cursor
	v.BackgroundColor, v.ForegroundColor = styles.background, styles.text
	return v
}

func (m Model) setupView() string {
	width := min(70, m.width-4)
	m.setupInput.SetWidth(width - 2)
	var parts []string
	if l := logoView(m.width-2, m.height-14); l != "" {
		parts = append(parts, l, "", "")
	}
	parts = append(parts,
		styles.title.Render("Welcome to notat"),
		"",
		lipgloss.NewStyle().Width(width).Render(m.setupText),
		"",
		inputView(m.setupInput),
		"",
	)
	if m.message != "" {
		parts = append(parts, styles.errorMsg.Width(width).Render(m.message), "")
	}
	parts = append(parts, styles.faint.Render("Enter to continue · Ctrl+Q to quit"))
	box := lipgloss.JoinVertical(lipgloss.Left, parts...)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// mainView draws the file tree, editor and bars, and returns where the
// terminal cursor goes (nil to hide it).
func (m Model) mainView() (string, *tea.Cursor) {
	h := m.bodyHeight()
	ew, _ := m.editorSize()

	var editor string
	var cursor *tea.Cursor
	var popup string // suggested notes while a [[link is typed
	var popX, popY int
	if m.openPath == "" {
		hint := styles.faint.Render("No note open. Pick one in the file tree, or press f to create one.")
		if l := logoView(ew-2, h-4); l != "" {
			hint = lipgloss.JoinVertical(lipgloss.Center, l, "", "", hint)
		}
		editor = lipgloss.Place(ew, h, lipgloss.Center, lipgloss.Center, hint)
	} else {
		var x, y int
		var show bool
		var cols []string
		for i, p := range m.panes() {
			text, cx, cy, ok := p.editor.View()
			if p.editor == m.editor {
				x, y, show = p.x+1+cx, cy+m.tabBarHeight(), ok
			}
			if i > 0 {
				cols = append(cols, styles.separator.Render(strings.TrimSuffix(strings.Repeat("│\n", h-m.tabBarHeight()), "\n")))
			}
			cols = append(cols, lipgloss.NewStyle().Width(p.width).Render(padLeft(text)))
		}
		editor = lipgloss.JoinHorizontal(lipgloss.Top, cols...)
		if m.tabBarHeight() > 0 {
			editor = m.tabBar() + "\n" + editor
		}
		if show && !m.dialogOpen() && m.focus == focusEditor {
			cursor = tea.NewCursor(x, y)
			cursor.Shape = tea.CursorBar
		}
		if cursor != nil && (m.complete != nil || m.spelling.box != nil) {
			if m.complete != nil {
				popup = m.completeView()
			} else {
				popup = m.spellBoxView()
			}
			popX, popY = cursor.X, y+1
			if pw := lipgloss.Width(popup); popX+pw > m.width {
				popX = max(0, m.width-pw)
			}
			if ph := lipgloss.Height(popup); popY+ph > h && y-ph >= 0 {
				popY = y - ph // no room below the cursor
			}
		}
	}

	body := editor
	if tw := m.treeSize(); tw > 0 {
		tree := m.tree.view(tw, h, m.focus == focusTree, m.openPath, m.keyHints())
		sep := styles.separator.Render(strings.TrimSuffix(strings.Repeat("│\n", h), "\n"))
		body = lipgloss.JoinHorizontal(lipgloss.Top, fixHeight(tree, h), sep, editor)
	}

	lines := []string{fixHeight(body, h)}
	if m.message != "" {
		style := styles.message
		if m.isError {
			style = styles.errorMsg
		}
		lines = append(lines, style.Render(truncate(" "+m.message, m.width)))
	}
	lines = append(lines, m.statusBar())
	screen := strings.Join(lines, "\n")
	if popup != "" {
		screen = lipgloss.NewCompositor(
			lipgloss.NewLayer(screen),
			lipgloss.NewLayer(popup).X(popX).Y(popY).Z(1),
		).Render()
	}
	if m.switcher != nil {
		screen = overlay(screen, m.switcher.view(m.width, m.height, m.root), m.width, m.height)
	}
	if m.mover != nil {
		screen = overlay(screen, m.moverView(), m.width, m.height)
	}
	if m.finder != nil {
		screen = overlay(screen, m.finderView(), m.width, m.height)
	}
	if m.cheat != nil {
		screen = overlay(screen, m.cheatsheetView(), m.width, m.height)
	}
	if m.help != nil {
		screen = overlay(screen, m.helpView(), m.width, m.height)
	}
	if m.picker != nil {
		inUse := m.cfg.Theme
		if inUse == "" {
			inUse = theme.Default
		}
		screen = overlay(screen, m.picker.view(m.width, m.height, inUse), m.width, m.height)
	}
	if m.tabPick != nil {
		screen = overlay(screen, m.tabPickerView(), m.width, m.height)
	}
	if m.prompt != nil {
		screen = overlay(screen, m.prompt.view(m.width), m.width, m.height)
	}
	return screen, cursor
}

// overlay draws modal centred on top of screen.
func overlay(screen, modal string, width, height int) string {
	x := max(0, (width-lipgloss.Width(modal))/2)
	y := max(0, (height-lipgloss.Height(modal))/2)
	return lipgloss.NewCompositor(
		lipgloss.NewLayer(screen),
		lipgloss.NewLayer(modal).X(x).Y(y).Z(1),
	).Render()
}

// padLeft adds one space before every line.
func padLeft(s string) string {
	return " " + strings.ReplaceAll(s, "\n", "\n ")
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
		if n := m.editor.Cursors(); n > 1 {
			state += styles.statusBar.Render(fmt.Sprintf("  %d cursors · Esc for one", n))
		}
	}
	right := ""
	if m.openPath != "" {
		text := m.editor.Text()
		right = m.backlinkStatus() + fmt.Sprintf("%d words · %d characters   ", collection.WordCount(text), collection.CharCount(text))
	}
	space := m.width - lipgloss.Width(left) - lipgloss.Width(state) - lipgloss.Width(right)
	if space < 1 {
		left = truncate(left, max(0, lipgloss.Width(left)+space-1))
		space = 1
	}
	return styles.statusBar.Render(left) + state + styles.statusBar.Render(strings.Repeat(" ", space)+right)
}

// keyHints are the help keys shown at the bottom of the file tree.
func (m Model) keyHints() []string {
	var hints []string
	for _, h := range []struct {
		action keymap.Action
		text   string
	}{{keymap.Help, "Keybinds"}, {keymap.Cheatsheet, "Markdown cheatsheet"}, {keymap.ThemePicker, "Themes"}} {
		if keys := m.keys.Keys(h.action); len(keys) > 0 {
			hints = append(hints, keymap.Display(keys[:1])+"  "+h.text)
		}
	}
	return hints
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
