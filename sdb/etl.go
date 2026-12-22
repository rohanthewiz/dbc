package sdb

import (
	"sync"

	"github.com/rohanthewiz/dbc/etl"
	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/serr"
)

// The ETL half of the script API: move rows between connections, possibly
// on different engines. Three levels, from most to least packaged:
//
//	s.Copy(src, dst, table, opts)          a whole table (or query) over, in one call
//	s.Reader(conn, query, args...)  ┐      stream rows out, reshape them in Go,
//	s.Writer(conn, table, cols, opts) ┘    load them in: joins across servers,
//	                                       fan-out, lookups, anything Copy can't say
//
// Unlike s.Query, a Reader is not capped at max_rows and keeps values typed
// (int64, time.Time, []byte …) rather than rendered for display, so nothing
// is lost or truncated on the way through. See package etl for the engine
// strategies (direct Postgres COPY, batched INSERT) and the transaction
// guarantees.

// CopyOpts shapes s.Copy: destination name, a Where or a whole Query as the
// source, a column subset, Create/Truncate of the destination, a per-row
// Transform. The zero value copies the whole table into an existing table
// of the same name. Set ProgressEvery to have the script output report the
// running row count.
type CopyOpts = etl.CopyOptions

// CopyStats reports a finished copy; its String() is a one-line summary.
type CopyStats = etl.CopyStats

// Reader streams a query's rows: for rd.Next() { row := rd.Row() }, then
// rd.Err(). Close it (defer rd.Close()) if you stop before the end.
type Reader = etl.Reader

// Writer loads rows into one table in one transaction: w.Write(row) per
// row, then w.Close() to commit. defer w.Abort() rolls back on any early
// return; it is a no-op after Close.
type Writer = etl.Writer

// WriteOpts shapes s.Writer: Setup statements and Truncate run first, in
// the load's transaction; BatchSize tunes INSERT batching off Postgres.
type WriteOpts = etl.WriteOptions

// openSet is every Reader and Writer a run opened, so the host can release
// what the script forgot. A script may use goroutines, hence the lock.
type openSet struct {
	mu      sync.Mutex
	readers []*etl.Reader
	// readerConns[i] is readers[i]'s connection, for Writer's
	// same-database check (N-309); the two slices move together
	readerConns []etl.Conn
	writers     []*etl.Writer
}

// ETLConn resolves a connection name to the etl package's view of it: the
// pool, opened on first use under the run's context, and its SQL dialect.
// Its Trace feeds the DDL log (LogDDL), so the CREATE TABLE a Copy makes or
// a Writer's Setup runs is logged as a script's own Exec of it would be.
func (s *S) ETLConn(name string) (etl.Conn, error) {
	drv, err := s.mgr.DriverOf(name)
	if err != nil {
		return etl.Conn{}, err
	}
	e, err := etl.EngineOf(drv)
	if err != nil {
		return etl.Conn{}, serr.Wrap(err, "conn", name)
	}
	dbh, err := s.mgr.DBContext(s.Ctx(), name)
	if err != nil {
		return etl.Conn{}, err
	}
	trace := func(stmt string) { s.logDDL(name, stmt) }
	return etl.Conn{Name: name, DB: dbh, Engine: e, Trace: trace, ReadOnly: s.mgr.ReadOnly(name)}, nil
}

// Copy copies table from connection src into connection dst:
//
//	st, err := s.Copy("prod", "local", "public.orders", sdb.CopyOpts{
//		Create: true, Truncate: true, Where: "created_at >= now() - interval '7 days'",
//	})
//	s.Print("%s", st) // copied 48213 rows prod:public.orders → local:public.orders in 1.4s at 34438 rows/s (direct COPY)
//
// Postgres to Postgres without a Transform or Args streams COPY to COPY and
// never decodes a row; every other pairing goes row by row. Either way the
// destination is loaded in one transaction (with its Create and Truncate),
// so a failed or stopped copy leaves it as it was.
func (s *S) Copy(src, dst, table string, opt CopyOpts) (CopyStats, error) {
	from, err := s.ETLConn(src)
	if err != nil {
		return CopyStats{}, err
	}
	to, err := s.ETLConn(dst)
	if err != nil {
		return CopyStats{}, err
	}
	// ProgressEvery alone means "tell me how it's going": report to the
	// script output, where Print lines go, rather than make every script
	// write the same callback.
	if opt.Progress == nil && opt.ProgressEvery > 0 {
		opt.Progress = func(n int64) { s.Print("  %s → %s: %s", src, dst, model.CountRows(n)) }
	}
	return etl.Copy(s.Ctx(), from, table, to, opt)
}

// Reader runs query on conn and streams its rows. Use the placeholder style
// of the connection's driver ($1 postgres/bytdb, ? mysql/sqlite).
func (s *S) Reader(conn, query string, args ...any) (*Reader, error) {
	c, err := s.ETLConn(conn)
	if err != nil {
		return nil, err
	}
	rd, err := etl.Read(s.Ctx(), c, query, args...)
	if err != nil {
		return nil, err
	}
	s.st.open.mu.Lock()
	s.st.open.readers = append(s.st.open.readers, rd)
	s.st.open.readerConns = append(s.st.open.readerConns, c)
	s.st.open.mu.Unlock()
	return rd, nil
}

// Writer starts a load into table on conn; rows passed to Write line up
// with cols. Nothing is visible to other sessions until Close commits.
func (s *S) Writer(conn, table string, cols []string, opt WriteOpts) (*Writer, error) {
	c, err := s.ETLConn(conn)
	if err != nil {
		return nil, err
	}
	var w *etl.Writer
	if held, fromQuery := s.heldOn(c); held {
		// a Reader of this script still holds its transaction on the
		// Writer's Postgres database: the same-database rules, so the
		// load's truncate is a DELETE rather than a TRUNCATE, which would
		// wait on the read's ACCESS SHARE for good — the script reads its
		// rows inside the loop that would have to end first (N-309)
		w, err = etl.NewSameDatabaseWriter(s.Ctx(), c, table, cols, opt, fromQuery)
	} else {
		w, err = etl.NewWriter(s.Ctx(), c, table, cols, opt)
	}
	if err != nil {
		return nil, err
	}
	s.st.open.mu.Lock()
	s.st.open.writers = append(s.st.open.writers, w)
	s.st.open.mu.Unlock()
	return w, nil
}

// heldOn reports whether a Reader this script opened is still holding its
// transaction on c's Postgres database (etl.SameDatabase: one pool, or two
// names for one database), and whether any such Reader's query may write
// (NewSameDatabaseWriter's fromQuery: its lock waits are then bounded).
// Off Postgres no read holds a lock a load waits on: false.
func (s *S) heldOn(c etl.Conn) (held, fromQuery bool) {
	if c.Engine != etl.Postgres {
		return false, false
	}
	o := &s.st.open
	o.mu.Lock()
	var conns []etl.Conn
	var writes []bool
	for i, rd := range o.readers {
		h, w := etl.ReadHeld(rd)
		if h && i < len(o.readerConns) && o.readerConns[i].Engine == etl.Postgres {
			conns, writes = append(conns, o.readerConns[i]), append(writes, w)
		}
	}
	o.mu.Unlock()
	for i, rc := range conns {
		// the lookup runs off the lock: it may ask both servers
		if etl.SameDatabase(s.Ctx(), rc, c) {
			held = true
			fromQuery = fromQuery || writes[i]
		}
	}
	return held, fromQuery
}

// Release closes every Reader and rolls back every Writer the script left
// open. The host calls it when the script's Run returns (or panics): a
// forgotten Writer would otherwise hold a connection and an open
// transaction — and its locks — for the rest of the process. It rolls back
// rather than commits, because only an explicit Close says the load is
// complete. Both are no-ops on what the script already closed.
func (s *S) Release() { s.releaseFrom(0, 0) }

// OpenScope marks the Readers and Writers open now, and returns the release
// for those opened after it: what one script run opened, where runs nest
// on one session. A script's pipeline can hold a go.action or a script.run
// node, which runs a script on the same session; that run's end used to
// Release everything — the outer script's Reader too, mid-loop, so
// `for rd.Next() { s.RunPipelineNamed(…) }` stopped after one row with
// rd.Err() nil (N-263). Each run releases its own scope instead; the
// outermost one's is everything, as Release was.
func (s *S) OpenScope() (release func()) {
	s.st.open.mu.Lock()
	r, w := len(s.st.open.readers), len(s.st.open.writers)
	s.st.open.mu.Unlock()
	return func() { s.releaseFrom(r, w) }
}

// releaseFrom closes the Readers and aborts the Writers opened after the
// first r and w, and forgets them.
func (s *S) releaseFrom(r, w int) {
	o := &s.st.open
	o.mu.Lock()
	r, w = min(r, len(o.readers)), min(w, len(o.writers))
	readers := append([]*etl.Reader(nil), o.readers[r:]...)
	writers := append([]*etl.Writer(nil), o.writers[w:]...)
	o.readers, o.writers = o.readers[:r], o.writers[:w]
	o.readerConns = o.readerConns[:min(r, len(o.readerConns))]
	o.mu.Unlock()
	for _, w := range writers {
		_ = w.Abort()
	}
	for _, rd := range readers {
		_ = rd.Close()
	}
}
