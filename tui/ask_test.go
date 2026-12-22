package tui

import (
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/config"
)

// catCount counts the demo's cats past the UI.
func catCount(t *testing.T, m *Model) string {
	t.Helper()
	r, err := m.mgr.Run(m.ws.Active(), "SELECT count(*) FROM cats")
	if err != nil {
		t.Fatal(err)
	}
	return r.Rows[0][0]
}

// ^R on a DELETE with no WHERE opens a question with Cancel under the
// cursor: Enter, Esc and any other key leave the table alone, and only the
// row that says so runs it. It fits a small terminal.
func TestRiskyRunAsks(t *testing.T) {
	m := newTestModelCfg(t, markDemo)
	m.editor.SetText("DELETE FROM cats")
	all := catCount(t, m)
	for _, no := range []string{"enter", "esc", "x"} {
		key(t, m, "ctrl+r")
		if m.menu == nil {
			t.Fatal("no question")
		}
		if got := m.menu.items[m.menu.cur].label; got != "Cancel" {
			t.Errorf("the cursor is on %q", got)
		}
		key(t, m, no)
		if m.menu != nil || catCount(t, m) != all {
			t.Fatalf("%s: menu %v, %s cats of %s", no, m.menu, catCount(t, m), all)
		}
	}
	key(t, m, "ctrl+r")
	text := frame(m).Text()
	for _, want := range []string{"Run this on " + m.ws.Active() + " (prod)?", "DELETE with no WHERE", "DELETE FROM cats", "Run it", `confirm_writes is "risky"`} {
		if !strings.Contains(text, want) {
			t.Errorf("the question lacks %q:\n%s", want, text)
		}
	}
	key(t, m, "down")
	key(t, m, "enter")
	if got := catCount(t, m); got != "0" {
		t.Errorf("after the yes %s cats are left", got)
	}

	// run all asks once, by its own key
	m.editor.SetText("SELECT 1;\nDROP TABLE cats;")
	key(t, m, "alt+r")
	if m.menu == nil || !strings.Contains(frame(m).Text(), "2 of 2: DROP") {
		t.Errorf("run all asked nothing:\n%s", frame(m).Text())
	}
	key(t, m, "down")
	key(t, m, "enter")
	if _, err := m.mgr.Run(m.ws.Active(), "SELECT 1 FROM cats"); err == nil {
		t.Error("the yes to run all did not run it")
	}
}

// The form's Ask before chips set confirm_writes, and say what each means.
func TestConnFormConfirm(t *testing.T) {
	m := newTestModel(t)
	key(t, m, "ctrl+l")
	key(t, m, "a")
	cf := connFormOf(t, m)
	for i := 0; cf.focus != cfConfirm; i++ {
		if i > 30 {
			t.Fatal("Tab never reaches Ask before")
		}
		key(t, m, "tab")
	}
	if text := frame(m).Text(); !strings.Contains(text, "risky writes") || !strings.Contains(text, "with no WHERE") {
		t.Errorf("the row does not say what it is:\n%s", text)
	}
	key(t, m, "right")
	if cf.form().ConfirmWrites != config.ConfirmAll {
		t.Errorf("right picks %q", cf.form().ConfirmWrites)
	}
	frame(m)
	click(t, m, cf.confirmR[2].X+1, cf.confirmR[2].Y)
	if cf.form().ConfirmWrites != config.ConfirmOff {
		t.Errorf("the click picks %q", cf.form().ConfirmWrites)
	}
}
