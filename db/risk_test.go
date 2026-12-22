package db

import (
	"testing"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

func TestAskFirst(t *testing.T) {
	const pg, my, lite = sqlsplit.Postgres, sqlsplit.MySQL, sqlsplit.SQLite
	const writes = "may change the database"
	for _, c := range []struct {
		d          sqlsplit.Dialect
		stmt       string
		risky, all string
	}{
		{pg, "DELETE FROM t", "DELETE with no WHERE", "DELETE with no WHERE"},
		{pg, "DELETE FROM t WHERE id = 1", "", writes},
		{pg, "UPDATE t SET a = 1", "UPDATE with no WHERE", "UPDATE with no WHERE"},
		{pg, "UPDATE t SET a = 1 WHERE id = 1", "", writes},
		{pg, "WITH d AS (DELETE FROM t RETURNING *) SELECT * FROM d WHERE id = 1", "DELETE with no WHERE", "DELETE with no WHERE"},
		{pg, "DROP TABLE t", "DROP", "DROP"},
		{pg, "/* tidy */ drop index i", "DROP", "DROP"},
		{pg, "TRUNCATE t", "TRUNCATE", "TRUNCATE"},
		{pg, "ALTER TABLE t DROP COLUMN a", "ALTER … DROP", "ALTER … DROP"},
		{pg, "ALTER TABLE t DROP a", "ALTER … DROP", "ALTER … DROP"},
		{my, "ALTER TABLE t DROP PARTITION p0", "ALTER … DROP", "ALTER … DROP"},
		{pg, "ALTER TABLE t DROP CONSTRAINT c", "", writes},
		{pg, "ALTER TABLE t ALTER COLUMN a DROP NOT NULL", "", writes},
		{pg, "ALTER TABLE t ADD COLUMN a int", "", writes},
		{pg, "EXPLAIN ANALYZE DELETE FROM t", "EXPLAIN ANALYZE runs it: DELETE with no WHERE", "EXPLAIN ANALYZE runs it: DELETE with no WHERE"},
		{pg, "EXPLAIN DELETE FROM t", "", ""},
		{pg, "INSERT INTO t VALUES (1)", "", writes},
		{pg, "CREATE TABLE t (a int)", "", writes},
		{pg, "CALL p()", "", writes},
		{pg, "SELECT * INTO u FROM t", "", writes},
		{pg, "SELECT 'DROP TABLE t'", "", ""},
		{pg, "SELECT * FROM t", "", ""},
		{pg, "BEGIN", "", ""}, {pg, "COMMIT", "", ""}, {pg, "SET search_path = x", "", ""},
		{pg, "BEGIN READ WRITE", "", ""}, // opens the way for a write, and is none
		{my, "SELECT 1 INTO @v", "", ""},
		{lite, "PRAGMA table_info(t)", "", ""},
		{lite, "PRAGMA user_version = 3", "", writes},
		{lite, "SELECT 1; DELETE FROM t", "DELETE with no WHERE", "DELETE with no WHERE"},
	} {
		// "" is the default, as a config that never chose has it
		for level, want := range map[string]string{"": c.risky, config.ConfirmRisky: c.risky, config.ConfirmAll: c.all, config.ConfirmOff: ""} {
			if got := AskFirst(c.stmt, c.d, level); got != want {
				t.Errorf("%v AskFirst(%q, %q) = %q, want %q", c.d, c.stmt, level, got, want)
			}
		}
	}
}
