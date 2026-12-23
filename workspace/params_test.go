package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

// form is the question ed's run asks for its values.
func form(t *testing.T, w *Workspace, ed Editor, all bool) *ParamAsk {
	t.Helper()
	_, err := w.RunAsked(ed, all, Answers{})
	var r *Refusal
	if !errors.As(err, &r) || r.Reason != NeedsValues || r.Params == nil {
		t.Fatalf("%q was not asked about: %v", ed.Text, err)
	}
	return r.Params
}

// runWith runs sql with values, "name=value" each, and returns the event.
func runWith(t *testing.T, w *Workspace, sql string, vals ...string) *RunDone {
	t.Helper()
	ans := Answers{Values: map[string]string{}}
	for _, v := range vals {
		k, val, _ := strings.Cut(v, "=")
		ans.Values[k] = val
	}
	st, err := w.RunAsked(Editor{Text: sql}, false, ans)
	if err != nil {
		t.Fatalf("%q: %v", sql, err)
	}
	return st.Job().(*RunDone)
}

// rowsOf is a result's rows as text, a "|" between cells and a "/" between rows.
func rowsOf(ev *RunDone) string {
	if ev.Err != nil {
		return "error: " + ev.Err.Error()
	}
	var out []string
	for _, r := range ev.Result.Rows {
		out = append(out, strings.Join(r, "|"))
	}
	return strings.Join(out, "/")
}

// paramsOn looks at values of every kind on one engine.
func paramsOn(t *testing.T, driver, dsn string) {
	w := engineWorkspace(t, driver, dsn)
	create := "CREATE TABLE zz_p (id INT PRIMARY KEY, n NUMERIC(10,2), s VARCHAR(40), d DATE, b BOOLEAN)"
	if driver == "bytdb" { // whose numbers are floats, and which has no lengths
		create = "CREATE TABLE zz_p (id INT PRIMARY KEY, n FLOAT, s TEXT, d DATE, b BOOLEAN)"
	}
	each(t, w, "DROP TABLE IF EXISTS zz_p",
		create,
		"INSERT INTO zz_p VALUES (5, 1.5, '94107', '2026-01-02', true), (6, 2.25, 'O''Brien; DROP TABLE zz_p', '2026-03-04', false), (7, NULL, NULL, NULL, NULL)")
	t.Cleanup(func() { each(t, w, "DROP TABLE zz_p") })
	for _, c := range []struct {
		sql  string
		vals []string
		want string
	}{
		{"SELECT id FROM zz_p WHERE id = :id", []string{":id=5"}, "5"},
		{"SELECT id FROM zz_p WHERE id = $1 OR id = $2 ORDER BY id", []string{"$1=5", "$2= 7 "}, "5/7"},
		{"SELECT id FROM zz_p WHERE id > :a AND id < :b AND id <> :a", []string{":a=5", ":b=7"}, "6"},
		{"SELECT id FROM zz_p WHERE id IN (:a, :b) ORDER BY id", []string{":a=6", ":b=5"}, "5/6"},
		{"SELECT id FROM zz_p WHERE n = :n", []string{":n=2.25"}, "6"},
		{"SELECT id FROM zz_p WHERE s = :s", []string{":s=O'Brien; DROP TABLE zz_p"}, "6"},
		{"SELECT id FROM zz_p WHERE s = :s", []string{":s='O''Brien; DROP TABLE zz_p'"}, "6"},
		{"SELECT id FROM zz_p WHERE s = :s", []string{":s='94107'"}, "5"},
		{"SELECT id FROM zz_p WHERE d = :d", []string{":d=2026-03-04"}, "6"},
		{"SELECT id FROM zz_p WHERE b = :b", []string{":b=true"}, "5"},
		{"SELECT id FROM zz_p WHERE length(s) = :n", []string{":n=5"}, "5"},
		{"SELECT id FROM zz_p ORDER BY id LIMIT :n", []string{":n=2"}, "5/6"},
		{"SELECT id FROM zz_p WHERE s LIKE :s", []string{":s=%DROP%"}, "6"},
	} {
		if got := rowsOf(runWith(t, w, c.sql, c.vals...)); got != c.want {
			t.Errorf("%s: %s with %v: %s, want %s", driver, c.sql, c.vals, got, c.want)
		}
	}

	// a write, with a NULL and a decimal of more digits than a float has
	runWith(t, w, "INSERT INTO zz_p (id, n, s, d) VALUES (:id, :n, :s, :d)", ":id=8", ":n=12345678.91", ":s=NULL", ":d=2026-05-06")
	want := rowsOf(runWith(t, w, "SELECT * FROM zz_p WHERE id = 8"))
	if !strings.Contains(want, "12345678.91") || !strings.Contains(want, "2026-05-06") || !strings.Contains(want, "NULL") {
		t.Errorf("%s: written %q", driver, want)
	}
	// the cells are what they are without a parameter: MySQL answers a
	// prepared statement in another form
	const every = "SELECT id, n, s, d, b, n * 2, id / 4.0, 'x' FROM zz_p WHERE id <> %s ORDER BY id"
	if a, b := rowsOf(runWith(t, w, fmt.Sprintf(every, "99"))), rowsOf(runWith(t, w, fmt.Sprintf(every, ":no"), ":no=99")); a != b {
		t.Errorf("%s: with a parameter the rows are\n%s\nwithout\n%s", driver, b, a)
	}

	// a rerun, and every row to a file, are of the same values
	if got := rowsOf(runWith(t, w, "SELECT id FROM zz_p WHERE id >= :id ORDER BY id", ":id=6")); got != "6/7/8" {
		t.Errorf("%s: %s", driver, got)
	}
	tabs, cur := w.ResultTabs()
	if tabs[cur].Values != ":id = 6" || !strings.Contains(tabs[cur].Stmt, ":id") {
		t.Errorf("%s: the tab: %q of %q", driver, tabs[cur].Values, tabs[cur].Stmt)
	}
	st, err := w.RerunResultTab(tabs[cur].ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := rowsOf(st.Job().(*RunDone)); got != "6/7/8" {
		t.Errorf("%s: rerun: %s", driver, got)
	}

	// an error's place is in the statement as it was typed
	ev := runWith(t, w, "SELECT :a_long_name, nope FROM zz_p WHERE id = :id", ":a_long_name=1", ":id=5")
	if f := w.Failure(); ev.Err == nil || f == nil || !f.Spot.Exact || f.Spot.Stmt[f.Spot.From:f.Spot.To] != "nope" {
		t.Errorf("%s: the error's place: %+v", driver, f)
	}

	// explained with them, twice: again is with the same
	st, err = w.ExplainEditor(Editor{Text: "SELECT * FROM zz_p WHERE id = :id"}, true, Answers{Values: map[string]string{":id": "5"}})
	if err != nil {
		t.Fatal(err)
	}
	ex := st.Job().(*ExplainDone)
	if ex.Err != nil || !strings.Contains(ex.Plan.Statement, ":id") || !slices.Contains(ex.Plan.Notes, "planned for :id = 5") {
		t.Fatalf("%s: explain: %v %+v", driver, ex.Err, ex.Plan)
	}
	if st, err = w.Explain(ex.Plan.Statement, "", false); err != nil {
		t.Fatal(err)
	}
	if ex = st.Job().(*ExplainDone); ex.Err != nil || !slices.Contains(ex.Plan.Notes, "planned for :id = 5") {
		t.Errorf("%s: explained again: %v", driver, ex.Err)
	}
}

func TestParamsSQLite(t *testing.T) { paramsOn(t, "sqlite", t.TempDir()+"/a.db") }
func TestParamsBytdb(t *testing.T)  { paramsOn(t, "bytdb", t.TempDir()+"/a.bdb") }

func TestLiveParams(t *testing.T) {
	for _, e := range liveEngines {
		t.Run(e.driver, func(t *testing.T) {
			dsn := os.Getenv(e.env)
			if dsn == "" {
				t.Skip(e.env + " is not set")
			}
			paramsOn(t, e.driver, dsn)
		})
	}
}

// The question: its fields, what it starts with, and what it is not asked of.
func TestParamForm(t *testing.T) {
	w := engineWorkspace(t, "sqlite", t.TempDir()+"/a.db")
	console := filepath.Join(t.TempDir(), "reports.sql")
	ed := Editor{Text: "SELECT :a, :b, :a;\nSELECT :b, $1;\nSELECT $1", Console: console}
	names := func(f *ParamAsk) string {
		var out []string
		for _, f := range f.Fields {
			out = append(out, f.Key+"="+f.Value)
		}
		return strings.Join(out, " ")
	}
	if f := form(t, w, ed, false); names(f) != ":a= :b=" || f.Yes != "Run" {
		t.Errorf("one statement: %+v", f)
	}
	f := form(t, w, ed, true)
	if names(f) != ":a= :b= $1@2= $1@3=" || f.Fields[3].Label != "$1 of statement 3" {
		t.Errorf("all: %+v", f)
	}
	if !w.hist.Empty() {
		t.Error("a run that was only asked about is in the history")
	}
	// one left blank is asked for again, beside what was given
	_, err := w.RunAsked(ed, true, Answers{Values: map[string]string{":a": "1", ":b": "", "$1@2": "x"}})
	var r *Refusal
	if !errors.As(err, &r) || r.Params == nil || names(r.Params) != ":a=1 :b= $1@2=x $1@3=" {
		t.Errorf("with some of them: %+v", err)
	}
	st, err := w.RunAsked(ed, true, Answers{Values: map[string]string{":a": "1", ":b": "''", "$1@2": "x", "$1@3": "y"}})
	if err != nil {
		t.Fatal(err)
	}
	if s := st.Notes[len(st.Notes)-1].Text; !strings.Contains(s, "· $1 = y, :a = 1") {
		t.Errorf("the log says %q", s)
	}
	if got := rowsOf(st.Job().(*RunDone)); got != "y" {
		t.Errorf("the last statement's row: %s", got)
	}

	// remembered with the console, by another workspace too, and not for
	// another console
	w2 := engineWorkspace(t, "sqlite", t.TempDir()+"/b.db")
	if f := form(t, w2, ed, false); names(f) != ":a=1 :b=''" {
		t.Errorf("the next time: %s", names(f))
	}
	ed.Console = filepath.Join(filepath.Dir(console), "other.sql")
	if f := form(t, w2, ed, false); names(f) != ":a= :b=" {
		t.Errorf("another console: %s", names(f))
	}
	// without one, with the workspace
	ed.Console, ed.Text = "", "SELECT :a"
	st, err = w2.RunAsked(ed, false, Answers{Values: map[string]string{":a": "7"}})
	if err != nil {
		t.Fatal(err)
	}
	st.Job()
	if f := form(t, w2, ed, false); names(f) != ":a=7" {
		t.Errorf("no console: %s", names(f))
	}

	// values first, then the yes, and the yes is to those values
	del := Editor{Text: "DELETE FROM x"}
	run(t, w, "CREATE TABLE x (id int)")
	del.Text = "DELETE FROM x; SELECT :a"
	form(t, w, del, true)
	vals := map[string]string{":a": "1"}
	_, err = w.RunAsked(del, true, Answers{Values: vals})
	if !errors.As(err, &r) || r.Ask == nil {
		t.Fatalf("with the values the write is not asked about: %v", err)
	}
	ok := r.Ask.Key
	if _, err = w.RunAsked(del, true, Answers{OK: ok, Values: map[string]string{":a": "2"}}); err == nil {
		t.Error("the yes was taken for other values")
	}
	if st, err = w.RunAsked(del, true, Answers{OK: ok, Values: vals}); err != nil {
		t.Fatal(err)
	}
	st.Job()
}

func TestBindValue(t *testing.T) {
	for _, c := range []struct {
		in   string
		d    sqlsplit.Dialect
		want any
	}{
		{"5", sqlsplit.SQLite, int64(5)}, {"-5", sqlsplit.MySQL, int64(-5)}, {"5", sqlsplit.Postgres, "5"},
		{"007", sqlsplit.SQLite, "007"}, {"'5'", sqlsplit.SQLite, "5"}, {"'5'", sqlsplit.Postgres, "5"},
		{"99999999999999999999", sqlsplit.SQLite, "99999999999999999999"},
		{"1.5", sqlsplit.SQLite, 1.5}, {"1e3", sqlsplit.Bytdb, 1000.0}, {"1.5", sqlsplit.MySQL, "1.5"}, {"1.2.3", sqlsplit.SQLite, "1.2.3"},
		{"null", sqlsplit.Postgres, nil}, {" NULL ", sqlsplit.SQLite, nil}, {"'NULL'", sqlsplit.SQLite, "NULL"},
		{"True", sqlsplit.SQLite, true}, {"", sqlsplit.SQLite, ""}, {" a b ", sqlsplit.SQLite, " a b "}, {"'it''s'", sqlsplit.MySQL, "it's"}, {"'", sqlsplit.MySQL, "'"}, {"''", sqlsplit.SQLite, ""},
	} {
		if got := bindValue(c.in, c.d); got != c.want {
			t.Errorf("%q on %v: %#v, want %#v", c.in, c.d, got, c.want)
		}
	}
}

// Every row of a cut result, to a file, is of the values it was run with.
func TestExportRestWithValues(t *testing.T) {
	w := newTestWorkspace(t)
	runWith(t, w, "SELECT id FROM cats WHERE id > :id ORDER BY id", ":id=2")
	tabs, cur := w.ResultTabs()
	to := filepath.Join(t.TempDir(), "out.csv")
	st, err := w.ExportRest(tabs[cur].ID, RestFile{Format: export.CSV, Path: to})
	if err != nil {
		t.Skipf("not cut: %v", err)
	}
	st.Job()
	bs, _ := os.ReadFile(to)
	if s := string(bs); strings.Contains(s, "\n2\n") || !strings.Contains(s, "\n3\n") {
		t.Errorf("the file:\n%s", s)
	}
}
