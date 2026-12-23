package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/workspace"
)

// The filter over the grid's rows (N-364): what it keeps is the workspace's to
// say (workspace/filter.go), and grid.arrange makes the shorter order. Here is
// how it is asked for, and the line under the rows that says it is on:
//
//	╭─ Results · 2 of 1000 rows · 1.2ms ─────────────────────────╮
//	│   # │ name   │ breed   │ age                               │
//	│   1 │ Leo    │ Bengal  │ 9                                 │
//	│   2 │ Cleo   │ Bengal  │ 3                                 │
//	│  cols 1–3 of 3                                             │
//	│ ▽ breed is Bengal · leo▏            Enter keep · Esc clear ✕│
//	╰────────────────────────────────────────────────────────────╯
//	    └ picked from cells ┘ └ typed
//
// f opens the line or goes back into it, and typing narrows the rows at each
// letter. Enter goes back to the rows with the filter on. Esc, there or here,
// clears it, as it does in the sidebar's find: the cursor stays on its row, now
// among all the others. "Only this value" and "Not this value" are in the
// grid's menu and the palette.
//
// The line stays for as long as the filter is on, unlike a find's. Rows left
// out look like rows that are not there, and nothing else on screen would say
// why. It is the grid's own (grid.fline), so each result tab keeps its filter.

// filterMark leads the line.
const filterMark = "▽"

// setFilter filters the rows by f and gives it its line, or takes that away.
func (g *grid) setFilter(f workspace.Filter) {
	g.filter = f
	switch {
	case !f.On():
		g.fline = nil
	case g.fline == nil:
		g.fline = newFindLine(findFilter)
		g.fline.editing = false
	}
	if g.fline != nil && g.fline.input.Text() != f.Text {
		g.fline.input.SetText(f.Text)
	}
	g.arrange(false)
}

// refilter is for a column hidden or shown while a text filters the rows: it
// is looked for in the columns shown.
func (g *grid) refilter() {
	if g.filter.Text != "" {
		g.arrange(false)
	}
}

// drawNoneKept says, at row y of a grid's surface, that the filter leaves
// nothing, where an empty grid would look like a query that found nothing.
func (g *grid) drawNoneKept(s Surface, st styles, y int) {
	if g.applied.On() && len(g.order) == 0 {
		s.Put(max(g.view.X-s.Rect().X, 0)+1, y, "no row here has it", st.muted)
	}
}

// keptRows is the title's row count under the filter ("2 of 1000 rows"), ""
// with none.
func (g *grid) keptRows(r *model.Result) string {
	if g.res != r || !g.applied.On() {
		return ""
	}
	return workspace.KeptRows(r, len(g.order))
}

// filterable says why the grid's rows cannot be filtered, "" when they can.
func (m *Model) filterable() string {
	if m.grid.res == nil {
		return noResult
	}
	if len(m.grid.res.Rows) == 0 {
		return "the result has no rows"
	}
	return ""
}

// openFilter is f: into the filter's line.
func (m *Model) openFilter() tea.Cmd {
	if why := m.filterable(); why != "" {
		m.log(logWarn, why)
		return nil
	}
	m.focus, m.resTab = focusGrid, tabResults
	if m.grid.fline == nil {
		m.grid.fline = newFindLine(findFilter)
	}
	m.grid.fline.editing = true
	if m.gfind != nil {
		m.gfind.editing = false // one line has the keys
	}
	return nil
}

// filterByCell keeps only the rows with the cursor's value in its column, or
// with not only the others.
func (m *Model) filterByCell(not bool) {
	g := m.grid
	rc := g.resultCol(g.cur.col)
	if rc < 0 || g.cur.row >= g.Rows() {
		m.log(logWarn, "no value under the cursor to filter by")
		return
	}
	g.setFilter(g.filter.With(workspace.TestOf(g.res, g.order[g.cur.row], rc, not)))
}

// clearFilter brings back every row.
func (m *Model) clearFilter() {
	m.grid.setFilter(workspace.Filter{})
}

// filterKey is a key of the line's own, while it is typed in, and reports
// whether k was one. Movement in the text is the input's.
func (m *Model) filterKey(k tea.KeyPressMsg) bool {
	switch k.String() {
	case "esc":
		m.clearFilter()
	case "enter", "down", "up", "ctrl+n", "ctrl+p", "shift+enter":
		m.leaveFilter()
	case "ctrl+f":
		m.leaveFilter()
		m.openFind()
	default:
		return false
	}
	return true
}

// leaveFilter gives the keys back to the rows. A line with nothing in it goes.
func (m *Model) leaveFilter() {
	if g := m.grid; g.fline != nil {
		g.fline.editing = false
		if !g.filter.On() {
			g.fline = nil
		}
	}
}

// filterTyped filters by the line's text as it now is.
func (m *Model) filterTyped(l *findLine) {
	f := m.grid.filter
	f.Text = l.input.Text()
	m.grid.filter = f // not setFilter: the line stays when the last letter is deleted
	m.grid.arrange(false)
}

// withFilter lays the results pane out around the filter's line, as withFind
// does around a find's. The filter's is the lower one: it stays, and the find's
// comes and goes above it.
func (m *Model) withFilter(s Surface, focused bool, draw func(Surface) *caret) *caret {
	m.lay.filter, m.lay.unfilter = Rect{}, Rect{}
	l := m.grid.fline
	if l == nil || s.H() < 4 {
		return draw(s)
	}
	at := draw(s.Sub(Rect{0, 0, s.W(), s.H() - 1}))
	if c := m.drawFilter(l, s.Sub(Rect{0, s.H() - 1, s.W(), 1}), focused); c != nil {
		return c
	}
	return at
}

// drawFilter draws the line on s, one row high, and returns the caret while it
// is typed in.
func (m *Model) drawFilter(l *findLine, s Surface, focused bool) *caret {
	g, st := m.grid, m.st.raised
	s.Fill(st)
	accent, muted, text := st.WithFg(m.st.accent.Fg), st.WithFg(m.st.muted.Fg), st
	if g.applied.On() && len(g.order) == 0 {
		text = st.WithFg(m.st.err.Fg) // what was typed is not there, as in a find
	}
	m.lay.filter = s.Rect()
	s.Put(1, 0, filterMark, accent)

	// the way out is always there; the keys' names where there is room
	right := s.W() - 3
	m.lay.unfilter = s.Sub(Rect{right, 0, 3, 1}).Rect()
	s.Put(right+1, 0, "✕", muted)
	hint := pick(l.editing, "Enter keep · Esc clear", "f edit · Esc clear")
	if right > width(hint)+30 {
		right -= width(hint) + 1
		s.Put(right, 0, hint, muted)
	}

	x := 3
	tests := workspace.Filter{Tests: g.filter.Tests}
	if w := tests.Words(g.res.Columns); w != "" {
		// at most half the line, so what is typed keeps the other
		x = s.Put(x, 0, truncate(w, max(right/2, 8)), accent)
		if !l.editing && l.input.Text() == "" {
			return nil
		}
		x = s.Put(x, 0, " · ", muted)
	}
	cx, cy, ok := l.input.Draw(s.Sub(Rect{x, 0, max(right-x-1, 1), 1}), m.st, text, [2]int{}, true)
	if ok && l.editing && focused && m.modal == nil && m.menu == nil {
		return &caret{cx, cy}
	}
	return nil
}

// clickFilter is a click on the line: its ✕ clears the filter, and the rest
// goes into it.
func (m *Model) clickFilter(x, y int) bool {
	switch {
	case m.lay.unfilter.Contains(x, y):
		m.focus = focusGrid
		m.clearFilter()
	case m.lay.filter.Contains(x, y):
		m.openFilter()
		m.grid.fline.input.Click(x, y, 1, false)
	default:
		return false
	}
	return true
}

// filterItems are the grid menu's rows for the filter. why is what stops the
// menu's other rows.
func (m *Model) filterItems(why string) []menuItem {
	if why == "" {
		why = m.filterable()
	}
	cell := why
	if cell == "" && m.grid.Rows() == 0 {
		cell = "no value under the cursor"
	}
	items := []menuItem{
		{label: "Only this value", why: cell, act: func(m *Model) tea.Cmd { m.filterByCell(false); return nil }},
		{label: "Not this value", why: cell, act: func(m *Model) tea.Cmd { m.filterByCell(true); return nil }},
		{label: "Filter the rows…", key: menuKeyOf("filter"), why: why, act: (*Model).openFilter},
	}
	if m.grid.filter.On() {
		items = append(items, menuItem{label: "Clear the filter", act: func(m *Model) tea.Cmd { m.clearFilter(); return nil }})
	}
	return items
}
