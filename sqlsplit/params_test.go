package sqlsplit

import (
	"slices"
	"strings"
	"testing"
)

func TestParams(t *testing.T) {
	all := []Dialect{Postgres, MySQL, SQLite, Bytdb}
	for _, c := range []struct {
		sql  string
		want string // the names, in order
		in   []Dialect
	}{
		{"SELECT * FROM t WHERE id = :id AND n > $2 AND id <> :id", ":id $2 :id", all},
		{"SELECT :a::int, x::text, '1'::date, :b :: date", ":a :b", all},
		{"SELECT ':no', \"x:no\", $1 -- :no\n /* :no $3 */", "$1", all},
		{"INSERT INTO t (a,b) VALUES(:a,:b)", ":a :b", all},
		{"WITH x AS (SELECT :a) SELECT * FROM x LIMIT :n", ":a :n", all},
		{"SELECT a[1:2], a[lo:hi], a[:hi], a[ :hi ], a[b[1]:hi], (f(x))[:hi]", "", []Dialect{Postgres, Bytdb}},
		{"SELECT a[$1:$2], a[(:lo):(:hi)], a[f(:x)]", "$1 $2 :lo :hi :x", []Dialect{Postgres, Bytdb}},
		{"SELECT ARRAY[:a, :b], array [ [:c,1], [:d,2] ], a[1:n]", ":a :b :c :d", []Dialect{Postgres, Bytdb}},
		{"SELECT JSON_OBJECT('k':v, 'l': :v)", ":v", []Dialect{Postgres, MySQL}},
		{"SELECT j ? 'k', j ?| $1 FROM t", "$1", []Dialect{Postgres, Bytdb}},
		{"SELECT * FROM t WHERE a = ? AND b IN (?, ?)", "?1 ?2 ?3", []Dialect{MySQL, SQLite}},
		{"SELECT ?2, ?1", "?2 ?1", []Dialect{SQLite}},
		{"SELECT @v := 1, @v:=x, :a", ":a", []Dialect{MySQL}},
		{"SELECT 'it\\'s :no', :a", ":a", []Dialect{MySQL}},
		{"SELECT 'a\\', :a", ":a", []Dialect{Postgres, SQLite, Bytdb}},
		{"-- a note\nselect a$1, b$c FROM t", "", all},
		{"DO $$ BEGIN PERFORM :x; END $$", "", all},
		{"CREATE FUNCTION f(int) RETURNS int LANGUAGE sql RETURN $1 + 1", "", all},
		{"PREPARE p AS SELECT $1", "", all},
		{"EXPLAIN SELECT :a", ":a", all},
		{"EXPLAIN (GENERIC_PLAN) SELECT $1", "", []Dialect{Postgres}},
		{"SELECT 'é', :naïve, :b", ":naïve :b", all},
	} {
		for _, d := range c.in {
			var got []string
			for _, p := range d.Params(c.sql) {
				got = append(got, p.Name)
				if s := c.sql[p.Start:p.End]; s != p.Name && s != "?" {
					t.Errorf("%v: %q: %s is at %q", d, c.sql, p.Name, s)
				}
			}
			if g := strings.Join(got, " "); g != c.want {
				t.Errorf("%v: %q: got %q, want %q", d, c.sql, g, c.want)
			}
		}
	}
}

func TestBind(t *testing.T) {
	const sql = "SELECT :long_name, nope, :b, :long_name FROM t"
	for d, want := range map[Dialect]struct {
		sql  string
		args []string
	}{
		Postgres: {"SELECT $1, nope, $2, $1 FROM t", []string{":long_name", ":b"}},
		Bytdb:    {"SELECT $1, nope, $2, $1 FROM t", []string{":long_name", ":b"}},
		SQLite:   {"SELECT ?1, nope, ?2, ?1 FROM t", []string{":long_name", ":b"}},
		MySQL:    {"SELECT ?, nope, ?, ? FROM t", []string{":long_name", ":b", ":long_name"}},
	} {
		b := d.Bind(sql, d.Params(sql))
		if b.SQL != want.sql || !slices.Equal(b.Args, want.args) {
			t.Errorf("%v: %q %v", d, b.SQL, b.Args)
		}
		// every place that is the statement's own is found again
		for _, w := range []string{"SELECT", "nope", "FROM", " t"} {
			if got, at := b.Offset(strings.Index(b.SQL, w)), strings.Index(sql, w); got != at {
				t.Errorf("%v: %q is at %d, want %d", d, w, got, at)
			}
		}
		if got := b.Offset(len(b.SQL)); got != len(sql) {
			t.Errorf("%v: the end is at %d, want %d", d, got, len(sql))
		}
		if got := b.Offset(8); got != 7 && d != MySQL {
			t.Errorf("%v: inside the first parameter: %d", d, got)
		}
	}
	if b := Postgres.Bind("SELECT 1", nil); b.SQL != "SELECT 1" || b.Args != nil || b.Offset(3) != 3 {
		t.Errorf("no parameters: %+v", b)
	}
}
