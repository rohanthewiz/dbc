package workspace

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/config"
)

// askOf runs buf from the editor and returns the question it raised, nil
// when it started (it is then run to its end).
func askOf(t *testing.T, w *Workspace, buf string, all bool, ok string) *Ask {
	t.Helper()
	st, err := w.RunAsked(Editor{Text: buf}, all, Answers{OK: ok})
	if err == nil {
		if ev := st.Job().(*RunDone); ev.Err != nil {
			t.Fatalf("%q: %v", buf, ev.Err)
		}
		return nil
	}
	var r *Refusal
	if !errors.As(err, &r) || r.Reason != NeedsOK || r.Ask == nil {
		t.Fatalf("%q: %v, want a question", buf, err)
	}
	return r.Ask
}

// A DELETE with no WHERE is not run until its question is answered, and the
// answer is good for that statement on that connection alone.
func TestRunAsks(t *testing.T) {
	w := newTestWorkspace(t)
	count := func() string {
		t.Helper()
		return run(t, w, "SELECT count(*) FROM cats").Result.Rows[0][0]
	}
	before := count()
	logged := len(w.hist.Recent())
	a := askOf(t, w, "DELETE FROM cats", false, "")
	if a == nil {
		t.Fatal("DELETE FROM cats ran unasked")
	}
	if a.Title != "Run this on demo-sqlite?" || a.Yes != "Run it" || len(a.Items) != 1 ||
		a.Items[0] != (AskItem{Why: "DELETE with no WHERE", SQL: "DELETE FROM cats"}) ||
		!strings.Contains(a.Hint, `confirm_writes is "risky"`) {
		t.Errorf("the question is %+v", a)
	}
	if n := count(); n != before {
		t.Fatalf("%s cats after the question, %s before", n, before)
	}
	if got := len(w.hist.Recent()); got != logged {
		t.Errorf("a statement not run is in the history (%d entries, was %d)", got, logged)
	}
	// the yes to one statement is no yes to another
	if b := askOf(t, w, "DELETE FROM cats -- all of them", false, a.Key); b == nil || b.Key == a.Key {
		t.Errorf("another statement ran on the first one's yes: %+v", b)
	}
	if askOf(t, w, "DELETE FROM cats", false, a.Key) != nil || count() != "0" {
		t.Errorf("the yes did not run it: %s cats", count())
	}
	if askOf(t, w, "DELETE FROM cats WHERE id = 1", false, "") != nil {
		t.Error("a DELETE with a WHERE asked")
	}
}

// A run of several asks once, naming the ones it is about by their place.
func TestRunAllAsksOnce(t *testing.T) {
	w := newTestWorkspace(t)
	a := askOf(t, w, "SELECT 1; UPDATE cats SET age = 1; SELECT 2; DELETE FROM cats", true, "")
	if a == nil || a.Title != "Run these 4 statements on demo-sqlite?" || a.Yes != "Run all 4" || len(a.Items) != 2 ||
		a.Items[0].Why != "2 of 4: UPDATE with no WHERE" || a.Items[1].Why != "4 of 4: DELETE with no WHERE" {
		t.Fatalf("the question is %+v", a)
	}
	var many []string
	for i := range 8 {
		many = append(many, fmt.Sprintf("DROP TABLE IF EXISTS none_%d", i))
	}
	if a = askOf(t, w, strings.Join(many, ";\n"), true, ""); a == nil || len(a.Items) != maxAskItems || a.More != 3 {
		t.Fatalf("eight drops: %+v", a)
	}
	if askOf(t, w, strings.Join(many, ";\n"), true, a.Key) != nil {
		t.Error("the yes did not run them")
	}
}

// confirm_writes and read_only decide what asks, the label is named, and a
// run that would be refused is refused, not asked about.
func TestAskFollowsTheConnection(t *testing.T) {
	w := newTestWorkspace(t)
	set := func(c config.Care) {
		for i := range w.cfg.Connections {
			w.cfg.Connections[i].Care = c
		}
	}
	const insert = "INSERT INTO cats SELECT id + 900, name, breed, age, adopted FROM cats"
	set(config.Care{Label: "prod", ConfirmWrites: config.ConfirmAll})
	if a := askOf(t, w, insert, false, ""); a == nil || a.Title != "Run this on demo-sqlite (prod)?" ||
		a.Items[0].Why != "may change the database" {
		t.Errorf("all: %+v", a)
	}
	if askOf(t, w, "SELECT 1", false, "") != nil {
		t.Error("all: a SELECT asked")
	}
	set(config.Care{})
	if askOf(t, w, insert, false, "") != nil {
		t.Error("risky: an INSERT asked")
	}
	set(config.Care{ConfirmWrites: config.ConfirmOff})
	if askOf(t, w, "DELETE FROM cats", false, "") != nil {
		t.Error("off: a DELETE asked")
	}
	set(config.Care{ReadOnly: true})
	st, err := w.RunAsked(Editor{Text: "DELETE FROM cats"}, false, Answers{})
	if err != nil {
		t.Fatalf("read-only: %v, want a run that says why it failed", err)
	}
	if ev := st.Job().(*RunDone); ev.Err == nil || !strings.Contains(ev.Err.Error(), "read-only") {
		t.Errorf("read-only: %v", ev.Err)
	}
}
