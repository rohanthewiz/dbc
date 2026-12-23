package workspace

import (
	"errors"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/userdata"
)

// histOf is the history as "state rows error-or-not sql", newest first.
func histOf(w *Workspace) string {
	var out []string
	for _, e := range w.History().Recent() {
		s := "-"
		if r := e.Result; r != nil {
			s = strings.ReplaceAll(r.State, " ", "")
			if r.Err != "" {
				s += "!"
			}
			if r.Exec {
				s += "x"
			}
			if r.Rows > 0 {
				s += "123456789"[r.Rows-1 : r.Rows]
			}
			if r.Cut {
				s += "+"
			}
		}
		out = append(out, s+" "+e.SQL)
	}
	return strings.Join(out, "\n")
}

// Every statement of a run gets its own end, and those after a failure "not
// run"; a refused run's too, unless it repeats one that did.
func TestHistoryOutcomes(t *testing.T) {
	w := engineWorkspace(t, "sqlite", t.TempDir()+"/a.db")
	st, err := w.RunEditor(Editor{Text: "CREATE TABLE a (x int); INSERT INTO a VALUES (1), (2); SELECT * FROM a; SELECT nope; SELECT 5"}, true)
	if err != nil {
		t.Fatal(err)
	}
	st.Job()
	const want = "notrun SELECT 5\nfailed! SELECT nope\nok2 SELECT * FROM a\nokx2 INSERT INTO a VALUES (1), (2)\nokx CREATE TABLE a (x int)"
	if got := histOf(w); got != want {
		t.Errorf("the history:\n%s\nwant\n%s", got, want)
	}
	if e := w.History().Recent()[1]; !strings.Contains(e.Result.Err, "nope") {
		t.Errorf("the error: %q", e.Result.Err)
	}

	// busy: a repeat of what ran keeps its end, a new one did not run
	run(t, w, "SELECT 7")
	st, err = w.RunEditor(Editor{Text: "SELECT 8"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = w.RunEditor(Editor{Text: "SELECT 9"}, false); err == nil {
		t.Fatal("two runs at once")
	}
	if got := histOf(w); !strings.HasPrefix(got, "notrun SELECT 9\n- SELECT 8\nok1 SELECT 7") {
		t.Errorf("while busy:\n%s", got)
	}
	st.Job()
	if got := histOf(w); !strings.HasPrefix(got, "notrun SELECT 9\nok1 SELECT 8") {
		t.Errorf("after it:\n%s", got)
	}
	// stopped before it was sent
	st, err = w.RunEditor(Editor{Text: "SELECT 10"}, false)
	if err != nil {
		t.Fatal(err)
	}
	w.Stop()
	st.Job()
	if got := histOf(w); !strings.HasPrefix(got, "stopped SELECT 10") {
		t.Errorf("stopped:\n%s", got)
	}
}

// Again, with the values it had, beside what is on screen, asking what the
// editor's run would; and never on another database.
func TestRunAgain(t *testing.T) {
	w := engineWorkspace(t, "sqlite", t.TempDir()+"/shop.db")
	if got := w.HistoryDB(); got != "shop.db" {
		t.Errorf("the database is called %q", got)
	}
	runWith(t, w, "SELECT :n + 1 AS n", ":n=41")
	id := w.History().Recent()[0].ID()
	st, err := w.RunAgain(id, Answers{})
	if err != nil {
		t.Fatal(err)
	}
	if got := rowsOf(st.Job().(*RunDone)); got != "42" {
		t.Errorf("again: %s", got)
	}
	if tabs, cur := w.ResultTabs(); len(tabs) != 2 || cur != 1 {
		t.Errorf("%d tabs, on %d", len(tabs), cur)
	}
	if n := len(w.History().Recent()); n != 1 {
		t.Errorf("running it again made %d entries", n)
	}

	refused := func(id userdata.EntryID, want string) {
		t.Helper()
		_, err := w.RunAgain(id, Answers{})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want %q", err, want)
		}
	}
	add := func(e userdata.Entry) userdata.EntryID {
		t.Helper()
		id, err := w.History().Record(e)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	refused(userdata.EntryID{Conn: "nobody"}, "no longer in the history")
	refused(add(userdata.Entry{Conn: "prod", DB: "h_1/prod", SQL: "SELECT 1"}), "it ran on prod and this is")
	refused(add(userdata.Entry{Conn: "prod", SQL: "SELECT 2"}), "it ran on prod and this is") // from before databases were kept
	refused(add(userdata.Entry{Conn: w.Active(), DB: w.HistoryKey(), SQL: "UPDATE a SET s = '" + strings.Repeat("x", 300<<10) + "' WHERE id = 1"}), "only the start")
	if st, err := w.RunAgain(add(userdata.Entry{Conn: w.Active(), SQL: "SELECT 3"}), Answers{}); err != nil {
		t.Errorf("an old one on its own connection: %v", err)
	} else {
		st.Job()
	}
	// one that asks
	run(t, w, "CREATE TABLE a (x int)")
	del := add(userdata.Entry{Conn: w.Active(), DB: w.HistoryKey(), SQL: "DELETE FROM a"})
	_, err = w.RunAgain(del, Answers{})
	var r *Refusal
	if !errors.As(err, &r) || r.Ask == nil {
		t.Fatalf("a delete of every row: %v", err)
	}
	if st, err = w.RunAgain(del, Answers{OK: r.Ask.Key}); err != nil {
		t.Fatal(err)
	}
	if ev := st.Job().(*RunDone); ev.Err != nil {
		t.Error(ev.Err)
	}
	// one whose values were not kept
	_, err = w.RunAgain(add(userdata.Entry{Conn: w.Active(), DB: w.HistoryKey(), SQL: "SELECT :zz"}), Answers{})
	if !errors.As(err, &r) || r.Params == nil {
		t.Errorf("without its values: %v", err)
	}
}
