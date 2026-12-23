package workspace

import (
	"slices"
	"strings"

	"github.com/rohanthewiz/dbc/erd"
	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/sqlcomplete"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

// What a result's columns are (N-367): the type of each, the table's keys
// where the result is one table's, and the way from a foreign key's value to
// the row it points to.
//
//	id        owner_id     name
//	PK int4   ↗ int4       text
//	42        7  ──────────────────► SELECT * FROM owners WHERE id = 7
//
// The types come with the result, from the driver. The keys come from the
// schema completion keeps (complete.go), so describing a result costs no
// catalog read of its own. Before that schema is here Describe has the types
// alone and says it is not ready; the UI then runs LoadCompletions off its
// event loop and describes again, as it does for completion. What that load
// leaves alone (introspect = "off", a schema past a scoped read) stays without
// keys.

// ColInfo is what there is to say of a result's column besides its name.
type ColInfo struct {
	Type string `json:"type,omitempty"` // "" when neither the driver nor the catalog knows
	Key  bool   `json:"key,omitempty"`  // part of the table's primary key
	// Ref is the column a foreign key points to, "owners.id". Where its row can
	// be opened from this result, which takes every column of the key, To is
	// the table and Of the result's columns that are the key.
	Ref string `json:"ref,omitempty"`
	To  string `json:"to,omitempty"`
	Of  []int  `json:"of,omitempty"`
}

// Words are the column's in a line of text: "int4, primary key, → owners.id".
func (c ColInfo) Words() string {
	var w []string
	if c.Type != "" {
		w = append(w, c.Type)
	}
	if c.Key {
		w = append(w, "primary key")
	}
	if c.Ref != "" {
		w = append(w, "→ "+c.Ref)
	}
	return strings.Join(w, ", ")
}

// Marks are the signs beside a column's name: PK, as the diagrams have it, and
// an arrow for a foreign key, whose value leads somewhere.
func (c ColInfo) Marks() string {
	m := ""
	if c.Key {
		m = "PK"
	}
	if c.Ref != "" {
		m += "↗"
	}
	return m
}

// Describe says what each column of r is. ready is false when the schema is
// still to be read (LoadCompletions) and may add to it.
func (w *Workspace) Describe(r *model.Result) (cols []ColInfo, ready bool) {
	cols = make([]ColInfo, len(r.Columns))
	for i := range cols {
		if i < len(r.Types) {
			cols[i].Type = r.Types[i]
		}
	}
	src, sc, ready := w.sourceOf(r)
	if src.Cols == nil {
		return cols, ready
	}
	for i, name := range src.Cols {
		c := src.Table.Col(name)
		if c == nil {
			continue
		}
		if cols[i].Type == "" { // an enum: the driver has only its number
			cols[i].Type = c.Type
		}
		cols[i].Key = c.PK
		if rel, all := relOf(sc, src, name); rel != nil {
			cols[i].Ref = rel.Parent.Label + "." + rel.ParentCols[slices.Index(rel.ChildCols, name)]
			if all {
				cols[i].To = rel.Parent.Label
				for _, c := range rel.ChildCols {
					cols[i].Of = append(cols[i].Of, slices.Index(src.Cols, c))
				}
			}
		}
	}
	return cols, ready
}

// sourceOf is r's one table, by the schema at hand. A result of another
// connection (a script's) or of no SELECT from one table has none, and is as
// described as it will ever be.
func (w *Workspace) sourceOf(r *model.Result) (src sqlcomplete.Source, sc *erd.Schema, ready bool) {
	w.mu.Lock()
	c, ok := w.compl, r.Conn == w.active && w.active != "" && !w.unread && !r.Transposed
	have := c.conn == w.active && c.gen == w.complGen && c.loading == nil
	w.mu.Unlock()
	if !ok {
		return src, nil, true
	}
	cc, _ := w.cfg.ConnByName(r.Conn)
	if have {
		sc = c.schema // nil after a load that failed, which completion tries again in its time
	}
	src, one := sqlcomplete.SourceOf(r.Query, r.Columns, sc, c.path, cc.Driver)
	return src, sc, have || !one
}

// relOf is the foreign key out of src's table that its column is part of, nil
// for none, and whether every column of it is in the result. Of several, one
// that can be followed is taken, and the shortest of them.
func relOf(sc *erd.Schema, src sqlcomplete.Source, col string) (best *erd.Rel, all bool) {
	for _, r := range sc.Rels {
		if r.Child != src.Table || !slices.Contains(r.ChildCols, col) || slices.Contains(r.ParentCols, "") {
			continue
		}
		has := !slices.ContainsFunc(r.ChildCols, func(c string) bool { return !slices.Contains(src.Cols, c) })
		if best == nil || has && !all || has == all && len(r.ChildCols) < len(best.ChildCols) {
			best, all = r, has
		}
	}
	return best, all
}

// Link is the way from a foreign key's value to the row it points to.
type Link struct {
	Label string // "owners 7", for "Go to …"
	Why   string // why there is nowhere to go, "" when there is
	stmt  string
}

// linkValue is how much of a value a Link's label has.
const linkValue = 24

// LinkAt is the link of r's cell at a result row and column. ok is false when
// the column is no foreign key, or its key has columns the result lacks.
func (w *Workspace) LinkAt(r *model.Result, row, col int) (l Link, ok bool) {
	src, sc, _ := w.sourceOf(r)
	if row < 0 || row >= len(r.Rows) || col < 0 || col >= len(src.Cols) || src.Cols[col] == "" {
		return l, false
	}
	rel, all := relOf(sc, src, src.Cols[col])
	if rel == nil || !all {
		return l, false
	}
	cc, _ := w.cfg.ConnByName(r.Conn)
	d := sqlsplit.DialectOf(cc.Driver)
	var where, vals []string
	for i, child := range rel.ChildCols {
		at := slices.Index(src.Cols, child)
		lit := export.SQLLiteral(r, row, at, d)
		if lit == "NULL" {
			// with one of its columns NULL a key points nowhere
			return Link{Label: rel.Parent.Label, Why: r.Columns[at] + " is NULL here, so it points to no row"}, true
		}
		where = append(where, sqlcomplete.Quote(cc.Driver, rel.ParentCols[i])+" = "+lit)
		vals = append(vals, r.Rows[row][at])
	}
	name := sqlcomplete.Quote(cc.Driver, rel.Parent.Name)
	if rel.Parent.Label != rel.Parent.Name { // one of several schemas
		name = sqlcomplete.Quote(cc.Driver, rel.Parent.Schema) + "." + name
	}
	return Link{
		Label: rel.Parent.Label + " " + brief(strings.Join(vals, ", "), linkValue),
		stmt:  "SELECT * FROM " + name + " WHERE " + strings.Join(where, " AND "),
	}, true
}

// Follow opens the row that a foreign key's value points to, in a result tab
// of its own: the one it came from stays, a { away.
func (w *Workspace) Follow(r *model.Result, row, col int) (Start, error) {
	l, ok := w.LinkAt(r, row, col)
	switch {
	case !ok:
		return Start{}, refuse(Nothing, Warn, "no foreign key here that dbc knows of, so there is no row to go to")
	case l.Why != "":
		return Start{}, refuse(Nothing, Warn, "%s", l.Why)
	}
	return w.runNewTab([]string{l.stmt}, l.Label)
}
