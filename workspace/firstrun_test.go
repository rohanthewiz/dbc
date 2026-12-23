package workspace

import (
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/commands"
)

// The ways to start: per UI, per connection, and gone with the first run.
func TestStarters(t *testing.T) {
	ids := func(ss []Starter) string {
		var out []string
		for _, s := range ss {
			if s.Label == "" || s.Note == "" {
				t.Errorf("%s has no words: %+v", s.ID, s)
			}
			out = append(out, s.ID)
		}
		return strings.Join(out, " ")
	}
	w := newTestWorkspace(t)
	if got := ids(w.Starters(commands.Web)); got != "add-conn docker learn" {
		t.Errorf("dbc web offers %q", got)
	}
	if got := ids(w.Starters(commands.TUI)); got != "add-conn docker" {
		t.Errorf("the TUI offers %q", got)
	}
	for i := range w.cfg.Connections {
		w.cfg.Connections[i].Demo = true
	}
	if got := ids(w.Starters(commands.TUI)); got != "sample add-conn docker" {
		t.Errorf("on a demo the TUI offers %q", got)
	}
	w.record("SELECT 1", nil)
	if got := w.Starters(commands.Web); got != nil {
		t.Errorf("after a run dbc web offers %v", got)
	}
}
