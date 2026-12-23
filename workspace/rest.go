package workspace

import (
	"bufio"
	"fmt"
	"slices"
	"time"

	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/model"
)

// The rest of a cut result (N-363).
//
// A result cut at max_rows says so (export/cut.go). These are the ways on from
// there, offered beside that notice by both UIs:
//
//	            ┌─ fetch 10,000 ─┐  FetchRest: the tab's statement run again under
//	cut result ─┼─ fetch all     ├─ another cap (db.CapRows), into its own tab,
//	            │                ┘  as a rerun is
//	            └─ export all ───── ExportRest: run again with no cap, each row
//	                                written to the file as it is read
//
// All three RUN THE STATEMENT AGAIN: the first read was stopped on the server
// at the cut, so there is no cursor to go on from. The rows are therefore the
// ones there now, and a statement is only offered this when it is a plain read
// (db.IsRead); a write's rows are never asked for twice.

const (
	// fetchStep is the first bigger cap offered; the ones after it are ten
	// times the one before (nextFetch).
	fetchStep = 10_000
	// MaxFetch is the most rows "fetch all" brings into a result tab. A held
	// row costs hundreds of bytes in dbc's memory (N-332 measured about 700
	// for six columns), and "all" of a log table can be a hundred million of
	// them, which would take dbc down with every tab's work. Past it the
	// result still says that it is cut, and an export has no such limit. It is
	// also what a page can scroll: at 22 px a row, browsers stop laying out an
	// element somewhere past 800,000 rows.
	MaxFetch = 500_000
)

// Rest is what can be asked for past the cut of a result on screen.
type Rest struct {
	// Next is the next cap to fetch under (10,000, then 100,000), and All the
	// last one, MaxFetch. Next is 0 when no step is left before All, and both
	// are when the result already holds as many rows as a tab is given.
	Next int
	All  int
	// Why is the reason that nothing can be asked for, "" when it can.
	Why string
}

// Whole is what is said of asking for the rest of a result that has none.
const Whole = "the result has every row"

// ResultRest says what can be asked for past the cut of the result on screen,
// and whether it is cut at all.
func (w *Workspace) ResultRest() (r Rest, cut bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	s := w.activeSetLocked()
	if s == nil || s.cur < 0 || s.cur >= len(s.tabs) {
		return Rest{Why: Whole}, false
	}
	t := s.tabs[s.cur]
	if t.res == nil || t.res.IsExec || !t.res.Truncated {
		return Rest{Why: Whole}, false
	}
	return w.restLocked(t), true
}

// restLocked is ResultRest for a tab holding a cut result. The caller holds mu.
func (w *Workspace) restLocked(t *resultTab) Rest {
	switch {
	case t.stmt == "":
		// a script's s.Show, or a pipeline's preview: what was cut is not a
		// statement of the user's that dbc could run again
		return Rest{Why: "no statement of its own to run again"}
	case !db.IsRead(t.stmt, w.dialectLocked()):
		return Rest{Why: "its statement may change data, so it is not run again for more rows"}
	}
	n := len(t.res.Rows)
	if n >= MaxFetch {
		return Rest{}
	}
	return Rest{Next: nextFetch(n), All: MaxFetch}
}

// nextFetch is the cap to offer after a result of n rows: the first of 10,000
// and 100,000 past it, or 0 when only MaxFetch is left.
func nextFetch(n int) int {
	for step := fetchStep; step < MaxFetch; step *= 10 {
		if step > n {
			return step
		}
	}
	return 0
}

// RestRow is one row of the "Get more" menu, the same in both UIs. Its ID is
// also the command that gives it from the palette (commands).
type RestRow struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Why   string `json:"why,omitempty"` // it can't be had, and why
}

// The rows' ids.
const (
	FetchMore = "fetch-more"
	FetchAll  = "fetch-all"
	ExportAll = "export-all"
)

// Rows are the menu's rows. A row that can't be had stays and says why, as
// every menu row of dbc's does; only a step that would be the same as "all"
// is left out.
func (r Rest) Rows() []RestRow {
	why := r.Why
	if why == "" && r.All == 0 {
		why = "a result tab holds up to " + export.Count(MaxFetch) + " rows"
	}
	var rows []RestRow
	if r.Next > 0 || why != "" {
		label := "Fetch more rows"
		if r.Next > 0 {
			label = "Fetch " + export.Count(r.Next) + " rows"
		}
		rows = append(rows, RestRow{ID: FetchMore, Label: label, Why: why})
	}
	return append(rows,
		RestRow{ID: FetchAll, Label: "Fetch all rows, up to " + export.Count(MaxFetch), Why: why},
		RestRow{ID: ExportAll, Label: "Export all rows to a file…", Why: r.Why})
}

// restTabLocked is result tab id when its result is cut and the rest can be
// asked for, or a refusal that says why not. The caller holds mu.
func (w *Workspace) restTabLocked(id int) (*resultTab, Rest, error) {
	s, i, err := w.tabLocked(id)
	if err != nil {
		return nil, Rest{}, err
	}
	t := s.tabs[i]
	if t.res == nil || t.res.IsExec || !t.res.Truncated {
		return nil, Rest{}, refuse(Invalid, Info, "nothing more to get: %s", Whole)
	}
	r := w.restLocked(t)
	if r.Why != "" {
		return nil, r, refuse(Invalid, Warn, "can't get the rest of this result: %s", r.Why)
	}
	return t, r, nil
}

// FetchRest runs the statement of result tab id again under a bigger cap than
// max_rows: the next step (Rest.Next), or MaxFetch when all is set or no step
// is left before it. It lands
// the result in that tab as a rerun does: its pin, name, sort and hidden
// columns stay. The cap stays with the tab too, so that a rerun of it later
// does not take the rows away again; another statement run into the tab is
// back under max_rows.
func (w *Workspace) FetchRest(id int, all bool) (Start, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	t, r, err := w.restTabLocked(id)
	if err != nil {
		return Start{}, err
	}
	if r.All == 0 {
		return Start{}, refuse(Invalid, Warn, "a result tab holds up to %s rows — export all of them to a file instead", export.Count(MaxFetch))
	}
	tag, rows := "fetch of all rows", r.All
	if !all && r.Next > 0 {
		tag, rows = "fetch of "+export.Count(r.Next)+" rows", r.Next
	}
	return w.runLocked([]string{t.stmt}, tag, runHow{again: t, rows: rows, vals: []stmtValues{t.vals}})
}

// Saved is the file a run wrote its rows to (ExportRest).
type Saved struct {
	Path   string
	Name   string // what the messages call it: Path, or RestFile.Name
	Format export.Format
	Rows   int
}

// RestFile is the file ExportRest is to write.
type RestFile struct {
	// Format must be one written a row at a time (export.StreamsRows).
	Format export.Format
	Path   string
	// Name is what the messages call the file, Path when empty: dbc web
	// writes one of its own and hands it to the browser under this name.
	Name string
	// View is the columns to write, in order, as indexes into the result on
	// screen, so that hidden ones stay out as they do from every other
	// export; nil is all of them.
	View []int
}

// ExportRest runs result tab id's statement again, with no row cap, and writes
// each row to a file as the driver reads it: a table of any size takes the
// memory of one row. It is a run like any other, so Stop ends it, and it lands
// nothing (RunDone.Bare): the grid keeps the rows it has. A stop or a failure
// leaves the file as it was (export.File).
//
// The rows come in the statement's own order: a sort made in the grid would
// need them all in memory first.
//
// The file is opened before the run starts, so a path that cannot be written
// is refused here, while a UI's dialog is still open to correct it.
func (w *Workspace) ExportRest(id int, to RestFile) (Start, error) {
	f, name := to.Format, to.Name
	if name == "" {
		name = to.Path
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	t, _, err := w.restTabLocked(id)
	if err != nil {
		return Start{}, err
	}
	if !export.StreamsRows(f) {
		return Start{}, refuse(Invalid, Warn, "every row can be exported as csv, tsv or json: %s needs them all in memory first", f)
	}
	if w.busy { // before the file is made: beginRunLocked would refuse after
		return Start{}, refuse(Busy, Warn, "busy — %s is still running (Ctrl+K stops it)", w.runTag)
	}
	out, err := export.Create(to.Path)
	if err != nil {
		return Start{}, err
	}
	const tag = "export of all rows"
	ctx, err := w.beginRunLocked(tag)
	if err != nil {
		out.Abort()
		return Start{}, err
	}
	conn, gen, stmt := w.active, w.runGen, t.stmt
	dialect, opts := w.dialectLocked(), w.cfg.CSVOptions()
	bound, args := bindStmt(stmt, t.vals, dialect)
	was := slices.Clone(t.res.Columns)
	job := func() Event {
		bw := bufio.NewWriterSize(out, 64<<10)
		sink := &viewSink{RowStream: export.NewRowStream(bw, f, opts), was: was, view: to.View}
		_, notices, err := w.runOnSession(db.StreamRows(db.CapRows(ctx, 0), sink), conn, bound.SQL, args...)
		if werr := sink.Err(); werr != nil {
			err = werr // a full disk stopped it: the statement only echoes that
		}
		if err == nil {
			err = sink.End()
		}
		if err == nil {
			err = bw.Flush()
		}
		if err == nil {
			err = out.Commit()
		} else {
			out.Abort()
		}
		ev := &RunDone{Tag: tag, Conn: conn, Stmts: []string{stmt}, Err: err, Bare: true, Notes: noticeNotes(notices)}
		if err == nil {
			if sink.altered {
				ev.Notes = append(ev.Notes, notef(Warn, "the columns have changed since the result on screen — every one of them is in the file"))
			}
			ev.Saved = &Saved{Path: to.Path, Name: name, Format: f, Rows: sink.rows()}
		}
		w.landRun(ev, gen, runEffects{d: dialect}, nil, 0)
		return ev
	}
	return Start{Tag: tag, Gen: gen, Job: job,
		Notes: []Note{notef(Info, "running %s on %s as %s, to %s — %s", tag, conn, f, name, Preview(stmt)+withValues(t.vals))}}, nil
}

// savedNote closes an ExportRest in the log, and is its status.
func savedNote(ev *RunDone) string {
	return fmt.Sprintf("exported %s as %s to %s in %s", model.CountRows(ev.Saved.Rows), ev.Saved.Format, ev.Saved.Name,
		ev.Elapsed.Round(time.Millisecond))
}

// viewSink is a RowStream that writes the columns of a view only.
type viewSink struct {
	*export.RowStream
	was  []string // the columns view was made of
	view []int
	// altered: the statement came back with other columns than was, so view
	// says nothing about them and every column is written
	altered bool
	disp    []string // the row being written, reused
	raw     []any
}

func (s *viewSink) Set(cols []string) error {
	if !slices.Equal(cols, s.was) {
		s.altered, s.view = s.view != nil, nil
	}
	if s.view == nil {
		return s.RowStream.Set(cols)
	}
	out := make([]string, 0, len(s.view))
	for _, c := range s.view {
		if c >= 0 && c < len(cols) {
			out = append(out, cols[c])
		}
	}
	return s.RowStream.Set(out)
}

func (s *viewSink) Row(disp []string, raw []any) error {
	if s.view == nil {
		return s.RowStream.Row(disp, raw)
	}
	s.disp, s.raw = s.disp[:0], s.raw[:0]
	for _, c := range s.view {
		if c >= 0 && c < len(disp) {
			s.disp, s.raw = append(s.disp, disp[c]), append(s.raw, raw[c])
		}
	}
	return s.RowStream.Row(s.disp, s.raw)
}

func (s *viewSink) rows() (n int) {
	for _, c := range s.Counts {
		n += c
	}
	return n
}
