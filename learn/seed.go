package learn

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/rohanthewiz/serr"

	"github.com/rohanthewiz/dbc/sqlsplit"

	// the SQLite driver the sandboxes open ("sqlite"); the db package
	// registers it too, but this package must not depend on being
	// imported beside it
	_ "modernc.org/sqlite"
)

// ConnName is the connection dbc web gives the course's database.
const ConnName = "learn-sql"

// Driver is the course's engine. Every lesson is written for SQLite; the
// lessons point out where Postgres and MySQL differ.
const Driver = "sqlite"

// Dataset is the shop's SQL: the schema, then its rows.
func Dataset() string {
	bs, err := content.ReadFile("content/dataset.sql")
	if err != nil {
		// embedded at build time: missing only if the build is broken
		panic(serr.Wrap(err, "op", "read dataset"))
	}
	return string(bs)
}

// datasetStmts is Dataset split into statements, once.
var datasetStmts = func() []string { return splitSQL(Dataset()) }()

// splitSQL splits sql into runnable statements as SQLite reads it (the
// splitter dbc's editor and headless runs use, so a statement here is
// one there). Blank and comment-only spans are dropped.
func splitSQL(sql string) []string {
	var out []string
	for _, st := range sqlsplit.DialectOf(Driver).Split(sql) {
		out = append(out, st.Text)
	}
	return out
}

// execer is what Seed writes through: a *sql.DB, *sql.Conn or *sql.Tx.
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Seed creates the shop's tables and rows in an empty database.
func Seed(ctx context.Context, ex execer) error {
	for i, s := range datasetStmts {
		if _, err := ex.ExecContext(ctx, s); err != nil {
			return serr.Wrap(err, "op", "seed the shop", "statement", strconv.Itoa(i+1))
		}
	}
	return nil
}

// Reset puts the shop back as the course found it: every table, view,
// trigger and index the learner made or changed is dropped, then the
// dataset is seeded again. All in one transaction, so a reset that fails
// (another session holds a write lock: a tab with a transaction open on
// learn-sql) leaves the database as it was rather than half-empty.
//
//	conn ── PRAGMA foreign_keys (remember) ── OFF
//	  BEGIN IMMEDIATE ── DROP views, triggers, tables ── seed ── COMMIT
//	conn ── PRAGMA foreign_keys = remembered
//
// Foreign keys are turned off for the drops because with them on, a
// DROP TABLE runs an implicit DELETE that a referencing table can refuse;
// the order of the drops would then matter. The PRAGMA is a no-op inside a
// transaction, hence outside it, and it is put back because the connection
// returns to a pool other sessions draw from.
func Reset(ctx context.Context, db *sql.DB) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return serr.Wrap(err, "op", "reset the shop")
	}
	defer func() { _ = conn.Close() }()

	var fk int
	if err = conn.QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&fk); err != nil {
		return serr.Wrap(err, "op", "reset the shop: read foreign_keys")
	}
	if _, err = conn.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
		return serr.Wrap(err, "op", "reset the shop: foreign_keys off")
	}
	defer func() {
		if fk != 0 {
			_, _ = conn.ExecContext(context.Background(), `PRAGMA foreign_keys = ON`)
		}
	}()
	// A session elsewhere holding the write lock (a query tab with a
	// transaction open) is waited for only briefly: dbc's busy_timeout of 5
	// s is for a statement that will get its turn, and a transaction the
	// learner left open will not end by itself. Put back after, as above.
	var busy int
	if err = conn.QueryRowContext(ctx, `PRAGMA busy_timeout`).Scan(&busy); err != nil {
		return serr.Wrap(err, "op", "reset the shop: read busy_timeout")
	}
	if _, err = conn.ExecContext(ctx, `PRAGMA busy_timeout = 1000`); err != nil {
		return serr.Wrap(err, "op", "reset the shop: busy_timeout")
	}
	defer func() {
		_, _ = conn.ExecContext(context.Background(), "PRAGMA busy_timeout = "+strconv.Itoa(busy))
	}()

	// BEGIN IMMEDIATE takes the write lock now, so a held lock fails here
	// (after busy_timeout) rather than halfway through the drops.
	//
	// That holds for a file database only. On a shared-cache memory
	// database the driver (modernc) waits for the other connection to let
	// go — on a mutex no context reaches — so a transaction left open in a
	// query tab blocks Reset until it ends. Callers on such a database must
	// rule that out first (dbc web does: handleLearnReset).
	if _, err = conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		if IsLocked(err) {
			return serr.Wrap(ErrLocked, "op", "reset the shop: begin", "error", err.Error())
		}
		return serr.Wrap(err, "op", "reset the shop: begin")
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(context.Background(), `ROLLBACK`)
		}
	}()

	// Views and triggers first: a view over a table being dropped is left
	// dangling, not refused, but dropping it first keeps the order simple to
	// reason about. Indexes go with their tables. sqlite_% objects are the
	// engine's own (sqlite_sequence, sqlite_stat1) and cannot be dropped.
	rows, err := conn.QueryContext(ctx, `SELECT type, name FROM sqlite_schema
		WHERE type IN ('view', 'trigger', 'table') AND name NOT LIKE 'sqlite\_%' ESCAPE '\'
		ORDER BY CASE type WHEN 'view' THEN 0 WHEN 'trigger' THEN 1 ELSE 2 END, name`)
	if err != nil {
		return serr.Wrap(err, "op", "reset the shop: list objects")
	}
	type obj struct{ kind, name string }
	var objs []obj
	for rows.Next() {
		var o obj
		if err = rows.Scan(&o.kind, &o.name); err != nil {
			_ = rows.Close()
			return serr.Wrap(err, "op", "reset the shop: list objects")
		}
		objs = append(objs, o)
	}
	_ = rows.Close()
	if err = rows.Err(); err != nil {
		return serr.Wrap(err, "op", "reset the shop: list objects")
	}
	for _, o := range objs {
		// quoted as an identifier: a learner's table may be called "order"
		if _, err = conn.ExecContext(ctx, "DROP "+o.kind+" IF EXISTS "+quoteIdent(o.name)); err != nil {
			return serr.Wrap(err, "op", "reset the shop: drop", o.kind, o.name)
		}
	}
	if err = Seed(ctx, conn); err != nil {
		return err
	}
	if _, err = conn.ExecContext(ctx, `COMMIT`); err != nil {
		return serr.Wrap(err, "op", "reset the shop: commit")
	}
	committed = true
	return nil
}

// ErrLocked is Reset finding the shop's write lock held by another session.
var ErrLocked = errors.New("the shop is locked by another session's transaction")

// IsLocked is whether err is SQLite refusing for a lock another session
// holds: ErrLocked, SQLITE_BUSY on a file database ("database is locked"),
// or SQLITE_LOCKED between connections of one shared-cache memory database
// ("database table is locked").
func IsLocked(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrLocked) {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "database is locked") || strings.Contains(msg, "is locked") ||
		strings.Contains(msg, "SQLITE_BUSY") || strings.Contains(msg, "SQLITE_LOCKED")
}

// quoteIdent quotes name as a SQL identifier ("a""b").
func quoteIdent(name string) string {
	out := []byte{'"'}
	for i := 0; i < len(name); i++ {
		if name[i] == '"' {
			out = append(out, '"')
		}
		out = append(out, name[i])
	}
	return string(append(out, '"'))
}

// DBPath is the file the course's live database lives in: beside the
// bytdb demo in the OS cache directory (config.DemoBytdbPath), somewhere
// the OS treats as disposable — the shop can always be seeded again — yet
// lasting enough that a learner's experiments survive a restart. The
// directory is made; the file is not.
func DBPath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "dbc")
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return "", serr.Wrap(err, "dir", dir)
	}
	return filepath.Join(dir, "learn-sql.db"), nil
}

// DSN is the connection string for the database at path (":memory:" for one
// of its own, in memory).
func DSN(path string) string { return "file:" + path + "?" + dsnOptions }

// dsnOptions is what every database of the course is opened with.
//
// _dqs=0 turns off SQLite's reading of an unknown "name" as the text 'name'.
// SQLite does that for the sake of old programs, and calls it a mistake of
// its own; it makes WHERE country = "USA" work here and nowhere else, and a
// misspelt "column" quietly become a constant. A course is where to learn
// the difference, so here it is the error it would be on Postgres.
const dsnOptions = "_dqs=0"

// MemoryDSN is the connection string for a named in-memory database, which
// every connection of one process shares: the course's for a server with
// nowhere to keep a file.
func MemoryDSN(name string) string {
	return "file:" + name + "?mode=memory&cache=shared&" + dsnOptions
}
