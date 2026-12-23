package tui

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/rohanthewiz/dbc/ai"
	"github.com/rohanthewiz/dbc/commands"
	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/jobs"
	"github.com/rohanthewiz/dbc/theme"
	"github.com/rohanthewiz/dbc/userdata"
	"github.com/rohanthewiz/dbc/workspace"
)

// Model is the whole application state, and the Bubble Tea model.
//
// ONE MODEL, PLAIN WIDGETS. As in cats-todo, there are no nested tea.Models:
// the editor, grid, lists and panes are ordinary structs the Model owns and
// calls. Messages are routed here, in one place, which is what lets a mouse
// click decide between "focus this pane", "start dragging a splitter" and
// "dismiss a menu" before any widget sees it.
//
// THE THREADING RULE. Only Update mutates the Model. Work that blocks — a
// query, a connect, a clipboard write, the AI agent — runs as a tea.Cmd (a
// function Bubble Tea calls on its own goroutine) and reports back with a
// message. The database side of that — the active connection, the run slot,
// the pinned session, the last statement, error, result and plan — is not
// the Model's at all but the workspace's (ws), which the browser UI shares
// and which guards itself with its own mutexes: a run's Job lands its
// outcome there from the command goroutine, and Update draws the event.
//
// It is a pointer receiver throughout: the model is large, and every Update
// returning a copy of it would copy the editor buffer and the result on
// every mouse motion.
type Model struct {
	cfg *config.Config
	mgr *db.Manager
	st  styles

	// saved is the saved-connections file (connections.toml) the
	// connection form adds to, edits and removes from (connform.go);
	// memory-only under Options.NoPersist.
	saved *config.SavedStore

	// snips is the live snippets store (snippets.go), shared with dbc web
	// through its file; memory-only, seeded with the starters, under
	// Options.NoPersist.
	snips *userdata.Snippets

	w, h int
	lay  layout

	// pasteInto is the editor the menu's Paste is waiting to fill from an
	// OSC 52 clipboard read (paste.go); nil when no read is pending.
	pasteInto *editor

	focus  focusID
	editor *editor
	// selPick is the last selection stmtsToRun split (run.go), so a frame
	// over an unchanged selection does not split it again
	selPick selPickMemo
	// prints is scripts' s.Print lines waiting for Update (prints.go)
	prints *printQueue
	grid   *grid
	planv  *planView // the results pane's Plan tab
	// logp is the log on screen: the shown connection's, one of logs
	// (logs.go), keyed by connection ("" for none: the holding log);
	// logFor is whose it is. syncLog keeps logp in step with the tab.
	logp   *logPane
	logs   map[string]*logPane
	logFor string
	conns  *list
	tables *list
	// tfind is the Tables pane's type-to-find (tablefind.go), per tab as
	// tables is; nil until the first /
	tfind *tableFind
	// gfind, lfind and efind are the find lines of the grid, the log and
	// the editor (find.go); nil while closed
	gfind, lfind, efind *findLine
	// lowColor: the terminal's colour profile is below ANSI256 (N-294);
	// kept here so a theme change (newStyles) does not drop it
	lowColor bool
	chat     *chatPane

	// Overlays, drawn on top of everything. At most one menu and one modal;
	// a menu may sit over a modal (a right-click inside it), never the
	// reverse.
	menu  *menu
	modal modal
	// compl is the editor's completion popup (complete.go), nil when
	// closed; complSt its bookkeeping while the schema loads.
	compl   *complPopup
	complSt complState

	// ws is the database side: the active connection and its catalog, the
	// run slot (one run at a time), the pinned session, connects, history,
	// and the last statement, error, result and plan. The TUI reads it for
	// drawing and calls it to start work; see package workspace.
	ws *workspace.Workspace

	// tabs are the query tabs (tabs.go); tabs[curTab] is the one on screen,
	// whose workspace and widgets are the fields above (m.ws, m.editor, …).
	// nextTabKey numbers new tabs for tagging their events.
	tabs       []*queryTab
	curTab     int
	nextTabKey int
	// groups are the query tabs' groups (tabgroups.go), in the order they
	// were made; which tabs are in each is resolved, never stored on a tab.
	groups []*tabGroup
	// noAutoGroup is the connections the user ungrouped: autoGroupTabs
	// makes no group for them (or their databases). Saved with the layout.
	noAutoGroup map[string]bool
	// savedLayoutTabs / savedActiveTab / savedLayoutGroups are the tabs and
	// groups the last run saved, held from restoreLayout until New can
	// rebuild them (restoreTabs, restoreGroups).
	savedLayoutTabs   []userdata.LayoutTab
	savedActiveTab    int
	savedLayoutGroups []userdata.LayoutTabGroup
	// connTestSeq numbers connection-form tests across forms (connform.go)
	connTestSeq int
	// pgDockerBusy is the PostgreSQL major a "Postgres in Docker" start is
	// bringing up, "" when none is (pgdocker.go): one at a time.
	pgDockerBusy string
	// The running dump (dump.go): its connection ("" when none — one at a
	// time), its cancel, and a channel closed once it has ended and
	// cleaned up. dumpSeq numbers the form's Dump presses; dumpLastDir is
	// where the last dump went, for the next form's suggestion.
	dumpBusy    string
	dumpCancel  context.CancelFunc
	dumpWait    chan struct{}
	dumpSeq     int
	dumpLastDir string

	// The jobs engine (jobs.go): the session's pipeline and job runs, from
	// the Ctrl+J browser (pipes.go) and a script's s.RunJob, beside the
	// query tabs' runs and never in a tab's run slot. jobPump carries its
	// events to Update without ever blocking it. liveRuns is what runs now,
	// newest first, kept from the events so the status bar draws without
	// asking the engine; runFrom is the query tab each run was started from
	// (where its preview rows land), runNames each run's name (its log
	// lines' prefix). jobTicking / jobTickSeq / jobTicks drive the 1s
	// refresh of elapsed times; jobsNote is what settling old records at
	// start found, for the startup log.
	jobs       *jobs.Engine
	jobPump    *jobPump
	liveRuns   []jobs.Run
	runFrom    map[string]int
	runNames   map[string]string
	jobTicking bool
	jobTickSeq int
	jobTicks   int
	jobsNote   string
	// pluginsNote is what loading the user's plugin files at start had to
	// say (a line per file that did not load), logged with jobsNote
	pluginsNote string
	// runsDir is where the engine writes its records ("" in memory only,
	// under Options.NoPersist)
	runsDir string

	resTab  resultsTab // which tab the results pane shows: the grid or the plan
	resZoom bool       // the results pane has the whole centre column (z)

	// The results pane per connection (resulttabs.go). planFor is the
	// connection m.planv and m.resTab belong to; plans parks the other
	// connections' plan views. gridConn and gridFor are the connection
	// and result-tab ID m.grid shows (gridFor 0: no tab), and rgrids parks
	// the grids of the other result tabs, by connection then ID. All four
	// are the query tab's, swapped with it in park / load.
	planFor  string
	plans    map[string]connPane
	gridConn string
	gridFor  int
	rgrids   map[string]map[int]*grid
	// parkedSorts are off-loop sorts a grid asked for and was parked
	// before Update's tail could start them (parkGrid, gridCmds)
	parkedSorts []tea.Cmd
	// colIns is where the last column taken from the sidebar went in the
	// editor (insertColumn)
	colIns colInsert
	// describing says that the schema is being read for a result's keys, or
	// for the columns of a table open in the sidebar
	// (describe.go)
	describing bool

	// sizes the user can change by dragging a pane border
	sideW  int
	chatW  int
	logH   int
	edFrac float64 // the editor's share of the centre column above the log

	// The sidebar folds away (^B, or the ‹ / › tabs), as dbc web's Ctrl+B
	// does: the work column takes its width. What the user chose is kept
	// apart for a roomy window and a narrow one (roomyWidth), each as the
	// departure from how that size starts: a roomy one with the sidebar, a
	// narrow one without it (N-374). So folding it at 80 columns leaves a
	// wide window as it was, and showing it there holds for the next narrow
	// one. See sideFolded and foldSide.
	sideHidden bool // roomy: folded away
	sideShown  bool // narrow: brought back
	// and the log folds to a line, by the same rule for a tall window and a
	// short one (logfold.go)
	logHidden bool // tall: folded
	logShown  bool // short: opened
	// layoutFile is where the pane sizes and the fold persist ("" under
	// Options.NoPersist); see restoreLayout.
	layoutFile string

	drag  dragState
	click clickState
	hover hoverState

	startCur int // the cursor in the ways to start (firstrun.go)

	status string // left half of the status bar

	// schemaPicks is the schema pick last made on each connection (derived
	// ones included): a switch back to a database, or the next start of
	// dbc, reopens the schema the user was in. See navigator.go.
	schemaPicks map[string]workspace.SchemaPick
	// connFailed is the connections whose last try failed, by the name of
	// their row in the list, which wears a ✖ for it (runnote.go).
	// replaying: a tab's queued events are being drawn on its return.
	connFailed map[string]bool
	replaying  bool
	// picksFile is where schemaPicks persist ("" under Options.NoPersist:
	// they then last only for the run).
	picksFile string
	// schemaLoading names the schema pick in flight ("" when none), for the
	// schema row's "loading…" until its tables land.
	schemaLoading string

	// consoleDir is where the per-database SQL consoles live ("" under
	// Options.NoPersist: the editor then keeps one buffer that is never
	// swapped or saved). console is the file of the one in the editor now,
	// "" before any; consoleDB and consoleName say which it is, and
	// consoleText is its text as last loaded or saved, so an unchanged
	// console is not written back. lastConsole is the console last open on
	// each database this run, which a switch back reopens. consoleViews
	// parks each console left this run (by file) with its caret, scroll
	// and undo, for the switch back. See console.go.
	consoleDir   string
	console      string
	consoleDB    userdata.ConsoleDB
	consoleName  string
	consoleText  string
	lastConsole  map[userdata.ConsoleDB]string
	consoleViews map[string]editorView

	// send delivers a message to the running program from outside a Cmd —
	// the script engine's show/print callbacks, which fire mid-run. Run
	// installs Program.Send; tests install a recorder.
	send func(tea.Msg)
	// post is send without waiting for the event loop to take the message
	// (sendLater, a goroutine around send): a script's print wake-up
	// (prints.go). Tests, which drive the model synchronously, make it a
	// plain send.
	post func(tea.Msg)

	// cats is everything about the host this may be running inside.
	cats catsState

	aiAgent ai.Agent // the configured assistant backend
	quit    bool
	// autosave is the editors' save-on-pause bookkeeping (autosave.go)
	autosave autosaveState
}

// focusID is which pane has the keyboard.
type focusID int

const (
	focusEditor focusID = iota
	focusGrid
	focusConns
	focusTables
	focusLog
	focusChat
)

// Tab cycles through the panes in this order; the chat joins only while its
// pane is open.
var focusOrder = []focusID{focusEditor, focusGrid, focusConns, focusTables, focusLog, focusChat}

// Options configure New beyond what the config holds.
type Options struct {
	// NoPersist keeps the history, consoles and conversations off disk —
	// tests, which must not read or clobber the developer's real
	// ~/.config/dbc.
	NoPersist bool
}

// New builds the model. It does no IO beyond reading the history and saved
// buffer; connecting happens in Init's command.
func New(cfg *config.Config, mgr *db.Manager, opt Options) *Model {
	m := &Model{
		cfg: cfg, mgr: mgr,
		st:     newStyles(theme.Default()),
		editor: newEditor(false),
		grid:   newGrid(),
		planv:  newPlanView(),
		conns:  newList(),
		tables: newList(),
		sideW:  26,
		logH:   7,
		edFrac: 0.35,
		send:   func(tea.Msg) {},
		prints: &printQueue{},

		schemaPicks: map[string]workspace.SchemaPick{},
	}
	m.post = m.sendLater
	m.chat = newChatPane()
	m.editor.sqlMode = true
	m.editor.placeholder = "Type SQL here, then Ctrl+R (or ▶ Run) to run it…"
	m.aiAgent, _ = ai.AgentByID(cfg.AIAgent)

	hist := userdata.LoadHistory("")
	m.saved = config.OpenSaved("")
	m.snips = userdata.OpenSnippets("")
	if !opt.NoPersist {
		m.saved = config.OpenSaved(config.SavedFile())
		m.snips = userdata.OpenSnippets(userdata.SnippetsFile())
		hist = userdata.LoadHistory(userdata.HistoryFile())
		m.chat.dir = userdata.ChatsDir()
		m.loadPicks(userdata.PicksFile())
		m.layoutFile = userdata.LayoutFile()
		m.restoreLayout(userdata.LoadLayout(m.layoutFile))
	}
	// the jobs engine first: every tab's workspace hands it a script's
	// s.RunJob (newWorkspace)
	m.initJobs(opt.NoPersist)
	// the first query tab is the workspace and widgets built here; see
	// newWorkspace for the sink and the catalog choice
	m.initTabs()
	m.ws = m.newWorkspace(m.active().key, hist)
	m.refreshConns()

	// The editor opens on the console of the connection about to be
	// connected (console.go), so the first connect — landing on that same
	// database — has nothing to swap.
	saved := ""
	if !opt.NoPersist {
		m.consoleDir = userdata.ConsolesDir()
		saved = m.openConsole(m.ws.Active(), userdata.BufferFile())
	}
	switch {
	case strings.TrimSpace(saved) != "":
		// the scratchpad from last time beats the demo sample
		m.editor.SetText(saved)
	case cfg.Demo:
		m.editor.SetText(workspace.SampleSQL)
	}
	m.restoreTabs(m.savedLayoutTabs, m.savedActiveTab)
	m.restoreGroups(m.savedLayoutGroups)

	m.startupLog()
	m.setStatus("ready")
	return m
}

// loadPicks makes path where schema picks persist, and takes the picks saved
// there as the ones last made (see schemaPicks).
func (m *Model) loadPicks(path string) {
	m.picksFile = path
	for conn, p := range userdata.LoadPicks(path) {
		m.schemaPicks[conn] = workspace.SchemaPick{Name: p.Name, All: p.All}
	}
}

// startupLog writes what a new user needs to know once: where the config
// came from, the demo connections, and the keys.
func (m *Model) startupLog() {
	if m.cfg.Demo {
		names := make([]string, 0, len(m.cfg.Connections))
		for _, c := range m.cfg.Connections {
			n := c.Name
			if c.Name == m.ws.Active() {
				n += " (active)"
			}
			names = append(names, n)
		}
		m.logf(logInfo, "no config found — using the built-in demo connections: %s (see dbc.example.toml)",
			strings.Join(names, ", "))
		m.log(logAccent, "press Ctrl+R or click ▶ Run to run the query")
	} else if m.cfg.Path != "" {
		m.logf(logInfo, "loaded config from %s", m.cfg.Path)
	}
	m.log(logMuted, "keys: ^R run · ^⇧R/⌥R run all · ^X explain · ⌥X explain analyze · ^K stop · ⌥⇧F format · ⌥S snippets (name+Tab expands) · ^A assistant · ^E export · ^P history · ^O scripts · ^J pipelines & jobs · ⌥J runs · "+
		"^Space suggest · F12/⇧F12/F2 definition/uses/rename · ⌥T/⌥W/⌥1…9 tabs · ⌥G tab groups · ⌥N/⌥C new/next console · ^T tables · ^L conns · ^B sidebar · F1 keys · x/r disconnect/refresh · a/e add/edit connection · d/s database/schema · Tab focus · y/Y/c copy · t transpose · Enter inspect · -/+ hide/show column · { } P S x result tabs · ^Q quit")
	m.log(logMuted, "mouse: click to focus · drag to select · right-click for menus · "+
		"drag borders to resize · hold Shift (⌥ on macOS) to select terminal text")
	for _, w := range m.cfg.Warnings {
		m.log(logWarn, w)
	}
	if m.pluginsNote != "" {
		m.log(logWarn, m.pluginsNote)
	}
	if m.jobsNote != "" {
		m.log(logMuted, m.jobsNote)
	}
}

// Init starts the first connect, which also fills the tables sidebar.
func (m *Model) Init() tea.Cmd {
	// a restored tab connects to the connection it was saved on (lazy, see
	// restoreTabs); otherwise the workspace's default
	conn := m.ws.Active()
	if t := m.active(); t.lazy != "" {
		conn, t.lazy = t.lazy, ""
	}
	return tea.Batch(m.connectCmd(conn), m.catsInit())
}

// Run builds the model and runs the program until the user quits.
func Run(cfg *config.Config, mgr *db.Manager) error {
	catsThemeAtStartup() // before New, so the first frame is already in the host's colors
	// Query tabs each pin a session, and a pipeline run holds a reader and
	// a writer per running fragment (three on Postgres's direct path), so
	// the in-memory SQLite demo's default cap of 3 would make a job's
	// fan-out on it wait on itself. dbc web raises it for its tabs the
	// same way (web.memPoolTabs).
	mgr.SetMemoryPool(memPool)
	m := New(cfg, mgr, Options{})
	if p, ok := catsStartupPalette(); ok {
		m.st = newStyles(p)
		m.st.lowColor = m.lowColor
		m.refreshConns() // its rows hold their colours (care.go)
	}
	p := tea.NewProgram(m)
	m.send = p.Send
	// the MySQL driver's own log lines would draw over the screen; they
	// go to the log pane instead (see db.SetDriverLog)
	db.SetDriverLog(lineWriter(func(line string) { m.send(driverLogMsg(line)) }))
	defer db.SetDriverLog(nil)
	// SIGHUP — the terminal window closed, an ssh session dropped — would
	// end the process where it stood, with whatever was typed since the
	// last save (autosave.go). Bubble Tea handles SIGINT and SIGTERM only,
	// so dbc takes this one: the model saves everything, then quits by the
	// usual path. The goroutine ends with the program.
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	done := make(chan struct{})
	go func() {
		select {
		case <-hup:
			p.Send(hangupMsg{})
		case <-done:
		}
	}()
	_, err := p.Run()
	signal.Stop(hup)
	close(done)

	// Save first, stop second: shutdown can wait up to 30s for a job to
	// roll back (stopJobsForQuit), with the terminal already restored, and
	// a second ^C in that wait would kill dbc with nothing saved yet.
	for _, werr := range m.saveAll() {
		fmt.Fprintf(os.Stderr, "could not save the editor buffer: %v\n", werr)
	}
	m.shutdown()
	return err
}

// memPool is the in-memory SQLite demo's connection cap in the TUI: the
// anchor, a session per query tab (at most maxTabs), and room for a job's
// readers and writers. See Run.
const memPool = 16

// driverLogMsg is one line a database driver logged (db.SetDriverLog).
type driverLogMsg string

// lineWriter is an io.Writer that hands each complete line written to it
// to emit, without its newline. The driver's logger writes one whole line
// per call; a write without a trailing newline is taken as a line too,
// rather than held back for a newline that may never come.
type lineWriter func(string)

func (f lineWriter) Write(p []byte) (int, error) {
	for _, line := range strings.Split(strings.TrimRight(string(p), "\n"), "\n") {
		if line != "" {
			f(line)
		}
	}
	return len(p), nil
}

// shutdown releases everything the session holds, in the order that keeps
// each step from blocking on the next: stop the run, hand the pane back to
// cats, save and stop the assistant, then release the pinned connection. A
// connect still dialing is abandoned with the run.
func (m *Model) shutdown() {
	for _, ws := range m.tabWorkspaces() {
		ws.Stop() // the run and any connect still dialing, in every tab
	}
	m.catsClose()
	m.stopDumpForQuit()
	m.stopJobsForQuit()
	m.chatSave() // before close: quitting must not discard the conversation
	m.chat.close()
	for _, ws := range m.tabWorkspaces() {
		ws.Close() // releases each tab's pinned connection
	}
}

// ---------------------------------------------------------------------------
// Update
// ---------------------------------------------------------------------------

// Update routes one message.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// scripts' printed lines first, whatever the message: what a script
	// printed before this message was sent belongs above it (prints.go)
	m.drainPrints()
	cmd := m.route(msg)
	// A live snippet follows the buffer whatever changed it — a key, a
	// paste, a completion's pick, a click away (snippets.go) — so it is
	// brought in step once here, after any message, not at each of them.
	m.editor.snipSync()
	// Tab groups are contiguous because the strip itself is reordered
	// (tabgroups.go). Any message can change a tab's group — a connect
	// landing on a grouped connection, a menu row, a close — so the pass
	// runs once here rather than at each of them; it returns at once when
	// there are no groups. Before it, the automatic connection groups are
	// brought in step with where the tabs now are, so a tab that just
	// landed on a new connection is grouped and gathered on this message.
	m.autoGroupTabs()
	m.arrangeTabs()
	if m.quit {
		return m, tea.Quit
	}
	// any message may have edited the editor on screen — a key, a paste,
	// a pick, a format — so the autosave looks once here, after all of them
	return m, tea.Batch(cmd, m.noteEdits(), m.gridCmds())
}

// gridCmds starts the sorts the grids asked for during this message, and the
// adding up of a range that is another one now (grid.addUp), and has a new
// result described (describe) and the sidebar's open tables read (openCols): a
// sort of a large result runs off the loop (grid.applySort), and a grid,
// which has no way to return a command from a header click or from
// syncResults, leaves it here. A grid parked before Update got here left
// its sort in m.parkedSorts (parkGrid).
func (m *Model) gridCmds() tea.Cmd {
	cmds := m.parkedSorts
	m.parkedSorts = nil
	if m.grid != nil {
		if c := m.grid.takeSort(); c != nil {
			cmds = append(cmds, c)
		}
		if c := m.grid.addUp(); c != nil {
			cmds = append(cmds, c)
		}
		if c := m.describe(); c != nil {
			cmds = append(cmds, c)
		}
		if c := m.openCols(); c != nil {
			cmds = append(cmds, c)
		}
	}
	if len(cmds) == 0 {
		return nil
	}
	return tea.Batch(cmds...)
}

func (m *Model) route(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.ColorProfileMsg:
		// fewer than 256 colours (or NO_COLOR): selections in reverse video
		// (styles.picked), since a background alone may not survive the
		// downsampling (N-294)
		m.lowColor = msg.Profile < colorprofile.ANSI256
		m.st.lowColor = m.lowColor
		return nil
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.leaveFolded() // a narrower window may have folded the sidebar
		m.menu = nil    // a menu placed for the old size may now be off screen
		m.compl = nil
		return nil
	case tea.KeyPressMsg:
		return m.key(msg)
	case tea.MouseClickMsg:
		return m.mouseClick(msg)
	case tea.MouseReleaseMsg:
		return m.mouseRelease(msg)
	case tea.MouseMotionMsg:
		return m.mouseMotion(msg)
	case tea.MouseWheelMsg:
		return m.mouseWheel(msg)
	case tea.PasteMsg:
		return m.paste(msg.Content)
	case tea.BlurMsg:
		m.hover = hoverState{}
		return nil
	case autosaveMsg:
		return m.autosaveDue()
	case hangupMsg:
		return m.hangup()
	case tabMsg:
		// a workspace's event, tagged with the tab that started it: drawn
		// now if that tab is on screen, kept for its activation if not
		return m.routeTab(msg)

	// the workspace's events: a Job's outcome, already landed, or a
	// script's mid-run output from the sink
	case *workspace.Connected:
		return m.connected(msg)
	case *workspace.CatalogLoaded:
		return m.catalogLoaded(msg)
	case *workspace.SchemaLoaded:
		return m.schemaLoaded(msg)
	case *workspace.RowCounts:
		return m.rowCountsLanded(msg)
	case *workspace.RoutinesLoaded:
		return m.routinesLanded(msg)
	case *workspace.ViewDDL:
		return m.viewDDLLanded(msg)
	case *workspace.RoutineDDL:
		return m.ddlLanded(msg)
	case *workspace.SessionReleased:
		return m.sessionReleased(msg)
	case *workspace.RunDone:
		return m.runDone(msg)
	case *workspace.ExplainDone:
		return m.explainDone(msg)
	case *workspace.ScriptShow:
		// already in the result set of the connection the script started
		// on; drawn only while that is the one on screen
		if msg.Conn == m.ws.Active() {
			m.showResult(msg.Result)
		}
		return nil
	case *workspace.ScriptPrint:
		// a print delivered as a message of its own (the sink queues them
		// instead: prints.go)
		m.logTo(msg.Conn, logInfo, msg.Text)
		return nil
	case printsMsg:
		return nil // Update has drained the queue already
	case complLoadedMsg:
		return m.complLoaded(msg)
	case tickMsg:
		return m.tick(msg)
	case clipDoneMsg:
		return m.clipDone(msg)
	case exportDoneMsg:
		return m.exportDone(msg)
	case sortDoneMsg:
		// to the grid that asked, shown or parked: it keeps the answer
		// only if it is still the sort it wants
		msg.g.sorted(msg)
		return nil
	case describedMsg:
		m.describing = false // and gridCmds describes the result again
		return nil
	case totalsMsg:
		msg.g.added(msg)
		return nil
	case clipReadMsg:
		return m.pasteRead(msg)
	case tea.ClipboardMsg:
		return m.clipboardReply(msg)
	case driverLogMsg:
		m.log(logMuted, string(msg))
		return nil
	case erdMsg:
		return m.erdDone(msg)
	case chatEventMsg:
		return m.chatEvent(msg)
	case chatModelSetMsg:
		return m.chatModelSet(msg)
	case chatEffortSetMsg:
		return m.chatEffortSet(msg)
	case chatSchemaMsg:
		return m.chatSchema(msg)
	case chatSignInCodeMsg:
		return m.chatSignInCode(msg)
	case chatSignInDoneMsg:
		return m.chatSignInDone(msg)
	case catsMsg:
		return m.catsHandle(msg)
	case connTestMsg:
		return m.connTestDone(msg)
	case pgDockerListMsg:
		return m.pgDockerMenu(msg)
	case pgDockerProgressMsg:
		m.log(logInfo, string(msg))
		return nil
	case pgDockerStartedMsg:
		return m.pgDockerStarted(msg)
	case pgDockerStoppedMsg:
		return m.pgDockerStopped(msg)
	case dumpPreparedMsg:
		return m.dumpPrepared(msg)
	case dumpLineMsg:
		m.dumpLine(msg)
		return nil
	case dumpDoneMsg:
		m.dumpDone(msg)
		return nil
	case scriptEditedMsg:
		return m.scriptEdited(msg)
	case specEditedMsg:
		return m.specEdited(msg)
	case jobMsg:
		return m.jobEvent(msg.ev)
	case jobTickMsg:
		return m.jobTick(msg)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Keys
// ---------------------------------------------------------------------------

// key routes a key press: overlays first, then the app's chords, then the
// focused pane.
func (m *Model) key(k tea.KeyPressMsg) tea.Cmd {
	s := k.String()

	// A ⌘ chord from the cats host is answered on every path, modal or not.
	if cmd, ok := m.metaAccel(k); ok {
		return cmd
	}

	if m.menu != nil {
		return m.menuKey(k)
	}
	if m.modal != nil {
		switch s {
		case "ctrl+c":
			return m.interrupt()
		case "ctrl+q":
			return m.quitCmd()
		}
		md := m.modal
		cmd, closed := md.key(m, k)
		// only the modal that closed is dropped: one that hands over to
		// another (the scripts browser's rename prompt reopening the
		// browser) has already put its successor in m.modal
		if closed && m.modal == md {
			m.modal = nil
		}
		return cmd
	}

	// a snippet's name before the caret, or a live snippet's stops, take
	// Tab ahead of the popup and the focus cycle (snippets.go says when)
	// a find line being typed in takes its keys ahead of the snippet,
	// completion and app chords; findLineKey passes on the chords it has
	// no use for (Ctrl+R still runs, Ctrl+Q still quits)
	if f := m.findEditingLine(); f != nil && findLineKey(k) {
		return m.findKey(f, k)
	}

	if cmd, used := m.snippetKey(k); used {
		return cmd
	}

	// the completion popup sits on the editor: its keys come before the
	// app's chords (Tab picks rather than moving focus), the rest go on
	if m.complLive() != nil {
		if cmd, used := m.complKey(k); used {
			return cmd
		}
	}

	// ? is a typed character in the editor and the assistant's input, so it
	// opens the keys only where nothing takes text (F1 works anywhere)
	text := s == "?" && (m.focus == focusEditor || m.focus == focusChat || m.findEditing())
	if id := commands.For(commands.TUI, commands.Anywhere, s); id != "" && !text {
		if cmd, used := m.give(id); used {
			return cmd
		}
	}

	// the keys that are no command: suggestions, only where there is an
	// editor to suggest in, and moving about
	switch s {
	case "ctrl+space":
		if m.focus == focusEditor {
			return m.openCompletion(true)
		}
	case "ctrl+c":
		return m.interrupt()
	case "alt+1", "alt+2", "alt+3", "alt+4", "alt+5", "alt+6", "alt+7", "alt+8", "alt+9":
		if i := int(s[len(s)-1] - '1'); i < len(m.tabs) {
			return m.activate(i)
		}
		return nil
	case "tab":
		m.cycleFocus(1)
		return nil
	case "shift+tab":
		m.cycleFocus(-1)
		return nil
	}

	switch m.focus {
	case focusEditor:
		if cmd, used := m.symbolKey(k); used { // F12, Shift+F12, F2, Esc (symbol.go)
			return cmd
		}
		ver := m.editor.version
		m.editor.HandleKey(k)
		m.drag.follow = true
		return m.complAfterKey(k, ver)
	case focusGrid:
		if k.String() == "z" {
			m.resZoom = !m.resZoom
			return nil
		}
		if m.resTab == tabPlan && m.planv.plan != nil {
			return m.planKey(k)
		}
		if cmd, ok := m.starterKey(k); ok {
			return cmd
		}
		if m.findPaneKey(findGrid, k) {
			return nil
		}
		return m.gridKey(k)
	case focusConns:
		switch k.String() {
		case "x":
			// below the list's cursor row, where a confirm menu stays in view
			return m.disconnect(m.conns.view.X+2, m.conns.view.Y+m.conns.cur-m.conns.top+1)
		case "r":
			// the sidebar's connection, not the row under the cursor: as
			// x, it acts on what the tab is on (Workspace.Refresh)
			return m.refreshCatalog()
		}
		if m.connKey(k) { // a add, + add menu, e edit (connform.go)
			return nil
		}
		return m.listKey(m.conns, k, m.connPicked)
	case focusTables:
		// the filter line, while it is typed in, takes the letters below
		// as text (tablefind.go)
		if m.findEditing() {
			return m.tableFindKey(k)
		}
		// c ("Show columns"), e (diagram it), d (database), s (schema),
		// # (row counts), D (a view's DDL) and t, v, f (fold the Tables,
		// Views and Routines sections, sections.go) are the tables list's
		// letter keys: the list's own keys are movement and Enter, so they
		// shadow nothing
		switch k.String() {
		case "/":
			m.openTableFind()
			return nil
		case "esc":
			if m.tfind.active() {
				m.clearTableFind()
				return nil
			}
		case "right":
			return m.openRow()
		case "left":
			return m.foldRow()
		case "#":
			return m.toggleRowCounts()
		case "f":
			return m.toggleRoutines()
		case "t":
			return m.toggleSection(workspace.SectionTables)
		case "v":
			return m.toggleSection(workspace.SectionViews)
		case "D":
			return m.viewDDLPicked()
		case "c":
			return m.tableColumns()
		case "e":
			return m.tableDiagram()
		case "d":
			m.openDatabasePicker()
			return nil
		case "s":
			m.openSchemaPicker()
			return nil
		}
		return m.listKey(m.tables, k, m.tablePicked)
	case focusLog:
		if m.findPaneKey(findLog, k) {
			return nil
		}
		return m.logKeyPress(k)
	case focusChat:
		return m.chatKey(k)
	}
	return nil
}

// gridKey handles the results grid's own keys: the copy keys, inspect, the
// context menu, and column width and visibility, then movement.
func (m *Model) gridKey(k tea.KeyPressMsg) tea.Cmd {
	switch k.String() {
	case "<":
		m.grid.Resize(m.grid.cur.col, -2)
		return nil
	case ">":
		m.grid.Resize(m.grid.cur.col, 2)
		return nil
	case "=":
		m.grid.Fit(m.grid.cur.col)
		return nil
	case "-":
		m.hideColumns()
		return nil
	case "+":
		m.showAllColumns()
		return nil
	case "f":
		return m.openFilter()
	case "y":
		return m.copyGrid(copyText, false)
	case "Y":
		return m.copyRow(copyText)
	case "t":
		return m.transposeGrid()
	case "o", "s":
		// sort by the cursor's column: ascending, descending, off — a
		// header click from the keyboard (N-292). s is dbc web's key for it;
		// here it used to share the result, as S does, so a missed Shift
		// could send rows to the assistant (N-352)
		m.sortByCursor()
		return nil
	case "c", "menu":
		x, y := m.grid.cursorScreen()
		m.openGridMenu(x, y+1) // just below the cell, so it stays visible
		return nil
	case "enter":
		m.openInspect()
		return nil
	case "d":
		return m.followRef()
	case "[":
		return m.stepScriptResult(-1)
	case "]":
		return m.stepScriptResult(1)
	case "{", "}", "P", "r", "S", "x":
		cmd, _ := m.resultTabKey(k)
		return cmd
	case "p":
		if m.planv.plan == nil {
			m.log(logWarn, "no plan yet — Ctrl+X explains the statement under the caret")
			return nil
		}
		m.resTab = tabPlan
		return nil
	}
	if !m.grid.HandleKey(k) && k.String() == "esc" {
		// Esc lets go of a selection first, then of the filter, then of the
		// note over the grid
		if m.grid.filter.On() {
			m.clearFilter()
			return nil
		}
		m.dismissFailure()
	}
	return nil
}

// hideColumns hides the columns of the range selection, or the cursor's
// column, and says what it did — a column vanishing without a word would
// read as a rendering bug.
func (m *Model) hideColumns() {
	g := m.grid
	if g.Cols() == 0 {
		m.log(logWarn, noResult)
		return
	}
	_, c0, _, c1 := g.bounds()
	what := g.colName(c0)
	if c1 > c0 {
		what = plural(c1-c0+1, "column")
	}
	if g.Hide(c0, c1) == 0 {
		m.log(logWarn, "can't hide every column — show some first (+), or narrow the range")
		return
	}
	m.logf(logInfo, "hid %s — + or the right-click menu shows it again; copies leave hidden columns out", what)
}

// showAllColumns brings back every hidden column.
func (m *Model) showAllColumns() {
	if n := m.grid.ShowAll(); n > 0 {
		m.logf(logInfo, "showing %s again", plural(n, "hidden column"))
		return
	}
	m.log(logInfo, "no columns are hidden")
}

// cycleFocus moves the keyboard to the next pane in focusOrder, skipping the
// chat while its pane is closed and the sidebar while it is hidden.
func (m *Model) cycleFocus(d int) {
	cur := 0
	for i, f := range focusOrder {
		if f == m.focus {
			cur = i
		}
	}
	for range focusOrder {
		cur = (cur + d + len(focusOrder)) % len(focusOrder)
		f := focusOrder[cur]
		if f == focusChat && !m.chat.open {
			continue
		}
		if (f == focusConns || f == focusTables) && m.lay.conns.Empty() {
			continue
		}
		if f == focusLog && m.lay.logR.Empty() { // folded, or no room for it
			continue
		}
		m.focus = f
		return
	}
}

// paste inserts pasted text into whatever text field has the keyboard.
func (m *Model) paste(s string) tea.Cmd {
	switch {
	case m.modal != nil:
		m.modal.paste(m, s)
	case m.focus == focusChat:
		m.chat.input.Insert(s)
	case m.findEditing():
		m.tableFindPaste(s)
	case m.findEditingLine() != nil:
		m.findPaste(m.findEditingLine(), s)
	case m.focus == focusEditor:
		m.editor.Insert(s)
		m.drag.follow = true
		m.compl = nil // its word and range are not the buffer's any more
	}
	return nil
}

// interrupt is Ctrl+C: stop what is running — a query, or the assistant's
// answer — and quit only when nothing is. psql muscle memory expects Ctrl+C
// to cancel, and losing the session to it would be a nasty surprise.
func (m *Model) interrupt() tea.Cmd {
	if m.ws.Busy() {
		return m.cancelRun()
	}
	if m.cancelConnect() {
		return nil // a connect in flight is "something running": stop it, don't quit
	}
	if m.chat.busy() {
		m.chatStop()
		return nil
	}
	// a query left running in another tab is something running too: Ctrl+C
	// is the gentle key, so it says where rather than quitting over it
	// (Ctrl+Q still quits, stopping every tab's run)
	for i, t := range m.tabs {
		if i != m.curTab && t.ws != nil && t.ws.Busy() {
			m.logf(logWarn, "%s is still running a query — ⌥%d goes there; ^Q quits anyway", t.title, i+1)
			return nil
		}
	}
	// so is a pipeline or job: quitting would stop it half-way (it rolls
	// back), which Ctrl+C, the gentle key, does not do on its own
	if len(m.liveRuns) > 0 {
		m.logf(logWarn, "%s still running — ⌥J shows the runs, ^K in one stops it; ^Q quits anyway (and stops it)", m.runsGoingWord())
		return nil
	}
	return m.quitCmd()
}

// quitCmd ends the program — first asking, when a tab's session may hold
// an open transaction, since quitting rolls it back (N-257). Ctrl+C on an
// idle editor is the psql habit for clearing a line, and it used to exit
// at once and roll back every tab's BEGIN … with it. The menu's cursor
// opens on Keep working, so Enter is the safe answer; ^Q or ^C again quits,
// for the user who meant it.
func (m *Model) quitCmd() tea.Cmd {
	if open := m.openTransactions(); len(open) > 0 {
		x, y := m.lay.editor.X+2, m.lay.editor.Y+1
		m.openMenu(x, y, []menuItem{
			heading("quit? " + strings.Join(open, "; ")),
			{label: "Keep working", act: func(*Model) tea.Cmd { return nil }},
			{label: "Quit anyway", key: menuKeyOf("quit"), act: func(m *Model) tea.Cmd { return m.quitNow() }},
		})
		again := func(m *Model) tea.Cmd { return m.quitNow() }
		m.menu.keys = map[string]func(*Model) tea.Cmd{"ctrl+q": again, "ctrl+c": again}
		return nil
	}
	return m.quitNow()
}

// quitNow cancels anything in flight and ends the program, asking nothing:
// the confirmed quit, and SIGHUP's (the terminal is gone).
func (m *Model) quitNow() tea.Cmd {
	for _, ws := range m.tabWorkspaces() {
		ws.Stop()
	}
	m.quit = true
	return nil
}

// openTransactions says of each tab whose session holds something what a
// quit does to it ("Query 2 on prod has an open transaction — quitting
// rolls it back"). A busy tab is left out: a quit stops its run anyway.
func (m *Model) openTransactions() []string {
	var out []string
	for i, t := range m.tabs {
		ws := t.ws
		if i == m.curTab {
			ws = m.ws
		}
		if ws == nil || ws.Busy() {
			continue
		}
		if conn, h := ws.Held(); h.Any() {
			out = append(out, t.title+" on "+conn+" "+h.What()+" — quitting "+h.Loss())
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// Status and log
// ---------------------------------------------------------------------------

// setStatus sets the left half of the status bar; the active connection is
// always drawn in front of it.
func (m *Model) setStatus(text string) { m.status = text }

// tell is for the outcome of something done that leaves no other mark on the
// screen: a copy, a file saved, and why one failed. text goes to the log, and
// short to the status bar, since the log may be folded; an error's text goes to
// both. A running query keeps the bar: its status is written once, when it
// starts, and is what Ctrl+K is read from. dbc web's is dbc.tell.
func (m *Model) tell(kind logKind, short, text string) {
	m.log(kind, text)
	if m.ws.Busy() {
		return
	}
	if kind == logErr { // drawn as one (drawStatus)
		short = "error: " + text
	}
	m.setStatus(short)
}

// log appends a line to the log of the connection on screen (logs.go).
func (m *Model) log(kind logKind, text string) {
	m.syncLog()
	m.logp.add(kind, text)
}

// logf is log with formatting.
func (m *Model) logf(kind logKind, format string, args ...any) {
	m.log(kind, fmt.Sprintf(format, args...))
}
