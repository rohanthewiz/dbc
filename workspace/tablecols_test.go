package workspace

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/db"
)

// tableColsOn is what every engine must answer alike of a table opened in the
// sidebar. q is the engine's quote for a name.
func tableColsOn(t *testing.T, w *Workspace, q, prefix string) {
	name := func(s string) string { return q + prefix + s + q }
	owners, cats := name("side_owners"), name("Side Cats")
	// ddl runs stmts and then reads the list again, as a UI does
	ddl := func(stmts ...string) {
		t.Helper()
		ev := each(t, w, stmts...)
		if ev.Relist == nil {
			return
		}
		if rl := ev.Relist().(*Connected); rl.Err != nil {
			t.Fatal(rl.Err)
		}
	}
	drop := func() { ddl("DROP TABLE IF EXISTS "+cats, "DROP TABLE IF EXISTS "+owners) }
	drop()
	defer drop()
	ddl("CREATE TABLE "+owners+" (id INT PRIMARY KEY, nick VARCHAR(40))",
		"CREATE TABLE "+cats+" (id INT PRIMARY KEY, "+q+"group"+q+" INT, FOREIGN KEY ("+q+"group"+q+") REFERENCES "+owners+" (id))")
	// the name as the sidebar lists it
	listed := ""
	for _, r := range db.TableRefs(w.Catalog().Rows) {
		if r.Name == prefix+"Side Cats" {
			listed = w.TableIndex().Display(r)
		}
	}
	if listed == "" {
		t.Fatalf("%s is not listed", cats)
	}

	w.OpenTable(listed, true)
	open, ready := w.OpenTables()
	if ready || open[listed].Note != "reading the columns…" {
		t.Errorf("before the schema is read: %+v, ready %v", open, ready)
	}
	load := func() []TableCol {
		t.Helper()
		if err := w.LoadCompletions(context.Background()); err != nil {
			t.Fatal(err)
		}
		open, ready := w.OpenTables()
		if !ready || len(open) != 1 {
			t.Fatalf("after: %+v, ready %v", open, ready)
		}
		return open[listed].Cols
	}
	cols := load()
	isInt := func(s, mark string) bool { // INT, integer, int, bigint
		s, ok := strings.CutPrefix(strings.ToLower(s), strings.ToLower(mark))
		return ok && strings.Contains(s, "int")
	}
	if len(cols) != 2 {
		t.Fatalf("columns: %+v", cols)
	}
	id, group := cols[0], cols[1]
	if id.Name != "id" || id.Insert != "id" || !isInt(id.Beside, "PK ") || !strings.HasSuffix(id.Words, ", primary key") {
		t.Errorf("the key: %+v", id)
	}
	if group.Name != "group" || group.Insert != q+"group"+q || !isInt(group.Beside, "↗ ") || !strings.HasSuffix(group.Words, "side_owners.id") {
		t.Errorf("the reference: %+v", group)
	}

	// a run that changes the schema: the columns last seen until it is read
	ddl("ALTER TABLE " + cats + " ADD COLUMN age INT")
	if open, ready = w.OpenTables(); ready || !slices.Equal(open[listed].Cols, cols) {
		t.Errorf("while the schema is read again: %+v, ready %v", open, ready)
	}
	if cols = load(); len(cols) != 3 || cols[2].Name != "age" {
		t.Errorf("after ADD COLUMN: %+v", cols)
	}

	w.OpenTable(listed, false)
	w.OpenTable("no such table", true)
	if open, ready = w.OpenTables(); !ready || len(open) != 0 {
		t.Errorf("folded: %+v, ready %v", open, ready)
	}
}

func TestTableCols(t *testing.T) {
	for _, driver := range []string{"sqlite", "bytdb"} {
		t.Run(driver, func(t *testing.T) { tableColsOn(t, engineWorkspace(t, driver, t.TempDir()+"/x.db"), `"`, "") })
	}
}

func TestLiveTableCols(t *testing.T) {
	for _, e := range liveEngines {
		t.Run(e.driver, func(t *testing.T) {
			dsn := os.Getenv(e.env)
			if dsn == "" {
				t.Skip(e.env + " is not set")
			}
			q := `"`
			if e.driver == "mysql" {
				q = "`"
			}
			tableColsOn(t, engineWorkspace(t, e.driver, dsn), q, "dbc_live_ws_")
		})
	}
}

// The open tables are of one connection, and go with a switch to another.
func TestOpenTablesOfAConnection(t *testing.T) {
	w := newTestWorkspace(t)
	w.OpenTable("cats", true)
	if open, _ := w.OpenTables(); len(open) != 1 {
		t.Fatalf("open: %+v", open)
	}
	w.mu.Lock()
	was := w.active
	w.active = "another"
	w.mu.Unlock()
	if open, ready := w.OpenTables(); !ready || len(open) != 0 {
		t.Errorf("on another connection: %+v", open)
	}
	w.mu.Lock()
	w.active = was
	w.mu.Unlock()
}

func TestShortType(t *testing.T) {
	for in, want := range map[string]string{
		"character varying(20)": "varchar(20)", "character(3)": "char(3)", "timestamp with time zone": "timestamptz",
		"timestamp(3) with time zone[]": "timestamptz(3)[]", "time(0) without time zone": "time(0)", "integer[]": "integer[]",
		"double precision": "float8", "character_class": "character_class", "decimal(10,2) unsigned": "decimal(10,2) unsigned",
		"enum('a','b (c)')": "enum('a','b (c)')", "VARCHAR(20)": "varchar(20)", "enum('A')": "enum('A')", "": "",
	} {
		if got := shortType(in); got != want {
			t.Errorf("shortType(%q) = %q, want %q", in, got, want)
		}
	}
}
