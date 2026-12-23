package workspace

import (
	"slices"
	"strings"

	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/erd"
	"github.com/rohanthewiz/dbc/sqlcomplete"
)

// A table of the sidebar opens to its columns, under it in the list (N-369):
//
//	▾ Tables · 34
//	  ▸ customers
//	  ▾ orders
//	      id            PK integer
//	      customer_id    ↗ integer     a click puts the name in the editor
//	      placed         timestamptz
//	  ▸ payments
//
// The columns are of the schema completion keeps (complete.go), so opening a
// table reads nothing where completion has been used, and otherwise starts the
// read that completion would. "Show columns" is still the way to defaults,
// lengths and the rest: a statement of its own, in the grid.
//
// Which tables are open is the workspace's, as the sections' folds are
// (sections.go), and goes with a switch to another connection. The columns last
// seen are kept with it: a run that may have changed the schema drops
// completion's copy, and the list would otherwise close up and open again under
// the user while it is read anew.

// TableCol is a table's column as the sidebar lists it.
type TableCol struct {
	Name   string `json:"name"`
	Insert string `json:"insert"` // the name as SQL needs it, quoted where it must be
	Beside string `json:"beside"` // the marks of its keys and its type, short: "PK integer"
	Words  string `json:"words"`  // the same in full: "integer, primary key"
}

// TableCols are the columns of an open table, or why there are none to list.
type TableCols struct {
	Cols []TableCol `json:"cols"`
	Note string     `json:"note,omitempty"`
}

// openTables are the tables open in the sidebar, on connection conn. It is
// guarded by Workspace.mu.
type openTables struct {
	conn string
	cols map[db.TableRef]TableCols // as last seen; the zero value before that
}

// OpenTable opens the table or view that the sidebar lists as name, or folds
// it. A name it does not list is left alone.
func (w *Workspace) OpenTable(name string, open bool) {
	ref, ok := w.TableIndex().Lookup(name)
	if !ok {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.opened.conn != w.active || w.opened.cols == nil {
		w.opened = openTables{conn: w.active, cols: map[db.TableRef]TableCols{}}
	}
	if !open {
		delete(w.opened.cols, ref)
	} else if _, was := w.opened.cols[ref]; !was {
		w.opened.cols[ref] = TableCols{}
	}
}

// OpenTables are the open tables that the sidebar lists, by the names it lists
// them under. ready is false when the schema is still to be read: the columns
// are then those last seen, or none and a note, and the UI runs LoadCompletions
// off its event loop and asks again.
func (w *Workspace) OpenTables() (open map[string]TableCols, ready bool) {
	idx := w.TableIndex()
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.active == "" || w.opened.conn != w.active || len(w.opened.cols) == 0 {
		return nil, true
	}
	c := w.compl
	ready = w.unread || c.conn == w.active && c.gen == w.complGen && c.loading == nil && c.covers(w.schema)
	cc, _ := w.cfg.ConnByName(w.active)
	open = make(map[string]TableCols, len(w.opened.cols))
	for ref, cols := range w.opened.cols {
		name := idx.Display(ref)
		if at, listed := idx.Lookup(name); !listed || at != ref {
			continue // of a schema not listed now, or dropped
		}
		if ready {
			cols = tableCols(c, ref, cc.Driver)
			w.opened.cols[ref] = cols
		} else if len(cols.Cols) == 0 {
			cols.Note = "reading the columns…"
		}
		open[name] = cols
	}
	return open, ready
}

// tableCols are ref's columns by the schema that c holds.
func tableCols(c complState, ref db.TableRef, driver string) TableCols {
	if c.schema == nil {
		if c.err != nil {
			return TableCols{Note: "could not be read: " + c.err.Error()}
		}
		return TableCols{Note: "not read"} // introspect = "off"
	}
	at := slices.IndexFunc(c.schema.Tables, func(t *erd.Table) bool { return t.Schema == ref.Schema && t.Name == ref.Name })
	if at < 0 {
		// made since by someone else, or of a schema outside a scoped read
		return TableCols{Note: "not read with the others — Show columns reads them"}
	}
	t := c.schema.Tables[at]
	src := sqlcomplete.Source{Table: t}
	for _, col := range t.Cols {
		src.Cols = append(src.Cols, col.Name)
	}
	out := TableCols{Cols: make([]TableCol, len(t.Cols))}
	for i, col := range t.Cols {
		info := ColInfo{Type: col.Type, Key: col.PK}
		if rel, _ := relOf(c.schema, src, col.Name); rel != nil {
			info.Ref = rel.Parent.Label + "." + rel.ParentCols[slices.Index(rel.ChildCols, col.Name)]
		}
		out.Cols[i] = TableCol{Name: col.Name, Insert: sqlcomplete.Quote(driver, col.Name), Words: info.Words(),
			Beside: strings.TrimSpace(info.Marks() + " " + shortType(col.Type))}
	}
	if len(out.Cols) == 0 {
		out.Note = "no columns"
	}
	return out
}

// longTypes are the catalogs' long names of types that have a short one, which
// the engine takes as well.
var longTypes = map[string]string{
	"timestamp without time zone": "timestamp", "timestamp with time zone": "timestamptz",
	"time without time zone": "time", "time with time zone": "timetz",
	"character varying": "varchar", "character": "char", "bit varying": "varbit", "double precision": "float8",
}

// shortType is a type as the narrow sidebar has room for it: "varchar(20)" for
// "character varying(20)", "timestamptz(3)[]" for "timestamp(3) with time
// zone[]". It is in lower case, as a result's types are, unless there are quotes
// in it: an enum's values, or a name that needs them. A type with no short
// name is otherwise as it is.
func shortType(t string) string {
	if !strings.ContainsAny(t, `'"`) {
		t = strings.ToLower(t)
	}
	base, args, array := strings.TrimSuffix(t, "[]"), "", ""
	if base != t {
		array = "[]"
	}
	if before, rest, ok := strings.Cut(base, "("); ok {
		if in, after, closed := strings.Cut(rest, ")"); closed {
			base, args = before+after, "("+in+")"
		}
	}
	if s, ok := longTypes[base]; ok {
		return s + args + array
	}
	return t
}
