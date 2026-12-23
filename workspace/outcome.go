package workspace

import (
	"errors"
	"time"

	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/errtext"
)

// What the results pane says ABOVE its grid (N-347, N-353).
//
// The grid keeps the last good result while a run is going and after one
// that failed, which is right — a typo should not cost the rows being
// studied — but on its own it reads as the answer to what was just run. The
// status bar has the outcome, at the other end of the window. So the pane
// itself says when its rows are not the last run's:
//
//	run starts ─► Pending: "query 3.2s"   grid dimmed (Behind)
//	   ├─ rows land ───► nothing said     grid as ever
//	   ├─ it fails ────► Failure{Text}    grid dimmed: "previous result"
//	   └─ stopped ─────► Failure{Stopped} the same, as a warning
//
// Both UIs draw it from here, so they agree on when a grid is behind.
//
// A Failure stays until something better is on screen: the next run that
// lands, a result tab picked by hand (asked for, so not mistaken for the
// run's), or DismissFailure. It is kept per connection, in the result set,
// so it leaves and comes back with the rows it is about.
//
// An EXPLAIN is not part of this. Its outcome is a plan, which never
// replaces the grid's rows, so a failed one leaves nothing behind there.

// Failure is a run that failed, or was stopped, and what that means for the
// result on screen.
type Failure struct {
	Tag     string // the run's: "query", "statement 2/4", "script x.go"
	Text    string // the error in the engine's words, whole; "" when Stopped
	Stopped bool   // the user stopped it: not an error
	Took    time.Duration
	// Behind: the result on screen is from before this run. False when the
	// run landed rows of its own before it failed (the statements ahead of
	// the one that broke, a script's shows), or when there is no result.
	Behind bool
	// Spot is where in its statement the error is (errspot.go); nil when it
	// was stopped, and for a script.
	Spot *Spot
}

// Line is the failure in one line's words: "query failed after 12ms: no such
// table: cat", "query stopped after 3.2s". The text may still hold line
// breaks (a Postgres DETAIL): a UI wraps or cuts it.
func (f *Failure) Line() string {
	took := f.Took.Round(time.Millisecond).String()
	if f.Stopped {
		return f.Tag + " stopped after " + took
	}
	return f.Tag + " failed after " + took + ": " + f.Text
}

// Failure is what the active connection's last run failed with, while the
// results pane should say so; nil otherwise.
func (w *Workspace) Failure() *Failure {
	w.mu.Lock()
	defer w.mu.Unlock()
	if s := w.activeSetLocked(); s != nil && s.failure != nil {
		f := *s.failure // a copy: the set's own is the workspace's to change
		return &f
	}
	return nil
}

// DismissFailure takes the active connection's failure down: the user has
// read it, and wants the previous result back as it was.
func (w *Workspace) DismissFailure() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if s := w.activeSetLocked(); s != nil {
		s.failure = nil
	}
}

// Pending describes the run in flight for the results pane: its status line
// ("query 3.2s"), how long it has been going, and whether the result on
// screen is behind it. ok is false when nothing is running.
//
// Behind is false for an explain (see above), once a script's own result has
// landed, with no result to be behind, and once the user has picked a result
// tab during the run — looking back at an earlier result while a slow query
// runs is what keeping them is for, and a dimmed grid would get in the way.
func (w *Workspace) Pending() (status string, took time.Duration, behind, ok bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.busy {
		return "", 0, false, false
	}
	cur := w.curLocked()
	behind = w.runLands && !w.runLooked && w.showTab == nil && cur != nil && !cur.released
	return w.runningStatusLocked(), time.Since(w.runAt), behind, true
}

// failLocked records a run's failure in its connection's set. landed says
// the run put rows of its own on screen before it failed. The caller holds
// mu.
func (w *Workspace) failLocked(set *resultSet, err error, tag string, took time.Duration, landed bool) {
	cur := set.current()
	f := &Failure{Tag: tag, Took: took, Behind: !landed && cur != nil && !cur.released}
	if f.Stopped = errors.Is(err, db.ErrCanceled); !f.Stopped {
		f.Text = errtext.Cause(err)
	}
	set.failure = f
}
