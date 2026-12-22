package tui

import (
	"github.com/rohanthewiz/dbc/config"
)

// A connection's label and colour (config.Care), drawn. A production
// database looks different from a scratch one wherever it shows:
//
//	╭ Connections ───────────╮╭━ Query 1 ━ Query 2 ━ + ━━━━━━ prod ━╮
//	│● ProdDr  prod  postgres││ 1 DELETE FROM orders                │
//	│  lite          sqlite  ││                                     │
//	   └ the name in the         └ the editor's top border, heavy and in
//	     colour, the label         the colour while the tab is on it, with
//	     as a chip                 the label at its end
//
// and in the status bar, whose name and chip stay when the editor is too
// narrow for its own. The label is written out in each of those places, so
// the colour is never the only thing that says it (NO_COLOR, a terminal of
// 16 colours, a reader who cannot tell red from green).

// careHues maps a colour's name to its hue among the tab groups'
// (groupHues), which has the six for a dark background and for a light one.
var careHues = map[string]int{"blue": 0, "green": 1, "yellow": 2, "red": 3, "purple": 4, "teal": 5}

// hue is one of the six hues under the palette in use. Read at paint time,
// never cached, so a cats theme change restyles what wears it.
func (m *Model) hue(i int) Color {
	set := 0
	if lightBg(m.st.pal.Bg) {
		set = 1
	}
	return hex(groupHues[set][i])
}

// careColor is a connection's colour under the palette in use; ok is false
// when it has none.
func (m *Model) careColor(c config.Care) (col Color, ok bool) {
	h, ok := careHues[c.Color]
	if !ok {
		return col, false
	}
	return m.hue(h), true
}

// tabCare is the label and colour of the connection tab i is on, or is
// connecting to for the first time; none for a tab on nothing.
func (m *Model) tabCare(i int) config.Care {
	if i < 0 || i >= len(m.tabs) {
		return config.Care{}
	}
	conn, _ := m.tabTarget(i)
	if conn == "" {
		return config.Care{}
	}
	return m.cfg.CareFor(conn)
}

// careChip is the label as a chip: filled with the connection's colour, in
// the background's as text (what the six hues are picked to carry), or a
// plain button-coloured one when it has no colour. "" for no label.
func (m *Model) careChip(c config.Care) (string, Style) {
	if c.Label == "" {
		return "", Style{}
	}
	st := m.st.button
	if col, ok := m.careColor(c); ok {
		st = Style{Fg: m.st.base.Bg, Bg: col}.Bold()
	}
	return " " + c.Label + " ", st
}

// careBorder is the editor's top border as the connection wants it: a heavy
// line in its colour, or the pane's own when it has none. The sides and the
// bottom keep the focus cue.
func (m *Model) careBorder() (string, Style) {
	st := onBg(m.st.border, m.st.base)
	if m.focus == focusEditor {
		st = onBg(m.st.borderFocus, m.st.base)
	}
	if col, ok := m.careColor(m.tabCare(m.curTab)); ok {
		return "━", st.WithFg(col)
	}
	return "─", st
}

// careEnd is the label's chip for the end of the editor's top border, and
// the cells it takes from the row, a border cell before it included; 0 with
// no label, or in a pane too narrow to give them up (the status bar has the
// label then).
func (m *Model) careEnd() (text string, st Style, w int) {
	text, st = m.careChip(m.tabCare(m.curTab))
	if w = width(text) + 1; text == "" || m.lay.editor.W < 3*w {
		return "", st, 0
	}
	return text, st, w
}

// drawCareLine draws the connection's line over the editor: the pane's top
// border again, around the title drawn in it, and the label at its end.
// drawTabs, which comes after, draws its strip on the same border.
func (m *Model) drawCareLine(c *Canvas) {
	r := m.lay.editor
	if r.W < 4 {
		return
	}
	line, st := m.careBorder()
	text, chipSt, w := m.careEnd()
	if line == "─" && w == 0 {
		return // nothing marks this connection
	}
	s := c.Sub(Rect{r.X, r.Y, r.W, 1})
	s.Put(0, 0, "╭", st)
	s.Put(r.W-1, 0, "╮", st)
	from := 1
	if t := m.paneTitle(w); t != "" {
		from = 2 + width(t) + 2 // Box draws " title " from x = 2
		s.Put(1, 0, line, st)
	}
	for x := from; x < r.W-1; x++ {
		s.Put(x, 0, line, st)
	}
	if w > 0 {
		s.Put(r.W-1-w, 0, text, chipSt)
	}
}

// paneTitle is the editor's title cut to leave the end cells of its border
// free.
func (m *Model) paneTitle(end int) string {
	t := m.editorTitle()
	if end == 0 {
		return t
	}
	return truncate(t, max(0, m.lay.editor.W-6-end))
}
