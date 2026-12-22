package db

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

// What dbc makes of a statement's text on a read-only connection. enforced
// is an engine that refuses writes itself, which gets what the text does
// not settle; bytdb, which does not, gets only what is sure to read.
func TestReadOnlyRefusal(t *testing.T) {
	const pg, my, lite, by = sqlsplit.Postgres, sqlsplit.MySQL, sqlsplit.SQLite, sqlsplit.Bytdb
	for _, c := range []struct {
		d    sqlsplit.Dialect
		stmt string
		want string // what the message says was not run; "" runs, "?" runs only where the engine enforces
	}{
		// reads, and what only moves the session or a transaction
		{pg, "SELECT * FROM t", ""},
		{pg, "/* DELETE */ SELECT 'DROP TABLE t'", ""},
		{pg, "WITH x AS (SELECT 1) SELECT * FROM x", ""},
		{pg, "EXPLAIN DELETE FROM t", ""},
		{pg, "EXPLAIN ANALYZE SELECT 1", ""},
		{pg, "SHOW default_transaction_read_only", ""},
		{pg, "SELECT * FROM pg_settings WHERE name = 'default_transaction_read_only'", ""},
		{pg, "SET search_path = x", ""},
		{pg, "SELECT set_config('search_path', 'x', false)", ""},
		{pg, "BEGIN", ""}, {pg, "START TRANSACTION READ ONLY", ""}, {pg, "COMMIT", ""}, {pg, "ROLLBACK", ""},
		{pg, "DISCARD ALL", ""},
		{my, "SELECT @v := 1", ""}, {my, "SELECT 1 INTO @v", ""}, {my, "USE other", ""},
		{lite, "PRAGMA table_info(t)", ""},
		{by, "SELECT 1", ""}, {by, "BEGIN", ""},

		// writes
		{pg, "DELETE FROM t", "DELETE"},
		{pg, "-- tidy up\ndelete from t where id = 1", "DELETE"},
		{pg, "INSERT INTO t VALUES (1) RETURNING id", "INSERT"},
		{pg, "WITH d AS (DELETE FROM t RETURNING *) SELECT * FROM d", "a WITH that holds DELETE"},
		{pg, "WITH x AS (SELECT 1) UPDATE t SET a = 1", "UPDATE"},
		{pg, "SELECT * INTO copy FROM t", "SELECT … INTO"},
		{pg, "EXPLAIN ANALYZE DELETE FROM t", "EXPLAIN ANALYZE of a write"},
		{pg, "CREATE TEMP TABLE x (a int)", "CREATE"},
		{pg, "TRUNCATE t", "TRUNCATE"}, {pg, "GRANT ALL ON t TO u", "GRANT"}, {pg, "VACUUM", "VACUUM"},
		{pg, "REFRESH MATERIALIZED VIEW v", "REFRESH"},
		{pg, "COPY t FROM STDIN", "COPY"}, {pg, "COPY t TO '/tmp/x'", "COPY"}, {pg, "COPY t TO PROGRAM 'cat'", "COPY"},
		{my, "SELECT 1 INTO OUTFILE '/tmp/x'", "SELECT … INTO"},
		{my, "REPLACE INTO t VALUES (1)", "REPLACE"}, {my, "LOAD DATA INFILE 'x' INTO TABLE t", "LOAD"},
		{my, "SET GLOBAL max_connections = 5", "SET"}, {my, "SET PERSIST max_connections = 5", "SET"},
		{my, "SET @@global.max_connections = 5", "SET"},
		{lite, "PRAGMA user_version = 3", "a PRAGMA that sets"},
		{lite, "ATTACH 'x.db' AS x", "ATTACH"},

		// the ways out of read-only
		{pg, "SET default_transaction_read_only = off", "a statement that would let it write"},
		{pg, "SET TRANSACTION READ WRITE", "a statement that would let it write"},
		{pg, "SET SESSION CHARACTERISTICS AS TRANSACTION READ WRITE", "a statement that would let it write"},
		{pg, "BEGIN READ /* x */ WRITE", "a statement that would let it write"},
		{pg, "SELECT set_config('transaction_read_only', 'off', true)", "a statement that would let it write"},
		{my, "START TRANSACTION READ WRITE", "a statement that would let it write"},
		{my, "SET @@session.transaction_read_only = 0", "a statement that would let it write"},
		{lite, "PRAGMA query_only = 0", "a statement that would let it write"},
		{lite, "SELECT 1; PRAGMA query_only(0); DELETE FROM t", "a statement that would let it write"},
		{lite, "SELECT 1; DELETE FROM t", "DELETE"},

		// the text does not say
		{my, "CALL report()", "?"}, {pg, "DO $$ BEGIN DELETE FROM t; END $$", "?"}, {pg, "EXECUTE p", "?"},
	} {
		for _, enforced := range []bool{true, false} {
			err := readOnlyRefusal("prod", c.stmt, c.d, enforced)
			want := c.want
			if want == "?" {
				want = ""
				if !enforced {
					want = strings.ToUpper(c.d.Verbs(c.stmt).Main)
				}
			}
			got := ""
			var ro *ReadOnlyError
			if errors.As(err, &ro) {
				got = ro.What
			}
			if got != want {
				t.Errorf("%s %q (engine enforces: %v): refused %q, want %q", c.d, c.stmt, enforced, got, want)
			}
		}
	}
	msg := readOnlyRefusal("prod", "DROP TABLE t", pg, true).Error()
	if msg != "prod is read-only (read_only = true), so dbc did not run DROP" {
		t.Errorf("the message reads %q", msg)
	}
}

// roManagers is a writable and a read-only Manager on one file of drv's.
func roManagers(t *testing.T, drv string) (rw, ro *Manager) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "x.db")
	mgr := func(readOnly bool) *Manager {
		m := NewManager(&config.Config{MaxRows: 100, Connections: []config.Connection{
			{Name: "live", Driver: drv, DSN: file, Care: config.Care{ReadOnly: readOnly}}}})
		t.Cleanup(m.Close)
		return m
	}
	return mgr(false), mgr(true)
}

// The embedded engines, whichever way a write comes: dbc's own runs, a
// session's transaction, and the raw handle a script or a copy has.
func TestReadOnlyEmbedded(t *testing.T) {
	for _, drv := range []string{"sqlite", "bytdb"} {
		t.Run(drv, func(t *testing.T) {
			rw, ro := roManagers(t, drv)
			if _, err := ro.DB("live"); err == nil || !strings.Contains(err.Error(), "does not create one") {
				t.Fatalf("a missing file opened read-only: %v", err)
			}
			liveExec(t, rw, "CREATE TABLE t (id INTEGER PRIMARY KEY, a TEXT)", "INSERT INTO t VALUES (1, 'x')")
			readOnlyHolds(t, ro, "INSERT INTO t VALUES (2, 'y')", "SELECT count(*) FROM t")
			if r, err := rw.Run("live", "SELECT count(*) FROM t"); err != nil || r.Rows[0][0] != "1" {
				t.Errorf("the table holds %v (%v), want its one row", r, err)
			}
		})
	}
}

// readOnlyHolds tries write on the read-only connection live every way
// there is, and read, which must go on working: count returns "1".
func readOnlyHolds(t *testing.T, ro *Manager, write, count string) {
	t.Helper()
	ctx := context.Background()
	reads := func(when string) {
		t.Helper()
		if r, err := ro.Run("live", count); err != nil || len(r.Rows) != 1 || r.Rows[0][0] != "1" {
			t.Fatalf("%s: a read gives %+v, %v", when, r, err)
		}
	}
	reads("before")
	var refused *ReadOnlyError
	if _, err := ro.Run("live", write); !errors.As(err, &refused) {
		t.Errorf("Run: %v, want dbc's refusal", err)
	}
	sess, err := ro.Session(ctx, "live")
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	if _, err = sess.Run(ctx, write); !errors.As(err, &refused) {
		t.Errorf("Session.Run: %v, want dbc's refusal", err)
	}
	if sess.Stateful() {
		t.Error("a refused statement left the session marked stateful")
	}
	// inside a transaction, which the refusal does not end or abort
	for _, st := range []string{"BEGIN", count} {
		if _, err = sess.Run(ctx, st); err != nil {
			t.Fatalf("%s on a read-only session: %v", st, err)
		}
	}
	if _, err = sess.Run(ctx, write); !errors.As(err, &refused) {
		t.Errorf("in a transaction: %v, want dbc's refusal", err)
	}
	if _, err = sess.Run(ctx, count); err != nil {
		t.Errorf("the refusal broke the transaction: %v", err)
	}
	if _, err = sess.Run(ctx, "ROLLBACK"); err != nil {
		t.Error(err)
	}
	// the raw handle, past dbc's look at the text: on its own, prepared,
	// and in a transaction
	dbh, err := ro.DB("live")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = dbh.ExecContext(ctx, write); err == nil {
		t.Error("the raw handle wrote")
	}
	if st, err := dbh.PrepareContext(ctx, write); err == nil {
		if _, err = st.ExecContext(ctx); err == nil {
			t.Error("a prepared statement on the raw handle wrote")
		}
		_ = st.Close()
	}
	tx, err := dbh.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.ExecContext(ctx, write); err == nil {
		t.Error("a transaction on the raw handle wrote")
	}
	_ = tx.Rollback()
	reads("after")
}

// The live servers: the same, and what only they have — a write out of
// sight in a function or a procedure, and every session of the pool.
func TestLiveReadOnly(t *testing.T) {
	readOnly := func(c *config.Config) { c.Connections[0].Care.ReadOnly = true }
	t.Run("postgres", func(t *testing.T) {
		rw := liveMgr(t, "DBC_LIVE_PG_DSN", "postgres")
		liveExec(t, rw, "DROP TABLE IF EXISTS dbc_live_ro", "CREATE TABLE dbc_live_ro (id int)",
			"INSERT INTO dbc_live_ro VALUES (1)",
			"CREATE OR REPLACE FUNCTION dbc_live_ro_fn() RETURNS int LANGUAGE sql AS 'DELETE FROM dbc_live_ro RETURNING id'")
		defer liveExec(t, rw, "DROP FUNCTION dbc_live_ro_fn", "DROP TABLE dbc_live_ro")
		ro := liveMgr(t, "DBC_LIVE_PG_DSN", "postgres", readOnly)
		readOnlyHolds(t, ro, "INSERT INTO dbc_live_ro VALUES (2)", "SELECT count(*) FROM dbc_live_ro")
		if _, err := ro.Run("live", "SELECT dbc_live_ro_fn()"); err == nil || !strings.Contains(err.Error(), "read-only transaction") {
			t.Errorf("a function that deletes: %v, want the server's refusal", err)
		}
		// RESET ALL goes back to the startup parameter, not past it
		sess, err := ro.Session(context.Background(), "live")
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()
		if _, err = sess.Run(context.Background(), "RESET ALL"); err != nil {
			t.Fatal(err)
		}
		if r, err := sess.Run(context.Background(), "SHOW transaction_read_only"); err != nil || r.Rows[0][0] != "on" {
			t.Errorf("after RESET ALL: %+v, %v", r, err)
		}
		// the server's other databases are opened the same way
		if _, err := ro.Run("live/postgres", "CREATE TABLE dbc_live_ro (id int)"); !errors.As(err, new(*ReadOnlyError)) {
			t.Errorf("another database of it: %v, want dbc's refusal", err)
		}
		if r, err := ro.Run("live/postgres", "SHOW transaction_read_only"); err != nil || r.Rows[0][0] != "on" {
			t.Errorf("another database of it: %+v, %v", r, err)
		}
		// an analyze of a write is not tried
		p, err := ro.Explain(context.Background(), "live", "DELETE FROM dbc_live_ro", ExplainOptions{Analyze: true})
		if err != nil || !strings.Contains(strings.Join(p.Notes, "\n"), "live is read-only") {
			t.Errorf("explain analyze: %+v, %v", p, err)
		}
		if r, err := rw.Run("live", "SELECT count(*) FROM dbc_live_ro"); err != nil || r.Rows[0][0] != "1" {
			t.Errorf("the table was written to: %+v, %v", r, err)
		}
	})
	t.Run("mysql", func(t *testing.T) {
		rw := liveMgr(t, "DBC_LIVE_MYSQL_DSN", "mysql")
		liveExec(t, rw, "DROP TABLE IF EXISTS dbc_live_ro", "CREATE TABLE dbc_live_ro (id int)",
			"INSERT INTO dbc_live_ro VALUES (1)", "DROP PROCEDURE IF EXISTS dbc_live_ro_pr",
			"CREATE PROCEDURE dbc_live_ro_pr() DELETE FROM dbc_live_ro")
		defer liveExec(t, rw, "DROP PROCEDURE dbc_live_ro_pr", "DROP TABLE dbc_live_ro")
		ro := liveMgr(t, "DBC_LIVE_MYSQL_DSN", "mysql", readOnly)
		readOnlyHolds(t, ro, "INSERT INTO dbc_live_ro VALUES (2)", "SELECT count(*) FROM dbc_live_ro")
		if _, err := ro.Run("live", "CALL dbc_live_ro_pr()"); err == nil || !strings.Contains(err.Error(), "READ ONLY transaction") {
			t.Errorf("a procedure that deletes: %v, want the server's refusal", err)
		}
		if r, err := rw.Run("live", "SELECT count(*) FROM dbc_live_ro"); err != nil || r.Rows[0][0] != "1" {
			t.Errorf("the table was written to: %+v, %v", r, err)
		}
	})
}

// A test of a read-only connection to a file that is not there says so,
// where a writable one promises to make it.
func TestProbeReadOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "none.db")
	cc := config.Connection{Name: "a", Driver: "sqlite", DSN: path, Care: config.Care{ReadOnly: true}}
	if _, err := Probe(context.Background(), cc, 0); err == nil || !strings.Contains(err.Error(), "does not create one") {
		t.Errorf("probe: %v", err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("the probe made the file")
	}
}
