package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/workspace"
)

// The control sits beside the cut notice at every size, and a click on it, or
// on the notice, offers the ways to the rest. A whole result has neither.
func TestGetMoreIsBesideTheNotice(t *testing.T) {
	m := cutModel(t)
	for _, sz := range []tea.WindowSizeMsg{{Width: 140, Height: 45}, {Width: 100, Height: 30}, {Width: 80, Height: 24}} {
		drive(t, m, sz)
		x, y := findText(t, frame(m), restWord)
		if y != m.lay.results.Y {
			t.Fatalf("%dx%d: the control is on row %d, the title on %d", sz.Width, sz.Height, y, m.lay.results.Y)
		}
		for _, at := range []int{x, x + width(restWord) - 1, x - 5} { // the last is the notice
			click(t, m, at, y)
			if m.menu == nil {
				t.Fatalf("%dx%d: a click at %d opened nothing", sz.Width, sz.Height, at)
			}
			for _, row := range []string{"Fetch 10,000 rows", "Fetch all rows, up to 500,000", "Export all rows to a file…"} {
				findText(t, frame(m), row)
			}
			key(t, m, "esc")
		}
	}
	x, y := findText(t, frame(m), restWord)
	click(t, m, x, y)
	pickMenu(t, m, "Fetch all rows")
	if r := m.ws.LastResult(); r.Truncated || len(r.Rows) != 8 || m.grid.Rows() != 8 {
		t.Fatalf("fetch all: %d rows, %d in the grid", len(r.Rows), m.grid.Rows())
	}
	if text := frame(m).Text(); strings.Contains(text, restWord) || !m.lay.rest.Empty() {
		t.Error("a whole result still offers more")
	}
}

// Rows that were asked for are all shown: max_display_rows is for the others.
func TestFetchedRowsAreAllShown(t *testing.T) {
	m := newTestModelCfg(t, func(c *config.Config) { c.MaxRows, c.MaxDisplayRows = 5, 3 })
	key(t, m, "ctrl+r")
	if m.grid.Rows() != 3 {
		t.Fatalf("the grid shows %d rows, max_display_rows is 3", m.grid.Rows())
	}
	drive(t, m, nil, m.giveRest(workspace.FetchMore))
	if m.grid.Rows() != 8 {
		t.Errorf("after fetching more, the grid shows %d of 8 rows", m.grid.Rows())
	}
}

// The grid's menu has the rows too, and beside a plan, where a click on the
// Results tab switches to it, the notice works only once it is on screen.
func TestGetMoreFromTheGridAndBesideAPlan(t *testing.T) {
	m := cutModel(t)
	rightClick(t, m, m.lay.results.X+4, m.lay.results.Y+3)
	findText(t, frame(m), "Fetch 10,000 rows")
	key(t, m, "esc")

	key(t, m, "ctrl+x") // a plan: the title becomes two tabs, the plan's shown
	frame(m)
	if m.resTab != tabPlan || !m.lay.rest.Empty() {
		t.Fatalf("the plan is on screen, the notice's rect is %+v", m.lay.rest)
	}
	x, y := findText(t, frame(m), restWord)
	click(t, m, x, y)
	if m.menu != nil || m.resTab != tabResults {
		t.Fatalf("a click on the other tab: menu %v, tab %v", m.menu != nil, m.resTab)
	}
	x, y = findText(t, frame(m), restWord)
	click(t, m, x, y)
	if m.menu == nil {
		t.Error("the control beside a plan opened nothing")
	}
}

// The export dialog of a cut result goes over to every row, which it writes
// past the cap, without the columns the grid hides, and leaves the grid be.
func TestExportAllRowsDialog(t *testing.T) {
	m := cutModel(t)
	cols := len(m.grid.cols)
	m.hideColumns()
	before := m.ws.LastResult()
	key(t, m, "ctrl+e")
	x, y := findText(t, frame(m), "All rows…")
	click(t, m, x, y)
	c := frame(m)
	findText(t, c, "Export all rows")
	findText(t, c, "with no row limit")
	if text := c.Text(); strings.Contains(text, "Copy to clipboard") || strings.Contains(text, " markdown ") || strings.Contains(text, "incomplete") {
		t.Errorf("the dialog for all rows still offers what cannot be:\n%s", text)
	}
	e := m.modal.(*exportModal)

	key(t, m, "enter") // no file yet: it asks for one, there being no copy to make
	if m.modal != e || !e.onPath {
		t.Fatal("with no file named, the dialog should stay, in the file's field")
	}
	typeText(t, m, filepath.Join(t.TempDir(), "none", "x.csv"))
	key(t, m, "enter")
	if m.modal != e {
		t.Fatal("a path in no directory closed the dialog")
	}
	path := filepath.Join(t.TempDir(), "all.csv")
	e.path.SetText(path)
	key(t, m, "enter")
	if m.modal != nil {
		t.Fatal("the dialog is still open")
	}
	b, err := os.ReadFile(path)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if err != nil || len(lines) != 9 || strings.Count(lines[0], ",") != cols-2 {
		t.Errorf("err %v, %d lines, header %q (the grid had %d columns, one hidden)", err, len(lines), lines[0], cols)
	}
	if m.ws.LastResult() != before {
		t.Error("the export changed the result on screen")
	}
	if want := "exported 8 rows as csv to " + path; !strings.Contains(logText(m), want) || !strings.Contains(m.status, want) {
		t.Errorf("status %q; the log:\n%s", m.status, logText(m))
	}
}

// What cannot be run again is greyed, with the reason, and not in the dialog.
func TestGetMoreOfAPreview(t *testing.T) {
	m := newTestModel(t)
	if err := m.ws.ShowResult("k", "preview x", &model.Result{Query: "preview x", Columns: []string{"a"},
		Rows: [][]string{{"1"}}, Raw: [][]any{{"1"}}, Truncated: true}); err != nil {
		t.Fatal(err)
	}
	m.syncResults()
	for _, it := range m.restItems() {
		if !strings.Contains(it.why, "no statement") {
			t.Errorf("%q: %q", it.label, it.why)
		}
	}
	key(t, m, "ctrl+e")
	if text := frame(m).Text(); !strings.Contains(text, "incomplete: the first row") || strings.Contains(text, "All rows…") {
		t.Errorf("the export dialog of a preview:\n%s", text)
	}
}
