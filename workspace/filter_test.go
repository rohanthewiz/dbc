package workspace

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/rohanthewiz/dbc/model"
)

func filterResult() *model.Result {
	return &model.Result{
		Columns: []string{"name", "breed", "age"},
		Rows: [][]string{{"Leo", "Bengal", "9"}, {"Luna", "Siamese", "3"}, {"Cleo", "NULL", "3"},
			{"Oliver", "NULL", "2"}, {"short"}},
		Raw: [][]any{{"Leo", "Bengal", int64(9)}, {"Luna", "Siamese", int64(3)}, {"Cleo", nil, int64(3)},
			{"Oliver", "NULL", int64(2)}, {"short"}},
	}
}

func TestFilterRows(t *testing.T) {
	r := filterResult()
	order := []int{4, 3, 2, 1, 0} // a sort's: what is kept stays in it
	for _, c := range []struct {
		what string
		f    Filter
		want []int
		say  string
	}{
		{"off", Filter{}, order, ""},
		{"text, any case, any column", Filter{Text: "LEO"}, []int{2, 0}, `"LEO"`},
		{"text, not in a hidden column", Filter{Text: "s", Hidden: []int{1}}, []int{4}, `"s"`},
		{"only a value", Filter{}.With(TestOf(r, 1, 2, false)), []int{2, 1}, "age is 3"},
		{"not a value", Filter{}.With(TestOf(r, 1, 2, true)), []int{4, 3, 0}, "age is not 3"},
		{"a NULL is not the word", Filter{}.With(TestOf(r, 2, 1, false)), []int{2}, "breed is NULL"},
		{"nor the word a NULL", Filter{}.With(TestOf(r, 3, 1, false)), []int{3}, "breed is NULL"},
		{"a missing cell is blank", Filter{}.With(TestOf(r, 4, 1, false)), []int{4}, "breed is empty"},
		{"all of them", Filter{Text: "l"}.With(TestOf(r, 1, 2, false)).With(TestOf(r, 1, 0, true)), []int{2}, `age is 3, name is not Luna, "l"`},
		{"nothing", Filter{Text: "nowhere"}, []int{}, `"nowhere"`},
	} {
		if got := FilterRows(order, r, c.f); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.what, got, c.want)
		}
		if got := c.f.Words(r.Columns); got != c.say {
			t.Errorf("%s: says %q, want %q", c.what, got, c.say)
		}
	}
	if !slices.Equal(order, []int{4, 3, 2, 1, 0}) {
		t.Errorf("the order was written to: %v", order)
	}
}

// The same test twice is one, and its opposite takes its place.
func TestFilterWith(t *testing.T) {
	r := filterResult()
	only, not := TestOf(r, 0, 1, false), TestOf(r, 0, 1, true)
	f := Filter{}.With(only).With(only)
	if len(f.Tests) != 1 || f.With(not).Tests[0] != not || len(f.With(not).Tests) != 1 {
		t.Errorf("tests: %+v, then %+v", f.Tests, f.With(not).Tests)
	}
	g := Filter{Text: "a"}
	if !f.Same(Filter{}.With(only)) || f.Same(f.With(TestOf(r, 1, 1, true))) || g.Same(Filter{Text: "a", Hidden: []int{1}}) ||
		!f.Same(Filter{Hidden: []int{1}}.With(only)) {
		t.Error("Same: the hidden columns matter to the text alone")
	}
}

func TestViewSize(t *testing.T) {
	whole, cut := &model.Result{Rows: make([][]string, 40)}, &model.Result{Rows: make([][]string, 1000), Truncated: true}
	for _, c := range []struct{ got, want string }{
		{ViewSize(whole, 40, false), "40 rows"},
		{ViewSize(whole, 12, true), "12 of 40 rows, filtered"},
		{ViewSize(cut, 1000, false), "incomplete: the first 1,000 rows"},
		{ViewSize(cut, 12, true), "incomplete: 12 of the first 1,000 rows, filtered"},
	} {
		if c.got != c.want {
			t.Errorf("%q, want %q", c.got, c.want)
		}
	}
}

// A key typed in the filter line is answered in the frame after it, over as
// many rows as the TUI filters on its event loop (tui asyncSortRows).
func TestFilterRowsBudget(t *testing.T) {
	r := &model.Result{Columns: []string{"id", "name", "note", "at"}}
	for i := range 50_000 {
		r.Rows = append(r.Rows, []string{fmt.Sprint(i), fmt.Sprintf("Customer %d", i), "a note of the usual length, in a few words", "2026-12-22 10:11:12"})
	}
	order := make([]int, len(r.Rows))
	for i := range order {
		order[i] = i
	}
	best := time.Hour
	for range 5 {
		start := time.Now()
		if got := FilterRows(order, r, Filter{Text: "customer 4999"}); len(got) != 11 {
			t.Fatalf("%d rows kept", len(got))
		}
		best = min(best, time.Since(start))
	}
	t.Logf("50,000 rows of four columns in %s", best)
	if best > 100*time.Millisecond { // about 8 ms on an M-series laptop
		t.Errorf("filtering 50,000 rows took %s", best)
	}
}
