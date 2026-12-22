package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/db"
)

// The open transaction (N-357): "transaction open" in the status bar while
// the tab's session has one, and its menu, on a click or ⌥E, with Commit
// and Rollback. It is what the engine reports after each statement
// (db/txstate.go), so an autocommitted write raises nothing and a COMMIT
// typed in the editor takes it down.

// txWord is the status bar's word on the tab's transaction, "" for none.
func (m *Model) txWord() string {
	_, h := m.ws.Held()
	return h.Word()
}

// txMenu offers to end the transaction, opened at (x, y). The cursor starts
// on leaving it open, as every confirm's starts on what changes nothing; c
// and r answer at once.
func (m *Model) txMenu(x, y int) tea.Cmd {
	conn, h := m.ws.Held()
	if h.Tx == db.TxNone {
		m.log(logInfo, "no transaction is open")
		return nil
	}
	end := func(commit bool) func(*Model) tea.Cmd {
		return func(m *Model) tea.Cmd { return m.startRun(m.ws.EndTx(commit)) }
	}
	commit := menuItem{label: "Commit", key: "c", act: end(true)}
	if h.Tx == db.TxFailed {
		commit.why = "the transaction has failed — a rollback is all that is left"
	}
	m.openMenu(x, y, []menuItem{
		heading("the session on " + conn + " " + h.What()),
		{label: pick(h.Tx == db.TxFailed, "Leave it", "Leave it open"), key: "Esc", act: func(*Model) tea.Cmd { return nil }},
		commit,
		{label: "Rollback", key: "r", act: end(false)},
	})
	m.menu.keys = map[string]func(*Model) tea.Cmd{"r": end(false)}
	if commit.why == "" {
		m.menu.keys["c"] = end(true)
	}
	return nil
}

// andRollBack ends the label of a menu row that closes a session: what the
// row does to a transaction, when there is one to do it to.
func andRollBack(h db.Held) string {
	if h.Tx == db.TxOpen || h.Tx == db.TxMaybe {
		return " and roll back"
	}
	return ""
}
