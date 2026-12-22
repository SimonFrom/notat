package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/SimonFrom/notat/internal/session"
)

// autoPushDelay is how long saves must settle before an auto push.
var autoPushDelay = 30 * time.Second

// autoPush is the state of pushing after saves (auto_push in config.toml).
type autoPush struct {
	saves     int            // saves counted, so a wait can tell if a newer save came
	waiting   int            // the save count the running wait is for
	unpushed  bool           // saved since the last push started
	running   bool           // a push is running
	notRepo   bool           // the notes folder isn't a git repo
	quitAfter *session.State // quit once the push is done, saving this session
}

// autoPushDue fires autoPushDelay after save number saves.
type autoPushDue struct {
	saves int
	root  string
}

// noteSaved counts a save for auto push.
func (m *Model) noteSaved() {
	if m.cfg.AutoPush && !m.push.notRepo {
		m.push.saves++
		m.push.unpushed = true
	}
}

// schedulePush starts the wait after the newest save, if one is needed.
func (m *Model) schedulePush() tea.Cmd {
	p := &m.push
	if !p.unpushed || p.waiting == p.saves {
		return nil
	}
	p.waiting = p.saves
	return waitForPush(autoPushDue{p.saves, m.root})
}

func waitForPush(due autoPushDue) tea.Cmd {
	return tea.Tick(autoPushDelay, func(time.Time) tea.Msg { return due })
}

// autoPushDue pushes if no save came during the wait. While git or a
// question is busy, it waits again.
func (m *Model) autoPushDue(due autoPushDue) tea.Cmd {
	if due.root != m.root || due.saves != m.push.saves || !m.push.unpushed {
		return nil
	}
	if m.gitBusy || m.prompt != nil {
		return waitForPush(due)
	}
	return m.startPush(true)
}

// pushFinished handles the end of a push for auto push and quitting. done
// is true if it has handled msg completely.
func (m *Model) pushFinished(msg gitDone) (cmd tea.Cmd, done bool) {
	m.push.running = false
	if msg.err != nil && m.cfg.AutoPush {
		m.push.unpushed = true // not pushed: asked about again when quitting
	}
	st := m.push.quitAfter
	if st == nil {
		return nil, false
	}
	m.push.quitAfter = nil
	if msg.err != nil {
		return nil, false // stay open and show the error
	}
	m.saveSession(*st) // quitting anyway; nowhere to show an error
	return tea.Quit, true
}

// askPushBeforeQuit quits, first asking whether to push saved changes
// that aren't pushed yet.
func (m *Model) askPushBeforeQuit(st session.State) tea.Cmd {
	if !m.cfg.AutoPush || m.push.notRepo || (!m.push.unpushed && !m.push.running) {
		m.saveSession(st) // quitting anyway; nowhere to show an error
		return tea.Quit
	}
	m.prompt = &prompt{
		text: "Saved changes aren't pushed yet. Push before quitting?",
		hint: "[y] push and quit  [n] quit  [esc] cancel",
		onYes: func(m *Model) tea.Cmd {
			m.push.quitAfter = &st
			switch {
			case m.push.running:
				m.info("Pushing…")
				return nil
			case m.gitBusy: // a pull; gitFinished pushes after it
				m.info("Waiting for git…")
				return nil
			}
			return m.startPush(false)
		},
		onNo: func(m *Model) tea.Cmd {
			m.saveSession(st)
			return tea.Quit
		},
	}
	return nil
}
