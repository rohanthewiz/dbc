package workspace

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/sqlsplit"
	"github.com/rohanthewiz/serr"
)

// These tests exercise the workspace's rules directly, with no UI: start a
// request, run its Job as a UI would, and assert on the event and the state
// it landed. The database is a fresh, seeded in-memory SQLite per test.

var dbSeq atomic.Int64

const demo = "demo-sqlite"

func memDSN() string {
	return fmt.Sprintf("file:wstest%d?mode=memory&cache=shared", dbSeq.Add(1))
}

// newTestWorkspace builds a workspace over a seeded demo database and
// connects to it, as a UI's startup would.
func newTestWorkspace(t *testing.T) *Workspace {
	t.Helper()
	cfg := &config.Config{
		MaxRows: 1000, MaxDisplayRows: 2000, AIContextRows: config.DefaultAIContextRows,
		DefaultConnection: demo,
		Connections:       []config.Connection{{Name: demo, Driver: "sqlite", DSN: memDSN()}},
	}
	mgr := db.NewManager(cfg)
	t.Cleanup(mgr.Close)
	if err := db.SeedDemo(mgr, demo); err != nil {
		t.Fatalf("seed: %v", err)
	}
	w := New(cfg, mgr, nil, Options{})
	t.Cleanup(w.Close)
	ev := landed(w.Connect(w.Active()))
	if ev.Err != nil || w.Catalog() == nil {
		t.Fatalf("connect: %v", ev.Err)
	}
	return w
}

// landed runs a connect's Job and then the catalog read it leaves behind
// (Connected.Load), as a UI does, and folds what that read landed into the
// *Connected — its lists, its notes, its Counts and Routines jobs — so a
// test that is about what a connect ends up listing can ask one event.
// A test about the gap between the two landings runs the Jobs itself.
func landed(st Start) *Connected {
	ev := st.Job().(*Connected)
	if ev.Load == nil {
		return ev // failed, superseded, or a driver with no catalog
	}
	ld := ev.Load().(*CatalogLoaded)
	ev.Load = nil
	if ld.Stale {
		return ev
	}
	ev.Catalog, ev.Databases, ev.Schemas, ev.Schema = ld.Catalog, ld.Databases, ld.Schemas, ld.Schema
	ev.Notes = append(ev.Notes, ld.Notes...)
	ev.Counts, ev.Routines = ld.Counts, ld.Routines
	return ev
}

// run starts stmts and runs the Job to completion.
func run(t *testing.T, w *Workspace, stmts ...string) *RunDone {
	t.Helper()
	st, err := w.RunStmts(stmts, "query")
	if err != nil {
		t.Fatalf("run %v: %v", stmts, err)
	}
	return st.Job().(*RunDone)
}

func refusal(t *testing.T, err error, want Reason) {
	t.Helper()
	var r *Refusal
	if !errors.As(err, &r) || r.Reason != want {
		t.Fatalf("err = %v, want a refusal with reason %d", err, want)
	}
}

// ---------------------------------------------------------------------------
// Picking statements
// ---------------------------------------------------------------------------

func TestPick(t *testing.T) {
	text := "SELECT 1 AS a;\nSELECT 2 AS b;\nSELECT 3 AS c;"
	for _, tc := range []struct {
		name string
		ed   Editor
		want []string
		tag  string
	}{
		{"caret in the second", Editor{Text: text, Caret: 17}, []string{"SELECT 2 AS b"}, "statement 2/3"},
		{"one statement", Editor{Text: "SELECT 1"}, []string{"SELECT 1"}, "query"},
		{"selection of two", Editor{Text: text, Selection: "SELECT 1 AS a;\nSELECT 2 AS b;"},
			[]string{"SELECT 1 AS a", "SELECT 2 AS b"}, "selection (2 statements)"},
		{"blank selection falls back to the caret", Editor{Text: text, Caret: 0, Selection: "  "},
			[]string{"SELECT 1 AS a"}, "statement 1/3"},
		{"empty", Editor{Text: "  \n"}, nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, tag := Pick(tc.ed, sqlsplit.Generic)
			if strings.Join(got, "|") != strings.Join(tc.want, "|") || tag != tc.tag {
				t.Errorf("Pick = %q, %q; want %q, %q", got, tag, tc.want, tc.tag)
			}
		})
	}
	if all, tag := PickAll(text, sqlsplit.Generic); len(all) != 3 || tag != "all 3 statements" {
		t.Errorf("PickAll = %q, %q", all, tag)
	}
	if r := StmtRange(text, 17, sqlsplit.Generic); r[0] != 15 || r[1] <= r[0] {
		t.Errorf("StmtRange = %v, want the second statement's range", r)
	}
	if r := StmtRange("SELECT 1", 3, sqlsplit.Generic); r != [2]int{} {
		t.Errorf("StmtRange of one statement = %v, want none", r)
	}
}

// A comment after a statement's semicolon, on its line, is that statement's:
// Ctrl+R with the caret in it runs that statement, and the next statement's
// gutter marker starts below it rather than taking in the line above — at
// the next statement's code, past a comment line heading it.
func TestPickTrailingComment(t *testing.T) {
	text := "select max(ts) from t; -- 2026-10-05T15:29:34-05:00\n" +
		"---\n" +
		"DO $$\nBEGIN\n  RAISE NOTICE 'hi';\nEND $$;"
	eol := strings.IndexByte(text, '\n')
	got, tag := Pick(Editor{Text: text, Caret: eol}, sqlsplit.Generic)
	if strings.Join(got, "|") != "select max(ts) from t" || tag != "statement 1/2" {
		t.Errorf("caret at the end of the commented line: Pick = %q, %q; want the select", got, tag)
	}
	// the marker starts at the DO, below the "---" that heads it (N-140) —
	// with the caret in the body, and with it on the "---" line itself,
	// which still picks the DO block
	do := strings.Index(text, "DO $$")
	for _, caret := range []int{strings.Index(text, "RAISE"), eol + 2} {
		r := StmtRange(text, caret, sqlsplit.Generic)
		if r[0] != do || text[r[1]-len("END $$"):r[1]] != "END $$" {
			t.Errorf("caret %d: StmtRange of the DO block = %v (%q), want it to start at the DO, past the --- header", caret, r, text[r[0]:r[1]])
		}
	}
	if r := StmtRange(text, eol, sqlsplit.Generic); r[1] > eol || r[0] != 0 {
		t.Errorf("StmtRange at the trailing comment = %v, want the select's line only", r)
	}
}

// Comments a blank line cuts off from the query do not run with it — a
// commented-out statement above a query is not the query's header — while a
// caret in them still picks the query below.
func TestPickDetachedComments(t *testing.T) {
	text := "-- CREATE SCHEMA IF NOT EXISTS lymbic_stg;\n---\n\n\nselect * from lymbic_stg.jobs;"
	for _, caret := range []int{0, strings.Index(text, "---"), strings.Index(text, "from")} {
		got, tag := Pick(Editor{Text: text, Caret: caret}, sqlsplit.Generic)
		if strings.Join(got, "|") != "select * from lymbic_stg.jobs" || tag != "query" {
			t.Errorf("caret %d: Pick = %q, %q; want the select alone", caret, got, tag)
		}
	}
	// without the blank line the comments head the query and run with it
	text = "-- all jobs\nselect * from jobs;"
	if got, _ := Pick(Editor{Text: text, Caret: len(text)}, sqlsplit.Generic); strings.Join(got, "|") != "-- all jobs\nselect * from jobs" {
		t.Errorf("Pick with a touching comment = %q, want the comment kept", got)
	}
}

// TestPickDialect is N-238: where a string ends is the engine's rule, so
// the caret picks per dialect. 'a\' is a whole string on Postgres (a
// backslash is plain text there), so the statement after it is one of its
// own; on MySQL the \' is an escaped quote and the two are one run-on
// statement, as MySQL itself would read them.
func TestPickDialect(t *testing.T) {
	text := "SELECT 'a\\';\nSELECT 2;"
	caret := len(text)
	got, tag := Pick(Editor{Text: text, Caret: caret}, sqlsplit.Postgres)
	if strings.Join(got, "|") != "SELECT 2" || tag != "statement 2/2" {
		t.Errorf("postgres: Pick = %q, %q; want the second statement", got, tag)
	}
	if all, _ := PickAll(text, sqlsplit.Postgres); len(all) != 2 {
		t.Errorf("postgres: PickAll = %q, want 2 statements", all)
	}
	if r := StmtRange(text, caret, sqlsplit.Postgres); text[r[0]:r[1]] != "SELECT 2" {
		t.Errorf("postgres: StmtRange = %q, want the second statement", text[r[0]:r[1]])
	}
	if got, tag := Pick(Editor{Text: text, Caret: caret}, sqlsplit.MySQL); len(got) != 1 || tag != "query" {
		t.Errorf("mysql: Pick = %q, %q; want the one run-on statement", got, tag)
	}
}

// TestRunEditorDialect runs N-238's case on a real engine: the workspace
// reads the buffer as its active connection's dialect (SQLite here, where a
// backslash is plain text), so the caret after 'a\' picks the statement
// SQLite would run, and Run all runs both — read by MySQL's rule they
// merged into one statement SQLite refused.
func TestRunEditorDialect(t *testing.T) {
	w := newTestWorkspace(t)
	if d := w.Dialect(); d != sqlsplit.SQLite {
		t.Fatalf("Dialect of a sqlite connection = %v", d)
	}
	text := "SELECT 'a\\' AS v;\nSELECT 2 AS n;"
	st, err := w.RunEditor(Editor{Text: text, Caret: len(text)}, false)
	if err != nil {
		t.Fatalf("RunEditor: %v", err)
	}
	ev := st.Job().(*RunDone)
	if ev.Err != nil || strings.Join(ev.Stmts, "|") != "SELECT 2 AS n" ||
		ev.Result == nil || ev.Result.Rows[0][0] != "2" {
		t.Fatalf("caret on the second: ran %q, err %v, result %+v; want SELECT 2 alone", ev.Stmts, ev.Err, ev.Result)
	}
	st, err = w.RunEditor(Editor{Text: text}, true)
	if err != nil {
		t.Fatalf("RunEditor all: %v", err)
	}
	if ev = st.Job().(*RunDone); ev.Err != nil || len(ev.Stmts) != 2 || ev.Tabs != 2 {
		t.Fatalf("run all: ran %q in %d tabs, err %v; want both statements", ev.Stmts, ev.Tabs, ev.Err)
	}
}

// ---------------------------------------------------------------------------
// The run slot
// ---------------------------------------------------------------------------

// A run lands its outcome before its Job returns: the slot is free and the
// last statement and result are set, whether or not a UI draws the event.
func TestRunLandsItsOutcome(t *testing.T) {
	w := newTestWorkspace(t)
	st, err := w.RunEditor(Editor{Text: "SELECT id, name FROM cats ORDER BY id"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !w.Busy() || w.RunTag() != "query" {
		t.Fatalf("busy = %v, tag = %q while the job is pending", w.Busy(), w.RunTag())
	}
	if len(st.Notes) != 1 || !strings.Contains(st.Notes[0].Text, "running query on demo-sqlite") {
		t.Errorf("notes = %+v", st.Notes)
	}
	ev := st.Job().(*RunDone)
	if ev.Err != nil || ev.Stale || ev.Result == nil || len(ev.Result.Rows) != 8 {
		t.Fatalf("event = %+v", ev)
	}
	if w.Busy() {
		t.Error("the slot is still held after the job returned")
	}
	if w.LastResult() != ev.Result || w.LastStmt() != "SELECT id, name FROM cats ORDER BY id" || w.LastErr() != "" {
		t.Errorf("last* = %q / %q / %p", w.LastStmt(), w.LastErr(), w.LastResult())
	}
	if _, ok := w.Ticking(st.Gen); ok {
		t.Error("Ticking should report the run over")
	}
}

// A successful run ends with an Ok note in the log, the pair of its
// "running …" note — without it the log's last line said a finished run was
// still going. It names the run, the connection and what came back.
func TestRunLogsCompletion(t *testing.T) {
	w := newTestWorkspace(t)
	last := func(ev *RunDone) Note {
		t.Helper()
		if ev.Err != nil || len(ev.Notes) == 0 {
			t.Fatalf("event = %+v", ev)
		}
		return ev.Notes[len(ev.Notes)-1]
	}

	n := last(run(t, w, "SELECT id FROM cats"))
	if n.Level != Ok || !strings.HasPrefix(n.Text, "query completed on demo-sqlite in ") || !strings.HasSuffix(n.Text, " — 8 rows") {
		t.Errorf("single statement: %+v", n)
	}

	n = last(run(t, w, "CREATE TEMP TABLE done_t (x INT)", "INSERT INTO done_t VALUES (1), (2)"))
	if n.Level != Ok || !strings.HasPrefix(n.Text, "2 statements completed on demo-sqlite in ") ||
		!strings.HasSuffix(n.Text, " — showing the last result: 2 affected") {
		t.Errorf("several statements: %+v", n)
	}
}

// A result cut at max_rows says so in the run's done note, as the status
// bar does: "1000 rows" alone reads as the whole result (N-276).
func TestDoneNoteSaysTruncated(t *testing.T) {
	ev := &RunDone{Tag: "query", Conn: "Pilot", Stmts: []string{"SELECT * FROM events"},
		Elapsed: 120 * time.Millisecond, Result: &model.Result{Rows: make([][]string, 1000), Truncated: true}}
	if got, want := doneNote(ev, 1).Text, "query completed on Pilot in 120ms — 1000 rows (truncated at max_rows)"; got != want {
		t.Errorf("cut:\n got %q\nwant %q", got, want)
	}
	ev.Result.Truncated = false
	if got, want := doneNote(ev, 1).Text, "query completed on Pilot in 120ms — 1000 rows"; got != want {
		t.Errorf("whole:\n got %q\nwant %q", got, want)
	}
}

// ONE RUN AT A TIME: a second request is refused in words while the first
// is in flight — but still recorded in the history.
func TestBusyRefusal(t *testing.T) {
	w := newTestWorkspace(t)
	first, err := w.RunStmts([]string{"SELECT 1"}, "query")
	if err != nil {
		t.Fatal(err)
	}
	for name, try := range map[string]func() (Start, error){
		"run":     func() (Start, error) { return w.RunStmts([]string{"SELECT 2"}, "query") },
		"explain": func() (Start, error) { return w.Explain("SELECT 3", "", false) },
		"tables":  w.ListTables,
	} {
		st, err := try()
		refusal(t, err, Busy)
		if st.Job != nil || !strings.Contains(err.Error(), "busy — query is still running (Ctrl+K stops it)") {
			t.Errorf("%s: job = %v, err = %v", name, st.Job != nil, err)
		}
	}
	if got := w.History().Recent(); len(got) == 0 || got[0].SQL != "SELECT 2" {
		t.Errorf("a refused run should still be recorded; history = %+v", got)
	}
	first.Job()
	if _, err := w.RunStmts([]string{"SELECT 4"}, "query"); err != nil {
		t.Errorf("after the first run landed: %v", err)
	}
}

func TestRefusals(t *testing.T) {
	w := newTestWorkspace(t)
	_, err := w.RunEditor(Editor{Text: "  "}, false)
	refusal(t, err, Nothing)
	_, err = w.ExplainEditor(Editor{Text: "SELECT 1; SELECT 2", Selection: "SELECT 1; SELECT 2"}, false, Answers{})
	refusal(t, err, Invalid)

	w.mu.Lock()
	w.active = ""
	w.mu.Unlock()
	_, err = w.Run([]string{"SELECT 1"}, "query")
	refusal(t, err, NoConnection)
	_, err = w.ListTables()
	refusal(t, err, NoConnection)
}

// An outcome from a run already written off lands nothing.
func TestStragglerIsDropped(t *testing.T) {
	w := newTestWorkspace(t)
	run(t, w, "SELECT 1 AS kept")
	kept := w.LastResult()

	// a run whose generation is no longer current — the state a
	// written-off run's late outcome finds
	w.mu.Lock()
	w.busy, w.runGen = true, 7
	w.mu.Unlock()
	ev := &RunDone{Tag: "old", Stmts: []string{"SELECT 2"}, Result: &model.Result{Columns: []string{"late"}}}
	w.landRun(ev, 6, runEffects{wrote: true}, []landing{{title: "SELECT 2", stmt: "SELECT 2", res: ev.Result, n: 1}}, 0)
	if !ev.Stale {
		t.Error("the straggler was not marked stale")
	}
	if w.LastResult() != kept || w.LastStmt() != "SELECT 1 AS kept" || !w.Busy() {
		t.Errorf("the straggler landed: last = %q, busy = %v", w.LastStmt(), w.Busy())
	}
}

// Multi-statement runs stop at the first failure, naming it, and the error
// is remembered for the assistant. The statements before it that returned
// rows still land their results (results.go): they ran.
func TestRunStopsAtTheFirstFailure(t *testing.T) {
	w := newTestWorkspace(t)
	ev := run(t, w, "SELECT 1", "SELEC nonsense", "CREATE TEMP TABLE never (x INT)")
	if ev.Err == nil || !strings.Contains(w.LastErr(), "2/3") || !strings.HasPrefix(ev.Status, "error after") {
		t.Fatalf("err = %v, lastErr = %q, status = %q", ev.Err, w.LastErr(), ev.Status)
	}
	if ev.Result == nil || ev.Tabs != 1 || w.LastResult() != ev.Result || ev.Result.Rows[0][0] != "1" {
		t.Errorf("statement 1's result did not land: %+v, tabs %d", ev.Result, ev.Tabs)
	}
	if n := ev.Notes[len(ev.Notes)-1]; !strings.Contains(n.Text, "1 result from the statements before it") {
		t.Errorf("last note = %+v", n)
	}
	ev = run(t, w, "SELECT count(*) FROM temp.sqlite_master WHERE name = 'never'")
	if ev.Result.Rows[0][0] != "0" {
		t.Error("the statement after the failure ran")
	}
	if w.LastErr() != "" {
		t.Errorf("a successful run should clear lastErr: %q", w.LastErr())
	}
}

// CANCEL REACHES THE SERVER: a stopped run lands as stopped, not failed.
func TestCancelStopsTheRun(t *testing.T) {
	w := newTestWorkspace(t)
	slow := "WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n) SELECT count(*) FROM n"
	st, err := w.RunStmts([]string{slow}, "query")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan *RunDone, 1)
	go func() { done <- st.Job().(*RunDone) }()
	time.Sleep(100 * time.Millisecond) // let the statement reach the engine

	n, status := w.Cancel()
	if !strings.Contains(n.Text, "stopping query") || status != "stopping query…" {
		t.Errorf("cancel = %+v, %q", n, status)
	}
	select {
	case ev := <-done:
		if !errors.Is(ev.Err, db.ErrCanceled) || !strings.HasPrefix(ev.Status, "stopped after") {
			t.Errorf("err = %v, status = %q", ev.Err, ev.Status)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the canceled run never landed")
	}
	if w.LastErr() != "" || w.Busy() {
		t.Errorf("a stop is not a failure: lastErr = %q, busy = %v", w.LastErr(), w.Busy())
	}
	if n, _ := w.Cancel(); n.Text != "nothing is running" {
		t.Errorf("idle cancel = %q", n.Text)
	}
}

// A result that is itself a plan is handed over as one.
func TestTypedExplainBecomesThePlan(t *testing.T) {
	w := newTestWorkspace(t)
	ev := run(t, w, "EXPLAIN QUERY PLAN SELECT * FROM cats WHERE age > 3")
	if ev.Plan == nil || w.Plan() != ev.Plan {
		t.Fatalf("plan = %v, want the result recognized as a plan", ev.Plan)
	}
}

func TestExplainLandsAPlan(t *testing.T) {
	w := newTestWorkspace(t)
	run(t, w, "SELEC oops")
	if w.LastErr() == "" {
		t.Fatal("setup: the run should have failed")
	}
	st, err := w.Explain("SELEC oops", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if ev := st.Job().(*ExplainDone); ev.Err == nil {
		t.Fatal("explaining a syntax error should fail")
	}

	run(t, w, "SELECT name FROM cats")
	st, err = w.Explain("SELECT name FROM cats", "statement 1/2", false)
	if err != nil {
		t.Fatal(err)
	}
	if st.Tag != "explain (statement 1/2)" {
		t.Errorf("tag = %q", st.Tag)
	}
	ev := st.Job().(*ExplainDone)
	if ev.Err != nil || ev.Plan == nil || w.Plan() != ev.Plan {
		t.Fatalf("event = %+v", ev)
	}
	// a plan is not a result: the last statement stays the last RUN one
	if w.LastStmt() != "SELECT name FROM cats" {
		t.Errorf("lastStmt = %q", w.LastStmt())
	}
}

// ---------------------------------------------------------------------------
// The pinned session
// ---------------------------------------------------------------------------

// BEGIN, work and COMMIT across runs land on one pinned connection.
func TestSessionCarriesAcrossRuns(t *testing.T) {
	w := newTestWorkspace(t)
	run(t, w, "CREATE TEMP TABLE scratch (x INT)")
	run(t, w, "INSERT INTO scratch VALUES (7)")
	if ev := run(t, w, "SELECT x FROM scratch"); ev.Err != nil || ev.Result.Rows[0][0] != "7" {
		t.Fatalf("temp table did not survive between runs: %+v", ev)
	}
	if conn, stateful := w.Session(); conn != demo || !stateful {
		t.Errorf("session = %q, stateful %v", conn, stateful)
	}
}

// killSession closes the pinned session's connection behind the workspace's
// back, the way a server-side idle timeout would: w.sess still points at
// it, and the next statement on it fails as a bad connection.
func killSession(t *testing.T, w *Workspace) {
	t.Helper()
	if w.sess == nil {
		t.Fatal("no session to kill")
	}
	if err := w.sess.Close(); err != nil {
		t.Fatalf("kill: %v", err)
	}
}

// A dead session that only ever ran queries is replaced and the statement
// retried once: nothing was lost, so the user need not hear about it.
func TestDeadStatelessSessionIsReplaced(t *testing.T) {
	w := newTestWorkspace(t)
	ctx := context.Background()
	if _, _, err := w.runOnSession(ctx, demo, "SELECT 1"); err != nil {
		t.Fatalf("select: %v", err)
	}
	killSession(t, w)
	if _, _, err := w.runOnSession(ctx, demo, "SELECT 2"); err != nil {
		t.Fatalf("retry on a fresh session failed: %v", err)
	}
}

// A dead session that held state is not: replaying the statement on a fresh
// session would run it outside the transaction the user thinks is open.
func TestDeadStatefulSessionFailsLoudly(t *testing.T) {
	w := newTestWorkspace(t)
	ctx := context.Background()
	if _, _, err := w.runOnSession(ctx, demo, "BEGIN"); err != nil {
		t.Fatalf("begin: %v", err)
	}
	killSession(t, w)

	_, _, err := w.runOnSession(ctx, demo, "COMMIT")
	if !errors.Is(err, db.ErrSessionLost) {
		t.Fatalf("err = %v, want ErrSessionLost", err)
	}
	if w.sess != nil {
		t.Error("the dead session is still pinned")
	}
	// the next run starts clean
	if _, _, err = w.runOnSession(ctx, demo, "SELECT 1"); err != nil {
		t.Fatalf("run after a lost session: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Connecting
// ---------------------------------------------------------------------------

func addConn(w *Workspace, c config.Connection) {
	w.cfg.Connections = append(w.cfg.Connections, c)
}

// Switching connections releases the old session — rolling back what it
// left open — through the event's Release job, and says so.
func TestSwitchReleasesTheOldSession(t *testing.T) {
	w := newTestWorkspace(t)
	addConn(w, config.Connection{Name: "other", Driver: "sqlite", DSN: memDSN()})
	run(t, w, "BEGIN")
	run(t, w, "DELETE FROM cats")

	if st := w.Switch(demo); st.Job != nil {
		t.Error("switching to the active, loaded connection should do nothing")
	}
	st := w.Switch("other")
	if len(st.Notes) != 1 || st.Notes[0].Text != "connecting to other…" {
		t.Errorf("notes = %+v", st.Notes)
	}
	ev := st.Job().(*Connected)
	if ev.Err != nil || !ev.Changed || w.Active() != "other" || ev.Release == nil || ev.Left != demo {
		t.Fatalf("event = %+v, active = %q", ev, w.Active())
	}
	rel, _ := ev.Release().(*SessionReleased)
	if rel == nil || !rel.Stateful || len(rel.Notes) != 1 || !strings.Contains(rel.Notes[0].Text, "left demo-sqlite") {
		t.Fatalf("release = %+v", rel)
	}
	if conn, _ := w.Session(); conn != "" {
		t.Errorf("session on %q still pinned", conn)
	}
	res, err := w.mgr.Run(demo, "SELECT count(*) FROM cats")
	if err != nil || res.Rows[0][0] == "0" {
		t.Errorf("the DELETE survived the switch: %v %v", res, err)
	}
}

// Disconnect leaves the connection without picking another: nothing
// active, no catalog, every request refused as having no connection — and
// its Job closes the session, rolling back what it left open, as a switch
// does. Connecting again works as from a fresh start.
func TestDisconnect(t *testing.T) {
	w := newTestWorkspace(t)
	run(t, w, "BEGIN")
	run(t, w, "DELETE FROM cats")

	left, st, err := w.Disconnect()
	if err != nil || left != demo || len(st.Notes) != 1 || st.Notes[0].Text != "disconnected from demo-sqlite" {
		t.Fatalf("disconnect = %q, %+v, %v", left, st.Notes, err)
	}
	if w.Active() != "" || w.Catalog() != nil || w.Schemas() != nil {
		t.Errorf("after: active %q, catalog %v", w.Active(), w.Catalog() != nil)
	}
	rel, _ := st.Job().(*SessionReleased)
	if rel == nil || !rel.Stateful || rel.Conn != demo {
		t.Fatalf("release = %+v", rel)
	}
	if conn, _ := w.Session(); conn != "" {
		t.Errorf("session on %q still pinned", conn)
	}
	res, err := w.mgr.Run(demo, "SELECT count(*) FROM cats")
	if err != nil || res.Rows[0][0] == "0" {
		t.Errorf("the DELETE survived the disconnect: %v %v", res, err)
	}

	_, err = w.RunStmts([]string{"SELECT 1"}, "query")
	refusal(t, err, NoConnection)
	_, _, err = w.Disconnect()
	refusal(t, err, NoConnection)

	// nothing was active, so the reconnect left nothing (Left "")
	if ev := landed(w.Switch(demo)); ev.Err != nil || !ev.Changed || ev.Left != "" || w.Catalog() == nil {
		t.Fatalf("reconnect: %+v", ev)
	}
}

// A run in flight is refused rather than canceled under it.
func TestDisconnectRefusedWhileBusy(t *testing.T) {
	w := newTestWorkspace(t)
	first, err := w.RunStmts([]string{"SELECT 1"}, "query")
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = w.Disconnect()
	refusal(t, err, Busy)
	if w.Active() != demo {
		t.Errorf("a refused disconnect moved active to %q", w.Active())
	}
	first.Job()
	if _, _, err = w.Disconnect(); err != nil {
		t.Errorf("after the run landed: %v", err)
	}
}

// blackholeDSN is a postgres DSN for a loopback listener that accepts and
// never answers, so a connect to it waits in the handshake until canceled.
func blackholeDSN(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	var held []net.Conn
	var mu sync.Mutex
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			held = append(held, c)
			mu.Unlock()
		}
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		mu.Lock()
		for _, c := range held {
			_ = c.Close()
		}
		mu.Unlock()
	})
	return "postgres://u:p@" + ln.Addr().String() + "/x?sslmode=disable"
}

func async(j Job) <-chan Event {
	ch := make(chan Event, 1)
	go func() { ch <- j() }()
	return ch
}

func await(t *testing.T, ch <-chan Event) Event {
	t.Helper()
	select {
	case ev := <-ch:
		return ev
	case <-time.After(5 * time.Second):
		t.Fatal("timed out")
		return nil
	}
}

// Cancel stops a connect still dialing, which lands as canceled.
func TestCancelConnect(t *testing.T) {
	w := newTestWorkspace(t)
	addConn(w, config.Connection{Name: "slow", Driver: "postgres", DSN: blackholeDSN(t)})
	done := async(w.Switch("slow").Job)
	if name, ok := w.Connecting(); !ok || name != "slow" {
		t.Fatalf("connecting = %q, %v", name, ok)
	}
	if n, _ := w.Cancel(); n.Text != "canceling connect to slow…" {
		t.Errorf("cancel = %q", n.Text)
	}
	ev := await(t, done).(*Connected)
	if !errors.Is(ev.Err, db.ErrCanceled) || ev.Stale || ev.Status != "connect canceled" {
		t.Errorf("event = %+v", ev)
	}
	if _, ok := w.Connecting(); ok || w.Active() != demo {
		t.Errorf("after the cancel: connecting %v, active %q", ok, w.Active())
	}
}

// A newer connect supersedes one still in flight: the older is canceled,
// and its outcome — landing last — is stale and switches nothing.
func TestNewerConnectSupersedesOlder(t *testing.T) {
	w := newTestWorkspace(t)
	addConn(w, config.Connection{Name: "slow", Driver: "postgres", DSN: blackholeDSN(t)})
	addConn(w, config.Connection{Name: "other", Driver: "sqlite", DSN: memDSN()})
	slow := async(w.Switch("slow").Job)
	if ev := landed(w.Switch("other")); ev.Err != nil || w.Active() != "other" {
		t.Fatalf("other: %+v", ev)
	}
	ev := await(t, slow).(*Connected)
	if !ev.Stale || len(ev.Notes) != 0 || w.Active() != "other" {
		t.Errorf("superseded connect: %+v, active %q", ev, w.Active())
	}
}

// Disconnecting mid-connect abandons the connect, which lands Stale and
// switches nothing; what is left is the connection the tab was on.
func TestDisconnectAbandonsConnect(t *testing.T) {
	w := newTestWorkspace(t)
	addConn(w, config.Connection{Name: "slow", Driver: "postgres", DSN: blackholeDSN(t)})
	slow := async(w.Switch("slow").Job)
	left, st, err := w.Disconnect()
	if err != nil || left != demo {
		t.Fatalf("disconnect = %q, %v", left, err)
	}
	st.Job()
	ev := await(t, slow).(*Connected)
	if !ev.Stale || w.Active() != "" {
		t.Errorf("abandoned connect: %+v, active %q", ev, w.Active())
	}
	if _, ok := w.Connecting(); ok {
		t.Error("still connecting after the disconnect")
	}
}

// countsOn ticks the sidebar's row counts on, as the web's "rows" box and
// the TUI's # do, and lands the counting that starts.
func countsOn(t *testing.T, w *Workspace) {
	t.Helper()
	if j := w.ShowRowCounts(true); j != nil {
		if rc := j().(*RowCounts); rc.Stale {
			t.Fatalf("the first counting landed stale: %+v", rc)
		}
	}
}

// Row counts start off: a connect, a schema's tables and a write count
// nothing — each count is a table scan — though a write still reports
// Wrote, for other workspaces whose counts are on. Ticking them on counts
// the listed tables at once; ticking them off drops the numbers, and a
// counting still on its way lands Stale.
func TestRowCountsAreOptIn(t *testing.T) {
	w := newTestWorkspace(t)
	cats := db.TableRef{Schema: "main", Name: "cats"}
	if w.RowCountsShown() {
		t.Fatal("row counts start on")
	}
	if ev := landed(w.Connect(demo)); ev.Err != nil || ev.Counts != nil {
		t.Fatalf("a connect with counts off: %+v", ev)
	}
	ev := run(t, w, "INSERT INTO cats (name, breed, age) VALUES ('Zed', 'tabby', 1)")
	if ev.Err != nil || !ev.Wrote || ev.Counts != nil {
		t.Fatalf("a write with counts off: err %v, wrote %v, counts job %v", ev.Err, ev.Wrote, ev.Counts != nil)
	}
	if w.RowCounts() != nil {
		t.Fatalf("counts landed while off: %v", w.RowCounts())
	}

	j := w.ShowRowCounts(true)
	if j == nil || !w.RowCountsShown() {
		t.Fatal("ticking on with tables listed should start a counting")
	}
	if rc := j().(*RowCounts); rc.Stale || rc.Counts[cats] != (db.RowCount{N: 9}) {
		t.Fatalf("counting: %+v", rc)
	}
	if w.ShowRowCounts(true) != nil {
		t.Error("ticking on again recounts")
	}
	if ev := landed(w.Connect(demo)); ev.Counts == nil {
		t.Error("with counts on, a connect should count")
	}

	// off while a counting is on its way: the numbers go, it lands Stale
	inflight := landed(w.Connect(demo)).Counts
	if w.ShowRowCounts(false) != nil || w.RowCountsShown() || w.RowCounts() != nil {
		t.Fatalf("ticking off: shown %v, counts %v", w.RowCountsShown(), w.RowCounts())
	}
	if rc := inflight().(*RowCounts); !rc.Stale || w.RowCounts() != nil {
		t.Errorf("a counting from before the tick off landed: %+v", rc)
	}
}

// A connect lands the catalog at once and hands back a Counts job for the
// row counts, which lands them in the workspace for a sidebar to draw.
func TestConnectCountsRows(t *testing.T) {
	w := newTestWorkspace(t)
	countsOn(t, w)
	ev := landed(w.Connect(demo))
	if ev.Err != nil || ev.Counts == nil {
		t.Fatalf("connect: %+v", ev)
	}
	if w.RowCounts() != nil {
		t.Error("counts belong to the catalog they were counted for; a new one starts without")
	}
	rc := ev.Counts().(*RowCounts)
	if rc.Stale || rc.Conn != demo {
		t.Fatalf("counts: %+v", rc)
	}
	cats := db.TableRef{Schema: "main", Name: "cats"}
	if c := w.RowCounts()[cats]; c != (db.RowCount{N: 8}) {
		t.Errorf("cats = %+v, want 8 counted exactly (all: %v)", c, w.RowCounts())
	}
	if rc.Counts[cats] != w.RowCounts()[cats] {
		t.Error("the event and the workspace should hold the same counts")
	}
}

// Counts that land after the workspace has moved to another connection are
// stale: nothing lands, and the new connection's list is not given the old
// one's numbers.
func TestRowCountsStaleAfterSwitch(t *testing.T) {
	w := newTestWorkspace(t)
	countsOn(t, w)
	addConn(w, config.Connection{Name: "other", Driver: "sqlite", DSN: memDSN()})
	first := landed(w.Connect(demo))
	if ev := landed(w.Switch("other")); ev.Err != nil {
		t.Fatalf("other: %+v", ev)
	}
	if rc := first.Counts().(*RowCounts); !rc.Stale {
		t.Errorf("counts for a connection left behind: %+v", rc)
	}
	if w.RowCounts() != nil {
		t.Errorf("stale counts landed: %v", w.RowCounts())
	}
}

// A run that changes rows recounts the sidebar past the Manager's cache, so
// the new number shows at once; a read, a SET or a BEGIN does not. A
// counting in flight from before the write is written off as Stale.
func TestRunThatWritesRecounts(t *testing.T) {
	w := newTestWorkspace(t)
	countsOn(t, w)
	cats := db.TableRef{Schema: "main", Name: "cats"}
	before := landed(w.Connect(demo))
	if rc := before.Counts().(*RowCounts); rc.Stale || w.RowCounts()[cats].N != 8 {
		t.Fatalf("first counting: %+v", rc)
	}

	for _, read := range []string{"SELECT count(*) FROM cats", "PRAGMA foreign_keys"} {
		if ev := run(t, w, read); ev.Counts != nil {
			t.Errorf("%q recounts", read)
		}
	}

	// a counting from before the write, still in flight
	inflight := landed(w.Connect(demo)).Counts
	ev := run(t, w, "BEGIN", "INSERT INTO cats (name, breed, age) VALUES ('Zed', 'tabby', 1)", "COMMIT")
	if ev.Err != nil || ev.Counts == nil {
		t.Fatalf("insert: err %v, counts job %v", ev.Err, ev.Counts != nil)
	}
	if rc := inflight().(*RowCounts); !rc.Stale {
		t.Errorf("the counting the write superseded landed: %+v", rc)
	}
	rc := ev.Counts().(*RowCounts)
	if rc.Stale || rc.Counts[cats].N != 9 || w.RowCounts()[cats].N != 9 {
		t.Errorf("after the insert: event %+v, workspace %v", rc, w.RowCounts()[cats])
	}

	// a failed statement may have written too: it still recounts
	if ev := run(t, w, "DELETE FROM no_such_table"); ev.Err == nil || ev.Counts == nil {
		t.Errorf("failed write: err %v, counts job %v", ev.Err, ev.Counts != nil)
	}
}

// ---------------------------------------------------------------------------
// The assistant's context
// ---------------------------------------------------------------------------

// The last result goes along only for the statement that produced it, with
// the grid's hidden columns and sort applied only when the view is of that
// very result.
func TestChatContext(t *testing.T) {
	w := newTestWorkspace(t)
	w.cfg.Connections[0].AIRows = true
	stmt := "SELECT id, name, breed FROM cats ORDER BY id"
	res := run(t, w, stmt).Result

	view := GridView{Result: res, Hidden: []int{2}, SortCol: 1, SortDesc: true, Order: []int{3, 2, 1, 0}}
	ctx, refs := w.ChatContext("why?", Editor{Text: stmt}, view)
	if ctx.Query != stmt || len(ctx.Rows) != 8 || ctx.SortedBy != "name" || !ctx.SortDesc ||
		len(ctx.Hidden) != 1 || len(ctx.Order) != 4 {
		t.Errorf("ctx = %+v", ctx)
	}
	if len(refs) != 1 || len(ctx.Tables) != 1 {
		t.Errorf("the cats table should be named for its schema: %+v", refs)
	}
	view.Order[0] = 99
	if ctx.Order[0] == 99 {
		t.Error("Order must be copied: it is only lent")
	}

	// a filter goes with its words, less those about a hidden column
	view = GridView{Result: res, Hidden: []int{2}, SortCol: -1, Order: []int{3},
		Filter: Filter{Text: "o"}.With(TestOf(res, 3, 0, false)).With(TestOf(res, 3, 2, false))}
	ctx, _ = w.ChatContext("why?", Editor{Text: stmt}, view)
	if !ctx.Filtered || ctx.Kept != 1 || len(ctx.Order) != 1 || ctx.Filter != `id is 4, "o"` || len(view.Filter.Tests) != 2 {
		t.Errorf("filtered: %+v", ctx)
	}
	view.Order = nil
	if ctx, _ = w.ChatContext("why?", Editor{Text: stmt}, view); ctx.Order == nil || ctx.Kept != 0 {
		t.Errorf("a filter that keeps nothing: order %v, %d kept", ctx.Order, ctx.Kept)
	}

	// a view of some other result lends nothing
	ctx, _ = w.ChatContext("", Editor{Text: stmt}, GridView{Result: &model.Result{}, SortCol: 1, Hidden: []int{0}})
	if ctx.Hidden != nil || ctx.SortedBy != "" {
		t.Errorf("a stale view leaked: %+v", ctx)
	}

	// a different statement under the caret: no rows, no error
	ctx, _ = w.ChatContext("", Editor{Text: "SELECT 1"}, view)
	if ctx.Query != "SELECT 1" || ctx.Rows != nil {
		t.Errorf("ctx = %+v", ctx)
	}

	// an empty editor: the last run stands in
	ctx, _ = w.ChatContext("", Editor{}, view)
	if ctx.Query != stmt || ctx.Rows == nil {
		t.Errorf("ctx = %+v", ctx)
	}
}

// A script tab's question carries the whole source as a script (not a
// statement picked out of it), the configured connections, and the tables
// its SQL names; the last run's result goes only when that run was this
// script. A script run also ends the last statement's claim on the last
// result: a query tab's question about that statement no longer gets the
// script's rows or error as its own.
func TestScriptChatContext(t *testing.T) {
	w := newTestWorkspace(t)
	w.cfg.Connections[0].AIRows = true
	stmt := "SELECT id, name FROM cats"
	run(t, w, stmt)

	src, err := os.ReadFile("../testdata/show_two.go")
	if err != nil {
		t.Fatal(err)
	}
	// before it has run: the source and the tables, no result
	ctx, refs := w.ScriptChatContext("why?", "show_two.go", string(src), GridView{SortCol: -1})
	if ctx.Script != "show_two.go" || ctx.Query != string(src) || ctx.Plan != "" || ctx.Columns != nil || ctx.Err != "" {
		t.Errorf("before a run: %+v", ctx)
	}
	if len(refs) != 1 || len(ctx.Tables) != 1 {
		t.Errorf("the cats table, named in the script's SQL, should go: %+v", ctx.Tables)
	}
	if len(ctx.ScriptConns) == 0 || !strings.HasPrefix(ctx.ScriptConns[0], w.Active()+" (") {
		t.Errorf("the tab's own connection should lead the list: %q", ctx.ScriptConns)
	}

	st, err := w.RunScript("../testdata/show_two.go")
	if err != nil {
		t.Fatal(err)
	}
	if ev := st.Job().(*RunDone); ev.Err != nil {
		t.Fatal(ev.Err)
	}
	last := w.LastResult()
	ctx, _ = w.ScriptChatContext("", "show_two.go", string(src), GridView{Result: last, SortCol: -1, Hidden: []int{0}})
	if ctx.Columns == nil || len(ctx.Rows) != len(last.Rows) || len(ctx.Hidden) != 1 {
		t.Errorf("this script's last show should go, with the grid's view: %+v", ctx)
	}
	// another script's question gets none of it
	if ctx, _ = w.ScriptChatContext("", "other.go", "package main", GridView{SortCol: -1}); ctx.Columns != nil {
		t.Errorf("another script got this one's result: %+v", ctx)
	}
	// nor does the statement that ran before the script
	if ctx, _ = w.ChatContext("", Editor{Text: stmt}, GridView{SortCol: -1}); ctx.Columns != nil || ctx.Err != "" {
		t.Errorf("the statement got the script's result: %+v", ctx)
	}
	if w.LastStmt() != "" {
		t.Errorf("LastStmt after a script = %q", w.LastStmt())
	}

	// a statement run after it takes the last run back
	run(t, w, stmt)
	if ctx, _ = w.ScriptChatContext("", "show_two.go", string(src), GridView{SortCol: -1}); ctx.Columns != nil {
		t.Errorf("the script kept a statement's result: %+v", ctx)
	}
	if ctx, _ = w.ChatContext("", Editor{Text: stmt}, GridView{SortCol: -1}); ctx.Columns == nil {
		t.Errorf("the statement lost its own result: %+v", ctx)
	}
}

// A pipeline or job tab's question (N-178): the spec as the query, marked
// as the pipeline it is, its SQL's tables named, the connections listed;
// the run's error when the caller passes one, else a preview's rows on
// screen, as the grid shows them — and never a statement's result.
func TestPipelineChatContext(t *testing.T) {
	w := newTestWorkspace(t)
	w.cfg.Connections[0].AIRows = true
	spec := `{"name": "p", "fragments": [{"name": "f", "nodes": [{"id": "src", "plugin": "sql.read", "cfg": {"conn": "` + demo +
		`", "query": "SELECT id, name FROM cats"}}]}]}`
	ctx, refs := w.PipelineChatContext("why?", "pipeline", "p.json", spec, "", GridView{SortCol: -1})
	if ctx.Pipeline != "p.json" || ctx.PipelineKind != "pipeline" || ctx.Query != spec || ctx.Script != "" || ctx.Columns != nil || ctx.Err != "" {
		t.Errorf("before a preview: %+v", ctx)
	}
	if len(refs) != 1 || len(ctx.Tables) != 1 || len(ctx.ScriptConns) == 0 {
		t.Errorf("cats, named in the spec's SQL, and the connections should go: %+v %q", ctx.Tables, ctx.ScriptConns)
	}
	// a statement's result on screen is not the pipeline's
	run(t, w, "SELECT id FROM cats")
	if ctx, _ = w.PipelineChatContext("", "pipeline", "p.json", spec, "", GridView{SortCol: -1}); ctx.Columns != nil {
		t.Errorf("a statement's result went as the pipeline's: %+v", ctx)
	}
	// a preview's rows (ShowResult, as dbc web lands them) go, with the view
	r := &model.Result{Columns: []string{"id", "name"}, Rows: [][]string{{"1", "Tom"}, {"2", "Mia"}}}
	if err := w.ShowResult("run1", "preview f/src", r); err != nil {
		t.Fatal(err)
	}
	ctx, _ = w.PipelineChatContext("", "pipeline", "p.json", spec, "", GridView{Result: w.LastResult(), SortCol: -1, Hidden: []int{1}})
	if len(ctx.Rows) != 2 || len(ctx.Hidden) != 1 {
		t.Errorf("the preview's rows should go, as the grid shows them: %+v", ctx)
	}
	// the run's error replaces them
	if ctx, _ = w.PipelineChatContext("", "job", "j.json", spec, "step x failed", GridView{SortCol: -1}); ctx.Err != "step x failed" || ctx.Columns != nil || ctx.PipelineKind != "job" {
		t.Errorf("with the run's error: %+v", ctx)
	}
}

// A script's s.Print and s.Show reach the sink mid-run, in order, and each
// s.Show publishes its result; the Job lands the script as a run.
func TestScriptEventsReachTheSink(t *testing.T) {
	var mu sync.Mutex
	var got []Event
	w := newTestWorkspace(t)
	w.sink = func(e Event) { mu.Lock(); got = append(got, e); mu.Unlock() }

	st, err := w.RunScript("../testdata/show_two.go")
	if err != nil {
		t.Fatal(err)
	}
	if st.Tag != "script show_two.go" {
		t.Errorf("tag = %q", st.Tag)
	}
	ev := st.Job().(*RunDone)
	if !ev.Script || ev.Err != nil || w.Busy() {
		t.Fatalf("event = %+v", ev)
	}
	mu.Lock()
	defer mu.Unlock()
	var kinds []string
	for _, e := range got {
		switch e := e.(type) {
		case *ScriptPrint:
			kinds = append(kinds, "print:"+e.Text)
		case *ScriptShow:
			kinds = append(kinds, fmt.Sprintf("show:%d", len(e.Result.Rows)))
		}
	}
	if len(kinds) != 4 || !strings.HasPrefix(kinds[0], "print:breed Tabby") || !strings.HasPrefix(kinds[1], "show:") {
		t.Errorf("sink got %q", kinds)
	}
	if last, _ := got[3].(*ScriptShow); last == nil || w.LastResult() != last.Result {
		t.Error("the last s.Show should be the last result")
	}
}

// A script run keeps each s.Show for a UI to switch between — the newest
// MaxScriptResults of them, counting the ones dropped (cut) so they can be
// numbered as shown — and ShowScriptResult puts one back as the last
// result. The next script run starts a new list; a query's own result ends
// it.
func TestScriptResultsKeptAndPicked(t *testing.T) {
	w := newTestWorkspace(t)
	shows := MaxScriptResults + 5
	path := filepath.Join(t.TempDir(), "many.go")
	src := fmt.Sprintf(`//go:build ignore

package main

import "github.com/rohanthewiz/dbc/sdb"

func Run(s *sdb.S) error {
	for i := 1; i <= %d; i++ {
		r, err := s.Query("demo-sqlite", "SELECT ? AS i", i)
		if err != nil {
			return err
		}
		s.Show(r)
	}
	return nil
}
`, shows)
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func() {
		t.Helper()
		st, err := w.RunScript(path)
		if err != nil {
			t.Fatal(err)
		}
		if ev := st.Job().(*RunDone); ev.Err != nil {
			t.Fatal(ev.Err)
		}
	}
	run()
	n, at, cut := w.ScriptResults()
	if n != MaxScriptResults || at != n-1 || cut != shows-MaxScriptResults {
		t.Fatalf("ScriptResults = %d, %d, %d; want %d, %d, %d", n, at, cut, MaxScriptResults, MaxScriptResults-1, shows-MaxScriptResults)
	}
	if err := w.ShowScriptResult(0); err != nil {
		t.Fatal(err)
	}
	// the first kept is the script's (cut+1)th show
	if got := w.LastResult().Rows[0][0]; got != fmt.Sprint(cut+1) {
		t.Errorf("result 0 holds %s, want %d", got, cut+1)
	}
	if _, at, _ = w.ScriptResults(); at != 0 {
		t.Errorf("at = %d after picking 0", at)
	}
	if err := w.ShowScriptResult(n); err == nil {
		t.Error("an index past the list was taken")
	}

	run() // a new run: a new list, not appended to the old
	if n, _, cut = w.ScriptResults(); n != MaxScriptResults || cut != shows-MaxScriptResults {
		t.Errorf("after a second run: n %d, cut %d", n, cut)
	}

	st, err := w.Run([]string{"SELECT 1"}, "query")
	if err != nil {
		t.Fatal(err)
	}
	st.Job()
	if n, at, _ = w.ScriptResults(); n != 0 || at != -1 {
		t.Errorf("after a query: n %d, at %d — the list should be gone", n, at)
	}
}

// The sidebar's catalog is the app's, not a result a person asked for, so
// max_rows does not cut it: it used to, and a big database lost every
// schema past the first 1,000 tables. Ctrl+T, which is a result, keeps the
// cap and says it was hit.
func TestConnectCatalogIgnoresMaxRows(t *testing.T) {
	w := newTestWorkspace(t)
	if _, err := w.mgr.Run(demo, `CREATE TABLE zz_extra1 (id int)`); err != nil {
		t.Fatal(err)
	}
	if _, err := w.mgr.Run(demo, `CREATE TABLE zz_extra2 (id int)`); err != nil {
		t.Fatal(err)
	}
	all := len(w.Catalog().Rows) + 2
	w.cfg.MaxRows = 2
	ev := landed(w.Connect(demo))
	if ev.Err != nil || ev.Catalog == nil {
		t.Fatalf("connect: %+v", ev)
	}
	if got := len(w.Catalog().Rows); got != all || w.Catalog().Truncated {
		t.Errorf("catalog has %d rows (truncated %v), want all %d", got, w.Catalog().Truncated, all)
	}
	if w.Schemas() != nil {
		t.Errorf("sqlite has no separate schema listing, got %v", w.Schemas())
	}
	st, err := w.ListTables()
	if err != nil {
		t.Fatal(err)
	}
	if rd := st.Job().(*RunDone); rd.Result == nil || !rd.Result.Truncated {
		t.Errorf("Ctrl+T should still be capped by max_rows: %+v", rd)
	}
}

// resolvePick: All within the limit is every schema, a named schema is
// itself while it exists, and everything else is the default — the
// search_path's first schema, else the first with tables. Uncounted
// schemas (db.TablesUnknown) are never listed all at once.
func TestResolvePick(t *testing.T) {
	small := []db.SchemaInfo{{Name: "audit", Tables: 0}, {Name: "public", Tables: 3, Default: true}, {Name: "sales", Tables: 9}}
	noPath := []db.SchemaInfo{{Name: "audit", Tables: 0}, {Name: "sales", Tables: 9}}
	big := []db.SchemaInfo{{Name: "public", Tables: db.AllSchemasLimit, Default: true}, {Name: "sales", Tables: 1}}
	unk := db.TablesUnknown
	uncounted := []db.SchemaInfo{{Name: "audit", Tables: unk}, {Name: "public", Tables: unk, Default: true}, {Name: "sales", Tables: unk}}
	cases := []struct {
		name    string
		schemas []db.SchemaInfo
		pick    SchemaPick
		want    string
		note    bool
	}{
		{"default", small, SchemaPick{}, "public", false},
		{"named", small, SchemaPick{Name: "sales"}, "sales", false},
		{"named, gone", small, SchemaPick{Name: "hr"}, "public", true},
		{"all, small", small, SchemaPick{All: true}, "", false},
		{"all, too big", big, SchemaPick{All: true}, "public", true},
		{"no search_path schema", noPath, SchemaPick{}, "sales", false},
		{"empty search_path schema", []db.SchemaInfo{{Name: "public", Default: true}, {Name: "s1"}, {Name: "s2", Tables: 4}},
			SchemaPick{}, "s2", false},
		{"nothing anywhere", []db.SchemaInfo{{Name: "a"}, {Name: "public", Default: true}}, SchemaPick{}, "public", false},
		{"one schema", small[:1], SchemaPick{Name: "x"}, "", false},
		// names only (SchemaNames): never every schema, the search_path's
		// schema by default even uncounted, a named one still itself
		{"uncounted, all", uncounted, SchemaPick{All: true}, "public", true},
		{"uncounted, default", uncounted, SchemaPick{}, "public", false},
		{"uncounted, named", uncounted, SchemaPick{Name: "sales"}, "sales", false},
		{"uncounted, no search_path schema", []db.SchemaInfo{uncounted[0], uncounted[2]}, SchemaPick{}, "audit", false},
	}
	for _, c := range cases {
		got, notes := resolvePick(c.schemas, c.pick)
		if got != c.want || (len(notes) > 0) != c.note {
			t.Errorf("%s: %q %v, want %q (note %v)", c.name, got, notes, c.want, c.note)
		}
	}
}

// On a driver that lists its tables whole, a schema pick is refused, not
// attempted.
func TestPickSchemaRefusedOffPostgres(t *testing.T) {
	w := newTestWorkspace(t)
	_, err := w.PickSchema(SchemaPick{Name: "main"})
	refusal(t, err, Invalid)
}

// Derived tells a connection derived onto another database of its base's
// server from a configured one — the pools a switch away may close.
func TestDerived(t *testing.T) {
	w := newTestWorkspace(t)
	addConn(w, config.Connection{Name: "pg", Driver: "postgres", DSN: "postgres://u@h/app"})
	for name, want := range map[string]bool{
		"pg": false, "pg/analytics": true, demo: false, demo + "/x": false, "nope": false,
	} {
		if got := w.Derived(name); got != want {
			t.Errorf("Derived(%q) = %v, want %v", name, got, want)
		}
	}
}

// PoolsLeft is the one rule both UIs close pools by when a tab leaves a
// connection (N-098): a configured connection's pool goes as a derived
// one's does, once no tab is on it — but a server's base pool only once no
// tab is on any of its databases, since db.Manager.Disconnect takes the
// derived pools with it. The derived one comes first, so a UI logs both.
func TestPoolsLeft(t *testing.T) {
	w := newTestWorkspace(t)
	addConn(w, config.Connection{Name: "pg", Driver: "postgres", DSN: "postgres://u@h/app"})
	const der = "pg/analytics"
	on := func(names ...string) func(string) bool {
		return func(n string) bool { return slices.Contains(names, n) }
	}
	for _, c := range []struct {
		left  string
		inUse []string // what the UI's count reports as in use
		want  []string
	}{
		{"", nil, nil},
		{"nope", nil, nil}, // removed meanwhile: Drop closed it
		{demo, nil, []string{demo}},
		{demo, []string{demo}, nil},
		{"pg", nil, []string{"pg"}},
		// a tab on pg/<db> counts as on pg: closing pg would close its pool
		{"pg", []string{"pg"}, nil},
		{der, nil, []string{der, "pg"}},
		{der, []string{"pg"}, []string{der}},
		{der, []string{der, "pg"}, nil},
	} {
		if got := w.PoolsLeft(c.left, on(c.inUse...)); !slices.Equal(got, c.want) {
			t.Errorf("PoolsLeft(%q) with %v in use = %v, want %v", c.left, c.inUse, got, c.want)
		}
	}
}

// Holds is what a UI asks, once a switch's release has run, before closing
// a pool PoolsLeft named: whether the workspace has come back onto it, or
// onto one of its databases, or is dialing there.
func TestHolds(t *testing.T) {
	w := newTestWorkspace(t)
	addConn(w, config.Connection{Name: "pg", Driver: "postgres", DSN: "postgres://u@h/app"})
	if !w.Holds(demo) || w.Holds("pg") || w.Holds("") {
		t.Fatalf("on %s: Holds(%s) = %v, Holds(pg) = %v, Holds(\"\") = %v",
			demo, demo, w.Holds(demo), w.Holds("pg"), w.Holds(""))
	}
	// a dial started and not run: the workspace is dialing pg/analytics,
	// which closing pg's pool would take from under it
	w.Switch("pg/analytics")
	if !w.Holds("pg") || !w.Holds("pg/analytics") || w.Holds("pg/other") {
		t.Errorf("dialing pg/analytics: Holds(pg) = %v, Holds(pg/analytics) = %v, Holds(pg/other) = %v",
			w.Holds("pg"), w.Holds("pg/analytics"), w.Holds("pg/other"))
	}
}

// Each history entry records the database it ran on (N-101), keyed as the
// consoles are, and HistoryKey is that key for the active connection — what
// the history pickers scope to.
func TestHistoryRecordsTheDatabase(t *testing.T) {
	w := newTestWorkspace(t)
	run(t, w, "SELECT 1")
	got := w.History().Recent()
	want := w.HistoryKey()
	// the in-memory demo database is kept per connection (db.ConsoleTarget)
	if want != "memory/"+demo {
		t.Errorf("HistoryKey = %q, want memory/%s", want, demo)
	}
	if len(got) == 0 || got[0].DB != want || got[0].Conn != demo {
		t.Errorf("entry = %+v, want DB %q", got, want)
	}
	if w.dbKey("") != "" || w.dbKey("no-such-conn") != "" {
		t.Error("no connection, or an unknown one, should have no database key")
	}
}

// hasTable reports whether the workspace's catalog lists a table named name.
func hasTable(w *Workspace, name string) bool {
	cat := w.Catalog()
	if cat == nil {
		return false
	}
	for _, r := range db.TableRefs(cat.Rows) {
		if r.Name == name {
			return true
		}
	}
	return false
}

// Refresh re-reads the active connection in place: a table another client
// created since the connect is listed, the session pinned to the connection
// — and the transaction open on it — stays (no Release, Changed false), and
// the log says what the list now holds.
func TestRefreshRereadsTheCatalog(t *testing.T) {
	w := newTestWorkspace(t)
	// through the pool, as another client would: the workspace hears nothing
	if _, err := w.mgr.Run(demo, "CREATE TABLE refreshed_pets (id INTEGER)"); err != nil {
		t.Fatal(err)
	}
	run(t, w, "BEGIN")
	if hasTable(w, "refreshed_pets") {
		t.Fatal("the table was listed before any refresh — the test proves nothing")
	}

	st, err := w.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Notes) != 1 || st.Notes[0].Text != "refreshing demo-sqlite…" {
		t.Errorf("notes = %+v", st.Notes)
	}
	ev := st.Job().(*Connected)
	if ev.Err != nil || ev.Stale || ev.Changed || ev.Release != nil || ev.Status != "refreshed" {
		t.Fatalf("event = %+v", ev)
	}
	if !hasTable(w, "refreshed_pets") {
		t.Error("the new table is not listed after the refresh")
	}
	want := fmt.Sprintf("refreshed demo-sqlite: %d tables", len(w.Catalog().Rows))
	if n := ev.Notes[len(ev.Notes)-1]; n.Text != want || n.Level != Ok {
		t.Errorf("last note = %+v, want %q", n, want)
	}
	if conn, stateful := w.Session(); conn != demo || !stateful {
		t.Errorf("session after the refresh = %q, stateful %v; want it kept", conn, stateful)
	}
}

// A refresh drops the Manager's cached row counts, so a sidebar with its
// counts on shows rows another client wrote — the cache would otherwise
// serve the number from before for up to rowCountTTL.
func TestRefreshRecountsRows(t *testing.T) {
	w := newTestWorkspace(t)
	countsOn(t, w)
	cats := db.TableRef{Schema: "main", Name: "cats"}
	if c := w.RowCounts()[cats]; c != (db.RowCount{N: 8}) {
		t.Fatalf("cats before = %+v", c)
	}
	if _, err := w.mgr.Run(demo, "INSERT INTO cats (name, breed, age) VALUES ('Zed', 'tabby', 1)"); err != nil {
		t.Fatal(err)
	}
	st, err := w.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	ev := st.Job().(*Connected)
	if ev.Counts == nil {
		t.Fatalf("a refresh with counts on should count: %+v", ev)
	}
	if rc := ev.Counts().(*RowCounts); rc.Stale || rc.Counts[cats] != (db.RowCount{N: 9}) {
		t.Errorf("cats after = %+v, want 9 (the cached 8 served stale?)", rc.Counts[cats])
	}
}

// Nothing to refresh with no connection; and mid-connect the catalog it
// would re-read is about to be replaced, so that is refused too — without
// disturbing the connect.
func TestRefreshRefusals(t *testing.T) {
	w := newTestWorkspace(t)
	addConn(w, config.Connection{Name: "slow", Driver: "postgres", DSN: blackholeDSN(t)})
	slow := async(w.Switch("slow").Job)
	_, err := w.Refresh()
	refusal(t, err, Busy)
	if name, ok := w.Connecting(); !ok || name != "slow" {
		t.Errorf("the refused refresh disturbed the connect: connecting %q, %v", name, ok)
	}
	w.Cancel()
	await(t, slow)

	left, st, err := w.Disconnect()
	if err != nil || left != demo {
		t.Fatalf("disconnect = %q, %v", left, err)
	}
	st.Job()
	_, err = w.Refresh()
	refusal(t, err, NoConnection)
}

// Connected tells a workspace on its connection from one that only names
// one. A new workspace names the config's default before any connect — and
// still does after its first connect fails, the case a UI must not read as
// "on the default" (a query tab would leave its group, and dbc web would
// swap in the default's console). A failed switch away from a connection
// leaves it on that one; a Disconnect leaves it on nothing. Refresh, which
// re-reads the active connection, refuses on one never connected rather
// than quietly connecting the default.
func TestConnectedOnlyOnceAConnectLanded(t *testing.T) {
	cfg := &config.Config{
		MaxRows: 1000, MaxDisplayRows: 2000, DefaultConnection: demo,
		Connections: []config.Connection{
			{Name: demo, Driver: "sqlite", DSN: memDSN()},
			{Name: "broken", Driver: "sqlite", DSN: "file:" + filepath.Join(t.TempDir(), "no", "such", "x.db") + "?mode=ro"},
		},
	}
	mgr := db.NewManager(cfg)
	t.Cleanup(mgr.Close)
	w := New(cfg, mgr, nil, Options{})
	t.Cleanup(w.Close)
	if w.Active() != demo || w.Connected() {
		t.Fatalf("new: active %q, connected %v", w.Active(), w.Connected())
	}

	if ev := landed(w.Connect("broken")); ev.Err == nil {
		t.Fatal("broken connected")
	}
	if w.Active() != demo || w.Connected() {
		t.Fatalf("first connect failed: active %q, connected %v — want the default named, not connected", w.Active(), w.Connected())
	}
	_, err := w.Refresh()
	refusal(t, err, NoConnection)

	if ev := landed(w.Connect(demo)); ev.Err != nil || !w.Connected() {
		t.Fatalf("connect: %v, connected %v", ev.Err, w.Connected())
	}
	if ev := landed(w.Switch("broken")); ev.Err == nil || w.Active() != demo || !w.Connected() {
		t.Fatalf("failed switch: err %v, active %q, connected %v — want still on %s", ev.Err, w.Active(), w.Connected(), demo)
	}

	_, st, err := w.Disconnect()
	if err != nil {
		t.Fatal(err)
	}
	st.Job()
	if w.Connected() {
		t.Error("connected after a disconnect")
	}
}

// A refresh that could not read the tables keeps the list the sidebar
// shows — stale beats empty — where a connect (which has no list of its
// own to keep) lands the empty one. Driven through landConnect directly:
// an in-memory SQLite cannot be made to fail its catalog query on demand.
func TestRefreshWithoutTablesKeepsTheList(t *testing.T) {
	w := newTestWorkspace(t)
	before := w.Catalog()
	land := func(kind connectKind) *Connected {
		w.mu.Lock()
		w.connGen++
		gen := w.connGen
		w.mu.Unlock()
		ev := &Connected{Name: demo, Notes: []Note{notef(Warn, "tables list unavailable: boom")}}
		w.landConnect(ev, gen, kind, SchemaPick{})
		return ev
	}

	ev := land(kindRefresh)
	if w.Catalog() != before || ev.Status != "refresh failed" || ev.Counts != nil {
		t.Fatalf("refresh: catalog kept %v, event %+v", w.Catalog() == before, ev)
	}
	if n := ev.Notes[len(ev.Notes)-1]; n.Text != "demo-sqlite not refreshed: the tables listed before stay" {
		t.Errorf("last note = %+v", n)
	}

	// a relist keeps the list as a refresh does, in its own words, and
	// leaves the status bar to the run that started it
	ev = land(kindRelist)
	if w.Catalog() != before || ev.Status != "" || ev.Counts != nil {
		t.Fatalf("relist: catalog kept %v, event %+v", w.Catalog() == before, ev)
	}
	if n := ev.Notes[len(ev.Notes)-1]; n.Text != "demo-sqlite not relisted: the tables listed before stay" {
		t.Errorf("last note = %+v", n)
	}

	land(kindConnect)
	if w.Catalog() != nil {
		t.Error("a connect without tables should land the empty list, as it always has")
	}
}

// refreshPickLocked asks for what the sidebar lists now: its schema, or —
// listing "" on a database of several schemas — all of them again, rather
// than narrowing to the default. "" on one schema (or a driver without
// schemas) is the default pick.
func TestRefreshPick(t *testing.T) {
	w := newTestWorkspace(t)
	three := []db.SchemaInfo{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	for _, c := range []struct {
		schema  string
		schemas []db.SchemaInfo
		whole   bool
		want    SchemaPick
	}{
		{"b", three, false, SchemaPick{Name: "b"}},
		{"", three, false, SchemaPick{All: true}},
		{"", three[:1], false, SchemaPick{}},
		{"", nil, false, SchemaPick{}},
		{"", nil, true, SchemaPick{All: true}}, // Options.WholeCatalog
	} {
		w.mu.Lock()
		w.schema, w.schemas, w.wholeCatalog = c.schema, c.schemas, c.whole
		got := w.refreshPickLocked()
		w.mu.Unlock()
		if got != c.want {
			t.Errorf("schema %q of %d (whole %v): pick %+v, want %+v", c.schema, len(c.schemas), c.whole, got, c.want)
		}
	}
}

func TestRefreshedWhat(t *testing.T) {
	cat := func(n int) *model.Result { return &model.Result{Rows: make([][]string, n)} }
	three := []db.SchemaInfo{{Name: "a"}, {Name: "sales"}, {Name: "c"}}
	for _, c := range []struct {
		ev   Connected
		want string
	}{
		{Connected{}, ""},
		{Connected{Catalog: cat(1)}, ": 1 table"},
		{Connected{Catalog: cat(12), Schemas: three[:1]}, ": 12 tables"},
		{Connected{Catalog: cat(12), Schemas: three, Schema: "sales"}, ": 12 tables in sales (of 3 schemas)"},
		{Connected{Catalog: cat(40), Schemas: three}, ": 40 tables in 3 schemas"},
	} {
		if got := refreshedWhat(&c.ev); got != c.want {
			t.Errorf("refreshedWhat(%+v) = %q, want %q", c.ev, got, c.want)
		}
	}
}

// A statement dbc refused on a read-only connection was never sent: the run
// says why, and neither relists nor recounts, nor marks the session.
func TestReadOnlyRunRelistsNothing(t *testing.T) {
	w := newTestWorkspace(t)
	countsOn(t, w)
	for i := range w.cfg.Connections {
		w.cfg.Connections[i].ReadOnly = true // once open: a demo could not be seeded so
	}
	ev := run(t, w, "CREATE TABLE never_made (id INTEGER)")
	var ro *db.ReadOnlyError
	if !errors.As(ev.Err, &ro) || ev.Relist != nil || ev.Counts != nil || ev.Wrote {
		t.Errorf("a refused CREATE: %+v", ev)
	}
	if ev = run(t, w, "SELECT 1"); ev.Err != nil {
		t.Errorf("a read after it: %v", ev.Err)
	}
}

// A run whose statements change the catalog relists the sidebar: the table
// it created is listed once its Relist lands, through a re-read that is a
// Refresh in all but its words — same session, Changed false, the status
// bar left to the run — and that counts the new list, in place of the
// run's own recount.
func TestDDLRunRelistsTheSidebar(t *testing.T) {
	w := newTestWorkspace(t)
	countsOn(t, w)
	ev := run(t, w, "CREATE TABLE relisted_pets (id INTEGER)")
	if ev.Err != nil || ev.Relist == nil || ev.Counts != nil || !ev.Wrote {
		t.Fatalf("run = %+v; want a Relist in place of Counts", ev)
	}
	if hasTable(w, "relisted_pets") {
		t.Fatal("listed before the relist ran — the test proves nothing")
	}
	if name, ok := w.Connecting(); !ok || name != demo {
		t.Errorf("connecting = %q, %v; the relist is a connect until it lands", name, ok)
	}

	cev := ev.Relist().(*Connected)
	if cev.Err != nil || cev.Stale || cev.Changed || cev.Release != nil || cev.Status != "" || !cev.Relisted {
		t.Fatalf("relist = %+v", cev)
	}
	if !hasTable(w, "relisted_pets") {
		t.Error("the new table is not listed after the relist")
	}
	want := fmt.Sprintf("relisted demo-sqlite after the DDL: %d tables", len(w.Catalog().Rows))
	if n := cev.Notes[len(cev.Notes)-1]; n.Text != want || n.Level != Info {
		t.Errorf("last note = %+v, want %q", n, want)
	}
	if cev.Counts == nil {
		t.Error("the relist should count the list it landed (counts are on)")
	}
	// kept, though the DDL committed and left it nothing to lose
	if conn, stateful := w.Session(); conn != demo || stateful {
		t.Errorf("session = %q, stateful %v; want it kept, holding nothing", conn, stateful)
	}

	if ev := run(t, w, "SELECT 1"); ev.Relist != nil {
		t.Error("a SELECT relisted the sidebar")
	}
	// a failed run relists when a statement it reached was DDL (it ran),
	// not when the DDL lay past the failure (it never did)
	ev = run(t, w, "DROP TABLE relisted_pets", "SELEC nonsense")
	if ev.Err == nil || ev.Relist == nil {
		t.Fatalf("DROP then a failure: %+v", ev)
	}
	ev.Relist()
	if hasTable(w, "relisted_pets") {
		t.Error("the dropped table is still listed")
	}
	if ev := run(t, w, "SELEC nonsense", "CREATE TABLE never (x INT)"); ev.Relist != nil {
		t.Error("a CREATE the run never reached relisted the sidebar")
	}
}

// relistEffects is the runEffects of a run that reached stmts.
func relistEffects(stmts ...string) runEffects {
	var e runEffects
	for _, s := range stmts {
		e.see(s)
	}
	return e
}

// DDL may sit in a transaction the relist cannot see into (it reads
// through the pool), so the COMMIT run after it relists again — once: a
// later COMMIT, with no DDL since, does not. A ROLLBACK does not clear the
// mark, nor does a COMMIT on another connection.
func TestCommitRelistsAfterDDL(t *testing.T) {
	w := newTestWorkspace(t)
	relists := func(stmts ...string) bool {
		t.Helper()
		w.mu.Lock()
		j := w.relistAfterRunLocked(demo, relistEffects(stmts...))
		w.mu.Unlock()
		if j != nil {
			j() // lands, so the next relist is not refused as mid-connect
		}
		return j != nil
	}
	for i, step := range []struct {
		stmts []string
		want  bool
	}{
		{[]string{"BEGIN"}, false},
		{[]string{"CREATE TABLE tx_pets (id INTEGER)"}, true},
		{[]string{"INSERT INTO tx_pets VALUES (1)"}, false},
		{[]string{"COMMIT"}, true},
		{[]string{"COMMIT"}, false}, // nothing since
		// a run that commits its own DDL leaves nothing open …
		{[]string{"BEGIN", "CREATE TABLE tx_a (id INTEGER)", "COMMIT"}, true},
		{[]string{"COMMIT"}, false},
		// … and one that commits before its DDL does
		{[]string{"COMMIT", "CREATE TABLE tx_b (id INTEGER)"}, true},
		{[]string{"END"}, true},
		{[]string{"DROP TABLE tx_b"}, true},
		{[]string{"ROLLBACK"}, false},
		{[]string{"COMMIT"}, true}, // the mark outlived the ROLLBACK
	} {
		if got := relists(step.stmts...); got != step.want {
			t.Errorf("step %d %v: relist %v, want %v", i, step.stmts, got, step.want)
		}
	}

	w.mu.Lock()
	w.ddlSinceCommit = "elsewhere"
	w.mu.Unlock()
	if relists("COMMIT") {
		t.Error("a COMMIT on demo relisted for DDL run on another connection")
	}
}

// No relist when the sidebar is not showing the run's connection's tables,
// nor mid-connect: that connect's read replaces the list anyway, and must
// not be canceled by a relist.
func TestRelistGates(t *testing.T) {
	w := newTestWorkspace(t)
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.relistLocked("elsewhere") != nil {
		t.Error("relisted for a connection the sidebar is not on")
	}
	w.connCancel = func() {}
	if w.relistLocked(demo) != nil {
		t.Error("relisted mid-connect")
	}
	w.connCancel = nil
	cat := w.catalog
	w.catalog = nil
	if w.relistLocked(demo) != nil {
		t.Error("relisted a sidebar with no list")
	}
	w.catalog = cat
}

// A re-read started while a schema pick is still loading asks for that
// pick: the re-read cancels the pick's load, and re-reading the schema
// listed now would undo the user's pick.
func TestRefreshPickHonoursAPickInFlight(t *testing.T) {
	w := newTestWorkspace(t)
	w.mu.Lock()
	defer w.mu.Unlock()
	w.schema, w.schemas = "a", []db.SchemaInfo{{Name: "a"}, {Name: "b"}}
	w.schemaCancel, w.schemaPick = func() {}, SchemaPick{Name: "b"}
	if got := w.refreshPickLocked(); got != (SchemaPick{Name: "b"}) {
		t.Errorf("pick = %+v, want the one loading", got)
	}
	w.schemaCancel = nil
	if got := w.refreshPickLocked(); got != (SchemaPick{Name: "a"}) {
		t.Errorf("pick = %+v, want the one listed once nothing is loading", got)
	}
}

// A script relists the sidebar when it ran a catalog-changing statement on
// the connection it started on — through S, which notes each one — and not
// otherwise: its recount (a script is taken to have written) is all.
func TestScriptRelistsAfterItsDDL(t *testing.T) {
	w := newTestWorkspace(t)
	script := func(name, body string) *RunDone {
		t.Helper()
		path := filepath.Join(t.TempDir(), name)
		src := "//go:build ignore\n\npackage main\n\nimport \"github.com/rohanthewiz/dbc/sdb\"\n\n" +
			"func Run(s *sdb.S) error {\n" + body + "\n}\n"
		if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		st, err := w.RunScript(path)
		if err != nil {
			t.Fatal(err)
		}
		ev := st.Job().(*RunDone)
		if ev.Err != nil {
			t.Fatal(ev.Err)
		}
		return ev
	}

	ev := script("reads.go", `_, err := s.Query("demo-sqlite", "SELECT 1"); return err`)
	if ev.Relist != nil || !ev.Wrote {
		t.Errorf("a reading script: %+v; want a recount only", ev)
	}
	ev = script("creates.go", `_, err := s.Exec("demo-sqlite", "CREATE TABLE script_pets (id INTEGER)"); return err`)
	if ev.Relist == nil {
		t.Fatalf("a script that ran a CREATE: %+v; want a Relist", ev)
	}
	ev.Relist()
	if !hasTable(w, "script_pets") {
		t.Error("the script's table is not listed after the relist")
	}
}

// A plan sent to the chat (SharePlan) goes with every question, framed with
// its own statement when the caret is elsewhere — the gap an unshared plan
// has, which goes only while the caret is on the statement it explains.
// Sharing needs a plan; unsharing restores the caret rule.
func TestSharedPlanGoesWithEveryQuestion(t *testing.T) {
	w := newTestWorkspace(t)
	if err := w.SharePlan(true); err == nil {
		t.Fatal("sharing with no plan should be refused")
	}
	const q = "SELECT name FROM cats WHERE age > 3"
	st, err := w.Explain(q, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if ev := st.Job().(*ExplainDone); ev.Err != nil {
		t.Fatal(ev.Err)
	}

	// unshared: the caret's statement decides
	if ctx, _ := w.ChatContext("", Editor{Text: q}); ctx.Plan == "" || ctx.PlanShared || ctx.PlanFrom != "" {
		t.Errorf("caret on the explained statement: plan %q shared %v from %q", ctx.Plan, ctx.PlanShared, ctx.PlanFrom)
	}
	if ctx, _ := w.ChatContext("", Editor{Text: "SELECT 1"}); ctx.Plan != "" {
		t.Error("an unshared plan should not go with another statement's question")
	}

	if err := w.SharePlan(true); err != nil || !w.PlanShared() {
		t.Fatalf("share: %v, shared %v", err, w.PlanShared())
	}
	ctx, _ := w.ChatContext("", Editor{Text: "SELECT 1"})
	if ctx.Plan == "" || !ctx.PlanShared || ctx.PlanFrom != q {
		t.Errorf("shared, caret elsewhere: plan %q shared %v from %q", ctx.Plan, ctx.PlanShared, ctx.PlanFrom)
	}
	ctx, _ = w.ChatContext("", Editor{Text: q})
	if !ctx.PlanShared || ctx.PlanFrom != "" {
		t.Errorf("shared, caret on it: shared %v from %q (want no from)", ctx.PlanShared, ctx.PlanFrom)
	}
	// from a script tab too, with its statement: the source is Go
	ctx, _ = w.ScriptChatContext("", "x.go", "package main")
	if ctx.Plan == "" || ctx.PlanFrom != q {
		t.Errorf("script tab: plan %q from %q", ctx.Plan, ctx.PlanFrom)
	}

	// the slot is shared: the next explain's plan goes in its place
	const q2 = "SELECT id FROM cats"
	st, _ = w.Explain(q2, "", false)
	st.Job()
	if ctx, _ = w.ChatContext("", Editor{Text: "SELECT 1"}); ctx.PlanFrom != q2 || !w.PlanShared() {
		t.Errorf("after explaining again: from %q, shared %v", ctx.PlanFrom, w.PlanShared())
	}

	if err := w.SharePlan(false); err != nil || w.PlanShared() {
		t.Fatalf("unshare: %v, shared %v", err, w.PlanShared())
	}
	if ctx, _ = w.ChatContext("", Editor{Text: "SELECT 1"}); ctx.Plan != "" {
		t.Error("unshared, the plan should not go with another statement's question")
	}
	if ctx, _ = w.ScriptChatContext("", "x.go", "package main"); ctx.Plan != "" {
		t.Error("unshared, a script tab gets no plan")
	}
}

// A plan detected in a typed EXPLAIN's result goes with a question about
// that EXPLAIN, and a shared one is framed with its statement (the plan's
// own, or — for a detected plan with none — the EXPLAIN that was run).
func TestTypedExplainPlanGoesToTheChat(t *testing.T) {
	w := newTestWorkspace(t)
	const q = "EXPLAIN QUERY PLAN SELECT * FROM cats WHERE age > 3"
	run(t, w, q)
	if ctx, _ := w.ChatContext("", Editor{Text: q}); ctx.Plan == "" {
		t.Error("the typed EXPLAIN's plan should go with a question about it")
	}
	if err := w.SharePlan(true); err != nil {
		t.Fatal(err)
	}
	if ctx, _ := w.ChatContext("", Editor{Text: "SELECT 1"}); !strings.Contains(ctx.PlanFrom, "SELECT * FROM cats WHERE age > 3") {
		t.Errorf("shared: from %q, want the explained statement", ctx.PlanFrom)
	}
}

// The sidebar's folds: Tables open, Views and Routines folded as a
// workspace starts — and nothing read for the routines until theirs opens.
// Opening Tables or Views makes no Job (they are the catalog's); a view's
// DDL is read by name, and a table or a name not listed is refused.
func TestSectionsAndViewDDL(t *testing.T) {
	w := newTestWorkspace(t)
	if !w.SectionOpen(SectionTables) || w.SectionOpen(SectionViews) || w.SectionOpen(SectionRoutines) {
		t.Fatal("a workspace should start with Tables open and the rest folded")
	}
	if w.Routines() != nil {
		t.Errorf("routines read before they were asked for: %+v", w.Routines())
	}
	if j := w.OpenSection(SectionViews, true); j != nil || !w.SectionOpen(SectionViews) {
		t.Errorf("views: job %v, open %v", j != nil, w.SectionOpen(SectionViews))
	}
	if j := w.OpenSection(SectionTables, false); j != nil || w.SectionOpen(SectionTables) {
		t.Errorf("tables: job %v, open %v", j != nil, w.SectionOpen(SectionTables))
	}
	if s, ok := ParseSection(" Routines "); !ok || s != SectionRoutines {
		t.Errorf("ParseSection: %q %v", s, ok)
	}
	if _, ok := ParseSection("indexes"); ok {
		t.Error("ParseSection took an unknown word")
	}

	run(t, w, "CREATE VIEW old_cats AS SELECT * FROM cats WHERE age > 5")
	if ev := landed(w.Connect(w.Active())); ev.Err != nil {
		t.Fatal(ev.Err)
	}
	st, err := w.ViewDDL(db.TableRef{Schema: "main", Name: "old_cats", View: true})
	if err != nil {
		t.Fatal(err)
	}
	ev := st.Job().(*ViewDDL)
	if ev.Err != nil || ev.DDL != "CREATE VIEW old_cats AS SELECT * FROM cats WHERE age > 5;" {
		t.Errorf("view ddl %q, %v", ev.DDL, ev.Err)
	}
	_, err = w.ViewDDL(db.TableRef{Schema: "main", Name: "cats"})
	refusal(t, err, Invalid)
	_, err = w.ViewDDL(db.TableRef{Schema: "main", Name: "nope"})
	refusal(t, err, Invalid)
}

// A stop is reported as stopped, not failed, and says what it cost the
// session (N-271): nothing, the whole session (MySQL; or Postgres once its
// cancel grace ran out), or — Postgres keeping the session — the open
// transaction, which the stop aborted and which now needs a ROLLBACK.
func TestStopNotesSayWhatTheSessionKept(t *testing.T) {
	stop := fmt.Errorf("%w: %w", db.ErrCanceled, context.Canceled)
	cases := []struct {
		name          string
		err           error
		lost, aborted bool
	}{
		{"plain stop", stop, false, false},
		{"session lost", fmt.Errorf("%w: %w", db.ErrSessionLost, stop), true, false},
		{"transaction aborted", fmt.Errorf("%w: %w", db.ErrTxAborted, stop), false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w, set := &Workspace{}, &resultSet{}
			var notes []Note
			var status string
			w.failedLocked(set, c.err, "query", 1500*time.Millisecond, &notes, &status)
			if status != "stopped after 1.5s" || set.lastErr != "" {
				t.Errorf("status %q, lastErr %q: a stop is not a failure", status, set.lastErr)
			}
			if got := hasNote(notes, Warn, "the session was lost"); got != c.lost {
				t.Errorf("session-lost note = %v, want %v: %+v", got, c.lost, notes)
			}
			if got := hasNote(notes, Warn, "the open transaction was aborted with it — every statement fails until ROLLBACK"); got != c.aborted {
				t.Errorf("aborted note = %v, want %v: %+v", got, c.aborted, notes)
			}
		})
	}
}

// statusErr is the first line of the error's text, clipped (N-291).
func TestStatusErr(t *testing.T) {
	long := strings.Repeat("x", statusErrMax+40)
	for _, c := range []struct{ in, want string }{
		{"near \"selec\": syntax error", "near \"selec\": syntax error"},
		{"ERROR: boom (SQLSTATE 42000) — DETAIL: a\nCONTEXT: b", "ERROR: boom (SQLSTATE 42000) — DETAIL: a …"},
		{"  padded  ", "padded"},
		{long, strings.Repeat("x", statusErrMax-1) + "…"},
	} {
		if got := statusErr(errors.New(c.in)); got != c.want {
			t.Errorf("statusErr(%.40q) = %q, want %q", c.in, got, c.want)
		}
	}
	// serr's fields stay out: the error's own text is all the line says
	if got := statusErr(serr.Wrap(errors.New("no such table: t"), "conn", "lite")); got != "no such table: t" {
		t.Errorf("serr: %q", got)
	}
}

// The note on a counting that left tables without a number counts the
// tables asked for, never the views (which are not counted), nor tables
// a merged cache holds from another schema (N-283).
func TestUncounted(t *testing.T) {
	a, b, v := db.TableRef{Name: "a"}, db.TableRef{Name: "b"}, db.TableRef{Name: "v", View: true}
	counts := map[db.TableRef]db.RowCount{a: {N: 1}, {Name: "other"}: {N: 2}}
	if n := uncounted([]db.TableRef{a, b, v}, counts); n != 1 {
		t.Errorf("uncounted = %d, want 1 (b)", n)
	}
	if n := countable([]db.TableRef{a, b, v}); n != 2 {
		t.Errorf("countable = %d, want 2", n)
	}
}
