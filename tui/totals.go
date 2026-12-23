package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/workspace"
)

// The totals of a range (N-365), in the strip under the rows where its size
// was: "12 cells · sum 1,204.50 · avg 100.38 · min 3.00 · max 240.00". They are
// the workspace's (workspace/totals.go).
//
// Any key or drag can change the range, or what is in it, so it is looked at
// once after each message (Model.gridCmds) rather than wherever that happens:
//
//	message ─► the range as it was? ─ yes ─► nothing to do
//	                               └─ no ──► a small one: added up here
//	                                     └─► a big one: off the loop, one at a
//	                                         time; its answer is a message, after
//	                                         which the range is looked at again
//
// so a drag over a million cells adds up some of the ranges on its way and then
// the last one, however fast it goes.

// asyncTotals is the most cells added up on the event loop: a few ms.
const asyncTotals = 100_000

// rangeKey is a range and what is in it.
type rangeKey struct {
	res            *model.Result
	arranged       int
	r0, c0, r1, c1 int
}

// gridTotals are the words for one range, nil when it has nothing to add up.
type gridTotals struct {
	of    rangeKey
	parts []string
}

// totalsMsg is the answer for a big range.
type totalsMsg struct {
	g      *grid
	totals gridTotals
}

func (g *grid) rangeKey() rangeKey {
	k := rangeKey{res: g.res, arranged: g.arranged}
	k.r0, k.c0, k.r1, k.c1 = g.bounds()
	return k
}

// addUp brings the totals up to the range, or returns the command that will.
func (g *grid) addUp() tea.Cmd {
	if !g.sel || g.res == nil {
		g.totals = gridTotals{}
		return nil
	}
	k := g.rangeKey()
	if k == g.totals.of || g.adding || k.r1 >= len(g.order) || k.c1 >= len(g.cols) {
		return nil
	}
	rows, cols := g.order[k.r0:k.r1+1], slices.Clone(g.cols[k.c0:k.c1+1]) // a hide writes to cols
	if len(rows)*len(cols) <= asyncTotals {
		g.totals = gridTotals{k, workspace.TotalsOf(k.res, rows, cols).Parts()}
		return nil
	}
	g.adding = true
	return func() tea.Msg {
		return totalsMsg{g, gridTotals{k, workspace.TotalsOf(k.res, rows, cols).Parts()}}
	}
}

// added takes a big range's totals. They are shown only while it is still the
// range (drawRange).
func (g *grid) added(msg totalsMsg) {
	g.adding, g.totals = false, msg.totals
}

// drawRange says at x of the strip what is selected: the range's totals, as
// many of them as there is room for, or its size. It returns the end of it.
func (g *grid) drawRange(strip Surface, x int, st styles, size string) int {
	text := "· " + size
	if parts := g.totals.parts; parts != nil && g.totals.of == g.rangeKey() {
		for n := len(parts); n > 1; n-- {
			if t := "· " + strings.Join(parts[:n], " · "); x+width(t) < strip.W() {
				text = t
				break
			}
		}
	}
	return strip.Put(x, 0, text, st.accent)
}
