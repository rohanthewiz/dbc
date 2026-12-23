package tui

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/workspace"
)

// What the columns of the result on screen are (N-367): workspace.Describe's
// answer, drawn in two places.
//
//	 PK int4 id │ ↗ owner_id │ name text     the header: the marks always, the
//	         42 │          7 │ Tom           type where there is room
//	 cols 1–3 of 3  · owner_id: int4, → owners.id     the strip, for the
//	                                                  cursor's column, always
//
// A line of types under the names would cost a row of every result, and a
// terminal has few, so a type shows only where it fits beside a name. The marks
// of the keys are short, and a column is made wide enough for them.

// describedMsg says that the schema read for a description has ended.
type describedMsg struct{}

// describe has the engine describe a result the grid has not been told of. Its
// types are there at once. The keys need the schema completion keeps, and
// where that is still to be read this returns the read, after which the result
// is described again. One that failed is not repeated (LoadCompletions
// remembers it), and says nothing here: completion reports it.
func (m *Model) describe() tea.Cmd {
	g := m.grid
	if g.res == nil || g.infoOf == g.res && (g.infoAll || m.describing) {
		return nil
	}
	g.info, g.infoAll = m.ws.Describe(g.res)
	g.infoOf = g.res
	for rc := range g.widths {
		if g.colInfo(rc).Marks() != "" {
			g.widths[rc] = max(g.widths[rc], min(g.headWidth(rc), maxColWidth))
		}
	}
	if g.infoAll || m.describing {
		return nil
	}
	m.describing = true
	ws := m.ws
	return func() tea.Msg {
		_ = ws.LoadCompletions(context.Background())
		return describedMsg{}
	}
}

// colInfo is what result column rc is.
func (g *grid) colInfo(rc int) workspace.ColInfo {
	if g.infoOf != g.res || rc < 0 || rc >= len(g.info) {
		return workspace.ColInfo{}
	}
	return g.info[rc]
}

// headWidth is the room column rc's name needs, with a sort's arrow and the
// marks of its keys.
func (g *grid) headWidth(rc int) int {
	w := width(g.res.Columns[rc]) + 2
	if m := g.colInfo(rc).Marks(); m != "" {
		w += width(m) + 1
	}
	return w
}

// beside is what goes in the room cells beside a column's name, a space
// before it: "PK int4", "PK" or "".
func (g *grid) beside(rc, room int) string {
	c := g.colInfo(rc)
	for _, s := range []string{strings.TrimSpace(c.Marks() + " " + c.Type), c.Marks()} {
		if s != "" && width(s) < room {
			return s
		}
	}
	return ""
}

// drawWhat says at x of the strip what the cursor's column is, and returns the
// end of it.
func (g *grid) drawWhat(strip Surface, x int, st styles) int {
	rc := g.resultCol(g.cur.col)
	w := g.colInfo(rc).Words()
	if w == "" || g.Rows() == 0 {
		return x
	}
	return strip.Put(x, 0, truncate("· "+g.res.Columns[rc]+": "+w, max(strip.W()-x-1, 0)), st.muted)
}

// refHere is the link of the cursor's value, when its column is a foreign key.
func (m *Model) refHere() (workspace.Link, bool) {
	g := m.grid
	if g.res == nil || g.cur.row >= g.Rows() || g.Cols() == 0 {
		return workspace.Link{}, false
	}
	return m.ws.LinkAt(g.res, g.order[g.cur.row], g.resultCol(g.cur.col))
}

// followRef is d, and the menu's row: the row that the cursor's value points
// to, in a result tab of its own.
func (m *Model) followRef() tea.Cmd {
	g := m.grid
	if g.res == nil || g.cur.row >= g.Rows() || g.Cols() == 0 {
		m.log(logWarn, noResult)
		return nil
	}
	return m.startRun(m.ws.Follow(g.res, g.order[g.cur.row], g.resultCol(g.cur.col)))
}
