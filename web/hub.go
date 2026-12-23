package web

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rohanthewiz/rweb"

	"github.com/rohanthewiz/dbc/commands"
	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/workspace"
)

// A browser tab is a WINDOW holding one or more QUERY TABS. Each query tab
// is a workspace: its own workspace.Workspace — active connection, pinned
// session, run slot, last result, plan — so a BEGIN in one query tab does
// not leak into another, exactly as two TUI windows behave. The window owns
// what there is one of per browser tab: the event stream, the assistant,
// and the idle clock.
//
//	window ─┬─ SSE stream (one EventSource)      events carry "ws": the query tab
//	        ├─ assistant (chat.go)               asks about the active query tab
//	        ├─ query tab 1 ── Workspace (session A)
//	        └─ query tab 2 ── Workspace (session B)
//
// WHY ONE STREAM PER WINDOW, NOT PER QUERY TAB: a browser allows about six
// HTTP/1.1 connections per host, and an EventSource holds one for good. A
// stream per query tab would let the seventh query tab — or three windows
// of three — starve every fetch the page makes. So every event goes out on
// the window's stream as {"type", "ws", "data"}, and the page routes it by
// ws: the active query tab draws it; a background one marks its tab busy or
// done and prefixes its log lines.
//
// A window's life:
//
//	POST /api/v1/ws        ──► a new window and its first query tab
//	POST /api/v1/ws {win}  ──► another query tab in that window
//	POST /api/v1/win/:id/tabs ──► the saved tabs it will show claimed, so
//	  no other window shows (and saves over) them — see claims.go
//	GET  /api/v1/win/:id/events ──► the window's stream attached
//	  commands (POST /api/v1/ws/:id/run, …/cancel) start Jobs; their events
//	  go out on the window's stream, tagged with the query tab
//	DELETE /api/v1/ws/:id  ──► a query tab closed: its session released
//	stream detached (browser tab closed, laptop asleep) ── idle clock starts
//	  a new stream within the grace period reattaches: same sessions, same
//	  open transactions (a reload keeps the ids in sessionStorage)
//	idle > releaseAfter (conn_idle_timeout) ──► every idle query tab's
//	  session released (transactions rolled back); the workspaces stay
//	  usable. A tab still running a statement waits for it to end; one
//	  released with state is told so when a page attaches (sayReleased).
//	  When the page SAID GOODBYE (POST …/release on pagehide) and no
//	  stream came back, its result tabs' rows go too (N-335)
//	idle > forgetAfter (a day) ──► the window and its query tabs forgotten;
//	  their ids now answer 404 and the page opens new ones
//
// Why a clock rather than closing on disconnect: EventSource drops and
// reconnects on its own — a flaky network, a sleeping laptop, a reload —
// and a transaction the user left open must survive that.
//
// WHY ROWS GO ONLY AFTER A GOODBYE: a window's result tabs hold up to
// result_tabs × max_rows rows per connection, and a cell has no size cap,
// so a browser tab closed for good would otherwise pin them for the whole
// day. But "no stream" alone does not mean "closed": a laptop asleep over
// lunch, or a tab Chrome discarded to save memory, sends nothing and comes
// back expecting its results. The goodbye is the one sign the page meant
// to go:
//
//	                          goodbye?   at releaseAfter        at forgetAfter
//	browser tab closed          yes      session + rows go      window goes
//	reload / bfcache return     yes      — (a stream is back within seconds)
//	laptop asleep, tab dropped  no       session goes, rows kept  window goes
//	by Chrome, network gone
//
// A page that does come back after its rows went ("reopen closed tab", a
// restored browser session) finds its result tabs, each marked released,
// and a rerun fills one again (workspace.ReleaseResults).

// forgetAfter is how long a window with no stream is kept at all.
const forgetAfter = 24 * time.Hour

// hub owns the open windows and their query tabs.
type hub struct {
	mu   sync.Mutex
	wins map[string]*window
	tabs map[string]*tab // every window's query tabs, by id

	// inUseMu orders the "inuse" snapshots (inuse.go); taken before mu,
	// never after it.
	inUseMu sync.Mutex

	// claims: saved tab key (web.bytdb) → the window showing it; see
	// claims.go. A window's claims stand only while it is live.
	claims     map[string]*window
	claimGrace time.Duration

	// tabMu has the saves and the closes of saved tabs take turns, and closed
	// is the keys of those closed, which a late save must not put back
	// (claims.go). tabMu is taken before mu, never after it.
	tabMu  sync.Mutex
	closed map[string]bool

	// newWorkspace builds a query tab's workspace, wired to send its mid-run
	// events (a script's output) to the window's stream.
	newWorkspace func(sink func(workspace.Event)) *workspace.Workspace
	// newChat builds a window's assistant (chat.go). It starts nothing: the
	// agent is spawned when the pane is first opened.
	newChat func(w *window) *assistant

	releaseAfter time.Duration // 0: never release an idle window's sessions
	forgetAfter  time.Duration
}

// window is one browser tab: its stream, its assistant, its idle clock.
type window struct {
	id string

	// sse is safe for concurrent sends, which matters: a window has many
	// senders — request handlers, each run's ticker, each Job's goroutine,
	// the assistant. (rweb before v0.1.32 raced on a per-client drop counter
	// here, and a per-window send mutex worked around it.) Each send is one
	// channel send per stream, so every stream still sees one order of events.
	sse *rweb.SSEHub

	chat *assistant // the assistant pane's conversation (chat.go)

	// reaper state, guarded by hub.mu
	idleSince time.Time // zero while a stream is attached
	released  bool      // the idle release has run since the last attach
	// goodbye: the page said goodbye (hub.release) and no stream has been
	// seen since — the idle release drops its result rows too (see WHY
	// ROWS GO ONLY AFTER A GOODBYE above). Kept apart from handedOff,
	// which the claims reset on a boot claim and read for another purpose
	// (a reload is not a copy); this one is reset only by a stream, the
	// sign that a page is really back.
	goodbye bool

	// claim state (claims.go). detached is when the last stream went away
	// (unix nanos; the window's birth before any did) — set from the SSE
	// hub's disconnect hook, under that hub's lock, hence atomic. handedOff,
	// guarded by hub.mu: the page said goodbye (pagehide), so its claims
	// are gone and a page booting on this window is its reload, not a copy.
	detached  atomic.Int64
	handedOff bool

	// log is the journal of the log lines sent on the stream (journal.go),
	// for a page that missed some: a dropped event, or a reload
	log journal
}

// tab is one query tab: a workspace and the page's views of it.
type tab struct {
	id  string
	win *window
	ws  *workspace.Workspace

	// the grid's cache of the result on screen and its sort order
	// (grid.go); its seq is the workspace's (LastResultSeq), so a copy can
	// tell it is still looking at the one the page drew
	viewMu sync.Mutex
	rv     resultView
	// ps is the Plan tab's plan and its "before", per connection (plan.go):
	// a plan belongs to the result set of the connection it was made on,
	// so switching the tab's connection shows that connection's plan.
	// planSeq numbers the plans across every connection (see planState).
	ps      map[string]planState
	planSeq int
	// visited are the connections the tab's workspace may hold results
	// for — every one it connected to or ran on — so a connection renamed
	// or removed in the browser can have its results moved or dropped
	// (moveResults): the workspace keeps them by name but does not list
	// its names. Guarded by viewMu.
	visited map[string]bool
	// released is the idle reaper's word on this tab (releaseIdle), kept
	// until a page attaches to say it to (sayReleased); "" when there is
	// none
	released atomic.Pointer[string]
	// dropped is its word on the tab's result rows, when they went with
	// the session (a window that said goodbye): said the same way
	dropped atomic.Pointer[string]
}

func newHub(newWS func(sink func(workspace.Event)) *workspace.Workspace, releaseAfter time.Duration) *hub {
	return &hub{
		wins: map[string]*window{}, tabs: map[string]*tab{}, newWorkspace: newWS,
		claims: map[string]*window{}, claimGrace: claimGrace, closed: map[string]bool{},
		releaseAfter: releaseAfter, forgetAfter: forgetAfter,
	}
}

// open makes a query tab: in window winID when it is given, else in a new
// window. The workspace does no IO yet: the page asks for a connect once
// the window's stream is attached, so that connect's events have somewhere
// to go.
func (h *hub) open(winID string) (*tab, error) {
	var w *window
	if winID != "" {
		var err error
		if w, err = h.window(winID); err != nil {
			return nil, err
		}
	} else {
		w = &window{id: newID(), idleSince: time.Now()}
		w.detached.Store(time.Now().UnixNano()) // claims.go: its grace runs from birth until a stream attaches
		w.sse = rweb.NewSSEHub(rweb.SSEHubOptions{
			// A run's events come in bursts (notes, then the outcome); 256
			// absorbs most bursts a browser tab could fall behind on.
			ChannelSize: 256,
			// A client whose channel is full is dropped at the FIRST event
			// it misses, not after 3 in a row: rweb resets that count on
			// any send that gets through, so one or two drops in a burst
			// (a script printing in a loop) were lost without a disconnect,
			// and the page never knew to resync — a lost "run" left its
			// tab busy for good (N-266). Dropped, the client's EventSource
			// reconnects (what it had queued is still written first), and
			// the page's reconnect resyncs its state and fetches the log
			// lines it missed from the window's journal (journal.go).
			MaxDropped: 1,
			// a comment line every 20 s keeps an idle stream from being cut
			// by anything in between, and lets a dead peer be noticed
			HeartbeatInterval: 20 * time.Second,
			// a detached stream starts the window's claim grace (claims.go)
			OnDisconnect: w.onDetach,
		})
		w.chat = h.newChat(w)
	}
	t := &tab{id: newID(), win: w}
	t.ws = h.newWorkspace(t.sink)
	h.mu.Lock()
	defer h.mu.Unlock()
	if winID != "" && h.wins[winID] != w {
		return nil, notFound("no window %q — it was forgotten meanwhile", winID)
	}
	h.wins[w.id] = w
	h.tabs[t.id] = t
	return t, nil
}

// get finds a query tab by id.
func (h *hub) get(id string) (*tab, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	t, ok := h.tabs[id]
	if !ok {
		return nil, notFound("no workspace %q — it was closed or dbc web restarted", id)
	}
	return t, nil
}

// window finds a window by id.
func (h *hub) window(id string) (*window, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	w, ok := h.wins[id]
	if !ok {
		return nil, notFound("no window %q — it was forgotten or dbc web restarted", id)
	}
	return w, nil
}

// tabsOf lists a window's query tabs.
func (h *hub) tabsOf(w *window) []*tab {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.tabsOfLocked(w)
}

func (h *hub) tabsOfLocked(w *window) []*tab {
	var out []*tab
	for _, t := range h.tabs {
		if t.win == w {
			out = append(out, t)
		}
	}
	return out
}

// close closes one query tab: its run stopped, its session released — the
// transaction it held rolled back — and its id forgotten. The window and
// its other query tabs are untouched. Releasing waits for a statement to
// return from its cancel, so it runs on its own goroutine.
//
// then, when non-nil, runs on that goroutine once the session is closed,
// with the connection the tab was on (or dialing; "" for none): the
// caller's chance to close a pool no other tab is on (Server.closeUnused).
// It is read before the stop, which cancels a dial and so forgets its
// target; the tab is already out of h.tabs, so tabsOn does not count it.
func (h *hub) close(id string, then func(t *tab, left string)) (*tab, error) {
	h.mu.Lock()
	t, ok := h.tabs[id]
	delete(h.tabs, id)
	h.mu.Unlock()
	if !ok {
		return nil, notFound("no workspace %q — it was closed or dbc web restarted", id)
	}
	left := t.on()
	t.ws.Stop()
	goSafe(nil, "closing a tab", func() {
		t.ws.Close()
		if then != nil {
			then(t, left)
		}
	})
	return t, nil
}

// reap applies the idle rules to every window; run periodically. Releasing
// waits on the sessions (a statement still returning from its cancel), so
// it runs off the lock, on its own goroutine per query tab.
//
// A tab whose statement is still running is not released (N-261): the
// release cancels it, and with no page attached nobody would know — a long
// statement started, the browser tab closed (or discarded by Chrome), and
// an hour later it was cancelled and its transaction rolled back, in
// silence. Its window is left unreleased, so the next tick tries again
// once the run is over; the forget rule still ends a window abandoned for
// good. A session released while it may have held a transaction leaves
// the tab a note (releaseIdle), said when a page next attaches.
//
// A window that said goodbye has its result rows dropped in the same
// release (see WHY ROWS GO ONLY AFTER A GOODBYE). The flag is read here,
// under the lock, and carried with each tab: releaseIdle runs off it.
func (h *hub) reap(now time.Time) {
	var release []idleRelease
	var forget []*window
	var forgetTabs [][]*tab
	h.mu.Lock()
	for id, w := range h.wins {
		if w.sse.ClientCount() > 0 {
			// a stream is the page back: a goodbye that landed after it
			// attached (a reload's old page, its keepalive late) is undone
			// here, at the latest one tick on
			w.idleSince, w.released, w.goodbye = time.Time{}, false, false
			continue
		}
		if w.idleSince.IsZero() {
			w.idleSince = now
		}
		idle := now.Sub(w.idleSince)
		switch {
		case idle >= h.forgetAfter:
			ts := h.tabsOfLocked(w)
			for _, t := range ts {
				delete(h.tabs, t.id)
			}
			delete(h.wins, id)
			h.dropClaimsLocked(w)
			forget, forgetTabs = append(forget, w), append(forgetTabs, ts)
		case h.releaseAfter > 0 && idle >= h.releaseAfter && !w.released:
			w.released = true
			for _, t := range h.tabsOfLocked(w) {
				release = append(release, idleRelease{t: t, rows: w.goodbye})
			}
		}
	}
	h.mu.Unlock()
	var retry []*window
	for _, r := range release {
		if r.t.ws.Busy() {
			retry = append(retry, r.t.win)
			continue
		}
		goSafe(nil, "releasing an idle tab", func() { h.releaseIdle(r.t, r.rows) })
	}
	if len(retry) > 0 {
		h.mu.Lock()
		for _, w := range retry {
			w.released = false
		}
		h.mu.Unlock()
	}
	for i, w := range forget {
		goSafe(nil, "forgetting a window", func() {
			w.chat.close()
			for _, t := range forgetTabs[i] {
				t.ws.Close()
			}
			w.sse.Close()
		})
	}
	// a forgotten window's tabs are off their connections now: the other
	// windows' marks for them go
	if len(forget) > 0 {
		h.announceInUse()
	}
}

// idleRelease is one query tab the reaper releases, and whether its
// result rows go too (its window said goodbye).
type idleRelease struct {
	t    *tab
	rows bool
}

// releaseIdle closes an idle tab's session. One that held something
// (db.Held) leaves the tab a note: the page that comes back would otherwise
// find its "transaction open" simply gone,
// and the rest of a BEGIN … COMMIT it was in the middle of would run in
// autocommit on a new session.
//
// rows: the window said goodbye, so the tab's result rows are dropped
// too (workspace.ReleaseResults) — and the grid's cache of the one on
// screen, which holds the same rows and would keep them alive. A tab that
// had rows to drop gets a note of its own; the page also learns it from
// the strip, each tab marked released.
func (h *hub) releaseIdle(t *tab, rows bool) {
	conn, held := t.ws.Held()
	t.ws.Close()
	if held.Any() {
		note := fmt.Sprintf("this tab's session on %s was released after %s with no page attached: "+
			"%s — what runs next runs on a new session", conn, h.releaseAfter, held.Gone())
		t.released.Store(&note)
	}
	if !rows {
		return
	}
	n := t.ws.ReleaseResults()
	t.viewMu.Lock()
	t.rv = resultView{}
	t.viewMu.Unlock()
	// a retried release (another tab of the window was busy) finds nothing
	// left to drop, and must not replace the first pass's note with none
	if n > 0 {
		keep := "keep their statements"
		if n == 1 {
			keep = "keeps its statement"
		}
		note := fmt.Sprintf("this tab's results were released %s after its browser tab closed, to free their memory: "+
			"%s %s — r reruns the one on screen (a script's: run the script again)",
			h.releaseAfter, plural(n, "result tab"), keep)
		t.dropped.Store(&note)
	}
}

// attached notes that a page attached a stream to w: it is back, whatever
// goodbye it said before (see window.goodbye). The reaper also clears it
// on its next tick while the stream lasts; this covers a stream that
// comes and goes between two ticks.
func (h *hub) attached(w *window) {
	h.mu.Lock()
	w.goodbye = false
	h.mu.Unlock()
}

// sayReleased tells w's tabs what the idle reaper did to them while no page
// was attached, once one is: a log line in each tab released with state,
// and one in each tab whose result rows went. It runs beside the stream's
// handler, which blocks for the stream's life, so it waits (briefly) for
// the stream to be counted before it sends.
func (h *hub) sayReleased(w *window) {
	for i := 0; i < 150 && w.sse.ClientCount() == 0; i++ {
		time.Sleep(20 * time.Millisecond)
	}
	h.mu.Lock()
	ts := h.tabsOfLocked(w)
	h.mu.Unlock()
	for _, t := range ts {
		if note := t.released.Swap(nil); note != nil {
			t.logOn("", "warn", *note)
		}
		if note := t.dropped.Swap(nil); note != nil {
			t.logOn("", "info", *note)
		}
	}
}

// closeAll stops and releases every query tab's workspace — the shutdown
// path. Each Close waits for its statement to return from the cancel, so
// they run in parallel, and the whole thing gives up after grace: a driver
// that never answers its cancel must not keep dbc from exiting.
func (h *hub) closeAll(grace time.Duration) (timedOut bool) {
	h.mu.Lock()
	tabs := make([]*tab, 0, len(h.tabs))
	for _, t := range h.tabs {
		tabs = append(tabs, t)
	}
	wins := make([]*window, 0, len(h.wins))
	for _, w := range h.wins {
		wins = append(wins, w)
	}
	h.mu.Unlock()

	var wg sync.WaitGroup
	for _, t := range tabs {
		t.ws.Stop() // cancel everything first, so no Close waits on another's run
	}
	for _, t := range tabs {
		wg.Add(1)
		goSafe(nil, "closing a tab at shutdown", func() {
			defer wg.Done()
			t.ws.Close()
		})
	}
	for _, w := range wins {
		wg.Add(1)
		goSafe(nil, "closing a window at shutdown", func() {
			defer wg.Done()
			w.chat.close() // saved, as quitting the TUI saves
			w.sse.Close()
		})
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
		return false
	case <-time.After(grace):
		return true
	}
}

// liveChat reports whether a saved conversation is the live one of some
// window's assistant — which must not be deleted from the list, since that
// window's next save would write it straight back.
func (h *hub) liveChat(id string) bool {
	h.mu.Lock()
	wins := make([]*window, 0, len(h.wins))
	for _, w := range h.wins {
		wins = append(wins, w)
	}
	h.mu.Unlock()
	for _, w := range wins {
		if w.chat.liveID() == id {
			return true
		}
	}
	return false
}

// count is the number of open query tabs, for the health check.
func (h *hub) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.tabs)
}

// ---------------------------------------------------------------------------
// Sending
// ---------------------------------------------------------------------------

// wireEvent is one event as the page reads it. WS names the query tab it
// belongs to; "" is the window's own (the assistant's).
type wireEvent struct {
	Type string `json:"type"`
	WS   string `json:"ws,omitempty"`
	// Seq numbers a "log" event within its window (journal.go); the page
	// asks for the lines after the last it drew when it may have missed
	// some
	Seq  uint64 `json:"seq,omitempty"`
	Data any    `json:"data"`
}

// send puts one event on the window's stream. It is the JSON rweb's
// BroadcastAny would write, plus "ws" — sent raw, as a "message" event, so
// the page keeps its single onmessage switch. A log line goes through the
// window's journal (sendLog), whoever sends it.
func (w *window) send(typ, ws string, data any) {
	if l, ok := data.(logLine); ok && typ == "log" {
		w.sendLog(ws, l)
		return
	}
	b, err := json.Marshal(wireEvent{Type: typ, WS: ws, Data: data})
	if err != nil {
		return // every event type here is plain data; this cannot happen
	}
	w.sse.BroadcastRaw(rweb.SSEvent{Type: "message", Data: string(b)})
}

// send puts one of this query tab's events on its window's stream.
func (t *tab) send(typ string, data any) { t.win.send(typ, t.id, data) }

// logLine is a log event's data. Conn is the connection the line belongs
// to: the page keeps a log per connection, and a line about pg must land
// in pg's log even when it arrives after the tab moved to lite (a run's
// outcome, a script's s.Print). Stamped by the server, which knows which
// connection the work ran on. Left out ("") the line goes to the log on
// screen in its query tab — the tab's connection's, or the no-connection
// log while it has none — which is right for the lines that are about the
// tab rather than about a connection (the assistant's, a pool closed).
type logLine struct {
	Level string `json:"level"`
	Text  string `json:"text"`
	Conn  string `json:"conn,omitempty"`
	// At is when it was sent (unix ms), stamped by the journal: a line
	// drawn late — fetched after a drop or a reload — shows its own time
	At int64 `json:"at,omitempty"`
}

// levelNames are the page's CSS class suffixes for workspace.Level.
var levelNames = map[workspace.Level]string{
	workspace.Info: "info", workspace.Ok: "ok", workspace.Warn: "warn",
	workspace.Err: "err", workspace.Accent: "accent", workspace.Muted: "muted",
}

// notes sends the workspace's own words to the tab's log, so the browser
// and the terminal say the same thing. They go to the log of the tab's
// connection as it is when they are sent: "connecting to lite…" is said
// while the tab is still on pg, so it shows where the user is looking, and
// "connected to lite" after the switch landed, in lite's. Work that ran on
// a connection of its own — a run, an explain, a script — names it with
// notesOn instead.
//
// A workspace that has never connected (workspace.Connected) is on no
// connection: its words go unstamped, to the log on screen — the one of
// the connection the tab is headed for — not to the config's default that
// its Active still names, which nobody is looking at.
func (t *tab) notes(ns []workspace.Note) {
	conn := ""
	if t.ws.Connected() {
		conn = t.ws.Active()
	}
	t.notesOn(conn, ns)
}

// notesOn sends notes to conn's log.
func (t *tab) notesOn(conn string, ns []workspace.Note) {
	for _, n := range ns {
		t.send("log", logLine{Level: levelNames[n.Level], Text: n.Text, Conn: conn})
	}
}

// logOn sends one line of the server's own to conn's log.
func (t *tab) logOn(conn, level, text string) {
	t.send("log", logLine{Level: level, Text: text, Conn: conn})
}

// sink receives the workspace's mid-run events (a script's s.Print and
// s.Show) from the run's own goroutine.
func (t *tab) sink(e workspace.Event) {
	switch e := e.(type) {
	case *workspace.ScriptPrint:
		t.logOn(e.Conn, "info", e.Text)
	case *workspace.ScriptShow:
		// the page fetches the rows itself (handleResult); the event says
		// only how many results the run has shown, for the switcher, and
		// the result tabs it landed among — and which connection's, since
		// a tab switched away mid-run must not draw it
		t.send("result", resultEvent{Conn: e.Conn, Sets: scriptSets(t.ws), resultTabsState: resultTabsOf(t.ws)})
	}
}

// resultSets is a script run's shown results as the results bar's
// switcher draws them: "Result 3 · 4 · 5", n of them numbered from cut+1,
// the grid on at (0-based among the n; -1 when it shows none of them).
// Only sent when there are two or more — one result needs no switcher.
type resultSets struct {
	N   int `json:"n"`
	At  int `json:"at"`
	Cut int `json:"cut"`
}

// resultEvent is "result": a script's s.Show landed mid-run, in Conn's
// result set. Sets and the result tabs are the ACTIVE connection's, as
// everywhere else: when Conn is not the tab's connection any more, the page
// draws nothing, and finds the show there when it switches back.
type resultEvent struct {
	Conn string      `json:"conn"`
	Sets *resultSets `json:"sets,omitempty"`
	resultTabsState
}

// scriptSets is ws's resultSets, or nil when its last script run showed
// fewer than two results (or the grid has moved on to a run's own).
func scriptSets(ws *workspace.Workspace) *resultSets {
	n, at, cut := ws.ScriptResults()
	if n < 2 {
		return nil
	}
	return &resultSets{N: n, At: at, Cut: cut}
}

// ---------------------------------------------------------------------------
// Running a Start
// ---------------------------------------------------------------------------

// tickEvery is how often a running run's status line is refreshed.
const tickEvery = 250 * time.Millisecond

// launch logs a Start's notes and runs its Job on a goroutine, delivering
// the event it returns to the tab. A run (Gen > 0) also gets a ticker, which
// stops by itself once the workspace reports the run over.
func (s *Server) launch(t *tab, st workspace.Start) {
	t.notes(st.Notes)
	if st.Job == nil {
		return
	}
	if st.Gen > 0 {
		t.send("busy", busyEvent{Busy: true, Tag: st.Tag, Status: t.ws.RunningStatus()})
		goSafe(t, "a run's ticker", func() {
			tick := time.NewTicker(tickEvery)
			defer tick.Stop()
			for range tick.C {
				status, running := t.ws.Ticking(st.Gen)
				if !running {
					return
				}
				_, _, behind, _ := t.ws.Pending()
				t.send("tick", busyEvent{Busy: true, Tag: st.Tag, Status: status, Behind: behind})
			}
		})
	}
	// the Job must be CALLED on the new goroutine: `go s.deliver(t,
	// st.Job())` would evaluate st.Job() right here, on the request's
	// goroutine, holding the POST open for the whole run. A Job that
	// panics is recovered (runSafe); a run it was is abandoned — its slot
	// released and its failure delivered as a run's — so the tab is not
	// left busy for good
	go runSafe(t, st.Tag, func() { s.deliver(t, st.Job()) }, func(err error) {
		if st.Gen > 0 {
			if ev := t.ws.AbandonRun(st.Gen, st.Tag, err); ev != nil {
				s.deliver(t, ev)
			}
		}
	})
}

// busyEvent is sent when a run starts, and ticks while it runs.
type busyEvent struct {
	Busy   bool   `json:"busy"`
	Tag    string `json:"tag"`
	Status string `json:"status"`
	// Behind: the result on screen is an earlier run's, and this one will
	// replace it (workspace.Pending) — the page dims it. On ticks only: a
	// run over before the first says nothing.
	Behind bool `json:"behind,omitempty"`
}

// connEvent reports the tab's connection after a connect lands.
//
// It is also what a schema pick lands as (Changed false): the sidebar is
// redrawn from it either way, so the page has one way to draw one.
type connEvent struct {
	Active string `json:"active"`
	// Connected: the workspace is on Active (workspace.Connected). False
	// with Failed after a tab's FIRST connect failed — a Postgres in
	// Docker while Docker is still starting — when Active is only the
	// config's default, which the tab never reached: the page keeps the
	// tab on the connection it was headed for (its group, its saved place,
	// its console) and shows it on none.
	Connected bool   `json:"connected"`
	Changed   bool   `json:"changed"`
	Failed    bool   `json:"failed"`
	Status    string `json:"status,omitempty"`
	// Level is Status's: "err" for a connect that failed, "warn" for one
	// the user stopped, "" otherwise.
	Level string `json:"level,omitempty"`
	// Tried is the connection a connect was for, which Active is not when
	// it failed: the page marks its row until the next try.
	Tried string `json:"tried,omitempty"`
	// Relisted: the sidebar was listed again after a run's DDL
	// (workspace.Connected.Relisted), so the page keeps the run's status.
	Relisted bool `json:"relisted,omitempty"`
	// Loaded: this is the catalog of a connect that already landed
	// (workspace.CatalogLoaded), arriving after its own "conn". The page
	// keeps its status for the same reason: a statement may have run on
	// the connection since, and its summary is what the bar should say.
	Loaded bool `json:"loaded,omitempty"`
	sideState
	// The results pane follows the connection: a switch puts the new
	// connection's result set on screen (workspace/results.go), so the
	// event carries it, with whether there is a result and a plan to
	// fetch and the script switcher of the result tab on screen.
	resultTabsState
	HasResult bool        `json:"hasResult"`
	HasPlan   bool        `json:"hasPlan"`
	Sets      *resultSets `json:"sets,omitempty"`
}

// connEventOf builds a connEvent from the workspace as it is now.
func (s *Server) connEventOf(t *tab, changed, failed bool, status string) connEvent {
	return connEvent{
		Active: t.ws.Active(), Connected: t.ws.Connected(), Changed: changed, Failed: failed, Status: status,
		sideState: s.sidebar(t.ws), resultTabsState: resultTabsOf(t.ws),
		HasResult: t.ws.LastResult() != nil, HasPlan: t.planState().plan != nil, Sets: scriptSets(t.ws),
	}
}

// sideState is the sidebar below the Connections list, as the page draws it:
// the database and schema pickers and the tables list. Embedded, its fields
// sit flat in the event and in wsState.
//
// On a driver whose sidebar is loaded a level at a time (db.Navigable,
// Postgres) Tables is the one schema Schema names ("" for every schema,
// which AllowAll says the database is small enough for), and picking a
// schema is a round trip. Elsewhere Schemas is empty, Tables is the whole
// catalog, and the page narrows it to a schema itself. Databases is filled
// on any driver with a database picker (db.HasDatabases): MySQL has one
// too, with its database's tables listed whole below it.
type sideState struct {
	Tables []tabRef `json:"tables"`
	// Loading says the tab is connected but its catalog is still being
	// read (workspace.CatalogLoading): a connect lands on the open
	// connection, and the pickers and tables follow in a second "conn"
	// event. The page says "loading tables…" meanwhile, rather than
	// drawing an empty list that reads as an empty database.
	Loading bool `json:"loading,omitempty"`
	// Unread says the tab is connected with its catalog left unread on
	// purpose — the connection's introspect is "off"
	// (workspace.CatalogUnread) — until a refresh. The page says so, with
	// the way to read it, where Loading says "loading tables…".
	Unread bool `json:"unread,omitempty"`
	// Base is the configured connection the sidebar's connection is, or is
	// derived from (config.DatabaseSep): the Connections list's row to
	// mark active while the tab is on another of its server's databases.
	Base      string      `json:"base,omitempty"`
	Databases []dbRef     `json:"databases,omitempty"`
	Schemas   []schemaRef `json:"schemas,omitempty"`
	Schema    string      `json:"schema"`
	AllowAll  bool        `json:"allowAll,omitempty"`
	// Navigable says the server sends one schema's tables at a time, so a
	// schema pick goes to the server rather than filtering on the page.
	Navigable bool `json:"navigable,omitempty"`
	// RowCounts is the tab's "rows" box (Workspace.ShowRowCounts): the
	// page ticks it to match whenever it draws this tab's sidebar.
	RowCounts bool `json:"rowCounts"`
	// ShowRoutines is the tab's Tables / Routines switch
	// (Workspace.ShowRoutines), and Routines its list: null while off or
	// loading, which a "routines" event then fills (routines.go).
	// HasRoutines says the driver stores any, so the page offers the
	// switch at all.
	ShowRoutines bool         `json:"showRoutines"`
	HasRoutines  bool         `json:"hasRoutines,omitempty"`
	Routines     []routineRef `json:"routines"`
	// TablesOpen and ViewsOpen are the tab's folds of the list's other two
	// sections (workspace/sections.go; ShowRoutines is the third's). They
	// read nothing — tables and views are both in Tables — so they are
	// only the page's memory, kept per tab on the server so a tab switch
	// or a reload draws them as they were left.
	TablesOpen bool `json:"tablesOpen"`
	ViewsOpen  bool `json:"viewsOpen"`
	// Open is the tables open to their columns, by the names in Tables, and
	// OpenLater says that some are still to be read (tablecols.go).
	Open      map[string]workspace.TableCols `json:"open,omitempty"`
	OpenLater bool                           `json:"openLater,omitempty"`
	// Console is the database the connection is on, as a set of SQL
	// consoles: the page swaps the tab's console when it changes. nil with
	// no connection (the tab keeps the console it had) or consoles off.
	Console *consoleRef `json:"console,omitempty"`
	// Starters are the ways to start, for the empty results pane, while
	// nothing has ever been run (workspace/firstrun.go).
	Starters []workspace.Starter `json:"starters,omitempty"`
}

// dbRef is one database in the picker. Conn is the connection to switch to
// for it: the configured one for the database its DSN opens, a derived
// "<conn>/<database>" for every other.
type dbRef struct {
	Name    string `json:"name"`
	Conn    string `json:"conn"`
	Current bool   `json:"current,omitempty"`
}

// schemaRef is one schema in the picker, with its table count —
// db.TablesUnknown (-1) when the database was too slow to count them and
// the picker lists names alone (workspace.listSchemas); the page then shows
// no count, and adds none into its total.
type schemaRef struct {
	Name    string `json:"name"`
	Tables  int    `json:"tables"`
	Default bool   `json:"default,omitempty"`
}

// sidebar is the tab's sideState now, with its console database.
//
// Only a workspace ON its connection (workspace.Connected) has one: one
// whose first connect failed still names the config's default as active,
// and handing the page that database's console swapped it into the tab —
// another database's SQL appearing in the editor of a tab that never left
// for it.
func (s *Server) sidebar(ws *workspace.Workspace) sideState {
	st := sidebar(s.cfg, ws)
	if ws.Active() != "" && ws.Connected() {
		st.Console = s.consoleFor(ws.Active())
	}
	return st
}

// sidebar is the tab's sideState now, but for its console. A workspace on
// no connection — disconnected, or never connected — has an empty one,
// rather than the default's that its Active still names.
func sidebar(cfg *config.Config, ws *workspace.Workspace) sideState {
	st := sideState{Tables: tables(ws), Loading: ws.CatalogLoading(), Unread: ws.CatalogUnread(),
		Schema: ws.CatalogSchema(), RowCounts: ws.RowCountsShown(),
		ShowRoutines: ws.RoutinesShown(), Routines: routines(ws),
		TablesOpen: ws.SectionOpen(workspace.SectionTables), ViewsOpen: ws.SectionOpen(workspace.SectionViews),
		Starters: ws.Starters(commands.Web)}
	active := ws.Active()
	cc, ok := cfg.ConnByName(active)
	if !ok || !ws.Connected() {
		return st
	}
	st.Base, st.Navigable, st.HasRoutines = active, db.Navigable(cc.Driver), db.HasRoutines(cc.Driver)
	open, ready := ws.OpenTables()
	st.Open, st.OpenLater = open, !ready
	if cc.Base != "" {
		st.Base = cc.Base
	}
	baseDB := ""
	if base, ok := cfg.ConnByName(st.Base); ok {
		baseDB = db.DefaultDatabase(base)
	}
	for _, d := range ws.Databases() {
		r := dbRef{Name: d.Name, Conn: config.DerivedName(st.Base, d.Name), Current: d.Current}
		if d.Name == baseDB {
			r.Conn = st.Base
		}
		st.Databases = append(st.Databases, r)
	}
	// every schema at once only when the counts say it is small: uncounted
	// schemas are what a database too big to count lists (resolvePick)
	total, counted := 0, true
	for _, s := range ws.Schemas() {
		st.Schemas = append(st.Schemas, schemaRef{Name: s.Name, Tables: s.Tables, Default: s.Default})
		total += s.Tables
		counted = counted && s.Tables != db.TablesUnknown
	}
	st.AllowAll = counted && total <= db.AllSchemasLimit
	return st
}

// closeLeft closes the pools a switch moved t away from, once no query tab
// in any window is on them (workspace.PoolsLeft): a derived
// "<conn>/<database>", so browsing a server's databases does not leave a
// pool open per database visited, and — N-098 — a configured connection
// too, so its idle connection does not linger on the server for up to
// conn_idle_timeout with nothing on screen saying so. Then the tab's own
// connection and the other tabs' (the in-use mark, inuse.go) are all that
// is open. It runs after the switch's Release, so t's own session there is
// already closed, and t, now elsewhere, is not counted.
//
// A tab still on it, or connecting to it, keeps it open; the next tab to
// leave it closes it. Each pool that was open says so in t's log, so a
// fresh dial on the way back is not a surprise.
func (s *Server) closeLeft(t *tab, left string) {
	for _, name := range s.closeUnused(t.ws, left) {
		t.send("log", logLine{Level: "muted", Text: fmt.Sprintf("closed the connection to %s: no tab is on it", name)})
	}
}

// closeUnused closes the pools a tab that left connection left no longer
// shares with any query tab (workspace.PoolsLeft, counted by tabsOn) and
// returns the ones that were open. Call it once the tab's session there is
// closed, and off a request: tabsOn takes every workspace's lock.
//
// It is the one rule for every way a tab leaves a connection — a switch
// (closeLeft), a Disconnect, a closed tab — so the three cannot drift.
func (s *Server) closeUnused(ws *workspace.Workspace, left string) []string {
	var closed []string
	for _, name := range ws.PoolsLeft(left, func(n string) bool { return s.hub.tabsOn(n) > 0 }) {
		if s.mgr.Disconnect(name) {
			closed = append(closed, name)
		}
	}
	return closed
}

// countsEvent brings the row counts, seconds after the "conn" that drew the
// list. It repeats the whole list rather than just the numbers so the page
// patches its rows by qname with the same code that draws them; Active lets
// it drop counts for a connection it has since left.
//
// It is also sent when a counting failed (no numbers, and the log says
// why) and when the counts are switched off (the rows lose theirs), so
// the page can clear its "counting…" mark on every outcome. On is the
// tab's switch as it stands (Workspace.RowCountsShown).
type countsEvent struct {
	Active string   `json:"active"`
	Tables []tabRef `json:"tables"`
	On     bool     `json:"on"`
}

// tabRef is a sidebar row for a table or view. QName is the name to put in
// SQL: schema-qualified only when the database has several schemas, the
// TUI's rule (db.TableIndex.Display) — "public.cats" is noise when there is
// only public, and necessary when there is also audit.cats, even while the
// list shows only one of them.
type tabRef struct {
	Schema string `json:"schema"`
	Name   string `json:"name"`
	QName  string `json:"qname"`
	View   bool   `json:"view,omitempty"`
	// Rows is the row count as the sidebar prints it ("1,234", "~1.2M")
	// and RowsHint the same in words for its tooltip ("cats with 1,234
	// rows"); both "" until the counts land, and always for a view. The
	// wording is db.RowCount's, so the TUI and the page say the same.
	Rows     string `json:"rows,omitempty"`
	RowsHint string `json:"rowsHint,omitempty"`
}

// heldState is what a tab's session holds (db.Held), in the words the page
// shows: nil for a session a close would lose nothing of, and which has no
// failed transaction to roll back either.
type heldState struct {
	Conn   string `json:"conn"`           // the connection the session is on
	Tx     string `json:"tx,omitempty"`   // the topbar's word: "transaction open"
	Failed bool   `json:"failed"`         // only a rollback is left
	Rolls  bool   `json:"rolls"`          // a close rolls something back
	What   string `json:"what,omitempty"` // "has an open transaction"
	Loss   string `json:"loss,omitempty"` // "rolls it back"; "" when a close loses nothing, and so asks nothing
}

// heldOf is what t's session holds on the connection the tab is on. One
// left behind by a switch is being closed, and is nobody's to commit.
func heldOf(ws *workspace.Workspace) *heldState {
	conn, h := ws.Held()
	if conn == "" || conn != ws.Active() || h.What() == "" {
		return nil
	}
	out := &heldState{Conn: conn, Tx: h.Word(), Failed: h.Tx == db.TxFailed,
		Rolls: h.Tx == db.TxOpen || h.Tx == db.TxMaybe, What: h.What()}
	if h.Any() {
		out.Loss = h.Loss()
	}
	return out
}

// runEvent reports a run that landed. The rows are not in it: a result can
// be thousands of rows, and the page fetches it (GET …/result) only when
// HasResult says there is one — which also means a page that missed this
// event can still catch up.
type runEvent struct {
	Tag       string `json:"tag"`
	Conn      string `json:"conn"`
	OK        bool   `json:"ok"`
	Stopped   bool   `json:"stopped"`
	Status    string `json:"status"`
	HasResult bool   `json:"hasResult"`
	// HasPlan: the result is itself a query plan (an EXPLAIN the user
	// typed), which the page opens in its Plan tab, as the TUI does.
	HasPlan bool       `json:"hasPlan"`
	Held    *heldState `json:"held,omitempty"` // what the session holds now
	// Sets: a script run's shown results, when there are two or more
	Sets *resultSets `json:"sets,omitempty"`
	// Download is the file an export of every row left for the page to fetch
	Download *download `json:"download,omitempty"`
	// the active connection's result tabs, which the run may have changed
	// (a tab replaced, one opened, the oldest dropped). Conn says whose set
	// the run landed in: when it is not the tab's connection any more (it
	// switched mid-run), the page draws no result — the run is in Conn's
	// set, shown when the tab goes back to it.
	resultTabsState
}

// deliver draws a landed event: the workspace has already updated itself,
// and this tells the page. It runs on the Job's goroutine.
func (s *Server) deliver(t *tab, ev workspace.Event) {
	switch ev := ev.(type) {
	case *workspace.Connected:
		if ev.Stale {
			return // superseded by a newer connect, which will report
		}
		// a landed connect's words go to its connection's log, which the
		// page shows from the "conn" below; a failed one's to the log on
		// screen (none stamped) — the tab stays where it was, and so must
		// the reason it did
		conn := ""
		if ev.Err == nil {
			t.visit(ev.Name)
			conn = ev.Name
		}
		t.notesOn(conn, ev.Notes)
		ce := s.connEventOf(t, ev.Changed, ev.Err != nil, ev.Status)
		ce.Relisted, ce.Tried = ev.Relisted, ev.Name
		switch {
		case errors.Is(ev.Err, db.ErrCanceled):
			ce.Level = "warn"
		case ev.Err != nil:
			ce.Level = "err"
		}
		t.send("conn", ce)
		// landed or failed, the tab is on another connection (or none) than
		// the "connecting" announcement said
		s.hub.announceInUse()
		if ev.Release != nil {
			left := ev.Left
			goSafe(t, "releasing the session left", func() {
				s.deliver(t, ev.Release())
				s.closeLeft(t, left)
			})
		}
		// a connect proper lands without its catalog: the "conn" above
		// put the tab on the connection (Loading set), and this reads the
		// databases, schemas and tables for a second one
		if ev.Load != nil {
			goSafe(t, "the catalog", func() { s.deliver(t, ev.Load()) })
		}
		if ev.Counts != nil {
			goSafe(t, "row counts", func() { s.deliver(t, ev.Counts()) })
		}
		if ev.Routines != nil {
			goSafe(t, "the routines", func() { s.deliver(t, ev.Routines()) })
		}
	case *workspace.CatalogLoaded:
		if ev.Stale {
			return // a later connect, refresh or disconnect will report
		}
		// the sidebar is redrawn from the workspace, as a schema pick's
		// is: one "conn" shape for the page, Changed false since the tab
		// was already on the connection. Failed marks a read with no
		// tables, so the page expects no counting to follow it.
		t.notesOn(ev.Conn, ev.Notes)
		ce := s.connEventOf(t, false, ev.Catalog == nil, ev.Status)
		ce.Loaded = true
		t.send("conn", ce)
		if ev.Counts != nil {
			goSafe(t, "row counts", func() { s.deliver(t, ev.Counts()) })
		}
		if ev.Routines != nil {
			goSafe(t, "the routines", func() { s.deliver(t, ev.Routines()) })
		}
	case *workspace.SchemaLoaded:
		if ev.Stale {
			return // a later pick or connect will report
		}
		t.notes(ev.Notes)
		t.send("conn", s.connEventOf(t, false, ev.Catalog == nil, ""))
		if ev.Counts != nil {
			goSafe(t, "row counts", func() { s.deliver(t, ev.Counts()) })
		}
		if ev.Routines != nil {
			goSafe(t, "the routines", func() { s.deliver(t, ev.Routines()) })
		}
	case *workspace.RoutinesLoaded:
		if ev.Stale {
			return // a later landing, or the switch going off, owns the list
		}
		t.notesOn(ev.Conn, ev.Notes)
		t.send("routines", routinesEventOf(t))
	case *workspace.RoutineDDL:
		t.notesOn(ev.Conn, ev.Notes)
		if ev.Err == nil {
			r := ev.Routine
			t.send("ddl", ddlEvent{Conn: ev.Conn, DDL: ev.DDL, Routine: routineRef{Schema: r.Schema, Name: r.Name,
				QName: r.QName(), Kind: string(r.Kind), Args: r.Args, Result: r.Result, ID: r.ID}})
		}
	case *workspace.ViewDDL:
		t.notesOn(ev.Conn, ev.Notes)
		if ev.Err == nil {
			v := ev.View
			qname := v.Name
			if v.Schema != "" {
				qname = v.Schema + "." + v.Name
			}
			t.send("ddl", ddlEvent{Conn: ev.Conn, DDL: ev.DDL, View: &viewRef{Schema: v.Schema, Name: v.Name, QName: qname}})
		}
	case *workspace.RowCounts:
		if ev.Stale {
			return // the tab has moved on to another connection
		}
		t.notesOn(ev.Conn, ev.Notes)
		t.send("counts", countsEvent{Active: ev.Conn, Tables: tables(t.ws), On: t.ws.RowCountsShown()})
	case *workspace.RunDone:
		if ev.Stale {
			return
		}
		t.visit(ev.Conn)
		// the run may have changed rows: recount this sidebar, when it
		// shows counts, and every other tab's on the connection that does.
		// Wrote, not Counts, decides the others: this tab's own counts may
		// be off while another's are on.
		if ev.Counts != nil {
			goSafe(t, "row counts", func() { s.deliver(t, ev.Counts()) })
		}
		// the run may have changed the catalog: this tab's sidebar lists
		// it again (a *Connected, landing as a Refresh does). The other
		// tabs on the connection keep their lists until their own Refresh.
		if ev.Relist != nil {
			goSafe(t, "a relist", func() { s.deliver(t, ev.Relist()) })
		}
		if ev.Wrote {
			s.recountOthers(t, ev.Conn)
		}
		t.notesOn(ev.Conn, ev.Notes)
		out := runEvent{
			Tag: ev.Tag, Conn: ev.Conn, OK: ev.Err == nil,
			Stopped: errors.Is(ev.Err, db.ErrCanceled), Status: ev.Status,
			HasResult: ev.Result != nil,
		}
		if ev.Plan != nil {
			t.setPlan(ev.Conn, ev.Plan)
			out.HasPlan = true
			// the raw rows stay in the Results tab, one keypress (p) away
			t.logOn(ev.Conn, "accent",
				"that result is a query plan — shown in the ◈ Plan tab (p switches back to the raw rows)")
		}
		if ev.Script && ev.Err == nil {
			// a script's results reached the grid as it showed them (the
			// sink's "result" events); its outcome's status is that of the
			// last one shown, as in the TUI, or just that it completed
			out.Status = fmt.Sprintf("%s completed in %s", ev.Tag, ev.Elapsed.Round(time.Millisecond))
			if r := t.ws.LastResult(); r != nil {
				out.HasResult = true
				out.Status = workspace.ResultStatus(r, s.cfg.MaxRows, s.shown(r))
			}
		}
		if ev.Script {
			out.Sets = scriptSets(t.ws)
		}
		if r := ev.Result; r != nil {
			// a failed run can still land the results of the statements
			// before the failure (workspace landRun); its status stays the
			// error's
			shown := s.shown(r)
			if ev.Err == nil {
				out.Status = workspace.ResultStatus(r, s.cfg.MaxRows, shown)
			}
			if shown < len(r.Rows) { // the TUI's words for the same cap
				t.logOn(ev.Conn, "warn", fmt.Sprintf(
					"showing the first %d of %d rows — the rest are fetched, and go into an export (max_display_rows)",
					shown, len(r.Rows)))
			}
		}
		if ev.Saved != nil { // every row of a cut result, in a file of ours for the browser
			out.Download = s.offerSaved(ev.Saved)
		}
		out.resultTabsState = resultTabsOf(t.ws)
		out.Held = heldOf(t.ws)
		t.send("run", out)
	case *workspace.ExplainDone:
		if ev.Stale {
			return
		}
		s.deliverExplain(t, ev)
	case *workspace.SessionReleased:
		t.notes(ev.Notes)
	}
}

// recountOthers refreshes the row counts of every other query tab, in any
// window, whose sidebar shows conn's tables: a write in one tab changes the
// numbers all of them show. Each recount is that tab's own Job, landing
// through deliver as a "counts" event on its own stream, exactly as after a
// write of its own; a tab on another connection (or another database of
// the same server, a derived name) is left alone by Workspace.Recount.
//
// Only dbc's own writes are seen. Another client's writes still show only
// at the next connect, since nothing polls the server.
func (s *Server) recountOthers(writer *tab, conn string) {
	s.hub.mu.Lock()
	others := make([]*tab, 0, len(s.hub.tabs))
	for _, o := range s.hub.tabs {
		if o != writer {
			others = append(others, o)
		}
	}
	s.hub.mu.Unlock()
	// the Recount calls take each workspace's lock, so not under hub.mu
	for _, o := range others {
		if job := o.ws.Recount(conn); job != nil {
			goSafe(o, "a recount", func() { s.deliver(o, job()) })
		}
	}
}

// tables is the active connection's catalog as sidebar rows.
func tables(ws *workspace.Workspace) []tabRef {
	cat := ws.Catalog()
	if cat == nil {
		return []tabRef{}
	}
	refs := db.TableRefs(cat.Rows)
	// Read apart from the catalog, so a connect landing in between could
	// pair this catalog with no counts, or with the next one's. Counts are
	// keyed by table, so the worst case is a row without its number until
	// the "counts" event that follows every landing. The index is read
	// apart too; a landing in between can only make a name qualified by
	// the next catalog's rule, which a "conn" event then redraws.
	counts := ws.RowCounts()
	idx := ws.TableIndex()
	out := make([]tabRef, len(refs))
	for i, r := range refs {
		q := r.Name
		if idx != nil {
			q = idx.Display(r)
		}
		out[i] = tabRef{Schema: r.Schema, Name: r.Name, QName: q, View: r.View}
		if c, ok := counts[r]; ok {
			out[i].Rows, out[i].RowsHint = c.Short(), c.Sentence(q)
		}
	}
	return out
}

// newID mints a tab id: random, so one tab cannot guess another's.
func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b) // crypto/rand.Read does not fail on supported platforms
	return hex.EncodeToString(b)
}
