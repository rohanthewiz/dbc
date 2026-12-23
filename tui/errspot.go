package tui

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// The mark in the editor where a failed statement went wrong (N-370). Where
// that is, is the workspace's (workspace/errspot.go); here it is looked up in
// the buffer and drawn, and the note over the results leads to it:
//
//	╭─ Query ─────────────────────────────╮
//	│ 1  SELECT 1;                        │
//	▎ 2  SELECT nope FROM pets;           │   ▎ and 2 red, nope red, underlined
//	╰────╌╌╌╌╌╌╌╌─────────────────────────╯
//	│ ✖ statement 2/2 failed …   → line 2 · ✕ │   a click, or F8, puts the caret there
//
// It lasts as long as the note does, but not on a statement that was edited.

// errMark is a failure's place in the buffer, as byte offsets into it. exact is
// false when it is the statement as a whole.
type errMark struct {
	from, to, caret int
	exact           bool
}

// errorMark is the last failure's place in the editor's text as it is now, if
// it has one there.
func (m *Model) errorMark() (errMark, bool) {
	f := m.ws.Failure()
	if f == nil || f.Spot == nil {
		return errMark{}, false
	}
	at, ok := f.Spot.Find(m.editor.Text(), m.editor.Stmts(m.ws.Dialect()))
	if !ok {
		return errMark{}, false
	}
	s := f.Spot
	return errMark{at + s.From, at + s.To, at + s.Caret, s.Exact}, true
}

// errorLine is what the note says to go there: "→ line 2".
func (m *Model) errorLine(e errMark) string {
	return "→ line " + strconv.Itoa(m.editor.posAt(e.caret).row+1)
}

// gotoError puts the caret at the last failure's place, and the focus in the
// editor, and says again what is wrong there. Without one it says why.
func (m *Model) gotoError() tea.Cmd {
	e, ok := m.errorMark()
	if !ok {
		if f := m.ws.Failure(); f != nil && f.Spot != nil {
			m.tell(logWarn, "the statement that failed has changed", "the statement that failed is not in the editor as it was run")
		} else {
			m.tell(logInfo, "no error to go to", "no failed statement to go to")
		}
		return nil
	}
	m.focus = focusEditor
	m.editor.selectSpan(e.caret, e.caret)
	m.drag.follow = true
	m.setStatus("line " + strconv.Itoa(m.editor.cur.row+1) + ": " + strings.Join(strings.Fields(m.ws.Failure().Text), " "))
	return nil
}
