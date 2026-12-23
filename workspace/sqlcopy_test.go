package workspace

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/model"
)

func TestCopySQL(t *testing.T) {
	w := newTestWorkspace(t)
	each(t, w, `CREATE TABLE "Order Line" (id INTEGER PRIMARY KEY, "group" TEXT)`, `INSERT INTO "Order Line" VALUES (1, 'a'), (2, NULL), (3, 'a'), (4, 'it''s')`)
	copied := func(sql string, form SQLForm, rows, cols []int) (string, string) {
		t.Helper()
		got, said, err := w.CopySQL(each(t, w, sql).Result, rows, cols, form, "it")
		if err != nil {
			t.Fatal(err)
		}
		return got, said
	}

	// in the order of the rows given, by the table's own names and quoted
	if err := w.LoadCompletions(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, said := copied(`SELECT id AS n, o."group" FROM "Order Line" o`, SQLInserts, []int{3, 1}, []int{1, 0})
	if want := "INSERT INTO \"Order Line\" (\"group\", id) VALUES ('it''s', 4);\nINSERT INTO \"Order Line\" (\"group\", id) VALUES (NULL, 2);\n"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if said != `it as INSERTs into "Order Line"` {
		t.Errorf("said %q", said)
	}
	got, said = copied("SELECT c.id, c.name FROM cats c JOIN cats d ON d.id = c.id ORDER BY 1", SQLInserts, []int{0}, []int{0})
	if got != "INSERT INTO table_name (id) VALUES (1);\n" || !strings.Contains(said, "put the table's name in") {
		t.Errorf("a join's: %s, %s", got, said)
	}

	// each value once, no NULL
	got, said = copied(`SELECT "group" FROM "Order Line"`, SQLIn, []int{0, 1, 2, 3}, []int{0})
	if got != "IN ('a', 'it''s')" || said != "it as IN (…), 2 values, NULLs left out" {
		t.Errorf("%s, %s", got, said)
	}
	if got, said = copied(`SELECT id FROM "Order Line"`, SQLIn, []int{1}, []int{0}); got != "IN (2)" || said != "it as IN (…), 1 value" {
		t.Errorf("%s, %s", got, said)
	}
	r := each(t, w, `SELECT "group" FROM "Order Line"`).Result
	if _, _, err := w.CopySQL(r, []int{1}, []int{0}, SQLIn, "it"); err == nil || !strings.Contains(err.Error(), "only NULLs") {
		t.Errorf("of NULLs alone: %v", err)
	}
	if _, _, err := w.CopySQL(r, nil, []int{0}, SQLInserts, "it"); err == nil {
		t.Error("of no rows")
	}

	// a long list goes on in lines that can be read
	long := &model.Result{Conn: demo, Columns: []string{"v"}}
	for i := range 200 {
		long.Rows, long.Raw = append(long.Rows, []string{fmt.Sprint(1000 + i)}), append(long.Raw, []any{int64(1000 + i)})
	}
	got, _, _ = w.CopySQL(long, seq(200), []int{0}, SQLIn, "it")
	lines := strings.Split(got, "\n")
	for _, l := range lines {
		if len(l) > inWidth+2 {
			t.Errorf("a line of %d: %s", len(l), l)
		}
	}
	if len(lines) != 13 || strings.Count(got, ",") != 199 {
		t.Errorf("%d lines:\n%s", len(lines), got)
	}
}
