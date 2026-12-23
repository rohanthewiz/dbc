package tui

import (
	"strings"
	"testing"
)

// A table of the sidebar opens to its columns by its ▸, → and the menu, and a
// column's name goes to the editor, one after another as a list (N-369).
func TestTableOpensToColumns(t *testing.T) {
	for _, size := range [][2]int{{100, 30}, {80, 24}} {
		m := newTestModel(t)
		resize(t, m, size[0], size[1])
		petsWithOwners(t, m)
		if size[0] == 80 {
			key(t, m, "ctrl+b") // which starts without its sidebar
		}
		m.focus = focusTables
		m.cursorToKey("owners")

		// under its table, the keys marked
		key(t, m, "right")
		at, y := findText(t, frame(m), "▾ owners")
		if _, below := findText(t, frame(m), "PK int"); below != y+1 {
			t.Errorf("%v: the key's row is at %d, its table's at %d\n%s", size, below, y, frame(m).Text())
		}
		if n := countNames(m.tables.items, false); n != 3 {
			t.Errorf("%v: the pane counts %d names, of 3 tables", size, n)
		}
		key(t, m, "left")
		if strings.Contains(frame(m).Text(), "▾ owners") {
			t.Errorf("%v: ← left it open", size)
		}
		click(t, m, at, y) // its ▸
		findText(t, frame(m), "▾ owners")

		// the keyboard stays for the next one, the mouse goes on in the editor
		m.editor.SetText("SELECT ")
		m.editor.cur = pos{0, 7}
		key(t, m, "down")
		c, ok := m.currentColumn()
		if !ok || c.table != "owners" {
			t.Fatalf("%v: ↓ from the table is on %+v", size, m.tables.items[m.tables.cur])
		}
		first := c.Insert
		key(t, m, "enter")
		key(t, m, "down")
		c, _ = m.currentColumn()
		key(t, m, "enter")
		if want := "SELECT " + first + ", " + c.Insert; m.editor.Text() != want || m.focus != focusTables {
			t.Errorf("%v: Enter on two columns: %q, want %q; focus %v", size, m.editor.Text(), want, m.focus)
		}
		m.editor.Insert(" WHERE ")
		x, y := findText(t, frame(m), "PK int")
		click(t, m, x-3, y)
		if want := "SELECT " + first + ", " + c.Insert + " WHERE " + first; m.editor.Text() != want || m.focus != focusEditor {
			t.Errorf("%v: a click after typing: %q, want %q; focus %v", size, m.editor.Text(), want, m.focus)
		}

		// ← goes up: to the table, folded, to the header, folded
		m.focus = focusTables
		for i, want := range []string{"owners", "owners", "Tables", "Tables"} {
			key(t, m, "left")
			if it, _ := m.tables.current(); it.label != want {
				t.Errorf("%v: ← number %d is on %q, want %q", size, i+1, it.label, want)
			}
		}
		if text := frame(m).Text(); strings.Contains(text, "owners ") && strings.Contains(text, "▾ Tables") {
			t.Errorf("%v: the section is open:\n%s", size, text)
		}
		key(t, m, "right")

		// the menu, of the table and of a column
		m.cursorToKey("owners")
		_, y = findText(t, frame(m), "▸ owners")
		rightClick(t, m, at+4, y)
		pickMenu(t, m, "Open its columns")
		x, y = findText(t, frame(m), "PK int")
		rightClick(t, m, x-3, y)
		pickMenu(t, m, "Copy name")
		if got := lastClip(t).Text; got != first {
			t.Errorf("%v: Copy name copied %q", size, got)
		}

		// a find for a table brings its columns, and is not of them
		key(t, m, "/")
		typeText(t, m, "own")
		findText(t, frame(m), "PK int")
		if n := countNames(m.tables.items, true); n != 1 {
			t.Errorf("%v: the find for own has %d names", size, n)
		}
		key(t, m, "esc")

		// a run that changes the table: the list follows
		m.focus = focusEditor
		m.editor.SetText("ALTER TABLE owners ADD COLUMN shoe TEXT")
		key(t, m, "ctrl+r")
		findText(t, frame(m), "shoe")
	}
}
