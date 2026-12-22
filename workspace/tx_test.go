package workspace

import (
	"errors"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/db"
)

// Held is the engine's word on the session, and EndTx is Commit and
// Rollback: on the same session, refused with none open, and not in the
// history, being dbc's statement and not the user's (N-357).
func TestHeldAndEndTx(t *testing.T) {
	w := newTestWorkspace(t)
	if conn, h := w.Held(); conn != "" || h != (db.Held{}) {
		t.Fatalf("held before any run: %q %+v", conn, h)
	}
	// a run that must work, or what follows would pass for the wrong reason
	do := func(stmt string) *RunDone {
		t.Helper()
		ev := run(t, w, stmt)
		if ev.Err != nil {
			t.Fatalf("%s: %v", stmt, ev.Err)
		}
		return ev
	}
	do("INSERT INTO cats (name, breed, age) VALUES ('Autocommitted', 'x', 1)")
	if conn, h := w.Held(); conn != demo || h.Any() || h.Tx != db.TxNone {
		t.Errorf("after a write that committed by itself: %q %+v", conn, h)
	}
	var r *Refusal
	if _, err := w.EndTx(true); !errors.As(err, &r) || r.Note.Text != "no transaction is open" {
		t.Errorf("commit with none open: %v", err)
	}

	count := func(name string) string {
		return do("SELECT count(*) FROM cats WHERE name = '" + name + "'").Result.Rows[0][0]
	}
	for _, c := range []struct {
		commit bool
		name   string
		want   string
	}{{true, "Kept", "1"}, {false, "Undone", "0"}} {
		do("BEGIN")
		do("INSERT INTO cats (name, breed, age) VALUES ('" + c.name + "', 'x', 1)")
		if _, h := w.Held(); h.Tx != db.TxOpen || !h.Any() {
			t.Fatalf("in a transaction the session holds %+v", h)
		}
		st, err := w.EndTx(c.commit)
		if err != nil {
			t.Fatal(err)
		}
		if ev := st.Job().(*RunDone); ev.Err != nil {
			t.Fatal(ev.Err)
		}
		if r := w.LastResult(); r == nil || r.Affected != 1 {
			t.Errorf("EndTx(%v) put %+v on screen in place of the INSERT's result", c.commit, r)
		}
		if _, h := w.Held(); h.Tx != db.TxNone {
			t.Errorf("EndTx(%v) left %+v", c.commit, h)
		}
		if got := count(c.name); got != c.want {
			t.Errorf("EndTx(%v): %s rows of %s, want %s", c.commit, got, c.name, c.want)
		}
	}
	for _, h := range w.History().Recent() {
		if s := strings.ToUpper(h.SQL); s == "COMMIT" || s == "ROLLBACK" {
			t.Errorf("the history has dbc's own %s", s)
		}
	}
}
