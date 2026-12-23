package workspace

import (
	"errors"
	"strings"

	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/sqlcomplete"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

// Copies of a result as SQL (N-366), for the next statement: a column as the
// list of an IN, rows as the INSERTs that make them again.
//
//	IN (7, 8, 12)                        INSERT INTO pets (id, owner_id) VALUES (1, 7);
//	                                     INSERT INTO pets (id, owner_id) VALUES (2, 8);
//
// Names and values are quoted for the engine the result came from
// (export.SQLLiteral). A copy as SQL is of the rows whichever way the grid is
// turned: on its side an INSERT would be of nothing.

// SQLForm is a copy's form, by the name dbc web's page asks for it.
type SQLForm string

const (
	SQLIn      SQLForm = "sql-in"
	SQLInserts SQLForm = "sql-inserts"
)

// sqlTable stands for the table of a result that is not one table's.
const sqlTable = "table_name"

// inWidth is where the list of an IN goes on in the next line.
const inWidth = 100

// CopySQL writes the given result rows and columns of r as SQL, an IN from the
// first of the columns. what names them, and comes back with how they were
// written: "owner_id of the result (12 rows) as IN (…), 5 values". It can take
// a while for many rows, so a UI calls it off its event loop.
func (w *Workspace) CopySQL(r *model.Result, rows, cols []int, form SQLForm, what string) (sql, said string, err error) {
	if len(cols) == 0 || len(rows) == 0 {
		return "", what, errors.New("there are no rows to write as SQL")
	}
	cc, _ := w.cfg.ConnByName(r.Conn)
	d := sqlsplit.DialectOf(cc.Driver)
	if form == SQLIn {
		return copyIn(r, rows, cols[0], d, what)
	}
	src, _, _ := w.sourceOf(r)
	said = what + " as INSERTs into "
	table := src.Name
	if table == "" {
		table = sqlTable
		said += "table_name (put the table's name in)"
	} else {
		said += table
	}
	names := make([]string, len(cols))
	for i, c := range cols {
		names[i] = r.Columns[c]
		if c < len(src.Cols) && src.Cols[c] != "" {
			names[i] = src.Cols[c] // the table's, whatever the statement called it
		}
		names[i] = sqlcomplete.Quote(cc.Driver, names[i])
	}
	head := "INSERT INTO " + table + " (" + strings.Join(names, ", ") + ") VALUES ("
	var b strings.Builder
	for _, ri := range rows {
		b.WriteString(head)
		for i, c := range cols {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(export.SQLLiteral(r, ri, c, d))
		}
		b.WriteString(");\n")
	}
	return b.String(), said, nil
}

// copyIn is a column's values, each once and in the order they first come, as
// the list of an IN. NULL is left out, and that is said: IN finds no NULL, and
// NOT IN with one among them finds nothing at all.
func copyIn(r *model.Result, rows []int, col int, d sqlsplit.Dialect, what string) (sql, said string, err error) {
	var b strings.Builder
	b.WriteString("IN (")
	seen, nulls, line := map[string]bool{}, false, b.Len()
	for _, ri := range rows {
		v := export.SQLLiteral(r, ri, col, d)
		if v == "NULL" {
			nulls = true
			continue
		}
		if seen[v] {
			continue
		}
		if len(seen) > 0 {
			if line += len(v) + 2; line > inWidth {
				b.WriteString(",\n  ")
				line = len(v) + 2
			} else {
				b.WriteString(", ")
			}
		} else {
			line += len(v)
		}
		seen[v] = true
		b.WriteString(v)
	}
	if len(seen) == 0 {
		return "", what, errors.New("there are only NULLs, which IN does not find")
	}
	b.WriteString(")")
	said = what + " as IN (…), " + export.Count(len(seen)) + " value"
	if len(seen) != 1 {
		said += "s"
	}
	if nulls {
		said += ", NULLs left out"
	}
	return b.String(), said, nil
}
