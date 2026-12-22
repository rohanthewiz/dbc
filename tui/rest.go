package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/workspace"
)

// The rest of a cut result (N-363): what can be had, and the words for it, are
// the workspace's (workspace/rest.go). Here is where it is asked for:
//
//	╭─ Results · first 1,000 rows · more on the server · get more ▾ · 1.2ms ─╮
//	             └────────── a click anywhere here ─────────────┘
//	                          opens the menu below
//
//	  the grid's right-click menu, the palette's three commands, and the
//	  "All rows…" button of the export dialog lead to the same places.

// restWord is the control in the results title, after the notice.
const restWord = "get more ▾"

// placeRest notes where the title of the results pane, as drawn at r, has the
// cut notice and its control, for a click. title is the title as it was drawn,
// perhaps shortened, in which case what is left of the two still answers.
// With the plan on screen the title is a tab, and a click there switches to it.
func (m *Model) placeRest(r Rect, title string) {
	m.lay.rest = Rect{}
	cut := cutTitle(m.ws.LastResult())
	if cut == "" || m.resTab == tabPlan && m.planv.plan != nil {
		return
	}
	if w := min(width(cut+" · "+restWord), width(title)-width(resultsLead)); w > 0 {
		m.lay.rest = Rect{r.X + titleAt + width(resultsLead), r.Y, w, 1}
	}
}

// restItems are the menu's rows, nil when the result on screen is not cut.
func (m *Model) restItems() []menuItem {
	rest, cut := m.ws.ResultRest()
	if !cut {
		return nil
	}
	var items []menuItem
	for _, row := range rest.Rows() {
		items = append(items, menuItem{label: row.Label, why: row.Why,
			act: func(m *Model) tea.Cmd { return m.giveRest(row.ID) }})
	}
	return items
}

// openRestMenu opens the "get more" menu at (x, y).
func (m *Model) openRestMenu(x, y int) {
	items := m.restItems()
	if items == nil {
		return
	}
	m.focus = focusGrid
	m.openMenu(x, y, append([]menuItem{heading(cutTitle(m.ws.LastResult()))}, items...))
}

// giveRest carries out one of the menu's rows, by its id: fetch-more,
// fetch-all or export-all.
func (m *Model) giveRest(id string) tea.Cmd {
	t, _, _, ok := m.curResultTab()
	if !ok {
		m.log(logWarn, noResult)
		return nil
	}
	if id == workspace.ExportAll {
		if rest, cut := m.ws.ResultRest(); !cut || rest.Why != "" {
			m.logf(logWarn, "can't export more than the grid holds: %s", rest.Why)
			return nil
		}
		m.openExport()
		if e, ok := m.modal.(*exportModal); ok {
			e.setAll()
		}
		return nil
	}
	return m.startRun(m.ws.FetchRest(t.ID, id == workspace.FetchAll))
}

// setAll turns the export dialog to every row of the statement, read again
// from the server and written to the file as they come. Nothing holds them, so
// the clipboard is not offered, nor a format that needs them all first.
func (e *exportModal) setAll() {
	was := e.formats[e.fmtIdx]
	e.all, e.formats, e.fmtIdx = true, nil, 0
	for _, name := range export.Names() {
		if f, err := export.ParseFormat(name); err == nil && export.StreamsRows(f) {
			if name == was {
				e.fmtIdx = len(e.formats)
			}
			e.formats = append(e.formats, name)
		}
	}
	e.path.placeholder = "e.g. results.csv"
	e.hoverBtn = -1
}

// runAll starts the export of every row to path. The dialog stays open when
// that is refused (no such directory, a run in the way), to put it right.
func (e *exportModal) runAll(m *Model, path string) (tea.Cmd, bool) {
	t, _, _, ok := m.curResultTab()
	if !ok {
		m.log(logWarn, noResult)
		return nil, true
	}
	st, err := m.ws.ExportRest(t.ID, workspace.RestFile{Format: e.format(), Path: path, View: m.grid.cols})
	return m.startRun(st, err), err == nil
}
