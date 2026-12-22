package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// The keys dialog (F1, or ? outside a text field): every key the TUI
// answers, grouped by where it works — dbc web's "Keys" dialog (app.js
// KEYS), in the terminal's spellings.
//
// The list is data, not generated from the key switch: the switch is spread
// over app.go, the panes and the modals, and what a user needs is the
// phrase ("run the statement under the caret"), which the code does not
// hold. So a key added elsewhere is added here by hand, as it is to the
// README's Keys table and to dbc web's KEYS.
//
// The dialog is a read-only scroller: the rows are laid out once per draw
// into lines (a key column, then the description wrapped beside it), and
// the wheel, the arrows and PgUp/PgDn move a window over them.
//
//	┌ Keys · F1 or ? ───────────────────────── ✕ ┐
//	│ Editor                                       │
//	│   ^R              run the statement under …  │
//	│   ^⇧R · ⌥R        run every statement        │
//	│ …                                            │
//	│                     ↑↓ scroll · Esc closes   │
//	└──────────────────────────────────────────────┘

// keyGroup is one section of the dialog: a heading and its rows, each a key
// (or gesture) and what it does.
type keyGroup struct {
	name string
	rows [][2]string
}

// keyGroups is the dialog's content. Keep it in step with the README's
// "Keys" and "Mouse" tables.
var keyGroups = []keyGroup{
	{"Editor", [][2]string{
		{"^R", "run the statement under the caret (or the selection)"},
		{"^⇧R · ⌥R", "run every statement (either asks before a risky one)"},
		{"^X · ⌥X / ^⇧X", "explain · explain analyze (runs it to time each step)"},
		{"⌥E", "commit or roll back the open transaction (or click it in the status bar)"},
		{"^K", "stop the run, a connect still dialing, or the assistant's answer"},
		{"^Space", "suggestions from the schema (also as you type, and after . and ::)"},
		{"Tab · Enter · Esc", "in the suggestions: pick · pick · close"},
		{"F12", "on a table alias, a CTE name or a column the query names: go to where it is declared"},
		{"⇧F12", "highlight its uses and list them; Enter goes to one"},
		{"F2", "rename it everywhere in the statement"},
		{"^Z · ⌥Z", "undo · redo"},
		{"⌥⇧F", "format the selection, or the whole buffer (unwraps a query pasted from a log line, quotes and \\n escapes)"},
		{"name Tab", "expand the SQL snippet of that name (the suggestions list snippets too, marked §; Go ones expand in dbc web's script tabs); then Tab / ⇧Tab step through its fields, Esc ends"},
		{"⌥S", "snippets — insert one (a $SELECTION$ snippet wraps the selection), new, edit, delete"},
		{"⌥N · ⌥C", "new console · next console of the database"},
		{"right-click", "run, copy, consoles (new, rename, delete), ask the assistant"},
	}},
	{"Anywhere", [][2]string{
		{"^P", "history — insert a past statement (never runs it)"},
		{"^E", "export the result (file or clipboard)"},
		{"^O", "scripts and plugin files — run, edit ($EDITOR), make from a template, examples, trash"},
		{"^J", "pipelines & jobs — run, edit the JSON ($EDITOR), new, examples, trash"},
		{"^F", "find in the editor (the match selected; :42 goes to line 42), the results or the log · Enter / ⇧Enter next / previous · Esc closes"},
		{"⌥J", "the runs: every pipeline and job run, live and recorded; Enter opens one"},
		{"^T", "list the tables and views"},
		{"^A", "the assistant — and back"},
		{"^B", "hide the sidebar — and back (or click ‹ / ›)"},
		{"^L", "the connections list"},
		{"^G", "(inside Cats) hand the statement to an agent pane"},
		{"Tab · ⇧Tab", "next · previous pane"},
		{"F1 · ?", "this list (? outside the editor and the assistant)"},
		{"^C · ^Q", "stop what runs, else quit · quit"},
	}},
	{"Query tabs", [][2]string{
		{"⌥T · ⌥W", "new tab (its own session and console) · close the tab"},
		{"⌥1 … ⌥9", "go to tab N"},
		{"click · double-click a tab", "switch to it · rename it"},
		{"right-click a tab", "rename, close, new tab, its group, its consoles"},
		{"● · • · ◆", "running · finished in the background · a transaction is open"},
		{"⌥G", "tab groups: add the tab to one, remove it, each group's menu"},
		{"automatic groups", "2+ tabs: one per connection, named short (repm) · rename keeps it · ungroup stops it"},
		{"click · right-click a group's chip", "fold or unfold it · its menu (new tab in it, rename, ungroup…)"},
		{"[name] · right-click +", "a connection group with no tab: click opens one · a new tab in any group"},
	}},
	{"Scripts browser (^O)", [][2]string{
		{"Enter · double-click", "run it · edit it (an example: copy it; a trashed one: restore it)"},
		{"e", "edit in $VISUAL / $EDITOR (else vi); dbc checks it when the editor exits"},
		{"n · d", "new from a template · duplicate (an example: copy into your scripts)"},
		{"r · F2 · Del · x", "rename · rename · move to the trash · the same"},
		{"y · t", "copy its path · show or hide the Trash"},
		{"/ · Esc", "filter by name and description · back to the list, then close"},
		{"right-click", "everything above for the row"},
		{"Plugins section", "your pipeline plugins (plugins_dir): Enter edits one; on return it is checked and loaded (n: new from an example)"},
	}},
	{"Pipelines & jobs (^J)", [][2]string{
		{"Enter · p", "run it (asks for a parameter with no default) · run it, asking for every parameter"},
		{"e · double-click", "edit the JSON in $VISUAL / $EDITOR; dbc checks it when the editor exits (an example: copy it first)"},
		{"n · d", "new pipeline or job · duplicate (an example: copy it into yours)"},
		{"r · F2 · Del · x", "rename · rename · move to the trash · the same"},
		{"h · ⌥J", "its runs · every run"},
		{"y · t · /", "copy its path · show or hide the Trash · filter"},
		{"right-click", "everything above for the row"},
	}},
	{"Runs (⌥J) and a run", [][2]string{
		{"Enter · ⌫", "open the run: its pipelines, fragments and nodes, live · back to the list"},
		{"↑↓ · Enter · ← →", "move · fold or unfold · fold (or go up) · unfold"},
		{"^K", "stop the run (a run another process runs: says where to stop it)"},
		{"y · Y", "copy the run's id · the run as text (as dbc run show prints it)"},
		{"a · /", "(the list) every run, not only one job's · filter"},
		{"● nightly 3m12s", "(status bar) a run going here — click it to open the run"},
	}},
	{"Results grid", [][2]string{
		{"arrows · ⇧arrows", "move · extend the range"},
		{"Enter · double-click", "inspect the value"},
		{"y · Y · c", "copy the value or range · the row · the copy menu"},
		{"< · > · =", "narrow · widen · fit the column"},
		{"- · +", "hide the column (or the range's) · show every hidden one"},
		{"t", "transpose — each row a column; copies and exports follow"},
		{"o · s · click a header", "sort by the cursor's column, or the one clicked: ascending, descending, off"},
		{"/ · ^F · n · N", "find a cell by its text (Enter / ⇧Enter step, Esc closes) · next · previous match"},
		{"p", "the plan, when there is one"},
		{"[ · ]", "a script's previous · next shown result (or click a number on the title)"},
		{"{ · }", "the connection's previous · next result tab (or click one on the bottom border)"},
		{"P · x", "pin the result tab — the next run opens a new one — or unpin it · close it"},
		{"r", "rerun the result tab's query into that tab, pinned or not (a write asks first) — or click its ↻"},
		{"S", "share the result tab with the assistant (✦: it goes with every question; needs ai_rows) — or stop"},
		{"right-click a result tab", "rerun, pin or unpin, share, close, close the unpinned ones"},
		{"z", "give the results the whole column — and back"},
	}},
	{"Plan", [][2]string{
		{"1 · 2 · 3 · v", "tree · flame graph · insights · next view"},
		{"m", "size by the next metric (time, cost, rows)"},
		{"↑↓ · Enter", "walk the steps · fold"},
		{"e · a", "explain again (compares) · explain analyze"},
		{"y · Y", "copy as text · the engine's own output"},
		{"b · c", "open in the browser · the plan menu (PDF, PNG, JPEG, Mermaid)"},
		{"A", "send to the chat (✦ Chat): the plan goes with every question, and a question about it is drafted"},
		{"p", "back to the results"},
		{"{ · } · P · s · x", "result tabs, as in the grid"},
	}},
	{"Log", [][2]string{
		{"y · x", "copy the connection's log · clear it (or ⧉ copy / ✕ clear on its title)"},
		{"↑↓ · PgUp/PgDn · g/G", "scroll · to the top / the newest line"},
		{"/ · ^F · n · N", "find a line by its text (lit where it is) · next · previous match"},
	}},
	{"Sidebar", [][2]string{
		{"Enter · click", "connect · preview a table's rows"},
		{"x", "(connections) disconnect"},
		{"r", "(connections) refresh: read its databases, schemas and tables again"},
		{"a · + · e", "(connections) add a connection · add one, or start Postgres in Docker · edit the one under the cursor"},
		{"right-click", "(connections) connect, refresh, edit, remove, add; dump a Postgres database; stop a Postgres in Docker container"},
		{"● · ○", "(connections) this tab's connection · another tab's"},
		{"d · s", "(tables) pick a database · a schema"},
		{"c · e", "(tables) show its columns · diagram it (ERD)"},
		{"#", "(tables) show or hide row counts (an exact count(*) per table)"},
		{"t · v · f", "(tables) fold or show the Tables · Views · Routines sections (routines are read only once shown)"},
		{"Enter · click", "(tables) on a section's ▾/▸ header: fold or show it"},
		{"D", "(views) show its DDL — y copies it, i inserts it in the editor"},
		{"/", "(tables) find in the shown sections: type to narrow the list · Enter previews · Esc clears"},
		{"Enter · 2×click", "(routines) show its DDL — y copies it, i inserts it in the editor"},
	}},
	{"Assistant", [][2]string{
		{"Enter · ⇧Enter", "send · new line"},
		{"^K", "stop the answer"},
		{"Esc", "back to the editor"},
	}},
}

// helpModal is the keys dialog.
//
// It filters (N-293): about 130 rows are too many to scroll for one key,
// so typing narrows them to the rows whose key or description holds the
// text, any case, each under its group's heading — "sort" finds the
// grid's o and the header click, "copy" every copy key. The letters are
// the filter's, so the dialog scrolls by the arrows, PgUp/PgDn and
// Home/End only; Esc clears a filter first and closes the dialog
// second.
type helpModal struct {
	modalBase
	top    int
	lines  []helpLine
	view   Rect
	filter *editor // the filter line, made on open
}

// helpLine is one laid-out line: a group heading, or a row's key (on its
// first line only) and a slice of its wrapped description.
type helpLine struct {
	head, key, what string
}

// keyColW is the key column's width — wide enough for the longest key in
// keyGroups, so the descriptions line up.
const keyColW = 28

func (m *Model) openHelp() { m.openModal(&helpModal{filter: newEditor(true)}) }

// helpMatch reports whether a row holds q (folded), in its key or its
// description.
func helpMatch(r [2]string, q string) bool {
	return q == "" || containsFold(r[0], q) || containsFold(r[1], q)
}

func (h *helpModal) title() string { return "Keys · F1 or ?" }

func (h *helpModal) size(w, hh int) (int, int) {
	return min(max(64, w*2/3), 100), max(12, hh*4/5)
}

// layout wraps the groups for a body of width w. Done per draw: it is a few
// dozen rows, and a resize changes the wrap.
func (h *helpModal) layout(w int) {
	h.lines = h.lines[:0]
	descW := max(10, w-keyColW-2)
	q := ""
	if h.filter != nil {
		q = foldLower(strings.TrimSpace(h.filter.Text()))
	}
	for _, g := range keyGroups {
		var rows [][2]string
		for _, r := range g.rows {
			if helpMatch(r, q) || (q != "" && containsFold(g.name, q)) {
				rows = append(rows, r)
			}
		}
		if len(rows) == 0 {
			continue // a group with no match goes, heading and all
		}
		if len(h.lines) > 0 {
			h.lines = append(h.lines, helpLine{})
		}
		h.lines = append(h.lines, helpLine{head: g.name})
		for _, r := range rows {
			for i, part := range wrap(r[1], descW) {
				l := helpLine{what: part}
				if i == 0 {
					l.key = r[0]
				}
				h.lines = append(h.lines, l)
			}
		}
	}
}

func (h *helpModal) draw(m *Model, s Surface) *caret {
	bg := m.st.panel
	// the filter line on the first row, the keys below it
	fl := s.Sub(Rect{1, 0, s.W() - 3, 1})
	fl.Fill(m.st.raised)
	fl.Put(1, 0, "⌕", m.st.raised.WithFg(m.st.accent.Fg))
	var cur *caret
	if h.filter != nil {
		h.filter.placeholder = "type to filter the keys"
		if cx, cy, ok := h.filter.Draw(fl.Sub(Rect{3, 0, max(fl.W()-4, 1), 1}), m.st, m.st.raised, [2]int{}, true); ok {
			cur = &caret{cx, cy}
		}
	}
	body := s.Sub(Rect{1, 1, s.W() - 3, s.H() - 2})
	h.view = body.Rect()
	h.layout(body.W())
	if len(h.lines) == 0 {
		body.Put(2, 0, "no key matches — Esc clears the filter", onBg(m.st.muted, bg))
	}
	h.top = max(0, min(h.top, len(h.lines)-body.H()))
	for y := 0; y < body.H() && h.top+y < len(h.lines); y++ {
		l := h.lines[h.top+y]
		if l.head != "" {
			body.Put(0, y, l.head, onBg(m.st.accent, bg).Bold())
			continue
		}
		body.Put(2, y, truncate(l.key, keyColW-1), onBg(m.st.titleFocus, bg))
		body.Put(keyColW+2, y, l.what, onBg(m.st.base, bg))
	}
	if len(h.lines) > body.H() {
		drawVBar(s.Sub(Rect{s.W() - 1, 1, 1, s.H() - 2}), m.st, h.top, body.H(), len(h.lines))
	}
	s.PutRight(s.W()-1, s.H()-1, "type to filter · ↑↓ PgUp PgDn scroll · Esc closes", onBg(m.st.muted, bg))
	return cur
}

func (h *helpModal) key(m *Model, k tea.KeyPressMsg) (tea.Cmd, bool) {
	switch k.String() {
	case "esc":
		if h.filter != nil && h.filter.Text() != "" {
			h.filter.SetText("")
			h.top = 0
			return nil, false
		}
		return nil, true
	case "f1", "enter":
		return nil, true
	case "up":
		h.top = max(h.top-1, 0)
		return nil, false
	case "down":
		h.top++ // clamped by the next draw
		return nil, false
	case "pgup":
		h.top = max(h.top-h.view.H, 0)
		return nil, false
	case "pgdown":
		h.top += h.view.H
		return nil, false
	case "home":
		h.top = 0
		return nil, false
	case "end":
		h.top = len(h.lines)
		return nil, false
	}
	if h.filter == nil {
		return nil, false
	}
	before := h.filter.Text()
	h.filter.HandleKey(k)
	if h.filter.Text() != before {
		h.top = 0 // a new filter starts at its first match
	}
	return nil, false
}

// paste puts pasted text in the filter.
func (h *helpModal) paste(m *Model, s string) {
	if h.filter != nil {
		h.filter.Insert(strings.TrimSpace(strings.ReplaceAll(s, "\n", " ")))
		h.top = 0
	}
}

func (h *helpModal) click(m *Model, x, y, clicks int, shift bool) (tea.Cmd, bool) {
	return nil, m.modalClose().Contains(x, y)
}

func (h *helpModal) wheel(m *Model, x, y, dy int) { h.top = max(h.top+dy, 0) }
