package workspace

import (
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/model"
)

// The totals of a selection (N-365): what the numbers among the cells picked
// come to, for the line under or over the grid.
//
//	12 cells · sum 1,204.50 · avg 100.38 · min 3.00 · max 240.00
//
// A number is told by its text and not by its Go type: Postgres hands NUMERIC
// over as text, and MySQL everything, and money is what gets summed most. Added
// up as decimals, too, so 0.10 + 0.20 is 0.30 and a balance of eighteen digits
// keeps its cents. What is a code is no number: every text of a column whose type
// says text, and in a column of no known type one with a leading zero ("007").

// Totals is what the numbers among some cells come to.
type Totals struct {
	Cells   int // picked
	Numbers int // of them; the others are NULLs and texts
	// The four, as they are shown. "" with fewer than two numbers.
	Sum, Avg, Min, Max string
}

// Parts are the words, the most wanted first, so a line with less room can
// leave out the last ones. nil when there is nothing to add up.
func (t Totals) Parts() []string {
	if t.Numbers < 2 {
		return nil
	}
	out := []string{export.Count(t.Cells) + " cells"}
	if t.Numbers < t.Cells {
		// said, since an average over them is not one over the cells
		out = append(out, export.Count(t.Numbers)+" numbers")
	}
	return append(out, "sum "+t.Sum, "avg "+t.Avg, "min "+t.Min, "max "+t.Max)
}

// TotalsOf adds up the cells of r in the given result rows and columns.
func TotalsOf(r *model.Result, rows, cols []int) Totals {
	t := Totals{Cells: len(rows) * len(cols)}
	cols = slices.DeleteFunc(slices.Clone(cols), func(c int) bool { return export.IsText(r, c) })
	var a adder
	for _, ri := range rows {
		row := r.Rows[ri]
		for _, c := range cols {
			if c < 0 || c >= len(row) {
				continue
			}
			if n, ok := parseDecimal(row[c]); ok {
				a.add(n)
			} else if f, ok := rawFloat(r, ri, c); ok {
				a.addFloat(f)
			}
		}
	}
	if t.Numbers = a.n; a.n < 2 {
		return t
	}
	t.Sum, t.Avg, t.Min, t.Max = a.totals()
	return t
}

// rawFloat is a cell the text of which is not a plain decimal and which the
// driver says is a number: 1e+06.
func rawFloat(r *model.Result, row, col int) (float64, bool) {
	if row >= len(r.Raw) || col >= len(r.Raw[row]) {
		return 0, false
	}
	switch r.Raw[row][col].(type) {
	case float64, float32:
		f := toFloat(r.Raw[row][col])
		return f, !math.IsNaN(f) && !math.IsInf(f, 0)
	}
	return 0, false
}

// decimal is m / 10^scale, or wide when m does not hold its digits.
type decimal struct {
	m     int64
	scale int
	wide  *big.Rat
}

// maxDigits is how many digits always fit an int64.
const maxDigits = 18

var pow10 = func() (p [maxDigits + 1]int64) {
	p[0] = 1
	for i := 1; i < len(p); i++ {
		p[i] = p[i-1] * 10
	}
	return p
}()

// parseDecimal reads a plain decimal: a sign, digits, a point and digits. It
// is one pass over the text and allocates only for a wide one, as a whole
// column can be selected.
func parseDecimal(s string) (decimal, bool) {
	digits := s
	neg := len(s) > 0 && s[0] == '-'
	if neg {
		digits = s[1:]
	}
	if digits == "" || digits[0] < '0' || digits[0] > '9' || digits[0] == '0' && len(digits) > 1 && digits[1] != '.' {
		return decimal{}, false
	}
	var d decimal
	point := -1
	for i := 0; i < len(digits); i++ {
		switch b := digits[i]; {
		case b >= '0' && b <= '9':
			if i <= maxDigits { // past that the loop goes on only to see that it is a number
				d.m = d.m*10 + int64(b-'0')
			}
		case b == '.' && point < 0 && i < len(digits)-1:
			point = i
		default:
			return decimal{}, false
		}
	}
	n := len(digits)
	if point >= 0 {
		d.scale = n - 1 - point
		n--
	}
	if n > maxDigits {
		w, ok := new(big.Rat).SetString(s)
		return decimal{scale: d.scale, wide: w}, ok
	}
	if neg {
		d.m = -d.m
	}
	return d, true
}

func (d decimal) rat() *big.Rat {
	if d.wide != nil {
		return d.wide
	}
	return big.NewRat(d.m, pow10[d.scale])
}

// less compares without a big.Rat where it can: over a column of one scale it
// is one comparison.
func (d decimal) less(o decimal) bool {
	if d.wide == nil && o.wide == nil {
		if d.scale == o.scale {
			return d.m < o.m
		}
		if a, b := float64(d.m)/float64(pow10[d.scale]), float64(o.m)/float64(pow10[o.scale]); math.Abs(a-b) > 1e-9*math.Abs(a) {
			return a < b
		}
	}
	return d.rat().Cmp(o.rat()) < 0
}

// adder adds decimals up: a sum in int64 for each scale, moved into the exact
// one before it could overflow.
type adder struct {
	n        int
	sums     [maxDigits + 1]int64
	exact    big.Rat
	scale    int // the most decimals any of them has
	min, max decimal
}

func (a *adder) add(d decimal) {
	if a.n == 0 || d.less(a.min) {
		a.min = d
	}
	if a.n == 0 || a.max.less(d) {
		a.max = d
	}
	a.n++
	a.scale = max(a.scale, d.scale)
	if d.wide != nil {
		a.exact.Add(&a.exact, d.wide)
		return
	}
	// each is under 10^18 and an int64 holds 9.2 of those
	if s := a.sums[d.scale] + d.m; s > 8*pow10[maxDigits] || s < -8*pow10[maxDigits] {
		a.exact.Add(&a.exact, big.NewRat(s, pow10[d.scale]))
		a.sums[d.scale] = 0
	} else {
		a.sums[d.scale] = s
	}
}

func (a *adder) addFloat(f float64) {
	// the shortest decimal that is this float, which is what its text says
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if d, ok := parseDecimal(s); ok {
		a.add(d)
	}
}

func (a *adder) totals() (sum, avg, least, most string) {
	total := &a.exact
	for scale, m := range a.sums {
		if m != 0 {
			total.Add(total, big.NewRat(m, pow10[scale]))
		}
	}
	mean := new(big.Rat).Quo(total, big.NewRat(int64(a.n), 1))
	// an average has decimals where its numbers have none, but only those it
	// needs: 2.33, and 5 rather than 5.00
	avg = decimals(mean, max(a.scale, 2))
	if a.scale < 2 && strings.Contains(avg, ".") && !strings.Contains(avg, "e") {
		avg = strings.TrimRight(strings.TrimRight(avg, "0"), ".")
	}
	return decimals(total, a.scale), avg, decimals(a.min.rat(), a.min.scale), decimals(a.max.rat(), a.max.scale)
}

// mostDecimals is how many are shown. Past that they are a float's noise.
const mostDecimals = 6

// mostWhole is how many digits before the point are written out: a float may
// have 300 of them.
const mostWhole = 24

// decimals is r with scale decimals and separators: 1,204.50.
func decimals(r *big.Rat, scale int) string {
	s := r.FloatString(min(scale, mostDecimals))
	if scale > mostDecimals {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
		if f, _ := r.Float64(); f != 0 && math.Abs(f) < 1e-4 { // too small to be seen that way
			return strconv.FormatFloat(f, 'g', 4, 64)
		}
	}
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	whole, rest, _ := strings.Cut(s, ".")
	if len(whole) > mostWhole {
		f, _ := r.Float64()
		return strconv.FormatFloat(f, 'g', 6, 64)
	}
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if rest != "" {
		rest = "." + rest
	}
	if sign != "" && strings.Trim(whole+rest, "0.") == "" {
		sign = "" // rounded to nothing
	}
	return sign + whole + rest
}
