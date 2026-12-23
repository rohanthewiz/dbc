package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/userdata"
)

func historyOpen(t *testing.T, m *Model) *historyModal {
	t.Helper()
	h, ok := m.modal.(*historyModal)
	if !ok {
		t.Fatalf("no history is open: %T\n%s", m.modal, frame(m).Text())
	}
	return h
}

// The dialog at both sizes: the whole statement and how it ended, the marks,
// the star, and every control in the window.
func TestHistoryDialog(t *testing.T) {
	for _, size := range [][2]int{{100, 30}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			m := newTestModel(t)
			resize(t, m, size[0], size[1])
			runSQL(t, m, "SELECT name FROM cats WHERE id < 4 AND 'a line that is longer than the row it has in the list of statements' <> 'theend'")
			m.editor.SetText("SELECT nope\nFROM cats")
			drive(t, m, nil, m.runQuery())
			key(t, m, "ctrl+p")
			h := historyOpen(t, m)
			text := frame(m).Text()
			for _, want := range []string{"✖ SELECT nope FROM cats", "✖ failed after", "nope", "demo-sqlite", "Insert ⏎", "Run again ^R", "☆ Star ^S", "☆ starred", "● demo-sqlite · ○ all", "2 statements"} {
				if !strings.Contains(text, want) {
					t.Errorf("no %q in\n%s", want, text)
				}
			}
			key(t, m, "down")
			text = frame(m).Text()
			for _, want := range []string{"✓ 3 rows in", "'theend'"} { // its end too, on a row of its own
				if !strings.Contains(text, want) {
					t.Errorf("the first statement: no %q in\n%s", want, text)
				}
			}
			// a star, by key and by its button
			key(t, m, "ctrl+s")
			if text = frame(m).Text(); !strings.Contains(text, "★ SELECT name") || !strings.Contains(text, "★ Unstar") || !m.ws.History().Recent()[1].Star {
				t.Errorf("not starred:\n%s", text)
			}
			key(t, m, "shift+tab")
			if len(h.shown) != 1 || !strings.HasPrefix(h.shown[0].SQL, "SELECT name") {
				t.Errorf("starred only: %d", len(h.shown))
			}
			click(t, m, h.starB.X+1, h.starB.Y)
			if len(h.shown) != 1 || m.ws.History().Recent()[1].Star {
				t.Errorf("unstarred, the row went at once: %d", len(h.shown))
			}
			frame(m)
			click(t, m, h.starsB.X+1, h.starsB.Y)
			if len(h.shown) != 2 {
				t.Errorf("the starred chip: %d", len(h.shown))
			}
			// by how it ended
			typeText(t, m, "failed")
			if len(h.shown) != 1 || !strings.Contains(h.shown[0].SQL, "nope") {
				t.Errorf("failed ones: %+v", h.shown)
			}
			for range "failed" {
				key(t, m, "backspace")
			}
			// again: beside what is there
			tabs, _ := m.ws.ResultTabs()
			key(t, m, "down")
			key(t, m, "ctrl+r")
			if m.modal != nil {
				t.Fatalf("still open:\n%s", frame(m).Text())
			}
			now, cur := m.ws.ResultTabs()
			if len(now) != len(tabs)+1 || !strings.HasPrefix(now[cur].Stmt, "SELECT name") {
				t.Errorf("again: %d tabs, were %d", len(now), len(tabs))
			}
		})
	}
}

// One of another database is not run here, and the dialog says so and stays.
func TestHistoryAgainElsewhere(t *testing.T) {
	m := newTestModel(t)
	resize(t, m, 100, 30)
	for _, sql := range []string{"SELECT 1", "DELETE FROM users"} {
		if _, err := m.ws.History().Record(userdata.Entry{Conn: "prod", DB: "h_1/prod", SQL: sql}); err != nil {
			t.Fatal(err)
		}
	}
	key(t, m, "ctrl+p")
	h := historyOpen(t, m)
	if h.scoped {
		t.Fatal("scoped to a database without any")
	}
	frame(m)
	click(t, m, h.againB.X+1, h.againB.Y)
	if historyOpen(t, m); !strings.Contains(frame(m).Text(), "it ran on prod and this is demo-sqlite") {
		t.Errorf("not said:\n%s", frame(m).Text())
	}
	key(t, m, "down")
	if strings.Contains(frame(m).Text(), "it ran on prod") {
		t.Error("said for good")
	}
}

// A long statement scrolls in its pane, by the wheel over it and Shift+↓.
func TestHistoryLongStatement(t *testing.T) {
	m := newTestModel(t)
	resize(t, m, 100, 30)
	var sb strings.Builder
	sb.WriteString("SELECT 0")
	for i := range 60 {
		fmt.Fprintf(&sb, ",\n  %d AS c%02d", i, i)
	}
	runSQL(t, m, sb.String())
	key(t, m, "ctrl+p")
	h := historyOpen(t, m)
	if text := frame(m).Text(); !strings.Contains(text, "AS c03") || strings.Contains(text, "AS c59") || !strings.Contains(text, "↓ ") {
		t.Errorf("at the top:\n%s", text)
	}
	key(t, m, "shift+down")
	frame(m)
	if h.top != 1 {
		t.Errorf("Shift+↓: at %d", h.top)
	}
	h.wheel(m, h.view.X+1, h.view.Y+1, 1000)
	if text := frame(m).Text(); !strings.Contains(text, "AS c59") {
		t.Errorf("at the end:\n%s", text)
	}
}

func TestWrapSQL(t *testing.T) {
	for _, c := range []struct {
		in   string
		w    int
		want string
	}{
		{"select a, b", 80, "select a, b"},
		{"select a, b from t", 9, "select a,/b from t"},
		{"abcdefghij", 4, "abcd/efgh/ij"},
		{"a\n\nb", 4, "a//b"},
		{"日本語", 4, "日本/語"},
		{"日", 1, "日"},
	} {
		var ls [][]rune
		for _, l := range strings.Split(c.in, "\n") {
			ls = append(ls, []rune(l))
		}
		var got []string
		for _, g := range wrapSQL(ls, c.w) {
			got = append(got, strings.TrimRight(string(ls[g.row][g.from:g.to]), " "))
		}
		if s := strings.Join(got, "/"); s != c.want {
			t.Errorf("%q in %d: %q, want %q", c.in, c.w, s, c.want)
		}
	}
}
