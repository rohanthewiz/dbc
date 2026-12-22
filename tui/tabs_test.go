package tui

import (
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/userdata"
)

// ⌥T opens a second tab on the same connection, with a workspace of its own:
// a BEGIN in one leaves the other's session untouched. The strip shows on
// the editor's border only once there are two tabs, and ⌥1 / ⌥2 switch.
func TestTabsHaveTheirOwnSessions(t *testing.T) {
	m := newTestModel(t)
	if strings.Contains(frame(m).Line(m.lay.editor.Y), "Query 1") {
		t.Fatal("a strip with one tab: the border should keep its plain title")
	}
	first := m.ws
	m.editor.SetText("BEGIN")
	key(t, m, "ctrl+r")
	if _, stateful := m.ws.Session(); !stateful {
		t.Fatal("BEGIN did not make the session stateful")
	}

	key(t, m, "alt+t")
	if len(m.tabs) != 2 || m.curTab != 1 || m.ws == first {
		t.Fatalf("tabs %d, cur %d, same workspace %v", len(m.tabs), m.curTab, m.ws == first)
	}
	if m.ws.Active() != first.Active() {
		t.Errorf("new tab on %q, want the first tab's %q", m.ws.Active(), first.Active())
	}
	if _, stateful := m.ws.Session(); stateful {
		t.Error("the new tab inherited the first tab's transaction")
	}
	line := frame(m).Line(m.lay.editor.Y)
	if !strings.Contains(line, "Query 1") || !strings.Contains(line, "Query 2") || !strings.Contains(line, "◆") {
		t.Errorf("strip = %q, want both tabs and the first one's ◆", line)
	}

	m.editor.SetText("SELECT 2 AS two")
	key(t, m, "ctrl+r")
	key(t, m, "alt+1")
	if m.ws != first || m.editor.Text() != "BEGIN" {
		t.Fatalf("⌥1: workspace switched %v, editor %q", m.ws == first, m.editor.Text())
	}
	key(t, m, "alt+2")
	if m.editor.Text() != "SELECT 2 AS two" || m.grid.colName(0) != "two" {
		t.Fatalf("⌥2: editor %q, grid column %q", m.editor.Text(), m.grid.colName(0))
	}
}

// A run left going in a tab that is then switched away from lands in that
// tab, not the one on screen: its tab is marked done, and its result is
// drawn when the tab comes back.
func TestTabBackgroundRunLandsInItsTab(t *testing.T) {
	m := newTestModel(t)
	m.editor.SetText("SELECT 41 + 1 AS answer")
	run := m.runQuery() // started, not yet landed

	key(t, m, "alt+t")
	m.editor.SetText("SELECT 'other' AS here")
	key(t, m, "ctrl+r")
	drive(t, m, nil, run) // tab 1's run lands while tab 2 is on screen

	if m.grid.colName(0) != "here" {
		t.Fatalf("tab 2's grid shows %q — tab 1's result was drawn into it", m.grid.colName(0))
	}
	if !m.tabs[0].done || len(m.tabs[0].pending) == 0 {
		t.Fatalf("tab 1: done %v, pending %d", m.tabs[0].done, len(m.tabs[0].pending))
	}
	if line := frame(m).Line(m.lay.editor.Y); !strings.Contains(line, "Query 1 •") {
		t.Errorf("strip = %q, want tab 1 marked •", line)
	}

	key(t, m, "alt+1")
	if m.grid.colName(0) != "answer" {
		t.Fatalf("back on tab 1, grid column %q, want answer", m.grid.colName(0))
	}
	if v, _, _ := m.grid.value(0, 0); v != "42" {
		t.Errorf("answer = %q", v)
	}
	if m.tabs[0].done || len(m.tabs[0].pending) != 0 {
		t.Error("looking at the tab should clear its mark and its queue")
	}
}

// A DDL run that lands while its tab is in the background starts its
// relist at once rather than on the user's return — until it lands, the
// tab's workspace is mid-connect, refusing a Refresh — and the tab comes
// back to the new table listed.
func TestTabBackgroundDDLRelistsAtOnce(t *testing.T) {
	m := newTestModel(t)
	m.editor.SetText("CREATE TABLE aaa_background (id INTEGER)")
	run := m.runQuery()

	key(t, m, "alt+t")
	drive(t, m, nil, run)
	if _, connecting := m.tabs[0].ws.Connecting(); connecting {
		t.Fatal("tab 1's relist waits for the user's return: its workspace is still mid-connect")
	}

	key(t, m, "alt+1")
	if names := tableNames(m); len(names) == 0 || names[0].data.(string) != "aaa_background" {
		t.Fatalf("back on tab 1: first table %+v, want aaa_background", m.tables.items)
	}
}

// ⌥W closes the tab on screen, asking first when its session may hold a
// transaction; the last tab stays.
func TestTabClose(t *testing.T) {
	m := newTestModel(t)
	key(t, m, "alt+w")
	if len(m.tabs) != 1 || !strings.Contains(logText(m), "the last tab stays") {
		t.Fatalf("closed the last tab: %d left", len(m.tabs))
	}

	key(t, m, "alt+t")
	m.editor.SetText("BEGIN")
	key(t, m, "ctrl+r")
	key(t, m, "alt+w")
	if m.menu == nil || len(m.tabs) != 2 {
		t.Fatalf("a stateful tab closed without asking (menu %v, tabs %d)", m.menu != nil, len(m.tabs))
	}
	key(t, m, "esc")
	if len(m.tabs) != 2 {
		t.Fatal("Esc closed the tab")
	}
	key(t, m, "alt+w")
	for i, it := range m.menu.items {
		if strings.HasPrefix(it.label, "Close the tab") {
			drive(t, m, nil, m.menuPick(i))
		}
	}
	if len(m.tabs) != 1 || m.curTab != 0 {
		t.Fatalf("after the confirmed close: %d tabs, cur %d", len(m.tabs), m.curTab)
	}
}

// The strip is mouse-driven too: a click switches, "+" opens a tab, a
// double-click renames, and the right-click menu has close and rename.
func TestTabStripMouse(t *testing.T) {
	m := newTestModel(t)
	key(t, m, "alt+t")
	frame(m)
	x, y := findText(t, frame(m), "Query 1")
	click(t, m, x+1, y)
	if m.curTab != 0 {
		t.Fatalf("click on Query 1: cur %d", m.curTab)
	}
	px, py := findText(t, frame(m), " + ")
	click(t, m, px+1, py)
	if len(m.tabs) != 3 {
		t.Fatalf("+ made %d tabs", len(m.tabs))
	}

	x, y = findText(t, frame(m), "Query 2")
	drive(t, m, tea.MouseClickMsg{X: x + 1, Y: y, Button: tea.MouseLeft})
	drive(t, m, tea.MouseClickMsg{X: x + 1, Y: y, Button: tea.MouseLeft})
	p, ok := m.modal.(*promptModal)
	if !ok || m.curTab != 1 {
		t.Fatalf("double-click: modal %T, cur %d", m.modal, m.curTab)
	}
	p.field.SetText("wip")
	key(t, m, "enter")
	if m.active().title != "wip" {
		t.Fatalf("renamed to %q", m.active().title)
	}

	x, y = findText(t, frame(m), "wip")
	rightClick(t, m, x+1, y)
	if m.menu == nil {
		t.Fatal("no tab menu")
	}
	labels := ""
	for _, it := range m.menu.items {
		labels += it.label + "|"
	}
	for _, want := range []string{"Rename…", "Close tab", "New query tab"} {
		if !strings.Contains(labels, want) {
			t.Errorf("menu lacks %q: %s", want, labels)
		}
	}
}

// Two tabs on one database get two consoles, never one file written by
// both: the new tab takes a console no other tab shows, ⌥C skips the
// consoles other tabs show, and the console menu sends you to the tab that
// has one rather than opening it twice.
func TestTabsKeepConsolesApart(t *testing.T) {
	m, _ := consoleModel(t)
	first := m.consoleName
	m.editor.SetText("SELECT 'one'")

	key(t, m, "alt+t")
	if m.consoleName == first || m.consoleDB != m.tabs[0].consoleDB {
		t.Fatalf("new tab on console %q of %v; tab 1 has %q", m.consoleName, m.consoleDB, first)
	}
	if text, _ := userdata.LoadConsole(m.tabs[0].console); text != "SELECT 'one'" {
		t.Errorf("tab 1's console was not saved when the tab opened: %q", text)
	}
	m.editor.SetText("SELECT 'two'")
	key(t, m, "alt+c")
	if m.consoleName == first {
		t.Fatal("⌥C moved onto the console tab 1 shows")
	}

	var goTo func(*Model) tea.Cmd
	for _, it := range m.consoleMenuItems() {
		if strings.Contains(it.label, first) && strings.Contains(it.label, "· in Query 1") {
			goTo = it.act
		}
	}
	if goTo == nil {
		t.Fatal("the console menu does not name the tab showing " + first)
	}
	drive(t, m, nil, goTo(m))
	if m.curTab != 0 || m.editor.Text() != "SELECT 'one'" {
		t.Fatalf("the menu row went to tab %d, editor %q", m.curTab, m.editor.Text())
	}
}

// Tabs survive a restart: titles, connections and consoles are saved with
// the layout, the active tab comes back on screen, and a tab that was not
// on screen connects only when it is first looked at.
func TestTabsRestore(t *testing.T) {
	m, dir := consoleModel(t)
	drive(t, m, nil, m.setActive("a"))
	m.editor.SetText("SELECT 'on a'")
	key(t, m, "alt+t")
	m.active().title = "wip"
	drive(t, m, nil, m.setActive("b"))
	m.editor.SetText("SELECT 'on b'")
	saved, active := m.savedTabs(), m.curTab
	m.forEachTab(func() {
		if err := m.saveConsole(); err != nil {
			t.Fatal(err)
		}
	})

	m2, _ := consoleModel(t)
	m2.cfg.Connections = m.cfg.Connections
	m2.consoleDir = dir
	m2.restoreTabs(saved, active)
	if len(m2.tabs) != 2 || m2.curTab != 1 || m2.active().title != "wip" {
		t.Fatalf("restored %d tabs, cur %d, title %q", len(m2.tabs), m2.curTab, m2.active().title)
	}
	if m2.editor.Text() != "SELECT 'on b'" || m2.active().lazy != "b" {
		t.Fatalf("active tab: editor %q, connects to %q", m2.editor.Text(), m2.active().lazy)
	}
	drive(t, m2, nil, m2.Init())
	if m2.ws.Active() != "b" {
		t.Fatalf("Init connected the active tab to %q, want b", m2.ws.Active())
	}
	if m2.tabs[0].ws.Active() == "a" {
		t.Fatal("the background tab connected before it was looked at")
	}
	key(t, m2, "alt+1")
	if m2.ws.Active() != "a" || m2.editor.Text() != "SELECT 'on a'" {
		t.Fatalf("tab 1 on %q with %q", m2.ws.Active(), m2.editor.Text())
	}
}

// The connections list marks the tab's connection ● and those other tabs
// are on ○, and a connection another tab is on cannot be removed or have
// what it dials changed — dbc web's "a query tab is on it".
func TestTabsInConnectionsList(t *testing.T) {
	m, _ := consoleModel(t)
	key(t, m, "alt+t")
	drive(t, m, nil, m.setActive("a"))
	marks := map[string]string{}
	for _, it := range m.conns.items {
		marks[it.label] = it.mark
	}
	if marks["a"] != "●" || marks[m.tabs[0].ws.Active()] != "○" {
		t.Fatalf("marks = %v", marks)
	}
	err := m.connInUse(false)(m.tabs[0].ws.Active())
	if err == nil || !strings.Contains(err.Error(), "tab Query 1 is on") {
		t.Fatalf("in-use for tab 1's connection: %v", err)
	}
	if err := m.connInUse(false)("b"); err != nil {
		t.Fatalf("b is on no tab, but: %v", err)
	}
}

// Ctrl+C on an idle tab does not quit over a query still running in
// another tab: it says where, and Ctrl+Q is the way out anyway.
func TestInterruptKeepsABackgroundRun(t *testing.T) {
	m := newTestModel(t)
	m.editor.SetText("SELECT 1")
	run := m.runQuery() // tab 1 busy until run is driven
	key(t, m, "alt+t")
	key(t, m, "ctrl+c")
	if m.quit || !strings.Contains(logText(m), "Query 1 is still running") {
		t.Fatalf("quit %v; log:\n%s", m.quit, logText(m))
	}
	drive(t, m, nil, run)
	m.interrupt() // not through drive: tea.Quit would re-fire forever there
	if !m.quit {
		t.Fatal("Ctrl+C with nothing running did not quit")
	}
}

// Closing a tab brings its neighbour on screen as a switch would: a run
// that landed there in the background is drawn and its mark cleared,
// rather than left queued to replay stale on a later visit.
func TestTabCloseArrivesAtTheNeighbour(t *testing.T) {
	m := newTestModel(t)
	m.editor.SetText("SELECT 41 + 1 AS answer")
	run := m.runQuery()
	key(t, m, "alt+t")
	drive(t, m, nil, run) // lands in tab 1, in the background
	if len(m.tabs[0].pending) == 0 {
		t.Fatal("tab 1's run was not queued")
	}
	key(t, m, "alt+w")
	if len(m.tabs) != 1 || m.grid.colName(0) != "answer" {
		t.Fatalf("after the close: %d tabs, grid column %q", len(m.tabs), m.grid.colName(0))
	}
	if m.active().done || len(m.active().pending) != 0 {
		t.Error("the neighbour kept its mark or its queue")
	}
}

// A tab is on the connection it will dial (a restored one's) or on none
// (one that never connected) — never on the default its fresh workspace
// reports: the save keeps a lazy tab's connection, and the default is not
// held by a tab that is not on it. A tab on <conn>/<db> holds <conn>'s
// pool too, which a disconnect would close with it.
func TestTabConnectionsAreTheirOwn(t *testing.T) {
	m, _ := consoleModel(t)
	def := m.ws.Active()
	m.restoreTabs([]userdata.LayoutTab{{Title: "one", Conn: "a"}, {Title: "two", Conn: "b"}}, 1)
	if saved := m.savedTabs(); saved[0].Conn != "a" {
		t.Fatalf("a lazy tab re-saved on %q, want a", saved[0].Conn)
	}
	drive(t, m, nil, m.Init()) // tab two connects to b
	if m.tabOn(def) {
		t.Errorf("%s counted as in use, though no tab is on it", def)
	}

	key(t, m, "x") // focus is the editor: x types; disconnect through the call
	m.editor.SetText("")
	drive(t, m, nil, m.disconnectNow())
	key(t, m, "alt+t") // a tab opened with no connection to follow
	if target, _ := m.tabTarget(m.curTab); target != "" {
		t.Errorf("an unconnected tab reads as on %q", target)
	}

	// configured only, never dialed: the derived name resolves by config
	m.cfg.Connections = append(m.cfg.Connections,
		config.Connection{Name: "pg", Driver: "postgres", DSN: "postgres://localhost/x"})
	m.tabs[0].lazy = "pg/foo"
	if !m.tabOn("pg") {
		t.Error("a tab on pg/foo does not hold pg's pool")
	}
}

// A quick A → B → A leaves one elapsed-time chain for A, not two: the
// earlier visit's tick is dropped.
func TestTabTickChainsDoNotPileUp(t *testing.T) {
	m := newTestModel(t)
	old := tickMsg{gen: 1, tab: m.active().key, seq: m.active().tickSeq}
	key(t, m, "alt+t")
	key(t, m, "alt+1")
	if cmd := m.tick(old); cmd != nil {
		t.Fatal("a tick from an earlier visit re-armed itself")
	}
}

// The connections menu's "New query console on <conn>" (N-222, as dbc
// web's row) opens a tab on that connection, not the tab on screen's, with
// a NEW console of its database: b already has a console no tab shows,
// with text in it, which a plain ⌥T would reuse. The tab it was picked
// from stays on its connection. With the strip full, the row says why not.
func TestNewQueryConsoleFromConnMenu(t *testing.T) {
	m, _ := consoleModel(t)
	demo := m.ws.Active()
	drive(t, m, nil, m.setActive("b"))
	m.editor.SetText("SELECT 'left on b'")
	bConsole, bDB := m.consoleName, m.consoleDB
	drive(t, m, nil, m.setActive(demo)) // b's console saved, shown by no tab
	if text, _ := userdata.LoadConsole(userdata.ConsolePath(m.consoleDir, bDB, bConsole)); text != "SELECT 'left on b'" {
		t.Fatalf("b's console holds %q — the check below would prove nothing", text)
	}

	x, y := connRowAt(t, m, "b")
	rightClick(t, m, x, y)
	pickMenu(t, m, "New query console on b")
	if len(m.tabs) != 2 || m.curTab != 1 {
		t.Fatalf("tabs %d, cur %d — want a second tab on screen", len(m.tabs), m.curTab)
	}
	if m.ws.Active() != "b" {
		t.Errorf("new tab on %q, want b", m.ws.Active())
	}
	if m.consoleDB != bDB || m.consoleName == bConsole || m.editor.Text() != "" {
		t.Errorf("new tab's console %q of %v, editor %q — want a new, empty console of b (not %q)",
			m.consoleName, m.consoleDB, m.editor.Text(), bConsole)
	}
	if m.tabs[0].ws.Active() != demo {
		t.Errorf("the first tab moved to %q, want it left on %q", m.tabs[0].ws.Active(), demo)
	}

	for len(m.tabs) < maxTabs {
		key(t, m, "alt+t")
	}
	x, y = connRowAt(t, m, "b")
	rightClick(t, m, x, y)
	if why := menuRow(t, m, "New query console on b").why; !strings.Contains(why, "tabs is the most") {
		t.Errorf("with %d tabs the row's why is %q", maxTabs, why)
	}
}

// N-098: a configured connection's pool is closed once the last query tab
// leaves it — by a switch, a Disconnect or closing the tab — as a derived
// <conn>/<db> one's always was. Then the Connections list's ● and ○ are
// every connection the tabs hold open. a and b are SQLite files: an
// in-memory database, like demo-sqlite, is kept open whatever is asked,
// its contents living in the pool, so it could not show a close.
func TestPoolClosedWhenTheLastTabLeaves(t *testing.T) {
	m, _ := consoleModel(t)
	drive(t, m, nil, m.setActive("a"))
	key(t, m, "alt+t") // a second tab, on a too
	if m.ws.Active() != "a" || !m.mgr.IsOpen("a") {
		t.Fatalf("tab 2 on %q, a open %v", m.ws.Active(), m.mgr.IsOpen("a"))
	}

	drive(t, m, nil, m.setActive("b")) // tab 2 leaves; tab 1 is still on a
	if !m.mgr.IsOpen("a") {
		t.Fatal("a's pool closed while tab 1 is on it")
	}
	key(t, m, "alt+1")
	drive(t, m, nil, m.setActive("b")) // the last tab off a
	if m.mgr.IsOpen("a") {
		t.Fatal("a's pool still open after the last tab switched away")
	}

	drive(t, m, nil, m.setActive("a")) // back: a fresh dial
	if m.ws.Active() != "a" || !m.mgr.IsOpen("a") {
		t.Fatalf("back on %q, a open %v", m.ws.Active(), m.mgr.IsOpen("a"))
	}
	drive(t, m, nil, m.disconnectNow())
	if m.mgr.IsOpen("a") {
		t.Fatal("a's pool still open after a Disconnect")
	}

	// tab 2 is the only tab on b now: closing it closes b
	key(t, m, "alt+2")
	if !m.mgr.IsOpen("b") {
		t.Fatal("b not open with tab 2 on it")
	}
	key(t, m, "alt+w")
	if len(m.tabs) != 1 || m.mgr.IsOpen("b") {
		t.Fatalf("after closing tab 2: %d tabs, b open %v", len(m.tabs), m.mgr.IsOpen("b"))
	}
}

// Nine tabs never read alike: a title is cut from the middle and keeps its
// number, or is its number alone, at every width (N-350).
func TestNineTabsReadApart(t *testing.T) {
	for _, size := range [][2]int{{140, 45}, {100, 30}, {80, 24}} {
		m := newTestModel(t)
		drive(t, m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for len(m.tabs) < maxTabs {
			drive(t, m, nil, m.newTab())
		}
		for _, cur := range []int{0, 4, 8} {
			drive(t, m, nil, m.activate(cur))
			c := frame(m)
			seen := map[string]bool{}
			for _, ch := range m.lay.tabChips {
				if ch.kind != stripTab {
					continue
				}
				label := strings.TrimSpace(c.Line(ch.r.Y)[cellAt(c.Line(ch.r.Y), ch.r.X):cellAt(c.Line(ch.r.Y), ch.r.X+ch.r.W)])
				if seen[label] || !strings.Contains(label, strconv.Itoa(ch.idx+1)) {
					t.Errorf("%v: tab %d reads %q among %v", size, ch.idx+1, label, seen)
				}
				seen[label] = true
			}
			if len(seen) != maxTabs {
				t.Errorf("%v: %d of %d tabs on the strip: %q", size, len(seen), maxTabs, stripLine(m))
			}
		}
	}
}

// cellAt is the byte offset of cell x in a line with no wide characters.
func cellAt(line string, x int) int {
	for i := range line {
		if x == 0 {
			return i
		}
		x--
	}
	return len(line)
}

func TestShortTitle(t *testing.T) {
	for _, c := range []struct {
		title string
		w     int
		want  string
	}{
		{"Query 9", 7, "Query 9"}, {"Query 9", 5, "Que…9"}, {"Query 9", 4, "Qu…9"}, {"Query 9", 3, "Q…9"}, {"Query 9", 2, "9"}, {"Query 9", 1, "9"},
		{"Query 12", 7, "Quer…12"}, {"Query 12", 4, "Q…12"}, {"Query 12", 3, "12"}, {"Query 12", 2, "12"},
		{"orders by day", 8, "order…ay"}, {"orders by day", 4, "or…y"}, {"orders by day", 3, "or…"},
		{"日本語のクエリ", 8, "日本…リ"}, {"backup_20260101", 8, "backu…01"}, {"x", 0, ""},
	} {
		got := shortTitle(c.title, c.w)
		if got != c.want || width(got) > c.w {
			t.Errorf("shortTitle(%q, %d) = %q, want %q", c.title, c.w, got, c.want)
		}
	}
}

// Where not even the numbers fit beside the groups' chips, the strip shows
// the part around the active tab, and says it goes on.
func TestStripAroundTheActiveTab(t *testing.T) {
	m := newTestModel(t)
	drive(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	for len(m.tabs) < maxTabs {
		drive(t, m, nil, m.newTab())
	}
	for i, tab := range m.tabs {
		g := m.newGroup("long group name "+strconv.Itoa(i), "")
		g.members[tab.key] = true
	}
	for _, cur := range []int{0, 4, 8} {
		drive(t, m, nil, m.activate(cur))
		line := stripLine(m)
		line = line[cellAt(line, m.lay.editor.X):] // the sidebar's fold button is a ‹ too
		on := false
		for _, ch := range m.lay.tabChips {
			on = on || ch.kind == stripTab && ch.idx == cur
			if ch.r.X+ch.r.W > m.lay.editor.X+m.lay.editor.W {
				t.Errorf("tab %d on: a chip runs past the pane: %+v", cur+1, ch.r)
			}
		}
		if !on {
			t.Errorf("tab %d is on screen and not on the strip: %q", cur+1, line)
		}
		if strings.Contains(line, "‹") != (cur > 0) || strings.Contains(line, "›") != (cur < 8) {
			t.Errorf("tab %d on: the strip does not say where it goes on: %q", cur+1, line)
		}
	}
}
