package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/rivo/uniseg"

	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/userdata"
	"github.com/rohanthewiz/dbc/workspace"
)

// Query tabs: several workspaces in one TUI, as dbc web's query tabs are.
// Each tab has its own pinned session (a BEGIN in one does not leak into
// another), its own console, result sets (one per connection it has been
// on: resulttabs.go), plans and Tables list; the connections list, the
// logs (one per connection: logs.go), the assistant and the layout are
// shared.
//
// THE SWAP. The Model was built around one workspace and one set of
// widgets (m.ws, m.editor, m.grid, …), and every handler reads those
// fields. Rather than thread a tab through every handler, the tab on
// screen IS those fields: switching parks the Model's per-tab fields in
// the tab being left and loads the next tab's into them. Everything that
// draws or handles keys keeps working on "the" workspace, unchanged.
//
//	m.ws, m.editor, m.grid, m.planv, m.tables, console…  ◄── the active tab
//	m.tabs[i]  (parked: its own copies of those fields)  ◄── every other tab
//
// EVENTS FROM THE BACKGROUND. A tab left running keeps running: its Job
// still lands in its own workspace. But the message that draws it (a
// *workspace.RunDone, say) must not be drawn into the tab on screen. So
// every command that comes from a workspace is TAGGED with the tab that
// started it (tabMsg); route unwraps a message for the active tab, and
// queues one for a background tab in that tab's pending list:
//
//	job ──► tabMsg{key, ev} ──► route ─┬─ key is the active tab ─► route(ev)
//	                                   └─ background ─► t.pending += ev,
//	                                                    mark ● running / • done
//	activate(t) ──► load t's fields ──► route(each pending ev), in order
//
// Replaying on activation draws a background run exactly as it would have
// been drawn live, through the same handlers. Two things cannot wait for
// the user to come back: a switch's Release (the old session's rollback,
// and a derived pool's close) runs at once, and the elapsed-time ticker is
// simply dropped and re-armed on activation.
//
// Tabs persist with the layout (userdata.Layout.Tabs): title, connection
// and console. On a restart only the active tab connects; the others are
// lazy and connect on their first activation, so a TUI with ten saved tabs
// does not dial ten connections to draw its first frame.

// queryTab is one query tab. While it is the active tab its fields are
// stale: the live values are the Model's (see park / load).
type queryTab struct {
	key   int // stable identity for tagging events (indices shift on close)
	title string

	ws     *workspace.Workspace
	editor *editor
	grid   *grid
	planv  *planView
	tables *list
	tfind  *tableFind

	resTab        resultsTab
	schemaLoading string

	// the results pane per connection, parked (see the Model's fields of
	// the same names, and resulttabs.go)
	planFor  string
	plans    map[string]connPane
	gridConn string
	gridFor  int
	rgrids   map[string]map[int]*grid
	status   string
	complSt  complState

	console, consoleName, consoleText string
	consoleDB                         userdata.ConsoleDB

	// gen is the run generation last started on this tab, so its
	// elapsed-time ticker can be re-armed when the tab comes back; tickSeq
	// numbers the tab's visits, so only this visit's ticker chain lives.
	gen, tickSeq int
	// unconnected marks a tab whose workspace has never connected: every
	// tab opened this run or restored, until its first connect lands. Its
	// workspace still reports the config's default as active
	// (workspace.New), so without this the tab would look like it is on
	// that connection.
	unconnected bool
	// aim is the connection an unconnected tab was last sent to — the one
	// newTabIn opened it for, a restored tab's on its first look, a click
	// in the Connections pane. A connect that fails (a Postgres in Docker
	// while Docker is still starting) or is canceled leaves the tab on
	// nothing, but it still belongs where it was headed: tabAim reads it
	// for the tab's group, its place in the saved layout and the + chip's
	// landing, and arrive tries it again when the tab comes back on screen.
	// Without it the tab read as on the default its workspace reports —
	// it fell out of its group, beside it as an orphan or into the
	// default's, and was saved on the default, so a restart kept it there.
	// Unread once the tab connects (unconnected false).
	aim string
	// pending holds the events that landed while the tab was in the
	// background, replayed in order when it is activated.
	pending []tea.Msg
	// done / failed mark a background run that finished (• in the strip,
	// in the error color when it failed), until the tab is looked at.
	done, failed bool
	// lazy is the connection a restored tab opens on its first activation
	// ("" once connected, or for a tab made this run).
	lazy string
}

// tabMsg is a message from a command a tab started, tagged with that tab.
type tabMsg struct {
	key int
	msg tea.Msg
}

// maxTabs bounds the strip: each tab holds a workspace (and, once used, a
// pinned connection), and Alt+1…9 reach only nine anyway.
const maxTabs = 9

// initTabs makes the first tab out of the widgets New built.
func (m *Model) initTabs() {
	m.nextTabKey = 1
	t := &queryTab{key: m.nextTabKey, title: "Query 1"}
	m.tabs = []*queryTab{t}
	m.curTab = 0
}

// active is the tab on screen.
func (m *Model) active() *queryTab { return m.tabs[m.curTab] }

// tag wraps cmd so its message comes back tagged with the active tab — see
// the package comment above. A nil command stays nil.
func (m *Model) tag(cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	key := m.active().key
	return func() tea.Msg {
		msg := cmd()
		if msg == nil {
			return nil
		}
		return tabMsg{key: key, msg: msg}
	}
}

// newWorkspace builds tab key's workspace. hist is the one history every
// tab records into, so a statement run in any tab is recallable from all
// of them, as in dbc web. The sink carries a script's s.Show / s.Print,
// which fire mid-run from the script's goroutine, to Update through
// m.send — tagged, like every other event, with the tab. It reads m.send
// when it fires, not now: Run installs Program.Send after New returns.
//
// No WholeCatalog: the Tables pane has the web's database and schema
// pickers (navigator.go), so a Postgres connection opens on its default
// schema, as in the web, and "all schemas" is a pick away rather than a
// catalog read of every schema on every connect.
func (m *Model) newWorkspace(key int, hist *userdata.History) *workspace.Workspace {
	return workspace.New(m.cfg, m.mgr, hist, workspace.Options{
		Sink: func(e workspace.Event) {
			// s.Print lines are batched rather than sent one message (and
			// one frame) each: see prints.go
			if p, ok := e.(*workspace.ScriptPrint); ok {
				m.scriptPrinted(key, p)
				return
			}
			m.send(tabMsg{key: key, msg: e})
		},
		// a script's s.RunJob runs on the session's engine (jobs.go), as
		// dbc web's script tabs run on the server's: listed in the Runs,
		// under one job's overlap rule, its lines in the log as every
		// run's are
		Jobs: m.jobs.ScriptRunner(),
	})
}

// tabByKey finds a tab by its key; nil when it was closed meanwhile.
func (m *Model) tabByKey(key int) *queryTab {
	for _, t := range m.tabs {
		if t.key == key {
			return t
		}
	}
	return nil
}

// routeTab delivers a tagged message: to the handlers when its tab is on
// screen, to the tab's pending list when it is not, and nowhere when the
// tab was closed (its workspace is gone; there is nothing to draw).
func (m *Model) routeTab(tm tabMsg) tea.Cmd {
	if tm.key == m.active().key {
		return m.route(tm.msg)
	}
	t := m.tabByKey(tm.key)
	if t == nil {
		// a closed tab's straggler draws nothing, but its run has ended,
		// which may end "working" for the cats host
		m.catsAfterTransition()
		return nil
	}
	var cmd tea.Cmd
	switch ev := tm.msg.(type) {
	case *workspace.Connected:
		m.markConnect(t.ws, ev)
		if !ev.Stale && ev.Err != nil {
			m.refreshConns() // the list is on screen, whichever tab is
		}
		// the session left behind is released now, not when the user
		// comes back: it may hold a transaction, and rolling that back
		// should not wait on a tab switch. The replay then has no
		// release left to do.
		if !ev.Stale && ev.Err == nil {
			t.unconnected, t.aim = false, ""
			// the catalog read starts now too, as a relist does below: a
			// tab connected in the background should come back with its
			// tables listed, not start reading them on the user's return.
			// Its *CatalogLoaded queues behind this event and replays
			// after it.
			cmd = tea.Batch(m.tagFor(t, m.releaseThenCloseOn(t.ws, ev)), m.tagFor(t, job(ev.Load)))
			ev.Release, ev.Left, ev.Load = nil, "", nil
			m.refreshConns() // its ○ in the connections list moved
		}
	case *workspace.RunDone:
		if !ev.Stale {
			t.done, t.failed = true, ev.Err != nil
			// the relist starts now, not on the user's return: until it
			// lands the tab's workspace is mid-connect (Connecting), and
			// the tab would come back to a stale list with a refresh
			// refused. Its *Connected is queued behind this RunDone and
			// replayed after it, as it would have drawn live.
			cmd = m.tagFor(t, job(ev.Relist))
			ev.Relist = nil
		}
	case *workspace.ExplainDone:
		if !ev.Stale {
			t.done, t.failed = true, ev.Err != nil
		}
	case *workspace.ScriptShow:
		// A script showing results in a loop would queue one replay per
		// show, and replaying each only puts it in the grid over the one
		// before: the shows themselves are already in the workspace's
		// result set (Workspace.RunScript). So a show right behind another
		// of the same connection's takes its place — only the last is
		// drawn on the tab's return, as only the last was on screen at the
		// end. Anything queued between two shows keeps both. A show of
		// nothing (s.Show(nil)) draws nothing on replay, so it is not
		// queued at all — nor may it take a real show's place.
		if ev.Result == nil {
			return cmd
		}
		if n := len(t.pending); n > 0 {
			if prev, ok := t.pending[n-1].(*workspace.ScriptShow); ok && prev.Conn == ev.Conn {
				t.pending[n-1] = ev
				return cmd
			}
		}
	case *workspace.ScriptPrint:
		// a print delivered as a message (the sink queues them: prints.go)
		// goes to its connection's log now, as a queued one does
		m.logTo(ev.Conn, logInfo, ev.Text)
		return cmd
	}
	t.pending = append(t.pending, tm.msg)
	m.catsAfterTransition() // "working" may have ended with this tab's run
	return cmd
}

// tagFor is tag for a tab that may not be the active one.
func (m *Model) tagFor(t *queryTab, cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	key := t.key
	return func() tea.Msg {
		if msg := cmd(); msg != nil {
			return tabMsg{key: key, msg: msg}
		}
		return nil
	}
}

// park copies the Model's per-tab fields into t (the tab being left).
func (m *Model) park(t *queryTab) {
	t.ws, t.editor, t.grid, t.planv, t.tables, t.tfind = m.ws, m.editor, m.grid, m.planv, m.tables, m.tfind
	t.resTab, t.schemaLoading, t.status, t.complSt = m.resTab, m.schemaLoading, m.status, m.complSt
	t.console, t.consoleName, t.consoleText, t.consoleDB = m.console, m.consoleName, m.consoleText, m.consoleDB
	t.planFor, t.plans, t.gridConn, t.gridFor, t.rgrids = m.planFor, m.plans, m.gridConn, m.gridFor, m.rgrids
}

// load copies t's fields into the Model (the tab coming on screen).
func (m *Model) load(t *queryTab) {
	// a find is about the grid, log and buffer that were on screen, and
	// these are another tab's (find.go)
	m.dropFinds()
	m.ws, m.editor, m.grid, m.planv, m.tables, m.tfind = t.ws, t.editor, t.grid, t.planv, t.tables, t.tfind
	m.resTab, m.schemaLoading, m.status, m.complSt = t.resTab, t.schemaLoading, t.status, t.complSt
	m.console, m.consoleName, m.consoleText, m.consoleDB = t.console, t.consoleName, t.consoleText, t.consoleDB
	m.planFor, m.plans, m.gridConn, m.gridFor, m.rgrids = t.planFor, t.plans, t.gridConn, t.gridFor, t.rgrids
	m.compl = nil // a popup belongs to the editor it opened over
}

// activate puts tab i on screen: the current tab is parked, i's fields are
// loaded, and what landed while i was in the background is replayed.
func (m *Model) activate(i int) tea.Cmd {
	if i < 0 || i >= len(m.tabs) || i == m.curTab {
		return nil
	}
	m.park(m.active())
	m.curTab = i
	m.load(m.active())
	return m.arrive()
}

// arrive is everything a tab coming on screen needs once its fields are
// loaded — by a switch (activate) or because the tab beside it was closed
// (closeTab): its marks cleared, what landed in the background replayed,
// a restored tab's first connect, the ticker re-armed for a run still
// going, and the cats state, which may read differently from this tab.
func (m *Model) arrive() tea.Cmd {
	t := m.active()
	m.menu = nil
	t.done, t.failed = false, false
	m.refreshConns() // the ● follows the tab's connection

	var cmds []tea.Cmd
	pending := t.pending
	t.pending = nil
	m.replaying = true // what these say of connections is old news (connected)
	for _, msg := range pending {
		cmds = append(cmds, m.route(msg))
	}
	m.replaying = false
	m.syncResults() // its results pane, as its connection now has it
	if t.lazy != "" {
		// a restored tab's first look: connect it now (see restoreTabs)
		name := t.lazy
		t.lazy = ""
		cmds = append(cmds, m.connectCmd(name))
	} else if _, dialing := m.ws.Connecting(); t.unconnected && t.aim != "" && !dialing {
		// a tab whose connect failed before it ever connected tries again
		// on each look, as a restored tab connects on its first one (and
		// as dbc web connects a tab whose workspace has not): whatever kept
		// it off — Docker still starting — may be over by now
		cmds = append(cmds, m.connectCmd(t.aim))
	}
	// A new chain for this visit: ticks of an earlier visit still in
	// flight (a quick A → B → A) carry the old number and are dropped, so
	// chains do not pile up.
	t.tickSeq++
	if m.ws.Busy() {
		m.setStatus(m.ws.RunningStatus())
		cmds = append(cmds, m.tickCmd(t.gen))
	}
	if m.focus == focusChat && !m.chat.open {
		m.focus = focusEditor
	}
	m.showWork() // the tab switched to, not the assistant over it
	m.catsAfterTransition()
	return tea.Batch(cmds...)
}

// newTab (⌥T) opens a tab on the active tab's connection, with a console of
// that database no other tab shows — or a fresh one — so two tabs on one
// database never write one file. It connects at once: a tab is for
// working in, and its session is its own.
func (m *Model) newTab() tea.Cmd { return m.newTabIn(nil) }

// newTabIn is newTab into group g (its menu's "New tab in <name>", the +
// chip's right-click, a click on an idle group's chip): the tab starts on
// g's connection (connFor) rather than the tab on screen's, so it lands
// where it was asked to. With g nil it is a plain ⌥T, and a tab opened from
// a tab in an ad-hoc group joins that group (tabgroups.go).
func (m *Model) newTabIn(g *tabGroup) tea.Cmd { return m.openNewTab(g, "", false) }

// newConsoleTab is the connections menu's "New query console" (dbc web's
// row of the same name): a tab on connection conn, whichever connection
// the tab on screen is on, showing a NEW console of conn's database. A
// plain new tab takes the first console no tab shows, text and all; asked
// for as "new", it should be an empty editor, not a leftover console. The
// tab on screen keeps its connection and any transaction, as with ⌥T.
// Group joining is a plain new tab's (joinNewTab), as in dbc web.
func (m *Model) newConsoleTab(conn string) tea.Cmd { return m.openNewTab(nil, conn, true) }

// tabsFullWhy is why no tab can be opened now, "" when one can — for the
// log line of a refused open and a menu row that would open one.
func (m *Model) tabsFullWhy() string {
	if len(m.tabs) >= maxTabs {
		return fmt.Sprintf("%d tabs is the most — close one first (⌥W)", maxTabs)
	}
	return ""
}

// openNewTab opens a query tab and connects it: into group g (nil for
// none), on connection onConn ("" for the one newTabConn / connFor pick),
// with a fresh console when fresh (see newConsoleTab) rather than the first
// one no other tab shows.
func (m *Model) openNewTab(g *tabGroup, onConn string, fresh bool) tea.Cmd {
	if why := m.tabsFullWhy(); why != "" {
		m.log(logWarn, why)
		return nil
	}
	conn := m.newTabConn()
	if onConn != "" {
		// the menu row was on the list a moment ago; a connection removed
		// since (another dbc editing connections.toml) would only fail to
		// connect, and land the tab on nothing
		if _, ok := m.cfg.ConnByName(onConn); !ok {
			m.logf(logWarn, "%s is no longer a connection", onConn)
			return nil
		}
		conn = onConn
	}
	if g != nil {
		conn = m.connFor(g, conn)
		// a connection group outlives its connection being removed; a tab
		// opened there would only fail to connect
		if _, ok := m.cfg.ConnByName(conn); g.isConn() && !ok {
			m.logf(logWarn, "group %s is for %s, which is no longer a connection — Ungroup (⌥G) removes the group", g.name, conn)
			return nil
		}
	}
	from := m.active()
	if err := m.saveConsole(); err != nil {
		m.logf(logWarn, "could not save the console: %s", err.Error())
	}
	m.park(m.active())

	m.nextTabKey++
	t := &queryTab{key: m.nextTabKey, title: m.nextTabTitle()}
	t.ws = m.newWorkspace(t.key, m.ws.History())
	t.editor = newEditor(false)
	t.editor.sqlMode = true
	t.editor.placeholder = m.editor.placeholder
	t.grid, t.planv, t.tables = newGrid(), newPlanView(), newList()
	t.status = "ready"
	m.tabs = append(m.tabs, t)
	m.curTab = len(m.tabs) - 1
	m.load(t)
	m.focus = focusEditor
	// the console first, so the connect's landing (switchConsole) finds
	// the editor already on this database and swaps nothing
	m.openTabConsole(conn, fresh)
	// unconnected until the connect lands — it may not (aim keeps where
	// the tab was headed) — and for good when there is nothing to dial
	t.unconnected = true
	var cmd tea.Cmd
	if conn != "" {
		cmd = m.connectCmd(conn)
	}
	// the ● follows the tab, as on a switch (arrive): it was the tab
	// left's, and this one is on nothing until its connect lands
	m.refreshConns()
	// into its group once its connect is in flight, so tabConn reads the
	// connection it is headed for (the deeper-group exclusions addToGroup
	// makes depend on it)
	if g != nil {
		m.addToGroup(t, g)
	} else {
		m.joinNewTab(from, t)
	}
	if ng := m.groupOf(t); ng != nil {
		m.logf(logInfo, "%s in group %s — its own session; ⌥1…⌥9 switch, ⌥W closes", t.title, ng.name)
	} else {
		m.logf(logInfo, "%s — its own session; ⌥1…⌥9 switch, ⌥W closes", t.title)
	}
	return cmd
}

// nextTabTitle is "Query N" for the lowest N no tab is titled with.
func (m *Model) nextTabTitle() string {
	for n := 1; ; n++ {
		title := fmt.Sprintf("Query %d", n)
		taken := false
		for _, t := range m.tabs {
			if t.title == title {
				taken = true
				break
			}
		}
		if !taken {
			return title
		}
	}
}

// closeTab (⌥W) closes tab i. A session that holds something is asked
// about first, since closing loses it (db.Held); the last tab stays (its
// editor can be cleared instead), as in dbc web.
func (m *Model) closeTab(i int, confirmed bool) tea.Cmd {
	if len(m.tabs) < 2 {
		m.log(logInfo, "the last tab stays — clear its editor instead")
		return nil
	}
	if i < 0 || i >= len(m.tabs) {
		return nil
	}
	if i != m.curTab {
		// work on it as the active tab, so its fields are the Model's; the
		// replay's follow-up commands go with the tab
		_ = m.activate(i)
	}
	t := m.active()
	if conn, h := m.ws.Held(); h.Any() && !confirmed {
		x, y := m.lay.editor.X+2, m.lay.editor.Y+1
		m.openMenu(x, y, []menuItem{
			heading(fmt.Sprintf("close %s? its session on %s %s — closing %s", t.title, conn, h.What(), h.Loss())),
			{label: "Close the tab" + andRollBack(h), act: func(m *Model) tea.Cmd { return m.closeTab(m.curTab, true) }},
			{label: "Keep it", act: func(*Model) tea.Cmd { return nil }},
		})
		return nil
	}
	if err := m.saveConsole(); err != nil {
		m.logf(logWarn, "closing %s: could not save its console: %s", t.title, err.Error())
	}
	ws, left := m.ws, m.ws.Active()
	m.tabs = append(m.tabs[:m.curTab], m.tabs[m.curTab+1:]...)
	m.curTab = min(m.curTab, len(m.tabs)-1)
	m.forgetTab(t)
	m.load(m.active())
	m.logf(logInfo, "closed %s", t.title)
	// the neighbour now on screen arrives as a switch to it would (its
	// queue, marks, first connect, ticker); arrive also re-reports cats,
	// which may have been "working" only for the tab just closed
	arrived := m.arrive()

	// the workspace is let go off the UI goroutine: Close waits for a
	// statement still running to return from its cancel. The pools of the
	// connection it was on that no other tab is on are closed with it, as
	// a switch away from one does (releaseThenClose, workspace.PoolsLeft):
	// a derived <conn>/<database>, and — N-098 — a configured connection.
	// Counted now, with the tab already out of m.tabs. Not closePools: the
	// closed workspace still names left as its active connection, and so
	// would hold every pool it was asked about.
	pools, mgr := ws.PoolsLeft(left, m.tabOn), m.mgr
	return tea.Batch(arrived, func() tea.Msg {
		ws.Close()
		for _, name := range pools {
			mgr.Disconnect(name)
		}
		return nil
	})
}

// tabOn reports whether any open tab is on (or connecting to) connection
// name — or on one of its other databases ("<name>/<db>"), whose pool
// db.Manager.Disconnect(name) would close along with name's (Drop takes
// the derived pools with their base).
func (m *Model) tabOn(name string) bool {
	on := func(c string) bool { return c != "" && (c == name || m.baseOf(c) == name) }
	for i, t := range m.tabs {
		target, ws := m.tabTarget(i)
		if on(target) {
			return true
		}
		if ws == nil || t.lazy != "" {
			continue
		}
		if c, ok := ws.Connecting(); ok && on(c) {
			return true
		}
	}
	return false
}

// tabTarget is the connection tab i is on — or, for a restored tab not yet
// looked at, the one it will connect to (lazy), since its workspace still
// reports the default it was built with — and the tab's live workspace.
func (m *Model) tabTarget(i int) (string, *workspace.Workspace) {
	t := m.tabs[i]
	ws := t.ws
	if i == m.curTab {
		ws = m.ws
	}
	if t.lazy != "" {
		return t.lazy, ws
	}
	if ws == nil || t.unconnected {
		return "", ws
	}
	return ws.Active(), ws
}

// tabAim is tabTarget's connection, or — for a tab that has never
// connected — the one it was last sent to (queryTab.aim): where the tab
// belongs rather than what it is on. Groups, the saved layout and the +
// chip ask this; what may not be cut from under a tab (Remove, Stop
// container, a derived pool's close) asks tabTarget, since a tab whose
// connect failed holds nothing on its aim.
func (m *Model) tabAim(i int) string {
	conn, _ := m.tabTarget(i)
	if t := m.tabs[i]; conn == "" && t.unconnected {
		return t.aim
	}
	return conn
}

// tabWorkspaces is every tab's workspace, the active one's live value.
func (m *Model) tabWorkspaces() []*workspace.Workspace {
	out := make([]*workspace.Workspace, 0, len(m.tabs))
	for i, t := range m.tabs {
		if i == m.curTab {
			out = append(out, m.ws)
		} else if t.ws != nil {
			out = append(out, t.ws)
		}
	}
	return out
}

// anyBusy reports whether a run is in flight in any tab — what "working"
// means to the cats host, and what Ctrl+C would stop before quitting.
func (m *Model) anyBusy() bool {
	for _, ws := range m.tabWorkspaces() {
		if ws.Busy() {
			return true
		}
	}
	return false
}

// forEachTab runs f with each tab in turn loaded into the Model, then puts
// the active one back — for the few things done to every tab (saving
// their consoles at quit). It replays nothing.
func (m *Model) forEachTab(f func()) {
	cur := m.curTab
	m.park(m.active())
	for i, t := range m.tabs {
		if t.ws == nil {
			continue
		}
		m.curTab = i
		m.load(t)
		f()
		m.park(t)
	}
	m.curTab = cur
	m.load(m.active())
}

// consoleShownElsewhere reports which other tab shows console name of
// database d, if any.
func (m *Model) consoleShownElsewhere(d userdata.ConsoleDB, name string) *queryTab {
	for i, t := range m.tabs {
		if i == m.curTab || t.console == "" {
			continue
		}
		if t.consoleDB == d && t.consoleName == name {
			return t
		}
	}
	return nil
}

// openTabConsole puts a console of conn's database in the active tab's
// (empty) editor: the first one no other tab shows, else a new one — or,
// fresh, a new one whatever is free (newConsoleTab). A new one's name
// counts the other tabs' consoles too, which may have no file yet.
func (m *Model) openTabConsole(conn string, fresh bool) {
	d, flat, ok := m.consoleOf(conn)
	if !ok {
		return
	}
	names := userdata.ListConsoles(m.consoleDir, d, flat)
	name := ""
	if !fresh {
		for _, n := range names {
			if m.consoleShownElsewhere(d, n) == nil {
				name = n
				break
			}
		}
	}
	if name == "" {
		name = userdata.NextConsoleName(append(names, m.otherTabConsoles(d)...))
	}
	m.setConsole(d, name)
	text, _ := userdata.LoadConsole(m.console)
	m.consoleText = text
	m.editor.SetText(text)
}

// otherTabConsoles is the consoles of database d the other tabs show, some
// of which may have no file yet.
func (m *Model) otherTabConsoles(d userdata.ConsoleDB) []string {
	var out []string
	for i, t := range m.tabs {
		if i != m.curTab && t.console != "" && t.consoleDB == d {
			out = append(out, t.consoleName)
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// The strip
// ---------------------------------------------------------------------------

// stripKind is what a chip in the strip stands for.
type stripKind int

const (
	stripTab   stripKind = iota // a query tab
	stripPlus                   // "+": a new tab
	stripGroup                  // a group's chip, in front of its first tab
	stripIdle                   // an idle connection group's hollow chip, after the tabs
)

// tabChip is one clickable chip in the strip, as drawn.
type tabChip struct {
	r    Rect
	kind stripKind
	idx  int       // the tab's index (stripTab)
	g    *tabGroup // stripGroup, stripIdle
}

// tabLabel is a tab's chip text in w cells: its title, its connection's
// label, the console for the active tab, and its marks — ● running, •
// finished in the background, ◆ its session has a transaction open. In
// less room than that takes, the console goes first (the editor's title has
// it), then the label (the tab keeps its colour, and the one on screen has
// the label at the strip's end), then the middle of the title; the marks
// stay, being what a tab out of sight has to say.
func (m *Model) tabLabel(i, w int) string {
	title, care, console, marks := m.tabParts(i)
	for _, more := range []string{care + console, care} {
		if full := title + more + marks; width(full) <= w {
			return full
		}
	}
	return shortTitle(title, w-width(marks)) + marks
}

// tabParts is what tabLabel is made of: the title, " (label)" of its
// connection (config.Care; "" with none, and in a connection's group, whose
// chip says it for all its tabs), " · console" (the active tab's, or ""),
// and the marks, each with a space before it.
func (m *Model) tabParts(i int) (title, care, console, marks string) {
	t := m.tabs[i]
	ws := t.ws
	if i == m.curTab {
		ws = m.ws
		if m.console != "" {
			console = " · " + m.consoleName
		}
	}
	if ws != nil {
		if ws.Busy() {
			marks += " ●"
		} else if t.done {
			marks += " •"
		}
		if _, h := ws.Held(); h.Tx != db.TxNone {
			marks += " ◆"
		}
	}
	if g := m.groupOf(t); g == nil || !g.isConn() {
		if l := m.tabCare(i).Label; l != "" {
			care = " (" + l + ")"
		}
	}
	return t.title, care, console, marks
}

// titleNumber is the number a title ends in ("9" of "Query 9"), or "". Up to
// three digits: a longer run (backup_20260101) is not what sets a tab apart
// at a glance, and is cut like any other text.
func titleNumber(title string) string {
	i := len(title)
	for i > 0 && title[i-1] >= '0' && title[i-1] <= '9' {
		i--
	}
	if len(title)-i > 3 {
		return ""
	}
	return title[i:]
}

// shortTitle cuts a tab's title to w cells from the middle, keeping its
// end: tabs are told apart by how their names end far more often than by
// how they start, and nine "Query N" cut from the right were nine equal
// "Que…" (N-350).
//
//	Query 12       w = 7: Que…12    w = 4: Q…12    w = 3: 12
//	orders by day  w = 8: order…ay  w = 4: or…y
func shortTitle(title string, w int) string {
	if width(title) <= w {
		return title
	}
	tail := titleNumber(title)
	if tail != "" && w < width(tail)+2 {
		return truncate(tail, w) // no room for a letter and "…": the number says it
	}
	if tail == "" && w < 4 {
		return truncate(title, w)
	}
	if tail == "" {
		// the last quarter, by graphemes: a cut inside one would draw half
		// a letter
		tail = ""
		for g := uniseg.NewGraphemes(title); g.Next(); {
			tail += g.Str()
			for width(tail) > max(1, w/4) {
				_, rest, _, _ := uniseg.FirstGraphemeClusterInString(tail, -1)
				tail = rest
			}
		}
	}
	return truncate(title, w-width(tail)) + tail
}

// tabWidths shares room cells among the strip's tabs (indexes into m.tabs)
// as label widths. Every tab gets its least first — its number and marks,
// or four cells of a name without one — and what is left goes round one
// cell at a time to those still short of their whole label, the active tab
// first, so a short title's spare room goes to the long ones. ok is false
// when even the leasts do not fit, which are then returned.
func (m *Model) tabWidths(idx []int, room int) (w []int, ok bool) {
	w = make([]int, len(idx))
	whole := make([]int, len(idx))
	for k, i := range idx {
		title, care, console, marks := m.tabParts(i)
		whole[k] = width(title + care + console + marks)
		least := 4
		if n := titleNumber(title); n != "" {
			least = width(n)
		}
		w[k] = min(least+width(marks), whole[k])
		room -= w[k]
	}
	if room < 0 {
		return w, false
	}
	first := max(0, slices.Index(idx, m.curTab))
	for given := true; given && room > 0; {
		given = false
		for n := range idx {
			if k := (first + n) % len(idx); w[k] < whole[k] && room > 0 {
				w[k]++
				room--
				given = true
			}
		}
	}
	return w, true
}

// stripEntry is one chip to draw, before it is placed: its kind and what
// it stands for, and the group it is drawn in the colour of (nil: none).
type stripEntry struct {
	kind stripKind
	idx  int
	g    *tabGroup
	text string // the chip's label; a tab's is set once the row is shared out
}

// drawTabs draws the strip on the editor's top border when there is more
// than one tab, or any group — with one tab and no groups the border keeps
// its plain title, so a user who never opens a tab sees no change.
//
// Left to right: each group's chip in front of its first tab, the tabs
// (a folded group's hidden ones skipped), the idle connection groups'
// hollow chips, then "+". Group chips, idle chips and + have their natural
// width; the tabs share what is left (tabWidths). When even their numbers
// alone do not fit beside the group chips, the idle chips go, and then the
// strip shows the part around the active tab, with ‹ and › where it goes
// on. A grouped run — chip and members — is joined by the
// border drawn in the group's colour between them, the terminal's version
// of the web's underline across a group:
//
//	─ prod ─Query 1─Query 3─ Query 2 ─[lite]─ + ─
//	  ▀▀▀▀ ━━━━━━━━━━━━━━━━         hollow   in the landing group's colour
//	  chip  members (underlined)
func (m *Model) drawTabs(c *Canvas) {
	m.lay.tabChips = m.lay.tabChips[:0]
	r := m.lay.editor
	if (len(m.tabs) < 2 && len(m.groups) == 0) || r.W < 20 {
		return
	}
	// the connection's label keeps the row's end (drawCareLine)
	_, _, careW := m.careEnd()
	s := c.Sub(Rect{r.X + 1, r.Y, r.W - 2 - careW, 1})
	line, border := m.careBorder()
	s.Put(0, 0, strings.Repeat(line, s.W()), border)

	var body, tail []stripEntry
	var shown []int // the tabs in body, for tabWidths
	for i := range m.tabs {
		if text, g, ok := m.groupChipText(i); ok {
			body = append(body, stripEntry{kind: stripGroup, g: g, text: text})
		}
		if m.tabHidden(i) {
			continue // folded into its chip
		}
		body = append(body, stripEntry{kind: stripTab, idx: i, g: m.groupOf(m.tabs[i])})
		shown = append(shown, i)
	}
	for _, g := range m.idleGroups() {
		tail = append(tail, stripEntry{kind: stripIdle, g: g, text: "[" + m.groupTitle(g) + "]"})
	}
	land := m.landing()
	if len(m.tabs) < maxTabs {
		tail = append(tail, stripEntry{kind: stripPlus, g: land, text: " + "})
	}

	// the width the tabs' labels share: the row less the margin, the fixed
	// chips, a space either side of every label, and one border cell after
	// every chip
	tailWidth := func() (n int) {
		for _, e := range tail {
			n += width(e.text) + 1
		}
		return n
	}
	room := s.W() - 1
	for _, e := range body {
		room -= width(e.text) + 1
		if e.kind == stripTab {
			room -= 2
		}
	}
	widths, fits := m.tabWidths(shown, room-tailWidth())
	if !fits && len(tail) > 0 {
		// the idle groups' chips stand for nothing open: they give way
		// first. + stays, as the last of the tail
		tail = slices.DeleteFunc(tail, func(e stripEntry) bool { return e.kind == stripIdle })
		widths, fits = m.tabWidths(shown, room-tailWidth())
	}
	tailW, cur := tailWidth(), 0
	for k, n := 0, 0; k < len(body); k++ {
		if body[k].kind != stripTab {
			continue
		}
		if body[k].idx == m.curTab {
			cur = k
		}
		body[k].text = " " + m.tabLabel(body[k].idx, widths[n]) + " "
		n++
	}
	from := 0
	if !fits {
		// leave out chips from the left until the active tab's is in, with
		// a cell at each end for ‹ and ›
		need := 3
		for k := 0; k <= cur; k++ {
			need += width(body[k].text) + 1
		}
		for ; from < cur && need > s.W()-tailW; from++ {
			need -= width(body[from].text) + 1
		}
	}

	base := m.st.base
	x := 1
	var prev *tabGroup // the group of the chip just drawn, for the joining border
	place := func(e stripEntry, label string, st Style) {
		if prev != nil && e.g == prev && e.kind != stripIdle && e.kind != stripPlus {
			s.Put(x-1, 0, "─", Style{Fg: m.groupColor(prev), Bg: base.Bg})
		}
		cr := chip(s, x, 0, label, st)
		m.lay.tabChips = append(m.lay.tabChips, tabChip{r: cr, kind: e.kind, idx: e.idx, g: e.g})
		x += cr.W + 1
		prev = e.g
		if e.kind == stripIdle || e.kind == stripPlus {
			prev = nil
		}
	}
	if from > 0 {
		s.Put(0, 0, "‹", onBg(m.st.muted, m.st.base))
	}
	for _, e := range body[from:] {
		var st Style
		switch e.kind {
		case stripGroup:
			st = Style{Fg: base.Bg, Bg: m.groupColor(e.g)}.Bold()
		case stripTab:
			st = onBg(m.st.title, base)
			if e.g != nil {
				st = Style{Fg: m.groupColor(e.g), Bg: base.Bg}
			}
			// its connection's colour, in any group: which database a tab
			// is on matters more than how the user filed it
			col, marked := m.careColor(m.tabCare(e.idx))
			if marked {
				st = Style{Fg: col, Bg: base.Bg}
			}
			switch {
			case e.idx == m.curTab && m.focus == focusEditor:
				st = m.st.sel
				if marked {
					st = st.WithFg(col)
				}
			case e.idx == m.curTab:
				st = m.st.buttonHover
				if marked {
					st = st.WithBg(col)
				}
			case m.tabs[e.idx].failed:
				st = onBg(m.st.err, base)
			}
			if e.g != nil {
				st = st.Underline()
			}
		}
		if x+width(e.text) > s.W()-tailW {
			// not a silent end: there are more, ⌥1…⌥9 reach them
			s.Put(min(x-1, s.W()-tailW-1), 0, "›", onBg(m.st.muted, m.st.base))
			break
		}
		place(e, e.text, st)
	}
	for _, e := range tail {
		st := onBg(m.st.muted, base)
		if e.g != nil {
			// hollow: the group's colour as text, nothing filled — an idle
			// chip is a rule with no tab, and + is where ⌥T will put one
			st = Style{Fg: m.groupColor(e.g), Bg: base.Bg}.Underline()
		}
		if e.kind == stripIdle {
			st = Style{Fg: m.groupColor(e.g), Bg: base.Bg}
		}
		if x+width(e.text) > s.W() {
			break
		}
		place(e, e.text, st)
	}
	m.drawStripHint(s, x, land)
}

// drawStripHint writes, after the strip, what the chip under the mouse
// does — a terminal has no tooltips, and a group's chip, an idle chip and
// a + that joins a group each do something a plain tab does not. Nothing is
// written over a plain tab, and too long a hint is cut to the room left.
func (m *Model) drawStripHint(s Surface, x int, land *tabGroup) {
	if !m.hover.onStrip {
		return
	}
	var hint string
	for _, c := range m.lay.tabChips {
		if !c.r.Contains(m.hover.strip[0], m.hover.strip[1]) {
			continue
		}
		switch c.kind {
		case stripGroup:
			act := "click folds"
			if c.g.collapsed {
				act = "click unfolds"
			}
			hint = c.g.name + " — " + m.describeGroup(c.g) + " · " + act + ", right-click: menu"
		case stripIdle:
			hint = c.g.name + " — " + m.describeGroup(c.g) + " · click opens a tab on " + c.g.conn
		case stripPlus:
			on := m.newTabConn()
			if on == "" {
				on = "no connection"
			}
			hint = "new tab on " + on + " (⌥T)"
			if land != nil {
				hint = "new tab in " + land.name + " on " + m.connFor(land, m.newTabConn()) + " (⌥T)"
			}
			if len(m.groups) > 0 {
				hint += " · right-click: another group"
			}
		}
	}
	// cut to the room left rather than dropped: the head of the hint (the
	// group's name, where the tab lands) is the part that matters
	room := s.W() - x - 2
	if hint == "" || room < 12 {
		return
	}
	s.Put(x, 0, " "+truncate(hint, room)+" ", onBg(m.st.muted, m.st.base).Italic())
}

// tabChipAt is the strip's chip at (x, y), ok false off every chip.
func (m *Model) tabChipAt(x, y int) (tabChip, bool) {
	for _, c := range m.lay.tabChips {
		if c.r.Contains(x, y) {
			return c, true
		}
	}
	return tabChip{}, false
}

// tabClick handles a left press on a chip: a tab switches (a double-click
// renames it), + opens a tab, a group's chip folds or unfolds it, and an
// idle group's chip opens a tab on its connection — the one thing an idle
// group can usefully do, and folding nothing would look like a dropped
// click.
func (m *Model) tabClick(c tabChip, clicks int) tea.Cmd {
	m.focus = focusEditor
	switch c.kind {
	case stripPlus:
		return m.newTab()
	case stripGroup:
		m.toggleGroup(c.g)
		return nil
	case stripIdle:
		return m.newTabIn(c.g)
	}
	cmd := m.activate(c.idx)
	if clicks >= 2 {
		m.renameTab()
	}
	return cmd
}

// openTabMenu is a chip's right-click menu. Right-clicking a tab that is
// not on screen brings it on screen first, so the menu acts on the tab the
// user sees — the grammar of every other right-click here. A group's chip
// (or an idle one) opens the group's menu, and + the menu of groups a new
// tab can go in.
func (m *Model) openTabMenu(c tabChip, x, y int) tea.Cmd {
	switch c.kind {
	case stripPlus:
		m.openNewTabMenu(x, y)
		return nil
	case stripGroup, stripIdle:
		m.openGroupMenu(c.g, x, y)
		return nil
	}
	cmd := m.activate(c.idx)
	closeWhy := ""
	if len(m.tabs) < 2 {
		closeWhy = "the last tab stays — clear its editor instead"
	}
	items := []menuItem{
		heading("tab · " + m.active().title),
		{label: "Rename…", act: func(m *Model) tea.Cmd { m.renameTab(); return nil }},
		{label: "Close tab", key: menuKeyOf("close-tab"), why: closeWhy, act: func(m *Model) tea.Cmd { return m.closeTab(m.curTab, false) }},
		{label: "New query tab", key: menuKeyOf("new-tab"), act: func(m *Model) tea.Cmd { return m.newTab() }},
	}
	items = append(items, m.tabGroupItems(m.active(), x, y)...)
	items = append(items, m.consoleMenuItems()...)
	m.openMenu(x, y, items)
	return cmd
}

// maxTabTitle bounds a tab's title, which shares the editor's top border
// with every other tab's.
const maxTabTitle = 24

// renameTab asks for a new title for the tab on screen (a double-click on
// its chip, or its menu), as dbc web's tab rename does.
func (m *Model) renameTab() {
	t := m.active()
	m.openPrompt("Rename "+t.title, fmt.Sprintf("up to %d characters", maxTabTitle), "Rename", t.title,
		func(m *Model, text string) error {
			text = strings.TrimSpace(text)
			switch {
			case text == "":
				return fmt.Errorf("a tab needs a name")
			case len([]rune(text)) > maxTabTitle:
				return fmt.Errorf("at most %d characters", maxTabTitle)
			}
			m.active().title = text
			return nil
		})
}

// ---------------------------------------------------------------------------
// Saving and restoring
// ---------------------------------------------------------------------------

// savedTabs is the tabs as the layout file keeps them.
func (m *Model) savedTabs() []userdata.LayoutTab {
	out := make([]userdata.LayoutTab, len(m.tabs))
	for i, t := range m.tabs {
		console := t.consoleName
		if i == m.curTab {
			console = m.consoleName
		}
		// tabAim: a lazy tab's saved connection, or the one a tab whose
		// connect failed was headed for — not the default its unconnected
		// workspace reports, which would move it there (and out of its
		// group) on the next start
		out[i] = userdata.LayoutTab{Title: t.title, Console: console, Conn: m.tabAim(i)}
	}
	return out
}

// restoreTabs rebuilds the tabs the last run saved. The first tab New built
// becomes saved[0] (its console swapped for the saved one); the others are
// made parked. None connects here: each keeps its connection in lazy, the
// active one's connected by Init and the rest on their first activation —
// so a restart dials one connection, not one per tab.
//
// A saved connection the config no longer has falls back to the default,
// and a console that would be a second tab's is replaced by a free one.
func (m *Model) restoreTabs(saved []userdata.LayoutTab, active int) {
	if len(saved) == 0 {
		return
	}
	if len(saved) > maxTabs {
		saved = saved[:maxTabs]
	}
	def := m.ws.Active()
	for i, lt := range saved {
		conn := lt.Conn
		if _, ok := m.cfg.ConnByName(conn); !ok {
			conn = def
		}
		if i > 0 {
			m.park(m.active())
			m.nextTabKey++
			t := &queryTab{key: m.nextTabKey}
			t.ws = m.newWorkspace(t.key, m.ws.History())
			t.editor = newEditor(false)
			t.editor.sqlMode = true
			t.editor.placeholder = m.editor.placeholder
			t.grid, t.planv, t.tables = newGrid(), newPlanView(), newList()
			t.status = "ready"
			m.tabs = append(m.tabs, t)
			m.curTab = len(m.tabs) - 1
			m.load(t)
		}
		t := m.active()
		t.title = lt.Title
		if t.title == "" {
			t.title = m.nextTabTitle()
		}
		t.lazy = conn
		// its workspace is fresh — New's, for the first — so nothing has
		// connected it yet; lazy says where it will go
		t.unconnected = true
		m.restoreTabConsole(conn, lt.Console)
	}
	m.park(m.active())
	m.curTab = max(0, min(active, len(m.tabs)-1))
	m.load(m.active())
	m.refreshConns()
}

// restoreTabConsole puts console name of conn's database in the active
// tab's editor — or, when that console is another tab's or has no name, a
// free one (freeConsole). With consoles off it leaves the editor as is.
func (m *Model) restoreTabConsole(conn, name string) {
	d, flat, ok := m.consoleOf(conn)
	if !ok {
		return
	}
	if m.console != "" && m.consoleDB == d && m.consoleName == name {
		return // the first tab, already on it (New opened it)
	}
	if !userdata.ValidConsoleName(name) || m.consoleShownElsewhere(d, name) != nil {
		name = m.freeConsole(d, userdata.ListConsoles(m.consoleDir, d, flat))
	}
	if m.console != "" {
		// the first tab's console as New opened it: saved before the swap
		// (the legacy buffer may have seeded it)
		if err := m.saveConsole(); err != nil {
			m.logf(logWarn, "could not save the console: %s", err.Error())
		}
	}
	m.setConsole(d, name)
	text, _ := userdata.LoadConsole(m.console)
	m.consoleText = text
	m.editor.SetText(text)
}
