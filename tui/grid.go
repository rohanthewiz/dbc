package tui

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/rivo/uniseg"

	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/workspace"
)

// grid is the results table.
//
// It is VIRTUALIZED: only the rows and columns that fit are drawn each frame,
// so a 50,000-row result costs the same to draw as a 50-row one. (The former
// tview table built a widget per cell up front, which is why max_display_rows
// exists; the cap is still honored, so the setting means what it always has.)
//
// COORDINATES. A "row" here is a DISPLAY row — an index into order, which is
// the sorted view of the result's rows. Sorting permutes order and nothing
// else, so the cursor, the selection, a copy, and a click all work in what
// the user sees, and the result itself is never reordered.
//
//	┌ gutter ┬─ col leftCol ─┬─ col leftCol+1 ─┬ …   ▲ ← vertical scrollbar
//	│   #    │ header        │ header          │     █
//	│   1    │ value         │ value           │     │
//	└────────┴───────────────┴─────────────────┴──── ▼
//
// Horizontal scrolling is by whole columns (leftCol), which keeps every
// visible column's left edge aligned to a cell boundary and makes the
// column under a click a simple walk of the drawn widths.
//
// A "col" is likewise a DISPLAY column — an index into cols, the result's
// columns minus the hidden ones — for the same reason rows go through
// order: the cursor, a range, a click and a copy all mean what is on
// screen, and hiding a column is one rebuild of cols rather than a skip
// test in every walk. Per-column facts that belong to the data (widths,
// numeric, the sort column, hidden) stay indexed by RESULT column, so they
// survive a column being hidden and shown again.
//
//	result cols   0    1    2    3    4        hidden = {1, 3}
//	cols        [ 0,        2,        4 ]      display col 1 → result col 2
type grid struct {
	res *model.Result
	// seq is res's workspace seq (workspace.ResultTab.Seq), kept by
	// syncResults: a rerun's result names the seq it replaced (RerunOf),
	// and the sort carries over only when that is the result this grid
	// was showing (SetRerun)
	seq int
	// all is every row of the result in the sort's order, and order the rows
	// the filter keeps of them: all itself with no filter (filter.go).
	// Neither is written to once it is set: a sort makes a new one, so work
	// off the loop reads them as they were.
	all        []int
	order      []int // display row → result row
	displayCap int   // max_display_rows, 0 for none
	shown      int   // the rows of order that are drawn, displayCap applied

	// filter leaves rows out, applied is the one order was made with, and
	// fline the line under the rows that says and edits it, nil without one.
	filter, applied workspace.Filter
	fline           *findLine

	sortCol  int // result column, -1 = result order
	sortDesc bool
	// An off-loop sort or filter (arrange, for a result past asyncSortRows):
	// sortGen counts the requests, and an answer is applied only while it is
	// still the latest (sorted); sorting says a sort is out, and filtering a
	// filter, for the header strip; sortCmd is one waiting to be started,
	// which Update takes on its way out (Model.gridCmds).
	sortGen            int
	sorting, filtering bool
	sortCmd            tea.Cmd

	cols   []int  // display column → result column (the visible ones, in order)
	hidden []bool // per result column

	widths  []int  // per result column, auto-sized, in cells, content only (no padding)
	userW   []int  // per result column, a width set by hand (drag, keys); 0 = auto
	numeric []bool // per result column: right-align these

	// info is what each result column is, once described (describe.go):
	// infoOf is the result it was said of, and infoAll that there is no more
	// to come.
	info    []workspace.ColInfo
	infoOf  *model.Result
	infoAll bool

	cur, anc cell2 // cursor, and the other corner of a range selection
	sel      bool
	// totals are what the range's numbers come to (totals.go), adding says
	// they are being added up off the loop, and arranged counts the changes of
	// which rows and columns are where, which make them another range's.
	totals   gridTotals
	adding   bool
	arranged int

	top, leftCol int
	// reveal asks the next Draw to bring the cursor's column into view once
	// it knows the column geometry (set by Transpose, which cannot)
	reveal bool

	// Geometry of the last draw, in canvas coordinates, for hit-testing.
	view   Rect  // the data rows
	head   Rect  // the header band
	gutter Rect  // row numbers
	colX   []int // canvas x where each visible column starts; index i is leftCol+i
	colW   []int // drawn width of each visible column (content + padding)
	vbar   Rect  // vertical scrollbar
	hbar   Rect  // horizontal position strip (bottom edge)
	visRow int   // how many data rows fit
	hover  cell2 // cell under the mouse, row -1 when none
	hoverH int   // header column under the mouse, -1 when none
	hoverB int   // column whose right border is under the mouse, -1 when none

	// A border drag in progress: the display column being resized and its
	// left edge at the press. The edge is fixed for the whole drag — only
	// the column's own width changes, and leftCol does not move — so the
	// new width is simply pointer x minus that edge.
	//
	// Transposed, resizeCol is instead the dragged record's place among
	// the records drawn (0 = the first one in view) and resizeX the first
	// drawn record's left edge; resizeNames marks a drag of the names
	// column's border. See resizeTo.
	resizeCol, resizeX int
	resizeNames        bool

	// Transposed (t): the grid drawn on its side. See transpose.go for the
	// layout and for why only the picture turns.
	flip bool
	// valW is each result column's widest value, values only (no header),
	// capped at maxColWidth: what a record column auto-sizes to, since
	// transposed the header is a row number and the name is in the gutter.
	valW []int
	// recW and namesW are hand-set widths while transposed (a drag, the
	// < > keys, a fit), content cells; 0 = auto. Every record shares recW.
	recW, namesW int
	// hoverNB: the names column's border is under the mouse (transposed).
	hoverNB bool
}

// cell2 is a grid position: display row and column index.
type cell2 struct{ row, col int }

// maxColWidth caps a column's width so one long TEXT value cannot push every
// other column off screen; the full value is a double-click away, and a
// double-click on the header border (Fit) widens the column past the cap.
const maxColWidth = 40

// minColWidth is the narrowest a column can be dragged: enough for two
// characters and the truncation ellipsis, so a column never vanishes by
// resizing — hiding is the way to make one go away, and it says so.
const minColWidth = 3

// maxUserWidth bounds a width set by hand. It is far past maxColWidth on
// purpose — widening a column to read a long value in place is the point of
// dragging — but finite, so a runaway drag cannot build absurd layouts.
const maxUserWidth = 400

// widthSample bounds how many rows are measured to size a text column.
// Sizing by the first few hundred is indistinguishable in practice and keeps
// a huge result from costing a full scan on arrival. Numeric columns are the
// exception — they grow down the result, and are measured from every row
// (workspace.WidestNumeric).
const widthSample = 500

func newGrid() *grid {
	return &grid{sortCol: -1, hover: cell2{-1, -1}, hoverH: -1, hoverB: -1}
}

// SetResult installs a new result and resets the view onto it.
//
// Hidden columns and hand-set widths are KEPT when the new result has
// exactly the same columns (names and order) as the one it replaces. The
// common loop is edit-the-WHERE-and-re-run, and losing the layout on every
// run would make hiding and resizing not worth doing. Any other result —
// a different query, a table preview — starts fresh.
//
// The sort is not kept: an edited statement is a new question, and its
// rows start in the order it returned them. A rerun of the same statement
// is the exception — SetRerun.
func (g *grid) SetResult(r *model.Result, displayCap int) {
	g.setResult(r, displayCap, false)
}

// SetRerun is SetResult for a rerun of the result on screen (the r key:
// workspace.RerunResultTab), which keeps the sort as well when the columns
// are the same. A refresh asks the same question again, so a pinned
// result you had sorted comes back sorted rather than needing its header
// clicked again. The filter is kept with it, for the same reason. Different
// columns (the table was altered) start fresh, as any other result does: the
// sort column may no longer mean the same.
func (g *grid) SetRerun(r *model.Result, displayCap int) {
	g.setResult(r, displayCap, true)
}

// setResult is SetResult and SetRerun: rerun keeps the sort and the filter
// along with the layout, under the same same-columns test.
func (g *grid) setResult(r *model.Result, displayCap int, rerun bool) {
	keep := r != nil && g.res != nil && slices.Equal(g.res.Columns, r.Columns) &&
		len(g.hidden) == len(r.Columns) && len(g.userW) == len(r.Columns)
	g.res = r
	// a sort still out is for the rows that are going: its answer must not
	// land on these
	g.sortGen++
	g.arranged++
	g.sorting, g.filtering, g.sortCmd = false, false, nil
	if !keep || !rerun {
		g.sortCol, g.sortDesc = -1, false
		g.filter, g.fline = workspace.Filter{}, nil
	}
	g.applied = g.filter // the cursor starts at the top: no row to follow (land)
	g.cur, g.anc, g.sel = cell2{}, cell2{}, false
	g.top, g.leftCol = 0, 0
	if r == nil {
		g.all, g.order, g.widths, g.numeric, g.cols, g.hidden, g.userW, g.valW = nil, nil, nil, nil, nil, nil, nil, nil
		return
	}
	g.displayCap = displayCap
	g.all = make([]int, len(r.Rows))
	for i := range g.all {
		g.all[i] = i
	}
	g.order, g.shown = g.all, g.drawn(len(g.all))
	g.numeric = export.NumericColumns(r)
	g.widths = make([]int, len(r.Columns))
	g.valW = make([]int, len(r.Columns))
	for c := range r.Columns {
		// measured only as far as the cap: an auto width is never wider
		g.widths[c] = min(g.contentWidth(c, maxColWidth), maxColWidth)
		g.valW[c] = min(g.valuesWidth(c, maxColWidth), maxColWidth)
	}
	// The orientation (flip) is NOT reset: as in dbc web it belongs to the
	// pane, not to one result, so a re-run — or a different query — comes
	// back on its side. The transposed widths go with the rest of the
	// layout: kept for the same columns, fresh for any other result.
	if !keep {
		g.hidden = make([]bool, len(r.Columns))
		g.userW = make([]int, len(r.Columns))
		g.recW, g.namesW = 0, 0
	}
	// cols still maps the OLD result; cleared, rebuildCols has no stale
	// result column to carry the (reset) cursor onto
	g.cols = g.cols[:0]
	g.rebuildCols()
	// a kept sort orders the NEW rows, and a kept filter is of them: order
	// above is result order, every row
	if g.sortCol >= 0 || g.filter.On() {
		g.arrange(g.sortCol >= 0)
	}
}

// drawn is how many of n rows the display cap lets on screen.
func (g *grid) drawn(n int) int {
	if g.displayCap > 0 {
		return min(n, g.displayCap)
	}
	return n
}

// contentWidth measures result column c: its header (headWidth) and its
// values (valuesWidth), text values no further than limit.
// Auto-sizing caps it at maxColWidth; a double-click on the border (fit)
// asks for maxUserWidth, the widest a column can be.
func (g *grid) contentWidth(c, limit int) int {
	return max(g.headWidth(c), g.valuesWidth(c, limit))
}

// valuesWidth measures result column c's values alone — the first
// widthSample of them, or every value of a numeric column — at least
// minColWidth. A text value is measured no further than limit cells
// (cellTextWidth): every caller clamps the width to a cap, maxColWidth or
// maxUserWidth, and passes that cap, so reading further would be for
// nothing — on arrival, 500 values of 100 KB each were read whole (N-277).
// A numeric column's widest value is exact, whatever the limit. Split from
// contentWidth because a transposed record column holds values only: its
// header is a row number.
func (g *grid) valuesWidth(c, limit int) int {
	w := minColWidth
	if c < len(g.numeric) && g.numeric[c] {
		// numbers are ASCII, never multi-line: a byte length over every row
		// is exact and cheap, where the sampled loop below would miss a
		// wider value past row widthSample
		return max(w, workspace.WidestNumeric(g.res, c))
	}
	for i := 0; i < min(len(g.res.Rows), widthSample); i++ {
		if c < len(g.res.Rows[i]) {
			w = max(w, cellTextWidth(g.res.Rows[i][c], limit))
		}
	}
	return w
}

// colWidth is result column rc's content width as drawn: the hand-set
// width when there is one, else the auto size.
func (g *grid) colWidth(rc int) int {
	if rc < len(g.userW) && g.userW[rc] > 0 {
		return g.userW[rc]
	}
	return g.widths[rc]
}

// flatten puts a value on one line for a cell: a newline would otherwise be
// drawn as the control-character dot and hide that the value continues.
func flatten(s string) string {
	if !strings.ContainsAny(s, "\n\r\t") {
		return s
	}
	return flattener.Replace(s)
}

// flattener is flatten's replacer, built once: a Replacer is safe for
// concurrent use, and building one per call was an allocation per cell.
var flattener = strings.NewReplacer("\r\n", "↵", "\n", "↵", "\r", "↵", "\t", " ")

// A grid cell reads only the HEAD of its value (N-277). Every visible cell
// is flattened, measured and truncated on every frame — a scroll step or a
// mouse move over the grid is a frame — so a cost that followed the value's
// length made a column of 100 KB JSON documents sluggish to hover, and
// sizing its column on arrival read 500 of them whole. A cell is at most
// maxUserWidth cells wide, so the head that can show in w cells is all
// that is ever looked at:
//
//	value   {"id": 1, "tags": ["a", "b"], "body": "… 100 KB …"}
//	head    {"id": 1, "tags": ["a", "b"], "bo        cellBytes(w) bytes
//	cell    {"id": 1, "tags": ["a",…                  w cells, "…" = more
//
// Inspect, copy and export still take the value whole (grid.value).

// cellBytes is how much of a value is read to draw it in w cells: 16 bytes
// a cell. Real text runs well under that — ASCII is 1 byte a cell, CJK 3
// bytes in 2 cells, an emoji 4 in 2, a flag 8 in 2, a three-person ZWJ
// family 18 in 2, a CRLF 2 bytes flattened to one "↵" — so the head fills
// the cell, and it draws exactly as the whole value would. Only longer ZWJ
// sequences or letters stacked with combining marks can run out first;
// such a cell shows a shorter head, still ending in "…". The head only
// bounds the walk (cutAt stops at the cell's edge); even at maxUserWidth
// it is about 6 KB.
func cellBytes(w int) int { return 16 * (w + 1) }

// valueHead is the head of s: at most n bytes, cut back to the start of a rune
// so a multi-byte character is never split. more reports that s goes on.
func valueHead(s string, n int) (head string, more bool) {
	if len(s) <= n {
		return s, false
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n], true
}

// flatWidth is the width grapheme g (uniseg's width gw) draws at once
// flattened: a line break — LF, CR or CRLF, each one grapheme — becomes
// "↵" and a tab a space, one cell each, where uniseg counts these controls
// as none. Counting this way finds where a value is cut, or how wide it
// is, without building the flattened copy first. Every other grapheme
// keeps its width, since controls always stand alone as graphemes and
// flatten's replacements are plain one-cell characters.
func flatWidth(g string, gw int) int {
	switch g {
	case "\n", "\r", "\r\n", "\t":
		return 1
	}
	return gw
}

// cellText is value s as a w-cell grid cell draws it: on one line
// (flatten), cut to w cells with "…" — truncate(flatten(s), w), but reading
// only cellBytes(w) of s, and flattening only the part drawn.
func cellText(s string, w int) string {
	head, more := valueHead(s, cellBytes(w))
	n, dots := cutAt(head, w, more, true)
	if dots {
		return flatten(head[:n]) + "…"
	}
	return flatten(head[:n])
}

// cellTextWidth is the width value s draws at in a cell — width(flatten(s)) —
// counted no further than limit: a wider value reads as limit. Sizing a
// column needs no more, since every width is clamped (maxColWidth for
// auto, maxUserWidth for a fit). The walk stops at limit cells, and the
// head bounds it for a value of zero-width graphemes.
func cellTextWidth(s string, limit int) int {
	head, _ := valueHead(s, cellBytes(limit))
	w, state := 0, -1
	for rest := head; rest != "" && w < limit; {
		var g string
		var gw int
		g, rest, gw, state = uniseg.FirstGraphemeClusterInString(rest, state)
		w += flatWidth(g, gw)
	}
	return min(w, limit)
}

// Rows is how many display rows exist (the display cap applied).
func (g *grid) Rows() int {
	if g.res == nil {
		return 0
	}
	return g.shown
}

// Cols is how many columns are shown — the result's, less the hidden ones.
func (g *grid) Cols() int {
	if g.res == nil {
		return 0
	}
	return len(g.cols)
}

// resultCol maps a display column to its result column, or -1.
func (g *grid) resultCol(col int) int {
	if col < 0 || col >= len(g.cols) {
		return -1
	}
	return g.cols[col]
}

// colName is the header of a display column.
func (g *grid) colName(col int) string {
	if rc := g.resultCol(col); rc >= 0 {
		return g.res.Columns[rc]
	}
	return ""
}

// value returns the display string and raw value at a display position.
func (g *grid) value(row, col int) (string, any, bool) {
	rc := g.resultCol(col)
	if g.res == nil || row < 0 || row >= len(g.order) || rc < 0 {
		return "", nil, false
	}
	ri := g.order[row]
	var raw any
	if ri < len(g.res.Raw) && rc < len(g.res.Raw[ri]) {
		raw = g.res.Raw[ri][rc]
	}
	// a row shorter than the columns is missing that cell; sdb.Show evens
	// a script's rows out (N-258), and this keeps any other short row a
	// blank cell rather than a panic on the event loop
	if rc >= len(g.res.Rows[ri]) {
		return "", raw, true
	}
	return g.res.Rows[ri][rc], raw, true
}

// isNull reports whether the value at a display position is a real SQL NULL.
func (g *grid) isNull(row, col int) bool {
	rc := g.resultCol(col)
	if g.res == nil || row >= len(g.order) || rc < 0 {
		return false
	}
	ri := g.order[row]
	return ri < len(g.res.Raw) && rc < len(g.res.Raw[ri]) && g.res.Raw[ri][rc] == nil
}

// ---------------------------------------------------------------------------
// Sorting
// ---------------------------------------------------------------------------

// Sort cycles a (display) column through ascending → descending → result
// order, the three states a header click steps through. The sort is kept by
// result column, so hiding the sorted column leaves the rows as they are.
func (g *grid) Sort(col int) {
	if g.res == nil || g.resultCol(col) < 0 {
		return
	}
	col = g.resultCol(col)
	switch {
	case g.sortCol != col:
		g.sortCol, g.sortDesc = col, false
	case !g.sortDesc:
		g.sortDesc = true
	default:
		g.sortCol = -1
	}
	g.applySort()
}

// applySort rebuilds order from the sort state. The comparison — NULLs
// last in both directions, numbers as numbers, text case-insensitively — is
// workspace.SortRows, shared with dbc web so a sorted copy puts the same
// rows in the same order from either UI.
func (g *grid) applySort() { g.arrange(true) }

// arrange makes order: every row sorted, when resort says that is to be done
// again, and then the ones the filter keeps (workspace.FilterRows).
//
//	result rows ─ SortRows ─► all ─ FilterRows ─► order ─ displayCap ─► shown
//
// A result of more than asyncSortRows rows is done off the event loop
// (N-282): SortRows over 1,000,000 rows of text is most of a second even
// with its keys made once, and a filter reads every cell, so neither a header
// click nor a letter typed may wait for them. The rows stay as they were, the
// strip says "sorting by …" or "filtering…", and the new order lands as a
// sortDoneMsg:
//
//	click ─► sortGen++ ─► sortCmd ─► (Update's tail starts it) ─► the two steps
//	                                                                   │
//	        sorted: gen still sortGen? ─ yes ─► land ◄──────────── sortDoneMsg
//	                                  └─ no ──► dropped (asked again, or a new result)
//
// The goroutine reads the result, numeric and all, which nothing changes once
// set (a new result, or a sort, replaces them), and writes only its own
// slices. Back to the result's order (sortCol -1) with no filter is a fill,
// and is done here.
func (g *grid) arrange(resort bool) {
	g.sortGen++
	g.sortCmd = nil
	// a sort still out has not landed and now will not: it goes with this one
	resort = resort || g.sorting
	f := g.filter
	if f.Hidden = nil; f.Text != "" {
		f.Hidden = g.HiddenCols()
	}
	all, res, col, desc, numeric := g.all, g.res, g.sortCol, g.sortDesc, g.numeric
	do := func() ([]int, []int) {
		if resort {
			all = make([]int, len(res.Rows))
			workspace.SortRows(all, res, col, desc, numeric)
		}
		return all, workspace.FilterRows(all, res, f)
	}
	sorts := resort && col >= 0 && len(all) > asyncSortRows
	// the filter's cost is in the cells it reads: a wide result is a big one
	filters := f.On() && max(len(all), len(all)*len(res.Columns)/8) > asyncSortRows
	if !sorts && !filters {
		all, order := do()
		g.land(all, order, f)
		return
	}
	g.sorting, g.filtering = resort, f.On()
	gen := g.sortGen
	g.sortCmd = func() tea.Msg {
		all, order := do()
		return sortDoneMsg{g: g, gen: gen, all: all, order: order, filter: f}
	}
}

// asyncSortRows is the most rows a sort or a filter runs on the event loop:
// about 15 ms for a sort of a text column on an M-series laptop, a frame or
// so.
const asyncSortRows = 50_000

// sortDoneMsg is an off-loop sort's or filter's answer, for grid g.
type sortDoneMsg struct {
	g          *grid
	gen        int
	all, order []int
	filter     workspace.Filter // that order was made with
}

// sorted applies an off-loop answer if it is still the one wanted.
func (g *grid) sorted(msg sortDoneMsg) {
	if msg.gen == g.sortGen && len(msg.all) == len(g.all) {
		g.land(msg.all, msg.order, msg.filter)
	}
}

// land puts a new order on screen. A sort leaves the cursor on its display
// row. A filter takes it along with the row it is on, so that filtering to
// find a row and clearing the filter shows it among the others; a row left
// out gives it to the first one kept. The range goes, as the rows between its
// corners are others now.
func (g *grid) land(all, order []int, f workspace.Filter) {
	at := -1
	if !f.Same(g.applied) {
		if at = 0; g.cur.row < len(g.order) {
			at = max(slices.Index(order, g.order[g.cur.row]), 0)
		}
	}
	g.all, g.order, g.applied = all, order, f
	g.shown = g.drawn(len(order))
	g.sorting, g.filtering = false, false
	g.arranged++
	if at < 0 {
		return
	}
	if at >= g.shown { // kept, and past what is drawn
		at = 0
	}
	g.cur.row, g.sel = at, false
	if g.anc = g.cur; g.flip {
		g.leftCol, g.reveal = min(g.leftCol, at), true // records run across
	}
	g.ensureVisible()
}

// takeSort hands over a sort waiting to be started, if any.
func (g *grid) takeSort() tea.Cmd {
	c := g.sortCmd
	g.sortCmd = nil
	return c
}

// ---------------------------------------------------------------------------
// Selection and copying
// ---------------------------------------------------------------------------

// bounds returns the selection rectangle (inclusive), or the cursor cell.
func (g *grid) bounds() (r0, c0, r1, c1 int) {
	if !g.sel {
		return g.cur.row, g.cur.col, g.cur.row, g.cur.col
	}
	return min(g.cur.row, g.anc.row), min(g.cur.col, g.anc.col),
		max(g.cur.row, g.anc.row), max(g.cur.col, g.anc.col)
}

// inSel reports whether a display cell is inside the range selection.
func (g *grid) inSel(row, col int) bool {
	if !g.sel {
		return false
	}
	r0, c0, r1, c1 := g.bounds()
	return row >= r0 && row <= r1 && col >= c0 && col <= c1
}

// piece is a rectangle of the grid taken for a copy or an export, to be
// built into a Result later, off the event loop (N-282). Projecting a
// million rows is a pair of slices a row, and rendering them more; both
// used to run in Update, between a key and the next frame.
//
// What it reads later is fixed now: the rows and columns are copies (a hide
// rebuilds cols in place), and the result itself is never changed once set,
// only replaced. Copying the order of a million rows is one 8 MB memmove.
type piece struct {
	res        *model.Result
	rows, cols []int
	what       string // names it for the log ("the result (8 rows)")
	flip       bool   // the grid is transposed: the copy goes on its side
	// first is the 1-based display row of rows[0]: what a transposed copy
	// heads its first record with, so "row 17" in the copy is row 17 in
	// the grid (selFirst's job, before the piece carried it)
	first int
}

// piece takes the rectangle r0..r1 × c0..c1 (display rows and columns).
func (g *grid) piece(r0, c0, r1, c1 int, what string) *piece {
	r1 = min(r1, len(g.order)-1)
	var rows []int
	if r0 <= r1 {
		rows = slices.Clone(g.order[r0 : r1+1])
	}
	return &piece{res: g.res, rows: rows, cols: slices.Clone(g.cols[c0 : c1+1]),
		what: what, flip: g.flip, first: r0 + 1}
}

// build is the piece as a Result, in display order with Raw carried along
// (workspace.Project).
func (p *piece) build() *model.Result { return workspace.Project(p.res, p.rows, p.cols) }

// Selected returns what a copy should take: the range selection, or with
// whole set the entire result in display order. what names it for the log.
func (g *grid) Selected(whole bool) (r *model.Result, what string) {
	p := g.selectedPiece(whole)
	if p == nil {
		return nil, ""
	}
	return p.build(), p.what
}

// selectedPiece is Selected, taken but not yet built: what a copy or an
// export carries off the event loop (piece).
//
// Of a result cut at max_rows, a piece with every row says it is not all
// of them: "the result (incomplete: the first 1,000 rows)", and the same
// after the size of a range over every row the grid shows, which is the
// whole result picked by hand. A smaller range is just what was picked. The
// same goes for a filter: "the result (12 of 1000 rows, filtered)".
func (g *grid) selectedPiece(whole bool) *piece {
	if g.res == nil || g.Cols() == 0 {
		return nil
	}
	if whole || g.Rows() == 0 {
		size := workspace.ViewSize(g.res, len(g.order), g.applied.On())
		if n := g.HiddenCount(); n > 0 {
			// said out loud, so a shared table missing a column is never a
			// surprise to the person who hid it last week
			size += ", " + plural(n, "column") + " hidden"
		}
		return g.piece(0, 0, max(len(g.order)-1, 0), g.Cols()-1, "the result ("+size+")")
	}
	r0, c0, r1, c1 := g.bounds()
	rows, cols := r1-r0+1, c1-c0+1
	switch {
	case rows == 1 && cols == 1:
		return g.piece(r0, c0, r1, c1, fmt.Sprintf("%s of row %d", g.colName(c0), r0+1))
	default:
		what := fmt.Sprintf("%d×%d cells", rows, cols)
		if (g.res.Truncated || g.applied.On()) && rows == g.Rows() {
			what += " (" + workspace.ViewSize(g.res, rows, g.applied.On()) + ")"
		}
		return g.piece(r0, c0, r1, c1, what)
	}
}

// RowResult returns the cursor's whole row.
func (g *grid) RowResult() (*model.Result, string) {
	p := g.rowPiece()
	if p == nil {
		return nil, ""
	}
	return p.build(), p.what
}

// rowPiece is RowResult, taken but not yet built.
func (g *grid) rowPiece() *piece {
	if g.res == nil || g.Rows() == 0 {
		return nil
	}
	return g.piece(g.cur.row, 0, g.cur.row, g.Cols()-1, fmt.Sprintf("row %d", g.cur.row+1))
}

// ---------------------------------------------------------------------------
// Hiding and resizing columns
// ---------------------------------------------------------------------------

// rebuildCols recomputes cols from hidden, keeping the cursor, the range's
// anchor and the view's left edge on the same RESULT columns they were on —
// display indices shift when a column before them comes or goes. One that
// was itself hidden moves to the next visible column to its right (or the
// last one), the way deleting a spreadsheet column moves the cursor.
//
// Transposed, display columns are LINES, so it is the view's top line that
// stays on its result column, and leftCol — a record there — is left alone.
func (g *grid) rebuildCols() {
	curRC, ancRC := g.resultCol(g.cur.col), g.resultCol(g.anc.col)
	edge := &g.leftCol // the view's edge counted in display columns
	if g.flip {
		edge = &g.top
	}
	edgeRC := g.resultCol(*edge)
	g.cols = g.cols[:0]
	for c, h := range g.hidden {
		if !h {
			g.cols = append(g.cols, c)
		}
	}
	g.arranged++
	g.cur.col, g.anc.col = g.displayOf(curRC), g.displayOf(ancRC)
	// the cursor must not end up before the view; its far side is put
	// right by the next ensureVisible, which needs a fresh draw's geometry
	*edge = min(g.displayOf(edgeRC), g.cur.col)
	g.hover, g.hoverH, g.hoverB, g.hoverNB = cell2{-1, -1}, -1, -1, false
}

// displayOf is the display column showing result column rc, or the first
// visible one after it, or the last visible one.
func (g *grid) displayOf(rc int) int {
	if rc < 0 {
		return 0
	}
	for i, c := range g.cols {
		if c >= rc {
			return i
		}
	}
	return max(len(g.cols)-1, 0)
}

// HiddenCount is how many of the result's columns are hidden.
func (g *grid) HiddenCount() int {
	n := 0
	for _, h := range g.hidden {
		if h {
			n++
		}
	}
	return n
}

// HiddenCols lists the hidden result columns, in result order.
func (g *grid) HiddenCols() []int {
	var out []int
	for c, h := range g.hidden {
		if h {
			out = append(out, c)
		}
	}
	return out
}

// Hide hides display columns c0…c1 (inclusive) and returns how many it hid.
// It refuses — returning 0 — to hide every visible column: an empty grid
// with a result behind it reads as a failed query, and there would be no
// header left to right-click to get them back.
func (g *grid) Hide(c0, c1 int) int {
	c0, c1 = max(c0, 0), min(c1, g.Cols()-1)
	if g.res == nil || c0 > c1 || c1-c0+1 >= g.Cols() {
		return 0
	}
	for c := c0; c <= c1; c++ {
		g.hidden[g.cols[c]] = true
	}
	g.sel = false // the range spanned what just vanished; a shrunken one would mislead
	g.rebuildCols()
	g.refilter()
	return c1 - c0 + 1
}

// Show makes result column rc visible again and puts the cursor on it, so
// the user sees where it came back.
func (g *grid) Show(rc int) {
	if rc < 0 || rc >= len(g.hidden) || !g.hidden[rc] {
		return
	}
	g.hidden[rc] = false
	g.rebuildCols()
	g.refilter()
	g.cur.col, g.sel = g.displayOf(rc), false
	g.ensureVisible()
}

// ShowAll makes every column visible and returns how many were hidden.
func (g *grid) ShowAll() int {
	n := g.HiddenCount()
	if n == 0 {
		return 0
	}
	clear(g.hidden)
	g.rebuildCols()
	g.refilter()
	return n
}

// Resize adds delta cells to display column col's width — transposed, to
// every record's (they share one width).
func (g *grid) Resize(col, delta int) {
	if g.flip {
		g.recW = clampUserW(g.recWidth() + delta)
		return
	}
	if rc := g.resultCol(col); rc >= 0 {
		g.setWidth(rc, g.colWidth(rc)+delta)
	}
}

// Fit sizes display column col to its content — the double-click on a
// header border. Unlike auto-sizing it is not capped at maxColWidth: asking
// to see a column whole is exactly when the cap is in the way.
func (g *grid) Fit(col int) {
	if g.flip {
		g.fitRecords()
		return
	}
	if rc := g.resultCol(col); rc >= 0 {
		g.setWidth(rc, g.contentWidth(rc, maxUserWidth))
	}
}

func (g *grid) setWidth(rc, w int) {
	g.userW[rc] = clampUserW(w)
}

// clampUserW bounds a width set by hand (see minColWidth, maxUserWidth).
func clampUserW(w int) int { return max(minColWidth, min(w, maxUserWidth)) }

// startResize begins a border drag on display column col.
func (g *grid) startResize(col int) {
	g.resizeNames = false
	if g.flip {
		g.startFlipResize(col)
		return
	}
	g.resizeCol, g.resizeX = col, -1
	if i := col - g.leftCol; i >= 0 && i < len(g.colX) {
		g.resizeX = g.colX[i]
	}
}

// resizeTo continues a border drag: the border follows the pointer. A
// column is drawn as its content width plus a cell of padding on each side,
// with its border in the cell after that, so a border at x means a content
// width of x − left edge − 2.
//
//	resizeX                 x
//	│ pad │ content … │ pad │ border
func (g *grid) resizeTo(x int) {
	if g.flip {
		g.flipResizeTo(x)
		return
	}
	rc := g.resultCol(g.resizeCol)
	if rc < 0 || g.resizeX < 0 {
		return
	}
	g.setWidth(rc, x-g.resizeX-2)
}

// ---------------------------------------------------------------------------
// Movement
// ---------------------------------------------------------------------------

// moveTo puts the cursor at (row, col), extending the selection with extend.
func (g *grid) moveTo(row, col int, extend bool) {
	if g.Rows() == 0 {
		return
	}
	row = max(0, min(row, g.Rows()-1))
	col = max(0, min(col, g.Cols()-1))
	if extend {
		if !g.sel {
			g.anc, g.sel = g.cur, true
		}
	} else {
		g.sel = false
	}
	g.cur = cell2{row, col}
	g.ensureVisible()
}

// ensureVisible scrolls so the cursor cell is on screen.
//
// It works in SCREEN terms — the cursor's line against top, its screen
// column against leftCol — which upright are its row and column and,
// transposed, its column and record (see transpose.go).
func (g *grid) ensureVisible() {
	line, scol := g.cur.row, g.cur.col
	if g.flip {
		line, scol = g.cur.col, g.cur.row
	}
	if g.visRow > 0 {
		if line < g.top {
			g.top = line
		} else if line >= g.top+g.visRow {
			g.top = line - g.visRow + 1
		}
	}
	if scol < g.leftCol {
		g.leftCol = scol
	} else if n := len(g.colX); n > 0 && scol >= g.leftCol+n {
		// the column is past the last one drawn; step until it fits — a
		// few steps at most, since columns are capped in width
		g.leftCol = scol - max(n-1, 0)
	} else if n > 0 && scol == g.leftCol+n-1 && g.colPartial() {
		g.leftCol++
	}
}

// colPartial reports whether the last drawn column was clipped by the edge.
func (g *grid) colPartial() bool {
	n := len(g.colX)
	if n == 0 {
		return false
	}
	return g.colX[n-1]+g.colW[n-1] > g.view.X+g.view.W
}

// HandleKey moves the cursor and selection. It reports whether it used the key.
func (g *grid) HandleKey(k tea.KeyPressMsg) bool {
	if g.Rows() == 0 {
		return false
	}
	s := k.String()
	ext := strings.Contains(s, "shift")
	page := max(g.visRow-1, 1)
	// The arrows follow the SCREEN, as in dbc web: down is the next line,
	// whatever a line is. Upright a line is a row; transposed it is a
	// column, and the rows run across. vert and horiz move n that way
	// (moveTo clamps, so a huge n is "to the far end").
	vert := func(n int) { g.moveTo(g.cur.row+n, g.cur.col, ext) }
	horiz := func(n int) { g.moveTo(g.cur.row, g.cur.col+n, ext) }
	if g.flip {
		vert, horiz = func(n int) { g.moveTo(g.cur.row, g.cur.col+n, ext) },
			func(n int) { g.moveTo(g.cur.row+n, g.cur.col, ext) }
	}
	const far = 1 << 30
	switch strings.TrimPrefix(s, "shift+") {
	case "up", "k":
		vert(-1)
	case "down", "j":
		vert(1)
	case "left", "h":
		horiz(-1)
	case "right", "l":
		horiz(1)
	case "pgup":
		vert(-page)
	case "pgdown":
		vert(page)
	case "home":
		horiz(-far)
	case "end":
		horiz(far)
	case "ctrl+home", "g":
		g.moveTo(0, g.cur.col, ext)
	case "ctrl+end", "G":
		g.moveTo(g.Rows()-1, g.cur.col, ext)
	case "esc":
		if !g.sel {
			return false
		}
		g.sel = false
	default:
		return false
	}
	return true
}

// Scroll moves the view without moving the cursor — the wheel.
//
// rows and cols are screen directions: lines down, columns across — which,
// transposed, are the result's columns and its records.
func (g *grid) Scroll(rows, cols int) {
	lines, across := g.Rows(), g.Cols()
	if g.flip {
		lines, across = g.Cols(), g.Rows()
	}
	maxTop := max(lines-g.visRow, 0)
	g.top = max(0, min(g.top+rows, maxTop))
	g.leftCol = max(0, min(g.leftCol+cols, max(across-1, 0)))
}

// ---------------------------------------------------------------------------
// Hit-testing
// ---------------------------------------------------------------------------

// gridHit is what a screen cell is, in grid terms.
type gridHit struct {
	kind hitKind
	row  int // display row, for hitCell/hitRowNum
	col  int // column, for hitCell/hitHeader
}

type hitKind int

const (
	hitNone hitKind = iota
	hitCell
	hitHeader
	hitRowNum
	hitVBar
	hitBorder // a header's right border: drag to resize, double-click to fit
	// hitNameBorder is the names column's right border, transposed: drag
	// to resize the names, double-click to fit them.
	hitNameBorder
)

// hitAt resolves a canvas cell against the geometry of the last draw.
func (g *grid) hitAt(x, y int) gridHit {
	if g.res == nil {
		return gridHit{}
	}
	if g.flip {
		return g.flipHitAt(x, y)
	}
	if g.vbar.Contains(x, y) {
		return gridHit{kind: hitVBar}
	}
	// A border is the separator cell just right of a column, which belongs
	// to no column's span — so it is tested first, and a header click a
	// cell to its left still sorts.
	if g.head.Contains(x, y) {
		for i, cx := range g.colX {
			if x == cx+g.colW[i] {
				return gridHit{kind: hitBorder, col: g.leftCol + i}
			}
		}
	}
	col := -1
	for i, cx := range g.colX {
		if x >= cx && x < cx+g.colW[i] {
			col = g.leftCol + i
			break
		}
	}
	switch {
	case g.head.Contains(x, y) && col >= 0:
		return gridHit{kind: hitHeader, col: col}
	case g.gutter.Contains(x, y):
		row := g.top + (y - g.gutter.Y)
		if row < g.Rows() {
			return gridHit{kind: hitRowNum, row: row}
		}
	case g.view.Contains(x, y) && col >= 0:
		row := g.top + (y - g.view.Y)
		if row < g.Rows() {
			return gridHit{kind: hitCell, row: row, col: col}
		}
	}
	return gridHit{}
}

// dragTo extends the selection to the cell nearest (x, y), scrolling when the
// pointer leaves the data area — a drag past the bottom edge keeps selecting
// downward, as in a spreadsheet.
func (g *grid) dragTo(x, y int) {
	if g.Rows() == 0 {
		return
	}
	if g.flip {
		g.flipDragTo(x, y)
		return
	}
	// row is set by every case below; col keeps the cursor's when the
	// pointer is over no column (a gap)
	var row int
	col := g.cur.col
	switch {
	case y < g.view.Y:
		row = g.top - 1
	case y >= g.view.Y+g.view.H:
		row = g.top + g.visRow
	default:
		row = g.top + (y - g.view.Y)
	}
	switch {
	case x < g.view.X:
		col = g.leftCol - 1
	case len(g.colX) > 0 && x >= g.colX[len(g.colX)-1]+g.colW[len(g.colX)-1]:
		col = g.leftCol + len(g.colX)
	default:
		for i, cx := range g.colX {
			if x >= cx && x < cx+g.colW[i] {
				col = g.leftCol + i
			}
		}
	}
	g.moveTo(row, col, true)
}

// vbarJump scrolls so the thumb centers on y — a click or drag on the
// scrollbar track.
func (g *grid) vbarJump(y int) {
	lines := g.Rows()
	if g.flip {
		lines = g.Cols() // transposed, the lines are the result's columns
	}
	if g.vbar.H <= 0 || lines <= g.visRow {
		return
	}
	frac := float64(y-g.vbar.Y) / float64(max(g.vbar.H-1, 1))
	frac = max(0, min(frac, 1))
	g.top = int(frac * float64(lines-g.visRow))
}

// ---------------------------------------------------------------------------
// Drawing
// ---------------------------------------------------------------------------

// Draw paints the grid into s (the inside of the Results pane).
func (g *grid) Draw(s Surface, st styles, focused bool, empty string) {
	if g.reveal {
		// after a turn (Transpose): lay out once from the left edge, then
		// scroll to the cursor only if that layout left it off screen
		g.reveal = false
		g.Draw(s, st, focused, empty)
		before := g.leftCol
		g.ensureVisible()
		if g.leftCol == before {
			return
		}
	}
	s.Fill(st.base)
	g.colX, g.colW = g.colX[:0], g.colW[:0]
	g.view, g.head, g.gutter, g.vbar, g.hbar = Rect{}, Rect{}, Rect{}, Rect{}, Rect{}
	if g.res == nil || len(g.res.Columns) == 0 {
		msg := empty
		s.Put(max((s.W()-width(msg))/2, 1), s.H()/2, msg, st.muted)
		return
	}
	if g.flip {
		g.drawFlip(s, st, focused)
		return
	}
	rows := g.Rows()
	gw := len(itoa(max(rows, 1))) + 2 // row numbers, a space, and a rule
	bottom := 1                       // the column-position strip
	barW := 0
	if rows > s.H()-1-bottom {
		barW = 1
	}
	area := s.Rect()
	g.visRow = max(s.H()-1-bottom, 0)
	g.top = max(0, min(g.top, max(rows-g.visRow, 0)))
	g.head = Rect{area.X + gw, area.Y, area.W - gw - barW, 1}
	g.gutter = Rect{area.X, area.Y + 1, gw, g.visRow}
	g.view = Rect{area.X + gw, area.Y + 1, area.W - gw - barW, g.visRow}

	// columns: walk from leftCol until the view is full
	x := g.view.X
	for c := g.leftCol; c < len(g.cols) && x < g.view.X+g.view.W; c++ {
		w := g.colWidth(g.cols[c]) + 2
		g.colX = append(g.colX, x)
		g.colW = append(g.colW, w)
		x += w + 1 // + separator
	}

	// header band
	//
	// A border takes the accent while it is hovered (or dragged: motion
	// during a drag does not update hover, so the highlight stays on the
	// border being moved). Where hidden columns sit, the border is drawn
	// doubled — ║ — so a gap in the columns is visible where it is, not
	// only as a count in the strip.
	hs := s.Sub(Rect{0, 0, s.W() - barW, 1})
	hs.Fill(st.header)
	rule := st.header.WithFg(st.border.Fg)
	for i, cx := range g.colX {
		c := g.leftCol + i
		rc := g.cols[c]
		name := g.res.Columns[rc]
		arrow := ""
		if rc == g.sortCol {
			arrow = " ▲"
			if g.sortDesc {
				arrow = " ▼"
			}
		}
		hst := st.header
		if c == g.hoverH {
			hst = hst.Underline()
		}
		cs := s.Sub(Rect{cx - area.X, 0, g.colW[i], 1})
		label := truncate(name, g.colWidth(rc)-width(arrow)) + arrow
		// beside the name, away from the edge that the values line up on
		what, wst := g.beside(rc, g.colWidth(rc)-width(label)), st.header.WithFg(st.muted.Fg)
		if g.numeric[rc] {
			cs.PutRight(cs.W()-1, 0, label, hst)
			cs.PutRight(cs.W()-2-width(label), 0, what, wst)
		} else {
			cs.Put(2+width(label), 0, what, wst)
			cs.Put(1, 0, label, hst)
		}
		sep, sst := "│", rule
		if g.hiddenAfter(c) {
			sep, sst = "║", st.header.WithFg(st.accent.Fg)
		}
		if c == g.hoverB {
			sep, sst = "┃", st.header.WithFg(st.accent.Fg).Bold()
		}
		s.Put(cx-area.X+g.colW[i], 0, sep, sst)
	}
	s.Put(0, 0, strings.Repeat(" ", gw-1), st.header)
	if len(g.cols) > 0 && g.cols[0] > 0 {
		s.Put(gw-1, 0, "║", st.header.WithFg(st.accent.Fg)) // hidden before the first
	} else {
		s.Put(gw-1, 0, "│", rule)
	}

	// rows
	g.drawNoneKept(s, st, 1)
	r0, c0, r1, c1 := g.bounds()
	for y := 0; y < g.visRow; y++ {
		row := g.top + y
		if row >= rows {
			break
		}
		ns := st.muted
		if row == g.cur.row {
			ns = st.accent
		}
		s.PutRight(gw-2, y+1, itoa(row+1), ns)
		s.Put(gw-1, y+1, "│", st.border)
		for i, cx := range g.colX {
			c := g.leftCol + i
			val, _, _ := g.value(row, c)
			cst := st.base
			if g.isNull(row, c) {
				cst = st.null
			}
			switch {
			case focused && row == g.cur.row && c == g.cur.col:
				cst = st.picked(cst, st.sel.Bg).Bold()
			case g.sel && row >= r0 && row <= r1 && c >= c0 && c <= c1:
				cst = st.picked(cst, st.selRange.Bg)
			case row == g.cur.row:
				cst = cst.WithBg(st.hover.Bg) // the cursor's row, faintly
			case g.hover.row == row && g.hover.col == c:
				cst = cst.WithBg(st.hover.Bg)
			}
			cs := s.Sub(Rect{cx - area.X, y + 1, g.colW[i], 1})
			cs.Fill(cst)
			text := cellText(val, g.colWidth(g.cols[c]))
			if g.numeric[g.cols[c]] && !g.isNull(row, c) {
				cs.PutRight(cs.W()-1, 0, text, cst)
			} else {
				cs.Put(1, 0, text, cst)
			}
			s.Put(cx-area.X+g.colW[i], y+1, "│", st.border)
		}
	}

	// vertical scrollbar: a track with a thumb sized by the visible fraction
	if barW > 0 {
		g.vbar = Rect{area.X + area.W - 1, area.Y, 1, s.H() - bottom}
		drawVBar(s.Sub(Rect{s.W() - 1, 0, 1, s.H() - bottom}), st, g.top, g.visRow, rows)
	}

	// bottom strip: where the view sits horizontally, and the selection size
	strip := s.Sub(Rect{0, s.H() - 1, s.W(), 1})
	strip.Fill(st.muted)
	lastVis := g.leftCol + len(g.colX) - 1
	if g.colPartial() {
		lastVis--
	}
	pos := fmt.Sprintf(" cols %d–%d of %d", g.leftCol+1, max(lastVis+1, g.leftCol+1), g.Cols())
	if g.leftCol > 0 {
		pos = " ◀" + pos
	}
	if lastVis < g.Cols()-1 {
		pos += " ▶"
	}
	x = strip.Put(0, 0, pos, st.muted)
	if n := g.HiddenCount(); n > 0 {
		x = strip.Put(x+2, 0, "· "+itoa(n)+" hidden", st.accent)
	}
	if g.sel {
		x = g.drawRange(strip, x+2, st, fmt.Sprintf("%d×%d selected", r1-r0+1, c1-c0+1))
	} else {
		x = g.drawWhat(strip, x+2, st)
	}
	if g.sortCol >= 0 {
		dir := "asc"
		if g.sortDesc {
			dir = "desc"
		}
		label := "sorted by " + g.res.Columns[g.sortCol] + " " + dir
		if g.sorting {
			label = "sorting by " + g.res.Columns[g.sortCol] + " " + dir + "…"
		}
		// the header's arrow says it too: it yields to the totals
		if x+width(label)+2 < strip.W() {
			strip.PutRight(strip.W()-1, 0, label, st.muted)
		}
	} else if g.filtering {
		strip.PutRight(strip.W()-1, 0, "filtering…", st.muted)
	}
	g.hbar = strip.Rect()
}

// hiddenAfter reports whether hidden columns sit between display column c
// and the next visible one (or the end).
func (g *grid) hiddenAfter(c int) bool {
	if c+1 < len(g.cols) {
		return g.cols[c+1]-g.cols[c] > 1
	}
	return g.cols[c] < len(g.hidden)-1
}

// drawVBar draws a one-column scrollbar for a view of vis items out of total,
// scrolled to top.
func drawVBar(s Surface, st styles, top, vis, total int) {
	h := s.H()
	if h <= 0 || total <= 0 {
		return
	}
	for y := 0; y < h; y++ {
		s.Put(0, y, "│", st.scrollTrack)
	}
	thumb := max(1, h*vis/total)
	pos := 0
	if total > vis {
		pos = (h - thumb) * top / (total - vis)
	}
	for y := pos; y < pos+thumb && y < h; y++ {
		s.Put(0, y, "┃", st.scrollThumb)
	}
}

// cursorScreen is the canvas position of the cursor cell as last drawn — what
// a context menu opened from the keyboard anchors to, so it appears where the
// user is looking rather than at a corner.
func (g *grid) cursorScreen() (int, int) {
	if g.flip {
		i := g.cur.row - g.leftCol
		if i < 0 || i >= len(g.colX) || g.cur.col < g.top || g.cur.col >= g.top+g.visRow {
			return g.view.X, g.view.Y
		}
		return g.colX[i] + 1, g.view.Y + (g.cur.col - g.top)
	}
	i := g.cur.col - g.leftCol
	if i < 0 || i >= len(g.colX) || g.cur.row < g.top || g.cur.row >= g.top+g.visRow {
		return g.view.X, g.view.Y
	}
	return g.colX[i] + 1, g.view.Y + (g.cur.row - g.top)
}
