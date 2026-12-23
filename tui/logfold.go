package tui

import (
	tea "charm.land/bubbletea/v2"
)

// The log folded to one line (N-373).
//
// At 80×24 the open log took 7 of the 24 rows, and left the grid 6 of data.
// Folded it is its newest message alone, under the results:
//
//	├ Results ─────────────────────────────┤
//	│ …                                    │
//	╰──────────────────────────────────────╯
//	 ▸ Log  15:24:10 connected to lite          ◄ a click, or ⌥M, opens it
//
// WHO DECIDES. As with the sidebar (sideFolded), what the user chose is kept
// apart for a tall window, which starts with the log open, and a short one,
// which starts with it folded. An error opens a folded log by itself
// (logPane.peek), since the one line may not hold it, for as long as the
// error is news: until a run succeeds. That changes neither choice.

// tallHeight is the terminal height from which the log starts open.
const tallHeight = 30

// logFolded reports whether the log on screen is folded.
func (m *Model) logFolded() bool {
	if m.logp != nil && m.logp.peek {
		return false
	}
	if m.h < tallHeight {
		return !m.logShown
	}
	return m.logHidden
}

// foldLog folds the log or opens it, for windows of this one's height.
func (m *Model) foldLog(fold bool) {
	m.syncLog()
	m.logp.peek = false // the user has decided
	if m.h < tallHeight {
		m.logShown = !fold
	} else {
		m.logHidden = fold
	}
	m.leaveFolded()
}

// toggleLog is ⌥M, and a click on the folded line or the open log's ▾.
func (m *Model) toggleLog() tea.Cmd {
	if m.chatInFront() { // the log is behind the assistant: show it, open
		m.showWork()
		m.foldLog(false)
		return nil
	}
	if m.resZoom { // out of sight, folded or open: asked for, it comes back open
		m.resZoom = false
		m.foldLog(false)
		return nil
	}
	m.foldLog(!m.logFolded())
	return nil
}

// logSettled folds a log that an error opened: a run has succeeded since. Not
// under someone who is reading it.
func (m *Model) logSettled(conn string) {
	if lp := m.logPaneOf(conn); lp != m.logp || m.focus != focusLog {
		lp.peek = false
	}
}

// logRows is how many rows of a work column h high the open log takes, 0
// when it is folded or there is no room for it over the editor's and the
// results' least.
func (m *Model) logRows(h int) int {
	if m.logFolded() {
		return 0
	}
	rows := max(m.logH, minLog)
	if m.logp != nil && m.logp.peek && m.h < tallHeight {
		rows = min(rows, max(minLog, h/4)) // opened unasked: the grid keeps most of a short window
	}
	if rows = min(rows, h-2*minPaneH); rows < minLog {
		return 0
	}
	return rows
}

// logFoldLabel stands before the open log's title, and folds it.
const logFoldLabel = "▾ "

// drawLogLine draws the folded log.
func (m *Model) drawLogLine(s Surface) {
	bg := m.st.base
	s.Fill(bg)
	x := s.Put(0, 0, " ▸ Log  ", onBg(m.st.title, bg))
	if n := len(m.logp.lines); n > 0 {
		ln := m.logp.lines[n-1]
		x = s.Put(x, 0, ln.at.Format("15:04:05")+" ", onBg(m.st.muted, bg))
		s.Put(x, 0, truncate(ln.text, max(s.W()-x-1, 0)), onBg(logStyle(m.st, ln.kind), bg))
	}
}
