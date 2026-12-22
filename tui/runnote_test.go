package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/config"
)

const slowSQL = "WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n) SELECT count(*) FROM n"

// failSQL runs a statement that fails (runSQL insists on one that works).
func failSQL(t *testing.T, m *Model) {
	t.Helper()
	m.editor.SetText("SELECT nope FROM cats")
	drive(t, m, nil, m.runQuery())
	if m.ws.LastErr() == "" {
		t.Fatal("setup: the run should have failed")
	}
}

// A failed run says so over the grid, and the rows under it are drawn as
// the previous result, at every window size (N-347).
func TestFailedRunOverTheGrid(t *testing.T) {
	for _, size := range [][2]int{{140, 45}, {100, 30}, {80, 24}} {
		m := newTestModel(t)
		drive(t, m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		runSQL(t, m, "SELECT name FROM cats ORDER BY id")
		c := frame(m)
		first := m.grid.res.Rows[0][0]
		x, y := findText(t, c, first)
		if c.StyleAt(x, y).Fg == m.st.muted.Fg {
			t.Fatalf("%v: setup: the rows are muted already", size)
		}

		failSQL(t, m)
		c = frame(m)
		nx, ny := findText(t, c, "✖ query failed after")
		if c.StyleAt(nx, ny).Fg != m.st.err.Fg {
			t.Errorf("%v: the failure is not in the error colour", size)
		}
		if l := c.Line(ny); size[0] > 100 && !strings.Contains(l, "no such column: nope") {
			t.Errorf("%v: the note reads %q", size, l)
		}
		// the row, below the note now
		if m.grid.view.Y <= ny {
			t.Fatalf("%v: the grid (y %d) is under the note (y %d)", size, m.grid.view.Y, ny)
		}
		if got := c.StyleAt(m.grid.view.X+3, m.grid.view.Y+1).Fg; got != m.st.muted.Fg {
			t.Errorf("%v: the previous rows are not dimmed", size)
		}

		// Esc in the grid takes it down
		m.focus = focusGrid
		key(t, m, "esc")
		if c = frame(m); strings.Contains(c.Text(), "✖ query failed") {
			t.Errorf("%v: Esc left the note up", size)
		}
		if !strings.Contains(m.status, "rows in") {
			t.Errorf("%v: status after Esc = %q", size, m.status)
		}

		// and so does its ✕
		failSQL(t, m)
		frame(m)
		click(t, m, m.lay.noteAct.X+m.lay.noteAct.W-1, m.lay.noteAct.Y)
		if m.ws.Failure() != nil {
			t.Errorf("%v: the ✕ did not dismiss", size)
		}
	}
}

// While a run is going, the pane says so over the old rows, with a Stop that
// works, and Run steps back (N-353).
func TestRunningOverTheGrid(t *testing.T) {
	m := newTestModel(t)
	runSQL(t, m, "SELECT name FROM cats")
	m.editor.SetText(slowSQL)
	cmd := m.runQuery()
	done := make(chan struct{})
	msgs := make(chan tea.Msg, 8)
	batch, ok := cmd().(tea.BatchMsg)
	if !ok {
		t.Fatal("setup: a run is a batch of its job and its ticker")
	}
	go func() { defer close(done); msgs <- batch[0]() }()

	if c := frame(m); strings.Contains(c.Text(), "◌ query") {
		t.Error("a run that has just started is already over the grid")
	}
	time.Sleep(runNoteAfter + 50*time.Millisecond)
	c := frame(m)
	_, ny := findText(t, c, "◌ query")
	if !strings.Contains(c.Line(ny), "■ Stop") {
		t.Errorf("no Stop on the note: %q", c.Line(ny))
	}
	if got := c.StyleAt(m.grid.view.X+3, m.grid.view.Y).Fg; got != m.st.muted.Fg {
		t.Error("the old rows are not dimmed")
	}
	for _, b := range m.lay.buttons {
		if b.id == btnRun && b.enabled || b.id == btnStop && !b.enabled {
			t.Errorf("button %q enabled = %v during a run", b.label, b.enabled)
		}
	}
	click(t, m, m.lay.noteAct.X, m.lay.noteAct.Y)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the note's Stop did not stop the run")
	}
	drive(t, m, <-msgs)
	if c = frame(m); !strings.Contains(c.Text(), "■ query stopped after") {
		t.Errorf("after the stop:\n%s", c.Text())
	}
}

// A connection that would not open wears a ✖ until the next try, and the
// status bar says why (N-347).
func TestFailedConnectMarked(t *testing.T) {
	m := newTestModelCfg(t, func(cfg *config.Config) {
		cfg.Connections = append(cfg.Connections, config.Connection{Name: "down", Driver: "sqlite", DSN: "file:/no/such/dir/x.db?mode=ro"})
	})
	rowOf := func(name string) listItem {
		for _, it := range m.conns.items {
			if it.label == name {
				return it
			}
		}
		t.Fatalf("no row %q", name)
		return listItem{}
	}
	cmd := m.setActive("down")
	if rowOf("down").mark != "" {
		t.Error("marked before the try has failed")
	}
	drive(t, m, nil, cmd)
	if it := rowOf("down"); it.mark != "✖" || it.markSt == nil || it.markSt.Fg != m.st.err.Fg {
		t.Errorf("the row's mark = %q", it.mark)
	}
	if !strings.HasPrefix(m.status, "error: connect to down failed: ") {
		t.Errorf("status = %q", m.status)
	}
	c := frame(m)
	x, y := findText(t, c, "error: connect")
	if c.StyleAt(x, y).Fg != m.st.err.Fg {
		t.Error("the status is not in the error colour")
	}
	// the connection still in use keeps its ●
	if rowOf(config.DemoSQLite).mark != "●" {
		t.Error("the active connection lost its mark")
	}
	cmd = m.setActive("down") // the next try takes it off, until it fails too
	if rowOf("down").mark != "" {
		t.Error("the mark outlived the next try")
	}
	drive(t, m, nil, cmd)
	if rowOf("down").mark != "✖" {
		t.Error("the second failure is not marked")
	}
}
