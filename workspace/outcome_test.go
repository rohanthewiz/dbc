package workspace

import (
	"net"
	"strings"
	"testing"
	"time"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/errtext"
)

// A failed run leaves the result before it on screen, and says that it is
// not the run's (N-347).
func TestFailureLeavesTheGridBehind(t *testing.T) {
	w := newTestWorkspace(t)
	if ev := run(t, w, "SELEC 1"); ev.Err == nil {
		t.Fatal("setup: the run should have failed")
	}
	if f := w.Failure(); f == nil || f.Behind || !strings.Contains(f.Line(), "query failed after") || !strings.Contains(f.Text, "syntax error") {
		t.Fatalf("a failure with no result on screen = %+v", f)
	}

	run(t, w, "SELECT id FROM cats")
	if f := w.Failure(); f != nil {
		t.Fatalf("a good run left the failure up: %+v", f)
	}
	before := w.LastResult()
	run(t, w, "SELECT nope FROM cats")
	if f := w.Failure(); f == nil || !f.Behind || f.Stopped {
		t.Fatalf("failure = %+v, want one the grid is behind", f)
	}
	if w.LastResult() != before {
		t.Error("the failed run took the previous result away")
	}

	// a tab picked by hand is not mistaken for the run's
	tabs, _ := w.ResultTabs()
	if err := w.ShowResultTab(tabs[0].ID); err != nil || w.Failure() != nil {
		t.Errorf("picking a tab: %v, failure %+v", err, w.Failure())
	}
	run(t, w, "SELECT nope FROM cats")
	w.DismissFailure()
	if w.Failure() != nil {
		t.Error("dismissed, it is still up")
	}
	// closing the tab it was about takes it down too
	run(t, w, "SELECT nope FROM cats")
	if err := w.CloseResultTab(tabs[0].ID); err != nil || w.Failure() != nil {
		t.Errorf("closing the tab: %v, failure %+v", err, w.Failure())
	}
}

// Rows the run landed before it failed are its own: the error is shown over
// them, and they are not called the previous result.
func TestFailureAfterLandingRows(t *testing.T) {
	w := newTestWorkspace(t)
	run(t, w, "SELECT name FROM cats")
	st, err := w.RunStmts([]string{"SELECT id FROM cats", "SELECT nope FROM cats"}, "all 2 statements")
	if err != nil {
		t.Fatal(err)
	}
	ev := st.Job().(*RunDone)
	if ev.Err == nil || ev.Result == nil {
		t.Fatalf("setup: err %v, result %v", ev.Err, ev.Result)
	}
	if f := w.Failure(); f == nil || f.Behind {
		t.Errorf("failure = %+v, want one with the grid not behind", f)
	}
}

// A failed EXPLAIN never had the grid to replace.
func TestFailedExplainLeavesNoNote(t *testing.T) {
	w := newTestWorkspace(t)
	run(t, w, "SELECT id FROM cats")
	st, err := w.Explain("SELECT nope FROM cats", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if ev := st.Job().(*ExplainDone); ev.Err == nil {
		t.Fatal("setup: the explain should have failed")
	}
	if f := w.Failure(); f != nil {
		t.Errorf("failure = %+v", f)
	}
}

// While a run is going the result on screen is behind it, unless the user
// went and picked one; a stop leaves it behind.
func TestPendingAndStopped(t *testing.T) {
	w := newTestWorkspace(t)
	if _, _, _, ok := w.Pending(); ok {
		t.Error("pending while idle")
	}
	run(t, w, "SELECT id FROM cats")
	slow := "WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n) SELECT count(*) FROM n"
	st, err := w.RunStmts([]string{slow}, "query")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan Event, 1)
	go func() { done <- st.Job() }()
	if status, _, behind, ok := w.Pending(); !ok || !behind || !strings.HasPrefix(status, "query ") {
		t.Errorf("pending = %q, behind %v, %v", status, behind, ok)
	}
	tabs, _ := w.ResultTabs()
	if err = w.ShowResultTab(tabs[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, _, behind, _ := w.Pending(); behind {
		t.Error("a result picked during the run is still called behind")
	}
	time.Sleep(50 * time.Millisecond) // let the statement reach the engine
	w.Cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the stopped run never landed")
	}
	if f := w.Failure(); f == nil || !f.Stopped || !f.Behind || !strings.HasPrefix(f.Line(), "query stopped after") {
		t.Errorf("after the stop: %+v", f)
	}
}

// A connect that fails says so in the status bar (N-347).
func TestFailedConnectStatus(t *testing.T) {
	w := newTestWorkspace(t)
	w.cfg.Connections = append(w.cfg.Connections, w.cfg.Connections[0])
	bad := &w.cfg.Connections[len(w.cfg.Connections)-1]
	bad.Name, bad.DSN = "down", "file:/no/such/dir/x.db?mode=ro"
	ev := w.Connect("down").Job().(*Connected)
	if ev.Err == nil || !strings.HasPrefix(ev.Status, "error: connect to down failed: ") || strings.Contains(ev.Status, "location[") {
		t.Errorf("err %v, status %q", ev.Err, ev.Status)
	}
	if w.Active() != demo {
		t.Errorf("active = %q", w.Active())
	}
}

// The log says an error in plain words: no call locations, unless
// DBC_LOG_ERRORS asks for them, and a Postgres server that is down once
// (N-348). The status bar's one line has the reason.
func TestLoggedErrorsArePlain(t *testing.T) {
	w := newTestWorkspace(t)
	lastErr := func(notes []Note) string {
		t.Helper()
		for i := len(notes) - 1; i >= 0; i-- {
			if notes[i].Level == Err {
				return notes[i].Text
			}
		}
		t.Fatalf("no error in %v", notes)
		return ""
	}
	t.Setenv(errtext.LogErrorsEnv, "")
	ev := run(t, w, "SELECT nope FROM cats")
	if got, want := lastErr(ev.Notes), "SQL logic error: no such column: nope (1) [conn="+demo+"]"; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
	t.Setenv(errtext.LogErrorsEnv, "1")
	if ev = run(t, w, "SELECT nope FROM cats"); !strings.Contains(lastErr(ev.Notes), "location[") {
		t.Errorf("with %s=1 the log = %q", errtext.LogErrorsEnv, lastErr(ev.Notes))
	}
	if strings.Contains(w.LastErr(), "location[") {
		t.Errorf("the assistant is handed call locations: %q", w.LastErr())
	}

	// a port nothing listens on: one held and let go by this test
	t.Setenv(errtext.LogErrorsEnv, "")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	w.cfg.Connections = append(w.cfg.Connections, config.Connection{Name: "pgdown", Driver: "postgres", DSN: "postgres://u:s3cret@" + addr + "/x"})
	cev := w.Connect("pgdown").Job().(*Connected)
	got := lastErr(cev.Notes)
	if strings.Count(got, addr) != 1 || !strings.Contains(got, "refused") || strings.ContainsAny(got, "\n\t") || strings.Contains(got, "s3cret") {
		t.Errorf("the log of a dead server = %q, want its address once, on one line", got)
	}
	if !strings.Contains(cev.Status, "refused") {
		t.Errorf("status = %q, want the reason in it", cev.Status)
	}
}
