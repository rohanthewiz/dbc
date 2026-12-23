package workspace

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/rohanthewiz/dbc/model"
)

func TestTotals(t *testing.T) {
	for _, c := range []struct {
		what  string
		cells []any // a string is text as drawn, whatever sent it
		want  string
	}{
		{"money, as Postgres sends it", []any{"1200.50", "3.00", "1.00"}, "3 cells · sum 1,204.50 · avg 401.50 · min 1.00 · max 1,200.50"},
		{"exact where a float is not", []any{"0.10", "0.20"}, "2 cells · sum 0.30 · avg 0.15 · min 0.10 · max 0.20"},
		{"integers", []any{int64(1), int64(2), int64(4)}, "3 cells · sum 7 · avg 2.33 · min 1 · max 4"},
		{"an even average", []any{int64(4), int64(6)}, "2 cells · sum 10 · avg 5 · min 4 · max 6"},
		{"below nothing", []any{"-1500", "300", "-0.5"}, "3 cells · sum -1,200.5 · avg -400.17 · min -1,500 · max 300"},
		{"NULLs and texts are left out", []any{int64(5), nil, "Leo", int64(7), "007", "1.2.3", "12.", "-", ""}, "9 cells · 2 numbers · sum 12 · avg 6 · min 5 · max 7"},
		{"nothing to add up", []any{"a", int64(3)}, ""},
		{"floats' own spelling", []any{1e+21, 2.5, 1e-7}, "3 cells · sum 1,000,000,000,000,000,000,002.5 · avg 333,333,333,333,333,333,334.166667 · min 1e-07 · max 1,000,000,000,000,000,000,000"},
		{"beyond writing out", []any{1e300, 2e300}, "2 cells · sum 3e+300 · avg 1.5e+300 · min 1e+300 · max 2e+300"},
		{"a float's noise", []any{0.1 + 0.2, 0.3}, "2 cells · sum 0.6 · avg 0.3 · min 0.3 · max 0.3"},
		{"past an int64", []any{"999999999999999999", "999999999999999999", "999999999999999999", "999999999999999999", "999999999999999999",
			"999999999999999999", "999999999999999999", "999999999999999999", "999999999999999999", "999999999999999999", "0.01"},
			"11 cells · sum 9,999,999,999,999,999,990.01 · avg 909,090,909,090,909,090.00 · min 0.01 · max 999,999,999,999,999,999"},
		{"a wide one", []any{"12345678901234567890.12", "0.88"}, "2 cells · sum 12,345,678,901,234,567,891.00 · avg 6,172,839,450,617,283,945.50 · min 0.88 · max 12,345,678,901,234,567,890.12"},
	} {
		r := &model.Result{Columns: []string{"v"}}
		var rows []int
		for i, v := range c.cells {
			text := fmt.Sprint(v)
			if v == nil {
				text = "NULL"
			}
			r.Rows, r.Raw, rows = append(r.Rows, []string{text}), append(r.Raw, []any{v}), append(rows, i)
		}
		if got := strings.Join(TotalsOf(r, rows, []int{0}).Parts(), " · "); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.what, got, c.want)
		}
	}
}

// The TUI adds up as many cells as this in the frame of a drag (tui
// asyncTotals).
func TestTotalsBudget(t *testing.T) {
	r := &model.Result{Columns: []string{"id", "price"}}
	rows := make([]int, 50_000)
	for i := range rows {
		rows[i] = i
		r.Rows = append(r.Rows, []string{fmt.Sprint(i), fmt.Sprintf("%d.%02d", i%900, i%100)})
	}
	best := time.Hour
	for range 5 {
		start := time.Now()
		if got := TotalsOf(r, rows, []int{0, 1}); got.Numbers != 100_000 {
			t.Fatalf("%+v", got)
		}
		best = min(best, time.Since(start))
	}
	t.Logf("100,000 cells in %s", best)
	if best > 50*time.Millisecond { // about 1.5 ms on an M-series laptop
		t.Errorf("adding up 100,000 cells took %s", best)
	}
}

// Digits in a column of text are codes; in one of no known type they may be a
// decimal a driver hands over as text.
func TestTotalsOfText(t *testing.T) {
	r := &model.Result{Columns: []string{"zip", "total"}, Types: []string{"varchar(5)", ""},
		Rows: [][]string{{"90210", "1.50"}, {"10001", "2.50"}}, Raw: [][]any{{"90210", "1.50"}, {"10001", "2.50"}}}
	if p := TotalsOf(r, []int{0, 1}, []int{0}).Parts(); p != nil {
		t.Errorf("zips came to %v", p)
	}
	if p := strings.Join(TotalsOf(r, []int{0, 1}, []int{0, 1}).Parts(), " · "); p != "4 cells · 2 numbers · sum 4.00 · avg 2.00 · min 1.50 · max 2.50" {
		t.Errorf("both: %s", p)
	}
}
