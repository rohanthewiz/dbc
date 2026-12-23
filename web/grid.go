package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/rohanthewiz/rweb"

	"github.com/rohanthewiz/dbc/errtext"
	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/sqlsplit"
	"github.com/rohanthewiz/dbc/userdata"
	"github.com/rohanthewiz/dbc/workspace"
)

// The results grid's server half.
//
// The grid in the page is VIRTUALIZED: it draws only the rows in view and
// fetches them a page at a time, so a 50,000-row result never crosses the
// wire at once. Its VIEW of the result — the sort, which columns are hidden,
// the cursor and range — lives in the page (it is presentation, as the TUI
// keeps it in its grid) and travels with each request that depends on it:
//
//	GET  …/result?from=&n=&sort=&desc=&filter=   a page of display rows (sorted here)
//	GET  …/cell?seq=&sort=&desc=&filter=&row=&col=  one value whole (Inspect)
//	GET  …/find?seq=&sort=&desc=&filter=&cols=&q=&row=&col=&dir=&next=  the next cell holding q
//	GET  …/totals?seq=&sort=&desc=&filter=&cols=&rows=3,14  what a range's numbers come to
//	POST …/copy   {seq, sort, desc, filter, cols, rows, format, transpose}  → {text, html, what}
//	GET  …/export?format=&sort=&desc=&filter=&cols=&seq=&t=1       → a download
//
// FILTERING (N-364) is done here too, over every row and with the TUI's code
// (workspace.FilterRows). A filter is a workspace.Filter as JSON, in a query
// as in a body. A display row is then a row among those kept, so each request
// that names one has to say under what filter.
//
// Sorting happens HERE, with workspace.SortRows — the TUI's comparison — so a
// copy of "sorted by age desc" holds the same rows in the same order from
// either UI. Hiding is simpler: the page just leaves hidden columns out of
// cols, and workspace.Project takes what is listed.
//
// TRANSPOSING is the page's too: a grid turned on its side (records down,
// columns as lines) still selects by result row and column, so slice
// projects exactly as it would upright, and only the rendering differs —
// copy and export turn the projected piece with export.Transpose, so what
// lands on the clipboard has the orientation the grid showed.
//
// Every response carries the result's SEQ, the workspace's number for it
// (workspace.LastResultSeq), which moves when the result on screen does —
// a run, a script's s.Show, another result tab or another connection — and
// only then. A copy or export names the seq it was made against, and one
// that no longer matches is refused (409): a rerun landing between the
// click and the request must not put a different result on the clipboard.
// Because the same result keeps its seq, the page can key a grid view
// (sort, hidden columns, scroll) on it and get it back after looking at
// another result tab or connection.

// gridPage bounds one page of rows. The page asks for a screenful plus
// some; this caps a hand-made request.
const gridPage = 1000

// Auto-sizing mirrors the TUI's grid (tui/grid.go): measure the header and
// the first widthSample values (every value, for a numeric column — see
// workspace.WidestNumeric), and cap a column at maxColWidth characters
// so one long TEXT value cannot push every other column off screen — the
// full value is a double-click away, and a double-click on the header
// border fits past the cap.
const (
	maxColWidth = 40
	widthSample = 500
)

// cellClip is how much of a value a page of rows carries: its first 500
// runes. A grid cell is at most MAX_CH (400) characters wide in the page,
// so a value past that can never show more than its head — yet whole, a
// column of 100 KB JSON documents made a 200-row page about 20 MB, and the
// page flattened, escaped and re-laid-out each visible cell's full string
// on every scroll frame (N-277). A cut value is listed in the page's Cut,
// so the grid ends it with "…" and Inspect asks for it whole (GET …/cell);
// copy and export are rendered here, from the result, and never see the
// clip.
//
//	value  {"id": 1, "body": "…100 KB…"}         in the result, untouched
//	page   {"id": 1, "body": "…  (500 runes)      cells[i][c], cut: [[i, c]]
//	cell   {"id": 1, "bo…                         what the column's width shows
const cellClip = 500

// resultView is a tab's cache of its last result as the grid sees it. The
// order is re-sorted only when the sort changes, not on every page fetch —
// sorting 50,000 rows per scroll step would be the slow part of scrolling.
// The column widths are cached for the same reason: a numeric column is
// measured from every row, which is cheap once and wasteful per page.
type resultView struct {
	res     *model.Result
	seq     int
	numeric []bool
	widths  []int // auto widths, capped (colWidths)
	content []int // content widths, measured to cellClip
	sortCol int
	desc    bool
	sorted  []int            // every row, in the sort's order
	filter  workspace.Filter // that leaves rows out of order
	order   []int            // display row → result row
	rerunOf int              // the seq this result replaced as a rerun, else 0 (workspace.ResultTab.RerunOf)
}

// view returns the tab's current result with its display order for the
// given sort and filter, (re)building the cache when the result or one of them
// moved. A nil view means there is no result.
func (t *tab) view(sortCol int, desc bool, f workspace.Filter) *resultView {
	r, seq, rerunOf := t.ws.LastResultRerun()
	t.viewMu.Lock()
	defer t.viewMu.Unlock()
	if r == nil {
		return nil
	}
	v := &t.rv
	// keyed on the seq, not the pointer: a script's s.Show can hand the
	// same *Result to two shows, which are still two results to the page
	if v.res != r || v.seq != seq {
		num := export.NumericColumns(r)
		*v = resultView{res: r, seq: seq, numeric: num, sortCol: -2, rerunOf: rerunOf}
		v.widths, v.content = colWidths(r, num)
	}
	if sortCol < -1 || sortCol >= len(r.Columns) {
		sortCol = -1
	}
	if sortCol == -1 {
		desc = false
	}
	if v.sorted == nil || v.sortCol != sortCol || v.desc != desc {
		// a NEW slice per sort, never a re-sort in place: an order, once
		// published, is immutable, so a request still reading the old one
		// (a page fetch racing a header click) needs no lock and no copy
		order := make([]int, len(r.Rows))
		workspace.SortRows(order, r, sortCol, desc, v.numeric)
		v.sorted, v.sortCol, v.desc = order, sortCol, desc
		v.order = nil
	}
	if v.order == nil || !v.filter.Same(f) {
		// the same goes for this one: a new slice, or sorted itself
		v.order, v.filter = workspace.FilterRows(v.sorted, r, f), f
	}
	out := *v
	return &out
}

// viewOf is the view a request's query names: sort, desc and filter.
func (t *tab) viewOf(q rweb.ItfRequest) (*resultView, error) {
	f, err := filterParam(q, "filter")
	if err != nil {
		return nil, err
	}
	return t.view(intParam(q.QueryParam("sort"), -1), q.QueryParam("desc") == "1", f), nil
}

// filterParam is the filter a query's param name holds, the zero one when it
// is not there.
func filterParam(q rweb.ItfRequest, name string) (f workspace.Filter, err error) {
	if s := q.QueryParam(name); s != "" {
		if err = json.Unmarshal([]byte(s), &f); err != nil {
			err = badRequest("this filter cannot be read: %v", err)
		}
	}
	return f, err
}

// shownIn is how many of v's rows the grid has: shown, under v's filter.
func (s *Server) shownIn(v *resultView) int { return min(s.shown(v.res), len(v.order)) }

// resultPage is one page of the grid, plus everything the page needs to
// draw the header when it is the first page of a new result.
type resultPage struct {
	Seq      int    `json:"seq"`
	Conn     string `json:"conn"`
	Exec     bool   `json:"exec"`               // a statement that returns no rows
	Affected int64  `json:"affected,omitempty"` // … and how many it changed
	Status   string `json:"status"`             // the status bar's summary

	Columns []string `json:"columns"`
	Numeric []bool   `json:"numeric"` // right-align these
	Widths  []int    `json:"widths"`  // auto widths, in characters, capped
	Content []int    `json:"content"` // content widths for "fit", up to cellClip (past the page's MAX_CH)

	// Info says what each column is, on the first page only, and InfoLater
	// that the schema is still to be read for it (handleDescribe).
	Info      []workspace.ColInfo `json:"info,omitempty"`
	InfoLater bool                `json:"infoLater,omitempty"`

	Total int `json:"total"` // display rows: the result's rows, max_display_rows applied
	Rows  int `json:"rows"`  // the result's rows
	// Kept is the title's count under a filter ("2 of 1000 rows"), and Tests
	// the words for the values it was given ("breed is Tabby"). Both are ""
	// without one.
	Kept  string `json:"kept,omitempty"`
	Tests string `json:"tests,omitempty"`
	// Truncated: the result was cut (at max_rows), so Rows is not all there
	// is, and the page says so in the results bar, before an export and in
	// what it logs of one. More is where the rest is, in words
	// (export.CutRest). Not to be confused with Cut below, which is about
	// long values.
	Truncated bool   `json:"truncated,omitempty"`
	More      string `json:"more,omitempty"`
	// Rest is what the page's "Get more" offers for a cut result.
	Rest []workspace.RestRow `json:"rest,omitempty"`

	Sort int  `json:"sort"` // the result column sorted on, -1 for none
	Desc bool `json:"desc"`
	// RerunOf is the seq of the result this one replaced as a rerun of its
	// tab's statement, 0 otherwise: the grid keeps its sort across a rerun
	// of the result it was showing, and starts any other new result
	// unsorted (grid.js load).
	RerunOf int `json:"rerunOf,omitempty"`

	// At is where the row asked about by at went (handleResult), 0 when the
	// filter leaves it out.
	At int `json:"at,omitempty"`

	From  int         `json:"from"`
	Cells [][]*string `json:"cells"` // display rows from From; nil is SQL NULL
	// Cut lists the cells holding only their first cellClip runes, as
	// [row in Cells, result column] — rare, so a list beats a flag per cell.
	Cut [][2]int `json:"cut,omitempty"`
}

// handleResult is a page of the last result's display rows. With at it is the
// first page under a new filter, and says where display row at of the old one
// (was) is now: the cursor stays on its row, as in the TUI, and the page knows
// rows only by their place in a view.
//
//	GET …/result?from=0&n=200&sort=&desc=&filter=<new>&was=<old>&at=17
func (s *Server) handleResult(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	q := ctx.Request()
	at, was := intParam(q.QueryParam("at"), -1), -1
	if at >= 0 { // before the new view, which takes the old one's place in the cache
		f, err := filterParam(q, "was")
		if err != nil {
			return fail(ctx, err)
		}
		if v := t.view(intParam(q.QueryParam("sort"), -1), q.QueryParam("desc") == "1", f); v != nil && at < len(v.order) {
			was = v.order[at]
		}
	}
	v, err := t.viewOf(q)
	if err != nil {
		return fail(ctx, err)
	}
	if v == nil {
		return ok(ctx, nil)
	}
	r := v.res
	total := s.shownIn(v)
	from := min(max(intParam(q.QueryParam("from"), 0), 0), total)
	n := min(max(intParam(q.QueryParam("n"), 200), 0), gridPage)
	to := min(from+n, total)

	pg := resultPage{
		Seq: v.seq, Conn: r.Conn, Exec: r.IsExec, Affected: r.Affected,
		Status:  workspace.ResultStatus(r, s.cfg.MaxRows, s.shown(r)),
		Columns: r.Columns, Numeric: v.numeric,
		Total: total, Rows: len(r.Rows), Sort: v.sortCol, Desc: v.desc, RerunOf: v.rerunOf,
		From: from, Cells: make([][]*string, 0, to-from),
	}
	pg.Widths, pg.Content = v.widths, v.content
	if from == 0 && !r.IsExec {
		all := false
		pg.Info, all = t.ws.Describe(r)
		pg.InfoLater = !all
	}
	if v.filter.On() {
		pg.Kept = workspace.KeptRows(r, len(v.order))
		if total < len(v.order) {
			pg.Kept += fmt.Sprintf(", %d shown", total) // max_display_rows
		}
		pg.Tests = workspace.Filter{Tests: v.filter.Tests}.Words(r.Columns)
	}
	if r.Truncated {
		pg.Truncated, pg.More = true, export.CutRest(r)
		if rest, cut := t.ws.ResultRest(); cut {
			pg.Rest = rest.Rows()
		}
	}
	if at = slices.Index(v.order, was); at > 0 && at < total {
		pg.At = at
	}
	for d := from; d < to; d++ {
		ri := v.order[d]
		row := make([]*string, len(r.Columns))
		for c := range r.Columns {
			switch {
			case isNull(r, ri, c):
				// nil: SQL NULL
			case c >= len(r.Rows[ri]):
				row[c] = new(string) // a short row's missing cell draws blank, as in the TUI (grid.value)
			default:
				if head, cut := clipRunes(r.Rows[ri][c], cellClip); cut {
					row[c] = &head
					pg.Cut = append(pg.Cut, [2]int{d - from, c})
				} else {
					row[c] = &r.Rows[ri][c] // whole: no copy
				}
			}
		}
		pg.Cells = append(pg.Cells, row)
	}
	return ok(ctx, pg)
}

// clipRunes is s cut to its first n runes, and whether that cut anything.
// Its cost follows n, not len(s): the walk stops at rune n+1. A string of
// at most n bytes has at most n runes, so most values return at once.
func clipRunes(s string, n int) (string, bool) {
	if len(s) <= n {
		return s, false
	}
	i := 0
	for at := range s { // at: the byte offset of each rune in turn
		if i == n {
			return s[:at], true
		}
		i++
	}
	return s, false // n runes or fewer, multi-byte ones
}

// cellValue is one value whole, for Inspect: Value nil is SQL NULL.
type cellValue struct {
	Value *string `json:"value"`
}

// handleCell is one value of the grid whole — the cell under the cursor,
// for Inspect, when its page carried only the head (resultPage.Cut). The
// cell is named as the page sees it: a display row under a sort, and a
// result column. Like a copy it names the seq it was drawn from, and a
// result replaced since is refused (409): Inspect must never show a value
// from a different result than the one on screen.
func (s *Server) handleCell(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	q := ctx.Request()
	v, err := t.viewOf(q)
	if err != nil {
		return fail(ctx, err)
	}
	if v == nil {
		return fail(ctx, badRequest("no result — run a query first"))
	}
	if intParam(q.QueryParam("seq"), 0) != v.seq {
		return fail(ctx, &reqError{status: http.StatusConflict,
			msg: "the result changed since this view was drawn — try again"})
	}
	row, col := intParam(q.QueryParam("row"), -1), intParam(q.QueryParam("col"), -1)
	if row < 0 || row >= s.shownIn(v) || col < 0 || col >= len(v.res.Columns) {
		return fail(ctx, badRequest("no cell at row %d, column %d in this result", row, col))
	}
	ri := v.order[row]
	var out cellValue
	switch {
	case isNull(v.res, ri, col):
		// nil: SQL NULL
	case col >= len(v.res.Rows[ri]):
		out.Value = new(string) // a short row's missing cell, blank as the page drew it
	default:
		out.Value = &v.res.Rows[ri][col]
	}
	return ok(ctx, out)
}

// foundCell is where a find in the grid landed: a display row, and an index
// into the columns the request named.
type foundCell struct {
	Seq     int  `json:"seq"`
	Found   bool `json:"found"`
	Row     int  `json:"row"`
	Col     int  `json:"col"`
	Wrapped bool `json:"wrapped,omitempty"` // past the end, or back past the start
}

// handleFind is the grid's find (/, n, N): the next cell holding q from the
// cursor (row, col), dir=-1 for back, next=1 to leave the cursor's own cell.
// It is the server's to do: the page has only the rows near those in view and
// the heads of long values. The columns are the shown ones, as a copy's are,
// and a result replaced since is refused (409).
//
//	GET …/find?seq=&sort=&desc=&cols=0,2,5&q=ada&row=3&col=1&dir=1&next=1
func (s *Server) handleFind(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	q := ctx.Request()
	v, err := t.viewOf(q)
	if err != nil {
		return fail(ctx, err)
	}
	if v == nil {
		return fail(ctx, badRequest("no result — run a query first"))
	}
	if intParam(q.QueryParam("seq"), 0) != v.seq {
		return fail(ctx, &reqError{status: http.StatusConflict,
			msg: "the result changed since this view was drawn — try again"})
	}
	cols := intList(q.QueryParam("cols"))
	for _, c := range cols {
		if c < 0 || c >= len(v.res.Columns) {
			return fail(ctx, badRequest("no column %d in this result", c))
		}
	}
	rows := s.shownIn(v)
	row := min(max(intParam(q.QueryParam("row"), 0), 0), max(rows-1, 0))
	col := min(max(intParam(q.QueryParam("col"), 0), 0), max(len(cols)-1, 0))
	dir := 1
	if q.QueryParam("dir") == "-1" {
		dir = -1
	}
	out := foundCell{Seq: v.seq}
	out.Row, out.Col, out.Found, out.Wrapped = workspace.FindCell(rows, len(cols), row, col, dir, q.QueryParam("next") == "1",
		workspace.FoldLower(q.QueryParam("q")), func(r, c int) string {
			vals := v.res.Rows[v.order[r]] // a NULL is "NULL" here, as it is drawn
			if cols[c] >= len(vals) {
				return "" // a short row's missing cell, blank as drawn
			}
			return vals[cols[c]]
		})
	return ok(ctx, out)
}

// handleTotals adds up a range of the grid (N-365): the words for it, in parts,
// none when it has no numbers. It is the server's to do as a find is, and
// workspace.TotalsOf's words are the TUI's. The rows are display rows, first and
// last.
func (s *Server) handleTotals(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	q := ctx.Request()
	v, err := t.viewOf(q)
	if err != nil {
		return fail(ctx, err)
	}
	if v == nil {
		return fail(ctx, badRequest("no result — run a query first"))
	}
	if intParam(q.QueryParam("seq"), 0) != v.seq {
		return fail(ctx, &reqError{status: http.StatusConflict,
			msg: "the result changed since this view was drawn — try again"})
	}
	rows := intList(q.QueryParam("rows"))
	if len(rows) != 2 || rows[0] < 0 || rows[1] < rows[0] || rows[1] >= s.shownIn(v) {
		return fail(ctx, badRequest("rows %v are not in this result", rows))
	}
	return ok(ctx, map[string]any{"parts": workspace.TotalsOf(v.res, v.order[rows[0]:rows[1]+1], intList(q.QueryParam("cols"))).Parts()})
}

// isNull reads a real NULL from Raw: Rows has already turned it into the
// text "NULL", which a string column could also hold.
func isNull(r *model.Result, row, col int) bool {
	return row < len(r.Raw) && col < len(r.Raw[row]) && r.Raw[row][col] == nil
}

// colWidths measures each column as the TUI's grid does: the header plus
// room for the sort arrow, and the first widthSample values with newlines
// flattened to one character — or every value of a numeric column (numeric
// is export.NumericColumns(r)), since numbers grow down a result. auto is
// capped at maxColWidth; content, what "fit" sizes to, is not, though a
// text value counts no further than cellClip runes — past the widest the
// page lets a column be (MAX_CH), and all a page carries of it anyway.
func colWidths(r *model.Result, numeric []bool) (auto, content []int) {
	auto, content = make([]int, len(r.Columns)), make([]int, len(r.Columns))
	n := min(len(r.Rows), widthSample)
	for c, name := range r.Columns {
		w := utf8.RuneCountInString(name) + 2
		if c < len(numeric) && numeric[c] {
			w = max(w, workspace.WidestNumeric(r, c))
		} else {
			for i := 0; i < n; i++ {
				head, _ := clipRunes(r.Rows[i][c], cellClip)
				w = max(w, utf8.RuneCountInString(head))
			}
		}
		content[c], auto[c] = w, min(w, maxColWidth)
	}
	return auto, content
}

// ---------------------------------------------------------------------------
// Copy and export
// ---------------------------------------------------------------------------

// viewReq names a piece of the grid: the result (by seq), the sort that
// orders it and the filter that leaves rows out, the result columns to take in display order (the visible ones
// for a whole copy, a range's for a range), and the display rows (inclusive;
// nil for every row).
type viewReq struct {
	Seq    int              `json:"seq"`
	Sort   int              `json:"sort"`
	Desc   bool             `json:"desc"`
	Filter workspace.Filter `json:"filter"`
	Cols   []int            `json:"cols"`
	Rows   *[2]int          `json:"rows"`
	Row    bool             `json:"row"`    // the range is the cursor's whole row ("row 3")
	Hidden int              `json:"hidden"` // columns hidden in the grid, for the words
	Format string           `json:"format"` // "plain" (cells, tab-separated), an export format or a workspace.SQLForm

	// Transpose renders the piece on its side, as the grid shows it when
	// transposed: one line per column, one column per row.
	Transpose bool `json:"transpose"`
}

// firstRow is the 1-based display number of the piece's first row — what a
// transposed piece heads its first record with, so "row 17" in the copy is
// row 17 in the grid.
func (req viewReq) firstRow() int {
	if req.Rows == nil {
		return 1
	}
	return req.Rows[0] + 1
}

// slice resolves a viewReq to the Result it names and the words for the
// log — the TUI's words (grid.Selected), so the two logs read alike:
// "the result (8 rows, 1 column hidden)", "name of row 3", "2×3 cells".
//
// Of a result cut at max_rows, a piece with every row says it is not all
// of them: "the result (incomplete: the first 1,000 rows)", and the same
// after the size of a range over every row the grid shows, which is the
// whole result picked by hand. A smaller range is just what was picked. The
// same goes for a filter: "the result (12 of 1000 rows, filtered)".
func (s *Server) slice(t *tab, req viewReq) (*model.Result, string, error) {
	r, rows, what, err := s.pick(t, req)
	if err != nil {
		return nil, "", err
	}
	return workspace.Project(r, rows, req.Cols), what, nil
}

// pick is slice before the piece is made: the whole result, the piece's result
// rows (its columns are req.Cols), and the words.
func (s *Server) pick(t *tab, req viewReq) (r *model.Result, rows []int, what string, err error) {
	v := t.view(req.Sort, req.Desc, req.Filter)
	if v == nil {
		return nil, nil, "", badRequest("nothing to copy yet — run a query first")
	}
	if req.Seq != v.seq {
		return nil, nil, "", &reqError{status: http.StatusConflict,
			msg: "the result changed since this view was drawn — try again"}
	}
	if len(req.Cols) == 0 {
		return nil, nil, "", badRequest("no columns to copy")
	}
	for _, c := range req.Cols {
		if c < 0 || c >= len(v.res.Columns) {
			return nil, nil, "", badRequest("no column %d in this result", c)
		}
	}
	if req.Rows == nil {
		size := workspace.ViewSize(v.res, len(v.order), v.filter.On())
		if req.Hidden > 0 {
			// said out loud, so a shared table missing a column is never a
			// surprise to the person who hid it last week
			size += ", " + plural(req.Hidden, "column") + " hidden"
		}
		return v.res, v.order, "the result (" + size + ")", nil
	}
	r0, r1 := req.Rows[0], req.Rows[1]
	if r0 < 0 || r1 < r0 || r1 >= len(v.order) {
		return nil, nil, "", badRequest("rows %d–%d are not in this result", r0, r1)
	}
	rows = v.order[r0 : r1+1]
	n, cols := len(rows), len(req.Cols)
	switch {
	case req.Row:
		return v.res, rows, fmt.Sprintf("row %d", r0+1), nil
	case n == 1 && cols == 1:
		return v.res, rows, fmt.Sprintf("%s of row %d", v.res.Columns[req.Cols[0]], r0+1), nil
	}
	what = fmt.Sprintf("%d×%d cells", n, cols)
	if (v.res.Truncated || v.filter.On()) && n == s.shownIn(v) {
		what += " (" + workspace.ViewSize(v.res, n, v.filter.On()) + ")"
	}
	return v.res, rows, what, nil
}

// formatNames are how a copy's format reads in the log — the TUI's words.
var formatNames = map[export.Format]string{
	export.HTML: "a table", export.Markdown: "Markdown", export.CSV: "CSV",
	export.TSV: "TSV", export.JSON: "JSON", export.Text: "an aligned text table",
}

// copyOut is what the page puts on the clipboard: HTML carries a rich
// flavor as well, which the Clipboard API writes as text/html — a real
// table in Teams, Outlook or a doc, even over SSH, where the TUI can only
// send text.
type copyOut struct {
	Text string `json:"text"`
	HTML string `json:"html,omitempty"`
	What string `json:"what"`
}

// handleCopy renders a piece of the grid for the clipboard. The page does
// the write — the browser owns the clipboard — and logs how it landed.
func (s *Server) handleCopy(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	var req viewReq
	if err = decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	if form := workspace.SQLForm(req.Format); form == workspace.SQLIn || form == workspace.SQLInserts {
		// of the rows whichever way the grid is turned
		r, rows, what, err := s.pick(t, req)
		if err != nil {
			return fail(ctx, err)
		}
		if form == workspace.SQLIn && req.Rows == nil {
			what = r.Columns[req.Cols[0]] + " of " + what
		}
		sql, what, err := t.ws.CopySQL(r, rows, req.Cols, form, what)
		if err != nil {
			return fail(ctx, badRequest("%s", err))
		}
		return ok(ctx, copyOut{Text: sql, What: what})
	}
	r, what, err := s.slice(t, req)
	if err != nil {
		return fail(ctx, err)
	}
	if req.Format == "" || req.Format == "plain" {
		if req.Transpose {
			return ok(ctx, copyOut{Text: export.PlainCellsTransposed(r), What: what + ", transposed"})
		}
		return ok(ctx, copyOut{Text: export.PlainCells(r), What: what})
	}
	f, err := export.ParseFormat(req.Format)
	if err != nil {
		return fail(ctx, badRequest("%s", errtext.ForLog(err)))
	}
	how := ""
	if req.Transpose {
		r, how = export.Transpose(r, req.firstRow()), ", transposed"
	}
	c, err := export.ClipContent(r, f)
	if err != nil {
		return fail(ctx, err)
	}
	return ok(ctx, copyOut{Text: c.Text, HTML: c.HTML, What: what + " as " + formatNames[f] + how})
}

// exportTypes are a download's extension and media type, by format.
var exportTypes = map[export.Format][2]string{
	export.CSV:      {"csv", "text/csv; charset=utf-8"},
	export.TSV:      {"tsv", "text/tab-separated-values; charset=utf-8"},
	export.Markdown: {"md", "text/markdown; charset=utf-8"},
	export.HTML:     {"html", "text/html; charset=utf-8"},
	export.JSON:     {"json", "application/json; charset=utf-8"},
	export.Text:     {"txt", "text/plain; charset=utf-8"},
}

// handleExport is ⤓ Export: the whole result, in display order with hidden
// columns left out — the same view a whole-result copy takes, as the TUI's
// export dialog does — as a file download. A GET, so the page can hand it to
// a plain link and let the browser save it.
func (s *Server) handleExport(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	q := ctx.Request()
	f, err := export.ParseFormat(q.QueryParam("format"))
	if err != nil {
		return fail(ctx, badRequest("%s", errtext.ForLog(err)))
	}
	filter, err := filterParam(q, "filter")
	if err != nil {
		return fail(ctx, err)
	}
	req := viewReq{
		Seq: intParam(q.QueryParam("seq"), 0), Sort: intParam(q.QueryParam("sort"), -1),
		Desc: q.QueryParam("desc") == "1", Filter: filter, Cols: intList(q.QueryParam("cols")),
		Transpose: q.QueryParam("t") == "1",
	}
	r, _, err := s.slice(t, req)
	if err != nil {
		return fail(ctx, err)
	}
	if req.Transpose {
		r = export.Transpose(r, req.firstRow())
	}
	// a download is a file: the config's CSV options apply (csv_bom,
	// csv_formula_guard); a copy (handleCopy) never takes them
	out, err := export.RenderWith(r, f, s.cfg.CSVOptions())
	if err != nil {
		return fail(ctx, err)
	}
	name := exportName(r.Conn, f)
	h := ctx.Response()
	h.SetHeader("Content-Type", exportTypes[f][1])
	h.SetHeader("Content-Disposition", `attachment; filename="`+name+`"`)
	h.SetHeader("Cache-Control", "no-store")
	return ctx.WriteString(out)
}

var unsafeFileChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// fileSafe makes a connection name usable in a download's file name.
func fileSafe(s string) string {
	s = strings.Trim(unsafeFileChars.ReplaceAllString(s, "-"), "-.")
	if s == "" {
		return "result"
	}
	return s
}

// ---------------------------------------------------------------------------
// History, table preview, and the statement under the caret
// ---------------------------------------------------------------------------

// historyMax bounds one history listing; the file keeps 500.
const historyMax = 200

// handleHistory is Ctrl+P's list: newest first, filtered by q the way the
// TUI's history filters (the SQL or the connection name holds it). The
// history is shared — the TUI's file — so a query run in either is here.
func (s *Server) handleHistory(ctx rweb.Context) error {
	es := userdata.MatchHistory(s.opt.History.Recent(), ctx.Request().QueryParam("q"))
	if len(es) > historyMax {
		es = es[:historyMax]
	}
	if es == nil {
		es = []userdata.Entry{}
	}
	return ok(ctx, es)
}

// historyRow is an entry with the words for how it ended.
type historyRow struct {
	userdata.Entry
	Ended string `json:"ended,omitempty"` // "✖ failed after 3ms"
	Level string `json:"level,omitempty"` // its colour, as a log line's
	// ValuesText is Entry.Values as a line shows them.
	ValuesText string `json:"valuesText,omitempty"`
}

// tabHistory is GET /api/v1/ws/:id/history's answer: the listing, the scope
// it is in, and the tab's database for the page's scope toggle ("" when the
// tab has no connection: then only "all" exists).
type tabHistory struct {
	Entries []historyRow `json:"entries"`
	Total   int          `json:"total"` // how many match; Entries has the newest historyMax
	Scope   string       `json:"scope"` // "db" or "all"
	DB      string       `json:"db"`    // the database's readable name
}

// handleTabHistory is GET /api/v1/ws/:id/history?q=…&scope=auto|db|all —
// Ctrl+P from a query tab, scoped to the database the tab is on, as the
// TUI's picker is (tui/history.go). It is per tab because
// "this database" is the tab's: two tabs on two databases see two lists.
//
//	scope=db   ─► entries recorded on the tab's database
//	scope=all  ─► every entry (what /api/v1/history lists)
//	scope=auto ─► db if that database has any entries, else all — the
//	              picker's opening view, decided on the unfiltered history
//	              so typing never flips the scope under the user
//
// starred=1 keeps the starred ones of the scope.
//
// The plain /api/v1/history stays as it was, unscoped, for anything that
// already calls it.
func (s *Server) handleTabHistory(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	req := ctx.Request()
	all := s.opt.History.Recent()
	key := t.ws.HistoryKey()
	scope := req.QueryParam("scope")
	switch {
	case key == "":
		scope = "all"
	case scope == "db" || scope == "all":
	default: // auto, or none given
		scope = "all"
		if len(userdata.HistoryIn(all, key)) > 0 {
			scope = "db"
		}
	}
	in := all
	if scope == "db" {
		in = userdata.HistoryIn(all, key)
	}
	if req.QueryParam("starred") == "1" {
		in = userdata.HistoryStarred(in)
	}
	es := userdata.MatchHistory(in, req.QueryParam("q"))
	out := tabHistory{Entries: []historyRow{}, Total: len(es), Scope: scope}
	if key != "" {
		out.DB = t.ws.HistoryDB()
	}
	for _, e := range es[:min(len(es), historyMax)] {
		how, level := workspace.HowItEnded(e)
		out.Entries = append(out.Entries, historyRow{Entry: e, Ended: how, Level: levelNames[level], ValuesText: workspace.ValuesText(e.Values)})
	}
	return ok(ctx, out)
}

// handleStar is POST /api/v1/history/star {at, conn, on}: the entry of that
// name (userdata.EntryID) is kept, or no longer.
func (s *Server) handleStar(ctx rweb.Context) error {
	var req struct {
		userdata.EntryID
		On bool `json:"on"`
	}
	if err := decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	found, err := s.opt.History.SetStar(req.EntryID, req.On)
	if err != nil {
		return fail(ctx, err)
	}
	if !found {
		return fail(ctx, notFound("that statement is no longer in the history"))
	}
	return ok(ctx, map[string]any{"on": req.On})
}

// handleAgain is POST /api/v1/ws/:id/again {at, conn}: that entry's statement,
// run into a result tab of its own (workspace.RunAgain). What it asks is
// answered as a run's is, by the same body with ok or values added.
func (s *Server) handleAgain(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	var req struct {
		userdata.EntryID
		OK     string            `json:"ok"`
		Values map[string]string `json:"values"`
	}
	if err = decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	st, err := t.ws.RunAgain(req.EntryID, workspace.Answers{OK: req.OK, Values: req.Values})
	if err != nil {
		t.notes(st.Notes) // the refusal itself is the dialog's to show
		return fail(ctx, err)
	}
	s.launch(t, st)
	return ok(ctx, map[string]any{"tag": st.Tag})
}

type previewReq struct {
	Name string `json:"name"`
}

// handlePreview is a double-click on a table: its first 100 rows, run the
// TUI's way (tui/sidebar.go) — recorded in the history, since it is what the
// user would have typed, but not put in the editor, whose text is theirs.
// The name must be one the sidebar listed: this is not a way to run SQL.
func (s *Server) handlePreview(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	var req previewReq
	if err = decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	if !slices.ContainsFunc(tables(t.ws), func(r tabRef) bool { return r.QName == req.Name }) {
		return fail(ctx, badRequest("no table %q on %s", req.Name, t.ws.Active()))
	}
	stmt := fmt.Sprintf("SELECT * FROM %s LIMIT 100", req.Name)
	st, err := t.ws.RunStmts([]string{stmt}, "preview "+req.Name)
	if err != nil {
		t.notes(st.Notes)
		if r, isRefusal := asRefusal(err); isRefusal {
			t.notes([]workspace.Note{r.Note})
		}
		return fail(ctx, err)
	}
	s.launch(t, st)
	return ok(ctx, map[string]any{"tag": st.Tag})
}

// handleColumns is the tables menu's "Show columns": the table's
// information_schema.columns rows, run into the grid and recorded in the
// history like a preview. The body is a previewReq, as both name one
// sidebar table. The workspace resolves the name against its own catalog
// and refuses one it does not hold, so this is no more a way to run SQL
// than the preview is.
func (s *Server) handleColumns(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	var req previewReq
	if err = decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	st, err := t.ws.ShowColumns(req.Name)
	if err != nil {
		t.notes(st.Notes)
		if r, isRefusal := asRefusal(err); isRefusal {
			t.notes([]workspace.Note{r.Note})
		}
		return fail(ctx, err)
	}
	s.launch(t, st)
	return ok(ctx, map[string]any{"tag": st.Tag})
}

type stmtReq struct {
	Buffer string `json:"buffer"`
	Caret  int    `json:"caret"`
	// Driver is the active connection's (the page's state.driver): the
	// engine whose rule decides where a string ends (sqlsplit.DialectOf),
	// so the marked statement and the folds are the ones the run splits —
	// the run reads it off its workspace (Workspace.Dialect). "" is Generic.
	Driver string `json:"driver"`
}

// handleStmt is the statement under the caret, for the editor's marker —
// in UTF-16 units, as the page counts. It asks the same splitter a run
// uses, so the marked statement is the one Ctrl+Enter runs: a JavaScript
// copy of the splitter would sooner or later disagree about a quote or a
// dollar-quoted body. {0, 0} when the buffer holds fewer than two
// statements, since marking the only one says nothing.
func (s *Server) handleStmt(ctx rweb.Context) error {
	var req stmtReq
	if err := decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	if len(req.Buffer) > maxBuffer {
		return ok(ctx, [2]int{})
	}
	r := workspace.StmtRange(req.Buffer, byteOffset(req.Buffer, req.Caret), sqlsplit.DialectOf(req.Driver))
	return ok(ctx, [2]int{utf16Len(req.Buffer[:r[0]]), utf16Len(req.Buffer[:r[1]])})
}

// handleFolds is the editor's fold ranges (sqlsplit.Folds): each
// multi-line statement, and the multi-line parenthesised blocks inside it,
// as [header, last] pairs of UTF-16 offsets — the page turns them into
// lines with its own model, which agrees with Monaco about "\r\n". It is
// the splitter's for the reason handleStmt is: a fold hides exactly the
// statement Ctrl+Enter runs. Stateless and tab-free, like handlePicks; a
// buffer past maxBuffer folds nothing.
func (s *Server) handleFolds(ctx rweb.Context) error {
	var req stmtReq // Buffer and Driver are read
	if err := decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	out := [][2]int{}
	if len(req.Buffer) > maxBuffer {
		return ok(ctx, out)
	}
	folds := sqlsplit.DialectOf(req.Driver).Folds(req.Buffer)
	offs := make([]int, 0, 2*len(folds))
	for _, f := range folds {
		offs = append(offs, f.Start, f.End)
	}
	units := utf16At(req.Buffer, offs)
	for _, f := range folds {
		out = append(out, [2]int{units[f.Start], units[f.End]})
	}
	return ok(ctx, out)
}

// formatReq is a buffer, or the selected piece of one, to lay out, and
// the driver whose engine reads its strings (stmtReq's Driver).
type formatReq struct {
	Buffer string `json:"buffer"`
	Driver string `json:"driver"`
}

// formatResp is the laid-out text; changed is false when it is the text as
// sent, so the page can leave the editor (and its undo stack) alone.
type formatResp struct {
	Text    string `json:"text"`
	Changed bool   `json:"changed"`
}

// handleFormat lays out SQL with sqlsplit.FormatSpan — the TUI's ⌥⇧F, so
// a query formats the same in both, keywords in the case format_keywords
// asks for (config.Config.FormatOptions). The option is read here, server
// side, rather than sent by the page, so the page needs no setting of its
// own and the two UIs cannot disagree. The page's Monaco asks for it as the
// SQL languages' formatting provider (editor.js registerFormatting), for
// the whole buffer or the selection. Stateless and tab-free, like
// handleFolds; a buffer past maxBuffer comes back unchanged.
func (s *Server) handleFormat(ctx rweb.Context) error {
	var req formatReq
	if err := decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	if len(req.Buffer) > maxBuffer {
		return ok(ctx, formatResp{Text: req.Buffer})
	}
	out := sqlsplit.DialectOf(req.Driver).FormatSpanWith(req.Buffer, s.cfg.FormatOptions())
	return ok(ctx, formatResp{Text: out, Changed: out != req.Buffer})
}

// utf16At converts byte offsets into s to UTF-16 offsets in one pass over
// s, rather than a utf16Len of the prefix per offset: a long console can
// hold thousands of folds, and that would be quadratic in its size. Each
// offset must sit on a rune boundary, as the splitter's always do.
func utf16At(s string, offs []int) map[int]int {
	want := slices.Clone(offs)
	slices.Sort(want)
	out := make(map[int]int, len(want))
	units, k := 0, 0
	for i, r := range s {
		for k < len(want) && want[k] <= i {
			out[want[k]] = units
			k++
		}
		units++
		if r >= 0x10000 { // outside the BMP: a surrogate pair in UTF-16
			units++
		}
	}
	for ; k < len(want); k++ { // at or past the end
		out[want[k]] = units
	}
	return out
}

// picksResp is what Run and Run all would execute right now, for the
// editor's right-click menu: each row's label names its statements
// ("Run statement 2/4", "Run all 4 statements") and a row that would run
// nothing — or the same thing as the row above it — is drawn dim with the
// reason, the TUI's openEditorMenu rules.
//
// N and All are counts, not the statements: the menu only labels and
// greys rows, and a run re-picks from the editor as it is when clicked.
type picksResp struct {
	Tag    string `json:"tag"`    // workspace.Pick's tag ("" when nothing to run)
	N      int    `json:"n"`      // statements Run would execute
	AllTag string `json:"allTag"` // workspace.PickAll's tag
	All    int    `json:"all"`    // statements Run all would execute
	// Same: Run all would execute exactly what Run does — a selection
	// already covering every statement. (A one-statement buffer is the
	// other such case; the page tells it from All == 1 and words it apart.)
	Same bool `json:"same"`
}

// handlePicks answers picksResp for the editor state a run would send.
// It asks workspace.Pick and PickAll themselves, for the reason handleStmt
// does: a JavaScript copy of the splitter would sooner or later disagree
// with the run about what a statement is. Stateless and tab-free — it
// needs no connection, so the menu reads the same before the first
// connect. A buffer past maxBuffer answers "nothing", as handleStmt does;
// the run itself still says why when one is clicked.
func (s *Server) handlePicks(ctx rweb.Context) error {
	var req runReq
	if err := decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	if len(req.Buffer) > maxBuffer {
		return ok(ctx, picksResp{})
	}
	ed := workspace.Editor{Text: req.Buffer, Caret: byteOffset(req.Buffer, req.Caret), Selection: req.Selection}
	d := sqlsplit.DialectOf(req.Driver)
	stmts, tag := workspace.Pick(ed, d)
	all, allTag := workspace.PickAll(req.Buffer, d)
	return ok(ctx, picksResp{Tag: tag, N: len(stmts), AllTag: allTag, All: len(all),
		Same: len(all) > 0 && slices.Equal(stmts, all)})
}

// utf16Len is the length of s in UTF-16 code units — byteOffset's inverse.
func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n++
		if r >= 0x10000 {
			n++
		}
	}
	return n
}

// ---------------------------------------------------------------------------
// Small parsers
// ---------------------------------------------------------------------------

// intParam parses a query parameter, def when it is missing or not a number.
func intParam(s string, def int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

// intList parses "0,2,5"; anything that is not a number is dropped (and a
// column list that ends up empty is refused by slice).
func intList(s string) []int {
	var out []int
	for _, p := range strings.Split(s, ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}
