package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// A menu taller than the screen scrolls: every row can be seen, and picked with
// the mouse where it is drawn, by the keys, the wheel or both.
func TestTallMenuScrolls(t *testing.T) {
	m := newTestModel(t)
	resize(t, m, 80, 24)
	key(t, m, "ctrl+r")
	m.focus = focusGrid
	open := func() {
		t.Helper()
		m.menu = nil
		key(t, m, "c")
		if len(m.menu.items) <= 22 {
			t.Fatalf("a menu of %d rows is not a tall one", len(m.menu.items))
		}
	}
	onScreen := func(label string) bool { return strings.Contains(frame(m).Text(), label) }

	open()
	if !onScreen("▼ ") || onScreen("▲ ") || onScreen("Export to file") {
		t.Fatalf("at its top:\n%s", frame(m).Text())
	}
	// every row by the keys, each on the screen when the cursor is on it
	seen := 0
	for first := m.menu.cur; ; seen++ {
		if at := m.menu.items[m.menu.cur].label; !onScreen(at) {
			t.Errorf("%q has the cursor and is not on screen:\n%s", at, frame(m).Text())
		}
		if key(t, m, "down"); m.menu.cur == first {
			break
		}
	}
	if seen < 20 {
		t.Errorf("the keys went over %d rows", seen+1)
	}
	if frame(m); m.menu.top != 0 {
		t.Errorf("back at the first row, the top is %d", m.menu.top)
	}

	// by the wheel to the end, and a click on a row down there
	for range 20 {
		drive(t, m, tea.MouseWheelMsg{X: m.menu.rect.X + 3, Y: m.menu.rect.Y + 3, Button: tea.MouseWheelDown}, nil)
		frame(m)
	}
	if !onScreen("▲ ") || onScreen("▼ ") {
		t.Errorf("at its end:\n%s", frame(m).Text())
	}
	x, y := findText(t, frame(m), "Export to file")
	click(t, m, x, y)
	if m.menu != nil || m.modal == nil {
		t.Errorf("a click on Export to file: menu %v, modal %T", m.menu, m.modal)
	}

	// one that fits is as it was
	m.modal = nil
	resize(t, m, 120, 60)
	open()
	if onScreen("▼ ") || m.menu.top != 0 {
		t.Errorf("one that fits scrolls:\n%s", frame(m).Text())
	}
}
