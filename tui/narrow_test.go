package tui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/userdata"
)

func resize(t *testing.T, m *Model, w, h int) *Canvas {
	t.Helper()
	drive(t, m, tea.WindowSizeMsg{Width: w, Height: h})
	return frame(m)
}

// Below 100 columns the sidebar starts folded, and what the user chooses
// there is theirs for the next narrow window, whatever they chose in a wide
// one (N-374).
func TestNarrowSidebar(t *testing.T) {
	m := newTestModel(t)
	resize(t, m, 120, 40)
	if m.lay.conns.Empty() {
		t.Fatal("no sidebar at 120 columns")
	}
	m.focus = focusTables
	resize(t, m, 99, 30)
	if !m.lay.conns.Empty() || m.lay.editor.W != 99 {
		t.Fatalf("at 99 columns: connections %v, editor %d wide", m.lay.conns, m.lay.editor.W)
	}
	if m.focus != focusEditor {
		t.Errorf("the keyboard stayed on %v, which folded away", m.focus)
	}
	key(t, m, "ctrl+b")
	f := frame(m)
	if m.lay.conns.Empty() || !strings.Contains(f.Text(), "Connections") {
		t.Fatalf("^B did not bring the sidebar back at 99 columns:\n%s", f.Text())
	}
	// wide: still as it was there, and folding it there leaves this choice
	resize(t, m, 120, 40)
	key(t, m, "ctrl+b")
	frame(m)
	if !m.lay.conns.Empty() {
		t.Error("^B did not fold it at 120 columns")
	}
	resize(t, m, 80, 24)
	if m.lay.conns.Empty() {
		t.Error("folding it at 120 columns folded it at 80 too")
	}

	// both choices last to the next run
	path := filepath.Join(t.TempDir(), "tui-layout.json")
	m.layoutFile = path
	m.saveLayout()
	m2 := newTestModel(t)
	m2.restoreLayout(userdata.LoadLayout(path))
	for w, shown := range map[int]bool{80: true, 120: false} {
		if resize(t, m2, w, 30); m2.lay.conns.Empty() == shown {
			t.Errorf("after a restart, at %d columns, the sidebar shows: %v, want %v", w, !shown, shown)
		}
	}
}

// ^L reaches the connections in a narrow window. Where not even the
// sidebar's narrowest fits, it says so, and the keyboard stays on a pane
// that is drawn.
func TestNarrowConnections(t *testing.T) {
	m := newTestModel(t)
	resize(t, m, 60, 24)
	key(t, m, "ctrl+l")
	frame(m)
	if m.lay.conns.Empty() || m.focus != focusConns {
		t.Errorf("^L at 60 columns: connections %v, focus %v", m.lay.conns, m.focus)
	}
	m = newTestModel(t)
	resize(t, m, sidebarWidth-1, 24)
	key(t, m, "ctrl+l")
	frame(m)
	if !m.lay.conns.Empty() || m.focus != focusEditor || !strings.Contains(logText(m), "too narrow for the sidebar") {
		t.Errorf("^L at %d columns: connections %v, focus %v, log:\n%s", sidebarWidth-1, m.lay.conns, m.focus, logText(m))
	}
}

// Below 100 columns the assistant and the work column take turns: the one
// with the keyboard has the whole place, and a run or a tab switch brings
// the work forward. From 100 columns up they are side by side.
func TestNarrowAssistant(t *testing.T) {
	fakeAssistant(t, nil)
	m := newTestModel(t)
	resize(t, m, 80, 24)
	inFront := func(what string, want bool) {
		t.Helper()
		f := frame(m)
		if got := !m.lay.chat.Empty(); got != want || m.lay.editor.Empty() != want {
			t.Fatalf("%s: assistant %v, editor %v:\n%s", what, m.lay.chat, m.lay.editor, f.Text())
		}
		if want && m.lay.chat.W != 80 {
			t.Errorf("%s: the assistant is %d columns wide", what, m.lay.chat.W)
		}
	}
	inFront("at first", false)
	key(t, m, "ctrl+a")
	inFront("^A", true)
	key(t, m, "ctrl+a")
	inFront("^A again", false)
	if !m.chat.open {
		t.Error("going back to the editor closed the assistant")
	}

	// a click on ✦ asks to see it when it is behind, and closes it in front
	ask := func() {
		x, y := findText(t, frame(m), "✦ Ask")
		click(t, m, x, y)
	}
	ask()
	inFront("a click on ✦ Ask", true)
	ask()
	inFront("a second click", false)
	if m.chat.open {
		t.Error("the second click did not close it")
	}

	// what acts on the editor shows it
	key(t, m, "ctrl+a")
	inFront("^A", true)
	m.editor.SetText("SELECT 41 + 1 AS n")
	key(t, m, "ctrl+r")
	inFront("^R", false)
	if f := frame(m).Text(); !strings.Contains(f, "42") {
		t.Errorf("^R from the assistant shows no result:\n%s", f)
	}
	key(t, m, "ctrl+a")
	key(t, m, "alt+t")
	inFront("a new tab", false)
	key(t, m, "ctrl+a")
	key(t, m, "alt+1")
	inFront("another tab", false)

	// the sidebar is beside either
	key(t, m, "ctrl+a")
	key(t, m, "ctrl+b")
	key(t, m, "ctrl+l")
	frame(m)
	if m.lay.conns.Empty() || m.lay.chat.Empty() || m.lay.chat.X != m.lay.conns.W || !m.lay.editor.Empty() {
		t.Errorf("the sidebar beside the assistant: %v, %v, editor %v", m.lay.conns, m.lay.chat, m.lay.editor)
	}

	resize(t, m, 120, 40)
	if m.lay.chat.Empty() || m.lay.editor.Empty() {
		t.Errorf("at 120 columns: assistant %v, editor %v", m.lay.chat, m.lay.editor)
	}
}
