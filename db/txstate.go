package db

import (
	"context"
	"reflect"
	"strings"
	"time"

	pgxstdlib "github.com/jackc/pgx/v5/stdlib"

	"github.com/rohanthewiz/dbc/explain"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

// WHAT A SESSION HOLDS (N-357). A pinned session can hold two things a
// close would lose: an open transaction, and state of its own (a SET, a
// temp table, a lock). The UIs show the first with Commit and Rollback
// beside it, and ask before a close, a switch or a quit when there is
// either (Held). Until now both were one guess, "anything but a plain read
// ran here", so an autocommitted INSERT was asked about for the rest of the
// session.
//
// The transaction is asked of the engine after each statement, which also
// sees what no reading of the text could: MySQL under autocommit = 0, a DDL's
// implicit commit, a deadlock's rollback, a SAVEPOINT that opened one on
// SQLite.
//
//	engine     who knows                                       cost
//	────────   ─────────────────────────────────────────────   ─────────────
//	Postgres   pgconn's TxStatus, from every ReadyForQuery      none
//	MySQL      the server's IN_TRANS flag, sent with every      none; a ping
//	           OK packet; the driver keeps it in a field it     after an error
//	           does not export                                  in one
//	bytdb      its session's fields, not exported either        none
//	SQLite     BEGIN, which it refuses inside a transaction     two statements
//	           (a BEGIN that works is rolled back at once: it   in memory, only
//	           takes no lock and writes nothing)                when it may have
//	                                                            changed
//
// The two unexported fields are read by reflection, which can look and not
// touch. A driver version that renames one costs only the certainty:
// guessTx then says "may hold one" from the text, as dbc always did.
// TestTxState and its live twin fail when that happens.
type TxState uint8

const (
	TxNone   TxState = iota
	TxOpen           // a transaction is open
	TxFailed         // one is open and has failed: only a rollback is left (Postgres, bytdb)
	TxMaybe          // the engine did not say, and the statements leave it possible
)

// Held is what a close of the session would lose.
type Held struct {
	Tx    TxState
	State bool // settings, locks, temp tables, prepared statements
}

// Any reports whether a close loses anything. A failed transaction is
// nothing to lose: its work is undone already. A CALL or a DO, whose text
// does not say what it left, does not count either: a question that is
// nearly always about nothing teaches the user to answer it unread.
// Stateful does count it, where erring costs nobody a click.
func (h Held) Any() bool { return h.Tx == TxOpen || h.Tx == TxMaybe || h.State }

// What says it after "the session", for a question: "has an open
// transaction". "" when there is nothing.
func (h Held) What() string {
	switch {
	case h.Tx == TxOpen:
		return "has an open transaction"
	case h.Tx == TxMaybe:
		return "may hold a transaction"
	case h.State:
		return "has settings, locks or temp tables of its own"
	case h.Tx == TxFailed:
		return "has a failed transaction"
	}
	return ""
}

// Word is the transaction in a word or two, for the mark a UI shows while
// there is one; "" for none.
func (h Held) Word() string {
	switch h.Tx {
	case TxOpen:
		return "transaction open"
	case TxFailed:
		return "transaction failed"
	case TxMaybe:
		return "transaction?"
	}
	return ""
}

// Loss is what a close does to it, after "closing": "rolls it back".
func (h Held) Loss() string {
	if h.Tx == TxNone || h.Tx == TxFailed {
		return "loses them"
	}
	return "rolls it back"
}

// Gone says what a close did, for the log: "its open transaction was rolled
// back". "" when nothing was held.
func (h Held) Gone() string {
	var out []string
	switch h.Tx {
	case TxOpen:
		out = append(out, "its open transaction was rolled back")
	case TxMaybe:
		out = append(out, "any open transaction was rolled back")
	case TxFailed:
		out = append(out, "its failed transaction ended")
	}
	if h.State {
		out = append(out, "its settings, locks and temp tables are gone")
	}
	return strings.Join(out, ", and ")
}

// Held is what the session holds, as of its last statement.
func (s *Session) Held() Held { return Held{Tx: s.tx, State: s.state} }

// settle brings what the session holds up to date after a statement, ""
// for dbc's own. On a connection that died it changes nothing: what was
// held when it did is what Classify must report as lost.
func (s *Session) settle(stmt string, err error) {
	if !s.alive() {
		return
	}
	d := s.m.dialect(s.name)
	if err == nil {
		switch leavesOf(stmt, d) {
		case leavesState:
			s.state = true
		case leavesMaybe:
			s.unsure = true
		}
	}
	s.tx = s.readTx(stmt, err, d)
}

// readTx asks the engine whether a transaction is open.
func (s *Session) readTx(stmt string, err error, d sqlsplit.Dialect) TxState {
	if d == sqlsplit.SQLite {
		// Asked only when the answer may have changed: with none open, after
		// a BEGIN or a SAVEPOINT, the two that open one; with one open, after
		// anything but a read that worked. Not merely to save the probe: its
		// ROLLBACK would switch off a PRAGMA defer_foreign_keys set ahead of
		// the BEGIN it is meant for, as any ROLLBACK does.
		if s.tx == TxNone && !opensTx(stmt, d) || s.tx != TxNone && err == nil && (stmt == "" || isRead(stmt, d)) {
			return s.tx
		}
		return s.probeSQLite()
	}
	if d == sqlsplit.MySQL && err != nil && s.tx != TxNone {
		// an error carries no flags, and some (a deadlock) end the
		// transaction: a ping's answer brings them up to date. The limit is
		// generous because the driver closes a connection whose ping timed
		// out, which would lose the very transaction asked about.
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = s.conn.PingContext(ctx)
	}
	st, known := TxMaybe, false
	_ = s.conn.Raw(func(dc any) error {
		st, known = driverTx(dc)
		return nil
	})
	if !known {
		return guessTx(s.tx, stmt, err, d)
	}
	return st
}

// driverTx reads a driver connection's transaction state; known is false
// when it does not say.
func driverTx(dc any) (st TxState, known bool) {
	switch c := dc.(type) {
	case *pgxstdlib.Conn:
		switch c.Conn().PgConn().TxStatus() {
		case 'I':
			return TxNone, true
		case 'T':
			return TxOpen, true
		case 'E':
			return TxFailed, true
		}
		return TxMaybe, false
	case *mysqlKillConn:
		return mysqlTx(c.inner)
	case *guardConn:
		return bytdbTx(c.inner)
	}
	return bytdbTx(dc)
}

// mysqlInTrans is SERVER_STATUS_IN_TRANS of the MySQL protocol.
const mysqlInTrans = 1

func mysqlTx(dc any) (TxState, bool) {
	f := field(reflect.ValueOf(dc), "status")
	if f.Kind() != reflect.Uint16 {
		return TxMaybe, false
	}
	if f.Uint()&mysqlInTrans != 0 {
		return TxOpen, true
	}
	return TxNone, true
}

func bytdbTx(dc any) (TxState, bool) {
	sess := field(reflect.ValueOf(dc), "sess")
	tx, aborted := field(sess, "tx"), field(sess, "aborted")
	switch {
	case tx.Kind() != reflect.Pointer || aborted.Kind() != reflect.Bool:
		return TxMaybe, false
	case tx.IsNil():
		return TxNone, true
	case aborted.Bool():
		return TxFailed, true
	}
	return TxOpen, true
}

// field is the named field of the struct v points to, the zero Value (of
// Kind Invalid) when v is no such thing.
func field(v reflect.Value, name string) reflect.Value {
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return reflect.Value{}
	}
	return v.FieldByName(name)
}

// opensTx reports whether stmt, or a statement of it, can open a transaction
// on SQLite.
func opensTx(stmt string, d sqlsplit.Dialect) bool {
	for _, st := range d.Split(stmt) {
		if v := d.Verbs(st.Text).Main; v == "begin" || v == "savepoint" {
			return true
		}
	}
	return false
}

// probeSQLite asks by trying: inside a transaction SQLite refuses a BEGIN,
// and the refusal changes nothing. It has a context of its own, since the
// run's may be the canceled one that brought us here.
func (s *Session) probeSQLite() TxState {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := s.conn.ExecContext(ctx, "BEGIN"); err != nil {
		if strings.Contains(err.Error(), "within a transaction") {
			return TxOpen
		}
		return TxMaybe
	}
	if _, err := s.conn.ExecContext(ctx, "ROLLBACK"); err != nil {
		return TxMaybe
	}
	return TxNone
}

// guessTx is the state from the text alone, for a driver that does not say:
// cautious, so that only an end that worked clears it.
func guessTx(was TxState, stmt string, err error, d sqlsplit.Dialect) TxState {
	if stmt == "" || err != nil || isRead(stmt, d) {
		return was
	}
	switch d.Verbs(stmt).Main {
	case "commit", "end", "abort":
		return TxNone
	case "rollback":
		if d.HasKeyword(stmt, "to") {
			return was
		}
		return TxNone
	}
	return TxMaybe
}

// leaves is what a statement leaves on its session once it is done, its
// transaction aside.
type leaves uint8

const (
	leavesNothing leaves = iota
	leavesMaybe          // the text does not say: a CALL, a DO, a verb dbc does not know
	leavesState          // a setting, a lock, a temp table
)

// stateVerbs leave something on the session; plainVerbs leave nothing
// there, whatever they do to the database. CREATE, SET, SELECT, LOCK and
// EXPLAIN depend on what follows (leavesOf). Neither list: leavesMaybe.
var (
	stateVerbs = map[string]bool{
		"prepare": true, "listen": true, "declare": true, "attach": true, "load": true, "use": true,
		"handler": true, "pragma": true,
	}
	plainVerbs = map[string]bool{
		"insert": true, "update": true, "delete": true, "merge": true, "replace": true, "truncate": true, "copy": true,
		"drop": true, "alter": true, "rename": true, "comment": true, "grant": true, "revoke": true,
		"analyze": true, "vacuum": true, "reindex": true, "refresh": true, "cluster": true, "checkpoint": true,
		"optimize": true, "repair": true, "import": true,
		"begin": true, "start": true, "commit": true, "end": true, "rollback": true, "abort": true,
		"savepoint": true, "release": true, "fetch": true, "move": true, "close": true, "deallocate": true,
		"unlisten": true, "notify": true, "unlock": true, "reset": true, "discard": true, "detach": true, "kill": true,
	}
)

// leavesOf reads what stmt leaves. A text of several statements (SQLite's
// driver runs one) leaves the most any of them does.
func leavesOf(stmt string, d sqlsplit.Dialect) leaves {
	most := leavesNothing
	for _, st := range d.Split(stmt) {
		most = max(most, leavesOne(st.Text, d))
	}
	return most
}

func leavesOne(stmt string, d sqlsplit.Dialect) leaves {
	switch effectOf(stmt, d) {
	case effectNone:
		return leavesNothing
	case effectSession:
		return leavesState
	}
	v := d.Verbs(stmt)
	main := stmt[v.MainAt:]
	words := d.Words(main)
	// has reports whether one of the first n words past the verb is any of
	// want, and state is that as an answer
	has := func(n int, want ...string) bool {
		for i := 1; i < len(words) && i <= n; i++ {
			for _, w := range want {
				if words[i].Text == w {
					return true
				}
			}
		}
		return false
	}
	state := func(yes bool) leaves {
		if yes {
			return leavesState
		}
		return leavesNothing
	}
	switch {
	case v.Main == "explain":
		if inner, _, ok := explain.Strip(main); ok {
			return leavesOne(inner, d)
		}
		return leavesMaybe
	case v.Main == "create": // CREATE [OR REPLACE] [LOCAL] TEMP …
		return state(has(3, "temp", "temporary"))
	case v.Main == "set": // SET LOCAL and SET TRANSACTION end with the transaction
		return state(!has(1, "local", "transaction", "constraints") && !changesServer(main, d))
	case v.Main == "lock": // MySQL's is held until UNLOCK, Postgres's by the transaction
		return state(d == sqlsplit.MySQL)
	case v.Main == "select" || v.Main == "with" || v.Main == "values" || v.Main == "table":
		// a SELECT that is no plain read: a writing CTE, or an INTO, which
		// fills a variable on MySQL and makes a table on Postgres
		if d == sqlsplit.MySQL {
			return state(!d.HasKeyword(main, "outfile") && !d.HasKeyword(main, "dumpfile"))
		}
		return state(d.HasKeyword(main, "into") && (d.HasKeyword(main, "temp") || d.HasKeyword(main, "temporary")))
	case stateVerbs[v.Main]:
		return leavesState
	case plainVerbs[v.Main]:
		return leavesNothing
	}
	return leavesMaybe
}

// EndTx is the statement that ends the open transaction. COMMIT and
// ROLLBACK are spelled the same on every engine dbc speaks.
func EndTx(commit bool) string {
	if commit {
		return "COMMIT"
	}
	return "ROLLBACK"
}
