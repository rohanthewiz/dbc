package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/model"
)

// cutModel is a model whose last query was cut: 8 cats, max_rows 5.
func cutModel(t *testing.T) *Model {
	t.Helper()
	m := newTestModelCfg(t, func(c *config.Config) { c.MaxRows = 5 })
	key(t, m, "ctrl+r")
	if r := m.ws.LastResult(); r == nil || !r.Truncated || len(r.Rows) != 5 {
		t.Fatalf("the result should be cut at 5 rows: %+v", r)
	}
	return m
}

// TestResultsTitleSaysCut is N-346: the results title of a result cut at
// max_rows gives its rows as the first of more, in the warning colour, at
// more than one size, focused or not, and in the tab the title becomes
// beside a plan. Only the notice is coloured: the rest of the title and the
// pane's corner keep their style.
func TestResultsTitleSaysCut(t *testing.T) {
	const notice = "first 5 rows · more on the server"
	m := cutModel(t)
	check := func(name string) {
		t.Helper()
		c := frame(m)
		x, y := findText(t, c, notice)
		if y != m.lay.results.Y {
			t.Errorf("%s: the notice is on row %d, the results title on %d", name, y, m.lay.results.Y)
		}
		for i := range width(notice) {
			if got := c.cells[y*c.W+x+i].st.Fg; got != m.st.warn.Fg {
				t.Fatalf("%s: cell %d of the notice is not in the warning colour", name, i)
			}
		}
		for _, at := range []int{x - 1, x - 3, x + width(notice) + 1, m.lay.results.X + m.lay.results.W - 1} {
			if c.cells[y*c.W+at].st.Fg == m.st.warn.Fg {
				t.Errorf("%s: cell %d, outside the notice, is in the warning colour", name, at)
			}
		}
	}
	for _, sz := range []tea.WindowSizeMsg{{Width: 140, Height: 45}, {Width: 100, Height: 30}, {Width: 80, Height: 24}} {
		drive(t, m, sz)
		m.focus = focusEditor
		check("unfocused")
		m.focus = focusGrid
		check("focused")
	}

	// a title cut short keeps what fits of it, and the corner is not coloured
	drive(t, m, tea.WindowSizeMsg{Width: 40, Height: 24})
	c := frame(m)
	if r := m.lay.results; c.cells[r.Y*c.W+r.X+r.W-1].st.Fg == m.st.warn.Fg {
		t.Error("the pane's corner took the warning colour")
	}

	// beside ◈ Plan the title is a tab
	drive(t, m, tea.WindowSizeMsg{Width: 140, Height: 45})
	key(t, m, "ctrl+x")
	if m.planv.plan == nil {
		t.Fatalf("no plan: %s", logText(m))
	}
	check("beside the plan")
}

// A whole result's title keeps its plain count.
func TestResultsTitleOfAWholeResult(t *testing.T) {
	m := newTestModel(t)
	key(t, m, "ctrl+r")
	findText(t, frame(m), "Results · 8 rows · ")
	if s := cutTitle(m.ws.LastResult()); s != "" {
		t.Errorf("cutTitle = %q", s)
	}
	if s := cutTitle(&model.Result{IsExec: true, Truncated: true}); s != "" {
		t.Errorf("an exec's cutTitle = %q", s)
	}
}

// Copies of every row of a cut result, whole or picked by hand, say they
// are incomplete; a smaller piece is just what was picked.
func TestCopySaysCut(t *testing.T) {
	m := cutModel(t)
	m.focus = focusGrid
	last := func() string {
		lines := strings.Split(strings.TrimSpace(logText(m)), "\n")
		return lines[len(lines)-1]
	}
	drive(t, m, nil, m.copyGrid(copyCSV, true))
	if want := "copied the result (incomplete: the first 5 rows) as CSV"; !strings.Contains(last(), want) {
		t.Errorf("a whole copy logged %q, want %q", last(), want)
	}
	m.grid.anc, m.grid.cur, m.grid.sel = cell2{0, 0}, cell2{4, 1}, true
	drive(t, m, nil, m.copyGrid(copyText, false))
	if want := "copied 5×2 cells (incomplete: the first 5 rows)"; !strings.Contains(last(), want) {
		t.Errorf("a copy of every row logged %q, want %q", last(), want)
	}
	m.grid.cur = cell2{3, 1}
	drive(t, m, nil, m.copyGrid(copyText, false))
	if !strings.Contains(last(), "copied 4×2 cells") || strings.Contains(last(), "incomplete") {
		t.Errorf("a copy of a part logged %q", last())
	}
	key(t, m, "shift+Y")
	if strings.Contains(last(), "incomplete") {
		t.Errorf("a copy of a row logged %q", last())
	}
}

// The export dialog says a cut result is incomplete before the file is
// written, at 80×24 as well, and the log says it after, transposed too.
func TestExportSaysCut(t *testing.T) {
	m := cutModel(t)
	drive(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	key(t, m, "ctrl+e")
	findText(t, frame(m), "▲ incomplete: the first 5 rows — more on the server")
	findText(t, frame(m), "⤓ Save to file") // not drawn over
	path := filepath.Join(t.TempDir(), "out.html")
	export := func() {
		t.Helper()
		md, ok := m.modal.(*exportModal)
		if !ok {
			t.Fatalf("modal = %T", m.modal)
		}
		for i, f := range md.formats {
			if f == "html" {
				md.fmtIdx = i
			}
		}
		md.path.SetText(path)
		cmd, _ := md.run(m, false)
		m.modal = nil
		drive(t, m, nil, cmd)
	}
	export()
	if !strings.Contains(logText(m), "exported the result (incomplete: the first 5 rows) as html to ") {
		t.Errorf("log: %s", logText(m))
	}
	if want := "exported out.html: the result (incomplete: the first 5 rows)"; m.status != want {
		t.Errorf("status = %q, want %q", m.status, want)
	}
	if b, err := os.ReadFile(path); err != nil || !strings.Contains(string(b), "(truncated)") {
		t.Errorf("the exported page should say it is cut (%v)", err)
	}

	m.focus = focusGrid
	key(t, m, "t")
	key(t, m, "ctrl+e")
	export()
	if !strings.Contains(logText(m), "exported the result (incomplete: the first 5 rows, transposed) as html to ") {
		t.Errorf("log: %s", logText(m))
	}

	// a whole result's dialog has no such line
	m = newTestModel(t)
	key(t, m, "ctrl+r")
	key(t, m, "ctrl+e")
	if s := frame(m).Text(); strings.Contains(s, "incomplete") {
		t.Errorf("a whole result is called incomplete:\n%s", s)
	}
}
