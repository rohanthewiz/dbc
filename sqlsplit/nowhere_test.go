package sqlsplit

import (
	"slices"
	"strings"
	"testing"
)

func TestNoWhere(t *testing.T) {
	for _, c := range []struct {
		d    Dialect
		sql  string
		want string // the verbs, space separated
	}{
		{Generic, "DELETE FROM t", "delete"},
		{Generic, "delete from t where id = 1", ""},
		{Generic, "UPDATE t SET a = 1", "update"},
		{Generic, "UPDATE t SET a = 1\nWHERE id = 1", ""},
		{Generic, `DELETE FROM "t" AS "x" WHERE "x".id = 1`, ""},
		{Generic, "UPDATE t SET a = 1 FROM u WHERE u.id = t.id", ""},
		{Generic, "SELECT * FROM t", ""},
		{Generic, "INSERT INTO t SELECT * FROM u", ""},
		{Generic, "TRUNCATE t", ""},
		{Generic, "DELETE FROM t LIMIT 10", "delete"},

		// a WHERE that is not the statement's own
		{Generic, "DELETE FROM t -- WHERE id = 1", "delete"},
		{Generic, "DELETE FROM t /* WHERE id = 1 */", "delete"},
		{Generic, "UPDATE t SET a = ' WHERE '", "update"},
		{Generic, "UPDATE t SET a = (SELECT b FROM u WHERE u.id = 1)", "update"},
		{Generic, "UPDATE t SET a = (SELECT b FROM u WHERE u.id = 1) WHERE id = 2", ""},
		{Generic, `UPDATE t SET "where" = 1`, "update"},
		{MySQL, "UPDATE t SET `where` = 1", "update"},
		{MySQL, "UPDATE t SET t.where = 1", "update"},
		{MySQL, "UPDATE t SET t . /* x */ where = 1", "update"},
		{MySQL, "UPDATE t SET a = @where", "update"},
		{MySQL, "DELETE FROM t # WHERE id = 1", "delete"},
		{MySQL, "DELETE FROM t /*! WHERE id = 1 */", "delete"}, // a needless question, the safe way round
		{MySQL, `UPDATE t SET a = 'it\' WHERE id = 1'`, "update"},
		{Postgres, `UPDATE t SET a = 'c:\' WHERE id = 1`, ""},
		{Postgres, "UPDATE t SET a = $$ WHERE $$", "update"},
		{Postgres, "UPDATE t SET a = :where", "update"},
		{Postgres, "DELETE FROM t RETURNING id AS where", "delete"},
		{Postgres, "DELETE FROM t RETURNING (SELECT 1 WHERE true)", "delete"},
		{SQLite, "UPDATE t SET a = 1; SELECT 1 WHERE 1", "update"},

		// CTEs: each write by its own WHERE, not the SELECT's or a sibling's
		{Postgres, "WITH d AS (DELETE FROM t RETURNING *) SELECT * FROM d WHERE id = 1", "delete"},
		{Postgres, "WITH d AS (DELETE FROM t WHERE id = 1 RETURNING *) SELECT * FROM d", ""},
		{Postgres, "WITH a AS (UPDATE t SET x = 1), b AS (SELECT 1 WHERE true) DELETE FROM u", "update delete"},
		{Postgres, "WITH a AS (SELECT 1 WHERE true) DELETE FROM u", "delete"},
		{Postgres, "WITH a AS (SELECT 1) (DELETE FROM u) ", "delete"},
	} {
		if got := strings.Join(c.d.NoWhere(c.sql), " "); got != c.want {
			t.Errorf("%v NoWhere(%q) = %q, want %q", c.d, c.sql, got, c.want)
		}
	}
}

// FuzzNoWhere holds NoWhere to the direction that matters: whatever text is
// put where a WHERE cannot be the statement's own (a comment, a string, a
// quoted name, parentheses), a DELETE of the whole table is still one.
func FuzzNoWhere(f *testing.F) {
	for _, s := range []string{
		"", " WHERE id = 1", "where", "a' WHERE '", `\' WHERE id = 1 -- `, "*/ WHERE 1 /*", "x) WHERE (y", "$$ WHERE $$",
		"/* WHERE", "-- WHERE\n", "`where`", "t.where", "@where", "SELECT 1 WHERE (1) = 1", "/*! WHERE 1 */", "\xff WHERE", "E'\\' WHERE '",
	} {
		for d := range Bytdb + 1 {
			f.Add(s, uint8(d))
		}
	}
	f.Fuzz(func(t *testing.T, s string, dn uint8) {
		d := Dialect(dn % uint8(Bytdb+1))
		// any text at all: it answers, and only for an UPDATE or a DELETE
		for _, v := range d.NoWhere(s) {
			if low := strings.ToLower(s); !strings.Contains(low, v) {
				t.Fatalf("%v NoWhere(%q) found a %s", d, s, v)
			}
		}
		// a statement with no WHERE in it anywhere never seems to have one
		if !strings.Contains(strings.ToLower(s), "where") && d.hasWhere("DELETE FROM t "+s, 0) {
			t.Fatalf("%v: a WHERE seen in %q", d, s)
		}
		held := map[string]string{
			"a string":       "'" + strings.NewReplacer("'", "", `\`, "").Replace(s) + "'",
			"a line comment": "-- " + strings.NewReplacer("\n", " ", "\r", " ").Replace(s) + "\n",
		}
		// neither can close the comment early, nor open one inside it
		if !strings.Contains(s, "*/") && !strings.Contains(s, "/*") && !strings.HasSuffix(s, "/") && !strings.HasSuffix(s, "*") {
			held["a block comment"] = "/* " + s + " */"
		}
		// parentheses hold what is balanced: anything that leaves its own
		// quote, comment or paren open would swallow the closing one, and
		// the engine would refuse the statement
		if !strings.ContainsAny(s, "()'\"`$[]#\\/-*") {
			held["a subquery"] = "(SELECT 1 " + s + ")"
		}
		for what, text := range held {
			for _, sql := range []string{"DELETE FROM t " + text, "UPDATE t SET a = 1 " + text} {
				if got := d.NoWhere(sql); !slices.Equal(got, []string{strings.ToLower(sql[:6])}) {
					t.Fatalf("%v: a WHERE inside %s counted: NoWhere(%q) = %q", d, what, sql, got)
				}
			}
			if sql := "DELETE FROM t " + text + " WHERE id = 1"; len(d.NoWhere(sql)) != 0 {
				t.Fatalf("%v: the WHERE after %s was not seen: %q", d, what, sql)
			}
		}
	})
}
