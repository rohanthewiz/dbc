package tui

import (
	"errors"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/workspace"
)

// The note over the results grid (N-347, N-353), and the mark on a
// connection that would not open.
//
// What the note says, and when the grid under it is behind, is the
// workspace's (workspace/outcome.go), so dbc web says the same. Here it is
// drawn on the pane's first rows, which the grid gives up while the note is
// there, as it gives its last one to a find line:
//
//	╭─ Results · 3 rows · 1.2ms ─────────────────────────────────╮
//	│ ✖ query failed after 2ms: no such table: cat   → line 1 · previous result below · ✕ │
//	│ id │ name │ breed        ◄ drawn muted: not the last run's  │
//	│  1 │ Tom  │ tabby                                           │
//	╰────────────────────────────────────────────────────────────╯
//
//	│ ◌ query 3.2s                                      ■ Stop ^K │
//
// Esc in the grid, or the ✕, takes a failure down. → line 1 goes to where the
// statement went wrong (errspot.go).

// runNoteAfter is how long a run goes before the note says so. Most runs are
// over sooner, and a row that comes and goes with each would make the grid
// jump under the eye.
const runNoteAfter = 300 * time.Millisecond

// drawRunNote draws the note, when there is one, and returns what is left of
// s for the grid (or the plan) and whether the grid is behind the last run.
func (m *Model) drawRunNote(s Surface) (rest Surface, behind bool) {
	if s.H() < 3 || s.W() < 20 {
		return s, false
	}
	bar := m.st.raised
	var text, act, link string // link is the → line 1, left of act
	var ts, as Style
	if status, took, late, ok := m.ws.Pending(); ok {
		if took < runNoteAfter {
			return s, false
		}
		behind = late
		text, ts = "◌ "+status, bar.WithFg(m.st.warn.Fg)
		act, as = "■ Stop ^K", m.st.buttonStop
	} else if f := m.ws.Failure(); f != nil {
		behind = f.Behind
		// one paragraph: a Postgres error's DETAIL and HINT are lines
		text = strings.Join(strings.FieldsFunc(f.Line(), func(r rune) bool { return r == '\n' || r == '\r' }), " · ")
		if f.Stopped {
			text, ts = "■ "+text, bar.WithFg(m.st.warn.Fg)
		} else {
			text, ts = "✖ "+text, bar.WithFg(m.st.err.Fg)
		}
		act, as = "✕", bar.WithFg(m.st.muted.Fg)
		if e, ok := m.errorMark(); ok && s.W() >= 40 {
			link = m.errorLine(e)
		}
		// the words of the error come before the reminder: at 80 columns the
		// dimmed rows say it alone when there is a link too
		if behind && s.W() >= 60+5*width(link) && m.resTab == tabResults {
			act = "previous result below · ✕"
		}
		if link != "" {
			act = " · " + act
		}
	} else {
		return s, false
	}

	// the text wraps, to two or three rows where the pane can spare them: the
	// log has the whole of a longer one
	room := s.W() - width(link) - width(act) - 4
	lines, most := wrap(text, room), 1
	if s.H() >= 12 {
		most = 3
	} else if s.H() >= 8 {
		most = 2
	}
	if len(lines) > most {
		lines = append(lines[:most-1:most-1], truncate(strings.Join(lines[most-1:], ""), room))
	}
	box := s.Sub(Rect{0, 0, s.W(), len(lines)})
	box.Fill(bar)
	for y, ln := range lines {
		box.Put(1, y, ln, ts)
	}
	x := s.W() - width(act) - 1
	box.Put(x, 0, act, as)
	r := s.Rect()
	m.lay.noteAct = Rect{r.X + x, r.Y, width(act), 1}
	if link != "" {
		box.Put(x-width(link), 0, link, bar.WithFg(m.st.accent.Fg).Underline())
		m.lay.noteGo = Rect{r.X + x - width(link), r.Y, width(link), 1}
	}
	return s.Sub(Rect{0, len(lines), s.W(), s.H() - len(lines)}), behind
}

// dimBehind draws what is on s as background: rows that are not the last
// run's. The muted colour rather than the terminal's dim attribute, which
// some terminals ignore — except where colours may not show at all.
func (m *Model) dimBehind(s Surface) {
	s.Restyle(func(st Style) Style {
		if m.st.lowColor {
			return st.Dim()
		}
		return st.WithFg(m.st.muted.Fg)
	})
}

// runNoteClick is a click on the note's control: Stop while a run is going,
// else dismiss.
func (m *Model) runNoteClick() tea.Cmd {
	if m.ws.Busy() {
		return m.cancelRun()
	}
	m.dismissFailure()
	return nil
}

// dismissFailure takes the note down and reports whether there was one. The
// status bar goes back to describing the result, which the grid is again
// simply showing.
func (m *Model) dismissFailure() bool {
	if m.ws.Busy() || m.ws.Failure() == nil {
		return false
	}
	m.ws.DismissFailure()
	if r := m.ws.LastResult(); r != nil {
		m.setStatus(resultStatus(r, m.cfg.MaxRows, m.grid.Rows()))
	} else {
		m.setStatus("ready")
	}
	return true
}

// ---------------------------------------------------------------------------
// Connections that would not open
// ---------------------------------------------------------------------------

// markConnect keeps the ✖ on a connection's row in step with a connect that
// landed: set by one that failed, taken off by one that worked. aimAt takes
// it off too, as a new try starts, so the mark always means "the last try
// failed". A connect the user stopped is not a failure. Nor is a re-read's:
// the tab is still on that connection, and its ● says so.
//
// The mark is the connection's, not a tab's: it is in the one list every tab
// shares, and a server that refused one tab will refuse the next. One onto
// another of a server's databases ("pg/sales") marks the server's row.
//
// ws is the workspace that tried, which may be a background tab's.
func (m *Model) markConnect(ws *workspace.Workspace, ev *workspace.Connected) {
	if ev.Stale || errors.Is(ev.Err, db.ErrCanceled) {
		return
	}
	base := m.baseOf(ev.Name)
	if ev.Err == nil {
		delete(m.connFailed, base)
		return
	}
	if ws.Connected() && base == m.baseOf(ws.Active()) {
		return
	}
	if m.connFailed == nil {
		m.connFailed = map[string]bool{}
	}
	m.connFailed[base] = true
}
