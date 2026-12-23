package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/model"
)

// A range with numbers says what they come to, one without its size, in both
// orientations and at both sizes of terminal; a sort's label gives way.
func TestRangeTotals(t *testing.T) {
	for _, size := range [][2]int{{100, 30}, {80, 24}} {
		m := newTestModel(t)
		resize(t, m, size[0], size[1])
		m.focus = focusEditor
		m.editor.SetText("SELECT 'Leo' AS name, 1200.5 AS price UNION ALL SELECT 'Ada', 3 UNION ALL SELECT 'Bo', NULL UNION ALL SELECT 'Cy', 1")
		key(t, m, "ctrl+r")
		m.focus = focusGrid
		m.grid.Sort(1)
		m.grid.moveTo(0, 1, false)
		says := func(want string, not ...string) {
			t.Helper()
			text := frame(m).Text()
			if !strings.Contains(text, want) {
				t.Errorf("%v: no %q in\n%s", size, want, text)
			}
			for _, s := range not {
				if strings.Contains(text, s) {
					t.Errorf("%v: %q in\n%s", size, s, text)
				}
			}
		}
		says("sorted by price asc", "sum")
		key(t, m, "shift+down")
		says("· 2 cells · sum 4 · avg 2 · min 1 · max 3")
		key(t, m, "shift+down")
		key(t, m, "shift+down") // and the NULL, which sorts last
		says("· 4 cells · 3 numbers · sum 1,204.5 · avg 401.5")
		key(t, m, "t")
		says("sum 1,204.5", "selected")
		key(t, m, "t")
		m.grid.moveTo(0, 0, false)
		key(t, m, "shift+down")
		says("· 2×1 selected", "sum")
		key(t, m, "esc")
		says("sorted by price asc", "selected")
	}
}

// Past asyncTotals cells they are added up off the loop, one range at a time,
// and what lands late for a range that has moved on is not shown.
func TestBigTotalsRunOffTheLoop(t *testing.T) {
	g := newGrid()
	r := &model.Result{Columns: []string{"v"}}
	for i := range asyncTotals + 10 {
		r.Rows = append(r.Rows, []string{fmt.Sprint(i)})
		r.Raw = append(r.Raw, []any{int64(i)})
	}
	g.SetResult(r, 0)
	g.moveTo(asyncTotals+5, 0, true)
	first := g.addUp()
	if first == nil || g.totals.parts != nil {
		t.Fatal("a big range was added up on the loop")
	}
	g.moveTo(asyncTotals+6, 0, true)
	if g.addUp() != nil {
		t.Error("a second one was started beside the first")
	}
	g.added(first().(totalsMsg))
	if g.totals.of == g.rangeKey() {
		t.Error("the first range's totals pass for the second's")
	}
	second := g.addUp()
	if second == nil {
		t.Fatal("the range that was moved on to is never added up")
	}
	g.added(second().(totalsMsg))
	if g.totals.of != g.rangeKey() || !strings.HasPrefix(strings.Join(g.totals.parts, " "), "100,007 cells sum ") {
		t.Errorf("totals: %+v", g.totals)
	}
	g.moveTo(1, 0, false)
	if g.addUp() != nil || g.totals.parts != nil {
		t.Error("totals of no range")
	}
}
