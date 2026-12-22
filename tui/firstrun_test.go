package tui

import (
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/workspace"
)

// The results pane offers ways to start until something has been run (N-361).
func TestStarters(t *testing.T) {
	demo := func(cfg *config.Config) { cfg.Connections[0].Demo = true }

	t.Run("the sample, by keyboard", func(t *testing.T) {
		m := newTestModelCfg(t, demo)
		m.editor.SetText("")
		f := frame(m).Text()
		for _, want := range []string{workspace.StartersHead, "Run a sample query", "Add a connection…", "Postgres in Docker…", "^R runs it"} {
			if !strings.Contains(f, want) {
				t.Errorf("the pane lacks %q:\n%s", want, f)
			}
		}
		if strings.Contains(f, "Learn SQL") {
			t.Error("Learn SQL is offered, which the TUI does not have")
		}
		m.focus = focusGrid
		frame(m)
		key(t, m, "down")
		key(t, m, "up")
		key(t, m, "enter")
		if m.editor.Text() != workspace.SampleSQL || m.grid.Rows() != 8 {
			t.Errorf("the editor has %q, the grid %d rows", m.editor.Text(), m.grid.Rows())
		}
		if f := frame(m).Text(); strings.Contains(f, workspace.StartersHead) {
			t.Errorf("still offered after a run:\n%s", f)
		}
	})

	t.Run("the sample, beside a draft", func(t *testing.T) {
		m := newTestModelCfg(t, demo)
		m.editor.SetText("SELECT 1")
		x, y := findText(t, frame(m), "Run a sample query")
		click(t, m, x, y)
		if got := m.editor.Text(); got != "SELECT 1;\n\n"+workspace.SampleSQL {
			t.Errorf("the editor has %q", got)
		}
		if m.grid.Rows() != 8 {
			t.Errorf("the grid has %d rows, want the sample's 8", m.grid.Rows())
		}
	})

	t.Run("a connection", func(t *testing.T) {
		m := newTestModel(t)
		c := frame(m)
		if f := frame(m).Text(); strings.Contains(f, "sample query") {
			t.Errorf("a sample is offered on a connection that is no demo:\n%s", f)
		}
		x, y := findText(t, c, "Add a connection…")
		click(t, m, x, y)
		if _, ok := m.modal.(*connFormModal); !ok {
			t.Errorf("the form did not open: %T", m.modal)
		}
	})

	t.Run("in a small window", func(t *testing.T) {
		m := newTestModelCfg(t, demo)
		resize(t, m, 80, 24)
		if f := frame(m).Text(); !strings.Contains(f, "Postgres in Docker…") {
			t.Errorf("not all of them fit at 80×24:\n%s", f)
		}
	})

	t.Run("after a run that failed", func(t *testing.T) {
		m := newTestModelCfg(t, demo)
		m.editor.SetText("SELECT nope FROM nowhere")
		key(t, m, "ctrl+r")
		if f := frame(m).Text(); strings.Contains(f, workspace.StartersHead) {
			t.Errorf("offered over a failure:\n%s", f)
		}
	})
}
