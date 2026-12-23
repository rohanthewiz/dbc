package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/commands"
	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/workspace"
)

// filterModel is the demo's cats (name, breed, age) in the grid.
func filterModel(t *testing.T, tweak func(*config.Config)) *Model {
	t.Helper()
	m := newTestModelCfg(t, func(c *config.Config) {
		if tweak != nil {
			tweak(c)
		}
	})
	m.focus = focusEditor
	m.editor.SetText("SELECT name, breed, age FROM cats ORDER BY id")
	key(t, m, "ctrl+r")
	m.focus = focusGrid
	return m
}

// keptNames is the first column as the grid now shows it.
func keptNames(m *Model) []string {
	var out []string
	for r := range m.grid.Rows() {
		v, _, _ := m.grid.value(r, 0)
		out = append(out, v)
	}
	return out
}

// f narrows the rows as it is typed in, Enter keeps that, and Esc brings the
// others back with the cursor still on its row.
func TestFilterLine(t *testing.T) {
	m := filterModel(t, nil)
	all := keptNames(m)
	want := all[3]
	key(t, m, "f")
	typeText(t, m, strings.ToUpper(want))
	if got := keptNames(m); !slices.Contains(got, want) || len(got) >= len(all) {
		t.Fatalf("typed %q: %v of %v", want, got, all)
	}
	kept := len(keptNames(m))
	text := frame(m).Text()
	for _, s := range []string{plainKept(kept, len(all)), filterMark, "Esc clear"} {
		if !strings.Contains(text, s) {
			t.Errorf("no %q in\n%s", s, text)
		}
	}
	key(t, m, "enter")
	key(t, m, "y") // the keys are the grid's again
	if m.grid.fline == nil || m.grid.fline.input.Text() != strings.ToUpper(want) {
		t.Fatal("Enter dropped the filter, or y was typed into it")
	}
	if got := lastClip(t).Text; got != want {
		t.Errorf("y copied %q, want %q", got, want)
	}
	drive(t, m, nil, m.copyGrid(copyCSV, true))
	if got := strings.Count(strings.TrimSpace(lastClip(t).Text), "\n"); got != kept {
		t.Errorf("the whole result as CSV has %d rows, want the %d kept", got, kept)
	}
	if log := logText(m); !strings.Contains(log, plainKept(kept, len(all))+", filtered") {
		t.Errorf("the copy did not say it was filtered:\n%s", log)
	}
	key(t, m, "esc")
	if got := keptNames(m); !slices.Equal(got, all) || m.grid.cur.row != 3 || m.grid.fline != nil {
		t.Errorf("Esc: %v, the cursor on row %d, want all of them and row 3", got, m.grid.cur.row)
	}
}

func plainKept(kept, of int) string { return itoa(kept) + " of " + itoa(of) + " rows" }

// The menu's rows keep, or drop, the rows with the value under the click, and
// add up. A sort stays, and a later one is of the rows kept.
func TestFilterByCell(t *testing.T) {
	m := filterModel(t, nil)
	all := len(m.grid.res.Rows)
	breed := func(r int) string { v, _, _ := m.grid.value(r, 1); return v }
	first := breed(0)
	x, y := findText(t, frame(m), first)
	rightClick(t, m, x, y)
	pickMenu(t, m, "Not this value")
	for r := range m.grid.Rows() {
		if breed(r) == first {
			t.Fatalf("row %d still has %q", r, first)
		}
	}
	if m.grid.Rows() == 0 || m.grid.Rows() == all {
		t.Fatalf("%d of %d rows", m.grid.Rows(), all)
	}
	if text := frame(m).Text(); !strings.Contains(text, "breed is not "+first) {
		t.Errorf("the line does not say what is left out:\n%s", text)
	}
	m.grid.Sort(0)
	if got := keptNames(m); !slices.IsSortedFunc(got, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) }) {
		t.Errorf("sorted by name: %v", got)
	}
	m.grid.moveTo(0, 0, false)
	name := keptNames(m)[0]
	c, _ := commands.Get(commands.TUI, "only-value")
	m.perform(c)
	if got := keptNames(m); len(got) != 1 || got[0] != name || len(m.grid.filter.Tests) != 2 {
		t.Errorf("only %q: %v, %+v", name, got, m.grid.filter.Tests)
	}

	// the line's ✕, by the mouse
	frame(m)
	click(t, m, m.lay.unfilter.X+1, m.lay.unfilter.Y)
	if len(keptNames(m)) != all || m.grid.sortCol != 0 {
		t.Errorf("✕: %d rows, sorted on %d; want %d and the sort as it was", len(keptNames(m)), m.grid.sortCol, all)
	}
}

// A rerun keeps the filter, and another statement does not. Another result
// tab has its own.
func TestFilterFollowsTheResult(t *testing.T) {
	m := filterModel(t, nil)
	m.grid.moveTo(0, 0, false)
	m.filterByCell(false)
	key(t, m, "P")
	key(t, m, "r")
	if len(keptNames(m)) != 1 || !m.grid.filter.On() {
		t.Fatalf("after a rerun: %v", keptNames(m))
	}
	m.focus = focusEditor
	m.editor.SetText("SELECT name FROM cats")
	key(t, m, "ctrl+r") // into a tab of its own, the other one pinned
	if m.grid.filter.On() || m.grid.fline != nil {
		t.Error("another statement's result came filtered")
	}
	m.focus = focusGrid
	key(t, m, "{")
	if len(keptNames(m)) != 1 {
		t.Errorf("back in the first tab: %v", keptNames(m))
	}
}

// The text is looked for in the columns shown, and hiding one looks again.
func TestFilterAndHiddenColumns(t *testing.T) {
	m := filterModel(t, nil)
	m.grid.setFilter(workspace.Filter{Text: m.grid.res.Rows[0][1]})
	if m.grid.Rows() == 0 {
		t.Fatal("the breed is not found")
	}
	m.grid.moveTo(0, 1, false)
	m.hideColumns()
	if m.grid.Rows() != 0 || !strings.Contains(frame(m).Text(), "no row here has it") {
		t.Errorf("with the breed hidden: %d rows\n%s", m.grid.Rows(), frame(m).Text())
	}
	key(t, m, "t") // on its side it says so too, and nothing falls over
	if !strings.Contains(frame(m).Text(), "no row here has it") {
		t.Errorf("transposed:\n%s", frame(m).Text())
	}
	key(t, m, "t")
	m.showAllColumns()
	if m.grid.Rows() == 0 {
		t.Error("with the breed back: no rows")
	}
}

// Of a cut result the title goes on saying there is more, and what it opens
// stays where it is drawn. A fetch keeps the filter.
func TestFilterOfACutResult(t *testing.T) {
	for _, size := range [][2]int{{100, 30}, {80, 24}} {
		m := filterModel(t, func(c *config.Config) { c.MaxRows = 5 })
		resize(t, m, size[0], size[1])
		m.grid.moveTo(0, 0, false)
		m.filterByCell(false)
		text := frame(m).Text()
		if !strings.Contains(text, "1 of the first 5 rows") {
			t.Errorf("%v: the title:\n%s", size, text)
		}
		m.openExport()
		if text = frame(m).Text(); !strings.Contains(text, "incomplete: 1 of the first 5 rows, filtered") {
			t.Errorf("%v: the export dialog:\n%s", size, text)
		}
		key(t, m, "esc")
		frame(m)
		click(t, m, m.lay.rest.X+1, m.lay.rest.Y)
		pickMenu(t, m, "Fetch")
		if m.grid.res.Truncated || len(keptNames(m)) != 1 {
			t.Errorf("%v: after the fetch: cut %v, %v", size, m.grid.res.Truncated, keptNames(m))
		}
		m.grid.setFilter(workspace.Filter{Text: "zzz"})
		if text = frame(m).Text(); !strings.Contains(text, "0 of 8 rows") || !strings.Contains(text, filterMark+" zzz") {
			t.Errorf("%v: with no row left:\n%s", size, text)
		}
	}
}

// A result past asyncSortRows is filtered off the loop, and an answer the text
// has moved on from is dropped. A sort asked for in between still happens.
func TestBigFilterRunsOffTheLoop(t *testing.T) {
	r := bigNames(asyncSortRows + 1)
	g := newGrid()
	g.SetResult(r, 1000)
	ask := func(text string) { f := g.filter; f.Text = text; g.setFilter(f) }

	g.Sort(1) // off the loop, and never lands: the filter takes it along
	ask("name 77")
	if !g.filtering || !g.sorting || len(g.order) != len(r.Rows) {
		t.Fatalf("filtering %v, sorting %v, %d rows: it ran in the key press", g.filtering, g.sorting, len(g.order))
	}
	stale := g.takeSort()
	ask("name 777")
	last := g.takeSort()
	g.sorted(stale().(sortDoneMsg))
	if g.applied.On() {
		t.Error("a superseded filter's answer landed")
	}
	g.sorted(last().(sortDoneMsg))
	if g.filtering || len(g.order) == 0 || len(g.order) == len(r.Rows) || g.shown != min(len(g.order), 1000) {
		t.Fatalf("filtering %v, %d rows, %d shown", g.filtering, len(g.order), g.shown)
	}
	var got []string
	for _, ri := range g.order {
		if v := r.Rows[ri][1]; !strings.Contains(strings.ToLower(v), "name 777") {
			t.Fatalf("kept %q", v)
		}
		got = append(got, strings.ToLower(r.Rows[ri][1]))
	}
	if !slices.IsSorted(got) {
		t.Error("the sort under the filter was lost")
	}
	ask("") // off: every row, at once, still sorted
	if g.filtering || len(g.order) != len(r.Rows) || g.order[0] == 0 && g.order[1] == 1 {
		t.Errorf("cleared: filtering %v, %d rows", g.filtering, len(g.order))
	}
}
