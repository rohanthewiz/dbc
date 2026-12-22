package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/model"
)

// numbers is a plain read of n rows: a number and a word, one of them NULL.
func numbers(n string) string {
	return "WITH RECURSIVE n(v) AS (SELECT 1 UNION ALL SELECT v + 1 FROM n WHERE v < " + n +
		") SELECT v, CASE WHEN v = 2 THEN NULL ELSE 'r' || v END AS word FROM n"
}

func startRest(t *testing.T, st Start, err error) *RunDone {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	return st.Job().(*RunDone)
}

// A tab as full as it gets is offered the export alone.
func TestRestRowsOfAFullTab(t *testing.T) {
	rows := Rest{}.Rows()
	if len(rows) != 3 || rows[0].Why == "" || rows[1].Why == "" || rows[2].Why != "" {
		t.Errorf("rows: %+v", rows)
	}
	// and at 100,000 rows the only step left is all of them
	if rows = (Rest{All: MaxFetch}).Rows(); len(rows) != 2 || rows[0].ID != FetchAll {
		t.Errorf("rows: %+v", rows)
	}
}

func TestNextFetch(t *testing.T) {
	for n, want := range map[int]int{1: 10_000, 1000: 10_000, 9_999: 10_000, 10_000: 100_000, 50_000: 100_000, 100_000: 0, 400_000: 0} {
		if got := nextFetch(n); got != want {
			t.Errorf("after %d rows: %d, want %d", n, got, want)
		}
	}
}

// A cut result's tab is filled again under a bigger cap: in place, pinned or
// not, keeping what a rerun keeps. The cap stays for a rerun of that tab and
// for nothing else.
func TestFetchRest(t *testing.T) {
	w := newTestWorkspace(t)
	w.cfg.MaxRows = 100
	run(t, w, numbers("12000"))
	id := got(w)
	r, cut := w.ResultRest()
	if !cut || r.Why != "" || r.Next != 10_000 || r.All != MaxFetch {
		t.Fatalf("the rest of a cut result = %+v, cut %v", r, cut)
	}
	if rows := r.Rows(); len(rows) != 3 || rows[0].Label != "Fetch 10,000 rows" || rows[1].Label != "Fetch all rows, up to 500,000" || rows[2].Why != "" {
		t.Errorf("the menu's rows: %+v", rows)
	}
	if err := w.PinResultTab(id, true); err != nil {
		t.Fatal(err)
	}

	st, err := w.FetchRest(id, false)
	ev := startRest(t, st, err)
	if ev.Err != nil || len(ev.Result.Rows) != 10_000 || !ev.Result.Truncated || !ev.Result.Asked || got(w) != id {
		t.Fatalf("fetch 10,000: err %v, %d rows, tab %d", ev.Err, len(ev.Result.Rows), got(w))
	}
	if last := ev.Notes[len(ev.Notes)-1].Text; !strings.HasPrefix(last, "fetch of 10,000 rows completed on ") ||
		!strings.HasSuffix(last, "10000 rows (and more on the server)") {
		t.Errorf("its note: %q", last)
	}
	// the status names the cap that cut it, not max_rows
	if s := ResultStatus(ev.Result, w.cfg.MaxRows, 10_000); !strings.HasSuffix(s, "(truncated at 10000)") {
		t.Errorf("its status: %q", s)
	}
	if r, _ := w.ResultRest(); r.Next != 100_000 {
		t.Errorf("the next step after 10,000 = %d", r.Next)
	}
	if ev = rerun(t, w, id); len(ev.Result.Rows) != 10_000 {
		t.Errorf("a rerun took the rows back: %d", len(ev.Result.Rows))
	}

	st, err = w.FetchRest(id, true)
	if ev = startRest(t, st, err); len(ev.Result.Rows) != 12_000 || ev.Result.Truncated {
		t.Errorf("fetch all: %d rows, truncated %v", len(ev.Result.Rows), ev.Result.Truncated)
	}
	if r, cut := w.ResultRest(); cut || r.Why != Whole {
		t.Errorf("the rest of a whole result = %+v, cut %v", r, cut)
	}
	if _, err = w.FetchRest(id, true); err == nil || !strings.Contains(err.Error(), Whole) {
		t.Errorf("more of a whole result: %v", err)
	}

	// another statement, in a tab of its own and then in this one
	run(t, w, numbers("500"))
	if n := len(w.LastResult().Rows); n != 100 {
		t.Errorf("another statement read %d rows, not max_rows", n)
	}
	if err = w.PinResultTab(id, false); err != nil {
		t.Fatal(err)
	}
	if err = w.ShowResultTab(id); err != nil {
		t.Fatal(err)
	}
	run(t, w, numbers("600"))
	if got(w) != id || len(w.LastResult().Rows) != 100 || w.LastResult().Asked {
		t.Errorf("a new statement in the fetched tab: tab %d, %d rows", got(w), len(w.LastResult().Rows))
	}
	if ev = rerun(t, w, id); len(ev.Result.Rows) != 100 {
		t.Errorf("its rerun kept the last statement's cap: %d rows", len(ev.Result.Rows))
	}
}

// A statement that may write is never run again for its rows, and a script's
// result has no statement to run.
func TestRestNeedsAPlainRead(t *testing.T) {
	w := newTestWorkspace(t)
	w.cfg.MaxRows = 2
	run(t, w, "CREATE TABLE many (x INTEGER)")
	run(t, w, "INSERT INTO many "+strings.Replace(numbers("9"), "SELECT v, CASE WHEN v = 2 THEN NULL ELSE 'r' || v END AS word", "SELECT v", 1)+" RETURNING x")
	id := got(w)
	r, cut := w.ResultRest()
	if !cut || !strings.Contains(r.Why, "may change data") {
		t.Fatalf("the rest of an INSERT … RETURNING = %+v, cut %v", r, cut)
	}
	path := filepath.Join(t.TempDir(), "x.csv")
	if _, err := w.FetchRest(id, true); err == nil || !strings.Contains(err.Error(), "may change data") {
		t.Errorf("fetch: %v", err)
	}
	if _, err := w.ExportRest(id, RestFile{Format: export.CSV, Path: path}); err == nil {
		t.Error("an INSERT was run again for an export")
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("a refused export left a file")
	}
	for _, row := range r.Rows() {
		if row.Why == "" {
			t.Errorf("%q is offered for a write", row.Label)
		}
	}
	run(t, w, "SELECT count(*) FROM many")
	if n := w.LastResult().Rows[0][0]; n != "9" {
		t.Errorf("the table has %s rows, want the 9 inserted once", n)
	}

	if err := w.ShowResult("k", "preview x", &model.Result{Query: "preview x", Columns: []string{"a"}, Rows: [][]string{{"1"}}, Truncated: true}); err != nil {
		t.Fatal(err)
	}
	if r, cut = w.ResultRest(); !cut || !strings.Contains(r.Why, "no statement") {
		t.Errorf("the rest of a preview = %+v, cut %v", r, cut)
	}
}

// ExportRest writes every row past max_rows, the view's columns only, and lands
// nothing: the grid's rows and tab stay.
func TestExportRest(t *testing.T) {
	w := newTestWorkspace(t)
	w.cfg.MaxRows = 3
	run(t, w, numbers("2500"))
	id, before := got(w), w.LastResult()
	path := filepath.Join(t.TempDir(), "all.csv")

	st, err := w.ExportRest(id, RestFile{Format: export.CSV, Path: path})
	ev := startRest(t, st, err)
	if ev.Err != nil || ev.Saved == nil || ev.Saved.Rows != 2500 || w.LastResult() != before {
		t.Fatalf("export: %+v", ev)
	}
	b, _ := os.ReadFile(path)
	lines := strings.Split(string(b), "\n")
	if len(lines) != 2502 || lines[0] != "v,word" || lines[1] != "1,r1" || lines[2] != "2," || lines[2500] != "2500,r2500" {
		t.Errorf("%d lines: %.60q", len(lines), b)
	}
	if want := "exported 2500 rows as csv to " + path; !strings.HasPrefix(ev.Status, want) {
		t.Errorf("status %q, want %q …", ev.Status, want)
	}

	// a view: word alone, as JSON
	st, err = w.ExportRest(id, RestFile{Format: export.JSON, Path: path, View: []int{1}})
	if ev = startRest(t, st, err); ev.Err != nil {
		t.Fatal(ev.Err)
	}
	if b, _ = os.ReadFile(path); !strings.HasPrefix(string(b), "[\n  {\n    \"word\": \"r1\"\n  },\n  {\n    \"word\": null\n  }") {
		t.Errorf("a view as JSON: %.80q", b)
	}

	// refusals leave the file and the run slot alone
	if _, err = w.ExportRest(id, RestFile{Format: export.HTML, Path: path}); err == nil || !strings.Contains(err.Error(), "csv, tsv or json") {
		t.Errorf("html: %v", err)
	}
	if _, err = w.ExportRest(id, RestFile{Format: export.CSV, Path: filepath.Join(t.TempDir(), "none", "x.csv")}); err == nil {
		t.Error("a path in no directory was taken")
	}
	if w.Busy() {
		t.Error("a refused export holds the run slot")
	}
}

// A stopped export leaves the file that was there.
func TestExportRestStopped(t *testing.T) {
	w := newTestWorkspace(t)
	w.cfg.MaxRows = 3
	run(t, w, numbers("2000000000")) // cut at 3: the rest would take minutes
	path := filepath.Join(t.TempDir(), "keep.csv")
	if err := os.WriteFile(path, []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := w.ExportRest(got(w), RestFile{Format: export.CSV, Path: path})
	if err != nil {
		t.Fatal(err)
	}
	w.Cancel()
	ev := st.Job().(*RunDone)
	if ev.Err == nil || ev.Saved != nil || !strings.HasPrefix(ev.Status, "stopped after ") {
		t.Fatalf("a stopped export: %+v", ev)
	}
	if b, _ := os.ReadFile(path); string(b) != "kept" {
		t.Errorf("the file holds %.40q", b)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*")); len(left) != 1 {
		t.Errorf("left behind: %v", left)
	}
}

// The columns of the grid say nothing about a statement that comes back with
// others: every column is written, and it is said.
func TestExportRestAfterAnAlter(t *testing.T) {
	w := newTestWorkspace(t)
	w.cfg.MaxRows = 1
	run(t, w, "CREATE TABLE grows (a INTEGER, b INTEGER)")
	run(t, w, "INSERT INTO grows VALUES (1, 2), (3, 4)")
	run(t, w, "SELECT * FROM grows")
	id := got(w)
	if err := w.PinResultTab(id, true); err != nil {
		t.Fatal(err)
	}
	run(t, w, "ALTER TABLE grows ADD COLUMN c INTEGER")
	path := filepath.Join(t.TempDir(), "x.tsv")
	st, err := w.ExportRest(id, RestFile{Format: export.TSV, Path: path, View: []int{1}})
	ev := startRest(t, st, err)
	b, _ := os.ReadFile(path)
	if ev.Err != nil || string(b) != "a\tb\tc\n1\t2\t\n3\t4\t\n" {
		t.Errorf("err %v, file %q", ev.Err, b)
	}
	if !strings.Contains(ev.Notes[0].Text, "columns have changed") {
		t.Errorf("notes: %+v", ev.Notes)
	}
}
