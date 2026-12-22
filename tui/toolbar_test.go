package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// Where the words do not all fit, Run, Stop, Copy and Ask keep theirs, and
// the rest are in ⋯ More, in words: no width is a row of bare glyphs until
// not even four words fit (N-359).
func TestToolbarFitsItsWidth(t *testing.T) {
	m := newTestModel(t)
	for _, c := range []struct {
		w          int
		has, hasnt []string
	}{
		{180, []string{"▶ Run ^R", "◈ Explain ^X", "⧉ Copy ▾", "▦ Tables ^T", "✦ Assistant ^A"}, []string{"More"}},
		{120, []string{"▶ Run ", "◈ Explain ", "⌕ History", "✦ Ask"}, []string{"^R", "More"}},
		{100, []string{"▶ Run ", "■ Stop", "⧉ Copy", "✦ Ask", "⋯ More"}, []string{"Explain", "◈", "⌕"}},
		{80, []string{"▶ Run ", "■ Stop", "⧉ Copy", "✦ Ask", "⋯ More"}, []string{"◈"}},
		{50, []string{"▶", "■", "⧉", "✦", "⋯"}, []string{"Run", "◈"}},
	} {
		drive(t, m, tea.WindowSizeMsg{Width: c.w, Height: 30})
		bar := frame(m).Line(0)
		for _, s := range c.has {
			if !strings.Contains(bar, s) {
				t.Errorf("at %d columns the bar lacks %q: %s", c.w, s, bar)
			}
		}
		for _, s := range c.hasnt {
			if strings.Contains(bar, s) {
				t.Errorf("at %d columns the bar has %q: %s", c.w, s, bar)
			}
		}
		if !strings.Contains(bar, "demo-sqlite ▾") {
			t.Errorf("at %d columns the connection is cut: %s", c.w, bar)
		}
		for i, b := range m.lay.buttons {
			if i > 0 && b.r.X < m.lay.buttons[i-1].r.X+m.lay.buttons[i-1].r.W {
				t.Errorf("at %d columns %q overlaps the button before it", c.w, b.label)
			}
		}
	}
}

// ⋯ More has what the bar had no room for, and its rows do what the buttons
// did.
func TestToolbarMore(t *testing.T) {
	m := newTestModel(t)
	drive(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	x, y := findText(t, frame(m), "⋯ More")
	click(t, m, x, y)
	f := frame(m)
	for _, s := range []string{"Explain", "^X", "Export", "History", "Scripts", "Tables", "Every command and key"} {
		if !strings.Contains(f.Text(), s) {
			t.Errorf("the menu lacks %q:\n%s", s, f.Text())
		}
	}
	for _, it := range m.menu.items {
		if strings.Contains(it.label, "Export") && it.why != "no result yet" {
			t.Errorf("Export with no result: %q", it.why)
		}
	}
	x, y = findText(t, f, "ƒ Scripts")
	click(t, m, x, y)
	if _, ok := m.modal.(*scriptsModal); !ok {
		t.Errorf("More, Scripts opened %T", m.modal)
	}
}

// The status bar names the button the mouse is on: what it does and its key,
// or why it does not now.
func TestHoverNamesTheButton(t *testing.T) {
	m := newTestModel(t)
	over := func(w int, label string) string {
		drive(t, m, tea.WindowSizeMsg{Width: w, Height: 30})
		x, y := findText(t, frame(m), label)
		drive(t, m, tea.MouseMotionMsg{X: x, Y: y})
		return frame(m).Line(29)
	}
	for _, c := range []struct {
		w           int
		label, want string
	}{
		{100, "▶ Run", "Run the statement  ^R"},
		{100, "■ Stop", "Stop what is running — nothing is running"},
		{100, "⧉ Copy", "Copy the result as… — no result yet"},
		{100, "⋯ More", "Explain, export, history, scripts, tables, and every other command"},
		{120, "▦ Tables", "List the tables and views as a result  ^T"},
		{50, "✦", "Assistant  ^A"},
	} {
		if got := over(c.w, c.label); !strings.Contains(got, c.want) {
			t.Errorf("over %s at %d columns the status bar says %q, want %q", c.label, c.w, got, c.want)
		}
	}
	drive(t, m, tea.MouseMotionMsg{X: 40, Y: 10})
	if got := frame(m).Line(29); strings.Contains(got, "Assistant  ^A") {
		t.Errorf("the mouse has left the button, and it is still named: %q", got)
	}
}
