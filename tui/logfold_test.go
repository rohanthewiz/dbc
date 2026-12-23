package tui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/userdata"
)

// In a short window the log is one line, its newest message, and the grid has
// the rows (N-373).
func TestLogStartsFoldedWhenShort(t *testing.T) {
	m := newTestModel(t)
	resize(t, m, 120, 30)
	if m.lay.logR.Empty() || !m.lay.logLine.Empty() {
		t.Fatalf("at 30 rows: log %v, line %v", m.lay.logR, m.lay.logLine)
	}
	m.log(logOk, "the newest message")
	f := resize(t, m, 80, 24)
	if !m.lay.logR.Empty() || m.lay.logLine.H != 1 {
		t.Fatalf("at 24 rows: log %v, line %v", m.lay.logR, m.lay.logLine)
	}
	if got := f.Line(22); !strings.Contains(got, "▸ Log") || !strings.Contains(got, "the newest message") {
		t.Errorf("the line above the status bar: %q", got)
	}
	if m.lay.results.H < 12 {
		t.Errorf("the results have %d of 24 rows", m.lay.results.H)
	}
	m.log(logInfo, strings.Repeat("long ", 40))
	if got := frame(m).Line(22); width(got) > 80 || !strings.Contains(got, "…") {
		t.Errorf("a long message on the line: %q", got)
	}
	// Tab goes round the panes that are drawn
	for range focusOrder {
		key(t, m, "tab")
		frame(m)
		if m.focus == focusLog {
			t.Fatal("Tab stopped on a folded log")
		}
	}
}

// ⌥M, a click on the line and a click on ▾ open and fold it, and the choice
// is kept, a tall window's apart from a short one's.
func TestLogFolds(t *testing.T) {
	m := newTestModel(t)
	open := func(what string, want bool) {
		t.Helper()
		if frame(m); m.lay.logR.Empty() == want {
			t.Fatalf("%s: log %v, line %v", what, m.lay.logR, m.lay.logLine)
		}
	}
	resize(t, m, 80, 24)
	key(t, m, "alt+m")
	open("⌥M", true)
	m.focus = focusLog
	x, y := findText(t, frame(m), "▾ Log")
	click(t, m, x, y)
	open("a click on ▾", false)
	if m.focus != focusEditor {
		t.Errorf("the keyboard stayed on %v, which folded", m.focus)
	}
	x, y = findText(t, frame(m), "▸ Log")
	click(t, m, x+20, y)
	open("a click on the line", true)
	resize(t, m, 120, 40)
	key(t, m, "alt+m")
	open("⌥M in a tall window", false)
	resize(t, m, 80, 24)
	open("back in the short one", true)

	// under the zoomed results it is out of sight; asked for, it is back
	m.focus = focusGrid
	key(t, m, "z")
	open("zoomed results", false)
	key(t, m, "alt+m")
	open("⌥M under them", true)
	if m.resZoom {
		t.Error("the results still have the whole column")
	}

	path := filepath.Join(t.TempDir(), "tui-layout.json")
	m.layoutFile = path
	m.saveLayout()
	m = newTestModel(t)
	m.restoreLayout(userdata.LoadLayout(path))
	resize(t, m, 80, 24)
	open("after a restart, short", true)
	resize(t, m, 120, 40)
	open("after a restart, tall", false)
}

// An error opens a folded log by itself, until a run succeeds; not for good,
// and not over the grid's rows in a short window.
func TestErrorOpensTheLog(t *testing.T) {
	m := newTestModel(t)
	resize(t, m, 80, 24)
	run := func(sql string) string {
		m.editor.SetText(sql)
		key(t, m, "ctrl+r")
		return frame(m).Text()
	}
	run("SELECT 1 AS a")
	if !m.lay.logR.Empty() {
		t.Fatal("a run that succeeds opened the log")
	}
	f := run("SELECT nope FROM cats")
	if m.lay.logR.Empty() || !strings.Contains(f, "no such column") {
		t.Fatalf("an error left the log folded:\n%s", f)
	}
	if m.lay.logR.H > 6 || m.lay.results.H < 7 {
		t.Errorf("opened by an error the log has %d rows, the results %d", m.lay.logR.H, m.lay.results.H)
	}
	run("SELECT nope2 FROM cats")
	if m.lay.logR.Empty() {
		t.Error("the next error folded it")
	}
	// not under someone reading it
	m.focus = focusLog
	run("SELECT 2 AS b")
	if m.lay.logR.Empty() {
		t.Error("a run folded the log that has the keyboard")
	}
	m.focus = focusEditor
	run("SELECT 3 AS c")
	if !m.lay.logR.Empty() || m.logShown {
		t.Errorf("after a run that succeeds: log %v, kept open %v", m.lay.logR, m.logShown)
	}
	// folding it by hand while the error is news is the user's word
	run("SELECT nope FROM cats")
	key(t, m, "alt+m")
	if frame(m); !m.lay.logR.Empty() {
		t.Error("⌥M did not fold a log an error opened")
	}
}

// The folded line is named on hover, and has the log's menu.
func TestLogLineHoverAndMenu(t *testing.T) {
	m := newTestModel(t)
	resize(t, m, 100, 24)
	x, y := findText(t, frame(m), "▸ Log")
	drive(t, m, tea.MouseMotionMsg{X: x, Y: y})
	if got := frame(m).Line(23); !strings.Contains(got, "Open the log  ⌥M") {
		t.Errorf("over the line the status bar says %q", got)
	}
	drive(t, m, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseRight})
	f := frame(m).Text()
	for _, s := range []string{"Copy log", "Clear log", "Open the log"} {
		if !strings.Contains(f, s) {
			t.Errorf("its menu lacks %q:\n%s", s, f)
		}
	}
}
