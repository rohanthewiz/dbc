package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/commands"
	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/erd"
	"github.com/rohanthewiz/dbc/userdata"
	"github.com/rohanthewiz/dbc/workspace"
)

// The commands table (package commands) in the TUI: carrying a command out,
// whether it came from its key or from the palette (help.go).
//
//	a key ─► commands.For(where, chord) ─► give(id) ─┐
//	                                                 ├─► what the command does
//	the palette ─► perform(command) ─┬─► give(id) ───┘
//	                                 └─► a pane's own: focus the pane, press
//	                                     its key there (gridKey, planKey, …)
//
// A pane's keys keep their own switches: what "y" does depends on the pane,
// and beside the pane's movement keys is where a reader looks for it. The
// palette presses the key rather than calling what it calls, so the two
// cannot come to differ. TestEveryCommandWorks and TestEveryKeyIsInTheTable
// hold the table and the switches to each other.

// give carries out a command that works everywhere, or has no key. used is
// false when id is not one of those, or has nothing to do where the focus
// is, and its key belongs to whatever comes next.
func (m *Model) give(id string) (cmd tea.Cmd, used bool) {
	switch id {
	case "run":
		return m.runQuery(), true
	case "run-all":
		// Ctrl+Shift+R arrives as itself only where the terminal speaks the
		// kitty keyboard protocol; elsewhere it is plain Ctrl+R, so Alt+R is
		// the door that works everywhere Option/Alt sends Meta.
		return m.runAll(), true
	case "explain":
		return m.explainQuery(false), true
	case "analyze":
		// as with run-all: Ctrl+Shift+X only where the terminal speaks the
		// kitty protocol, Alt+X wherever Option/Alt sends Meta
		return m.explainQuery(true), true
	case "stop":
		if m.focus == focusChat && m.chat.busy() {
			m.chatStop()
			return nil, true
		}
		return m.cancelRun(), true
	case "error":
		return m.gotoError(), true
	case "commit":
		return m.startRun(m.ws.EndTx(true)), true
	case "rollback":
		return m.startRun(m.ws.EndTx(false)), true
	case "tx":
		return m.txMenu(m.lay.editor.X+2, m.lay.editor.Y+1), true
	case "format":
		// VS Code's Shift+Alt+F, as in dbc web's Monaco. A legacy terminal
		// sends ESC F, which arrives as this same chord, so it needs no
		// second spelling as run-all does.
		return m.formatQuery(), true
	case "snippets":
		m.openSnippets()
	case "history":
		m.openHistory()
	case "export":
		m.openExport()
	case workspace.FetchMore, workspace.FetchAll, workspace.ExportAll:
		return m.giveRest(id), true
	case "only-value", "not-value":
		m.filterByCell(id == "not-value")
	case "unfilter":
		m.clearFilter()
	case "scripts":
		m.openScripts("")
	case "pipes":
		m.openPipes(pipeSel{})
	case "runs":
		return m.openRuns("", ""), true
	case "chat":
		return m.toggleChatFocus(), true
	case "agents":
		return m.openCatsAgents(), true
	case "find":
		// find in the focused pane: the editor, the grid or the log
		return nil, m.openFind()
	case "list-tables":
		return m.listTables(), true
	case "connections":
		m.focusSide(focusConns)
	case "sidebar":
		m.toggleSidebar()
	case "log-fold":
		return m.toggleLog(), true
	case "keys":
		m.openHelp()
	case "quit":
		return m.quitCmd(), true
	case "new-tab":
		return m.newTab(), true
	case "close-tab":
		return m.closeTab(m.curTab, false), true
	case "groups":
		m.openGroupsMenu()
	case "new-console":
		return m.newConsole(), true
	case "next-console":
		return m.nextConsole(), true
	case "erd-all":
		return m.diagram(erd.Selection{}, false), true
	default:
		return nil, false
	}
	return nil, true
}

// lacks says why command c cannot run now, "" when it can.
func (m *Model) lacks(c commands.Command) string {
	for _, n := range c.Needs {
		has := true
		switch n {
		case commands.NeedConn:
			has = m.ws.Active() != ""
		case commands.NeedResult:
			has = m.ws.LastResult() != nil
		case commands.NeedPlan:
			has = m.planv.plan != nil
		case commands.NeedRun:
			_, dialing := m.ws.Connecting()
			has = m.ws.Busy() || dialing || m.chat.busy()
		case commands.NeedTx:
			_, h := m.ws.Held()
			has = h.Tx != db.TxNone
		case commands.NeedTab:
			has = len(m.tabs) > 1
		case commands.NeedCats:
			has = m.catsTier1()
		case commands.NeedCut:
			_, has = m.ws.ResultRest()
		case commands.NeedFilter:
			has = m.grid.filter.On()
		case commands.NeedRef:
			_, has = m.refHere()
		case commands.NeedSpot:
			_, has = m.errorMark()
		}
		if !has {
			return n.Why()
		}
	}
	return ""
}

// perform carries out command c from anywhere: a pane's own by moving the
// focus to the pane and pressing the command's key there.
func (m *Model) perform(c commands.Command) tea.Cmd {
	switch c.In {
	case commands.Anywhere:
		cmd, _ := m.give(c.ID)
		return cmd
	case commands.Editor:
		m.focus = focusEditor
	case commands.Results, commands.Plan:
		m.focus, m.resTab = focusGrid, tabResults
		if c.In == commands.Plan {
			m.resTab = tabPlan
		}
	case commands.Log:
		m.syncLog()
		m.logp.peek = true // on screen while it is used, folded or not
		m.focus = focusLog
	case commands.Conns:
		if !m.focusSide(focusConns) {
			return nil
		}
	case commands.Tables:
		if !m.focusSide(focusTables) {
			return nil
		}
	}
	return m.key(press(c.Chords(commands.TUI)[0]))
}

// press is the key press a chord of the table stands for: a pane's own, so
// a letter or a sign, or one of the few named keys panes use.
func press(chord string) tea.KeyPressMsg {
	var k tea.KeyPressMsg
	for {
		mod, rest, ok := strings.Cut(chord, "+")
		if !ok || rest == "" { // "+" is a key too
			break
		}
		switch mod {
		case "ctrl":
			k.Mod |= tea.ModCtrl
		case "alt":
			k.Mod |= tea.ModAlt
		case "shift":
			k.Mod |= tea.ModShift
		}
		chord = rest
	}
	switch chord {
	case "enter":
		k.Code = tea.KeyEnter
	case "space":
		k.Code = tea.KeySpace
	case "f2":
		k.Code = tea.KeyF2
	case "f12":
		k.Code = tea.KeyF12
	default:
		k.Code = []rune(chord)[0]
		if k.Mod == 0 {
			k.Text = chord
		}
	}
	return k
}

// menuKeyOf is the key shown beside a menu row that gives command id, ""
// for an id the TUI does not have (TestMenuKeysAreCommands finds those).
func menuKeyOf(id string) string { return commands.Key(commands.TUI, id) }

// ---------------------------------------------------------------------------
// What the palette finds beside the commands
// ---------------------------------------------------------------------------

// palItem is one thing the palette can do.
type palItem struct {
	id         string // a command's
	name, also string
	kind       string // the dim word at the right: the command's pane, "table", "script"
	key        string
	why        string // why not now, "" when it can
	act        func(*Model) tea.Cmd
}

// paletteItems is everything Enter can do from the palette. It is made once
// per opening: the consoles and scripts are read from disk, and neither they
// nor the tables change under an open dialog.
func (m *Model) paletteItems() []palItem {
	var out []palItem
	for _, c := range commands.Of(commands.TUI) {
		out = append(out, palItem{id: c.ID, name: c.Name, also: c.Also, kind: string(c.In), key: menuKeyOf(c.ID),
			why: m.lacks(c), act: func(m *Model) tea.Cmd { return m.perform(c) }})
	}
	if r := m.ws.Catalog(); r != nil {
		idx := m.ws.TableIndex()
		for _, ref := range db.TableRefs(r.Rows) {
			name := idx.Display(ref)
			out = append(out, palItem{name: name, kind: pick(ref.View, "view", "table"),
				act: func(m *Model) tea.Cmd { return m.previewTable(name) }})
		}
	}
	for _, it := range m.conns.items {
		name, ok := it.data.(string)
		if !ok {
			continue
		}
		p := palItem{name: name, kind: "connection", act: func(m *Model) tea.Cmd { return m.setActive(name) }}
		if name == m.ws.Active() {
			p.why = "this tab is on it"
		}
		out = append(out, p)
	}
	if m.console != "" {
		for _, n := range m.consoleNames() {
			p := palItem{name: n, kind: "console", act: func(m *Model) tea.Cmd { return m.goConsole(n) }}
			if n == m.consoleName {
				p.why = "it is in the editor"
			}
			out = append(out, p)
		}
	}
	// A script is shown in its browser, where Enter runs it: running one
	// writes files and databases, and is not a thing for the first row of a
	// list that is still being typed at.
	if list, err := userdata.ListScripts(m.cfg.ScriptsDir); err == nil {
		for _, s := range list {
			out = append(out, palItem{name: s.Name, also: s.Desc, kind: "script",
				act: func(m *Model) tea.Cmd { m.openScripts(s.Name); return nil }})
		}
	}
	return out
}

// matching is the items q finds, best first, and of equals the one listed
// first; those that cannot run now after those that can.
func matching(items []palItem, q string) []palItem {
	type scored struct {
		palItem
		n int
	}
	var found []scored
	for _, it := range items {
		if n := commands.Score(it.name, it.also, q); n > 0 {
			found = append(found, scored{it, n})
		}
	}
	slices.SortStableFunc(found, func(a, b scored) int {
		if (a.why == "") != (b.why == "") {
			return pick(a.why == "", -1, 1)
		}
		return b.n - a.n
	})
	out := make([]palItem, len(found))
	for i, f := range found {
		out[i] = f.palItem
	}
	return out
}
