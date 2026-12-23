package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// open is the values form on screen, or a failure.
func valuesOpen(t *testing.T, m *Model) *valuesModal {
	t.Helper()
	v, ok := m.modal.(*valuesModal)
	if !ok {
		t.Fatalf("no form is open: %T\n%s", m.modal, frame(m).Text())
	}
	return v
}

// A statement with parameters asks for them, runs with what is typed, and has
// it filled in the next time.
func TestValuesForm(t *testing.T) {
	for _, size := range [][2]int{{100, 30}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			m := newTestModel(t)
			resize(t, m, size[0], size[1])
			m.editor.SetText("SELECT name, :word AS w FROM cats WHERE id = :id")
			key(t, m, "ctrl+r")
			v := valuesOpen(t, m)
			text := frame(m).Text()
			for _, want := range []string{"Values for the statement", ":word", ":id", "NULL is null", "✓ Run", "Cancel", "Enter · Esc"} {
				if !strings.Contains(text, want) {
					t.Errorf("the form has no %q:\n%s", want, text)
				}
			}
			// Enter with one blank goes there and says so, and nothing ran
			typeText(t, m, "O'Brien")
			key(t, m, "enter")
			if valuesOpen(t, m); v.at != 1 || !strings.Contains(frame(m).Text(), ":id needs a value: '' is empty text") {
				t.Errorf("a blank field: at %d\n%s", v.at, frame(m).Text())
			}
			typeText(t, m, "2")
			key(t, m, "enter")
			if m.modal != nil {
				t.Fatalf("still open:\n%s", frame(m).Text())
			}
			if text = frame(m).Text(); !strings.Contains(text, "O'Brien") || strings.Contains(text, "needs a value") {
				t.Errorf("the result:\n%s", text)
			}
			if !strings.Contains(logText(m), ":id = 2, :word = O'Brien") {
				t.Errorf("the log:\n%s", logText(m))
			}
			// again: one key more, the values there
			key(t, m, "ctrl+r")
			if v = valuesOpen(t, m); v.fields[0].Text() != "O'Brien" || v.fields[1].Text() != "2" || v.at != 0 {
				t.Errorf("not remembered: %q %q", v.fields[0].Text(), v.fields[1].Text())
			}
			// the first is selected, so typing replaces it; Shift+Tab goes round
			typeText(t, m, "x")
			key(t, m, "shift+tab")
			m.Update(tea.PasteMsg{Content: "3"})
			if v.fields[0].Text() != "x" || v.fields[1].Text() != "3" {
				t.Errorf("typed and pasted: %q %q", v.fields[0].Text(), v.fields[1].Text())
			}
			key(t, m, "esc")
			if m.modal != nil || !strings.Contains(frame(m).Text(), "not run") {
				t.Errorf("Esc:\n%s", frame(m).Text())
			}
			// the menu of its result says what a rerun is of
			key(t, m, "ctrl+x")
			v = valuesOpen(t, m)
			if !strings.Contains(frame(m).Text(), "✓ Explain") {
				t.Errorf("an explain's form:\n%s", frame(m).Text())
			}
			click(t, m, v.okBtn.X+2, v.okBtn.Y)
			if m.modal != nil || !strings.Contains(logText(m), "explain") {
				t.Errorf("the explain:\n%s", logText(m))
			}
		})
	}
}

// More of them than the screen has rows: the form scrolls with the caret, and
// its buttons stay.
func TestValuesFormScrolls(t *testing.T) {
	m := newTestModel(t)
	resize(t, m, 80, 24)
	var names []string
	for i := range 30 {
		names = append(names, fmt.Sprintf(":v%02d", i))
	}
	m.editor.SetText("SELECT " + strings.Join(names, ", "))
	key(t, m, "ctrl+r")
	v := valuesOpen(t, m)
	if text := frame(m).Text(); !strings.Contains(text, ":v00") || strings.Contains(text, ":v29") || !strings.Contains(text, "more value") || !strings.Contains(text, "✓ Run") {
		t.Errorf("at the top:\n%s", text)
	}
	key(t, m, "shift+tab")
	if text := frame(m).Text(); !strings.Contains(text, ":v29") || strings.Contains(text, ":v00") || !strings.Contains(text, "✓ Run") {
		t.Errorf("at the end:\n%s", text)
	}
	// a click on a drawn field is the field under it, scrolled or not
	r := v.rects[20-v.top]
	click(t, m, r.X+1, r.Y)
	if v.at != 20 {
		t.Errorf("the click went to %d", v.at)
	}
}

// A write with values is asked about after them, and the question shows them.
func TestValuesThenQuestion(t *testing.T) {
	m := newTestModel(t)
	resize(t, m, 100, 30)
	m.editor.SetText("UPDATE cats SET name = :name")
	key(t, m, "ctrl+r")
	valuesOpen(t, m)
	typeText(t, m, "Tom")
	key(t, m, "enter")
	if text := frame(m).Text(); m.menu == nil || !strings.Contains(text, ":name = Tom") {
		t.Fatalf("no question:\n%s", text)
	}
	for _, it := range m.menu.items {
		if it.act != nil && it.label != "Cancel" {
			pickMenu(t, m, it.label)
			break
		}
	}
	runSQL(t, m, "SELECT count(*) AS toms FROM cats WHERE name <> 'Tom'")
	if text := frame(m).Text(); !strings.Contains(text, "toms") {
		t.Errorf("after the yes:\n%s", text)
	}
	if !strings.Contains(logText(m), "affected") {
		t.Errorf("the write did not run:\n%s", logText(m))
	}
}
