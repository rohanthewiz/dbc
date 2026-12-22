package db

import (
	"context"
	"database/sql/driver"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/rohanthewiz/serr"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/explain"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

// READ-ONLY CONNECTIONS (read_only = true on a connection, N-355).
//
// Two things stand between a statement and the data, and each covers what
// the other cannot:
//
//	the engine     every session of the pool is opened read-only, so a write
//	               is refused wherever it comes from: the editor, a script's
//	               raw *sql.DB, a pipeline's sink, `dbc copy`, a function a
//	               SELECT calls.
//	dbc            looks at the statement first (readOnlyRefusal), so the
//	               message names the connection and the key instead of the
//	               engine's "cannot execute DELETE in a read-only
//	               transaction", and so the statements that would switch the
//	               engine's own setting off are not sent at all.
//
//	engine      how its sessions are opened read-only
//	────────    ────────────────────────────────────────────────────────────
//	Postgres    default_transaction_read_only = on, a startup parameter:
//	            RESET ALL and DISCARD ALL go back to it, not past it. Each
//	            new connection is asked whether it took (pgCheckReadOnly),
//	            since a pooler may drop a parameter it does not know
//	MySQL       SET SESSION TRANSACTION READ ONLY on each new connection
//	            (mysqlKillConnector), the one spelling MySQL 5.6+ and
//	            MariaDB share
//	SQLite      PRAGMA query_only = 1 on each new connection
//	bytdb       has no such setting for a session, only BEGIN READ ONLY. So
//	            every statement of the pool goes through dbc's check at the
//	            driver (guardConnector), raw handles included, and every
//	            transaction is begun read-only
//
// What is left is deliberate: a Go script can take the raw handle (s.DB)
// and send Postgres, MySQL or SQLite the statement that turns the setting
// off. Nothing sent through dbc's own run paths can.

// ReadOnlyError is dbc refusing a statement, or a load, on a read-only
// connection. Nothing was sent to the database.
type ReadOnlyError struct {
	Conn string
	What string // "DELETE", "a copy into it": what was not run
}

func (e *ReadOnlyError) Error() string {
	return fmt.Sprintf("%s is read-only (read_only = true), so dbc did not run %s", e.Conn, e.What)
}

// roVerdict is what a statement's text says about running it on a
// read-only connection.
type roVerdict uint8

const (
	roFine   roVerdict = iota // reads, or only moves the session or a transaction
	roEngine                  // cannot be told from here: the engine decides
	roRefuse                  // a write, or a way out of read-only
)

// roVerbs are the statements that are not reads and still fine: they move
// a transaction or the session, and change nothing in the database. SET,
// BEGIN and START are fine only when they do not ask for READ WRITE
// (escapesReadOnly).
var roVerbs = map[string]bool{
	"begin": true, "start": true, "commit": true, "end": true, "rollback": true, "abort": true,
	"savepoint": true, "release": true, "set": true, "reset": true, "discard": true, "use": true,
	"listen": true, "unlisten": true, "declare": true, "fetch": true, "move": true, "close": true,
	"deallocate": true, "help": true, "kill": true,
}

// roEngineVerbs are the statements whose text does not say whether they
// write: a procedure may only report, EXECUTE runs what was prepared. An engine that enforces read-only sorts them out; on one
// that does not (bytdb) they are refused. Everything named in neither list
// is refused, a verb dbc has never heard of included: the promise is that
// nothing is written, and VACUUM, GRANT or LOAD DATA are no reads.
var roEngineVerbs = map[string]bool{
	"call": true, "do": true, "prepare": true, "execute": true, "copy": true, "lock": true, "unlock": true,
	"handler": true,
}

// readOnlyRefusal is why stmt is not run on conn, a read-only connection,
// or nil when it may be. enforced says the engine itself refuses writes on
// conn, so what cannot be told from the text may be left to it.
//
// The text is split first. SQLite's driver runs a string of several
// statements, as MySQL's does with multiStatements in its DSN, and going
// by the first verb alone would let `SELECT 1; PRAGMA query_only = 0;
// DELETE …` by.
func readOnlyRefusal(conn, stmt string, d sqlsplit.Dialect, enforced bool) error {
	for _, st := range d.Split(stmt) {
		v := roVerdictOf(st.Text, d)
		if v == roRefuse || v == roEngine && !enforced {
			return &ReadOnlyError{Conn: conn, What: refusedAs(st.Text, d)}
		}
	}
	return nil
}

// refusedAs names a refused statement for the message: its verb, but for
// the reads that write, where "did not run SELECT" would puzzle.
func refusedAs(stmt string, d sqlsplit.Dialect) string {
	v := d.Verbs(stmt)
	switch {
	case escapesReadOnly(stmt):
		return "a statement that would let it write"
	case v.Main == "":
		return "the statement"
	case !queryVerbs[v.Main]:
		return strings.ToUpper(v.Main)
	case v.Main == "explain":
		return "EXPLAIN ANALYZE of a write"
	case v.Main == "pragma":
		return "a PRAGMA that sets"
	}
	for _, cte := range v.CTEs {
		if returningVerbs[cte] {
			return "a WITH that holds " + strings.ToUpper(cte)
		}
	}
	return strings.ToUpper(v.Main) + " … INTO"
}

// roVerdictOf judges one statement:
//
//	plain read (effectNone) ─────────────────────────► fine
//	names a read-only switch, or READ WRITE ─────────► refused
//	EXPLAIN ANALYZE inner ───────────────────────────► inner's verdict
//	SELECT … FOR a lock or a setting (effectSession) ► fine
//	PRAGMA that sets ────────────────────────────────► refused: some setters
//	                                                   write the file
//	MySQL SELECT … INTO @v ──────────────────────────► fine; INTO OUTFILE is
//	                                                   a file on the server
//	COPY but to STDOUT ──────────────────────────────► refused, likewise
//	by its verb ─────────────────────────────────────► roVerbs, roEngineVerbs,
//	                                                   else refused
//
// Only a statement that does more than read can be a way out, so a SELECT
// from pg_settings that names the setting is still a plain read.
func roVerdictOf(stmt string, d sqlsplit.Dialect) roVerdict {
	if effectOf(stmt, d) != effectNone && escapesReadOnly(stmt) {
		return roRefuse
	}
	return writeVerdict(stmt, d)
}

// writeVerdict is roVerdictOf without the ways out: whether the statement
// itself writes. confirm_writes = "all" goes by it too (mayWrite).
func writeVerdict(stmt string, d sqlsplit.Dialect) roVerdict {
	eff := effectOf(stmt, d)
	if eff == effectNone {
		return roFine
	}
	v := d.Verbs(stmt)
	main := stmt[v.MainAt:]
	switch {
	case v.Main == "explain":
		// effectOf went past a bare EXPLAIN: this one is ANALYZE, and runs
		// its statement
		if inner, _, ok := explain.Strip(main); ok {
			return writeVerdict(inner, d)
		}
		return roRefuse
	case v.Main == "pragma":
		return roRefuse
	case v.Main == "copy" && !d.HasKeyword(main, "stdout"):
		// into a table, or out to a file or a program on the server, which
		// Postgres allows in a read-only transaction
		return roRefuse
	case eff == effectSession:
		return roFine
	case d == sqlsplit.MySQL && v.Main == "select":
		if d.HasKeyword(main, "outfile") || d.HasKeyword(main, "dumpfile") {
			return roRefuse
		}
		return roFine
	case v.Main == "set" && changesServer(main, d):
		return roRefuse
	case roVerbs[v.Main]:
		return roFine
	case roEngineVerbs[v.Main]:
		return roEngine
	}
	return roRefuse
}

// escapesReadOnly reports whether stmt could make its session, or its
// transaction, writable: it names one of the engines' switches, or asks
// for READ WRITE. The switches are looked for in the raw text, since
// set_config takes the name as a string and MySQL spells it @@session.….
// The caller asks only of statements that do more than read.
func escapesReadOnly(stmt string) bool {
	low := strings.ToLower(stmt)
	for _, name := range []string{"transaction_read_only", "tx_read_only", "query_only"} {
		if strings.Contains(low, name) {
			return true
		}
	}
	words := sqlsplit.Generic.Words(stmt)
	for i := 1; i < len(words); i++ {
		if words[i-1].Text == "read" && words[i].Text == "write" {
			return true
		}
	}
	return false
}

// changesServer reports whether a SET reaches past the session: MySQL's
// SET GLOBAL and SET PERSIST change the server for everyone.
func changesServer(stmt string, d sqlsplit.Dialect) bool {
	if d != sqlsplit.MySQL {
		return false
	}
	low := strings.ToLower(stmt)
	for _, scope := range []string{"@@global.", "@@persist"} {
		if strings.Contains(low, scope) {
			return true
		}
	}
	for _, w := range d.Words(stmt) {
		if w.Text == "global" || strings.HasPrefix(w.Text, "persist") {
			return true
		}
	}
	return false
}

// engineEnforces reports whether a pool of the driver's (its canonical
// name) is read-only by the engine's own word: all but bytdb.
func engineEnforces(drv string) bool { return drv == "pgx" || drv == "mysql" || drv == "sqlite" }

// refuseWrite is readOnlyRefusal for a statement about to run on the
// connection named; nil when that is not read-only.
func (m *Manager) refuseWrite(name, stmt string) error {
	cc, ok := m.cfg.ConnByName(name)
	if !ok || !cc.ReadOnly {
		return nil
	}
	drv, _ := driverFor(cc.Driver)
	return readOnlyRefusal(name, stmt, sqlsplit.DialectOf(cc.Driver), engineEnforces(drv))
}

// ReadOnly reports whether the connection named is read-only.
func (m *Manager) ReadOnly(name string) bool { return m.cfg.CareFor(name).ReadOnly }

// checkReadOnlyFile refuses to open an embedded database that is not there:
// opening it would create it, which is a write, and at a mistyped path a
// misleading one.
func checkReadOnlyFile(drv string, cc config.Connection) error {
	path := embeddedPath(drv, cc.DSN)
	if !cc.ReadOnly || path == "" {
		return nil
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return serr.New("the file does not exist, and a read-only connection does not create one", "conn", cc.Name)
	}
	return nil
}

// ---------------------------------------------------------------------------
// The engines
// ---------------------------------------------------------------------------

// pgReadOnly makes every session pcfg opens read-only.
func pgReadOnly(pcfg *pgx.ConnConfig) {
	if pcfg.RuntimeParams == nil {
		pcfg.RuntimeParams = map[string]string{}
	}
	pcfg.RuntimeParams["default_transaction_read_only"] = "on"
}

// pgCheckReadOnly asks a new connection whether pgReadOnly's parameter
// took. PgBouncer, told to ignore startup parameters it does not know,
// would drop this one and say nothing, and the connection would then be
// read-only in name alone. It is not used at all then.
func pgCheckReadOnly(ctx context.Context, c *pgx.Conn) error {
	var v string
	if err := c.QueryRow(ctx, "SHOW default_transaction_read_only").Scan(&v); err != nil {
		return err
	}
	if v != "on" {
		return serr.New("the server (or a pooler in front of it) did not take default_transaction_read_only, " +
			"so this connection would not be read-only")
	}
	return nil
}

// mysqlReadOnly makes a new driver connection's session read-only.
func mysqlReadOnly(ctx context.Context, c driver.Conn) error {
	ex, ok := c.(driver.ExecerContext)
	if !ok {
		return serr.New("cannot make the MySQL session read-only: the driver runs no statements directly")
	}
	_, err := ex.ExecContext(ctx, "SET SESSION TRANSACTION READ ONLY", nil)
	return err
}

// sqliteReadOnly adds the pragma to a DSN sqliteDSN has been over. The
// driver applies a DSN's pragmas to every connection it opens. It goes
// last, so one the user's DSN has cannot undo it.
func sqliteReadOnly(dsn string) string {
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	return dsn + sep + "_pragma=query_only(1)"
}

// guardConnector is a connector whose connections check each statement
// before the driver has it (bytdb's: see the top of this file).
type guardConnector struct {
	driver.Connector
	check func(stmt string) error
}

func (g *guardConnector) Connect(ctx context.Context) (driver.Conn, error) {
	c, err := g.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &guardConn{inner: c, check: g.check}, nil
}

// Close closes the driver's connector, which database/sql does with one
// that has a Close: bytdb's lets go of the file.
func (g *guardConnector) Close() error {
	if c, ok := g.Connector.(io.Closer); ok {
		return c.Close()
	}
	return nil
}

// guardConn is a driver connection behind a check. Like mysqlKillConn it
// forwards every interface the driver's connection implements that
// database/sql asks for, so the pool treats it as the bare connection.
type guardConn struct {
	inner driver.Conn
	check func(stmt string) error
}

var (
	_ driver.ConnPrepareContext = (*guardConn)(nil)
	_ driver.ConnBeginTx        = (*guardConn)(nil)
	_ driver.ExecerContext      = (*guardConn)(nil)
	_ driver.QueryerContext     = (*guardConn)(nil)
	_ driver.Pinger             = (*guardConn)(nil)
	_ driver.SessionResetter    = (*guardConn)(nil)
	_ driver.Validator          = (*guardConn)(nil)
	_ driver.NamedValueChecker  = (*guardConn)(nil)
)

func (c *guardConn) Prepare(q string) (driver.Stmt, error) {
	if err := c.check(q); err != nil {
		return nil, err
	}
	return c.inner.Prepare(q)
}

func (c *guardConn) PrepareContext(ctx context.Context, q string) (driver.Stmt, error) {
	if err := c.check(q); err != nil {
		return nil, err
	}
	return c.inner.(driver.ConnPrepareContext).PrepareContext(ctx, q)
}

func (c *guardConn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	if err := c.check(q); err != nil {
		return nil, err
	}
	return c.inner.(driver.ExecerContext).ExecContext(ctx, q, args)
}

func (c *guardConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	if err := c.check(q); err != nil {
		return nil, err
	}
	return c.inner.(driver.QueryerContext).QueryContext(ctx, q, args)
}

// Begin is what driver.Conn still requires; database/sql calls BeginTx.
func (c *guardConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

// BeginTx begins the transaction read-only whatever was asked, so the
// engine enforces it as well for as long as the transaction lasts.
func (c *guardConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	opts.ReadOnly = true
	return c.inner.(driver.ConnBeginTx).BeginTx(ctx, opts)
}

func (c *guardConn) Ping(ctx context.Context) error { return c.inner.(driver.Pinger).Ping(ctx) }

func (c *guardConn) ResetSession(ctx context.Context) error {
	return c.inner.(driver.SessionResetter).ResetSession(ctx)
}

func (c *guardConn) IsValid() bool { return c.inner.(driver.Validator).IsValid() }

func (c *guardConn) CheckNamedValue(nv *driver.NamedValue) error {
	return c.inner.(driver.NamedValueChecker).CheckNamedValue(nv)
}

func (c *guardConn) Close() error { return c.inner.Close() }
