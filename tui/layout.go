package tui

import (
	"fmt"
	"image/color"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/commands"
	"github.com/rohanthewiz/dbc/explain"
	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/theme"
	"github.com/rohanthewiz/dbc/userdata"
)

// layout is where everything is on the current frame. It is computed once
// per frame from the window size and the user's splitter positions, and it
// is the ONLY source of geometry: drawing reads it to know where to paint,
// and mouse handling reads the same value to know what was clicked.
//
//	row 0      ┌ toolbar: dbc │ ▶ Run ■ Stop ⧉ Copy ▾ …            ● conn ▾ ┐
//	           ├──────────┬───────────────────────────────┬─────────────────┤
//	           │ Conns    │ Query (editor)                │ Assistant       │
//	           │          ├───────── splitEd ─────────────┤ (when open)     │
//	           ├ Tables   │ Results (grid)                │                 │
//	           │          ├───────── splitLog ────────────┤                 │
//	           │          │ Log                           │                 │
//	           ├─splitSide┴───────────────────────────────┴─splitChat───────┤
//	row h-1    └ status: conn │ 8 rows in 1.2ms │ hints                     ┘
//
// The splitters are the pane borders themselves: grabbing the line between
// two panes and dragging it resizes them, which is what a border invites.
type layout struct {
	toolbar Rect
	buttons []button

	conns, tables Rect // sidebar boxes (zero when the sidebar is hidden)
	editor        Rect
	results       Rect
	logR          Rect
	logLine       Rect // the log folded to one line: one of the two is empty
	chat          Rect // zero when the assistant is closed
	status        Rect

	// the Tables pane's navigator rows, as drawn (zero when the connection
	// has none; see navigator.go)
	dbRow, schemaRow Rect
	// and its filter line (tablefind.go), zero while it is down
	findRow Rect

	// the results pane's title tabs, as drawn (zero when there is no plan
	// and the title is the plain one)
	tabResults, tabPlan Rect
	// rest is the cut notice in that title with its "get more ▾", zero when
	// the result has every row (rest.go)
	rest Rect
	// filter is the grid's filter line, and unfilter the ✕ at its end, zero
	// without one (filter.go)
	filter, unfilter Rect

	// setChips are the results title's script-result switcher's chips, as
	// drawn (none unless the last script run showed two or more results;
	// see resultsets.go)
	setChips []setChip

	// rtabChips are the result tabs' chips on the results pane's bottom
	// border, as drawn (resulttabs.go), and rtabRerun the current tab's ↻
	// beside them; logCopy and logClear are the log title's ⧉ copy and ✕
	// clear (logs.go). Each Rect is zero when not drawn.
	rtabChips         []rtabChip
	rtabRerun         Rect
	logCopy, logClear Rect
	logFold           Rect   // the ▾ of the open log's title
	starts            []Rect // the ways to start, while the results pane offers them (firstrun.go)

	// noteAct is the control of the note over the results grid: ■ Stop
	// while a run is going, ✕ on a failure (runnote.go). Zero without one.
	noteAct Rect
	// noteGo is its "→ line 2", to the place in the editor (errspot.go).
	noteGo Rect

	splitSide, splitChat, splitEd, splitLog Rect

	// foldTab is the sidebar's fold control: ‹ on the Connections box's top
	// border while the sidebar shows, › on the work column's left edge
	// while it is folded away (^B). Zero when the terminal is too narrow
	// for a sidebar at all — there is nothing to fold or bring back.
	foldTab Rect

	// tabChips are the query tabs' chips on the editor's top border, as
	// drawn (none with a single tab; see drawTabs in tabs.go)
	tabChips []tabChip

	// jobInd is the status bar's "● nightly 3m12s", as drawn (zero when no
	// run is going, or it did not fit): a click opens the run (jobs.go)
	jobInd Rect

	// txInd is the status bar's "transaction open", as drawn (zero when
	// none is): a click opens its menu (tx.go)
	txInd Rect
}

// button is one clickable toolbar chip.
type button struct {
	id      btnID
	r       Rect
	label   string
	enabled bool
	hot     bool // drawn lit: the primary action
}

type btnID int

const (
	btnNone btnID = iota
	btnRun
	btnStop
	btnExplain
	btnCopy
	btnExport
	btnHistory
	btnScripts
	btnTables
	btnAssistant
	btnMore
	btnConn
	btnLog // not on the toolbar: the folded log's line, named on hover like the buttons
)

// buttonSpec is a toolbar button. Its label is as long as the terminal has
// room for, the same step for every button, so the bar never wraps and a
// button moves only on a resize (N-359):
//
//	wide    ▶ Run ^R  ■ Stop ^K  ◈ Explain ^X  ⧉ Copy ▾  ⤓ Export ^E …
//	~115    ▶ Run  ■ Stop  ◈ Explain  ⧉ Copy  ⤓ Export  ⌕ History …
//	~66     ▶ Run  ■ Stop  ⧉ Copy  ✦ Ask  ⋯ More
//	less    ▶  ■  ⧉  ✦  ⋯
//
// A glyph alone names nothing, so where the words do not all fit, the ones
// used most keep theirs (keep) and the rest are rows of ⋯ More's menu,
// in words and with their keys.
type buttonSpec struct {
	id               btnID
	cmd              string // the command it gives (package commands): its key, and its name on hover
	full, mid, short string
	keep             bool
}

var toolbarSpecs = []buttonSpec{
	{btnRun, "run", "▶ Run", "▶ Run", "▶", true},
	{btnStop, "stop", "■ Stop", "■ Stop", "■", true},
	{btnExplain, "explain", "◈ Explain", "◈ Explain", "◈", false},
	{btnCopy, "copy-as", "⧉ Copy ▾", "⧉ Copy", "⧉", true},
	{btnExport, "export", "⤓ Export", "⤓ Export", "⤓", false},
	{btnHistory, "history", "⌕ History", "⌕ History", "⌕", false},
	{btnScripts, "scripts", "ƒ Scripts", "ƒ Scripts", "ƒ", false},
	{btnTables, "list-tables", "▦ Tables", "▦ Tables", "▦", false},
	{btnAssistant, "chat", "✦ Assistant", "✦ Ask", "✦", true},
}

var moreSpec = buttonSpec{btnMore, "", "⋯ More", "⋯ More", "⋯", true}

// withKey is the widest label: the words and the key. A menu's has ▾ where
// the key would go, since its key works in the results alone.
func (s buttonSpec) withKey() string {
	if strings.HasSuffix(s.full, "▾") {
		return s.full
	}
	return s.full + " " + menuKeyOf(s.cmd)
}

// Size limits for the user-adjustable panes.
const (
	minSide   = 16
	minChat   = 30
	minCenter = 36
	minLog    = 3
	minPaneH  = 4
	// below roomyWidth there is no room for three columns: the sidebar
	// starts folded, and the assistant and the work column take turns
	roomyWidth = 100
	// below sidebarWidth the sidebar is not drawn even when asked for: at
	// its narrowest it would leave the work column under minCenter
	sidebarWidth = minSide + minCenter
)

// sideFolded reports whether the sidebar is folded away at this width.
func (m *Model) sideFolded() bool {
	if m.w < sidebarWidth {
		return true
	}
	if m.w < roomyWidth {
		return !m.sideShown
	}
	return m.sideHidden
}

// foldSide folds the sidebar away or brings it back, for windows of this
// one's size (roomy or narrow). It reports whether the sidebar is on screen.
func (m *Model) foldSide(fold bool) bool {
	if m.w < roomyWidth {
		m.sideShown = !fold
	} else {
		m.sideHidden = fold
	}
	m.leaveFolded()
	return !m.sideFolded()
}

// leaveFolded moves the keyboard to the editor when the sidebar, or the log,
// that had it is folded, so it never sits on a pane that is not drawn.
func (m *Model) leaveFolded() {
	if m.sideFolded() && (m.focus == focusConns || m.focus == focusTables) || m.logFolded() && m.focus == focusLog {
		m.focus = focusEditor
	}
}

// focusSide puts the keyboard on one of the sidebar's lists, bringing the
// sidebar back for it.
func (m *Model) focusSide(f focusID) bool {
	if !m.foldSide(false) {
		m.log(logWarn, "the window is too narrow for the sidebar — the connection's name at the top right switches it")
		return false
	}
	m.focus = f
	return true
}

// takeTurns reports whether the assistant and the work column share one
// place, the window being too narrow for both side by side. The one with the
// keyboard is on screen, so ^A, Tab, or a click on ✦ goes from one to the
// other:
//
//	┌ editor ───────────┐        ┌ ✦ assistant ──────┐
//	├ results ──────────┤  ◄ ^A ►│                   │
//	├ log ──────────────┤        │                   │
//	└───────────────────┘        └───────────────────┘
//
// Side by side, 80 columns left the editor 22 beside the sidebar.
func (m *Model) takeTurns() bool { return m.chat.open && m.w < roomyWidth }

// chatInFront reports whether the assistant covers the work column. The
// sidebar's lists are beside either, so the keyboard on them changes
// nothing: chat.front is who had it last.
func (m *Model) chatInFront() bool {
	switch m.focus {
	case focusChat:
		m.chat.front = true
	case focusEditor, focusGrid, focusLog:
		m.chat.front = false
	}
	return m.takeTurns() && m.chat.front
}

// showWork brings the work column forward from behind the assistant: for
// what acts on the editor or shows in the results, so that nobody runs a
// statement they cannot see.
func (m *Model) showWork() {
	if m.chatInFront() {
		m.focus = focusEditor
	}
}

// computeLayout lays the frame out for the current size and splitters.
func (m *Model) computeLayout() layout {
	var l layout
	w, h := m.w, m.h
	l.toolbar = Rect{0, 0, w, 1}
	l.status = Rect{0, h - 1, w, 1}
	mainY, mainH := 1, max(h-2, 0)

	x0, x1 := 0, w
	switch {
	case !m.sideFolded():
		m.sideW = max(minSide, min(m.sideW, w/3))
		connH := max(3, min(len(m.conns.items)+2, mainH/2))
		l.conns = Rect{0, mainY, m.sideW, connH}
		l.tables = Rect{0, mainY + connH, m.sideW, mainH - connH}
		l.splitSide = Rect{m.sideW - 1, mainY, 1, mainH}
		// right of the title, clear of the box's corner — only where it
		// does not cover the title (a sidebar dragged narrow keeps ^B)
		if m.sideW-4 > width("╭ Connections ") {
			l.foldTab = Rect{m.sideW - 4, mainY, 3, 1}
		}
		x0 = m.sideW
	case w >= sidebarWidth:
		// folded: the › sits on the editor's left border, one row below
		// its corner, where it reads as a tab pulled out of the edge
		l.foldTab = Rect{0, mainY + 1, 1, 1}
	}
	l.buttons = m.layoutButtons(w)
	if m.chatInFront() {
		// the work column's rectangles stay empty: nothing of it is drawn,
		// and no click or drag finds it
		l.chat = Rect{x0, mainY, w - x0, mainH}
		return l
	}
	if m.chat.open && !m.takeTurns() {
		if m.chatW == 0 {
			m.chatW = max(minChat, w*36/100)
		}
		m.chatW = max(minChat, min(m.chatW, w-x0-minCenter))
		if m.chatW >= minChat {
			l.chat = Rect{w - m.chatW, mainY, m.chatW, mainH}
			l.splitChat = Rect{w - m.chatW, mainY, 1, mainH}
			x1 = w - m.chatW
		}
	}
	cw := x1 - x0

	logH := m.logRows(mainH)
	switch {
	case m.resZoom:
		// z: the results pane takes the column; the editor keeps a few
		// lines so the statement being studied stays in sight
		logH = 0
	case logH > 0:
		l.logR = Rect{x0, mainY + mainH - logH, cw, logH}
		l.splitLog = Rect{x0, l.logR.Y, cw, 1}
	case mainH > 2*minPaneH:
		logH = 1
		l.logLine = Rect{x0, mainY + mainH - 1, cw, 1}
	}
	above := mainH - logH
	edH := int(m.edFrac * float64(above))
	edH = max(minPaneH, min(edH, above-minPaneH))
	if m.resZoom {
		edH = minPaneH
	}
	l.editor = Rect{x0, mainY, cw, edH}
	l.results = Rect{x0, mainY + edH, cw, above - edH}
	l.splitEd = Rect{x0, mainY + edH - 1, cw, 1}
	return l
}

// layoutButtons places the toolbar chips after the "dbc" badge, choosing the
// widest tier that leaves room for the connection chip on the right.
func (m *Model) layoutButtons(w int) []button {
	connLabel := "● " + m.ws.Active() + " ▾"
	if m.ws.Active() == "" {
		connLabel = "○ not connected ▾"
	}
	connW := width(connLabel) + 2
	avail := w - 6 - connW // " dbc " badge and a gap
	mid := func(s buttonSpec) string { return s.mid }
	kept := []buttonSpec{}
	for _, s := range toolbarSpecs {
		if s.keep {
			kept = append(kept, s)
		}
	}
	kept = append(kept, moreSpec)
	tiers := []struct {
		specs []buttonSpec
		label func(buttonSpec) string
	}{
		{toolbarSpecs, buttonSpec.withKey},
		{toolbarSpecs, mid},
		{kept, mid},
		{kept, func(s buttonSpec) string { return s.short }},
	}
	tier := tiers[len(tiers)-1]
	for _, t := range tiers {
		total := 0
		for _, s := range t.specs {
			total += width(t.label(s)) + 3 // padding and gap
		}
		if total <= avail {
			tier = t
			break
		}
	}
	var out []button
	x := 6
	for _, s := range tier.specs {
		label := " " + tier.label(s) + " "
		bw := width(label)
		if x+bw > w-connW {
			break
		}
		b := button{id: s.id, r: Rect{x, 0, bw, 1}, label: label, enabled: m.buttonWhy(s.id) == ""}
		switch s.id {
		case btnRun:
			b.hot = true
		case btnAssistant:
			b.hot = m.chat.open
		}
		out = append(out, b)
		x += bw + 1
	}
	out = append(out, button{id: btnConn, r: Rect{w - connW, 0, connW, 1},
		label: " " + connLabel + " ", enabled: true})
	return out
}

// buttonWhy says why a toolbar button does nothing now, "" when it works.
func (m *Model) buttonWhy(id btnID) string {
	switch id {
	case btnRun, btnExplain:
		if m.ws.Busy() {
			return "a run is going"
		}
	case btnStop:
		if !m.ws.Busy() {
			return commands.NeedRun.Why()
		}
	case btnCopy, btnExport:
		if m.ws.LastResult() == nil {
			return commands.NeedResult.Why()
		}
	}
	return ""
}

// buttonTip names a toolbar button for the status bar: what it does and its
// key, or why it does not now.
func (m *Model) buttonTip(id btnID) string {
	switch id {
	case btnMore:
		return "Explain, export, history, scripts, tables, and every other command"
	case btnConn:
		return "The tab's connection: switch it, refresh it, leave it"
	case btnLog:
		return "Open the log  " + menuKeyOf("log-fold")
	}
	for _, s := range toolbarSpecs {
		if s.id != id {
			continue
		}
		c, _ := commands.Get(commands.TUI, s.cmd)
		if why := m.buttonWhy(id); why != "" {
			return c.Name + " — " + why
		}
		if id == btnCopy { // its key, c, is the results pane's
			return c.Name
		}
		return c.Name + "  " + menuKeyOf(s.cmd)
	}
	return ""
}

// openMoreMenu is ⋯ More: the toolbar's buttons that had no room, in words,
// then the palette, which has everything else.
func (m *Model) openMoreMenu(x, y int) {
	var items []menuItem
	for _, s := range toolbarSpecs {
		if !s.keep {
			items = append(items, menuItem{label: s.full, key: menuKeyOf(s.cmd), why: m.buttonWhy(s.id),
				act: func(m *Model) tea.Cmd { return m.pressButton(button{id: s.id, enabled: true}) }})
		}
	}
	items = append(items, heading(""), menuItem{label: "Every command and key…", key: menuKeyOf("keys"),
		act: func(m *Model) tea.Cmd { m.openHelp(); return nil }})
	m.openMenu(x, y, items)
}

// ---------------------------------------------------------------------------
// View
// ---------------------------------------------------------------------------

// View renders the frame.
func (m *Model) View() tea.View {
	c, cur := m.render()
	v := tea.NewView(c.String())
	v.AltScreen = true
	// All motion, not just drags: hover feedback on buttons, grid cells and
	// menu rows is how a mouse user discovers what is clickable.
	v.MouseMode = tea.MouseModeAllMotion
	v.ReportFocus = true
	v.WindowTitle = m.windowTitle()
	v.BackgroundColor = rgb(m.st.pal.Bg)
	v.ForegroundColor = rgb(m.st.pal.Fg)
	if cur != nil {
		v.Cursor = tea.NewCursor(cur.x, cur.y)
		v.Cursor.Shape = tea.CursorBar
	}
	return v
}

// caret is where the terminal cursor goes, when a text field has focus.
type caret struct{ x, y int }

// rgb converts a palette hex color for the View's terminal colors.
func rgb(h string) color.Color {
	r, g, b, ok := theme.ParseHex(h)
	if !ok {
		return nil
	}
	return color.RGBA{R: r, G: g, B: b, A: 0xff}
}

// windowTitle names the connection and what is running, so a terminal tab
// (or the cats sidebar) says what this pane is doing without looking at it.
// The running tag leads: read from a tab bar, the question a title answers
// is "is this still going?", and the connection is its context.
func (m *Model) windowTitle() string {
	conn, tag := titleSafe(m.ws.Active()), ""
	if m.ws.Busy() {
		tag = titleSafe(m.ws.RunTag())
	}
	switch {
	case tag != "" && conn != "":
		return tag + " · " + conn + " — dbc"
	case tag != "":
		return tag + " — dbc"
	case conn != "":
		return conn + " — dbc"
	}
	return "dbc"
}

// render draws the whole frame onto a fresh canvas.
func (m *Model) render() (*Canvas, *caret) {
	c := NewCanvas(m.w, m.h, m.st.base)
	if m.w < 20 || m.h < 8 {
		c.Sub(Rect{0, 0, m.w, m.h}).Put(0, 0, "dbc: window too small", m.st.warn)
		return c, nil
	}
	m.lay = m.computeLayout()
	l := m.lay
	var cur, complAt *caret
	// the frame draws the workspace's truth: the event handlers sync as
	// they land, and this catches whatever moved without one (both are
	// no-ops when nothing did)
	m.syncResults()
	m.syncLog()

	m.drawToolbar(c.Sub(l.toolbar))
	if !l.conns.Empty() {
		m.drawPane(c, l.conns, "Connections", focusConns, m.st.panel, func(s Surface) {
			m.conns.draw(s, m.st, m.st.panel, m.focus == focusConns, "none yet · a adds one")
		})
		title := "Tables"
		if m.tablesCounted() {
			title = "Tables · " + m.tablesTitleCount() // "3 of 40" while filtered
		}
		// the row counts' switch, so a list without numbers reads as
		// "counts off" (# turns them on), not as "nothing counted"
		if m.ws.RowCountsShown() {
			title += " · rows"
		}
		m.drawPane(c, l.tables, title, focusTables, m.st.panel, func(s Surface) {
			// the filter line's caret (tablefind.go)
			if p := m.drawTablesPane(s); p != nil && m.modal == nil && m.menu == nil {
				cur = p
			}
		})
	}

	if !l.editor.Empty() { // else the assistant is in its place (chatInFront)
		if p, at := m.drawWork(c); p != nil {
			cur, complAt = p, at
		}
	}
	if !l.chat.Empty() {
		if p := m.drawChat(c, l.chat); p != nil && m.focus == focusChat && m.modal == nil && m.menu == nil {
			cur = p
		}
	}
	m.drawStatus(c.Sub(l.status))
	m.drawFoldTab(c)
	m.drawSplitterHover(c)

	// the completion popup hangs off the caret, so it is drawn only while
	// the caret is (a scrolled-away caret, a modal or a menu hides it)
	if m.complLive() != nil && complAt != nil {
		m.compl.draw(c, m.st, complAt.x, complAt.y)
	}
	if m.modal != nil {
		if p := m.drawModal(c); p != nil && m.menu == nil {
			cur = p
		}
	}
	if m.menu != nil {
		m.menu.draw(c, m.st)
	}
	return c, cur
}

// drawWork draws the work column: the editor, the results and the log, with
// all that sits on their borders. cur is where the terminal's cursor goes
// when one of them has it, and complAt where the completion popup hangs.
func (m *Model) drawWork(c *Canvas) (cur, complAt *caret) {
	l := m.lay
	_, _, careW := m.careEnd()
	m.drawPane(c, l.editor, m.paneTitle(careW), focusEditor, m.st.base, func(s Surface) {
		// the find line (find.go), when open, takes the body's last row
		p := m.withFind(m.efind, s, m.focus == focusEditor, func(s Surface) {
			// colored as the connection's engine reads strings, as the
			// marker's statement (currentStmtRange) is split
			m.editor.setDialect(m.ws.Dialect())
			m.editor.err = nil
			if e, ok := m.errorMark(); ok {
				m.editor.err = &e
			}
			x, y, ok := m.editor.Draw(s, m.st, m.st.base, m.currentStmtRange(), m.drag.follow)
			m.drag.follow = false
			typingFind := m.efind != nil && m.efind.editing
			if ok && m.focus == focusEditor && m.modal == nil && m.menu == nil && !typingFind {
				cur = &caret{x, y}
				complAt = cur
			}
		})
		if p != nil {
			cur = p
		}
	})
	// the script-result switcher (resultsets.go) is laid out before the
	// title is drawn, so the title can be cut to leave it room; with a plan
	// the Results │ ◈ Plan tabs need more of the border than a plain title
	setsLeft := setsReserve
	if m.planv.plan != nil {
		setsLeft = width(m.planTabLabel()) + 20 // the tabs at their narrowest: see drawResultsTabs
	}
	sets := m.resultSetParts(l.results.W, setsLeft)
	resTitle := m.resultsTitle()
	if len(sets) > 0 {
		// Box draws " title " from x=2; the switcher starts at W-1-its
		// width; one ─ is kept between them
		resTitle = truncate(resTitle, l.results.W-6-partsWidth(sets))
	}
	m.lay.starts = nil
	m.drawPane(c, l.results, resTitle, focusGrid, m.st.base, func(s Surface) {
		s, behind := m.drawRunNote(s)
		if m.resTab == tabPlan && m.planv.plan != nil {
			m.planv.shared = m.ws.PlanShared() // lights the ✦ Chat chip
			m.planv.draw(s, m.st, m.focus == focusGrid)
			return
		}
		if m.drawStarters(s) {
			return
		}
		p := m.withFilter(s, m.focus == focusGrid, func(s Surface) *caret {
			return m.withFind(m.gfind, s, m.focus == focusGrid, func(s Surface) {
				m.grid.Draw(s, m.st, m.focus == focusGrid, "run a query with Ctrl+R or ▶ Run — results appear here")
				if behind {
					m.dimBehind(s)
				}
			})
		})
		if p != nil {
			cur = p
		}
	})
	m.warnCut(c, l.results, resTitle)
	m.placeRest(l.results, resTitle)
	m.drawCareLine(c)
	m.drawTabs(c)
	m.drawResultsTabs(c, l.results, partsWidth(sets))
	m.drawResultSets(c, l.results, sets)
	m.drawResultTabs(c, l.results)
	m.lay.logCopy, m.lay.logClear, m.lay.logFold = Rect{}, Rect{}, Rect{}
	if !l.logR.Empty() {
		m.drawPane(c, l.logR, logFoldLabel+m.logTitle(), focusLog, m.st.base, func(s Surface) {
			p := m.withFind(m.lfind, s, m.focus == focusLog, func(s Surface) {
				m.logp.draw(s, m.st, m.st.base)
			})
			if p != nil {
				cur = p
			}
		})
		m.drawLogControls(c, l.logR)
	}
	if !l.logLine.Empty() {
		m.drawLogLine(c.Sub(l.logLine))
	}
	return cur, complAt
}

// drawPane draws a bordered pane with the focus cue, then its content.
func (m *Model) drawPane(c *Canvas, r Rect, title string, f focusID, bg Style, body func(Surface)) {
	s := c.Sub(r)
	s.Fill(bg)
	border, ts := onBg(m.st.border, bg), onBg(m.st.title, bg)
	if m.focus == f {
		border, ts = onBg(m.st.borderFocus, bg), onBg(m.st.titleFocus, bg)
	}
	s.Box(border, title, ts)
	body(c.Sub(r.Inset(1)))
}

// editorTitle names the console in the editor, when there is one, and what
// ^R would run when that is not simply "the query".
func (m *Model) editorTitle() string {
	title := "Query"
	if m.console != "" {
		title += " · " + m.consoleName
	}
	if stmts, tag := m.stmtsToRun(); len(stmts) > 0 && tag != "query" {
		return title + " · ^R runs " + tag
	}
	return title
}

// resultsLead opens the title of a result with rows; a cut result's notice
// (cutTitle) comes straight after it, so that it is the last thing lost
// when the title is shortened, and so that warnCut knows where it is.
const resultsLead = "Results · "

// titleAt is where a pane's title starts: the corner, a ─ and its own space.
const titleAt = 3

// cutTitle is what the results title says of a result cut at max_rows, in
// place of its row count, which alone would read as all of them: "first
// 1,000 rows · more on the server". "" for any other result, and for none.
func cutTitle(r *model.Result) string {
	if r == nil || r.IsExec || !r.Truncated {
		return ""
	}
	return export.CutRows(len(r.Rows)) + " · " + export.CutRest(r)
}

// warnCut puts the cut notice in the results title in the warning colour.
// title is the title as it was drawn, perhaps shortened. A pane's title is
// drawn in one style (drawPane), so this recolours the notice's cells after:
//
//	╭─ Results · first 1,000 rows · more on the server · 1.2ms · … ─╮
//	  ↑x=3       └────────────── warn ───────────────┘
//
// Both forms of the title start at the same cell, the pane's own and the
// Results tab beside ◈ Plan (drawResultsTabs). Only the foreground
// changes, so the focus cue and the tab's underline stay.
func (m *Model) warnCut(c *Canvas, r Rect, title string) {
	x := titleAt + width(resultsLead)
	cut := width(m.cutNotice())
	w := min(cut, width(title)-width(resultsLead), r.W-1-x)
	if w <= 0 {
		return
	}
	c.Sub(Rect{r.X + x, r.Y, w, 1}).Restyle(func(st Style) Style { return st.WithFg(m.st.warn.Fg) })
	// and "get more ▾" after it in the colour of what can be clicked
	x += cut + width(" · ")
	if w = min(width(restWord), width(title)-(x-titleAt), r.W-1-x); w > 0 {
		c.Sub(Rect{r.X + x, r.Y, w, 1}).Restyle(func(st Style) Style { return st.WithFg(m.st.title.Fg).Bold() })
	}
}

// cutNotice is cutTitle for the results title, by the rows a filter keeps:
// "12 of the first 1,000 rows · more on the server". The rest may have more of
// what the filter is after, which is when the notice matters most.
func (m *Model) cutNotice() string {
	r := m.ws.LastResult()
	cut := cutTitle(r)
	if cut == "" {
		return ""
	}
	if kept := m.grid.keptRows(r); kept != "" {
		return kept + " · " + export.CutRest(r)
	}
	return cut
}

func (m *Model) resultsTitle() string {
	r := m.ws.LastResult()
	if r == nil {
		return "Results"
	}
	if r.IsExec {
		return fmt.Sprintf("Results · %d affected · %s", r.Affected, r.Duration.Round(10_000))
	}
	rows := m.cutNotice()
	if rows != "" {
		rows += " · " + restWord
	} else if rows = m.grid.keptRows(r); rows == "" {
		rows = plural(len(r.Rows), "row")
	}
	return fmt.Sprintf("%s%s · %s · right-click to copy", resultsLead, rows, r.Duration.Round(10_000))
}

// drawResultsTabs turns the results pane's title into two tabs once there is
// a plan to show — the grid's title as it always was, and the plan's — drawn
// over the border the title sits in, with their rects kept for clicks. With
// no plan the plain title stands and no tab exists, so a user who never
// explains anything never sees the difference. setsW is the width of the
// script-result switcher drawn at the border's right end (0 when there is
// none), which the tabs keep clear of.
func (m *Model) drawResultsTabs(c *Canvas, r Rect, setsW int) {
	m.lay.tabResults, m.lay.tabPlan = Rect{}, Rect{}
	p := m.planv.plan
	if p == nil || r.W < 30 {
		return
	}
	bg := m.st.base
	focused := m.focus == focusGrid
	on, off := onBg(m.st.title, bg).Bold(), onBg(m.st.muted, bg)
	if focused {
		on = onBg(m.st.titleFocus, bg)
	}
	planLabel := m.planTabLabel()
	resLabel := m.resultsTitle()
	if m.ws.LastResult() == nil {
		resLabel = "Results"
	}
	maxRes := max(r.W-width(planLabel)-12-setsW, 8)
	resLabel = truncate(resLabel, maxRes)

	s := c.Sub(Rect{r.X, r.Y, r.W, 1})
	border := onBg(m.st.border, bg)
	if focused {
		border = onBg(m.st.borderFocus, bg)
	}
	for x := 1; x < r.W-1; x++ {
		s.Put(x, 0, "─", border)
	}
	x := 2
	tab := func(label string, active bool) Rect {
		sty := off
		if active {
			sty = on.Underline()
		}
		start := x
		x = s.Put(x, 0, " "+label+" ", sty)
		return Rect{r.X + start, r.Y, x - start, 1}
	}
	m.lay.tabResults = tab(resLabel, m.resTab == tabResults)
	m.warnCut(c, r, resLabel)
	m.placeRest(r, resLabel)
	x = s.Put(x, 0, "│", border)
	m.lay.tabPlan = tab(planLabel, m.resTab == tabPlan)
	if hint := " p switches "; x+width(hint)+2 < r.W-setsW {
		s.Put(x+1, 0, hint, off.Italic())
	}
}

// planTabLabel is the results title's Plan tab: what the plan cost or
// took, and how many findings it raised. Only called with a plan.
func (m *Model) planTabLabel() string {
	p := m.planv.plan
	label := "◈ Plan"
	if p.ExecutionMs > 0 {
		label += " · " + explain.FmtMs(p.ExecutionMs)
	} else if p.Root.HasCost {
		label += " · cost " + explain.FmtCost(p.Root.TotalCost)
	}
	if crit, warn := countSev(p); crit+warn > 0 {
		label += " · " + pick(crit > 0, "✖", "▲") + itoa(crit+warn)
	}
	// ✦ marks a plan sent to the assistant, as it marks a shared result tab
	if m.ws.PlanShared() {
		label += " ✦"
	}
	return label
}

// drawToolbar draws the top bar: the badge, the buttons, the connection chip.
func (m *Model) drawToolbar(s Surface) {
	s.Fill(m.st.raised)
	s.Put(0, 0, " dbc ", m.st.buttonHover)
	for _, b := range m.lay.buttons {
		st := m.st.button
		switch {
		case !b.enabled:
			st = m.st.button.WithFg(m.st.muted.Fg).Dim()
		case m.hover.btn == b.id:
			st = m.st.buttonHover
		case b.id == btnStop:
			st = m.st.buttonStop
		case b.hot:
			st = m.st.buttonHot
		}
		s.Put(b.r.X, 0, b.label, st)
	}
}

// drawStatus draws the bottom bar: connection, status, and key hints that
// shrink rather than wrap.
func (m *Model) drawStatus(s Surface) {
	bar := m.st.raised.WithFg(m.st.muted.Fg)
	s.Fill(bar)
	var x int
	if a := m.ws.Active(); a != "" {
		care := m.tabCare(m.curTab)
		name := bar.WithFg(m.st.accent.Fg)
		if col, ok := m.careColor(care); ok {
			name = bar.WithFg(col)
		}
		x = s.Put(0, 0, " ● ", name)
		x = s.Put(x, 0, a, name.Bold())
		if label, st := m.careChip(care); label != "" {
			x = s.Put(x+1, 0, label, st)
		}
		if care.ReadOnly {
			x = s.Put(x+1, 0, " read-only ", m.st.button)
		}
	} else {
		x = s.Put(0, 0, " ○ not connected", bar)
	}
	m.lay.txInd = Rect{}
	if word := m.txWord(); word != "" {
		x0 := x + 1
		x = s.Put(x0, 0, " "+word+" ", m.st.button.WithFg(m.st.warn.Fg).Bold())
		r := m.lay.status
		m.lay.txInd = Rect{r.X + x0, r.Y, x - x0, 1}
	}
	x = s.Put(x, 0, " │ ", bar)
	st := bar.WithFg(m.st.base.Fg)
	switch {
	case m.ws.Busy():
		st = bar.WithFg(m.st.warn.Fg)
	case strings.HasPrefix(m.status, "error"):
		st = bar.WithFg(m.st.err.Fg)
	}
	text := m.status
	if tip := m.buttonTip(m.hover.onBtn); tip != "" { // the toolbar button under the mouse, named
		text, st = tip, bar.WithFg(m.st.accent.Fg)
	}
	x = s.Put(x, 0, text, st)

	// A pipeline or job running in this process: "● nightly 3m12s" at the
	// right end, where the key hints give way to it; a click opens its
	// monitor (jobs.go). It is drawn only when it leaves the status text
	// its room, as the hints are.
	end := s.W()
	m.lay.jobInd = Rect{}
	if ind := m.jobIndicator(); ind != "" {
		label := " " + ind + " "
		if ix := s.W() - width(label); ix > x+3 {
			s.Put(ix, 0, label, m.st.raised.WithFg(m.st.accent.Fg).Bold())
			r := s.Rect()
			m.lay.jobInd = Rect{r.X + ix, r.Y, width(label), 1}
			end = ix - 1
		}
	}

	hints := m.focusHints()
	for len(hints) > 0 {
		h := strings.Join(hints, "  ") + " "
		if end-x-3 >= width(h) {
			s.PutRight(end, 0, h, bar)
			break
		}
		hints = hints[:len(hints)-1]
	}
}

// focusHints are the status bar's key hints for the pane with the keyboard
// (N-293). They were one fixed list, the editor's, wherever the focus
// was, so a pane's own keys — the grid's t - + < > P S z, the sidebar's
// d s # — were learnable only from F1 or the startup log line. Each
// list leads with what that pane is for and ends with F1, which has the
// rest; drawStatus drops hints from the end until they fit, so the first
// ones are the ones a narrow terminal keeps.
func (m *Model) focusHints() []string {
	switch m.focus {
	case focusGrid:
		if m.resTab == tabPlan && m.planv.plan != nil {
			return []string{"1 2 3 views", "e explain again", "a analyze", "y copy", "p results", "F1 keys"}
		}
		return []string{"/ find", "f filter", "o sort", "y copy", "Enter inspect", "t transpose", "- hide", "z zoom", "F1 keys"}
	case focusLog:
		return []string{"/ find", "y copy", "x clear", "g/G top/end", "F1 keys"}
	case focusConns:
		return []string{"Enter connect", "a add", "e edit", "r refresh", "x disconnect", "F1 keys"}
	case focusTables:
		return []string{"/ find", "Enter preview", "c columns", "e diagram", "# counts", "d s pick", "F1 keys"}
	case focusChat:
		return []string{"Enter send", "⇧Enter newline", "^K stop", "Esc editor", "F1 keys"}
	}
	return []string{"^R run", "^X explain", "^K stop", "^F find", "^A ask", "^E export", "^P history", "F1 keys", "^Q quit"}
}

// drawSplitterHover lights the border under the mouse when it can be dragged,
// which is the only way a user would guess that it can.
func (m *Model) drawSplitterHover(c *Canvas) {
	var r Rect
	switch {
	case m.drag.kind >= dragSplitSide && m.drag.kind <= dragSplitLog:
		r = m.splitRect(m.drag.kind)
	case m.hover.split != dragNone:
		r = m.splitRect(m.hover.split)
	default:
		return
	}
	c.Sub(r).Restyle(func(s Style) Style { return s.WithFg(m.st.accent.Fg).Bold() })
}

func (m *Model) splitRect(k dragKind) Rect {
	switch k {
	case dragSplitSide:
		return m.lay.splitSide
	case dragSplitChat:
		return m.lay.splitChat
	case dragSplitEd:
		return m.lay.splitEd
	case dragSplitLog:
		return m.lay.splitLog
	}
	return Rect{}
}

// drawFoldTab draws the sidebar's fold control where the layout put it.
func (m *Model) drawFoldTab(c *Canvas) {
	r := m.lay.foldTab
	if r.Empty() {
		return
	}
	if m.sideFolded() {
		c.Sub(r).Put(0, 0, "›", m.st.titleFocus.Bold())
		return
	}
	c.Sub(r).Put(0, 0, " ‹ ", onBg(m.st.muted, m.st.panel))
}

// toggleSidebar folds the sidebar away or brings it back (^B, or a click on
// ‹ / ›).
func (m *Model) toggleSidebar() {
	if fold := !m.sideFolded(); !m.foldSide(fold) && !fold {
		m.log(logWarn, "the window is too narrow for the sidebar")
	}
	m.menu = nil // a menu placed by the old geometry may now point at the wrong pane
}

// restoreLayout takes the sizes and the fold saved by the last run. A zero
// field keeps New's default; the rest are clamped by computeLayout on the
// first frame, so sizes saved on a bigger terminal still fit a smaller one.
func (m *Model) restoreLayout(l userdata.Layout) {
	if l.SideW > 0 {
		m.sideW = l.SideW
	}
	if l.ChatW > 0 {
		m.chatW = l.ChatW
	}
	if l.LogH > 0 {
		m.logH = l.LogH
	}
	if l.EdFrac > 0 && l.EdFrac < 1 {
		m.edFrac = l.EdFrac
	}
	m.sideHidden, m.sideShown = l.SideHidden, l.SideShown
	m.logHidden, m.logShown = l.LogFolded, l.LogShown
	m.chat.recentFolded = l.ChatRecentFolded
	m.savedLayoutTabs, m.savedActiveTab, m.savedLayoutGroups = l.Tabs, l.ActiveTab, l.Groups
	for _, c := range l.NoAutoGroup {
		m.declineAutoGroup(c)
	}
}

// saveLayout keeps the sizes and the fold for the next run. Saved once, at
// quit, rather than on every drag: a drag is many motion events, and the
// layout only matters to the next start. A failed write is not worth a
// word on the way out — the next start just opens on the defaults.
func (m *Model) saveLayout() {
	_ = userdata.SaveLayout(m.layoutFile, userdata.Layout{
		SideW: m.sideW, ChatW: m.chatW, LogH: m.logH, EdFrac: m.edFrac, SideHidden: m.sideHidden, SideShown: m.sideShown,
		LogFolded: m.logHidden, LogShown: m.logShown,
		ChatRecentFolded: m.chat.recentFolded, Tabs: m.savedTabs(), ActiveTab: m.curTab,
		Groups: m.savedGroups(), NoAutoGroup: m.savedNoAutoGroup(),
	})
}
