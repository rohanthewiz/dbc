package workspace

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

// spotCases are statements each wrong in one place, and the marks for them: the
// text marked, "" for the whole statement, "$" for its end. sqlite is for an
// engine that names a token only, where that differs.
var spotCases = []struct {
	sql, mark string
	other     map[string]string // by driver, where it says less, or more
}{
	{"SELECT *\nFORM zz_t", "FORM", nil},
	{"SELECT 'é, nope', nope FROM zz_t", "nope", nil},
	{"-- nope\nSELECT /* nope */ nope FROM zz_t", "nope", nil},
	{"SELECT z.nope FROM zz_t z", "z.nope", nil},
	{"SELECT nope FROM zz_t WHERE nope = 1", "nope", map[string]string{"sqlite": "", "bytdb": "", "mysql": ""}}, // which?
	{"SELECT * FROM zz_nope", "zz_nope", nil},
	{"SELECT nofn(1)", "nofn", map[string]string{"bytdb": ""}}, // bytdb does not say which
	{"INSERT INTO zz_t (id, bad) VALUES (1, 2)", "bad", nil},
	{"SELECT id FROM zz_t WHERE n = = 1", "=", map[string]string{"sqlite": ""}},
	{"SELECT 'é' = = 1", "=", map[string]string{"sqlite": ""}},
	{"SELECT 1 +", "$", nil},
	{"SELECT 'abc", "'abc", nil},
	{"UPDATE zz_t SET nope = 1 WHERE id = 1", "nope", nil},
	{"INSERT INTO zz_t (id) VALUES (1), (1)", "", nil}, // the same key twice: no place
}

// spotsOn runs the cases on an engine and looks at what is marked.
func spotsOn(t *testing.T, driver, dsn string) {
	w := engineWorkspace(t, driver, dsn)
	each(t, w, "DROP TABLE IF EXISTS zz_t", "CREATE TABLE zz_t (id INT PRIMARY KEY, n INT)")
	t.Cleanup(func() { each(t, w, "DROP TABLE zz_t") })
	for _, c := range spotCases {
		want := c.mark
		if o, ok := c.other[driver]; ok {
			want = o
		}
		st, err := w.RunEditor(Editor{Text: "SELECT 1;\n\n" + c.sql, Caret: 20}, false)
		if err != nil {
			t.Fatal(err)
		}
		st.Job()
		f := w.Failure()
		if f == nil || f.Spot == nil {
			t.Errorf("%s: %q: %+v", driver, c.sql, f)
			continue
		}
		s := f.Spot
		got := s.Stmt[s.From:s.To]
		if s.Caret == len(s.Stmt) {
			got = "$"
		} else if !s.Exact {
			got = ""
		}
		if got != want || s.At != len("SELECT 1;\n\n") {
			t.Errorf("%s: %q: marked %q at %d, want %q — %s", driver, c.sql, got, s.At, want, f.Text)
		}
		// the mark is of the code, never of the comment or the string with
		// the same word
		if (strings.HasPrefix(c.sql, "--") || strings.Contains(c.sql, "é, nope")) && s.From != strings.LastIndex(c.sql, "nope") {
			t.Errorf("%s: %q: marked at %d", driver, c.sql, s.From)
		}
		if want != "" && want != "$" && !strings.Contains(strings.ToLower(f.Text), strings.ToLower(want)) && !strings.Contains(f.Text, "near '") {
			t.Errorf("%s: %q: the words do not name it: %s", driver, c.sql, f.Text)
		}
	}
}

func TestSpots(t *testing.T) {
	spotsOn(t, "sqlite", t.TempDir()+"/a.db")
	spotsOn(t, "bytdb", t.TempDir()+"/a.bdb")
}

func TestLiveSpots(t *testing.T) {
	for _, e := range liveEngines {
		t.Run(e.driver, func(t *testing.T) {
			dsn := os.Getenv(e.env)
			if dsn == "" {
				t.Skip(e.env + " is not set")
			}
			spotsOn(t, e.driver, dsn)
		})
	}
}

// What the statement's place in the editor is: at the caret, in a selection, in
// a run of all, and after the text around it has changed.
func TestSpotInTheEditor(t *testing.T) {
	w := engineWorkspace(t, "sqlite", t.TempDir()+"/a.db")
	const text = "SELECT 1;\nSELECT nope;\nSELECT 2;\nSELECT nope;\n"
	first, second := strings.Index(text, "SELECT nope"), strings.LastIndex(text, "SELECT nope")
	fail := func(ed Editor, all bool) *Spot {
		t.Helper()
		st, err := w.RunEditor(ed, all)
		if err != nil {
			t.Fatal(err)
		}
		st.Job()
		if f := w.Failure(); f != nil && f.Spot != nil {
			return f.Spot
		}
		t.Fatal("no failure")
		return nil
	}
	if s := fail(Editor{Text: text}, true); s.At != first {
		t.Errorf("all: at %d, want %d", s.At, first)
	}
	sel := text[second:]
	if s := fail(Editor{Text: text, Caret: len(text), Selection: sel}, false); s.At != second {
		t.Errorf("a selection before the caret: at %d, want %d", s.At, second)
	}
	if s := fail(Editor{Text: text, Caret: second, Selection: sel}, false); s.At != second {
		t.Errorf("a selection after the caret: at %d, want %d", s.At, second)
	}
	s := fail(Editor{Text: text, Caret: second + 3}, false)
	for _, c := range []struct {
		name, text string
		at         int
	}{
		{"as it was", text, second},
		{"a line put in above", "SELECT 0;\n" + text, second + 10}, // the nearer of the two
		{"the other one gone", "SELECT nope;", 0},
		{"changed", "SELECT 1;\nSELECT nopes;", -1},
		{"added to", "SELECT 1;\nSELECT nope FROM t;", -1},
	} {
		at, ok := s.Find(c.text, sqlsplit.Generic.Split(c.text))
		if !ok {
			at = -1
		}
		if at != c.at {
			t.Errorf("%s: found at %d, want %d", c.name, at, c.at)
		}
	}

	// a selected part of one is found inside it
	const longer = "SELECT 1;\nSELECT nope FROM t"
	s = fail(Editor{Text: longer, Caret: len("SELECT 1;\nSELECT nope"), Selection: "SELECT nope"}, false)
	if at, ok := s.Find(longer, sqlsplit.Generic.Split(longer)); !ok || at != 10 {
		t.Errorf("a selected part: at %d, %v", at, ok)
	}

	// a run from elsewhere is looked up by its text, and a stopped one, or
	// dbc's own COMMIT, points nowhere
	st, _ := w.RunStmts([]string{"SELECT nope"}, "again")
	st.Job()
	if at, ok := w.Failure().Spot.Find(text, sqlsplit.Generic.Split(text)); !ok || at != first {
		t.Errorf("a rerun: at %d, %v", at, ok)
	}
	if spotFor(db.ErrCanceled, []string{"SELECT 1"}, 0, nil, false, "sqlite", sqlsplit.Bound{SQL: "SELECT 1"}) != nil {
		t.Error("a stopped run has a spot")
	}
}

// Shapes no test database gives: a long statement of which MySQL quotes the
// first 80 characters, and a table it names with its database.
func TestSpotWords(t *testing.T) {
	long := "SELECT 1 FORM t WHERE " + strings.Repeat("a = 1 AND ", 20) + "b = 2"
	for _, c := range []struct{ driver, msg, stmt, mark string }{
		{"mysql", "Error 1064 (42000): You have an error in your SQL syntax; check the manual that corresponds to your MySQL server version for the right syntax to use near '" + long[14:94] + "' at line 1", long, "t"},
		{"mysql", "Error 1146 (42S02): Table 'shop.my pets' doesn't exist", "SELECT * FROM `my pets`", "`my pets`"},
		{"mysql", "Error 1052 (23000): Column 'id' in 'field list' is ambiguous", "SELECT id FROM a JOIN b", "id"},
		{"sqlite", `SQL logic error: near "||": syntax error (1)`, "SELECT 'a||b' || || 1 || 2", ""},
		{"sqlite", `SQL logic error: no such column: Full Name (1)`, `SELECT "full name" FROM t`, `"full name"`},
		{"sqlite", `disk I/O error (10)`, "/* x */ SELECT 1", ""},
	} {
		s := spotOf(errors.New(c.msg), c.stmt, c.driver)
		if got := s.Stmt[s.From:s.To]; s.Exact != (c.mark != "") || s.Exact && got != c.mark {
			t.Errorf("%s in %q: marked %q", c.msg, c.stmt, got)
		}
	}
	if s := spotOf(errors.New("x"), "/* x */ SELECT 1", "sqlite"); s.From != 8 {
		t.Errorf("the statement's code starts at %d", s.From)
	}
}
