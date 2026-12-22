package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/commands"
	"github.com/rohanthewiz/dbc/workspace"
)

// The ways to start, in the results pane while nothing has ever been run
// (workspace/firstrun.go, N-361):
//
//	╭─ Results ───────────────────────────────────────────────────╮
//	│ Nothing has been run yet. A few ways to start:              │
//	│                                                             │
//	│   Run a sample query    on the demo's cats table            │ ◄ cursor
//	│   Add a connection…     PostgreSQL, MySQL, SQLite or bytdb  │
//	│   Postgres in Docker…   a database of your own, started …   │
//	│                                                             │
//	│ click one, or Tab here and Enter · or type SQL and Ctrl+R   │
//	╰─────────────────────────────────────────────────────────────╯
//
// A click does one, or ↑ ↓ and Enter with the pane focused, as in the lists.

// starters are what the pane offers now; none while it has anything else to
// show. It is asked each frame, so it goes as soon as something is run.
func (m *Model) starters() []workspace.Starter {
	if m.grid.res != nil && len(m.grid.res.Columns) > 0 {
		return nil
	}
	return m.ws.Starters(commands.TUI)
}

// drawStarters draws them on s, and reports whether it did. A pane too short
// for them keeps its one line.
func (m *Model) drawStarters(s Surface) bool {
	st := m.starters()
	if len(st) == 0 || s.H() < len(st)+1 || s.W() < 30 {
		return false
	}
	s.Fill(m.st.base)
	m.startCur = max(0, min(m.startCur, len(st)-1))
	gap := 0 // blank lines round the rows, where there is the height
	if s.H() >= len(st)+4 {
		gap = 1
	}
	s.Put(1, 0, truncate(workspace.StartersHead, s.W()-2), m.st.base)
	labels := 0
	for _, it := range st {
		labels = max(labels, width(it.Label))
	}
	org := s.Rect()
	for i, it := range st {
		y := 1 + gap + i
		row := s.Sub(Rect{0, y, s.W(), 1})
		bg := m.st.base
		if i == m.startCur && m.focus == focusGrid {
			bg = m.st.sel
			row.Fill(bg)
		}
		row.Put(3, 0, it.Label, bg.WithFg(m.st.accent.Fg))
		if x := 3 + labels + 3; row.W()-x > 8 {
			row.Put(x, 0, truncate(it.Note, row.W()-x-1), bg.WithFg(m.st.muted.Fg))
		}
		m.lay.starts = append(m.lay.starts, Rect{org.X, org.Y + y, org.W, 1})
	}
	if y := 1 + 2*gap + len(st); y < s.H() {
		hint := "click one, or type SQL above and " + commands.Key(commands.TUI, "run") + " runs it"
		if m.focus == focusGrid {
			hint = "↑ ↓ and Enter pick one · or type SQL above and " + commands.Key(commands.TUI, "run") + " runs it"
		}
		s.Put(1, y, truncate(hint, s.W()-2), m.st.muted)
	}
	return true
}

// starterAt is the row at (x, y), or -1.
func (m *Model) starterAt(x, y int) int {
	for i, r := range m.lay.starts {
		if r.Contains(x, y) {
			return i
		}
	}
	return -1
}

// starterKey is a key in the results pane while it offers them. The others
// are the grid's, which has nothing to do them to and says so.
func (m *Model) starterKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
	if len(m.lay.starts) == 0 {
		return nil, false
	}
	switch k.String() {
	case "up", "k":
		m.startCur = max(m.startCur-1, 0)
	case "down", "j":
		m.startCur = min(m.startCur+1, len(m.lay.starts)-1)
	case "enter":
		return m.giveStarter(m.startCur), true
	default:
		return nil, false
	}
	return nil, true
}

// giveStarter does row i.
func (m *Model) giveStarter(i int) tea.Cmd {
	st := m.starters()
	if i < 0 || i >= len(st) {
		return nil
	}
	m.startCur = i
	switch id := st[i].ID; id {
	case workspace.SampleID:
		// into the editor first, where it can be changed and run again;
		// after what is there, if anything is
		if t := strings.TrimSpace(m.editor.Text()); t == "" || t == workspace.SampleSQL {
			m.editor.SetText(workspace.SampleSQL)
		} else {
			m.appendSQL(workspace.SampleSQL)
		}
		return m.runEditor(false, "")
	case "docker":
		r := m.lay.starts[i]
		return m.pgDockerList(r.X+3, r.Y+1)
	default:
		c, ok := commands.Get(commands.TUI, id)
		if !ok {
			return nil
		}
		return m.perform(c)
	}
}
