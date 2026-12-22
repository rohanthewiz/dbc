package tui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// logPane is the scrolling message log under the grid — one per connection
// (logs.go), of which the pane shows the query tab's.
//
// Lines are stored whole and WRAPPED AT DRAW TIME to the pane's width, so a
// resize (or dragging the border) rewraps everything instead of leaving
// lines chopped at the width they were written at. An error message is the
// line most likely to be long and the one that most needs to be read in
// full, which is why this wraps where the grid truncates.
type logPane struct {
	lines  []logLine
	top    int  // first visual row shown, when not following
	follow bool // pinned to the newest line
	view   Rect
	total  int // visual rows at the last draw
	// peek: opened by an error, or by a command of its own, though the log
	// is folded (logfold.go). It lasts until the next run that succeeds, or
	// until the user folds or opens the log
	peek bool

	// rows is lines[:len(nrows)] wrapped at width rowsW, and nrows how
	// many rows each of those lines wrapped to. The frame is redrawn on
	// every message — each pointer motion, each s.Print — and wrapping all
	// 2,000 lines and formatting each timestamp every time cost ~6 ms a
	// frame (N-278). Kept instead, and kept up incrementally:
	//
	//	add    lines grow at the end; draw wraps only lines[len(nrows):]
	//	trim   the oldest lines go; their rows (sum of nrows[:over]) go too
	//	clear  everything goes
	//	width  a resize, or a dragged border: everything is wrapped again
	//
	// Every change to lines goes through add, trim, clear or take, which
	// keep these in step.
	rows  []visual
	nrows []int
	rowsW int

	// mark is the line a find is on (find.go), an index into lines, or -1:
	// draw lights its rows. Trimming the oldest lines shifts it with them.
	mark int
}

// logLine is one message.
type logLine struct {
	at   time.Time
	kind logKind
	text string
}

// logKind picks a line's color.
type logKind int

const (
	logInfo logKind = iota
	logOk
	logWarn
	logErr
	logMuted
	logAccent
)

// logMaxLines bounds the log so a chatty script cannot grow it forever.
const logMaxLines = 2000

func newLogPane() *logPane { return &logPane{follow: true, mark: -1} }

func (l *logPane) add(kind logKind, text string) {
	if kind == logErr {
		l.peek = true
	}
	// one message per line: a multi-line error keeps its shape
	for i, part := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		k := kind
		if i > 0 && kind == logInfo {
			k = logMuted
		}
		l.lines = append(l.lines, logLine{at: time.Now(), kind: k, text: part})
	}
	l.trim()
}

// trim drops the oldest lines past logMaxLines, and their wrapped rows.
func (l *logPane) trim() {
	over := len(l.lines) - logMaxLines
	if over <= 0 {
		return
	}
	l.lines = l.lines[over:]
	if l.mark >= 0 {
		l.mark = max(l.mark-over, -1) // the marked line may have gone with them
	}
	if over > len(l.nrows) {
		// more lines went than were ever wrapped (many added between two
		// frames): none of the rows kept is still in the log
		l.rows, l.nrows = nil, nil
		return
	}
	k := 0
	for _, n := range l.nrows[:over] {
		k += n
	}
	l.rows, l.nrows = l.rows[k:], l.nrows[over:]
}

// clear empties the log and pins the view back to the newest line.
func (l *logPane) clear() {
	l.lines, l.top, l.follow, l.total = nil, 0, true, 0
	l.peek = false
	l.rows, l.nrows = nil, nil
	l.mark = -1
}

// take moves every line of from to the end of l (the holding log folded
// into a connection's: logs.go), leaving from empty.
func (l *logPane) take(from *logPane) {
	l.lines = append(l.lines, from.lines...)
	l.trim()
	l.peek, from.peek = l.peek || from.peek, false
	from.lines, from.rows, from.nrows = nil, nil, nil
}

// Text returns the whole log as plain text, for "copy log".
func (l *logPane) Text() string {
	var b strings.Builder
	for _, ln := range l.lines {
		b.WriteString(ln.at.Format("15:04:05"))
		b.WriteByte(' ')
		b.WriteString(ln.text)
		b.WriteByte('\n')
	}
	return b.String()
}

// scroll moves the view by n visual rows; scrolling back to the bottom
// re-pins it to the newest line.
func (l *logPane) scroll(n int) {
	maxTop := max(l.total-l.view.H, 0)
	if l.follow {
		l.top = maxTop
	}
	l.top = max(0, min(l.top+n, maxTop))
	l.follow = l.top >= maxTop
}

func (l *logPane) key(k tea.KeyPressMsg) {
	switch k.String() {
	case "up", "k":
		l.scroll(-1)
	case "down", "j":
		l.scroll(1)
	case "pgup":
		l.scroll(-max(l.view.H-1, 1))
	case "pgdown":
		l.scroll(max(l.view.H-1, 1))
	case "home", "g":
		l.scroll(-l.total)
	case "end", "G":
		l.scroll(l.total)
	}
}

// visual is one wrapped row of a line.
type visual struct {
	kind  logKind
	stamp string // only on a line's first row
	text  string
}

// draw paints the log into s.
func (l *logPane) draw(s Surface, st styles, bg Style) {
	s.Fill(bg)
	l.view = s.Rect()
	const stampW = 9 // "15:04:05 "
	textW := max(s.W()-stampW-1, 10)

	rows := l.wrapped(textW)
	l.total = len(rows)
	maxTop := max(len(rows)-s.H(), 0)
	if l.follow {
		l.top = maxTop
	}
	l.top = min(l.top, maxTop)

	markFrom, markTo := l.markRows()
	for y := 0; y < s.H() && l.top+y < len(rows); y++ {
		v := rows[l.top+y]
		rowBg := bg
		if r := l.top + y; r >= markFrom && r < markTo {
			// the find's line: the selection's background across the row
			rowBg = st.sel
			s.Sub(Rect{0, y, s.W(), 1}).Fill(rowBg)
		}
		if v.stamp != "" {
			s.Put(0, y, v.stamp, onBg(st.muted, rowBg))
		}
		s.Put(stampW, y, v.text, onBg(logStyle(st, v.kind), rowBg))
	}
	if len(rows) > s.H() {
		drawVBar(s.Sub(Rect{s.W() - 1, 0, 1, s.H()}), st, l.top, s.H(), len(rows))
	}
}

// wrapped is the log's visual rows at width w: the rows kept from earlier
// frames, with the lines added since wrapped onto the end, or every line
// wrapped again when the width changed.
func (l *logPane) wrapped(w int) []visual {
	if w != l.rowsW || len(l.nrows) > len(l.lines) {
		// the second test is a guard: lines shrank without trim or clear,
		// so which rows are whose is unknown
		l.rows, l.nrows, l.rowsW = l.rows[:0], l.nrows[:0], w
	}
	for _, ln := range l.lines[len(l.nrows):] {
		parts := wrap(logGlyph(ln.kind)+ln.text, w)
		for i, part := range parts {
			v := visual{kind: ln.kind, text: part}
			if i == 0 {
				v.stamp = ln.at.Format("15:04:05")
			}
			l.rows = append(l.rows, v)
		}
		l.nrows = append(l.nrows, len(parts))
	}
	return l.rows
}

func logStyle(st styles, k logKind) Style {
	switch k {
	case logOk:
		return st.ok
	case logWarn:
		return st.warn
	case logErr:
		return st.err
	case logMuted:
		return st.muted
	case logAccent:
		return st.accent
	}
	return st.base
}

// wrap breaks text into rows of at most w cells, at spaces where it can and
// mid-word where a single word is longer than the row.
func wrap(text string, w int) []string {
	if w <= 0 {
		return []string{text}
	}
	if width(text) <= w {
		return []string{text}
	}
	var out []string
	var line strings.Builder
	lw := 0
	flush := func() {
		out = append(out, line.String())
		line.Reset()
		lw = 0
	}
	for _, word := range strings.SplitAfter(text, " ") {
		ww := width(word)
		if lw+ww > w && lw > 0 {
			flush()
		}
		for ww > w { // a word longer than a whole row: hard-break it
			head, rest := cutWidth(word, w-lw)
			line.WriteString(head)
			flush()
			word, ww = rest, width(rest)
		}
		line.WriteString(word)
		lw += ww
	}
	if lw > 0 || len(out) == 0 {
		flush()
	}
	return out
}

// cutWidth splits s after at most w cells.
func cutWidth(s string, w int) (head, rest string) {
	used := 0
	for i, r := range s {
		rw := runeWidth(r)
		if used+rw > w {
			return s[:i], s[i:]
		}
		used += rw
	}
	return s, ""
}

// logGlyph marks a warning or an error with a glyph before its text, so the
// kind does not rest on colour alone (N-294): under NO_COLOR or on a
// 16-colour terminal a warning and an error read as any other line. It is
// drawn, not stored, so a copy of the log (Text) and a find (find) see the
// message as it was logged.
func logGlyph(k logKind) string {
	switch k {
	case logWarn:
		return "⚠ "
	case logErr:
		return "✗ "
	}
	return ""
}
