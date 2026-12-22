package learn

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// The course tests: every lesson file loads, every exercise's solution
// passes its own check and is well-posed (non-empty, deterministic in
// order, a change that changes something), and every example runs. A
// lesson author runs `go test ./learn/` and gets told, per exercise, what
// is wrong with it.

func course(t *testing.T) *Course {
	t.Helper()
	c, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return c
}

func TestCourseLoads(t *testing.T) {
	c := course(t)
	if len(c.Chapters) == 0 || len(c.Exercises()) == 0 {
		t.Fatalf("an empty course: %d chapters, %d exercises", len(c.Chapters), len(c.Exercises()))
	}
	// every lesson file is in course.toml: one left out would never show
	listed := map[string]bool{}
	for _, l := range c.Lessons() {
		listed[l.ID] = true
	}
	entries, err := fs.ReadDir(content, "content/lessons")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		id := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		if !listed[id] {
			t.Errorf("lessons/%s is not listed in course.toml", e.Name())
		}
	}
}

// TestSolutionsPass: each solution, checked as an answer, passes.
func TestSolutionsPass(t *testing.T) {
	ctx := context.Background()
	for _, e := range course(t).Exercises() {
		t.Run(e.ID, func(t *testing.T) {
			v, err := Check(ctx, e, e.Solution)
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if !v.Pass {
				t.Fatalf("the solution fails its own check: %s %v %s", v.Title, v.Details, v.Error)
			}
		})
	}
}

// TestExercisesWellPosed: a query exercise expects some rows (an empty
// expected result would accept any query that finds nothing); a change
// exercise's solution changes what Verify sees (else an answer that does
// nothing at all would pass); an ordered exercise's order is total.
func TestExercisesWellPosed(t *testing.T) {
	ctx := context.Background()
	for _, e := range course(t).Exercises() {
		t.Run(e.ID, func(t *testing.T) {
			x, err := expected(ctx, e)
			if err != nil {
				t.Fatalf("expected: %v", err)
			}
			if !e.IsChange() {
				if x.query == nil {
					t.Fatal("a query exercise whose solution returns no result")
				}
				if len(x.query.rows) == 0 {
					t.Fatal("the solution returns no rows: any query that finds nothing would pass")
				}
			} else {
				// the Verify queries on an untouched shop must see something
				// other than they do after the solution. One that fails
				// there — it reads a table or view the exercise creates —
				// is as good: an answer that does nothing fails the check
				// ("the check could not read the result")
				before, err := runSide(ctx, e, "SELECT 1")
				var se *sideError
				switch {
				case errors.As(err, &se) && se.verify != "":
				case err != nil:
					t.Fatalf("Verify on a fresh shop: %v", err)
				default:
					same := true
					for i := range e.Verify {
						if !slices.Equal(sortedKeys(before.verify[i]), sortedKeys(x.verify[i])) {
							same = false
						}
					}
					if same {
						t.Fatal("Verify sees the same before and after the solution: doing nothing would pass")
					}
				}
			}
			if e.Ordered && !e.IsChange() {
				tied := tiesFlipped(t, e)
				if !slices.Equal(x.query.keys, tied.keys) {
					t.Fatal("the solution's order is not total: rows that tie in its ORDER BY can come back in another order. " +
						"Add a tie-breaker to it (and say so in the prompt)")
				}
			}
			if miss := keywordTrouble(e, e.Solution); miss != "" {
				t.Fatalf("the solution fails its own require/forbid: %s", miss)
			}
		})
	}
}

// tiesFlipped is the result of e's solution with the rows its ORDER BY leaves
// tied turned over (flipTies). A solution whose rows then differ is relying
// on an order nothing promises, and would fail a right answer that happens
// to get the other one.
func tiesFlipped(t *testing.T, e *Exercise) *result {
	t.Helper()
	ctx := context.Background()
	x, err := runSide(ctx, e, e.Solution)
	if err != nil {
		t.Fatal(err)
	}
	stmts := splitSQL(e.Solution)
	flipped, ok := flipTies(stmts[x.queryAt])
	if !ok {
		t.Fatal("an ordered exercise whose solution has no ORDER BY of its own")
	}
	stmts[x.queryAt] = flipped
	tied, err := runStmts(ctx, e, stmts)
	if err != nil {
		// a compound SELECT (UNION) takes no key but its columns, so its
		// ties can't be turned over: rows that tie on all of them are the
		// same row, so ask that it sorts on every column, or look by hand
		if handChecked[e.ID] {
			return x.query
		}
		t.Fatalf("the solution's ties could not be turned over (%v): look at its order by hand, then list it in handChecked", err)
	}
	return tied.query
}

// handChecked are the ordered exercises whose solution flipTies can't change,
// and whose order was read instead.
var handChecked = map[string]bool{
	// Ava's activity, by its time: the only rows that tie are her two
	// reviews of 2025-01-20, and those are the same in both columns.
	"set-operations.4": true,
}

func sortedKeys(r *result) []string {
	if r == nil {
		return nil
	}
	return slices.Sorted(slices.Values(r.keys))
}

// TestExamplesRun: every ```sql block in a lesson, and in an exercise's
// prompt, runs on a fresh shop. ▶ Try runs them, so one that fails is a
// broken page.
func TestExamplesRun(t *testing.T) {
	ctx := context.Background()
	for _, l := range course(t).Lessons() {
		blocks := CodeBlocks(l.Body, "sql")
		for _, e := range l.Exercises {
			blocks = append(blocks, CodeBlocks(e.Prompt, "sql")...)
		}
		for i, code := range blocks {
			conn, done, err := sandbox(ctx)
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range splitSQL(code) {
				if _, err := runStmt(ctx, conn, s); err != nil {
					t.Errorf("%s: example %d fails: %v\n%s", l.ID, i+1, err, s)
				}
			}
			done()
		}
	}
}

// TestNoPlaceholders: every lesson in the course has been written.
func TestNoPlaceholders(t *testing.T) {
	for _, l := range course(t).Lessons() {
		if strings.Contains(l.Body, "TODO(content)") || strings.HasPrefix(l.Title, "TODO") {
			t.Errorf("lesson %s is still a placeholder", l.ID)
		}
	}
}

// TestLessonsHaveExercises: a lesson with nothing to do is a page of
// reading, which the course doesn't have.
func TestLessonsHaveExercises(t *testing.T) {
	for _, l := range course(t).Lessons() {
		if strings.Contains(l.Body, "TODO(content)") {
			continue // TestNoPlaceholders says so
		}
		if len(l.Exercises) == 0 {
			t.Errorf("lesson %s has no exercises", l.ID)
		}
		if l.Summary == "" {
			t.Errorf("lesson %s has no summary", l.ID)
		}
	}
}

// TestHintsPlain: the pane draws a hint's `code` spans and nothing else
// (learn.js inlineCode), so any other Markdown would show as typed. An
// asterisk outside a code span is that Markdown: SQL's own * (SELECT *,
// price * stock) belongs in one.
func TestHintsPlain(t *testing.T) {
	for _, e := range course(t).Exercises() {
		if len(e.Hints) == 0 {
			t.Errorf("%s has no hints", e.ID)
		}
		for i, h := range e.Hints {
			// split on backticks, the even parts are the text between spans
			parts := strings.Split(h, "`")
			if len(parts)%2 == 0 {
				t.Errorf("%s: hint %d has an unclosed backtick: %s", e.ID, i+1, h)
			}
			for j := 0; j < len(parts); j += 2 {
				if strings.Contains(parts[j], "*") {
					t.Errorf("%s: hint %d uses Markdown the pane does not draw: %s", e.ID, i+1, h)
				}
			}
		}
	}
}

// TestRequireSaid: an exercise that insists on a construct says so in its
// prompt. A right answer refused for the lack of something nobody asked for
// is a trap, and the README promises there are none.
func TestRequireSaid(t *testing.T) {
	// what a prompt says for a keyword it wouldn't name as such
	said := map[string][]string{
		"OVER":           {"window function", "rank()"},
		"RECURSIVE":      {"recursive cte"},
		"BEGIN":          {"one transaction"},
		"COMMIT":         {"commit"},
		"ROLLBACK":       {"roll back"},
		"CREATE TABLE":   {"create a table", "create a strict table"},
		"CREATE VIEW":    {"create a view"},
		"CREATE TRIGGER": {"write a trigger", "write an instead of trigger"},
	}
	for _, e := range course(t).Exercises() {
		prompt := " " + strings.ToLower(strings.Join(strings.Fields(plain(e.Prompt)), " ")) + " "
		for _, phrase := range append(slices.Clone(e.Require), e.Forbid...) {
			ways, special := said[phrase]
			if !special {
				ways = []string{strings.ToLower(phrase)}
			}
			if !slices.ContainsFunc(ways, func(w string) bool { return strings.Contains(prompt, w) }) {
				t.Errorf("%s insists on %s, but its prompt doesn't say so (looked for %q)", e.ID, phrase, ways)
			}
		}
	}
}

// TestNearMisses: answers that look right and aren't, each refused, and for
// the reason given. All of them once passed.
func TestNearMisses(t *testing.T) {
	const rebuilt = `CREATE TABLE wishlist_items (
	  customer_id INTEGER NOT NULL REFERENCES customers (customer_id),
	  product_id INTEGER NOT NULL REFERENCES products (id),
	  added_on TEXT NOT NULL, PRIMARY KEY (customer_id, product_id))`
	const ship = `UPDATE orders SET status = 'shipped', shipped_on = '2026-06-15' WHERE id = `
	cases := []struct{ name, id, answer, title, detail string }{
		{"no ORDER BY, only a window's", "window-frames.1",
			"SELECT name, hired_on, salary, SUM(salary) OVER (ORDER BY hired_on) FROM employees",
			"only by luck", "inside parentheses"},
		{"no ORDER BY at all", "dates.1",
			"SELECT strftime('%Y-%m', ordered_at) AS m, COUNT(*) FROM orders GROUP BY m",
			"only by luck", "Add an ORDER BY"},
		{"the tie-breaker left out", "order-by.4",
			"SELECT id, status, shipped_on FROM orders ORDER BY shipped_on NULLS LAST",
			"some of it is luck", "could as well be"},
		{"the same, before a LIMIT and a comment", "order-by.4",
			"SELECT id, status, shipped_on FROM orders ORDER BY shipped_on NULLS LAST -- not the id\nLIMIT 100",
			"some of it is luck", "could as well be"},
		{"no COMMIT", "transactions.3",
			"BEGIN; " + ship + "30; SAVEPOINT s; " + ship + "31; ROLLBACK TO s",
			"never committed", "COMMIT"},
		{"no COMMIT, of a table the check then looks for", "create-table.1",
			"BEGIN; CREATE TABLE stores (id INTEGER PRIMARY KEY, city TEXT NOT NULL, opened_on TEXT)",
			"never committed", "COMMIT"},
		{"no ROUND", "numbers.1", "SELECT name, price, price * 1.08875 FROM products", "not the right ones", ""},
		{"a reference to a column that isn't there", "create-table.2", rebuilt, "Not quite", "pragma_foreign_key_list"},
		{"half a CHECK", "create-table.3", `CREATE TABLE coupons (id INTEGER PRIMARY KEY, code TEXT NOT NULL UNIQUE,
			percent_off INTEGER NOT NULL CHECK (percent_off <= 100), active INTEGER NOT NULL DEFAULT 1);
			INSERT INTO coupons (id, code, percent_off) VALUES (1, 'WELCOME10', 10), (2, 'HALFOFF', 50)`,
			"Not quite", "P100"},
		{"text in double quotes", "where.2",
			`SELECT first_name, last_name, country FROM customers WHERE country <> "USA"`,
			"Your SQL failed", "single quotes"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e, ok := course(t).Exercise(c.id)
			if !ok {
				t.Fatalf("no exercise %s", c.id)
			}
			v := check(t, e, c.answer)
			if v.Pass || !strings.Contains(v.Title, c.title) || !strings.Contains(strings.Join(v.Details, "\n"), c.detail) {
				t.Fatalf("got pass=%v %q %q %q, want a refusal with %q and %q", v.Pass, v.Title, v.Details, v.Error, c.title, c.detail)
			}
		})
	}
}

// TestErrorHints: SQLite's wordings of the mistakes the course leads to,
// each with the hint that fits.
func TestErrorHints(t *testing.T) {
	e := testExercise("SELECT 1 AS x")
	for sql, want := range map[string]string{
		"SELECT name FROM products WHERE price > AVG(price)":                        "HAVING",
		"SELECT COUNT(*) AS n FROM orders WHERE n > 3 GROUP BY customer_id":         "HAVING",
		"SELECT AVG(SUM(price)) FROM products":                                      "inside another",
		"SELECT id, ROW_NUMBER() OVER (ORDER BY id) AS rn FROM orders WHERE rn = 1": "before the window functions",
		"SELECT id FROM orders WHERE ROW_NUMBER() OVER (ORDER BY id) = 1":           "before the window functions",
		"SELECT YEAR(ordered_at) FROM orders":                                       "no function of that name",
		`SELECT name FROM products WHERE name = "Earl Grey"`:                        "single quotes",
	} {
		v := check(t, e, sql)
		if v.Error == "" || !strings.Contains(strings.Join(v.Details, "\n"), want) {
			t.Errorf("%s\n got %q %q, want a hint with %q", sql, v.Error, v.Details, want)
		}
	}
}

// TestRebuildKeepsReferences: the rebuild exercise's trap. Renaming the old
// table out of the way first makes SQLite point order_items at the name
// that is then dropped. The rows all look right, so only the Verify on
// order_items' foreign keys catches it.
func TestRebuildKeepsReferences(t *testing.T) {
	e, ok := course(t).Exercise("alter-drop.4")
	if !ok {
		t.Fatal("no exercise alter-drop.4")
	}
	const table = `CREATE TABLE products (
	  id INTEGER PRIMARY KEY, name TEXT NOT NULL,
	  category_id INTEGER NOT NULL REFERENCES categories (id),
	  price REAL NOT NULL CHECK (price > 0),
	  stock REAL NOT NULL DEFAULT 0, discontinued INTEGER NOT NULL DEFAULT 0);`
	v := check(t, e, `ALTER TABLE products RENAME TO products_old;`+table+`
	  INSERT INTO products SELECT * FROM products_old;
	  DROP TABLE products_old;`)
	if v.Pass || !strings.Contains(v.Query, "order_items") {
		t.Fatalf("a rebuild that leaves order_items pointing at products_old: %+v", v)
	}
}

// TestReset: a reset after the learner dropped, made and changed things
// leaves exactly the shop.
func TestReset(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "shop.db")
	dbh, err := sql.Open("sqlite", DSN(path))
	if err != nil {
		t.Fatal(err)
	}
	defer dbh.Close()
	if err = Seed(ctx, dbh); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"PRAGMA foreign_keys = ON",
		"DELETE FROM reviews",
		"DROP TABLE order_items",
		`CREATE TABLE "order" (id INTEGER PRIMARY KEY)`,
		"CREATE VIEW cheap AS SELECT * FROM products WHERE price < 10",
		"CREATE INDEX products_price ON products (price)",
		"CREATE TRIGGER no_del BEFORE DELETE ON products BEGIN SELECT RAISE(ABORT, 'no'); END",
	} {
		if _, err = dbh.ExecContext(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	if err = Reset(ctx, dbh); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	var names []string
	rows, err := dbh.QueryContext(ctx, `SELECT type || ' ' || name FROM sqlite_schema
		WHERE name NOT LIKE 'sqlite%' ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var n string
		_ = rows.Scan(&n)
		names = append(names, n)
	}
	_ = rows.Close()
	want := []string{"table categories", "table customers", "table employees", "table order_items",
		"table orders", "table products", "table reviews"}
	if !slices.Equal(names, want) {
		t.Fatalf("after Reset: %v, want %v", names, want)
	}
	var n int
	if err = dbh.QueryRowContext(ctx, "SELECT count(*) FROM reviews").Scan(&n); err != nil || n != 22 {
		t.Fatalf("reviews after Reset: %d (%v), want 22", n, err)
	}
}

// The verdicts, on an exercise made up for them.

func testExercise(solution string, opts ...func(*Exercise)) *Exercise {
	l := &Lesson{ID: "t", Chapter: &Chapter{N: 1}, N: 1}
	e := &Exercise{ID: "t." + strings.Join(strings.Fields(solution), "_"), Lesson: l, N: 1,
		Prompt: "p", Solution: solution}
	for _, o := range opts {
		o(e)
	}
	return e
}

func check(t *testing.T, e *Exercise, answer string) Verdict {
	t.Helper()
	v, err := Check(context.Background(), e, answer)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return v
}

func TestVerdicts(t *testing.T) {
	cheap := "SELECT name, price FROM products WHERE price < 10"
	ordered := func(e *Exercise) { e.Ordered = true }
	named := func(e *Exercise) { e.Names = true }
	cases := []struct {
		name     string
		ex       *Exercise
		answer   string
		pass     bool
		title    string // a substring of the verdict's title
		detail   string // a substring of one of its details ("" for any)
		hasError bool
	}{
		{"same", testExercise(cheap), cheap, true, "Correct", "", false},
		{"rows in any order", testExercise(cheap), cheap + " ORDER BY price DESC", true, "Correct", "", false},
		{"written another way", testExercise(cheap), "SELECT name, price FROM products WHERE NOT price >= 10", true, "Correct", "", false},
		{"too many rows", testExercise(cheap), "SELECT name, price FROM products WHERE price < 12", false, "Expected 5 rows, got", "Not expected:", false},
		{"too few rows", testExercise(cheap), "SELECT name, price FROM products WHERE price < 8", false, "got 3", "Missing:", false},
		{"no rows", testExercise(cheap), "SELECT name, price FROM products WHERE price < 0", false, "got 0", "Missing:", false},
		{"columns", testExercise(cheap), "SELECT name FROM products WHERE price < 10", false, "Expected 2 columns, got 1", "Expected: name, price", false},
		{"column order", testExercise(cheap), "SELECT price, name FROM products WHERE price < 10", false, "not the right ones", "different order", false},
		{"values differ", testExercise(cheap), "SELECT name, price + 1 FROM products WHERE price < 10", false, "5 rows, as expected", "", false},
		{"ordered, wrong order", testExercise(cheap+" ORDER BY price", ordered), cheap + " ORDER BY price DESC", false, "wrong order", "ORDER BY", false},
		{"ordered, right", testExercise(cheap+" ORDER BY price", ordered), "SELECT name, price FROM products WHERE price < 10 ORDER BY 2", true, "Correct", "", false},
		{"names ignored", testExercise("SELECT count(*) AS n FROM products"), "SELECT count(*) FROM products", true, "Correct", "", false},
		{"names wanted", testExercise("SELECT count(*) AS n FROM products", named), "SELECT count(*) FROM products", false, "not named", "should be n", false},
		{"names, any case", testExercise("SELECT count(*) AS n FROM products", named), "SELECT count(*) AS N FROM products", true, "Correct", "", false},
		{"int equals real", testExercise("SELECT 3.0 AS x"), "SELECT 3", true, "Correct", "", false},
		{"number is not text", testExercise("SELECT 3 AS x"), "SELECT '3'", false, "not the right ones", "", false},
		{"duplicates", testExercise("SELECT DISTINCT category_id FROM products"), "SELECT category_id FROM products", false, "Expected 5 rows", "more than once", false},
		{"sql error", testExercise(cheap), "SELECT nme FROM products", false, "Your SQL failed", "spelling", true},
		{"statement n of m", testExercise(cheap), "SELECT 1; SELEC 2", false, "Statement 2 of 2 failed", "", true},
		{"comments only", testExercise(cheap), "-- nothing yet\n", false, "Write some SQL", "", false},
		{"no result set", testExercise(cheap), "CREATE TABLE t (x)", false, "no rows to compare", "SELECT", false},
		{"last result counts", testExercise(cheap), "SELECT 1; " + cheap, true, "Correct", "", false},
		{"require", testExercise("SELECT p.name FROM products p JOIN categories c ON c.id = p.category_id WHERE c.name = 'Tea'",
			func(e *Exercise) { e.Require = []string{"JOIN"} }),
			"SELECT name FROM products WHERE category_id = (SELECT id FROM categories WHERE name = 'Tea')",
			false, "not the way this lesson asks", "practice with JOIN", false},
		{"require, in a comment is not enough", testExercise("SELECT p.name FROM products p JOIN categories c ON c.id = p.category_id AND c.name = 'Tea'",
			func(e *Exercise) { e.Require = []string{"JOIN"} }),
			"-- JOIN\nSELECT name FROM products WHERE category_id = 2",
			false, "not the way", "", false},
		{"forbid", testExercise("SELECT name FROM products WHERE category_id = 2",
			func(e *Exercise) { e.Forbid = []string{"JOIN"} }),
			"SELECT p.name FROM products p JOIN categories c ON c.id = p.category_id WHERE c.name = 'Tea'",
			false, "not the way", "without JOIN", false},
		{"cross join", testExercise(cheap), "SELECT a.order_id, b.unit_price FROM order_items a, order_items b, order_items c", false, "more than 10000 rows", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := check(t, c.ex, c.answer)
			if v.Pass != c.pass || !strings.Contains(v.Title, c.title) {
				t.Fatalf("verdict %v %q %v %q, want pass=%v title ~%q", v.Pass, v.Title, v.Details, v.Error, c.pass, c.title)
			}
			if c.detail != "" && !slices.ContainsFunc(v.Details, func(d string) bool { return strings.Contains(d, c.detail) }) {
				t.Fatalf("details %q have no %q", v.Details, c.detail)
			}
			if (v.Error != "") != c.hasError {
				t.Fatalf("error %q, want one: %v", v.Error, c.hasError)
			}
		})
	}
}

func TestChangeVerdicts(t *testing.T) {
	verify := func(e *Exercise) {
		e.Verify = []string{"SELECT id, price FROM products WHERE category_id = 2 ORDER BY id"}
	}
	sol := "UPDATE products SET price = price + 1 WHERE category_id = 2"
	e := testExercise(sol, verify)
	if v := check(t, e, "UPDATE products SET price = price + 1 WHERE category_id IN (SELECT id FROM categories WHERE name = 'Tea')"); !v.Pass {
		t.Fatalf("an equivalent UPDATE fails: %+v", v)
	}
	v := check(t, e, "UPDATE products SET price = price + 2 WHERE category_id = 2")
	if v.Pass || !strings.Contains(v.Title, "Not quite") || v.Query == "" || v.Got == nil || v.Want == nil {
		t.Fatalf("a wrong UPDATE: %+v", v)
	}
	v = check(t, e, "DROP TABLE products")
	if v.Pass || !strings.Contains(v.Title, "could not read") || v.Error == "" {
		t.Fatalf("an answer that drops what Verify reads: %+v", v)
	}
	// a transaction the answer rolls back changes nothing
	v = check(t, e, "BEGIN; "+sol+"; ROLLBACK")
	if v.Pass {
		t.Fatalf("a rolled-back change passes: %+v", v)
	}
	if v = check(t, e, "BEGIN; "+sol+"; COMMIT"); !v.Pass {
		t.Fatalf("a committed change fails: %+v", v)
	}
}

// A Verify may read what the exercise creates, and may be a statement with
// no result at all.
func TestChangeVerifyShapes(t *testing.T) {
	e := testExercise("CREATE TABLE suppliers (id INTEGER PRIMARY KEY, name TEXT); INSERT INTO suppliers VALUES (1, 'Acme')",
		func(e *Exercise) { e.Verify = []string{"SELECT id, name FROM suppliers ORDER BY id", "PRAGMA optimize"} })
	if v := check(t, e, "CREATE TABLE suppliers (id INTEGER PRIMARY KEY, name TEXT); INSERT INTO suppliers (id, name) VALUES (1, 'Acme')"); !v.Pass {
		t.Fatalf("a right answer: %+v", v)
	}
	if v := check(t, e, "SELECT 1"); v.Pass || !strings.Contains(v.Title, "could not read") {
		t.Fatalf("doing nothing: %+v", v)
	}
}

func TestTimeout(t *testing.T) {
	old := checkTimeout
	checkTimeout = 300 * time.Millisecond
	defer func() { checkTimeout = old }()
	e := testExercise("SELECT 1 AS x")
	start := time.Now()
	v := check(t, e, "WITH RECURSIVE n(x) AS (SELECT 1 UNION ALL SELECT x + 1 FROM n) SELECT count(*) FROM n")
	if v.Pass || !strings.Contains(v.Title, "too long") {
		t.Fatalf("an endless CTE: %+v", v)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("the timeout took %v", time.Since(start))
	}
}

func TestExpectedResult(t *testing.T) {
	ctx := context.Background()
	x, err := ExpectedResult(ctx, testExercise("SELECT name FROM categories ORDER BY id"))
	if err != nil || len(x.Results) != 1 || x.Results[0].Table.Total != 5 || x.Results[0].Table.Rows[0][0] != "Coffee beans" {
		t.Fatalf("ExpectedResult: %+v %v", x, err)
	}
	ch := testExercise("DELETE FROM categories WHERE id = 5", func(e *Exercise) {
		e.Verify = []string{"SELECT count(*) FROM categories"}
	})
	x, err = ExpectedResult(ctx, ch)
	if err != nil || len(x.Results) != 1 || x.Results[0].Query == "" || x.Results[0].Table.Rows[0][0] != int64(4) {
		t.Fatalf("ExpectedResult of a change: %+v %v", x, err)
	}
}

func TestEditorText(t *testing.T) {
	e := testExercise("SELECT 1")
	e.Prompt = "Show the `name` of **every** product, and a [link](https://example.com) too."
	e.Starter = "SELECT"
	got := e.EditorText()
	want := "-- Exercise 1.1.1\n-- Show the name of every product, and a link too.\n\nSELECT\n"
	if got != want {
		t.Fatalf("EditorText:\n%q\nwant\n%q", got, want)
	}
	// marks go, what they mark stays as typed, and a lone * is text
	for md, want := range map[string]string{
		"how many *other* employees":        "how many other employees",
		"`quantity * unit_price`, as *a* b": "quantity * unit_price, as a b",
		"`SELECT * FROM t` and `a ** b`":    "SELECT * FROM t and a ** b",
		"2 * 3 * 4":                         "2 * 3 * 4",
		"**a `b*` c** `__x__`":              "a b* c __x__",
		"`doc ->> '$.a[1]'` (one)":          "doc ->> '$.a[1]' (one)",
	} {
		if got := plain(md); got != want {
			t.Errorf("plain(%q) = %q, want %q", md, got, want)
		}
	}
}

func TestMarkdown(t *testing.T) {
	cases := []struct{ md, want string }{
		{"Hello <b>&</b>", "<p>Hello &lt;b&gt;&amp;&lt;/b&gt;</p>"},
		{"a `x < y` b", "<p>a <code>x &lt; y</code> b</p>"},
		{"**bold** and *em*", "<p><strong>bold</strong> and <em>em</em></p>"},
		{"SELECT * FROM t", "<p>SELECT * FROM t</p>"},
		{"2 * 3 * 4", "<p>2 * 3 * 4</p>"},
		{"[dbc](https://example.com/a?b=1&c=2)", `<p><a href="https://example.com/a?b=1&amp;c=2" target="_blank" rel="noopener noreferrer">dbc</a></p>`},
		{"[bad](javascript:alert(1))", "<p>[bad](javascript:alert(1))</p>"},
		{"## Head\npara one\nstill one\n\npara two", "<h3>Head</h3><p>para one still one</p><p>para two</p>"},
		{"- a\n- b\n  more", "<ul><li>a</li><li>b more</li></ul>"},
		{"1. one\n2. two", "<ol><li>one</li><li>two</li></ol>"},
		{"> **Tip.** a\n> b", "<blockquote><p><strong>Tip.</strong> a b</p></blockquote>"},
		{"```sql\nSELECT '<x>';\n```", `<pre class="lcode" data-lang="sql"><code>SELECT &#39;&lt;x&gt;&#39;;</code></pre>`},
		{"| a | b |\n|---|---|\n| `x || y` | 2 |", `<table class="ltable"><thead><tr><th>a</th><th>b</th></tr></thead><tbody><tr><td><code>x || y</code></td><td>2</td></tr></tbody></table>`},
		{"1. step\n   ```sql\n   SELECT 1;\n   ```\n2. next", `<ol><li>step<pre class="lcode" data-lang="sql"><code>SELECT 1;</code></pre></li><li>next</li></ol>`},
	}
	for _, c := range cases {
		if got := RenderMarkdown(c.md); got != c.want {
			t.Errorf("RenderMarkdown(%q)\n got %s\nwant %s", c.md, got, c.want)
		}
	}
	if got := CodeBlocks("```sql\nA;\n```\n```pgsql\nB;\n```\n```sql\nC;\n```\n> a note\n> ```sql\n> D;\n> ```", "sql"); !slices.Equal(got, []string{"A;", "C;", "D;"}) {
		t.Errorf("CodeBlocks: %q", got)
	}
}
