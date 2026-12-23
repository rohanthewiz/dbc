package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// Where a statement went wrong is marked in the editor, and the note's
// "→ line 3" and F8 put the caret there (N-370).
func TestErrorInTheEditor(t *testing.T) {
	for _, size := range [][2]int{{140, 45}, {100, 30}, {80, 24}} {
		m := newTestModel(t)
		drive(t, m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m.focus = focusEditor
		const text = "SELECT 1;\nSELECT 'nope',\n  nope FROM cats;\nSELECT 2;"
		m.editor.SetText(text)
		drive(t, m, nil, m.runAll())
		c := frame(m)
		v := m.editor.view
		red := func(row, col int) bool {
			st := c.StyleAt(v.X+col, v.Y+row)
			return st.Fg == m.st.err.Fg && st.Attr&AttrUnderline != 0
		}
		if !red(2, 2) || !red(2, 5) || red(2, 6) || red(1, 8) || red(1, 1) {
			t.Errorf("%v: the mark is not on nope:\n%s", size, c.Text())
		}
		if g := c.StyleAt(v.X-2, v.Y+2); g.Fg != m.st.err.Fg {
			t.Errorf("%v: line 3's number is not red", size)
		}
		if g := c.StyleAt(v.X-2, v.Y+1); g.Fg == m.st.err.Fg {
			t.Errorf("%v: line 2's number is red", size)
		}

		// a click on the note, then F8 from the grid
		x, y := findText(t, c, "→ line 3")
		if l := c.Line(y); !strings.Contains(l, "✕") {
			t.Errorf("%v: the note reads %q", size, l)
		}
		if l := c.Line(y) + c.Line(y+1); !strings.Contains(l, "column: nope") {
			t.Errorf("%v: the controls leave the error no room: %q", size, l)
		}
		click(t, m, x+2, y)
		at := strings.LastIndex(text, "nope")
		if m.focus != focusEditor || m.editor.Caret() != at {
			t.Errorf("%v: after the click the caret is at %d, want %d", size, m.editor.Caret(), at)
		}
		m.focus = focusGrid
		m.editor.cur = pos{}
		key(t, m, "f8")
		if m.focus != focusEditor || m.editor.Caret() != at {
			t.Errorf("%v: after F8 the caret is at %d, want %d", size, m.editor.Caret(), at)
		}

		// an edit elsewhere takes the mark along; one in the statement ends it
		m.editor.cur = pos{}
		typeText(t, m, "\n")
		if m.editor.err = nil; !strings.Contains(frame(m).Text(), "→ line 4") {
			t.Errorf("%v: a line put in above: %s", size, frame(m).Text())
		}
		key(t, m, "f8")
		typeText(t, m, "x")
		c = frame(m)
		if strings.Contains(c.Text(), "→ line") || m.editor.err != nil || !strings.Contains(c.Text(), "✖ ") {
			t.Errorf("%v: the statement was edited:\n%s", size, c.Text())
		}
		key(t, m, "f8")
		if !strings.Contains(m.status, "has changed") {
			t.Errorf("%v: F8 then says %q", size, m.status)
		}

		// an error of no place marks the statement's lines, and nothing in them
		m.editor.SetText("-- twice\nSELECT nope,\nnope FROM cats") // three rows, which 80×24 has
		m.editor.cur = pos{}
		drive(t, m, nil, m.runQuery())
		c, v = frame(m), m.editor.view
		if red(1, 7) || red(2, 0) || c.StyleAt(v.X-2, v.Y+1).Fg != m.st.err.Fg || c.StyleAt(v.X-2, v.Y+2).Fg != m.st.err.Fg || c.StyleAt(v.X-2, v.Y).Fg == m.st.err.Fg {
			t.Errorf("%v: the whole statement:\n%s", size, c.Text())
		}
		runSQL(t, m, "SELECT 1")
		if frame(m); m.editor.err != nil {
			t.Errorf("%v: the mark outlived a good run", size)
		}
	}
}
