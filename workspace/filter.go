package workspace

import (
	"fmt"
	"slices"
	"strings"

	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/model"
)

// Filtering the rows in hand (N-364): a view of the result on screen that
// leaves rows out, as hiding leaves columns out. Nothing is asked of the
// database, so it is instant, works on a script's result too, and knows only
// the rows that were fetched.
//
//	result rows ──sort──► order, every row ──FilterRows──► the rows kept, in
//	                      (SortRows)                       that same order
//
// Both grids draw through such an order, so everything that goes by it (the
// cursor, a find, a copy, an export, the rows the assistant is sent) follows
// the filter with no more said.

// Filter is what the rows kept must have: all of it. The zero Filter keeps
// every row.
type Filter struct {
	// Text is in one of the row's cells, whatever its case: in the columns
	// shown, that is, all but Hidden. A row kept for a value that is not on
	// screen would look like a mistake.
	Text   string `json:"q,omitempty"`
	Hidden []int  `json:"hidden,omitempty"`
	// Tests are the cells picked by hand, "only this value" and "not this
	// value".
	Tests []CellTest `json:"tests,omitempty"`
}

// CellTest is a value a column must have, or with Not must not. It is the text
// as displayed, so what looks the same is the same; a NULL is told from a
// string "NULL" by Null.
type CellTest struct {
	Col   int    `json:"col"` // of the result
	Not   bool   `json:"not,omitempty"`
	Value string `json:"value"` // "" for a NULL
	Null  bool   `json:"null,omitempty"`
}

// TestOf is the test for the value in a row of r, by its result indexes.
func TestOf(r *model.Result, row, col int, not bool) CellTest {
	v, null := cellOf(r, row, col)
	if null {
		v = ""
	}
	return CellTest{Col: col, Not: not, Value: v, Null: null}
}

// cellOf is a cell's display text and whether it is a NULL. A row shorter than
// the columns has blanks there, as it is drawn.
func cellOf(r *model.Result, row, col int) (text string, null bool) {
	if col < 0 { // a request made by hand
		return "", false
	}
	if col < len(r.Rows[row]) {
		text = r.Rows[row][col]
	}
	return text, row < len(r.Raw) && col < len(r.Raw[row]) && r.Raw[row][col] == nil
}

// On reports whether f leaves any row out, or could.
func (f Filter) On() bool { return f.Text != "" || len(f.Tests) > 0 }

// Same reports whether f and o keep the same rows of any result.
func (f Filter) Same(o Filter) bool {
	return f.Text == o.Text && slices.Equal(f.Tests, o.Tests) && (f.Text == "" || slices.Equal(f.Hidden, o.Hidden))
}

// With is f with one more test. The same one twice is one, and the opposite of
// one already there takes its place, since the two would keep nothing.
func (f Filter) With(t CellTest) Filter {
	tests := slices.DeleteFunc(slices.Clone(f.Tests), func(have CellTest) bool {
		have.Not = t.Not
		return have == t
	})
	f.Tests = append(tests, t)
	return f
}

// filterWord is how much of a value the words of a filter quote.
const filterWord = 24

// brief is a value on one line and in at most n characters, to be named in one.
func brief(v string, n int) string {
	v = strings.Join(strings.Fields(v), " ")
	if r := []rune(v); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return v
}

// Words say what f keeps, by the names in columns: `breed is Tabby, age is not
// NULL, "leo"`.
func (f Filter) Words(columns []string) string {
	var out []string
	for _, t := range f.Tests {
		if t.Col < 0 || t.Col >= len(columns) {
			continue
		}
		v := brief(t.Value, filterWord)
		if t.Null {
			v = "NULL"
		} else if v == "" {
			v = "empty"
		}
		is := " is "
		if t.Not {
			is = " is not "
		}
		out = append(out, columns[t.Col]+is+v)
	}
	if f.Text != "" {
		out = append(out, `"`+f.Text+`"`)
	}
	return strings.Join(out, ", ")
}

// FilterRows is the rows of order (display order, as result rows) that f
// keeps. It is order itself when f is off, and otherwise a new slice: order
// stays as it was, for the filter's end and for whoever still reads it.
func FilterRows(order []int, r *model.Result, f Filter) []int {
	if !f.On() || r == nil {
		return order
	}
	q := FoldLower(f.Text)
	var skip []bool
	if q != "" {
		skip = make([]bool, len(r.Columns))
		for _, c := range f.Hidden {
			if c >= 0 && c < len(skip) {
				skip[c] = true
			}
		}
	}
	out := make([]int, 0, 64)
rows:
	for _, ri := range order {
		for _, t := range f.Tests {
			v, null := cellOf(r, ri, t.Col)
			if (null == t.Null && (null || v == t.Value)) == t.Not {
				continue rows
			}
		}
		if q == "" {
			out = append(out, ri)
			continue
		}
		for c, v := range r.Rows[ri] {
			if c < len(skip) && !skip[c] && ContainsFold(v, q) {
				out = append(out, ri)
				break
			}
		}
	}
	return out
}

// KeptRows counts the rows a filter keeps, in place of the result's own count:
// "12 of 1000 rows", and of a cut result "12 of the first 1,000 rows".
func KeptRows(r *model.Result, kept int) string {
	if r.Truncated {
		return fmt.Sprintf("%d of the %s", kept, export.CutRows(len(r.Rows)))
	}
	return fmt.Sprintf("%d of %s", kept, model.CountRows(len(r.Rows)))
}

// ViewSize says how much of r a copy or an export of every row in view holds:
// "8 rows", "incomplete: the first 1,000 rows" when r is cut, and "12 of 1000
// rows, filtered" under a filter, so that a shared table missing rows is no
// surprise to the person who filtered it an hour ago.
func ViewSize(r *model.Result, kept int, filtered bool) string {
	switch {
	case filtered && r.Truncated:
		return "incomplete: " + KeptRows(r, kept) + ", filtered"
	case filtered:
		return KeptRows(r, kept) + ", filtered"
	case r.Truncated:
		return export.CutNote(kept)
	}
	return model.CountRows(kept)
}
