package workspace

import (
	"errors"
	"path/filepath"
	"time"

	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/errtext"
	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/userdata"
)

// The history's side of a run (N-372). A statement is recorded before it runs,
// since the one worth recalling is very often the one that failed, or took dbc
// down with it; how it ended follows when it has:
//
//	runStmts ─► record each ─► ids ─► the job ─► histRun.ended, one by one
//	                             │                      │
//	                             └─ refused: "not run"  └─ close: one write

// histRun gathers how the statements of a run ended, for their entries. The
// zero one, for a run that is in no history (a rerun, the app's own queries),
// gathers nothing.
type histRun struct {
	ids  []userdata.EntryID // by statement
	done []userdata.Finished
}

// ended notes statement i, which began at from.
func (h *histRun) ended(i int, from time.Time, res *model.Result, err error) {
	if i >= len(h.ids) {
		return
	}
	r := userdata.HistoryResult{State: userdata.RanOK, Took: time.Since(from)}
	switch {
	case errors.Is(err, db.ErrCanceled):
		r.State = userdata.RanStopped
	case err != nil:
		r.State, r.Err = userdata.RanFailed, errtext.Cause(err)
	case res != nil && res.IsExec:
		r.Rows, r.Exec = res.Affected, true
	case res != nil:
		r.Rows, r.Cut = int64(len(res.Rows)), res.Truncated
	}
	h.done = append(h.done, userdata.Finished{ID: h.ids[i], Ran: from, Result: r})
}

// close writes them, and that the statements after the last of them did not
// run. A file that cannot be written has been told of already (record).
func (h *histRun) close(to *userdata.History) {
	for _, id := range h.ids[min(len(h.done), len(h.ids)):] {
		h.done = append(h.done, userdata.Finished{ID: id, Ran: id.At, Result: userdata.HistoryResult{State: userdata.NotRun}})
	}
	if len(h.done) > 0 {
		_ = to.Finish(h.done...)
	}
}

// HowItEnded is an entry's last run in a few words, with its mark: "✓ 1,234 rows
// in 12ms", "✖ failed after 3ms"; "" when that is not known.
func HowItEnded(e userdata.Entry) (string, Level) {
	r := e.Result
	if r == nil {
		return "", Muted
	}
	took := r.Took.Round(time.Microsecond)
	if took > 10*time.Millisecond {
		took = took.Round(time.Millisecond)
	}
	n := export.Count(int(r.Rows))
	switch {
	case r.State == userdata.RanFailed:
		return "✖ failed after " + took.String(), Err
	case r.State == userdata.RanStopped:
		return "■ stopped after " + took.String(), Warn
	case r.State != userdata.RanOK:
		return "– " + r.State, Muted
	case r.Exec:
		return "✓ " + n + " affected in " + took.String(), Ok
	case r.Cut:
		n += "+"
	}
	return "✓ " + n + " " + model.RowWord(r.Rows) + " in " + took.String(), Ok
}

// HistoryDB is the active connection's database as a user names it, for the
// history's "this database": the file's name on SQLite and bytdb, where the
// history's key has a hash of its whole path after it (HistoryKey).
func (w *Workspace) HistoryDB() string {
	cc, ok := w.cfg.ConnByName(w.Active())
	if !ok {
		return ""
	}
	t := db.ConsoleTarget(cc)
	if filepath.IsAbs(t.Database) {
		return filepath.Base(t.Database)
	}
	return t.Database
}

// RunAgain runs a history entry's statement on the active connection, with the
// values it had, into a result tab of its own: what is on screen is often what
// it is to be compared with. It asks what a run from the editor asks, but for
// the values.
//
// It runs where it ran before or not at all. The history lists every database's
// statements, and one of another's is a key press away from this one.
func (w *Workspace) RunAgain(id userdata.EntryID, ans Answers) (Start, error) {
	e, ok := w.hist.Find(id)
	if !ok {
		return Start{}, refuse(Invalid, Warn, "that statement is no longer in the history")
	}
	active := w.Active()
	here := e.DB == w.dbKey(active)
	if e.DB == "" { // from before it was kept: the connection is all there is
		here = e.Conn == active
	}
	if active != "" && !here {
		return Start{}, refuse(Invalid, Warn, "it ran on %s and this is %s — connect there to run it again, or insert it here", e.Conn, active)
	}
	if !e.Whole() {
		return Start{}, refuse(Invalid, Warn, "the history has only the start of that statement — it was too long to keep")
	}
	d := w.Dialect()
	stmts := []string{e.SQL}
	if ans.Values == nil {
		ans.Values = e.Values
	}
	var vals []stmtValues
	if w.canRun() {
		var form *ParamAsk
		// an entry from before values were kept has none
		if vals, form = w.valuesFor(Editor{}, stmts, d, ans, "Run"); form != nil {
			return Start{}, form.refusal()
		}
	}
	if a := w.askFor(stmts, vals, ans.OK); a != nil {
		return Start{}, a.refusal()
	}
	return w.runStmts(stmts, "query", runHow{fresh: true, vals: vals})
}
