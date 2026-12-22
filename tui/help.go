package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/commands"
)

// The palette (F1, or ? outside a text field; N-358): type what you want
// done and press Enter. With nothing typed it is the keys list, every key
// the TUI answers grouped by where it works, so a look at F1 still teaches
// the keys. dbc web's is the same (web/static/js/palette.js), over the same
// table (package commands).
//
//	┌ Commands and keys · F1 ───────────────── ✕ ┐
//	│ ⌕ transp                                     │
//	│   Transpose the result          results   t  │  ← Enter runs the lit row
//	│   transport_lines                    table   │
//	│ Keys                                         │  ← what else holds the text:
//	│   …                                          │     a gesture, a dialog's key
//	│       ↑↓ choose · Enter runs it · Esc clears │
//	└──────────────────────────────────────────────┘
//
// The rows are laid out once per draw into lines, and the wheel, the arrows
// and PgUp/PgDn move a window over them. The letters are the filter's, so
// the list is walked with the arrows alone. Esc clears what was typed first
// and closes the dialog second.
type helpModal struct {
	modalBase
	top    int
	lines  []helpLine
	view   Rect
	filter *editor // the filter line, made on open

	items []palItem // what Enter can do; made on open (paletteItems)
	found []palItem // those the filter finds, best first; none with it empty
	cur   int       // the lit one of found
}

// helpLine is one laid-out line: a group heading, a row's key (on its first
// line only) and a slice of its wrapped description, or found[item-1].
type helpLine struct {
	head, key, what string
	item            int
}

// keyColW is the key column's width — wide enough for the longest key in
// the list, so the descriptions line up.
const keyColW = 28

func (m *Model) openHelp() {
	m.openModal(&helpModal{filter: newEditor(true), items: m.paletteItems()})
}

func (h *helpModal) title() string { return "Commands and keys · F1" }

func (h *helpModal) size(w, hh int) (int, int) {
	return min(max(64, w*2/3), 100), max(12, hh*4/5)
}

func (h *helpModal) query() string { return strings.TrimSpace(h.filter.Text()) }

// find takes up a changed filter: its best match is lit, at the top.
func (h *helpModal) find() {
	h.top, h.cur, h.found = 0, 0, nil
	if q := h.query(); q != "" {
		h.found = matching(h.items, q)
	}
}

// layout is the lines for a body of width w: what the filter finds to do,
// then the keys list, narrowed to the rows that hold the filter. Done per
// draw: it is a few dozen rows, and a resize changes the wrap.
func (h *helpModal) layout(w int) {
	h.lines = h.lines[:0]
	descW := max(10, w-keyColW-2)
	q := h.query()
	shown := map[string]bool{}
	for i, it := range h.found {
		h.lines = append(h.lines, helpLine{item: i + 1})
		shown[it.id] = true
	}
	for _, g := range commands.KeyList(commands.TUI) {
		head := false
		for _, r := range g.Rows {
			if !r.Holds(g.Name, q) || q != "" && said(r, shown) {
				continue
			}
			if !head { // a group with no match goes, heading and all
				head = true
				if len(h.lines) > 0 {
					h.lines = append(h.lines, helpLine{})
				}
				h.lines = append(h.lines, helpLine{head: g.Name})
			}
			for i, part := range wrap(r.What, descW) {
				l := helpLine{what: part}
				if i == 0 {
					l.key = r.Keys
				}
				h.lines = append(h.lines, l)
			}
		}
	}
}

// said reports whether every command row r is about is listed already, so
// that r would only say it again.
func said(r commands.KeyRow, shown map[string]bool) bool {
	for _, id := range r.IDs {
		if !shown[id] {
			return false
		}
	}
	return len(r.IDs) > 0
}

func (h *helpModal) draw(m *Model, s Surface) *caret {
	bg := m.st.panel
	// the filter line on the first row, the list below it
	fl := s.Sub(Rect{1, 0, s.W() - 3, 1})
	fl.Fill(m.st.raised)
	fl.Put(1, 0, "⌕", m.st.raised.WithFg(m.st.accent.Fg))
	var cur *caret
	h.filter.placeholder = "type what to do, or a table, a connection, a script…"
	if cx, cy, ok := h.filter.Draw(fl.Sub(Rect{3, 0, max(fl.W()-4, 1), 1}), m.st, m.st.raised, [2]int{}, true); ok {
		cur = &caret{cx, cy}
	}
	body := s.Sub(Rect{1, 1, s.W() - 3, s.H() - 2})
	h.view = body.Rect()
	h.layout(body.W())
	if len(h.lines) == 0 {
		body.Put(2, 0, "nothing matches — Esc clears what you typed", onBg(m.st.muted, bg))
	}
	h.top = max(0, min(h.top, len(h.lines)-body.H()))
	for y := 0; y < body.H() && h.top+y < len(h.lines); y++ {
		l := h.lines[h.top+y]
		switch {
		case l.item > 0:
			h.drawItem(m, body.Sub(Rect{0, y, body.W(), 1}), l.item-1)
		case l.head != "":
			body.Put(0, y, l.head, onBg(m.st.accent, bg).Bold())
		default:
			body.Put(2, y, truncate(l.key, keyColW-1), onBg(m.st.titleFocus, bg))
			body.Put(keyColW+2, y, l.what, onBg(m.st.base, bg))
		}
	}
	if len(h.lines) > body.H() {
		drawVBar(s.Sub(Rect{s.W() - 1, 1, 1, s.H() - 2}), m.st, h.top, body.H(), len(h.lines))
	}
	hint := "type to find · ↑↓ PgUp PgDn scroll · Esc closes"
	if len(h.found) > 0 {
		hint = "↑↓ choose · Enter runs it · Esc clears"
	}
	s.PutRight(s.W()-1, s.H()-1, hint, onBg(m.st.muted, bg))
	return cur
}

// drawItem draws found[i]: its name, then what it is (or why it cannot run
// now) and its key at the right, each in a column of its own. The name gives
// way to neither: both are short.
func (h *helpModal) drawItem(m *Model, row Surface, i int) {
	it := h.found[i]
	st := m.st.panel.WithFg(m.st.base.Fg)
	if i == h.cur {
		st = m.st.sel
	}
	row.Fill(st)
	dim := st.WithFg(m.st.muted.Fg)
	name := st
	note := it.kind
	if it.why != "" {
		name, note = dim, it.why
	}
	const keyW = 8
	row.PutRight(row.W()-1, 0, it.key, st.WithFg(m.st.titleFocus.Fg))
	row.PutRight(row.W()-1-keyW, 0, note, dim)
	row.Put(2, 0, truncate(it.name, row.W()-keyW-width(note)-5), name)
}

// move lights another of the found, and keeps it in view. The list goes
// back to its top with the first, and on past the last to the keys below.
func (h *helpModal) move(d int) {
	h.cur = max(0, min(h.cur+d, len(h.found)-1))
	if h.cur < h.top {
		h.top = h.cur
	} else if h.cur >= h.top+h.view.H {
		h.top = h.cur - h.view.H + 1
	}
}

// pickItem does found[i] and closes the dialog — first, since a command may
// be a key pressed in a pane, or open a dialog of its own. One that cannot
// run now says why, and the dialog stays.
func (h *helpModal) pickItem(m *Model, i int) (tea.Cmd, bool) {
	it := h.found[i]
	if it.why != "" {
		m.setStatus(it.name + ": " + it.why)
		return nil, false
	}
	m.modal = nil
	return it.act(m), true
}

func (h *helpModal) key(m *Model, k tea.KeyPressMsg) (tea.Cmd, bool) {
	page := max(h.view.H-1, 1)
	by := map[string]int{"up": -1, "down": 1, "ctrl+p": -1, "ctrl+n": 1, "pgup": -page, "pgdown": page}[k.String()]
	switch {
	case by != 0 && len(h.found) > 0:
		if by > 0 && h.cur == len(h.found)-1 {
			h.top += by // the keys below them
			return nil, false
		}
		h.move(by)
		return nil, false
	case by != 0:
		h.top = max(h.top+by, 0) // clamped by the next draw
		return nil, false
	}
	switch k.String() {
	case "esc":
		if h.filter.Text() != "" {
			h.filter.SetText("")
			h.find()
			return nil, false
		}
		return nil, true
	case "f1":
		return nil, true
	case "enter":
		if len(h.found) > 0 {
			return h.pickItem(m, h.cur)
		}
		return nil, h.query() == ""
	case "home":
		h.top, h.cur = 0, 0
		return nil, false
	case "end":
		h.top = len(h.lines)
		return nil, false
	}
	before := h.filter.Text()
	h.filter.HandleKey(k)
	if h.filter.Text() != before {
		h.find()
	}
	return nil, false
}

// paste puts pasted text in the filter.
func (h *helpModal) paste(m *Model, s string) {
	h.filter.Insert(strings.TrimSpace(strings.ReplaceAll(s, "\n", " ")))
	h.find()
}

// itemAt is the index in found of the row at (x, y), or -1.
func (h *helpModal) itemAt(x, y int) int {
	if i := h.top + y - h.view.Y; h.view.Contains(x, y) && i < len(h.lines) {
		return h.lines[i].item - 1
	}
	return -1
}

func (h *helpModal) click(m *Model, x, y, clicks int, shift bool) (tea.Cmd, bool) {
	if i := h.itemAt(x, y); i >= 0 {
		h.cur = i
		return h.pickItem(m, i)
	}
	return nil, m.modalClose().Contains(x, y)
}

func (h *helpModal) hover(m *Model, x, y int) {
	if i := h.itemAt(x, y); i >= 0 {
		h.cur = i
	}
}

func (h *helpModal) wheel(m *Model, x, y, dy int) { h.top = max(h.top+dy, 0) }
