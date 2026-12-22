// Package sdb is the API surface handed to Go scripts. A script is a plain
// Go file (package main) defining:
//
//	func Run(s *sdb.S) error
//
// It can query any configured connection, loop with parameters, push results
// into the results view, and export in any supported format.
package sdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/explain"
	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/sqlsplit"
	"github.com/rohanthewiz/serr"
)

// Result is the tabular result type scripts receive from Query.
type Result = model.Result

// Plan is an explained statement: its steps (Root, Nodes), what it cost or
// took, and dbc's findings about it (Insights). See package explain.
type Plan = explain.Plan

// PlanText shapes Plan.Text: width, the metric bars are sized by, color,
// and whether the findings are appended.
type PlanText = explain.TextOptions

// S is the session handle passed to a script's Run function.
type S struct {
	mgr   *db.Manager
	show  func(*model.Result)
	print func(string)
	ctx   context.Context
	// st is what the session shares with its views (ForFiles): the open
	// Readers and Writers and the catalog record. Behind a pointer so a
	// view is a plain copy of S that still adds to the run's own.
	st *shared
	// ddl is the DDL log switch (LogDDL). It is set by the host before Run
	// is called and never cleared, so it needs no lock: a script's own
	// goroutines all start after the write.
	ddl bool
	// paths is where script and pipeline names resolve (WithPaths).
	paths Paths
	// csv is the host's CSV options for s.Export to a file (WithCSV): the
	// config's csv_bom and csv_formula_guard.
	csv export.CSVOptions
	// jobs runs s.RunJob (WithJobs): the host's engine, or nil for
	// DefaultJobRunner.
	jobs JobRunner
}

// shared is a session's state that its views (ForFiles) add to as well.
type shared struct {
	// open tracks the run's Readers and Writers for Release (etl.go).
	open openSet
	// catalog is the connections the session ran a catalog-changing
	// statement on (sqlsplit.ChangesCatalog), for CatalogChanged. It is
	// kept whether or not the DDL log is on, and under its own lock: a
	// script may run statements from goroutines of its own.
	catMu   sync.Mutex
	catalog map[string]bool
}

// New builds a script session. show receives results pushed via Show;
// print receives Print output (results table / log pane in the TUI,
// stdout in headless mode).
func New(mgr *db.Manager, show func(*model.Result), print func(string)) *S {
	return &S{mgr: mgr, show: show, print: print, ctx: context.Background(), st: &shared{}}
}

// WithContext attaches a cancellation context to the session and returns it.
// The host — not the script — sets this: when the user stops a run, the query
// in flight is aborted and every later Query or Exec fails immediately, so a
// looping script unwinds through its own error handling.
func (s *S) WithContext(ctx context.Context) *S {
	if ctx != nil {
		s.ctx = ctx
	}
	return s
}

// LogDDL turns on the DDL log for the rest of the session: every data
// definition statement it runs (sqlsplit.IsDDL: CREATE, ALTER, DROP,
// TRUNCATE, RENAME, COMMENT, GRANT, REVOKE) is written to the script output,
// as Print does, the moment before it runs:
//
//	DDL warehouse: CREATE INDEX orders_user_idx ON orders (user_id)
//
// That covers a script's Query and Exec and what Copy and Writer run to
// ready a destination (a Create's CREATE TABLE, Truncate, a Writer's
// Setup). Statements a script runs through DB's raw handle are out of its
// sight.
//
// Logging before the statement, as Postgres's log_statement = 'ddl' does,
// rather than after it, puts a long CREATE INDEX or an ALTER stuck behind a
// lock in the log while it is still running. A Query or Exec that then
// fails adds a "DDL <conn> failed" line, since a script may carry on past
// the error; a failed Copy or Writer stops with an error naming the
// statement anyway.
//
// script.Run turns this on for every script, whichever UI runs it. The
// session's other host, dbc copy, leaves it off. There is deliberately no
// way to turn it off again, so a script cannot opt out of its own log.
func (s *S) LogDDL() *S {
	s.ddl = true
	return s
}

// logDDL writes the DDL log line for each DDL statement in stmt when the
// log is on (LogDDL), and reports whether it wrote any. stmt is split
// first: one Exec can carry several statements (a script's migration
// pasted in whole), and a CREATE after an INSERT is still a CREATE. Each
// line is the statement as written, only trimmed — a multi-line CREATE
// TABLE keeps its shape, and both UIs' logs draw that as one entry.
//
// It is also where the session notes a catalog change on conn
// (CatalogChanged), log or no log: both doors a statement goes through —
// run, and the etl Trace of a Copy's or Writer's setup — come here. It is
// noted before the statement runs, so a failed one counts too: costing a
// sidebar one needless relist, where the other way round (a multi-statement
// Exec that failed after its CREATE) would leave it stale.
//
// The split reads strings as conn's engine does (an unknown conn, which the
// run itself reports, is Generic), so a CREATE after a Postgres 'a\' is
// still seen as a statement of its own.
func (s *S) logDDL(conn, stmt string) bool {
	logged := false
	drv, _ := s.mgr.DriverOf(conn)
	d := sqlsplit.DialectOf(drv)
	for _, st := range d.Split(stmt) {
		if d.ChangesCatalog(st.Text) {
			s.noteCatalog(conn)
		}
		if s.ddl && sqlsplit.IsDDL(st.Text) {
			s.Print("DDL %s: %s", conn, st.Text)
			logged = true
		}
	}
	return logged
}

// noteCatalog records that the session ran a catalog-changing statement on
// conn.
func (s *S) noteCatalog(conn string) {
	s.st.catMu.Lock()
	defer s.st.catMu.Unlock()
	if s.st.catalog == nil {
		s.st.catalog = map[string]bool{}
	}
	s.st.catalog[conn] = true
}

// CatalogChanged reports whether the session has run a statement that may
// change conn's catalog (sqlsplit.ChangesCatalog: CREATE, ALTER, DROP,
// RENAME, COMMENT, ATTACH, DETACH) — through Query, Exec, or what Copy and
// Writer run to ready a destination. The host asks it once the script has
// returned, to decide whether the sidebar should list the tables again.
// Statements run through DB's raw handle are out of its sight, as they are
// out of the DDL log's.
func (s *S) CatalogChanged(conn string) bool {
	s.st.catMu.Lock()
	defer s.st.catMu.Unlock()
	return s.st.catalog[conn]
}

// Ctx returns the session's context. Long-running scripts can select on
// s.Ctx().Done() (or check s.Canceled()) to bail out early.
func (s *S) Ctx() context.Context {
	if s.ctx == nil {
		return context.Background()
	}
	return s.ctx
}

// Canceled reports whether the user has stopped this run.
func (s *S) Canceled() bool {
	return s.Ctx().Err() != nil
}

// IsCanceled reports whether an error from Query or Exec is the user stopping
// the run, as opposed to a genuine failure — so a script can unwind quietly:
//
//	if err != nil {
//		if sdb.IsCanceled(err) {
//			return nil
//		}
//		return err
//	}
//
// Errors from Copy, Reader and Writer carry context.Canceled instead: the
// etl package does not depend on db, so both are recognised here.
func IsCanceled(err error) bool {
	return errors.Is(err, db.ErrCanceled) || errors.Is(err, context.Canceled)
}

// Conns returns the configured connection names.
func (s *S) Conns() []string {
	return s.mgr.Names()
}

// Query runs a statement with parameters on the named connection and
// returns the result set. Use the placeholder style of the target driver
// ($1 for postgres/bytdb, ? for mysql/sqlite).
//
// Server notices the statement raises (Postgres RAISE NOTICE and its kin)
// are written to the script output, as Print does, before Query returns —
// whether or not the statement failed.
func (s *S) Query(conn, query string, args ...any) (*Result, error) {
	return s.run(conn, query, args...)
}

// Exec runs a non-query statement and returns the rows affected. Its server
// notices are printed as Query's are.
//
// It is Query with the rows dropped: the statement goes out as Query's
// does, and Exec hands back the Result's Affected. So a statement that
// returns rows gives 0 (a SELECT; a MySQL CALL whose procedure selects),
// except where the server counts them itself: on Postgres FETCH 10 FROM
// cur gives the 10 rows it fetched, past max_rows too, and an EXECUTE of
// a prepared SELECT gives its rows (model.Result.Affected, N-317). To
// keep the rows as well, Query and read len(r.Rows).
func (s *S) Exec(conn, stmt string, args ...any) (int64, error) {
	r, err := s.run(conn, stmt, args...)
	if err != nil {
		return 0, err
	}
	return r.Affected, nil
}

// run is Query and Exec: the statement through db.Manager.RunNotices, its
// notices printed one per line ("NOTICE: users : 42"). They go to the
// script output rather than back to the script so that Query's signature
// stays as scripts know it, and so they read in the log next to the
// script's own Print lines, in the order things happened.
//
// DDL is logged around the statement (LogDDL):
//
//	DDL a: DROP TABLE staging          before it runs
//	NOTICE: …                          what the server said while it ran
//	DDL a failed: no such table: …     only when it failed
func (s *S) run(conn, stmt string, args ...any) (*Result, error) {
	ddl := s.logDDL(conn, stmt)
	r, notices, err := s.mgr.RunNotices(s.Ctx(), conn, stmt, args...)
	for _, n := range notices {
		s.Print("%s", n.String())
	}
	if err != nil && ddl {
		s.Print("DDL %s failed: %v", conn, err)
	}
	return r, err
}

// Explain describes how conn's database runs stmt, as the TUI's Ctrl+X and
// `dbc explain` do. analyze runs the statement to measure it: on Postgres a
// write is analyzed inside a transaction that is rolled back; on the other
// engines a write is explained but not run. It runs on its own session, not
// one the script shares with Query.
//
//	p, err := s.Explain("pg", "SELECT * FROM orders WHERE user_id = 42", true)
//	s.Print("%s", p.Text(sdb.PlanText{Insights: true}))
//	for _, in := range p.Insights { if in.Severity != "info" { … } }
func (s *S) Explain(conn, stmt string, analyze bool) (*Plan, error) {
	return s.mgr.Explain(s.Ctx(), conn, stmt, db.ExplainOptions{Analyze: analyze})
}

// DB exposes the raw *database/sql.DB for a connection — the escape hatch
// for transactions, prepared statements, or anything else database/sql can do.
func (s *S) DB(conn string) (*sql.DB, error) {
	return s.mgr.DB(conn)
}

// Show pushes every set of a result to the results view (TUI) or stdout
// (headless). Each set (r.Sets()) is a result of its own there.
//
// A statement that returned several result sets (a MySQL CALL whose
// procedure runs several SELECTs; Result.More) is shown whole, as the TUI
// and dbc web land it when it runs from the editor and as a headless
// `dbc -c` run prints it: r, then each set in More, in order. So
// s.Show(r) needs no loop over r.Sets() — and a loop that shows each set
// shows the later ones twice, since its first pass, r, brings them all.
// A set taken from More has none of its own, so s.Show(r.More[0]) is
// that set alone; to show r's first set alone, show a copy without the
// rest:
//
//	one := *r
//	one.More = nil
//	s.Show(&one)
//
// Export is not so: it writes r alone (see Export).
func (s *S) Show(r *Result) {
	if r == nil || s.show == nil {
		return
	}
	// Show does the ranging, not the hosts. The three hosts (the
	// workspace for the TUI and dbc web, headless `dbc script`, the jobs
	// engine for a pipeline's Go node) each take one result per call and
	// read its first set alone; ranging here gives every one of them the
	// sets in the same shape — a result of its own per set, which is what
	// the workspace and a headless run make of a statement's sets — with
	// no host left to learn about More.
	//
	// The first set handed on is r itself (evened), More and all, rather
	// than a copy stripped of them: headless reads MoreCut off it to say
	// that sets past the cap were dropped (noteTruncated), which it can
	// only word from len(r.More). No host ranges a shown result's sets, so
	// nothing is shown twice.
	for _, set := range r.Sets() {
		s.show(evenRows(set))
	}
}

// evenRows is r with every row exactly as wide as its columns. A result a
// script builds by hand may have a short row, or a long one, and every
// consumer indexes a row by column — the TUI's grid (where a short row
// panicked on the event loop), dbc web's, the exports (N-258). A short row
// is padded with "" (Raw with nil, a NULL) and a long one cut. r itself is
// left alone, as the script may reuse it: a result that needs no change is
// returned as is, any other as a copy with new row slices.
func evenRows(r *Result) *Result {
	n := len(r.Columns)
	even := true
	for _, row := range r.Rows {
		even = even && len(row) == n
	}
	for _, row := range r.Raw {
		even = even && len(row) == n
	}
	if even {
		return r
	}
	c := *r
	c.Rows = make([][]string, len(r.Rows))
	for i, row := range r.Rows {
		c.Rows[i] = fit(row, n)
	}
	if r.Raw != nil {
		c.Raw = make([][]any, len(r.Raw))
		for i, row := range r.Raw {
			c.Raw[i] = fit(row, n)
		}
	}
	return &c
}

// fit is row cut or zero-padded to n values, in a slice of its own.
func fit[T any](row []T, n int) []T {
	out := make([]T, n)
	copy(out, row)
	return out
}

// Print writes a Printf-style message to the script output.
func (s *S) Print(format string, args ...any) {
	if s.print == nil {
		return
	}
	if len(args) == 0 {
		s.print(format)
		return
	}
	s.print(fmt.Sprintf(format, args...))
}

// WithCSV sets the CSV options s.Export writes a CSV or TSV file with —
// the host's config (csv_bom, csv_formula_guard; config.CSVOptions) — and
// returns s. A copy to the clipboard does not take them. Host-only.
func (s *S) WithCSV(o export.CSVOptions) *S {
	s.csv = o
	return s
}

// Export writes a result in the named format (csv|tsv|markdown|html|json|text)
// to path, or to the clipboard when path is empty. A relative path is in
// files_dir, as s.Path has it: "report.csv" is one file whether a shell,
// dbc web or a schedule runs the script. Missing directories are created,
// as csv.write creates them.
//
// It writes r alone, not the further result sets of its statement
// (r.More): a CSV file holds one table, and a file per set is the
// script's to name. So unlike Show, a statement's sets are exported in a
// loop:
//
//	for i, set := range r.Sets() {
//		err := s.Export(set, "csv", fmt.Sprintf("report-%d.csv", i+1))
//		…
//	}
//
// A result cut at max_rows (r.Truncated) is written as it is, and the
// script output then says that the file is incomplete. s.Reader reads
// every row.
func (s *S) Export(r *Result, format, path string) error {
	f, err := export.ParseFormat(format)
	if err != nil {
		return err
	}
	if strings.TrimSpace(path) == "" {
		if err = export.ToClipboard(r, f); err == nil {
			s.noteCut(r, "the copy on the clipboard")
		}
		return err
	}
	// through s.Path, as csv.write's path goes through Env.Path: dbc's own
	// file writers follow files_dir, so an export a script names relatively
	// lands in the same place from every host (before, it landed in the
	// working directory of whichever process ran the script)
	path = s.Path(path)
	// The working directory always existed; files_dir, or a directory
	// under it, may not yet — a config's files_dir = "data" before the
	// first export into it. So the directories are made here, as
	// csv.write makes its file's: an export, like a pipeline's file
	// write, lands where it was told rather than failing on the way.
	if dir := filepath.Dir(path); dir != "." {
		if err = os.MkdirAll(dir, 0o755); err != nil {
			return serr.Wrap(err, "op", "make the directory", "dir", dir)
		}
	}
	if err = export.ToFileWith(r, f, path, s.csv); err != nil {
		return serr.Wrap(err, "format", format)
	}
	s.noteCut(r, path)
	return nil
}

// noteCut says in the script output that what was just exported is not all
// of its query's rows, when r was cut at max_rows. A CSV has nowhere to say
// it, and a script's own "wrote report.csv (1000 rows)" reads as the whole
// report; the UIs say as much of their exports (export.CutNote).
func (s *S) noteCut(r *Result, what string) {
	if r != nil && r.Truncated {
		s.Print("note: %s is %s of its query, cut at max_rows (s.Reader reads them all)", what, export.CutNote(len(r.Rows)))
	}
}
