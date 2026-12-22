package export

import (
	"strconv"
	"strings"

	"github.com/rohanthewiz/dbc/model"
)

// The words for a result cut at max_rows (model.Result.Truncated).
//
// "1000 rows" alone reads as the whole answer, so wherever a cut result is
// shown or leaves dbc, these stand in for its plain row count (N-346):
//
//	results bar, TUI and web   first 1,000 rows · more on the server
//	export dialog              incomplete: the first 1,000 rows — more on the server
//	copy and export messages   the result (incomplete: the first 1,000 rows) as CSV
//	a script's s.Export        out.csv is incomplete: the first 1,000 rows …
//
// They live here because everything that shows or exports a result already
// imports this package, scripts (sdb) included, which cannot import
// workspace. dbc web's page writes the same words in grid.js.
//
// The headless notes on stderr (main.go noteSetTruncatedAt) keep their own
// wording: they name the flag that lifts the cap, which a UI does not have.

// CutRows counts n rows of a cut result: "first 1,000 rows".
func CutRows(n int) string {
	if n == 1 {
		return "first row"
	}
	return "first " + thousands(n) + " rows"
}

// CutNote says that a copy or an export holding n rows of a cut result is
// not all of it: "incomplete: the first 1,000 rows".
func CutNote(n int) string { return "incomplete: the " + CutRows(n) }

// CutRest says where the rows past the cut are. For a query that is the
// server. A pipeline's preview is cut by its preview sink instead, and its
// rows may come from a file or an API, so "on the server" could be untrue
// there. Such a result is told by its Query, "preview <what>", the name the
// sink gives it (pipeline previewSink) and which both UIs' landPreview read;
// no SQL statement starts with that word.
func CutRest(r *model.Result) string {
	if strings.HasPrefix(r.Query, "preview ") {
		return "more in the source"
	}
	return "more on the server"
}

// Count is n (a count, so never negative) with separators, for the words
// around a cut that name a number of rows: 10,000.
func Count(n int) string { return thousands(n) }

// thousands is n (a count, so never negative) with separators: 1,000.
func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
