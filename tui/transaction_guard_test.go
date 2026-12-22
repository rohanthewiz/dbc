package tui

import (
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/config"
)

// openTx leaves the tab's session in a transaction that has deleted rows.
func openTx(t *testing.T, m *Model) {
	t.Helper()
	m.focus = focusEditor
	m.editor.SetText("BEGIN")
	key(t, m, "ctrl+r")
	m.editor.SetText("DELETE FROM cats WHERE id > 0") // with no WHERE it would ask first
	key(t, m, "ctrl+r")
	if _, stateful := m.ws.Session(); !stateful {
		t.Fatal("the session holds no state after BEGIN")
	}
}

// TestQuitAsksAboutAnOpenTransaction is N-257: Ctrl+C on an idle editor —
// psql's way to clear a line — quit at once and rolled back every tab's
// transaction. Now it asks; Enter keeps working; ^Q (or ^C) again quits.
func TestQuitAsksAboutAnOpenTransaction(t *testing.T) {
	m := newTestModel(t)
	openTx(t, m)

	key(t, m, "ctrl+c")
	if m.quit || m.menu == nil || !strings.Contains(m.menu.items[0].label, "has an open transaction — quitting rolls it back") {
		t.Fatalf("idle ^C over a transaction: quit=%v menu=%+v", m.quit, m.menu)
	}
	key(t, m, "enter") // the cursor opens on Keep working
	if m.quit || m.menu != nil {
		t.Fatalf("Keep working: quit=%v menu=%v", m.quit, m.menu)
	}

	// ^Q asks too, and a second ^Q means it (Update, not drive: the
	// tea.Quit it answers with would loop the harness)
	m.Update(keyMsg("ctrl+q"))
	if m.quit || m.menu == nil {
		t.Fatalf("^Q over a transaction: quit=%v menu=%v", m.quit, m.menu)
	}
	if _, cmd := m.Update(keyMsg("ctrl+q")); cmd == nil || !m.quit {
		t.Error("^Q again did not quit")
	}
}

// TestQuitWithoutATransactionAsksNothing: a session that holds nothing
// quits at once, as before.
func TestQuitWithoutATransactionAsksNothing(t *testing.T) {
	m := newTestModel(t)
	m.editor.SetText("SELECT 1")
	key(t, m, "ctrl+r")
	if _, cmd := m.Update(keyMsg("ctrl+q")); cmd == nil || !m.quit || m.menu != nil {
		t.Errorf("^Q with no transaction: quit=%v menu=%v", m.quit, m.menu)
	}
}

// TestSwitchAsksAboutAnOpenTransaction is N-257's other half: a click on
// another connection switched at once, the old session's transaction
// rolled back with only a note after. Now it asks, staying by default.
func TestSwitchAsksAboutAnOpenTransaction(t *testing.T) {
	m, _ := consoleModel(t)
	openTx(t, m)

	drive(t, m, nil, m.setActive("a"))
	if m.menu == nil || !strings.Contains(m.menu.items[0].label, "switching rolls it back") {
		t.Fatalf("no confirm before the switch: %+v", m.menu)
	}
	key(t, m, "enter") // Stay on the demo
	if m.ws.Active() != config.DemoSQLite {
		t.Fatalf("Stay switched to %q", m.ws.Active())
	}
	if _, stateful := m.ws.Session(); !stateful {
		t.Fatal("Stay lost the transaction")
	}

	drive(t, m, nil, m.setActive("a"))
	key(t, m, "down")
	key(t, m, "enter")
	if m.ws.Active() != "a" {
		t.Fatalf("Switch left the tab on %q", m.ws.Active())
	}
	// the switch released the session, which rolled the DELETE back
	if res, err := m.mgr.Run(config.DemoSQLite, "SELECT count(*) FROM cats"); err != nil || res.Rows[0][0] == "0" {
		t.Errorf("the DELETE survived the switch: %v %v", res, err)
	}
	// on a session that holds nothing, a switch asks nothing
	drive(t, m, nil, m.setActive(config.DemoSQLite))
	if m.menu != nil || m.ws.Active() != config.DemoSQLite {
		t.Errorf("a switch from a clean session asked: menu=%v active=%q", m.menu, m.ws.Active())
	}
}

// A write that committed by itself leaves nothing to ask about; a
// transaction shows in the status bar, whose menu ends it (N-357).
func TestTransactionInTheStatusBar(t *testing.T) {
	m := newTestModel(t)
	m.focus = focusEditor
	m.editor.SetText("INSERT INTO cats (name, breed, age) VALUES ('Auto', 'x', 1)")
	key(t, m, "ctrl+r")
	if !strings.Contains(logText(m), "1 affected") {
		t.Fatalf("the INSERT did not run:\n%s", logText(m))
	}
	shown := func() bool { return strings.Contains(frame(m).String(), "transaction open") }
	if shown() {
		t.Error("an autocommitted INSERT shows a transaction")
	}
	key(t, m, "alt+e")
	if m.menu != nil || !strings.Contains(logText(m), "no transaction is open") {
		t.Error("⌥E with none open")
	}

	openTx(t, m)
	x, y := findText(t, frame(m), "transaction open") // fails when it is not there
	click(t, m, x+1, y)
	if m.menu == nil || m.menu.items[m.menu.cur].label != "Leave it open" {
		t.Fatalf("the transaction's menu: %+v", m.menu)
	}
	key(t, m, "enter")
	if _, h := m.ws.Held(); h.Tx == 0 {
		t.Fatal("Leave it open ended it")
	}
	key(t, m, "alt+e")
	key(t, m, "r")
	if shown() || m.menu != nil {
		t.Errorf("still shown after the rollback:\n%s", frame(m))
	}
	res, err := m.mgr.Run(config.DemoSQLite, "SELECT count(*) FROM cats")
	if err != nil || res.Rows[0][0] == "0" {
		t.Errorf("the rollback kept the DELETE: %v %v", res, err)
	}
	if _, cmd := m.Update(keyMsg("ctrl+q")); cmd == nil || !m.quit || m.menu != nil {
		t.Errorf("^Q after the rollback: quit=%v menu=%v", m.quit, m.menu)
	}
}
