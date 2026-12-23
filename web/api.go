package web

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/rohanthewiz/rweb"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/designer"
	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/userdata"
	"github.com/rohanthewiz/dbc/workspace"
)

// The JSON API. Every handler returns through ok or fail (respond.go), so
// the envelope and the status mapping live in one place. Handlers that start
// work answer as soon as the workspace has accepted or refused it; what the
// work does next arrives on the tab's SSE stream.

// ---------------------------------------------------------------------------
// Server-wide
// ---------------------------------------------------------------------------

// handleHealth is public (see publicPath), so it says only that dbc web is
// up and where it keeps its state — nothing about connections or tabs'
// contents.
func (s *Server) handleHealth(ctx rweb.Context) error {
	return ok(ctx, map[string]any{
		"status":     "ok",
		"state_file": s.store.Path(),
		"persistent": s.store.Persistent(),
		"workspaces": s.hub.count(),
	})
}

// connInfo is what the browser learns about a connection: never its DSN.
// Saved marks one added in the browser (conns.go), the only kind it may
// edit or remove. AIRows is there for the edit form's checkbox; it is no
// secret, the file's own setting being in plain sight in the file.
type connInfo struct {
	Name   string `json:"name"`
	Driver string `json:"driver"`
	Saved  bool   `json:"saved,omitempty"`
	AIRows bool   `json:"ai_rows,omitempty"`
	// Introspect is the connection's own level of introspection
	// (config.Connection.Introspect), "" when it follows the global
	// default: the edit form's select starts from it.
	Introspect string `json:"introspect,omitempty"`
	// Care is the connection's label, color, read_only and confirm_writes,
	// for the list, the tabs, the header and the edit form.
	config.Care
	// TLS settings fill the edit form, and mark the sidebar entry. They are
	// the resolved ones (absolute paths), which is what the form shows.
	config.TLSOpts
}

func (s *Server) handleConns(ctx rweb.Context) error {
	return ok(ctx, s.connList())
}

// ---------------------------------------------------------------------------
// Tabs and layout (the store)
// ---------------------------------------------------------------------------

func (s *Server) handleTabs(ctx rweb.Context) error {
	saved, err := s.store.Tabs()
	if err != nil {
		return fail(ctx, err)
	}
	return ok(ctx, s.savedTabs(saved))
}

// savedTabs is saved as the page boots from it: each tab with its
// connection's console database, so the page can show a tab's console
// before the tab has connected.
func (s *Server) savedTabs(saved []Tab) []savedTab {
	tabs := make([]savedTab, 0, len(saved))
	for _, t := range saved {
		st := savedTab{Tab: t}
		if t.Conn != "" && t.Script == "" && t.Pipeline == "" && t.Job == "" { // a file's tab shows no console
			st.ConsoleDB = s.consoleFor(t.Conn)
		}
		tabs = append(tabs, st)
	}
	return tabs
}

// savedTab is a saved tab as the page boots from it.
type savedTab struct {
	Tab
	ConsoleDB *consoleRef `json:"consoleDb,omitempty"`
}

// maxBuffer caps a saved editor buffer. A buffer is typed or pasted SQL;
// anything this size is a mistake (a pasted dump), and it would be written
// on every keystroke pause.
const maxBuffer = 4 << 20

// maxDesign bounds a design tab's design. A design is a few dozen tables at
// the most, a few KB; a megabyte is a design gone wrong, not a big one.
const maxDesign = 1 << 20

// handleSaveTab is PUT /api/v1/tabs/:id?win=<window>. The window is the
// claim check (claims.go): a tab another live window holds is refused with
// a 409, so two browser tabs cannot overwrite each other's text.
func (s *Server) handleSaveTab(ctx rweb.Context) error {
	var t Tab
	if err := decode(ctx, &t); err != nil {
		return fail(ctx, err)
	}
	t.ID = ctx.Request().PathParam("id")
	if err := s.saveTab(ctx.Request().QueryParam("win"), t); err != nil {
		return fail(ctx, err)
	}
	return ok(ctx, nil)
}

// saveTab checks, claims for window winID and writes one saved tab — a PUT,
// or the last save riding on a window's release.
func (s *Server) saveTab(winID string, t Tab) error {
	if t.ID == "" || len(t.ID) > 64 {
		return badRequest("a tab id is 1 to 64 characters")
	}
	if len(t.Buffer) > maxBuffer {
		return badRequest("the editor holds %d MB; tabs save up to %d MB", len(t.Buffer)>>20, maxBuffer>>20)
	}
	// a script tab names its script, which the page later reads and saves
	// by that name: one the store would refuse is refused here too, so a
	// saved tab can never point outside scripts_dir
	// (a plugin file's tab is a script tab named "plugin:<file>", plugins.go)
	if t.Script != "" && !userdata.ValidScriptName(t.Script) && !validPluginTab(t.Script) {
		return badRequest("not a script name: %q", t.Script)
	}
	// a pipeline tab likewise names its pipeline (pipelines.go)
	if t.Pipeline != "" && !userdata.ValidPipelineName(t.Pipeline) {
		return badRequest("not a pipeline name: %q", t.Pipeline)
	}
	// and a job tab its job (jobs.go)
	if t.Job != "" && !userdata.ValidJobName(t.Job) {
		return badRequest("not a job name: %q", t.Job)
	}
	files := 0
	for _, f := range []string{t.Script, t.Pipeline, t.Job} {
		if f != "" {
			files++
		}
	}
	if files > 1 {
		return badRequest("a tab edits one file: a script, a pipeline or a job")
	}
	// a design tab's design is checked to be one: the page parses it at
	// boot, and a design that does not parse would come back as an empty
	// canvas — the user's work gone without a word
	if t.Design != "" {
		if files > 0 {
			return badRequest("a design tab edits no file")
		}
		if len(t.Design) > maxDesign {
			return badRequest("the design is %d KB; designs save up to %d KB", len(t.Design)>>10, maxDesign>>10)
		}
		var d designer.Design
		if err := json.Unmarshal([]byte(t.Design), &d); err != nil {
			return badRequest("not a design: %v", err)
		}
	}
	// the saved design a design tab keeps (designs.go): only a design tab
	// keeps one, and by a name a save of it would take
	if t.DesignName != "" {
		if t.Design == "" {
			return badRequest("only a design tab keeps a saved design")
		}
		if err := validDesignName(t.DesignName); err != nil {
			return err
		}
	}
	s.hub.tabMu.Lock()
	defer s.hub.tabMu.Unlock()
	if s.hub.closed[t.ID] {
		return nil // sent before it was closed, and overtaken (claims.go)
	}
	if err := s.hub.claimOne(winID, t.ID); err != nil {
		return err
	}
	t.Updated = time.Now().UTC()
	return s.store.SaveTab(t)
}

// handleDeleteTab forgets a saved query tab — the page closed it. With
// ?win=, a tab another live window holds is refused: the page closing is
// only closing its stale copy, and the other window's tab stays saved.
func (s *Server) handleDeleteTab(ctx rweb.Context) error {
	id := ctx.Request().PathParam("id")
	s.hub.tabMu.Lock()
	defer s.hub.tabMu.Unlock()
	if err := s.hub.claimOne(ctx.Request().QueryParam("win"), id); err != nil {
		return fail(ctx, err)
	}
	if err := s.store.DeleteTab(id); err != nil {
		return fail(ctx, err)
	}
	s.hub.closed[id] = true
	s.hub.unclaim(id)
	return ok(ctx, nil)
}

func (s *Server) handleLayout(ctx rweb.Context) error {
	l, err := s.store.Layout()
	if err != nil {
		return fail(ctx, err)
	}
	return ok(ctx, l)
}

func (s *Server) handleSaveLayout(ctx rweb.Context) error {
	var l map[string]string
	if err := decode(ctx, &l); err != nil {
		return fail(ctx, err)
	}
	if len(l) > 64 {
		return fail(ctx, badRequest("too many layout keys"))
	}
	// "tabs" (the strip's order) and "plans" list saved-tab keys, and a
	// window lists only its own: keep the ones other windows hold (see
	// mergeTabKeys). "groups" names saved-tab keys too, inside its groups
	// (see mergeTabGroups). Only when another window holds any — the usual
	// single window writes its values as they are, with no read first.
	_, hasTabs := l["tabs"]
	_, hasPlans := l["plans"]
	_, hasGroups := l[groupsKey]
	if hasTabs || hasPlans || hasGroups {
		if elsewhere := s.hub.heldElsewhere(ctx.Request().QueryParam("win")); len(elsewhere) > 0 {
			old, err := s.store.Layout()
			if err != nil {
				return fail(ctx, err)
			}
			for _, k := range []string{"tabs", "plans"} {
				if v, given := l[k]; given {
					l[k] = mergeTabKeys(v, old[k], elsewhere)
				}
			}
			if hasGroups {
				l[groupsKey] = mergeTabGroups(l[groupsKey], old[groupsKey], elsewhere)
			}
		}
	}
	if err := s.store.SetLayout(l); err != nil {
		return fail(ctx, err)
	}
	return ok(ctx, nil)
}

// ---------------------------------------------------------------------------
// Workspaces
// ---------------------------------------------------------------------------

// wsState is a workspace as the page needs it to draw itself — after an
// open, and after a reload reattaches to a workspace that already exists.
type wsState struct {
	ID     string `json:"id"`
	Win    string `json:"win"` // the window (browser tab) it belongs to
	Active string `json:"active"`
	// Connected: on Active — a connect has landed there
	// (workspace.Connected). False for a workspace whose first connect has
	// not landed (still dialing, failed, canceled), whose Active is only
	// the config's default: the page keeps such a tab on the connection it
	// was headed for, as it does for a "conn" (connEvent.Connected).
	Connected  bool       `json:"connected"`
	Connecting string     `json:"connecting,omitempty"`
	Busy       bool       `json:"busy"`
	Status     string     `json:"status,omitempty"` // the run in flight
	HasResult  bool       `json:"hasResult"`
	HasPlan    bool       `json:"hasPlan"`        // the Plan tab has something to show
	Held       *heldState `json:"held,omitempty"` // what the session holds, as of its last statement
	Warnings   []string   `json:"warnings,omitempty"`
	// Sets: the shown results of the script whose output is on screen,
	// when it showed more than one, for the results bar's switcher (see
	// resultSets)
	Sets *resultSets `json:"sets,omitempty"`
	sideState
	// the active connection's result tabs (resulttabs.go)
	resultTabsState
}

func (s *Server) state(t *tab) wsState {
	st := wsState{
		ID: t.id, Win: t.win.id, Active: t.ws.Active(), Connected: t.ws.Connected(),
		Busy: t.ws.Busy(), Status: t.ws.RunningStatus(),
		HasResult: t.ws.LastResult() != nil, HasPlan: t.planState().plan != nil,
		Sets: scriptSets(t.ws), sideState: s.sidebar(t.ws), resultTabsState: resultTabsOf(t.ws),
	}
	if name, ok := t.ws.Connecting(); ok {
		st.Connecting = name
	}
	st.Held = heldOf(t.ws)
	return st
}

type openReq struct {
	Win string `json:"win"` // the window to open a query tab in; "" opens a new window
}

// handleOpen makes a workspace: a query tab in the window the body names,
// or the first query tab of a new window (a new browser tab). A new
// window's response carries the config's load warnings (a demo that could
// not be opened, say), for the page's log — the terminal printed them too,
// but the user is looking here.
func (s *Server) handleOpen(ctx rweb.Context) error {
	var req openReq
	if err := decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	t, err := s.hub.open(req.Win)
	if err != nil {
		return fail(ctx, err)
	}
	st := s.state(t)
	if req.Win == "" {
		st.Warnings = s.cfg.Warnings
	}
	return ok(ctx, st)
}

// handleClose closes a query tab: its run stopped and its session released
// — an open transaction rolled back, as switching connections does. The
// page asks first when the tab's session may hold state.
//
// Then, as a switch away does, the pool of the connection the tab was on
// is closed when no other query tab is on it (closeUnused). The tab has no
// log left to say so in, and nothing on screen marked it but this tab.
func (s *Server) handleClose(ctx rweb.Context) error {
	t, err := s.hub.close(ctx.Request().PathParam("id"), func(t *tab, left string) {
		s.closeUnused(t.ws, left)
	})
	if err != nil {
		return fail(ctx, err)
	}
	s.hub.announceInUse() // its connection's mark goes from the other tabs' sidebars
	return ok(ctx, map[string]any{"closed": t.id})
}

// winState is a window as a reloading page needs it: which query tabs it
// still holds, so each can reattach to its workspace.
type winState struct {
	ID   string   `json:"id"`
	Tabs []string `json:"tabs"`
	// InUse is the "inuse" snapshot (inuse.go), for a page whose stream
	// just (re)attached and so missed the announcements made meanwhile.
	InUse inUseEvent `json:"inUse"`
}

func (s *Server) handleWindow(ctx rweb.Context) error {
	w, err := s.hub.window(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	st := winState{ID: w.id, Tabs: []string{}, InUse: s.hub.inUseFor(w)}
	for _, t := range s.hub.tabsOf(w) {
		st.Tabs = append(st.Tabs, t.id)
	}
	return ok(ctx, st)
}

// handleWindowEvents attaches the page's EventSource to its window's
// stream. The SSE hub registers the client and unregisters it when the
// connection drops, which is what the idle reaper counts.
func (s *Server) handleWindowEvents(ctx rweb.Context) error {
	w, err := s.hub.window(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	ctx.Response().SetHeader("Cache-Control", "no-store")
	// the page is back, whatever goodbye it said; and it hears what the
	// idle reaper did meanwhile. (The page's own stream is this one: until
	// N-335, only handleEvents below said the reaper's notes, so a page
	// never heard of a session released under it.)
	s.hub.attached(w)
	goSafe(nil, "a reattach's notes", func() { s.hub.sayReleased(w) })
	return w.sse.Handler(s.rw)(ctx)
}

func (s *Server) handleState(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	return ok(ctx, s.state(t))
}

// handleEvents attaches an EventSource to a query tab's WINDOW stream —
// the same stream handleWindowEvents serves, reached by a query tab's id
// for a client that has only that (a script, the tests). Its events are
// every query tab's in the window, each tagged with its ws.
func (s *Server) handleEvents(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	ctx.Response().SetHeader("Cache-Control", "no-store")
	// a page attaching after the idle reaper released a session hears so
	s.hub.attached(t.win)
	goSafe(nil, "a reattach's notes", func() { s.hub.sayReleased(t.win) })
	return t.win.sse.Handler(s.rw)(ctx)
}

// shown is how many of a result's rows the page displays. Rows that were asked
// for past max_rows (Workspace.FetchRest) are all displayed: the cap is for
// what comes unasked.
func (s *Server) shown(r *model.Result) int {
	if r.Asked {
		return len(r.Rows)
	}
	if n := s.cfg.MaxDisplayRows; n > 0 && n < len(r.Rows) {
		return n
	}
	return len(r.Rows)
}

// connectReq names the connection to switch to, and the schema to open its
// sidebar on: the page's remembered pick for that connection, so the
// connect loads those tables first rather than the default schema's and
// then a second round trip's. Schema "" and All false is the default.
type connectReq struct {
	Name   string `json:"name"`
	Schema string `json:"schema"`
	All    bool   `json:"all"`
}

// handleConnect switches the tab's connection. It answers at once; the
// connect's outcome arrives on the stream as "conn".
func (s *Server) handleConnect(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	var req connectReq
	if err = decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	if _, known := s.cfg.ConnByName(req.Name); !known {
		return fail(ctx, badRequest("unknown connection %q", req.Name))
	}
	st := t.ws.SwitchPick(req.Name, workspace.SchemaPick{Name: req.Schema, All: req.All})
	if st.Job == nil {
		// already on it, catalog loaded: nothing to do, but the page may
		// be reattaching and want its sidebar — send the state it has
		t.send("conn", s.connEventOf(t, false, false, ""))
		return ok(ctx, map[string]any{"connecting": false})
	}
	t.send("connecting", map[string]string{"name": req.Name})
	s.hub.announceInUse()
	// "connecting to lite…" is about neither connection's results: it goes
	// to whichever log the tab shows now (no conn stamped), as the TUI's
	// does — not to the active one's, which for a workspace that never
	// connected is the config's default rather than anything on screen
	t.notesOn("", st.Notes)
	st.Notes = nil
	s.launch(t, st)
	return ok(ctx, map[string]any{"connecting": true})
}

// handleRefresh re-reads the tab's connection's databases, schemas and
// tables (Workspace.Refresh) — the connections menu's Refresh, for a table
// another client created since the connect. Like handleConnect it answers
// at once and the outcome arrives as "conn" (Changed false, so the page
// keeps its results pane and log, and the session stays pinned).
//
// The "connecting" it announces carries refresh, so the page says
// "refreshing" rather than "connecting to" a connection it is already on —
// and marks the row as dialing, which is what lets Ctrl+K stop a re-read
// stuck on a slow catalog (Workspace.Cancel stops it as it does a connect).
func (s *Server) handleRefresh(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	st, err := t.ws.Refresh()
	if err != nil {
		if r, isRefusal := asRefusal(err); isRefusal {
			t.notes([]workspace.Note{r.Note})
		}
		return fail(ctx, err)
	}
	name := t.ws.Active()
	t.send("connecting", map[string]any{"name": name, "refresh": true})
	// to the connection's own log: unlike a connect's "connecting to …",
	// this is about the connection on screen, and its outcome lands there
	t.notesOn(name, st.Notes)
	st.Notes = nil
	s.launch(t, st)
	return ok(ctx, map[string]any{"refreshing": name})
}

// handleDisconnect takes the tab off its connection, keeping the connection
// in the list (Workspace.Disconnect). The tab's sidebar empties at once (a
// "conn" with no active connection); its session is closed off the request,
// since that waits on the session lock.
//
// The pool is closed after that only when no query tab in any window is
// still on the connection (or on one of its server's other databases, which
// db.Manager.Disconnect closes with it): another tab's pinned session would
// otherwise lose its connection, and any transaction on it, to this tab's
// gesture. The log says which happened, so "disconnected" is never taken to
// mean the server has no connection open when another tab still holds one.
// Leaving another of a server's databases ("pg/analytics") closes the
// configured connection's pool too when no tab is on that server at all
// (closeUnused), as a switch away does.
//
//	POST /disconnect ─► ws.Disconnect ─► "conn" {active: ""}
//	                       └─ go: session closed ─► tabsOn(left) == 0 ?
//	                                                 ├─ yes ─► closeUnused
//	                                                 └─ no ──► pool kept, said so
func (s *Server) handleDisconnect(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	left, st, err := t.ws.Disconnect()
	if err != nil {
		return fail(ctx, err)
	}
	// the "conn" first: the page then shows the no-connection log, and
	// "disconnected from pg" lands in it, where it is seen — sent before,
	// it would go to pg's log just as that one left the screen
	t.send("conn", s.connEventOf(t, true, false, "disconnected"))
	t.notes(st.Notes)
	s.hub.announceInUse()
	goSafe(t, "a disconnect", func() {
		s.deliver(t, st.Job())
		// counted after the session is closed, so this tab is not among them.
		// An in-memory database's pool is kept regardless (see
		// db.Manager.Disconnect): that is where its contents live.
		if n := s.hub.tabsOn(left); n > 0 {
			t.send("log", logLine{Level: "muted", Text: fmt.Sprintf(
				"%s still on %s: its connection stays open for %s", tabsAre(n), left, itThem(n))})
		} else {
			s.closeUnused(t.ws, left)
		}
	})
	return ok(ctx, map[string]any{"disconnected": left})
}

// schemaReq is a schema pick: a schema's name, or All for every schema.
type schemaReq struct {
	Schema string `json:"schema"`
	All    bool   `json:"all"`
}

// handleSchema lists another schema's tables in the tab's sidebar
// (Workspace.PickSchema). It answers at once; the tables arrive on the
// stream as a "conn" event, and their row counts as "counts" after it.
func (s *Server) handleSchema(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	var req schemaReq
	if err = decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	st, err := t.ws.PickSchema(workspace.SchemaPick{Name: req.Schema, All: req.All})
	if err != nil {
		if r, isRefusal := asRefusal(err); isRefusal {
			t.notes([]workspace.Note{r.Note})
		}
		return fail(ctx, err)
	}
	s.launch(t, st)
	return ok(ctx, map[string]any{"loading": true})
}

// rowCountsReq is the sidebar's "rows" box, ticked or not.
type rowCountsReq struct {
	On bool `json:"on"`
}

// handleRowCounts is the sidebar's "rows" box: it turns the tab's row
// counts on or off (Workspace.ShowRowCounts). On, the counting runs in the
// background and lands as a "counts" event, seconds later for a big
// schema; off, the "counts" event goes out at once, with the numbers gone.
// Either way the response says only what the box now is — the stream
// carries the rest, as it does for a schema pick.
func (s *Server) handleRowCounts(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	var req rowCountsReq
	if err = decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	counting := false
	if job := t.ws.ShowRowCounts(req.On); job != nil {
		counting = true
		goSafe(t, "row counts", func() { s.deliver(t, job()) })
	} else {
		// off, or on with no tables listed yet: nothing will land, so the
		// page hears now that its rows have no numbers
		t.send("counts", countsEvent{Active: t.ws.Active(), Tables: tables(t.ws), On: t.ws.RowCountsShown()})
	}
	return ok(ctx, map[string]any{"on": req.On, "counting": counting})
}

// runReq is the editor at the moment of Run: the buffer, the caret and the
// selection. The workspace picks the statement from them, so "the statement
// under the caret" means the same thing here as in the TUI.
//
// Caret is in UTF-16 code units — JavaScript's string offsets — and is
// converted to the byte offset the workspace expects (see byteOffset).
type runReq struct {
	Buffer    string `json:"buffer"`
	Caret     int    `json:"caret"`
	Selection string `json:"selection"`
	All       bool   `json:"all"`
	OK        string `json:"ok"` // the key of the question a yes answered (workspace.Ask)
	// Values are the parameters' (workspace.ParamAsk), by its fields' keys.
	Values map[string]string `json:"values"`
	// Console is the one the buffer is of, if it is one's: its values are
	// remembered with it.
	Console *consoleName `json:"console"`
	// Driver is the page's state.driver, read by handlePicks alone (as
	// stmtReq's): a run splits as its workspace's connection reads strings
	// (Workspace.Dialect), whatever the page says.
	Driver string `json:"driver"`
}

// consoleName names a console, as its routes do.
type consoleName struct {
	userdata.ConsoleDB
	Name string `json:"name"`
}

// editorOf is the editor a request describes. A console that is not one, or
// with consoles off, is none (ConsolePath checks the names, so nothing from the
// page reaches the filesystem as another path): only where values are kept
// hangs on it.
func (s *Server) editorOf(r runReq) workspace.Editor {
	ed := workspace.Editor{Text: r.Buffer, Caret: byteOffset(r.Buffer, r.Caret), Selection: r.Selection}
	if c := r.Console; c != nil && s.opt.ConsolesDir != "" {
		ed.Console = userdata.ConsolePath(s.opt.ConsolesDir, c.ConsoleDB, c.Name)
	}
	return ed
}

// answers are what the page has answered of the run's questions.
func (r runReq) answers() workspace.Answers {
	return workspace.Answers{OK: r.OK, Values: r.Values}
}

// isQuestion reports whether err asks something of the user. That is the
// page's to put, not news for the log.
func isQuestion(err error) bool {
	r, ok := asRefusal(err)
	return ok && (r.Ask != nil || r.Params != nil)
}

// handleRun is Ctrl+Enter / Ctrl+Shift+Enter. Busy → 409 with the TUI's
// words ("busy — statement 2/4 is still running (Ctrl+K stops it)"); no
// connection or nothing to run → 400. Accepted → 200 with the run's tag;
// the notes, ticks and outcome go to the stream.
func (s *Server) handleRun(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	var req runReq
	if err = decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	st, err := t.ws.RunAsked(s.editorOf(req), req.All, req.answers())
	if err != nil {
		t.notes(st.Notes) // a refused run is still recorded in history, with its notes
		if r, isRefusal := asRefusal(err); isRefusal && !isQuestion(err) {
			t.notes([]workspace.Note{r.Note})
		}
		return fail(ctx, err)
	}
	s.launch(t, st)
	return ok(ctx, map[string]any{"tag": st.Tag})
}

// handleTx is Commit and Rollback beside "transaction open": a run like any
// other (workspace.EndTx), whose outcome goes to the stream.
func (s *Server) handleTx(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	var req struct {
		Commit bool `json:"commit"`
	}
	if err = decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	st, err := t.ws.EndTx(req.Commit)
	if err != nil {
		if r, isRefusal := asRefusal(err); isRefusal {
			t.notes([]workspace.Note{r.Note})
		}
		return fail(ctx, err)
	}
	s.launch(t, st)
	return ok(ctx, map[string]any{"tag": st.Tag})
}

// handleCancel is Ctrl+K: the run in flight, else the connect in flight.
func (s *Server) handleCancel(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	n, status := t.ws.Cancel()
	t.notes([]workspace.Note{n})
	return ok(ctx, map[string]any{"note": n.Text, "status": status})
}

// byteOffset turns a UTF-16 offset into s (a JavaScript string index) into
// a byte offset. SQL is mostly ASCII, where the two agree; a single é or
// emoji before the caret would otherwise pick the wrong statement.
func byteOffset(s string, utf16 int) int {
	if utf16 <= 0 {
		return 0
	}
	units := 0
	for i, r := range s {
		if units >= utf16 {
			return i
		}
		units++
		if r >= 0x10000 { // outside the BMP: a surrogate pair in UTF-16
			units++
		}
	}
	return len(s)
}

func asRefusal(err error) (*workspace.Refusal, bool) {
	r, ok := err.(*workspace.Refusal)
	return r, ok
}
