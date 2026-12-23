package tui

import (
	"errors"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/userdata"
	"github.com/rohanthewiz/dbc/workspace"
)

// ---------------------------------------------------------------------------
// History
// ---------------------------------------------------------------------------

// historyModal lists past statements, newest first, with a live filter, and
// beside the list the whole of the one under the cursor and how it ended
// (N-372); in a narrow window, below it:
//
//	╭ History · app · Tab: all databases ─────────────────────────────── ✕ ╮
//	│ ⌕ filter…                                 ● app · ○ all   ☆ starred  │
//	│                                                                      │
//	│   select count(*) from…  Dec 23 10:04 │ ✖ failed after 3 ms · Dec 23 │
//	│ ✖ select nope from or…   Dec 23 10:02 │ column "nope" does not exist │
//	│   ★ with late as (sel…   Dec 22 17:40 │                              │
//	│                                       │ select nope                  │
//	│                                       │ from orders                  │
//	│  Insert ⏎   Run again ^R   ☆ Star ^S                                 │
//	╰──────────────────────────────────────────────────────────────────────╯
//
// Enter (or a double-click) inserts the pick into the editor at the caret —
// it never runs it: a recalled query is usually one you want to edit, and
// auto-running someone's remembered DELETE is not a thing to do. Run again is
// a key of its own, and asks what the editor's run would.
//
// SCOPE. History is one file across every database, while the editor's
// text is per database (consoles) — so the picker opens on the statements
// run on the database the editor is connected to, and Tab (or the scope
// chip) widens it to every database and back:
//
//	open ──► entries recorded on this database? ── yes ─► "this database"
//	                                            └─ no ──► "all databases"
//	Tab / click the chip ──► flip the scope; the text filter is kept
//	Shift+Tab / its chip ──► only the starred ones, of either scope
//
// Opening on "all" when this database has nothing yet keeps Ctrl+P useful
// on a fresh database instead of greeting the user with an empty list.
// Entries from before the database was recorded (Entry.DB "") belong to
// no database, so they show only under "all".
type historyModal struct {
	modalBase
	all    []userdata.Entry
	shown  []userdata.Entry
	filter *editor
	lst    *list
	listW  int     // the width the list's rows were made for
	st     *styles // the model's, for the rows' marks
	msg    string  // why the last key did nothing, over the buttons

	// dbKey is the active connection's database as history records it
	// ("" with no connection: then there is only "all"); dbLabel names it
	// for the chip. scoped is whether the list is narrowed to it, starred
	// whether to what is starred.
	dbKey, dbLabel   string
	scoped, starred  bool
	scopeBtn, starsB Rect

	// the statement in the pane: sql colours it, wrapped at width sqlW
	sql   *editor
	of    userdata.EntryID
	segs  []sqlSeg
	sqlW  int
	top   int // the first wrapped row drawn
	below int // how many there are after the last
	view  Rect

	insertB, againB, starB Rect
	hoverBtn               int
}

func (m *Model) openHistory() {
	entries := m.ws.History().Recent()
	if len(entries) == 0 {
		m.log(logWarn, "no query history yet — it fills up as you run queries")
		return
	}
	md := &historyModal{all: entries, filter: newEditor(true), lst: newList(), sql: newEditor(false), st: &m.st, hoverBtn: -1}
	md.sql.dialect = m.ws.Dialect()
	md.filter.placeholder = "words in the SQL, the connection, an error… or failed"
	if key := m.ws.HistoryKey(); key != "" {
		md.dbKey, md.dbLabel = key, m.ws.HistoryDB()
		md.scoped = len(userdata.HistoryIn(entries, key)) > 0
	}
	md.refilter()
	m.openModal(md)
}

func (h *historyModal) refilter() {
	in := h.all
	if h.scoped {
		in = userdata.HistoryIn(in, h.dbKey)
	}
	if h.starred {
		in = userdata.HistoryStarred(in)
	}
	h.shown = userdata.MatchHistory(in, h.filter.Text())
	h.lst.cur = 0
	h.lst.top = 0
	h.setItems()
}

// setItems makes the list's rows: how it ended, the statement, and when; where
// it ran too, when that differs and there is room (the pane always says).
func (h *historyModal) setItems() {
	items := make([]listItem, len(h.shown))
	for i, e := range h.shown {
		it := listItem{label: preview(e.SQL), mark: " ", sub: e.Ran().Local().Format("Jan 2 15:04")}
		if !h.scoped && h.listW >= 56 {
			it.sub += " · " + e.Conn
		}
		if e.Star {
			it.label = "★ " + it.label
		}
		if e.Result != nil {
			switch e.Result.State {
			case userdata.RanFailed:
				it.mark, it.markSt = "✖", &h.st.err
			case userdata.RanStopped:
				it.mark, it.markSt = "■", &h.st.warn
			case userdata.NotRun:
				it.mark, it.markSt = "–", &h.st.muted
			}
		}
		items[i] = it
	}
	h.lst.set(items)
}

// toggleScope flips between this database and all of them. With no
// database to scope to there is nothing to flip.
func (h *historyModal) toggleScope() {
	if h.dbKey == "" {
		return
	}
	h.scoped = !h.scoped
	h.refilter()
}

func (h *historyModal) toggleStarred() {
	h.starred = !h.starred
	h.refilter()
}

func (h *historyModal) title() string {
	if h.scoped {
		return "History · " + h.dbLabel + " · Tab: all databases"
	}
	return "History · all databases"
}

func (h *historyModal) size(w, hh int) (int, int) {
	return max(60, min(w-4, 170)), max(16, hh*3/4)
}

// scopeLabel is the chip at the right of the filter row: the scope the
// list is in, with the other one a click (or Tab) away.
func (h *historyModal) scopeLabel() string {
	if h.dbKey == "" {
		return ""
	}
	if h.scoped {
		return " ● " + h.dbLabel + " · ○ all "
	}
	return " ○ " + h.dbLabel + " · ● all "
}

// histBeside is the width from which the statement is beside the list; below
// it neither would have room for a line of SQL.
const histBeside = 84

func (h *historyModal) draw(m *Model, s Surface) *caret {
	bg := m.st.panel
	s.Put(1, 0, "⌕", onBg(m.st.accent, bg))
	fw := s.W() - 4
	h.scopeBtn, h.starsB = Rect{}, Rect{}
	// the chips take the right end of the filter row; the field keeps at
	// least 20 cells, else a chip is left out (its key still works, and the
	// title says which scope it is)
	place := func(label string, st Style) Rect {
		if label == "" || width(label)+20 >= fw {
			return Rect{}
		}
		r := chip(s, 3+fw-width(label), 0, label, st)
		fw -= width(label) + 1
		return r
	}
	h.starsB = place(pick(h.starred, " ★ starred ", " ☆ starred "), pick(h.starred, m.st.buttonHot, m.st.button))
	h.scopeBtn = place(h.scopeLabel(), m.st.button)
	cx, cy, ok := h.filter.Draw(s.Sub(Rect{3, 0, fw, 1}), m.st, m.st.raised, [2]int{}, true)

	// the list, the statement beside it or below, and the buttons
	body := Rect{0, 2, s.W(), s.H() - 4}
	list, pane := body, body
	if s.W() >= histBeside {
		list.W = s.W() * 9 / 20
		pane.X, pane.W = list.W+2, s.W()-list.W-3
		for y := range body.H {
			s.Put(list.W, body.Y+y, "│", onBg(m.st.border, bg))
		}
	} else {
		list.H = max(3, body.H/2)
		pane.X, pane.W = 1, s.W()-2
		pane.Y, pane.H = body.Y+list.H+1, body.H-list.H-1
		for x := range s.W() {
			s.Put(x, body.Y+list.H, "─", onBg(m.st.border, bg))
		}
	}
	if list.W != h.listW {
		h.listW = list.W
		h.setItems()
	}
	empty := "no match"
	if h.scoped && len(h.shown) == 0 && strings.TrimSpace(h.filter.Text()) != "" {
		empty = "no match on " + h.dbLabel + " — Tab searches every database"
	} else if h.starred && len(h.shown) == 0 {
		empty = "nothing starred — Shift+Tab lists the rest"
	}
	h.lst.draw(s.Sub(list), m.st, bg, true, empty)
	h.drawPane(m, s.Sub(pane))
	if h.msg != "" {
		s.Put(1, s.H()-2, truncate(h.msg, s.W()-2), onBg(m.st.warn, bg))
	} else if h.below > 0 {
		s.PutRight(s.W()-1, s.H()-2, "↓ "+plural(h.below, "more line")+" · Shift+↓", onBg(m.st.muted, bg))
	}
	h.drawButtons(m, s, s.H()-1)
	if ok {
		return &caret{cx, cy}
	}
	return nil
}

// current is the entry under the cursor.
func (h *historyModal) current() (userdata.Entry, bool) {
	if h.lst.cur < 0 || h.lst.cur >= len(h.shown) {
		return userdata.Entry{}, false
	}
	return h.shown[h.lst.cur], true
}

func (h *historyModal) drawButtons(m *Model, s Surface, y int) {
	h.insertB, h.againB, h.starB = Rect{}, Rect{}, Rect{}
	e, ok := h.current()
	if !ok {
		return
	}
	x := 1
	put := func(i int, label string, st Style) Rect {
		r := chip(s, x, y, label, pick(h.hoverBtn == i, m.st.buttonHover, st))
		x += r.W + 1
		return r
	}
	h.insertB = put(0, " Insert ⏎ ", m.st.buttonHot)
	h.againB = put(1, " ▶ Run again ^R ", m.st.button)
	h.starB = put(2, pick(e.Star, " ★ Unstar ^S ", " ☆ Star ^S "), m.st.button)
	if n := plural(len(h.shown), "statement"); x+1+width(n) < s.W() {
		s.PutRight(s.W()-1, y, n, onBg(m.st.muted, m.st.panel))
	}
}

// histFacts is how e ended, when and where, in a line.
func histFacts(e userdata.Entry) (string, logKind) {
	ran, layout := e.Ran().Local(), "Jan 2 15:04:05"
	if ran.Year() != time.Now().Year() {
		layout = "Jan 2 2006 15:04:05"
	}
	at := ran.Format(layout) + " · " + e.Conn
	how, level := workspace.HowItEnded(e)
	if how == "" {
		return at, logMuted
	}
	return how + " · " + at, noteKind(level)
}

// drawPane draws the entry under the cursor: how it ended, its error, the
// values it had, and the statement, wrapped, since a pane this narrow would
// hide the end of most lines.
func (h *historyModal) drawPane(m *Model, s Surface) {
	h.view, h.below = s.Rect(), 0
	e, ok := h.current()
	if !ok {
		return
	}
	bg := m.st.panel
	facts, kind := histFacts(e)
	s.Put(0, 0, truncate(facts, s.W()), onBg(logStyle(m.st, kind), bg))
	y := 1
	if e.Result != nil && e.Result.Err != "" {
		lines := wrap(e.Result.Err, s.W())
		for _, l := range lines[:min(len(lines), 3)] {
			s.Put(0, y, truncate(l, s.W()), onBg(m.st.err, bg))
			y++
		}
	}
	if len(e.Values) > 0 {
		s.Put(0, y, truncate("with "+workspace.ValuesText(e.Values), s.W()), onBg(m.st.muted, bg))
		y++
	}
	if s.H()-y > 4 {
		y++ // a line's air, where there is one
	}
	body := s.Sub(Rect{0, y, s.W(), max(s.H()-y, 0)})
	if h.of != e.ID() || h.sqlW != body.W() {
		h.of, h.sqlW, h.top = e.ID(), body.W(), 0
		h.sql.SetText(e.SQL)
		h.segs = wrapSQL(h.sql.lines, body.W())
	}
	h.top = max(0, min(h.top, len(h.segs)-body.H()))
	if body.H() <= 0 {
		return
	}
	last := min(h.top+body.H(), len(h.segs))
	if last == 0 {
		return
	}
	hl := h.sql.highlight(h.segs[last-1].row)
	for i, g := range h.segs[h.top:last] {
		toks, ti, x := hl.ln[g.row].toks, 0, 0
		for c := g.from; c < g.to; c++ {
			for ti < len(toks) && int(toks[ti].to) <= c {
				ti++
			}
			st := onBg(m.st.base, bg)
			if ti < len(toks) && int(toks[ti].from) <= c {
				st = onBg(tokenStyle(m.st, toks[ti].kind), bg)
			}
			x = body.Put(x, i, string(h.sql.lines[g.row][c]), st)
		}
	}
	h.below = len(h.segs) - last
}

// sqlSeg is one drawn row of a wrapped text: runes [from, to) of line row.
type sqlSeg struct{ row, from, to int }

// wrapSQL cuts lines into rows of at most w cells, after a space where a row
// has one. The runes stay where they are in their line, so that the colouring,
// which goes by them, needs no second lexing of the pieces.
func wrapSQL(lines [][]rune, w int) (out []sqlSeg) {
	if w <= 0 {
		return nil
	}
	for row, l := range lines {
		from := 0
		for {
			x, to, space := 0, from, -1
			for to < len(l) && x+runeWidth(l[to]) <= w {
				x += runeWidth(l[to])
				if to++; l[to-1] == ' ' {
					space = to
				}
			}
			if to < len(l) && l[to] == ' ' && to > from {
				to++ // the space after a row's last word hangs over the edge
			} else if to < len(l) && space > from {
				to = space
			}
			if to == from && to < len(l) {
				to++ // one rune wider than the whole pane
			}
			out = append(out, sqlSeg{row, from, to})
			if from = to; from >= len(l) {
				break
			}
		}
	}
	return out
}

func (h *historyModal) key(m *Model, k tea.KeyPressMsg) (tea.Cmd, bool) {
	h.msg = ""
	switch k.String() {
	case "esc":
		return nil, true
	case "up", "down", "pgup", "pgdown", "ctrl+p", "ctrl+n":
		h.lst.key(k)
		return nil, false
	case "enter":
		return h.insert(m)
	case "ctrl+r":
		return h.again(m)
	case "ctrl+s":
		h.star(m)
		return nil, false
	case "tab":
		// the filter is one line, so Tab has nothing to do in it: it
		// is the scope switch
		h.toggleScope()
		return nil, false
	case "shift+tab":
		h.toggleStarred()
		return nil, false
	case "shift+down", "shift+up":
		h.top += pick(k.String() == "shift+down", 1, -1) // drawPane bounds it
		return nil, false
	}
	before := h.filter.Text()
	h.filter.HandleKey(k)
	if h.filter.Text() != before {
		h.refilter()
	}
	return nil, false
}

func (h *historyModal) click(m *Model, x, y, clicks int, shift bool) (tea.Cmd, bool) {
	switch {
	case m.modalClose().Contains(x, y):
		return nil, true
	case h.scopeBtn.Contains(x, y):
		h.toggleScope()
		return nil, false
	case h.starsB.Contains(x, y):
		h.toggleStarred()
		return nil, false
	case h.insertB.Contains(x, y):
		return h.insert(m)
	case h.againB.Contains(x, y):
		return h.again(m)
	case h.starB.Contains(x, y):
		h.star(m)
		return nil, false
	}
	if i := h.lst.indexAt(x, y); i >= 0 {
		h.lst.cur = i
		if clicks >= 2 {
			return h.insert(m)
		}
	}
	return nil, false
}

func (h *historyModal) hover(m *Model, x, y int) {
	h.lst.hover = h.lst.indexAt(x, y)
	h.hoverBtn = -1
	for i, r := range []Rect{h.insertB, h.againB, h.starB} {
		if r.Contains(x, y) {
			h.hoverBtn = i
		}
	}
}

func (h *historyModal) wheel(m *Model, x, y, dy int) {
	if h.view.Contains(x, y) {
		h.top += dy
		return
	}
	h.lst.scroll(dy)
}

func (h *historyModal) paste(m *Model, s string) { h.filter.Insert(s); h.refilter() }

func (h *historyModal) insert(m *Model) (tea.Cmd, bool) {
	e, ok := h.current()
	if !ok {
		return nil, false
	}
	m.editor.Insert(e.SQL)
	m.focus = focusEditor
	m.drag.follow = true
	m.logf(logOk, "recalled — %s", preview(e.SQL))
	return nil, true
}

// star keeps the entry, or lets it go again. The row stays where it is, also
// in a list of the starred ones, until the list is next made: a slip of the
// key is taken back with the same key.
func (h *historyModal) star(m *Model) {
	e, ok := h.current()
	if !ok {
		return
	}
	on := !e.Star
	if _, err := m.ws.History().SetStar(e.ID(), on); err != nil {
		m.logf(logWarn, "the star is not saved: %v", err)
	}
	for _, es := range [][]userdata.Entry{h.all, h.shown} {
		for i := range es {
			if es[i].ID() == e.ID() {
				es[i].Star = on
			}
		}
	}
	h.setItems()
}

func (h *historyModal) again(m *Model) (tea.Cmd, bool) {
	e, ok := h.current()
	if !ok {
		return nil, false
	}
	st, err := m.ws.RunAgain(e.ID(), workspace.Answers{})
	var r *workspace.Refusal
	if errors.As(err, &r) && r.Params == nil && r.Ask == nil {
		// said here, where the row that can be run is an arrow away
		m.notes(st.Notes)
		h.msg = r.Note.Text
		return nil, false
	}
	m.modal = nil
	return m.ranAgain(e.ID(), workspace.Answers{}, st, err), true
}

func (m *Model) runAgain(id userdata.EntryID, ans workspace.Answers) tea.Cmd {
	st, err := m.ws.RunAgain(id, ans)
	return m.ranAgain(id, ans, st, err)
}

// ranAgain starts the run of a history entry, or puts what it asks first, as
// runEditor does.
func (m *Model) ranAgain(id userdata.EntryID, ans workspace.Answers, st workspace.Start, err error) tea.Cmd {
	var r *workspace.Refusal
	if errors.As(err, &r) && r.Params != nil {
		m.askValues(r.Params, func(m *Model, vals map[string]string) tea.Cmd {
			return m.runAgain(id, workspace.Answers{Values: vals})
		})
		return nil
	}
	if errors.As(err, &r) && r.Ask != nil {
		m.askRun(r.Ask, ans, func(m *Model, ans workspace.Answers) tea.Cmd { return m.runAgain(id, ans) })
		return nil
	}
	return m.startRun(st, err)
}
