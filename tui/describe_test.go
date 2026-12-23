package tui

import (
	"strings"
	"testing"
)

// petsWithOwners puts a table with a foreign key on the demo connection and its
// rows in the grid.
func petsWithOwners(t *testing.T, m *Model) {
	t.Helper()
	m.focus = focusEditor
	m.editor.SetText(`CREATE TABLE owners (id INTEGER PRIMARY KEY, nick VARCHAR(20));
CREATE TABLE pets (id INTEGER PRIMARY KEY, owner_id INTEGER REFERENCES owners (id), name TEXT);
INSERT INTO owners VALUES (7, 'O''Hara');
INSERT INTO pets VALUES (1, 7, 'Tom, who has a long name'), (2, NULL, 'Kit')`)
	drive(t, m, nil, m.runAll())
	m.editor.SetText("SELECT * FROM pets")
	key(t, m, "ctrl+r")
	m.focus = focusGrid
}

func TestColumnsSayWhatTheyAre(t *testing.T) {
	for _, size := range [][2]int{{100, 30}, {80, 24}} {
		m := newTestModel(t)
		resize(t, m, size[0], size[1])
		petsWithOwners(t, m)
		says := func(want ...string) {
			t.Helper()
			text := frame(m).Text()
			for _, w := range want {
				if !strings.Contains(text, w) {
					t.Errorf("%v: no %q in\n%s", size, w, text)
				}
			}
		}
		// the marks of the keys, which came once the schema was read, where
		// they fit beside a name, and the type where both do
		says("PK id │", "↗ owner_id │", "name text", "· id: integer, primary key")
		key(t, m, "right")
		says("· owner_id: integer, → owners.id")
		key(t, m, "t")
		says("name text", "id PK", "· owner_id: integer, → owners.id")
		key(t, m, "t")

		// along the key: by the menu, whose row names the other one
		key(t, m, "c")
		says("Go to owners 7")
		pickMenu(t, m, "Go to owners 7")
		says("O'Hara", "nick", "2 owners 7")
		key(t, m, "{")
		says("Tom, who has")

		// and by its key, which says why where there is no way
		m.grid.moveTo(1, 1, false)
		key(t, m, "d")
		if !strings.Contains(logText(m), "owner_id is NULL here") {
			t.Errorf("a NULL: %s", logText(m))
		}
		key(t, m, "left")
		key(t, m, "d")
		if !strings.Contains(logText(m), "no foreign key here") {
			t.Errorf("no key: %s", logText(m))
		}
		key(t, m, "c")
		if strings.Contains(frame(m).Text(), "Go to ") {
			t.Errorf("the menu goes somewhere from an id:\n%s", frame(m).Text())
		}
		key(t, m, "esc")
	}
}

// The copies as SQL: a row picked by its number as an INSERT, the cursor's column
// or the picked cells of one as an IN, of the rows also when the grid is turned.
func TestCopyAsSQL(t *testing.T) {
	for _, size := range [][2]int{{100, 30}, {80, 24}} {
		m := newTestModel(t)
		resize(t, m, size[0], size[1])
		petsWithOwners(t, m)
		pick := func(label, want, says string) {
			t.Helper()
			key(t, m, "c")
			pickMenu(t, m, label)
			if got := lastClip(t).Text; got != want {
				t.Errorf("%v, %s: %q, want %q", size, label, got, want)
			}
			if !strings.Contains(logText(m), "copied "+says) {
				t.Errorf("%v, %s: no %q in\n%s", size, label, says, logText(m))
			}
		}
		key(t, m, "right")
		pick("SQL IN (…) of owner_id", "IN (7)", "owner_id of the result (2 rows) as IN (…), 1 value, NULLs left out")
		key(t, m, "t")
		pick("SQL INSERTs", "INSERT INTO pets (id, owner_id, name) VALUES (1, 7, 'Tom, who has a long name');\n"+
			"INSERT INTO pets (id, owner_id, name) VALUES (2, NULL, 'Kit');\n", "the result (2 rows) as INSERTs into pets")
		key(t, m, "t")
		m.grid.moveTo(0, 0, false)
		m.grid.moveTo(1, 0, true)
		pick("SQL IN (…)", "IN (1, 2)", "2×1 cells as IN (…), 2 values")
		m.grid.moveTo(1, 1, true)
		key(t, m, "c")
		x, y := findText(t, frame(m), "SQL IN (…)")
		click(t, m, x, y)
		if !strings.Contains(logText(m), "pick cells of one column") {
			t.Errorf("%v: two columns as one IN: %s", size, logText(m))
		}
	}
}
