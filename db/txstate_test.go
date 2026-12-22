package db

import (
	"context"
	"testing"

	"github.com/rohanthewiz/dbc/sqlsplit"
)

// txStep is a statement and what the session holds after it. fails is a
// statement expected to; state is Held.State.
type txStep struct {
	stmt  string
	tx    TxState
	state bool
	fails bool
}

func walkTx(t *testing.T, m *Manager, steps []txStep) {
	t.Helper()
	ctx := context.Background()
	s, err := m.Session(ctx, "live")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if h := s.Held(); h.Any() || h.Tx != TxNone {
		t.Errorf("a new session holds %+v", h)
	}
	for _, st := range steps {
		if _, err := s.Run(ctx, st.stmt); (err != nil) != st.fails {
			t.Fatalf("%s: %v", st.stmt, err)
		}
		if got, want := s.Held(), (Held{Tx: st.tx, State: st.state}); got != want {
			t.Errorf("after %q the session holds %+v, want %+v", st.stmt, got, want)
		}
	}
}

// The state is the engine's own, so a write that committed by itself leaves
// nothing, and an end that worked clears it. On bytdb this reads fields its
// driver does not export: a failure here after an upgrade means they moved
// (bytdbTx), and dbc has gone back to guessing.
func TestTxState(t *testing.T) {
	t.Run("sqlite", func(t *testing.T) {
		rw, _ := roManagers(t, "sqlite")
		walkTx(t, rw, []txStep{
			{stmt: "CREATE TABLE t (id INTEGER PRIMARY KEY, a TEXT)"},
			{stmt: "INSERT INTO t VALUES (1, 'x')"},
			{stmt: "SELECT * FROM t"},
			{stmt: "BEGIN", tx: TxOpen},
			{stmt: "INSERT INTO t VALUES (2, 'y')", tx: TxOpen},
			{stmt: "SELECT * FROM t", tx: TxOpen},
			{stmt: "SELEC", tx: TxOpen, fails: true},
			{stmt: "INSERT INTO t VALUES (2, 'z')", tx: TxOpen, fails: true},
			{stmt: "COMMIT"},
			{stmt: "SAVEPOINT a", tx: TxOpen}, // outside a transaction it opens one
			{stmt: "RELEASE a"},
			{stmt: "INSERT INTO t VALUES (2, 'z')", fails: true},
			{stmt: "BEGIN", tx: TxOpen},
			{stmt: "INSERT OR ROLLBACK INTO t VALUES (2, 'z')", fails: true}, // SQLite ended it
			{stmt: "CREATE TEMP TABLE tmp (a int)", state: true},
			{stmt: "SELECT 1", state: true},
		})
		// set ahead of its BEGIN, it must still be on inside: a probe between
		// the two would have ended in a ROLLBACK, which switches it off
		s, err := rw.Session(context.Background(), "live")
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		for _, q := range []string{"PRAGMA defer_foreign_keys = ON", "BEGIN", "PRAGMA defer_foreign_keys"} {
			res, err := s.Run(context.Background(), q)
			if err != nil {
				t.Fatalf("%s: %v", q, err)
			}
			if q == "PRAGMA defer_foreign_keys" && res.Rows[0][0] != "1" {
				t.Errorf("defer_foreign_keys inside the transaction = %v, want 1", res.Rows)
			}
		}
	})
	t.Run("bytdb", func(t *testing.T) {
		rw, ro := roManagers(t, "bytdb")
		walkTx(t, rw, []txStep{
			{stmt: "CREATE TABLE t (id INTEGER PRIMARY KEY, a TEXT)"},
			{stmt: "INSERT INTO t VALUES (1, 'x')"},
			{stmt: "BEGIN", tx: TxOpen},
			{stmt: "SELECT * FROM t", tx: TxOpen},
			{stmt: "BEGIN", tx: TxOpen}, // a notice there, not an error
			{stmt: "INSERT INTO t VALUES (1, 'x')", tx: TxFailed, fails: true},
			{stmt: "ROLLBACK"},
			{stmt: "COMMIT"},
		})
		// and through the read-only connection's guard
		walkTx(t, ro, []txStep{{stmt: "BEGIN", tx: TxOpen}, {stmt: "SELECT * FROM t", tx: TxOpen}, {stmt: "ROLLBACK"}})
	})
}

func TestLiveTxState(t *testing.T) {
	t.Run("postgres", func(t *testing.T) {
		m := liveMgr(t, "DBC_LIVE_PG_DSN", "postgres")
		defer liveExec(t, m, "DROP TABLE IF EXISTS dbc_live_tx")
		walkTx(t, m, []txStep{
			{stmt: "CREATE TABLE IF NOT EXISTS dbc_live_tx (id int PRIMARY KEY)"},
			{stmt: "INSERT INTO dbc_live_tx VALUES (1)"},
			{stmt: "BEGIN", tx: TxOpen},
			{stmt: "SELECT * FROM dbc_live_tx", tx: TxOpen},
			{stmt: "SELEC", tx: TxFailed, fails: true},
			{stmt: "ROLLBACK"},
			{stmt: "SELEC", fails: true},
			{stmt: "SET search_path = public", state: true},
		})
	})
	t.Run("mysql", func(t *testing.T) {
		m := liveMgr(t, "DBC_LIVE_MYSQL_DSN", "mysql")
		defer liveExec(t, m, "DROP TABLE IF EXISTS dbc_live_tx")
		walkTx(t, m, []txStep{
			{stmt: "CREATE TABLE IF NOT EXISTS dbc_live_tx (id int PRIMARY KEY)"},
			{stmt: "INSERT INTO dbc_live_tx VALUES (1)"},
			{stmt: "START TRANSACTION", tx: TxOpen},
			{stmt: "SELECT * FROM dbc_live_tx", tx: TxOpen},
			{stmt: "SELEC", tx: TxOpen, fails: true},
			{stmt: "CREATE TABLE IF NOT EXISTS dbc_live_tx (id int)"}, // commits it
			{stmt: "SET autocommit = 0", state: true},
			{stmt: "INSERT INTO dbc_live_tx VALUES (2)", tx: TxOpen, state: true}, // no BEGIN in sight
			{stmt: "ROLLBACK", state: true},
		})
	})
	// a deadlock rolls the victim's whole transaction back, which its error
	// does not say in a flag
	t.Run("mysql deadlock", func(t *testing.T) {
		m := liveMgr(t, "DBC_LIVE_MYSQL_DSN", "mysql")
		liveExec(t, m, "DROP TABLE IF EXISTS dbc_live_dead", "CREATE TABLE dbc_live_dead (id int PRIMARY KEY, n int)",
			"INSERT INTO dbc_live_dead VALUES (1, 0), (2, 0)")
		defer liveExec(t, m, "DROP TABLE dbc_live_dead")
		ctx := context.Background()
		var ss [2]*Session
		for i := range ss {
			s, err := m.Session(ctx, "live")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			ss[i] = s
			for _, q := range []string{"BEGIN", []string{"UPDATE dbc_live_dead SET n = 1 WHERE id = 1", "UPDATE dbc_live_dead SET n = 1 WHERE id = 2"}[i]} {
				if _, err = s.Run(ctx, q); err != nil {
					t.Fatal(err)
				}
			}
		}
		other := make(chan error, 1)
		go func() {
			_, err := ss[0].Run(ctx, "UPDATE dbc_live_dead SET n = 2 WHERE id = 2")
			other <- err
		}()
		_, err := ss[1].Run(ctx, "UPDATE dbc_live_dead SET n = 2 WHERE id = 1")
		first := <-other
		if (err == nil) == (first == nil) {
			t.Fatalf("no deadlock with one victim: %v / %v", first, err)
		}
		for i, e := range []error{first, err} {
			want := TxOpen
			if e != nil {
				want = TxNone
			}
			if got := ss[i].Held().Tx; got != want {
				t.Errorf("session %d (%v) holds %v, want %v", i, e, got, want)
			}
		}
	})
}

func TestLeavesOf(t *testing.T) {
	const pg, my, lite = sqlsplit.Postgres, sqlsplit.MySQL, sqlsplit.SQLite
	for _, c := range []struct {
		d    sqlsplit.Dialect
		stmt string
		want leaves
	}{
		{pg, "SELECT 1", leavesNothing}, {pg, "INSERT INTO t VALUES (1)", leavesNothing}, {pg, "BEGIN", leavesNothing},
		{pg, "WITH d AS (DELETE FROM t RETURNING *) SELECT * FROM d", leavesNothing},
		{pg, "CREATE TABLE temp_log (a int)", leavesNothing}, {pg, "CREATE TEMP TABLE t (a int)", leavesState},
		{pg, "CREATE LOCAL TEMPORARY TABLE t (a int)", leavesState},
		{pg, "SELECT * INTO u FROM t", leavesNothing}, {pg, "SELECT * INTO TEMP u FROM t", leavesState},
		{pg, "SET search_path = x", leavesState}, {pg, "SET LOCAL search_path = x", leavesNothing},
		{pg, "SET TRANSACTION READ ONLY", leavesNothing}, {pg, "SELECT pg_advisory_lock(1)", leavesState},
		{pg, "LOCK TABLE t", leavesNothing}, {my, "LOCK TABLES t WRITE", leavesState},
		{pg, "PREPARE p AS SELECT 1", leavesState}, {pg, "EXPLAIN ANALYZE DELETE FROM t", leavesNothing},
		{pg, "CALL p()", leavesMaybe}, {pg, "DO $$ BEGIN END $$", leavesMaybe}, {pg, "FROBNICATE", leavesMaybe},
		{my, "SELECT 1 INTO @v", leavesState}, {my, "SET GLOBAL x = 1", leavesNothing}, {my, "SET @v = 1", leavesState},
		{lite, "PRAGMA foreign_keys = ON", leavesState}, {lite, "PRAGMA foreign_keys", leavesNothing},
		{lite, "INSERT INTO t VALUES (1); CREATE TEMP TABLE x (a)", leavesState},
	} {
		if got := leavesOf(c.stmt, c.d); got != c.want {
			t.Errorf("%v leavesOf(%q) = %d, want %d", c.d, c.stmt, got, c.want)
		}
	}
}

// A driver that stops saying falls back to the text, cautiously.
func TestGuessTx(t *testing.T) {
	if st, known := driverTx(struct{ status string }{}); known || st != TxMaybe {
		t.Errorf("an unknown driver reads as %v, known %v", st, known)
	}
	if st, known := mysqlTx(&struct{ status string }{}); known || st != TxMaybe {
		t.Errorf("a renamed field reads as %v, known %v", st, known)
	}
	st := TxNone
	for _, c := range []struct {
		stmt string
		want TxState
	}{{"SELECT 1", TxNone}, {"INSERT INTO t VALUES (1)", TxMaybe}, {"SELECT 1", TxMaybe}, {"ROLLBACK TO a", TxMaybe}, {"ROLLBACK", TxNone}, {"BEGIN", TxMaybe}, {"COMMIT", TxNone}} {
		if st = guessTx(st, c.stmt, nil, sqlsplit.MySQL); st != c.want {
			t.Errorf("after %q: %v, want %v", c.stmt, st, c.want)
		}
	}
}
