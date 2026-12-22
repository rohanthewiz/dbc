package tui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/config"
)

// markDemo labels the demo SQLite connection prod, in red.
func markDemo(cfg *config.Config) {
	for i := range cfg.Connections {
		if cfg.Connections[i].Name == cfg.DefaultConnection {
			cfg.Connections[i].Care = config.Care{Label: "prod", Color: "red"}
		}
	}
}

// A connection with a label and a colour wears them wherever it shows: its
// row, the line over the editor, its tabs, the status bar. The label is
// written out in each, so the mark survives a terminal without colour.
func TestCareIsDrawn(t *testing.T) {
	m := newTestModelCfg(t, markDemo)
	red := m.hue(3)
	on := m.ws.Active()
	if m.cfg.CareFor(on).Label != "prod" {
		t.Fatalf("the model is on %q, which is not marked", on)
	}
	check := func(when string) {
		t.Helper()
		c := frame(m)
		// the row: the name in red, the label beside it
		x, y := connRowAt(t, m, on)
		if row := c.Line(y); !strings.Contains(row, on+"  prod ") {
			t.Errorf("%s: the row reads %q", when, row)
		}
		if st := c.StyleAt(x, y); st.Fg != red {
			t.Errorf("%s: the row's name is %v, want %v", when, st.Fg, red)
		}
		// the line over the editor: heavy, red, the label at its end
		ed := m.lay.editor
		line := []rune(c.Line(ed.Y))[ed.X : ed.X+ed.W]
		if got := string(line); !strings.HasSuffix(got, "━━━ prod ━╮") || !strings.HasPrefix(got, "╭━ ") {
			t.Errorf("%s: the editor's top border is %q", when, got)
		}
		if st := c.StyleAt(ed.X+ed.W-2, ed.Y); st.Fg != red {
			t.Errorf("%s: the line is %v, want %v", when, st.Fg, red)
		}
		if st := c.StyleAt(ed.X+ed.W-4, ed.Y); st.Bg != red {
			t.Errorf("%s: the label's chip is on %v, want %v", when, st.Bg, red)
		}
		// the bottom border is the pane's own: the focus cue stays
		if got := c.StyleAt(ed.X, ed.Y+ed.H-1).Fg; got == red {
			t.Errorf("%s: the focus cue is gone from the pane's border", when)
		}
		if bar := c.Line(m.h - 1); !strings.Contains(bar, "● "+on+"  prod ") {
			t.Errorf("%s: the status bar reads %q", when, bar)
		}
	}
	check("one tab")
	drive(t, m, tea.KeyPressMsg{Code: 't', Mod: tea.ModAlt})
	if len(m.tabs) != 2 {
		t.Fatalf("%d tabs, want 2", len(m.tabs))
	}
	check("two tabs")
}

// A read-only connection says so in words on its row and in the status bar,
// and its form has the box, which Space ticks.
func TestReadOnlyIsDrawn(t *testing.T) {
	m := newTestModelCfg(t, markDemo)
	// marked once it is open: no file can mark a demo read-only, and one
	// opened so could not be seeded
	for i := range m.cfg.Connections {
		if cn := &m.cfg.Connections[i]; cn.Name == m.ws.Active() {
			cn.ReadOnly = true
		}
	}
	// beside a label the row has room for "ro" alone; without one, for all
	for label, want := range map[string]string{"prod": " prod  ro ", "": " sqlite · ro "} {
		for i := range m.cfg.Connections {
			if m.cfg.Connections[i].Name == m.ws.Active() {
				m.cfg.Connections[i].Label = label
			}
		}
		m.refreshConns()
		c := frame(m)
		_, y := connRowAt(t, m, m.ws.Active())
		if row := c.Line(y); !strings.Contains(row, want) {
			t.Errorf("labelled %q, the row reads %q, want %q in it", label, row, want)
		}
		if bar := c.Line(m.h - 1); !strings.Contains(bar, " read-only ") {
			t.Errorf("labelled %q, the status bar reads %q", label, bar)
		}
	}
	key(t, m, "ctrl+l")
	key(t, m, "a")
	cf := connFormOf(t, m)
	for i := 0; cf.focus != cfReadOnly; i++ {
		if i > 30 {
			t.Fatal("Tab never reaches the read-only box")
		}
		key(t, m, "tab")
	}
	key(t, m, "space")
	if !cf.form().ReadOnly || !strings.Contains(frame(m).Text(), "[✓] Read-only: refuse every write") {
		t.Errorf("the box is not ticked:\n%s", frame(m).Text())
	}
}

// Tabs say which connection they are on. In a connection's group the chip
// has the label for all of them; elsewhere each tab has its own. Tabs on
// an unmarked connection stay plain.
func TestCareOnTabs(t *testing.T) {
	m := groupedModel(t)
	marked := m.tabs[0]
	conn, _ := m.tabTarget(0)
	for i, cn := range m.cfg.Connections {
		if cn.Name == conn {
			m.cfg.Connections[i].Care = config.Care{Label: "prod", Color: "red"}
		}
	}
	red := m.hue(3)
	if s := stripLine(m); !strings.Contains(s, marked.title+" (prod)") || strings.Count(s, "(prod)") != 1 {
		t.Fatalf("the strip reads %q", s)
	}
	x, y := findText(t, frame(m), marked.title+" (prod)")
	if st := frame(m).StyleAt(x, y); st.Fg != red {
		t.Errorf("the tab is %v, want %v", st.Fg, red)
	}

	g := m.newGroup("grp", conn)
	if m.groupOf(marked) != g {
		t.Fatal("the tab did not join its connection's group")
	}
	s := stripLine(m)
	if !strings.Contains(s, "grp (prod)") || strings.Count(s, "(prod)") != 1 {
		t.Errorf("grouped, the strip reads %q", s)
	}
	if m.groupColor(g) != red {
		t.Error("the connection's group is not in its colour")
	}

	// red is claimed: no other group is drawn in it, whatever it was given
	other := m.newGroup("own", "")
	other.color = 3
	if m.groupColor(other) == red {
		t.Error("a group of the user's own is in the colour that marks production")
	}
}

// The form sets both, by keyboard and by mouse, on a short terminal too,
// where the rows scroll to the focus.
func TestCareForm(t *testing.T) {
	m := newTestModel(t)
	dir := t.TempDir()
	m.saved = config.OpenSaved(filepath.Join(dir, "connections.toml"))
	drive(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	key(t, m, "ctrl+l")
	key(t, m, "a")
	cf := connFormOf(t, m)
	typeText(t, m, "warehouse")
	click(t, m, cf.tlsR[4].X+1, cf.tlsR[4].Y) // verify-ca: every row there is
	for cf.focus != cfLabel {
		key(t, m, "tab")
	}
	typeText(t, m, "prod")
	key(t, m, "tab")
	if cf.focus != cfColor {
		t.Fatalf("after the label the focus is on %v, want the color", cf.focus)
	}
	key(t, m, "right")
	key(t, m, "right")
	key(t, m, "left")
	text := frame(m).Text()
	for _, want := range []string{"Label", " ● red ", "mark the connection's row", "✓ Save"} {
		if !strings.Contains(text, want) {
			t.Fatalf("no %q in the form:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Driver") {
		t.Errorf("the rows did not scroll to the focus:\n%s", text)
	}
	if got := cf.form().Care; got != (config.Care{Label: "prod", Color: "red"}) {
		t.Fatalf("the form says %+v", got)
	}
	last := cf.colorR[len(cf.colorR)-1]
	click(t, m, last.X+1, last.Y)
	if cf.color != "purple" {
		t.Errorf("a click on the last dot picked %q", cf.color)
	}
	// back at the top, the rows below the fold are not clickable
	for cf.focus != cfName {
		key(t, m, "tab")
	}
	frame(m)
	if r := cf.rects[cfAIRows]; r.W*r.H != 0 {
		t.Errorf("ai_rows is out of sight and still takes clicks at %+v", r)
	}
}
