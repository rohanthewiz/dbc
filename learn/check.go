package learn

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rohanthewiz/serr"

	"github.com/rohanthewiz/dbc/sqlsplit"
)

// Grading an answer.
//
//	answer SQL ──► sandbox A (a fresh in-memory shop) ──► its result ─┐
//	                                                                  ├─► compare ──► Verdict
//	solution  ──► sandbox B (another fresh shop) ──► expected (cached)┘
//
// Each side gets its own database, seeded from the dataset, and the
// database is thrown away after. So a check never depends on what the
// learner did to the live learn-sql database (a dropped table, rows deleted
// three lessons ago), and never changes it either. Seeding an in-memory
// SQLite with the shop takes a millisecond or two, which is cheaper than
// any scheme to copy one.
//
// A change exercise (Verify set) compares effects instead: both sides run
// their SQL, then every Verify query, and those results are compared.
//
// The expected side depends only on the embedded course, so it is worked
// out once per exercise and kept (expectedCache).

// Limits on what a check will do. An answer is the learner's own SQL on a
// throwaway database, so these guard the server, not the data: a recursive
// CTE with no stop, a cross join of everything with everything.
//
// checkTimeout is a var so the tests can shorten it.
var checkTimeout = 10 * time.Second

const (
	maxCheckRows = 10000 // rows read from one result before giving up on it
	previewRows  = 50    // rows a verdict carries back to show
)

// Table is a result as the pane shows it.
type Table struct {
	Columns []string `json:"columns"`
	// Rows hold nil (NULL), int64, float64 or string — values JSON can
	// carry as they are. A blob is shown as text; a time (from a column the
	// learner declared DATE or TIMESTAMP, which the driver parses) as SQLite
	// prints one.
	Rows [][]any `json:"rows"`
	// Total is how many rows the result had; Rows may hold fewer (a
	// preview), in which case More is set.
	Total int  `json:"total"`
	More  bool `json:"more,omitempty"`
}

// Verdict is the answer to a check.
type Verdict struct {
	Pass  bool   `json:"pass"`
	Title string `json:"title"` // one line: "Correct!", "Expected 5 rows, got 7."
	// Details are further lines, plain text: the rows missing, the order a
	// column should come in, why a keyword is wanted.
	Details []string `json:"details,omitempty"`
	// Error is the database's error when the answer did not run.
	Error string `json:"error,omitempty"`
	// Query is, for a change exercise, the Verify query whose results
	// differ — what Got and Want are the results of.
	Query string `json:"query,omitempty"`
	Got   *Table `json:"got,omitempty"`  // the answer's result (a preview)
	Want  *Table `json:"want,omitempty"` // the expected one (a preview)
}

// Expected is what an exercise wants to see: for a query exercise its one
// result, for a change exercise each Verify query's result after the
// solution ran.
type Expected struct {
	Results []Shown `json:"results"`
}

// Shown is one expected result, with the query it comes from ("" for a
// query exercise's own result).
type Shown struct {
	Query string `json:"query,omitempty"`
	Table *Table `json:"table"`
}

// result is a result read whole, with each row's comparison key.
type result struct {
	cols []string
	rows [][]any  // display values (Table.Rows)
	keys []string // keys[i] is rows[i]'s comparison key (rowKey)
	cut  bool     // more than maxCheckRows: rows stop there
}

// table is r as a preview Table.
func (r *result) table() *Table {
	t := &Table{Columns: r.cols, Total: len(r.rows)}
	if t.Columns == nil {
		t.Columns = []string{}
	}
	t.Rows = r.rows
	if len(t.Rows) > previewRows {
		t.Rows, t.More = t.Rows[:previewRows], true
	}
	if t.Rows == nil {
		t.Rows = [][]any{}
	}
	return t
}

// expectedSide is the solution's side of an exercise, worked out once.
type expectedSide struct {
	query  *result   // a query exercise's result
	verify []*result // a change exercise's Verify results, in order
}

var (
	expectedMu    sync.Mutex
	expectedCache = map[string]*expectedSide{}
)

// expected returns e's solution side, computing it on first use. An error
// is a broken exercise (its solution fails), not the learner's.
func expected(ctx context.Context, e *Exercise) (*expectedSide, error) {
	expectedMu.Lock()
	if x, ok := expectedCache[e.ID]; ok {
		expectedMu.Unlock()
		return x, nil
	}
	expectedMu.Unlock()
	// Worked out outside the lock: two first checks of one exercise may
	// both compute it, and both get the same answer — cheaper than making
	// every other exercise's check wait behind this one.
	x, err := runSide(ctx, e, e.Solution)
	if err != nil {
		return nil, serr.Wrap(err, "op", "run the solution", "exercise", e.ID)
	}
	expectedMu.Lock()
	expectedCache[e.ID] = x
	expectedMu.Unlock()
	return x, nil
}

// sideError is the answer (or solution) failing to run: which statement,
// and the database's words.
type sideError struct {
	stmt   int    // 1-based statement number; 0 for a Verify query
	of     int    // how many statements there were
	verify string // the Verify query that failed, for a change exercise
	err    error
}

func (e *sideError) Error() string { return e.err.Error() }

// runSide runs sql on a fresh shop: for a query exercise, keeping the last
// result that has columns; for a change exercise, then running each Verify
// query. A failing statement is a *sideError.
func runSide(ctx context.Context, e *Exercise, sqlText string) (*expectedSide, error) {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	conn, done, err := sandbox(ctx)
	if err != nil {
		return nil, err
	}
	defer done()

	stmts := splitSQL(sqlText)
	side := &expectedSide{}
	for i, s := range stmts {
		r, err := runStmt(ctx, conn, s)
		if err != nil {
			return nil, &sideError{stmt: i + 1, of: len(stmts), err: err}
		}
		// "the last statement that returns rows": a SELECT after an
		// INSERT that set it up is what the answer means to show. A
		// statement with no columns (DDL, DML without RETURNING) keeps the
		// one before it.
		if r != nil && len(r.cols) > 0 {
			side.query = r
		}
	}
	for _, v := range e.Verify {
		r, err := runStmt(ctx, conn, v)
		if err != nil {
			return nil, &sideError{verify: v, err: err}
		}
		// a Verify that returns no columns (a statement, not a query) has
		// nothing to compare: an empty result, the same on both sides,
		// rather than a nil the comparison would trip on
		if r == nil {
			r = &result{}
		}
		side.verify = append(side.verify, r)
	}
	return side, nil
}

// sandbox opens a private in-memory SQLite and seeds the shop into it. The
// pool is capped at one connection, and that one is held: ":memory:" is a
// new, empty database per connection, so a second one would be another
// database. done closes it, and with it the database.
func sandbox(ctx context.Context) (*sql.Conn, func(), error) {
	dbh, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, nil, serr.Wrap(err, "op", "open a sandbox")
	}
	dbh.SetMaxOpenConns(1)
	conn, err := dbh.Conn(ctx)
	if err != nil {
		_ = dbh.Close()
		return nil, nil, serr.Wrap(err, "op", "open a sandbox")
	}
	done := func() { _ = conn.Close(); _ = dbh.Close() }
	if err = Seed(ctx, conn); err != nil {
		done()
		return nil, nil, err
	}
	return conn, done, nil
}

// runStmt runs one statement and reads its result, if it has one.
//
// Every statement goes through QueryContext, whatever its kind: SQLite runs
// a statement the same way however it is called, and a statement's kind is
// not always plain from its first word (WITH … INSERT, INSERT … RETURNING).
// One with no columns has no result (nil); its rows are still stepped
// through, which is what runs it to the end.
func runStmt(ctx context.Context, conn *sql.Conn, stmt string) (*result, error) {
	rows, err := conn.QueryContext(ctx, stmt)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	if len(cols) == 0 {
		for rows.Next() {
		}
		return nil, rows.Err()
	}
	r := &result{cols: cols}
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	for rows.Next() {
		if len(r.rows) == maxCheckRows {
			r.cut = true
			break
		}
		if err = rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := make([]any, len(cols))
		keys := make([]string, len(cols))
		for i, v := range vals {
			row[i] = display(v)
			keys[i] = cellKey(v)
		}
		r.rows = append(r.rows, row)
		r.keys = append(r.keys, strings.Join(keys, "\x1f"))
	}
	if !r.cut {
		if err = rows.Err(); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// display is v as Table.Rows carries it (see there).
func display(v any) any {
	switch x := v.(type) {
	case nil, int64, string:
		return x
	case float64:
		if math.IsInf(x, 0) || math.IsNaN(x) {
			return strconv.FormatFloat(x, 'g', -1, 64) // JSON has no Inf or NaN
		}
		return x
	case []byte:
		return string(x)
	case bool:
		if x {
			return int64(1)
		}
		return int64(0)
	case time.Time:
		return x.Format(sqliteTime)
	}
	return fmt.Sprint(v)
}

// sqliteTime is how a time reads back in SQLite, near enough.
const sqliteTime = "2006-01-02 15:04:05.999999999-07:00"

// cellKey is v reduced to what makes two values the same answer:
//
//   - numbers compare by value to 10 significant digits, whatever their
//     storage class — 3 (an INTEGER) equals 3.0 (a REAL), and an AVG worked
//     out another way that differs in the 15th digit still matches;
//   - text and blobs compare as text, exactly (case and spaces count);
//   - NULL is only equal to NULL.
//
// A number and text are never equal, even '3' and 3: SQLite keeps them
// apart (typeof differs, and so does how they sort), so an answer that
// turns a number into text has not given the same result.
func cellKey(v any) string {
	switch x := v.(type) {
	case nil:
		return "\x00"
	case int64:
		return numKey(float64(x))
	case float64:
		return numKey(x)
	case bool:
		if x {
			return numKey(1)
		}
		return numKey(0)
	case []byte:
		return "s:" + string(x)
	case string:
		return "s:" + x
	case time.Time:
		return "s:" + x.Format(sqliteTime)
	}
	return "s:" + fmt.Sprint(v)
}

// numKey is a number's comparison key: 10 significant digits, -0 as 0.
func numKey(f float64) string {
	if f == 0 {
		return "n:0"
	}
	return "n:" + strconv.FormatFloat(f, 'g', 10, 64)
}

// Check grades sqlText as an answer to e.
//
// The error is for a failure of the check itself (a sandbox that would not
// open, a broken solution); everything about the answer — SQL that fails,
// the wrong rows — is in the Verdict.
func Check(ctx context.Context, e *Exercise, sqlText string) (Verdict, error) {
	if len(splitSQL(sqlText)) == 0 {
		return Verdict{Title: "Write some SQL first.",
			Details: []string{"The editor has only comments in it. Write your answer below the exercise's comment, then ✓ Check."}}, nil
	}
	want, err := expected(ctx, e)
	if err != nil {
		return Verdict{}, err
	}
	got, err := runSide(ctx, e, sqlText)
	if err != nil {
		var se *sideError
		if !errors.As(err, &se) {
			return Verdict{}, err // the sandbox, not the answer
		}
		return failedVerdict(ctx, se), nil
	}

	var v Verdict
	if e.IsChange() {
		v = compareChange(e, want, got)
	} else {
		v = compareQuery(e, want.query, got.query)
	}
	// The keywords come after the rows: SQL that gives the wrong rows has
	// that to fix first, and saying both at once is a lot to take in. With
	// the right rows, a missing keyword is the one thing left, and says so.
	if v.Pass {
		if miss := keywordTrouble(e, sqlText); miss != "" {
			v.Pass = false
			v.Title = "The right result, but not the way this lesson asks."
			v.Details = append([]string{miss}, v.Details...)
		}
	}
	if v.Pass {
		v.Title = "Correct!"
	}
	return v, nil
}

// failedVerdict is the verdict for an answer that did not run.
func failedVerdict(ctx context.Context, se *sideError) Verdict {
	msg := se.err.Error()
	if errors.Is(se.err, context.DeadlineExceeded) || ctx.Err() == nil && strings.Contains(msg, "interrupted") {
		return Verdict{Title: "Your SQL ran for too long and was stopped.",
			Error:   msg,
			Details: []string{fmt.Sprintf("A check gives an answer %s. A recursive CTE with no stopping condition, or a join with no ON, can run forever.", checkTimeout)}}
	}
	v := Verdict{Error: msg}
	switch {
	case se.verify != "":
		v.Title = "Your SQL ran, but the check could not read the result."
		v.Query = se.verify
		v.Details = []string{"After your SQL, this query failed: " + oneLine(se.verify),
			"Did a table or column it needs get dropped or renamed?"}
	case se.of > 1:
		v.Title = fmt.Sprintf("Statement %d of %d failed.", se.stmt, se.of)
	default:
		v.Title = "Your SQL failed."
	}
	if hint := errorHint(msg); hint != "" {
		v.Details = append(v.Details, hint)
	}
	return v
}

// errorHint is a word on what a common SQLite error usually means.
func errorHint(msg string) string {
	switch {
	case strings.Contains(msg, "no such column"):
		return "Check the column's spelling, and which table it is in (the sidebar lists each table's columns). Text values need 'single quotes': \"double quotes\" mean a column name."
	case strings.Contains(msg, "no such table"):
		return "Check the table's name in the sidebar. If you dropped or renamed it while experimenting, ⟲ Reset the shop brings it back (a check always starts from a fresh shop)."
	case strings.Contains(msg, "syntax error"):
		return "Look just before the word the error names: a missing comma, a stray one before FROM, or an unclosed quote or parenthesis."
	case strings.Contains(msg, "misuse of aggregate"):
		return "An aggregate (COUNT, SUM, …) cannot go in WHERE: filter groups with HAVING instead."
	case strings.Contains(msg, "ambiguous column"):
		return "Two joined tables have a column of that name: say which one you mean, as table.column (or alias.column)."
	case strings.Contains(msg, "UNIQUE constraint failed"), strings.Contains(msg, "PRIMARY KEY"):
		return "A row with that key is already there."
	case strings.Contains(msg, "NOT NULL constraint failed"):
		return "That column needs a value: give it one in the column list and VALUES."
	case strings.Contains(msg, "CHECK constraint failed"):
		return "A value breaks one of the table's CHECK rules."
	}
	return ""
}

// compareQuery grades a query exercise: the answer's result against the
// expected one.
func compareQuery(e *Exercise, want, got *result) Verdict {
	if got == nil {
		return Verdict{Title: "Your SQL ran, but returned no rows to compare.",
			Details: []string{"This exercise wants a query: end your answer with a SELECT."},
			Want:    want.table()}
	}
	v := compareResults(want, got, e.Ordered, e.Names)
	v.Got, v.Want = got.table(), want.table()
	return v
}

// compareChange grades a change exercise: each Verify query's result after
// the answer against the same after the solution. The first that differs
// is the one reported.
func compareChange(e *Exercise, want, got *expectedSide) Verdict {
	for i, q := range e.Verify {
		v := compareResults(want.verify[i], got.verify[i], e.Ordered, false)
		if !v.Pass {
			v.Query = q
			v.Title = "Not quite: " + lowerFirst(v.Title)
			v.Details = append([]string{"After your SQL, this query gives a different result than it should: " + oneLine(q)}, v.Details...)
			v.Got, v.Want = got.verify[i].table(), want.verify[i].table()
			return v
		}
	}
	return Verdict{Pass: true}
}

// compareResults compares two results and says what differs.
func compareResults(want, got *result, ordered, names bool) Verdict {
	if got.cut {
		return Verdict{Title: fmt.Sprintf("Your query returned more than %d rows.", maxCheckRows),
			Details: []string{"A join with no ON (or a wrong one) pairs every row with every other. Check how your tables are joined."}}
	}
	if len(got.cols) != len(want.cols) {
		return Verdict{
			Title: fmt.Sprintf("Expected %s, got %d.", plural(len(want.cols), "column"), len(got.cols)),
			Details: []string{"Expected: " + strings.Join(want.cols, ", "),
				"Yours: " + strings.Join(got.cols, ", ")},
		}
	}
	if names {
		var bad []string
		for i := range want.cols {
			if normName(got.cols[i]) != normName(want.cols[i]) {
				bad = append(bad, fmt.Sprintf("column %d is called %s; it should be %s", i+1, got.cols[i], want.cols[i]))
			}
		}
		if len(bad) > 0 {
			return Verdict{Title: "The columns are not named as asked.",
				Details: append(bad, "Name a column with AS: SELECT price * 2 AS double_price …")}
		}
	}

	if ordered && slices.Equal(want.keys, got.keys) {
		return Verdict{Pass: true}
	}
	wantSorted, gotSorted := slices.Sorted(slices.Values(want.keys)), slices.Sorted(slices.Values(got.keys))
	sameRows := slices.Equal(wantSorted, gotSorted)
	if !ordered && sameRows {
		return Verdict{Pass: true}
	}

	v := Verdict{}
	if sameRows {
		// ordered, and the rows are right but not in order
		v.Title = "The right rows, in the wrong order."
		for i := range want.keys {
			if want.keys[i] != got.keys[i] {
				v.Details = append(v.Details, fmt.Sprintf("Row %d should be %s; yours is %s.",
					i+1, tuple(want.rows[i]), tuple(got.rows[i])))
				break
			}
		}
		v.Details = append(v.Details, "Check your ORDER BY: which columns, in what order, and ASC or DESC.")
		return v
	}

	switch {
	case len(got.rows) != len(want.rows):
		v.Title = fmt.Sprintf("Expected %s, got %d.", plural(len(want.rows), "row"), len(got.rows))
	case len(got.rows) == 0:
		v.Title = "No rows came back."
	default:
		v.Title = fmt.Sprintf("%s, as expected, but not the right ones.", plural(len(got.rows), "row"))
	}
	missing, extra := multisetDiff(want, got)
	v.Details = append(v.Details, sampleRows("Missing", missing)...)
	v.Details = append(v.Details, sampleRows("Not expected", extra)...)
	if h := shapeHint(want, got); h != "" {
		v.Details = append(v.Details, h)
	}
	return v
}

// multisetDiff returns want's rows got lacks, and got's rows want lacks,
// counting duplicates (a row twice where once is wanted is one extra).
func multisetDiff(want, got *result) (missing, extra [][]any) {
	count := map[string]int{}
	for _, k := range got.keys {
		count[k]++
	}
	for i, k := range want.keys {
		if count[k] > 0 {
			count[k]--
			continue
		}
		missing = append(missing, want.rows[i])
	}
	count = map[string]int{}
	for _, k := range want.keys {
		count[k]++
	}
	for i, k := range got.keys {
		if count[k] > 0 {
			count[k]--
			continue
		}
		extra = append(extra, got.rows[i])
	}
	return missing, extra
}

// sampleRows is up to three rows as detail lines, then how many more.
func sampleRows(label string, rows [][]any) []string {
	const show = 3
	var out []string
	for i, r := range rows {
		if i == show {
			out = append(out, fmt.Sprintf("… and %d more %s.", len(rows)-show, strings.ToLower(label)))
			break
		}
		out = append(out, label+": "+tuple(r))
	}
	return out
}

// shapeHint names a likely cause from the shape of the difference.
func shapeHint(want, got *result) string {
	wantSet, gotSet := map[string]bool{}, map[string]bool{}
	for _, k := range want.keys {
		wantSet[k] = true
	}
	for _, k := range got.keys {
		gotSet[k] = true
	}
	// the same distinct rows, some of them repeated
	if len(wantSet) == len(gotSet) && len(got.keys) > len(want.keys) {
		same := true
		for k := range gotSet {
			if !wantSet[k] {
				same = false
				break
			}
		}
		if same {
			return "The right rows, but some of them more than once. DISTINCT, or a join that matches a row several times?"
		}
	}
	// the right columns by name, in another order
	if len(want.cols) > 1 {
		w := slices.Sorted(slices.Values(normNames(want.cols)))
		g := slices.Sorted(slices.Values(normNames(got.cols)))
		if slices.Equal(w, g) && !slices.Equal(normNames(want.cols), normNames(got.cols)) {
			return "Your columns are in a different order. Expected: " + strings.Join(want.cols, ", ")
		}
	}
	return ""
}

// keywordTrouble says which of e's Require phrases the answer lacks, or
// which Forbid phrase it uses; "" when neither.
func keywordTrouble(e *Exercise, sqlText string) string {
	d := sqlsplit.DialectOf(Driver)
	has := func(phrase string) bool {
		for _, w := range strings.Fields(phrase) {
			if !d.HasKeyword(sqlText, strings.ToLower(w)) {
				return false
			}
		}
		return true
	}
	for _, p := range e.Require {
		if !has(p) {
			return fmt.Sprintf("This exercise is practice with %s: write your answer using it.", p)
		}
	}
	for _, p := range e.Forbid {
		if has(p) {
			return fmt.Sprintf("This exercise asks you to do it without %s.", p)
		}
	}
	return ""
}

// ExpectedResult is what e wants to see, for the pane's "Expected result".
func ExpectedResult(ctx context.Context, e *Exercise) (Expected, error) {
	x, err := expected(ctx, e)
	if err != nil {
		return Expected{}, err
	}
	if !e.IsChange() {
		if x.query == nil {
			return Expected{}, serr.New("the solution returns no result", "exercise", e.ID)
		}
		return Expected{Results: []Shown{{Table: x.query.table()}}}, nil
	}
	out := Expected{}
	for i, q := range e.Verify {
		out.Results = append(out.Results, Shown{Query: q, Table: x.verify[i].table()})
	}
	return out, nil
}

// tuple is a row as a detail line shows it: (House Blend, 12.5, NULL).
// Long values are cut, and so is a wide row.
func tuple(row []any) string {
	const maxCells, maxCell = 6, 40
	parts := make([]string, 0, len(row))
	for i, v := range row {
		if i == maxCells {
			parts = append(parts, "…")
			break
		}
		s := "NULL"
		switch x := v.(type) {
		case nil:
		case string:
			s = x
		case float64:
			s = strconv.FormatFloat(x, 'f', -1, 64)
		default:
			s = fmt.Sprint(x)
		}
		if len([]rune(s)) > maxCell {
			s = string([]rune(s)[:maxCell-1]) + "…"
		}
		parts = append(parts, s)
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

// normName is a column name as compared: case-folded, quotes and spaces
// trimmed.
func normName(s string) string {
	return strings.ToLower(strings.Trim(strings.TrimSpace(s), "\"`[]"))
}

func normNames(cols []string) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = normName(c)
	}
	return out
}

// oneLine is sql on one line, its runs of space folded.
func oneLine(sql string) string { return strings.Join(strings.Fields(sql), " ") }

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return strconv.Itoa(n) + " " + word + "s"
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}
