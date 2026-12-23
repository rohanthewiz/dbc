package tui

import (
	"bufio"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/errtext"
	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/userdata"
	"github.com/rohanthewiz/dbc/workspace"
)

// modal is a floating dialog that owns the keyboard until it closes: export,
// history, scripts, the cell inspector, the cats agent picker.
//
// Each is drawn inside a frame the Model provides (title, border, a ✕ that
// closes it), and gets its clicks, drags and wheel in canvas coordinates.
// Methods returning closed=true ask the Model to drop the modal.
type modal interface {
	title() string
	size(w, h int) (int, int) // desired outer size for a w×h screen
	draw(m *Model, s Surface) *caret
	key(m *Model, k tea.KeyPressMsg) (cmd tea.Cmd, closed bool)
	click(m *Model, x, y, clicks int, shift bool) (cmd tea.Cmd, closed bool)
	rightClick(m *Model, x, y int) tea.Cmd
	drag(m *Model, x, y int)
	hover(m *Model, x, y int)
	wheel(m *Model, x, y, dy int)
	paste(m *Model, s string)
}

// modalBase supplies do-nothing defaults so each modal implements only what
// it uses.
type modalBase struct{}

func (modalBase) rightClick(*Model, int, int) tea.Cmd { return nil }
func (modalBase) drag(*Model, int, int)               {}

//lint:ignore U1000 a default like the rest: every dialog has its own today, the next may not
func (modalBase) hover(*Model, int, int) {}

func (modalBase) wheel(*Model, int, int, int) {}
func (modalBase) paste(*Model, string)        {}

// placedModal is a modal that picks its own spot rather than the center:
// the references list (usages.go) sits under the editor, so the editor
// stays in view. place reports false to fall back to the center.
type placedModal interface {
	place(m *Model) (Rect, bool)
}

// modalRect is where the open modal sits: centered, clamped to the screen,
// unless it places itself.
func (m *Model) modalRect() Rect {
	if m.modal == nil {
		return Rect{}
	}
	if p, ok := m.modal.(placedModal); ok {
		if r, ok := p.place(m); ok {
			return r
		}
	}
	w, h := m.modal.size(m.w, m.h)
	w, h = min(w, m.w-2), min(h, m.h-2)
	return Rect{(m.w - w) / 2, (m.h - h) / 2, w, h}
}

// modalClose is the ✕ in the frame's top-right corner.
func (m *Model) modalClose() Rect {
	r := m.modalRect()
	return Rect{r.X + r.W - 4, r.Y, 3, 1}
}

// drawModal draws the frame and the modal's content.
func (m *Model) drawModal(c *Canvas) *caret {
	r := m.modalRect()
	// a one-cell shadow separates the dialog from what is behind it
	c.Sub(Rect{r.X + 1, r.Y + 1, r.W, r.H}).Restyle(func(s Style) Style { return s.Dim() })
	s := c.Sub(r)
	bg := m.st.panel
	s.Fill(bg)
	s.Box(onBg(m.st.borderFocus, bg), m.modal.title(), onBg(m.st.titleFocus, bg))
	s.Put(r.W-4, 0, " ✕ ", onBg(m.st.err, bg).Bold())
	return m.modal.draw(m, c.Sub(r.Inset(1)))
}

// openModal shows md.
func (m *Model) openModal(md modal) {
	m.menu = nil
	m.modal = md
}

// chip draws a clickable button label and returns its rect.
func chip(s Surface, x, y int, label string, st Style) Rect {
	end := s.Put(x, y, label, st)
	r := s.Rect()
	return Rect{r.X + x, r.Y + y, end - x, 1}
}

// ---------------------------------------------------------------------------
// Export
// ---------------------------------------------------------------------------

// exportModal saves the result to a file or copies it, in a chosen format.
type exportModal struct {
	modalBase
	formats []string
	fmtIdx  int
	path    *editor
	onPath  bool // keyboard is in the path field (else on the format row)
	all     bool // every row past the cut, straight to the file (setAll)

	fmtRects         []Rect
	pathRect         Rect
	copyBtn, saveBtn Rect
	allBtn           Rect // "All rows…", on a cut result
	hoverBtn         int
}

func (m *Model) openExport() {
	if m.ws.LastResult() == nil {
		m.log(logWarn, "no result to export — run a query first")
		return
	}
	md := &exportModal{formats: export.Names(), path: newEditor(true), hoverBtn: -1}
	md.path.placeholder = "e.g. results.csv — leave empty to copy instead"
	m.openModal(md)
}

func (e *exportModal) title() string {
	return pick(e.all, "Export all rows", "Export result")
}
func (e *exportModal) size(w, h int) (int, int) { return 70, 11 }

func (e *exportModal) format() export.Format {
	f, _ := export.ParseFormat(e.formats[e.fmtIdx])
	return f
}

func (e *exportModal) draw(m *Model, s Surface) *caret {
	bg := m.st.panel
	s.Put(1, 0, "Format", onBg(m.st.muted, bg))
	e.fmtRects = e.fmtRects[:0]
	x := 1
	for i, f := range e.formats {
		st := m.st.button
		if i == e.fmtIdx {
			st = m.st.buttonHover
			if e.onPath {
				st = m.st.sel
			}
		}
		r := chip(s, x, 1, " "+f+" ", st)
		e.fmtRects = append(e.fmtRects, r)
		x += r.W + 1
	}
	muted := onBg(m.st.muted, bg).Italic()
	if e.all {
		s.Put(1, 2, "runs the statement again, with no row limit, straight into the file", muted)
		// what the grid shows and this file will not have
		var not []string
		if m.grid.filter.On() {
			not = append(not, "every row, not only the filter's")
		}
		if m.grid.flip || m.grid.sortCol >= 0 {
			not = append(not, "in the statement's own order"+pick(m.grid.flip, ", upright", ""))
		}
		s.Put(1, 3, strings.Join(not, ", "), muted)
	}
	if e.format() == export.HTML {
		s.Put(1, 2, "copies as a formatted table (Teams, Outlook, Docs); saves as a styled page", onBg(m.st.muted, bg).Italic())
	}
	if m.grid.flip && !e.all {
		s.Put(1, 3, "the grid is transposed — the export comes out on its side (t in the grid turns it back)", onBg(m.st.muted, bg).Italic())
	}

	s.Put(1, 4, "File", onBg(m.st.muted, bg))
	field := s.Sub(Rect{1, 5, s.W() - 2, 1})
	e.pathRect = field.Rect()
	fb := m.st.raised
	cx, cy, ok := e.path.Draw(field, m.st, fb, [2]int{}, true)
	// said before the file is written, not only in the log after: a cut
	// result is the one thing here the user may want to go back and fix
	// (raise max_rows, narrow the query) rather than save; or, with "All
	// rows…" below, to save the whole of
	cut := m.grid.res != nil && m.grid.res.Truncated && !e.all
	size := workspace.ViewSize(m.grid.res, len(m.grid.order), m.grid.applied.On())
	if r := m.grid.res; cut {
		s.Put(1, 6, "▲ "+size+" — "+export.CutRest(r), onBg(m.st.warn, bg))
	} else if m.grid.applied.On() && !e.all {
		s.Put(1, 6, filterMark+" "+size, onBg(m.st.accent, bg)) // the same, for rows left out here
	}

	y := s.H() - 1
	e.copyBtn, e.allBtn = Rect{}, Rect{}
	x = 1
	if !e.all {
		e.copyBtn = chip(s, x, y, " ⧉ Copy to clipboard ", pick(e.hoverBtn == 0, m.st.buttonHover, m.st.buttonHot))
		x += e.copyBtn.W + 2
	}
	e.saveBtn = chip(s, x, y, " ⤓ Save to file ", pick(e.hoverBtn == 1, m.st.buttonHover, pick(e.all, m.st.buttonHot, m.st.button)))
	x += e.saveBtn.W + 2
	if rest, _ := m.ws.ResultRest(); cut && rest.Why == "" {
		e.allBtn = chip(s, x, y, " All rows… ", pick(e.hoverBtn == 2, m.st.buttonHover, m.st.button))
		x += e.allBtn.W + 2
	}
	// the key hint only where it fits beside the buttons — never over them
	if hint := "Tab: format ↔ file · Enter: go"; x+width(hint) < s.W() {
		s.PutRight(s.W()-1, y, hint, onBg(m.st.muted, bg))
	}
	if ok && e.onPath {
		return &caret{cx, cy}
	}
	return nil
}

func pick[T any](c bool, a, b T) T {
	if c {
		return a
	}
	return b
}

func (e *exportModal) key(m *Model, k tea.KeyPressMsg) (tea.Cmd, bool) {
	switch k.String() {
	case "esc":
		return nil, true
	case "tab", "shift+tab":
		e.onPath = !e.onPath
		return nil, false
	case "enter":
		return e.run(m, !e.all && strings.TrimSpace(e.path.Text()) == "")
	}
	if !e.onPath {
		switch k.String() {
		case "left", "h":
			e.fmtIdx = (e.fmtIdx + len(e.formats) - 1) % len(e.formats)
		case "right", "l":
			e.fmtIdx = (e.fmtIdx + 1) % len(e.formats)
		default:
			// typing starts a path: the likely intent of a letter here
			if k.Text != "" {
				e.onPath = true
				e.path.HandleKey(k)
			}
		}
		return nil, false
	}
	e.path.HandleKey(k)
	return nil, false
}

func (e *exportModal) click(m *Model, x, y, clicks int, shift bool) (tea.Cmd, bool) {
	if m.modalClose().Contains(x, y) {
		return nil, true
	}
	for i, r := range e.fmtRects {
		if r.Contains(x, y) {
			e.fmtIdx, e.onPath = i, false
			return nil, false
		}
	}
	switch {
	case e.pathRect.Contains(x, y):
		e.onPath = true
		e.path.Click(x, y, clicks, shift)
	case e.copyBtn.Contains(x, y):
		return e.run(m, true)
	case e.saveBtn.Contains(x, y):
		return e.run(m, false)
	case e.allBtn.Contains(x, y):
		e.setAll()
	}
	return nil, false
}

func (e *exportModal) hover(m *Model, x, y int) {
	e.hoverBtn = -1
	if e.copyBtn.Contains(x, y) {
		e.hoverBtn = 0
	} else if e.saveBtn.Contains(x, y) {
		e.hoverBtn = 1
	} else if e.allBtn.Contains(x, y) {
		e.hoverBtn = 2
	}
}

func (e *exportModal) paste(m *Model, s string) { e.onPath = true; e.path.Insert(s) }

// run performs the export: to the clipboard, or to the file named.
func (e *exportModal) run(m *Model, toClipboard bool) (tea.Cmd, bool) {
	f := e.format()
	if toClipboard {
		p := m.viewPiece()
		if p == nil {
			m.log(logWarn, noResult)
			return nil, true
		}
		return renderCopyCmd(p.buildTurned, p.what, copyFormatFor(f)), true
	}
	path := strings.TrimSpace(e.path.Text())
	if path == "" {
		m.log(logWarn, "type a file name to save to"+pick(e.all, "", ", or use ⧉ Copy"))
		e.onPath = true
		return nil, false
	}
	if e.all {
		return e.runAll(m, path)
	}
	// The file takes the same view of the result as the clipboard button
	// beside it — every row, in display order, hidden columns left out — so
	// the two ways out of this dialog never disagree about what "the
	// result" is — transposed too, when the grid is.
	p := m.viewPiece()
	if p == nil {
		m.log(logWarn, noResult)
		return nil, false
	}
	// The file is opened here, so a path that cannot be written (no such
	// directory, no permission) keeps the dialog open to fix it, as it
	// always did. The rest — projecting the rows, rendering them, writing
	// them — runs as a command (N-282): with max_rows raised it took
	// seconds, and it used to take them here, in Update, with the screen
	// frozen. The file goes into place when it is whole (export.File).
	out, err := export.Create(path)
	if err != nil {
		m.logf(logErr, "export failed: %s", errtext.ForLog(err))
		return nil, false
	}
	if n := len(p.rows); n > asyncSortRows {
		m.logf(logInfo, "exporting %s as %s to %s…", p.what, f, path)
	}
	return exportCmd(p, f, m.cfg.CSVOptions(), out, path), true
}

// exportDoneMsg reports an export to a file that ran as a command.
type exportDoneMsg struct {
	what, path string
	f          export.Format
	err        error
}

// exportCmd builds p as the grid shows it, writes it to out in format f
// — a CSV or TSV with the config's options o (csv_bom, csv_formula_guard)
// — and puts the file in place, on a command goroutine.
func exportCmd(p *piece, f export.Format, o export.CSVOptions, out *export.File, path string) tea.Cmd {
	return func() tea.Msg {
		bw := bufio.NewWriterSize(out, 64<<10)
		err := export.WriteWith(bw, p.buildTurned(), f, o)
		if err == nil {
			err = bw.Flush()
		}
		if err == nil {
			err = out.Commit()
		} else {
			out.Abort()
		}
		return exportDoneMsg{what: p.what, path: path, f: f, err: err}
	}
}

// exportDone logs how an export to a file went.
func (m *Model) exportDone(msg exportDoneMsg) tea.Cmd {
	if msg.err != nil {
		m.tell(logErr, "", "export failed: "+errtext.ForLog(msg.err))
		return nil
	}
	// the file first: a narrow bar cuts the rest
	m.tell(logOk, "exported "+filepath.Base(msg.path)+": "+msg.what, fmt.Sprintf("exported %s as %s to %s", msg.what, msg.f, msg.path))
	return nil
}

// ---------------------------------------------------------------------------
// History
// ---------------------------------------------------------------------------

// historyModal lists past statements, newest first, with a live filter.
// Enter (or a double-click) inserts the pick into the editor at the caret —
// it never runs it: a recalled query is usually one you want to edit, and
// auto-running someone's remembered DELETE is not a thing to do.
//
// SCOPE. History is one file across every database, while the editor's
// text is per database (consoles) — so the picker opens on the statements
// run on the database the editor is connected to, and Tab (or the scope
// chip) widens it to every database and back:
//
//	open ──► entries recorded on this database? ── yes ─► "this database"
//	                                            └─ no ──► "all databases"
//	Tab / click the chip ──► flip the scope; the text filter is kept
//
// Opening on "all" when this database has nothing yet keeps Ctrl+P useful
// on a fresh database instead of greeting the user with an empty list.
// Entries from before the database was recorded (Entry.DB "") belong to
// no database, so they show only under "all".
type historyModal struct {
	modalBase
	all    []userdata.Entry
	shown  []userdata.Entry
	filter *editor
	lst    *list

	// dbKey is the active connection's database as history records it
	// ("" with no connection: then there is only "all"); dbLabel names it
	// for the chip. scoped is whether the list is narrowed to it.
	dbKey, dbLabel string
	scoped         bool
	scopeBtn       Rect
}

func (m *Model) openHistory() {
	entries := m.ws.History().Recent()
	if len(entries) == 0 {
		m.log(logWarn, "no query history yet — it fills up as you run queries")
		return
	}
	md := &historyModal{all: entries, filter: newEditor(true), lst: newList()}
	md.filter.placeholder = "filter by SQL or connection…"
	if key := m.ws.HistoryKey(); key != "" {
		md.dbKey, md.dbLabel = key, historyDBLabel(key)
		md.scoped = len(userdata.HistoryIn(entries, key)) > 0
	}
	md.refilter()
	m.openModal(md)
}

// historyDBLabel is the database part of a history key ("host/database"),
// the readable half: the host level is a directory name ("localhost_5432")
// that would only crowd the chip.
func historyDBLabel(key string) string {
	if i := strings.LastIndexByte(key, '/'); i >= 0 {
		return key[i+1:]
	}
	return key
}

func (h *historyModal) refilter() {
	in := h.all
	if h.scoped {
		in = userdata.HistoryIn(in, h.dbKey)
	}
	h.shown = userdata.MatchHistory(in, h.filter.Text())
	items := make([]listItem, len(h.shown))
	for i, e := range h.shown {
		items[i] = listItem{label: preview(e.SQL), sub: e.At.Local().Format("Jan 2 15:04") + " · " + e.Conn}
	}
	h.lst.cur = 0
	h.lst.set(items)
}

// toggleScope flips between this database and all of them. With no
// database to scope to there is nothing to flip.
func (h *historyModal) toggleScope() {
	if h.dbKey == "" {
		return
	}
	h.scoped = !h.scoped
	h.refilter()
}

func (h *historyModal) title() string {
	if h.scoped {
		return "History · " + h.dbLabel + " · Tab: all databases · Enter inserts"
	}
	return "History · all databases · Enter inserts · double-click inserts"
}
func (h *historyModal) size(w, hh int) (int, int) {
	return max(60, w*3/4), max(12, hh*2/3)
}

// scopeLabel is the chip at the right of the filter row: the scope the
// list is in, with the other one a click (or Tab) away.
func (h *historyModal) scopeLabel() string {
	if h.dbKey == "" {
		return ""
	}
	if h.scoped {
		return " ● " + h.dbLabel + " · ○ all "
	}
	return " ○ " + h.dbLabel + " · ● all "
}

func (h *historyModal) draw(m *Model, s Surface) *caret {
	bg := m.st.panel
	s.Put(1, 0, "⌕", onBg(m.st.accent, bg))
	fw := s.W() - 4
	h.scopeBtn = Rect{}
	if label := h.scopeLabel(); label != "" && width(label)+20 < fw {
		// the chip takes the right end of the filter row; the field
		// keeps at least 20 cells, else the chip is left out (Tab still
		// flips the scope, and the title says which it is)
		h.scopeBtn = chip(s, s.W()-1-width(label), 0, label, m.st.button)
		fw -= width(label) + 1
	}
	cx, cy, ok := h.filter.Draw(s.Sub(Rect{3, 0, fw, 1}), m.st, m.st.raised, [2]int{}, true)
	empty := "no match"
	if h.scoped && len(h.shown) == 0 && strings.TrimSpace(h.filter.Text()) != "" {
		empty = "no match on " + h.dbLabel + " — Tab searches every database"
	}
	h.lst.draw(s.Sub(Rect{0, 2, s.W(), s.H() - 2}), m.st, bg, true, empty)
	if ok {
		return &caret{cx, cy}
	}
	return nil
}

func (h *historyModal) key(m *Model, k tea.KeyPressMsg) (tea.Cmd, bool) {
	switch k.String() {
	case "esc":
		return nil, true
	case "up", "down", "pgup", "pgdown", "ctrl+p", "ctrl+n":
		h.lst.key(k)
		return nil, false
	case "enter":
		return h.insert(m)
	case "tab", "shift+tab":
		// the filter is one line, so Tab has nothing to do in it: it
		// is the scope switch
		h.toggleScope()
		return nil, false
	}
	before := h.filter.Text()
	h.filter.HandleKey(k)
	if h.filter.Text() != before {
		h.refilter()
	}
	return nil, false
}

func (h *historyModal) click(m *Model, x, y, clicks int, shift bool) (tea.Cmd, bool) {
	if m.modalClose().Contains(x, y) {
		return nil, true
	}
	if h.scopeBtn.Contains(x, y) {
		h.toggleScope()
		return nil, false
	}
	if i := h.lst.indexAt(x, y); i >= 0 {
		h.lst.cur = i
		if clicks >= 2 {
			return h.insert(m)
		}
	}
	return nil, false
}

func (h *historyModal) hover(m *Model, x, y int)     { h.lst.hover = h.lst.indexAt(x, y) }
func (h *historyModal) wheel(m *Model, x, y, dy int) { h.lst.scroll(dy) }
func (h *historyModal) paste(m *Model, s string)     { h.filter.Insert(s); h.refilter() }

func (h *historyModal) insert(m *Model) (tea.Cmd, bool) {
	if h.lst.cur < 0 || h.lst.cur >= len(h.shown) {
		return nil, false
	}
	sql := h.shown[h.lst.cur].SQL
	m.editor.Insert(sql)
	m.focus = focusEditor
	m.drag.follow = true
	m.logf(logOk, "recalled — %s", preview(sql))
	return nil, true
}

// ---------------------------------------------------------------------------
// Cell inspector
// ---------------------------------------------------------------------------

// inspectModal shows one value in full — the grid truncates at 40 cells and
// flattens newlines, which is right for scanning and wrong for reading a
// JSON document or a long text. JSON is pretty-printed; everything else is
// wrapped as it is.
type inspectModal struct {
	modalBase
	col, row int
	value    string
	null     bool
	pretty   bool // value was JSON and is shown indented
	top      int
	view     Rect
	copyBtn  Rect
	askBtn   Rect
	hoverBtn int

	// lines is value wrapped at width linesW, and sz the dialog's size for
	// a screen of sz.w×sz.h. The value cannot change while the dialog is
	// open, so each is worked out once per width — not on every frame,
	// click and wheel step (modalRect asks size on each), which split and
	// wrapped the whole value every time: ~4 ms a frame at 95 KB, ~40 ms
	// at 1 MB (N-278, N-325).
	lines  []string
	linesW int
	sz     inspectSize
}

// inspectSize is the Inspect dialog's size mw×mh for a screen of w×h.
type inspectSize struct {
	ok           bool
	w, h, mw, mh int
}

func (m *Model) openInspect() {
	g := m.grid
	val, _, ok := g.value(g.cur.row, g.cur.col)
	if !ok {
		m.log(logWarn, "no cell selected")
		return
	}
	md := &inspectModal{col: g.cur.col, row: g.cur.row, value: val, null: g.isNull(g.cur.row, g.cur.col), hoverBtn: -1}
	if t := strings.TrimSpace(val); strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[") {
		var v any
		if json.Unmarshal([]byte(t), &v) == nil {
			if b, err := json.MarshalIndent(v, "", "  "); err == nil {
				md.value, md.pretty = string(b), true
			}
		}
	}
	m.openModal(md)
}

func (in *inspectModal) title() string {
	return "Inspect"
}

// size fits the dialog to the value: a short value gets a small dialog, and a
// long one grows up to two thirds of the screen and scrolls from there.
func (in *inspectModal) size(w, h int) (int, int) {
	if in.sz.ok && in.sz.w == w && in.sz.h == h {
		return in.sz.mw, in.sz.mh
	}
	widest := 0
	for _, l := range strings.Split(in.value, "\n") {
		widest = max(widest, width(l))
	}
	mw := max(50, min(widest+6, w*2/3))
	rows := 0
	for _, l := range strings.Split(in.value, "\n") {
		rows += len(wrap(l, mw-4))
	}
	mh := max(9, min(rows+6, h*2/3))
	in.sz = inspectSize{ok: true, w: w, h: h, mw: mw, mh: mh}
	return mw, mh
}

func (in *inspectModal) draw(m *Model, s Surface) *caret {
	bg := m.st.panel
	col := m.grid.colName(in.col)
	head := fmt.Sprintf("%s · row %d", col, in.row+1)
	if in.pretty {
		head += " · JSON, formatted"
	}
	s.Put(1, 0, head, onBg(m.st.accent, bg).Bold())
	body := s.Sub(Rect{1, 2, s.W() - 2, s.H() - 4})
	in.view = body.Rect()
	if in.null {
		body.Put(0, 0, "NULL", onBg(m.st.null, bg))
	} else {
		if in.lines == nil || in.linesW != body.W() {
			in.lines, in.linesW = in.lines[:0], body.W()
			for _, l := range strings.Split(in.value, "\n") {
				in.lines = append(in.lines, wrap(l, body.W())...)
			}
		}
		in.top = max(0, min(in.top, len(in.lines)-body.H()))
		for y := 0; y < body.H() && in.top+y < len(in.lines); y++ {
			body.Put(0, y, in.lines[in.top+y], onBg(m.st.base, bg))
		}
		if len(in.lines) > body.H() {
			drawVBar(s.Sub(Rect{s.W() - 1, 2, 1, s.H() - 4}), m.st, in.top, body.H(), len(in.lines))
		}
	}
	y := s.H() - 1
	in.copyBtn = chip(s, 1, y, " ⧉ Copy value ", pick(in.hoverBtn == 0, m.st.buttonHover, m.st.buttonHot))
	in.askBtn = chip(s, in.copyBtn.X-s.Rect().X+in.copyBtn.W+2, y, " ✦ Ask about it ", pick(in.hoverBtn == 1, m.st.buttonHover, m.st.button))
	s.PutRight(s.W()-1, y, "y copies · Esc closes", onBg(m.st.muted, bg))
	return nil
}

func (in *inspectModal) key(m *Model, k tea.KeyPressMsg) (tea.Cmd, bool) {
	switch k.String() {
	case "esc", "enter", "q":
		return nil, true
	case "y":
		return in.copy(m), false
	case "up", "k":
		in.top = max(in.top-1, 0)
	case "down", "j":
		in.top++
	case "pgup":
		in.top = max(in.top-in.view.H, 0)
	case "pgdown":
		in.top += in.view.H
	}
	return nil, false
}

func (in *inspectModal) copy(m *Model) tea.Cmd {
	raw, _, _ := m.grid.value(in.row, in.col)
	return m.copyString(raw, m.grid.colName(in.col)+" of row "+itoa(in.row+1))
}

func (in *inspectModal) click(m *Model, x, y, clicks int, shift bool) (tea.Cmd, bool) {
	switch {
	case m.modalClose().Contains(x, y):
		return nil, true
	case in.copyBtn.Contains(x, y):
		return in.copy(m), false
	case in.askBtn.Contains(x, y):
		col := m.grid.colName(in.col)
		return m.askAbout(fmt.Sprintf("Explain the %s value in row %d of this result.", col, in.row+1)), true
	}
	return nil, false
}

func (in *inspectModal) hover(m *Model, x, y int) {
	in.hoverBtn = -1
	if in.copyBtn.Contains(x, y) {
		in.hoverBtn = 0
	} else if in.askBtn.Contains(x, y) {
		in.hoverBtn = 1
	}
}
func (in *inspectModal) wheel(m *Model, x, y, dy int) { in.top = max(in.top+dy, 0) }
