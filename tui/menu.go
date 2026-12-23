package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/erd"
	"github.com/rohanthewiz/dbc/workspace"
)

// menu is a floating list of actions: every right-click menu, the ⧉ Copy
// dropdown, and the connection picker.
//
// Following cats-todo's grammar for context menus:
//   - The click that opens a menu first moves the cursor onto what was
//     clicked, so the menu and the keyboard act on the same thing.
//   - Rows that cannot run right now stay VISIBLE, drawn dim, and picking one
//     says why in the log instead of silently doing nothing — a silent no-op
//     reads exactly like a click the terminal dropped.
//   - Separators are headings, not just lines, when a group needs a name
//     ("copy result as").
type menu struct {
	items []menuItem
	cur   int
	top   int  // the first item drawn: a menu taller than the screen scrolls
	rect  Rect // as last drawn; items from top on occupy rows rect.Y+1 …
	x, y  int  // where it was opened
	// keys are keys this menu answers itself rather than closing on —
	// the quit confirm's ^Q or ^C pressed again (quitCmd). Most menus
	// have none.
	keys map[string]func(*Model) tea.Cmd
}

// menuItem is one row.
type menuItem struct {
	label string
	key   string               // key hint, drawn right-aligned
	act   func(*Model) tea.Cmd // nil for a heading
	why   string               // non-empty: disabled, and this says why
	head  bool                 // a heading/separator row, not pickable
}

func heading(label string) menuItem { return menuItem{label: label, head: true} }

// openMenu shows items at (x, y), with the cursor on the first pickable row.
func (m *Model) openMenu(x, y int, items []menuItem) {
	mn := &menu{items: items, x: x, y: y, cur: -1}
	mn.step(1)
	m.menu = mn
}

// step moves the cursor to the next pickable row in direction d.
func (mn *menu) step(d int) {
	n := len(mn.items)
	for i := 1; i <= n; i++ {
		j := ((mn.cur+d*i)%n + n) % n
		if !mn.items[j].head {
			mn.cur = j
			return
		}
	}
}

// itemAt returns the item index drawn at screen row y, or -1.
func (mn *menu) itemAt(y int) int {
	if y <= mn.rect.Y || y > mn.rect.Y+mn.shown() {
		return -1
	}
	if i := y - mn.rect.Y - 1 + mn.top; i < len(mn.items) && !mn.items[i].head {
		return i
	}
	return -1
}

// shown is how many items the menu had room for when last drawn.
func (mn *menu) shown() int { return max(mn.rect.H-2, 0) }

// scroll moves the items under the wheel. The cursor goes along where it would
// be left behind: it is what draw keeps in view.
func (mn *menu) scroll(d int) {
	if mn.shown() == 0 || mn.cur < 0 {
		return // a screen of two lines, or a menu of headings: no row to go to
	}
	mn.top = max(0, min(mn.top+d, len(mn.items)-mn.shown()))
	for mn.cur < mn.top || mn.cur < len(mn.items) && mn.items[mn.cur].head {
		mn.cur++
	}
	for mn.cur >= mn.top+mn.shown() || mn.items[mn.cur].head {
		mn.cur--
	}
}

// menuKey handles keys while a menu is open. Anything it does not know
// closes the menu, the way Esc would, so a stray key never leaves a menu
// floating over what the user went back to.
func (m *Model) menuKey(k tea.KeyPressMsg) tea.Cmd {
	switch k.String() {
	case "up", "k", "shift+tab":
		m.menu.step(-1)
	case "down", "j", "tab":
		m.menu.step(1)
	case "enter", "space":
		return m.menuPick(m.menu.cur)
	default:
		act := m.menu.keys[k.String()]
		m.menu = nil
		if act != nil {
			return act(m)
		}
	}
	return nil
}

// menuPick runs item i and closes the menu.
func (m *Model) menuPick(i int) tea.Cmd {
	mn := m.menu
	m.menu = nil
	if mn == nil || i < 0 || i >= len(mn.items) {
		return nil
	}
	it := mn.items[i]
	if it.head || it.act == nil {
		return nil
	}
	if it.why != "" {
		m.log(logWarn, it.why)
		return nil
	}
	return it.act(m)
}

// draw paints the menu, placed below-right of where it was opened and
// flipped up or left when that would run off the screen.
func (mn *menu) draw(c *Canvas, st styles) {
	w := 0
	for _, it := range mn.items {
		iw := width(it.label) + 4
		if it.key != "" {
			iw += width(it.key) + 3
		}
		w = max(w, iw)
	}
	w = min(w, c.W)
	h := min(len(mn.items)+2, c.H)
	x, y := mn.x, mn.y
	if x+w > c.W {
		x = max(c.W-w, 0)
	}
	if y+h > c.H {
		y = max(mn.y-h+1, 0)
	}
	mn.rect = Rect{x, y, w, h}
	n := mn.shown()
	mn.top = max(0, min(max(mn.top, mn.cur-n+1), mn.cur, len(mn.items)-n))
	if mn.top > 0 && mn.top == mn.cur && mn.items[mn.top-1].head && n > 1 {
		mn.top-- // the heading over the cursor's row, which it never is on itself
	}

	s := c.Sub(mn.rect)
	bg := st.raised
	s.Fill(bg)
	s.Box(onBg(st.borderFocus, bg), "", bg)
	// what is past the edges, said on them
	if mn.top > 0 {
		s.PutRight(w-2, 0, fmt.Sprintf(" ▲ %d more ", mn.top), onBg(st.accent, bg))
	}
	if below := len(mn.items) - mn.top - n; below > 0 {
		s.PutRight(w-2, h-1, fmt.Sprintf(" ▼ %d more ", below), onBg(st.accent, bg))
	}
	for i := mn.top; i < mn.top+n; i++ {
		it := mn.items[i]
		row := s.Sub(Rect{1, i - mn.top + 1, w - 2, 1})
		switch {
		case it.head:
			label := " " + it.label + " "
			if it.label == "" {
				label = ""
			}
			rule := strings.Repeat("─", max(row.W(), 0))
			row.Put(0, 0, rule, onBg(st.border, bg))
			row.Put(1, 0, label, onBg(st.muted, bg).Italic())
		default:
			rs := bg
			if i == mn.cur {
				rs = st.buttonHover
			}
			if it.why != "" {
				rs = rs.WithFg(st.muted.Fg).Dim()
			}
			row.Fill(rs)
			row.Put(1, 0, it.label, rs)
			if it.key != "" {
				ks := rs
				if i != mn.cur {
					ks = rs.WithFg(st.muted.Fg)
				}
				row.PutRight(row.W()-1, 0, it.key, ks)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// The menus
// ---------------------------------------------------------------------------

// noResult is the reason copy/export rows are dim before anything has run.
const noResult = "nothing to copy yet — run a query first"

// copyItems lists the formats a copy can take, for a scope that is either
// the selection or the whole result.
func copyItems(whole bool, why string) []menuItem {
	mk := func(label string, f copyFormat) menuItem {
		return menuItem{label: label, why: why, act: func(m *Model) tea.Cmd { return m.copyGrid(f, whole) }}
	}
	return []menuItem{
		mk("Table for Teams / Outlook / Docs (HTML)", copyHTML),
		mk("Markdown table", copyMarkdown),
		mk("CSV", copyCSV),
		mk("TSV (pastes into a spreadsheet)", copyTSV),
		mk("JSON", copyJSON),
		mk("SQL INSERTs", copyInserts),
	}
}

// copyInItem is the row for a column as the list of an IN: the selection's,
// when it is of one column, else the cursor's whole.
func copyInItem(g *grid, why string) menuItem {
	if g.sel {
		if _, c0, _, c1 := g.bounds(); c1 > c0 && why == "" {
			why = "pick cells of one column"
		}
		return menuItem{label: "SQL IN (…)", why: why, act: func(m *Model) tea.Cmd { return m.copyGrid(copyIn, false) }}
	}
	return menuItem{label: "SQL IN (…) of " + g.colName(g.cur.col), why: why, act: func(m *Model) tea.Cmd { return m.copyColumnIn() }}
}

// copyHead is a copy heading, saying "transposed" while the grid is — the
// copies come out on their side then, and the menu says so before the
// paste does ("copy selection, transposed, as", dbc web's words).
func copyHead(g *grid, head string) string {
	if !g.flip {
		return head
	}
	return strings.TrimSuffix(head, " as") + ", transposed, as"
}

// openGridMenu is the results pane's context menu.
func (m *Model) openGridMenu(x, y int) {
	why := ""
	if m.ws.LastResult() == nil {
		why = noResult
	}
	g := m.grid
	var items []menuItem
	if g.sel {
		r0, c0, r1, c1 := g.bounds()
		items = append(items,
			menuItem{label: fmt.Sprintf("Copy %d×%d cells", r1-r0+1, c1-c0+1), key: menuKeyOf("copy"), why: why,
				act: func(m *Model) tea.Cmd { return m.copyGrid(copyText, false) }},
			heading(copyHead(g, "copy selection as")))
		items = append(items, copyItems(false, why)...)
		items = append(items, copyInItem(g, why))
	} else {
		items = append(items,
			menuItem{label: "Copy value", key: menuKeyOf("copy"), why: why,
				act: func(m *Model) tea.Cmd { return m.copyGrid(copyText, false) }},
			menuItem{label: "Copy row", key: menuKeyOf("copy-row"), why: why,
				act: func(m *Model) tea.Cmd { return m.copyRow(copyText) }},
			menuItem{label: "Inspect value", key: menuKeyOf("inspect"), why: why,
				act: func(m *Model) tea.Cmd { m.openInspect(); return nil }})
		if l, ok := m.refHere(); ok {
			items = append(items, menuItem{label: "Go to " + l.Label, key: menuKeyOf("go-ref"), why: l.Why,
				act: func(m *Model) tea.Cmd { return m.followRef() }})
		}
	}
	items = append(items, heading(copyHead(g, "copy whole result as")))
	items = append(items, copyItems(true, why)...)
	if !g.sel {
		items = append(items, copyInItem(g, why))
	}
	flipLabel := "Transpose (each row a column)"
	if g.flip {
		flipLabel = "Turn upright (rows across)"
	}
	items = append(items,
		heading(""),
		menuItem{label: "Sort by this column", why: why,
			act: func(m *Model) tea.Cmd { m.grid.Sort(m.grid.cur.col); return nil }},
		// no why: turning the grid with no result sets the orientation the
		// next one arrives in, as in dbc web
		menuItem{label: flipLabel, key: menuKeyOf("transpose"), act: func(m *Model) tea.Cmd { return m.transposeGrid() }},
	)
	items = append(items, columnItems(g, why)...)
	items = append(items, heading("rows"))
	items = append(items, m.filterItems(why)...)
	if m.planv.plan != nil {
		items = append(items, heading(""),
			menuItem{label: "◈ Show the plan", key: menuKeyOf("show-plan"), act: func(m *Model) tea.Cmd { m.resTab = tabPlan; return nil }})
	}
	// the result tab this result is in: keep it (pin) or let it go
	if rt := m.resultTabItems(); len(rt) > 0 {
		items = append(items, heading(""))
		items = append(items, rt...)
	}
	// a cut result's: the ways to the rest of it
	if rest := m.restItems(); len(rest) > 0 {
		items = append(items, heading(cutTitle(m.ws.LastResult())))
		items = append(items, rest...)
	}
	items = append(items,
		heading(""),
		menuItem{label: "Export to file…", key: menuKeyOf("export"), why: why,
			act: func(m *Model) tea.Cmd { m.openExport(); return nil }},
		menuItem{label: "✦ Ask the assistant about this result", key: menuKeyOf("chat"), why: why,
			act: func(m *Model) tea.Cmd { return m.askAbout("Explain this result — anything notable in it?") }},
	)
	m.openMenu(x, y, items)
}

// maxShowItems bounds the per-column "Show …" rows, so hiding forty columns
// of a wide table does not grow a menu taller than the screen; "Show all"
// is always there for the rest.
const maxShowItems = 8

// columnItems are the grid menu's column rows: hide the cursor's column (or
// the range's columns), fit its width, and bring hidden ones back — each by
// name, since after hiding several the user remembers names, not positions.
func columnItems(g *grid, why string) []menuItem {
	_, c0, _, c1 := g.bounds()
	hide := "Hide column " + g.colName(g.cur.col)
	if g.sel && c1 > c0 {
		hide = "Hide " + plural(c1-c0+1, "column")
	}
	hideWhy := why
	if hideWhy == "" && c1-c0+1 >= g.Cols() {
		hideWhy = "can't hide every column — at least one has to stay"
	}
	fit := "Fit column to its content"
	if g.flip {
		fit = "Fit the rows to their content" // every record shares one width
	}
	items := []menuItem{
		{label: hide, key: menuKeyOf("hide-col"), why: hideWhy,
			act: func(m *Model) tea.Cmd { m.hideColumns(); return nil }},
		{label: fit, key: menuKeyOf("fit-col"), why: why,
			act: func(m *Model) tea.Cmd { m.grid.Fit(m.grid.cur.col); return nil }},
	}
	hidden := g.HiddenCols()
	if len(hidden) == 0 {
		return items
	}
	items = append(items, heading("hidden columns"))
	for i, rc := range hidden {
		if i == maxShowItems {
			items = append(items, menuItem{label: fmt.Sprintf("  … and %d more", len(hidden)-i), why: "use Show all"})
			break
		}
		items = append(items, menuItem{label: "Show " + g.res.Columns[rc],
			act: func(m *Model) tea.Cmd { m.grid.Show(rc); return nil }})
	}
	return append(items, menuItem{label: "Show all columns", key: menuKeyOf("show-cols"),
		act: func(m *Model) tea.Cmd { m.showAllColumns(); return nil }})
}

// openCopyMenu is the ⧉ Copy toolbar dropdown: the whole result, by format.
func (m *Model) openCopyMenu(x, y int) {
	why := ""
	if m.ws.LastResult() == nil {
		why = noResult
	}
	g := m.grid
	items := []menuItem{heading(copyHead(g, "copy result as"))}
	items = append(items, copyItems(!g.sel, why)...)
	items = append(items, copyInItem(g, why))
	if g.sel {
		items[0] = heading(copyHead(g, "copy selection as"))
		items = append(items, heading(copyHead(g, "copy whole result as")))
		items = append(items, copyItems(true, why)...)
	}
	m.openMenu(x, y, items)
}

// openEditorMenu is the editor's context menu.
func (m *Model) openEditorMenu(x, y int) {
	sel, _, _ := m.editor.Selection()
	noSel := ""
	if sel == "" {
		noSel = "nothing is selected"
	}
	fmtWhy := ""
	if m.editor.Empty() {
		fmtWhy = "nothing to format — type or paste a query first"
	}
	// Undo and Redo dim when their stack is empty, as dbc web's rows do
	undoWhy, redoWhy := "", ""
	if !m.editor.CanUndo() {
		undoWhy = "nothing to undo"
	}
	if !m.editor.CanRedo() {
		redoWhy = "nothing to redo"
	}
	// Stop is live while ^K would stop something: a run, or failing that a
	// connect still dialing (cancelRun → Workspace.Cancel takes both) —
	// dbc web's "nothing is running or connecting"
	stopWhy := ""
	if _, dialing := m.ws.Connecting(); !m.ws.Busy() && !dialing {
		stopWhy = "nothing is running or connecting"
	}
	stmts, tag := m.stmtsToRun()
	runWhy := ""
	if len(stmts) == 0 {
		runWhy = "nothing to run — type a query first"
	}
	// Run all is offered only when it differs from Run: with one statement
	// in the buffer, or a selection already covering all of them, the two
	// rows would do the same thing.
	allStmts, allLabel := m.allStmts()
	allWhy := ""
	switch {
	case len(allStmts) == 0:
		allWhy, allLabel = "nothing to run — type a query first", "all"
	case len(allStmts) == 1:
		allWhy, allLabel = "the buffer holds one statement — ^R runs it", "all"
	case slices.Equal(allStmts, stmts):
		allWhy = "the selection already covers every statement"
	}
	m.openMenu(x, y, append([]menuItem{
		{label: "▶ Run " + orDefault(tag, "statement"), key: menuKeyOf("run"), why: runWhy,
			act: func(m *Model) tea.Cmd { return m.runQuery() }},
		{label: "▶ Run " + allLabel, key: menuKeyOf("run-all"), why: allWhy,
			act: func(m *Model) tea.Cmd { return m.runAll() }},
		{label: "■ Stop", key: menuKeyOf("stop"), why: stopWhy, act: func(m *Model) tea.Cmd { return m.cancelRun() }},
		{label: "◈ Explain " + orDefault(tag, "statement"), key: menuKeyOf("explain"), why: runWhy,
			act: func(m *Model) tea.Cmd { return m.explainQuery(false) }},
		{label: "◈ Explain analyze (runs it, timed)", key: menuKeyOf("analyze"), why: runWhy,
			act: func(m *Model) tea.Cmd { return m.explainQuery(true) }},
		heading(""),
		{label: "Copy", why: noSel, act: func(m *Model) tea.Cmd {
			s, _, _ := m.editor.Selection()
			return m.copyString(s, "the selection")
		}},
		{label: "Cut", why: noSel, act: func(m *Model) tea.Cmd {
			s, _, _ := m.editor.Selection()
			m.editor.Backspace()
			return m.copyString(s, "the selection")
		}},
		// the clipboard is read for the row (paste.go); the terminal's own
		// paste key needs no menu, so no key hint
		{label: "Paste", act: func(m *Model) tea.Cmd { return m.menuPaste() }},
		{label: "Select all", key: menuKeyOf("select-all"), act: func(m *Model) tea.Cmd { m.editor.SelectAll(); return nil }},
		{label: "Undo", key: menuKeyOf("undo"), why: undoWhy, act: func(m *Model) tea.Cmd { m.editor.Undo(); return nil }},
		{label: "Redo", key: menuKeyOf("redo"), why: redoWhy, act: func(m *Model) tea.Cmd { m.editor.Redo(); return nil }},
		{label: formatLabel(sel), key: menuKeyOf("format"), why: fmtWhy, act: func(m *Model) tea.Cmd { return m.formatQuery() }},
		// with a selection the dialog's pick wraps it ($SELECTION$), so the
		// row says what it will do
		{label: snippetLabel(sel), key: menuKeyOf("snippets"), act: func(m *Model) tea.Cmd { m.openSnippets(); return nil }},
		heading(""),
		{label: "History…", key: menuKeyOf("history"), act: func(m *Model) tea.Cmd { m.openHistory(); return nil }},
		// the right-click put the caret where it was clicked, so the
		// suggestions are for that spot
		{label: "Suggest…", key: menuKeyOf("suggest"), act: func(m *Model) tea.Cmd { return m.openCompletion(true) }},
		{label: "✦ Ask the assistant about this query", key: menuKeyOf("chat"), why: runWhy,
			act: func(m *Model) tea.Cmd { return m.askAbout("Explain this query.") }},
	}, append(m.symbolMenuItems(), m.consoleMenuItems()...)...))
}

// openConnMenu lists the connections; picking one connects. While the
// sidebar is on (or dialing) a connection, Disconnect leads, then Refresh:
// the actions on that row the list itself does not offer. Last come the
// connection form's rows (connform.go): edit and remove target, the row
// right-clicked ("" from the toolbar or off the rows), and add.
//
// Refresh re-reads the sidebar's own connection whichever row was
// right-clicked, as Disconnect leaves it, so its label names that
// connection. Mid-dial it is shown but says why it cannot run: the
// schemas are being read for the first time already.
func (m *Model) openConnMenu(x, y int, target string) {
	var items []menuItem
	if on := m.connOn(); on != "" {
		refreshWhy := ""
		if name, dialing := m.ws.Connecting(); dialing {
			refreshWhy = "still connecting to " + name + " — its schemas are being read now"
		}
		items = append(items,
			menuItem{label: "⏏ Disconnect " + on, key: menuKeyOf("disconnect"),
				act: func(m *Model) tea.Cmd { return m.disconnect(x, y) }},
			menuItem{label: "↻ Refresh " + on, key: menuKeyOf("refresh"), why: refreshWhy,
				act: func(m *Model) tea.Cmd { return m.refreshCatalog() }})
	}
	items = append(items, heading("connect to"))
	active := m.baseOf(m.ws.Active())
	for _, c := range m.cfg.Connections {
		name := c.Name
		label := "  " + name
		if active != "" && name == active {
			label = "● " + name
		}
		items = append(items, menuItem{label: label, key: c.Driver,
			act: func(m *Model) tea.Cmd { return m.setActive(name) }})
	}
	m.openMenu(x, y, append(items, m.connMenuItems(target, x, y)...))
}

// openTableMenu is the tables list's context menu. onRow says the click
// landed on a table or view; off one, the table rows stay visible but dim,
// so the menu reads the same wherever the pane was clicked. On a view,
// "Show DDL" is live too. The sections' folds follow, then the
// navigator's pickers, live wherever the connection has them.
func (m *Model) openTableMenu(x, y int, onRow bool) {
	if _, ok := m.currentRoutine(); ok && onRow {
		m.openRoutineMenu(x, y, onRow) // a routine's row (routines.go)
		return
	}
	if c, ok := m.currentColumn(); ok && onRow {
		m.openColumnMenu(x, y, c) // a column of an open table (tablecols.go)
		return
	}
	noView := "right-click a view for this"
	if _, ok := m.currentView(); ok && onRow {
		noView = ""
	}
	name, noTable := "", "right-click a table for this"
	if t, ok := m.currentTable(); ok && onRow {
		name, noTable = t, ""
	}
	noTables := ""
	if m.tableRowsTotal() == 0 { // the catalog's, not the filter's
		noTables = "no tables listed"
	}
	// the counts' switch, worded as what picking it does
	countsLabel := "Show row counts"
	if m.ws.RowCountsShown() {
		countsLabel = "Hide row counts"
	}
	items := []menuItem{
		{label: "Preview rows", key: "2×click", why: noTable, act: func(m *Model) tea.Cmd { return m.tablePicked() }},
		m.openTableItem(name, noTable),
		{label: "Show columns", key: menuKeyOf("columns"), why: noTable, act: func(m *Model) tea.Cmd { return m.tableColumns() }},
		{label: "Show DDL", key: menuKeyOf("ddl"), why: noView, act: func(m *Model) tea.Cmd { return m.viewDDLPicked() }},
		{label: "Diagram around it (ERD)", key: menuKeyOf("erd"), why: noTable, act: func(m *Model) tea.Cmd { return m.tableDiagram() }},
		{label: "Diagram all tables (ERD)", why: noTables, act: func(m *Model) tea.Cmd { return m.diagram(erd.Selection{}, false) }},
		{label: "Copy ERD as Mermaid", why: noTables, act: func(m *Model) tea.Cmd { return m.diagram(erd.Selection{}, true) }},
		{label: "Insert name at the caret", why: noTable, act: func(m *Model) tea.Cmd {
			m.editor.Insert(name)
			m.focus = focusEditor
			return nil
		}},
		{label: "Copy name", why: noTable, act: func(m *Model) tea.Cmd { return m.copyString(name, "the table name") }},
		{label: countsLabel, key: menuKeyOf("counts"), act: func(m *Model) tea.Cmd { return m.toggleRowCounts() }},
		{label: m.sectionLabel(workspace.SectionTables, "tables"), key: menuKeyOf("sec-tables"),
			act: func(m *Model) tea.Cmd { return m.toggleSection(workspace.SectionTables) }},
		{label: m.sectionLabel(workspace.SectionViews, "views"), key: menuKeyOf("sec-views"),
			act: func(m *Model) tea.Cmd { return m.toggleSection(workspace.SectionViews) }},
		{label: m.sectionLabel(workspace.SectionRoutines, "routines"), key: menuKeyOf("sec-routines"), why: m.noRoutinesWhy(),
			act: func(m *Model) tea.Cmd { return m.toggleRoutines() }},
		{label: "Find by name…", key: menuKeyOf("find-table"), act: func(m *Model) tea.Cmd { m.openTableFind(); return nil }},
	}
	m.openMenu(x, y, append(items, m.navMenuItems()...))
}

// navMenuItems are the navigator's pickers, under a rule, for the Tables
// pane's menus — the tables' and the routines' alike, since the database
// and schema picked are those of both lists. None on a driver without
// either picker.
func (m *Model) navMenuItems() []menuItem {
	var items []menuItem
	if dbRow, schemaRow := m.navRows(); dbRow || schemaRow {
		dbWhy, schemaWhy := "", ""
		if !dbRow {
			dbWhy = m.pickWhy("databases")
		}
		if !schemaRow {
			schemaWhy = m.pickWhy("schemas")
		}
		items = append(items, heading(""),
			menuItem{label: "Switch database…", key: menuKeyOf("database"), why: dbWhy,
				act: func(m *Model) tea.Cmd { m.openDatabasePicker(); return nil }},
			menuItem{label: "Pick schema…", key: menuKeyOf("schema"), why: schemaWhy,
				act: func(m *Model) tea.Cmd { m.openSchemaPicker(); return nil }})
	}
	return items
}

// openLogMenu is the log's context menu. Both rows act on the log on
// screen — the connection's (logs.go) — as its title's ⧉ copy and ✕ clear
// do.
func (m *Model) openLogMenu(x, y int) {
	m.openMenu(x, y, []menuItem{
		{label: "Copy log", key: menuKeyOf("copy-log"), act: func(m *Model) tea.Cmd { return m.copyLog() }},
		{label: "Clear log", key: menuKeyOf("clear-log"), act: func(m *Model) tea.Cmd { return m.clearLog() }},
		heading(""),
		{label: pick(m.logFolded(), "Open the log", "Fold the log to one line"), key: menuKeyOf("log-fold"),
			act: func(m *Model) tea.Cmd { return m.toggleLog() }},
	})
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}
