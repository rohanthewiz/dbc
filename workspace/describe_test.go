package workspace

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

// engineWorkspace is a workspace connected to a database of its own.
func engineWorkspace(t *testing.T, driver, dsn string) *Workspace {
	t.Helper()
	cfg := &config.Config{MaxRows: 1000, MaxDisplayRows: 2000, DefaultConnection: "x",
		Connections: []config.Connection{{Name: "x", Driver: driver, DSN: dsn}}}
	mgr := db.NewManager(cfg)
	t.Cleanup(mgr.Close)
	w := New(cfg, mgr, nil, Options{})
	t.Cleanup(w.Close)
	if ev := landed(w.Connect("x")); ev.Err != nil {
		t.Fatalf("connect: %v", ev.Err)
	}
	return w
}

// each runs statements that must not fail.
func each(t *testing.T, w *Workspace, stmts ...string) *RunDone {
	t.Helper()
	ev := run(t, w, stmts...)
	if ev.Err != nil {
		t.Fatalf("%s\n%v", strings.Join(stmts, ";\n"), ev.Err)
	}
	return ev
}

// describeOn is what every engine must answer alike: the types, the keys, and
// where a foreign key's value leads. q is the engine's quote for a name.
func describeOn(t *testing.T, w *Workspace, q string, prefix string) {
	name := func(s string) string { return q + prefix + s + q }
	owners, order, cats := name("owners"), name("Order Line"), name("cats")
	drop := func() {
		for _, tbl := range []string{cats, order, owners} {
			run(t, w, "DROP TABLE IF EXISTS "+tbl)
		}
	}
	drop()
	defer drop()
	each(t, w, "CREATE TABLE "+owners+" (id INT PRIMARY KEY, nick VARCHAR(40) UNIQUE)",
		"CREATE TABLE "+order+" (a INT NOT NULL, b VARCHAR(40) NOT NULL, note TEXT, PRIMARY KEY (a, b))",
		"CREATE TABLE "+cats+" (id INT PRIMARY KEY, owner_id INT, la INT, lb VARCHAR(40), name TEXT, "+
			"FOREIGN KEY (owner_id) REFERENCES "+owners+" (id), FOREIGN KEY (la, lb) REFERENCES "+order+" (a, b))")
	each(t, w, "INSERT INTO "+owners+" (id, nick) VALUES (7, 'O''Hara')",
		"INSERT INTO "+order+" (a, b, note) VALUES (1, 'x''y', 'the line')",
		"INSERT INTO "+cats+" (id, owner_id, la, lb, name) VALUES (1, 7, 1, 'x''y', 'Tom'), (2, NULL, 1, NULL, 'Kit')")

	r := each(t, w, "SELECT * FROM "+cats+" ORDER BY id").Result
	cols, ready := w.Describe(r)
	if ready || cols[0].Type == "" || cols[0].Key {
		t.Errorf("before the schema is read: %+v, ready %v", cols, ready)
	}
	if err := w.LoadCompletions(context.Background()); err != nil {
		t.Fatal(err)
	}
	cols, ready = w.Describe(r)
	if !ready || !cols[0].Key || cols[0].Marks() != "PK" || cols[4].Marks() != "" {
		t.Errorf("keys: %+v, ready %v", cols, ready)
	}
	if ref := cols[1].Ref; !strings.HasSuffix(ref, prefix+"owners.id") || !strings.HasSuffix(cols[1].To, prefix+"owners") || cols[1].Marks() != "↗" {
		t.Errorf("owner_id: %+v", cols[1])
	}
	if w := cols[1].Words(); !strings.HasPrefix(w, cols[1].Type+", → ") {
		t.Errorf("in words: %q", w)
	}
	if !strings.HasSuffix(cols[3].Ref, "Order Line.b") || !slices.Equal(cols[3].Of, []int{2, 3}) {
		t.Errorf("lb: %+v", cols[3])
	}

	// the row it points to, in a tab of its own
	before, _ := w.ResultTabs()
	follow := func(row, col int) *RunDone {
		t.Helper()
		st, err := w.Follow(r, row, col)
		if err != nil {
			t.Fatal(err)
		}
		ev := st.Job().(*RunDone)
		if ev.Err != nil {
			t.Fatal(ev.Err)
		}
		return ev
	}
	ev := follow(0, 1)
	if got := ev.Result.Rows; len(got) != 1 || got[0][1] != "O'Hara" {
		t.Errorf("%s: %v", ev.Result.Query, got)
	}
	after, cur := w.ResultTabs()
	if len(after) != len(before)+1 || !strings.HasSuffix(after[len(after)-1].Title, "owners 7") || cur != len(after)-1 {
		t.Errorf("tabs before %+v, after %+v", before, after)
	}
	if ev = follow(0, 2); len(ev.Result.Rows) != 1 || ev.Result.Rows[0][2] != "the line" {
		t.Errorf("%s: %v", ev.Result.Query, ev.Result.Rows)
	}
	// NULL points nowhere, and half a NULL key does neither
	for _, col := range []int{1, 2, 3} {
		l, ok := w.LinkAt(r, 1, col)
		if !ok || !strings.Contains(l.Why, "NULL") {
			t.Errorf("a NULL in column %d: %+v, %v", col, l, ok)
		}
		_, err := w.Follow(r, 1, col)
		refusal(t, err, Nothing)
	}
	_, err := w.Follow(r, 0, 4)
	refusal(t, err, Nothing)

	// half a key is no way to a row, and a name of its own hides none
	r = each(t, w, "SELECT la, c.owner_id AS boss, id + 1 AS nxt FROM "+cats+" c").Result
	if cols, _ = w.Describe(r); cols[0].Ref == "" || cols[0].To != "" || cols[1].To == "" || cols[2].Key {
		t.Errorf("a part of it: %+v", cols)
	}
	// a join's columns have types and no more
	r = each(t, w, "SELECT c.id, o.id FROM "+cats+" c JOIN "+owners+" o ON o.id = c.owner_id").Result
	if cols, ready = w.Describe(r); !ready || cols[0].Type == "" || cols[0].Key {
		t.Errorf("a join: %+v, ready %v", cols, ready)
	}
}

// literalsOn reads each value back by its literal: a WHERE with it, and one with
// the IN copied of its column, find the one row it came from. Then it takes the
// row away and has the INSERT copied of it make it again.
func literalsOn(t *testing.T, w *Workspace, table, columns, values string) {
	run(t, w, "DROP TABLE IF EXISTS "+table)
	defer run(t, w, "DROP TABLE IF EXISTS "+table)
	each(t, w, "CREATE TABLE "+table+" ("+columns+")", "INSERT INTO "+table+" VALUES ("+values+")")
	r := each(t, w, "SELECT * FROM "+table).Result
	cc, _ := w.cfg.ConnByName(r.Conn)
	for c, name := range r.Columns {
		lit := export.SQLLiteral(r, 0, c, sqlsplit.DialectOf(cc.Driver))
		ev := run(t, w, "SELECT "+name+" FROM "+table+" WHERE "+name+" = "+lit)
		if ev.Err != nil || len(ev.Result.Rows) != 1 {
			t.Errorf("%s (%s) %q as %s: %v, %v", name, r.Types[c], r.Rows[0][c], lit, ev.Err, ev.Result)
		}
		in, _, err := w.CopySQL(r, []int{0}, []int{c}, SQLIn, name)
		if err != nil {
			t.Fatal(err)
		}
		if ev = run(t, w, "SELECT "+name+" FROM "+table+" WHERE "+name+" "+in); ev.Err != nil || len(ev.Result.Rows) != 1 {
			t.Errorf("%s %s: %v, %v", name, in, ev.Err, ev.Result)
		}
	}
	ins, _, err := w.CopySQL(r, []int{0}, seq(len(r.Columns)), SQLInserts, "the row")
	if err != nil {
		t.Fatal(err)
	}
	each(t, w, "DELETE FROM "+table, strings.TrimSuffix(ins, ";\n"))
	if again := each(t, w, "SELECT * FROM "+table).Result; len(again.Rows) != 1 || !slices.Equal(again.Rows[0], r.Rows[0]) {
		t.Errorf("%s\nmade %q\nof   %q", ins, again.Rows, r.Rows)
	}
}

// seq is 0, 1, … n-1.
func seq(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i
	}
	return s
}

func TestDescribe(t *testing.T) {
	for driver, dsn := range map[string]string{"sqlite": memDSN(), "bytdb": t.TempDir() + "/x.bdb"} {
		t.Run(driver, func(t *testing.T) { describeOn(t, engineWorkspace(t, driver, dsn), `"`, "") })
	}
}

func TestLiteralsReadBack(t *testing.T) {
	t.Run("sqlite", func(t *testing.T) {
		literalsOn(t, engineWorkspace(t, "sqlite", memDSN()), "vals",
			"i INTEGER, r REAL, t TEXT, b BLOB, u, d DATETIME, dy DATE, n DECIMAL(10,2), yes BOOLEAN",
			`9007199254740993, 0.1, 'it''s \ here', X'ff00', X'fe', '2026-01-02 03:04:05', '2026-01-02', 12.5, TRUE`)
	})
	t.Run("bytdb", func(t *testing.T) {
		literalsOn(t, engineWorkspace(t, "bytdb", t.TempDir()+"/x.bdb"), "vals",
			"i INT PRIMARY KEY, t TEXT, yes BOOL, ts TIMESTAMPTZ, dy DATE, u UUID, f FLOAT8",
			`9007199254740993, E'it''s \\ here', TRUE, '2026-01-02T03:04:05Z', '2026-01-02', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 0.1`)
	})
}

func TestLiveDescribe(t *testing.T) {
	for _, e := range liveEngines {
		t.Run(e.driver, func(t *testing.T) {
			dsn := os.Getenv(e.env)
			if dsn == "" {
				t.Skip(e.env + " is not set")
			}
			w := engineWorkspace(t, e.driver, dsn)
			if e.driver == "mysql" {
				describeOn(t, w, "`", "dbc_live_ws_")
				literalsOn(t, w, "dbc_live_ws_vals", "i BIGINT, u BIGINT UNSIGNED, n DECIMAL(20,2), t TEXT, vc VARCHAR(20), b BLOB, vb VARBINARY(9), "+
					"bt BIT(3), dt DATETIME(3), ts TIMESTAMP NULL, dy DATE, tm TIME, y YEAR, e ENUM('a','b'), f DOUBLE, ti TINYINT(1)",
					`-5, 18446744073709551615, 123456789012345678.90, 'it''s \\ here', '007', X'ff00', 'abc', b'101', '2026-01-02 03:04:05.678', `+
						`'2026-01-02 03:04:05', '2026-01-02', '10:20:30', 2026, 'b', 0.1, 1`)
				return
			}
			describeOn(t, w, `"`, "dbc_live_ws_")
			literalsOn(t, w, "dbc_live_ws_vals", "i INT8, n NUMERIC(20,2), nan NUMERIC, t TEXT, b BYTEA, b2 BYTEA, yes BOOL, r REAL, f FLOAT8, inf FLOAT8, "+
				"ts TIMESTAMP, tz TIMESTAMPTZ, dy DATE, tm TIME, iv INTERVAL, u UUID, a INT[], ta TEXT[], j JSONB, bt BIT(3), ip INET, c CHAR(4), m MONEY",
				`-5, 123456789012345678.90, 'NaN', E'it''s \\ here', '\xff00', 'abc', TRUE, 0.1, 0.1, '-Infinity', '2026-01-02 03:04:05.678', '2026-01-02 03:04:05+02', `+
					`'2026-01-02', '10:20:30', '1 day 2 hours', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', '{1,2}', ARRAY['a,b', 'c"d'], '{"a": [1, "x\\y"]}', '101', '10.0.0.1', 'ab', 12.5`)
		})
	}
}
