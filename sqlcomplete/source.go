package sqlcomplete

import (
	"strings"

	"github.com/rohanthewiz/dbc/erd"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

// Source is the one table a statement reads its rows from, and which of its
// columns the statement's result shows. A result carries names and types, not
// where they came from; with this, a UI can say that a column is the table's
// key, and follow a foreign key (workspace.Describe).
//
//	SELECT o.id, customer_id AS buyer, total * 2 FROM shop.orders o WHERE …
//
//	Name   shop.orders
//	Table  the catalog's orders
//	Cols   id, customer_id, "" (an expression)
type Source struct {
	Name  string     // the table as the statement has it, with its quotes
	Table *erd.Table // nil when the catalog given has no such table
	// Cols are, for each column of the result, the table's column it shows,
	// "" for an expression. Nil when that cannot be told: without a Table, or
	// when the catalog's columns are not the ones the result has.
	Cols []string
}

// SourceOf reads stmt, whose result has the given columns, for its Source. ok
// is false for everything but a plain SELECT from one table: a join, a union,
// a WITH, a subquery or a function in FROM.
//
// It goes by the tokens, as completion does, and not by a parse, so it answers
// only for the forms it is sure of. A wrong answer would put a key's mark on a
// column that is none, or open another table's row.
//
// path is the search path a bare name is looked up in, nil for the engine's
// own. Unlike completion, it does not prefer the schema the sidebar shows: the
// statement has run, and the engine did not ask the sidebar.
func SourceOf(stmt string, columns []string, sc *erd.Schema, path []string, driver string) (Source, bool) {
	toks := tokenize(stmt, 0, len(stmt), sqlsplit.DialectOf(driver))
	for len(toks) > 0 && toks[len(toks)-1].isPunct(";") {
		toks = toks[:len(toks)-1]
	}
	if len(toks) == 0 || toks[0].low != "select" {
		return Source{}, false
	}
	from := 0
	for i := 1; i < len(toks); i++ {
		if toks[i].depth > 0 || toks[i].kind != tWord {
			continue
		}
		switch toks[i].low {
		case "from":
			// a IS [NOT] DISTINCT FROM b is an operator
			if from == 0 && !(toks[i-1].low == "distinct" && i > 1 && (toks[i-2].low == "is" || toks[i-2].low == "not")) {
				from = i
			}
		case "join", "union", "intersect", "except", "into":
			return Source{}, false
		}
	}
	if from == 0 {
		return Source{}, false
	}
	parts, alias, ok := oneRef(toks[from+1:])
	if !ok {
		return Source{}, false
	}
	src := Source{Name: stmt[parts[0].start:parts[len(parts)-1].end]}
	d := dialectFor(driver)
	if src.Table = d.tableNamed(sc, parts, path); src.Table == nil {
		return src, true
	}
	handle := parts[len(parts)-1]
	if alias.isName() {
		handle = alias
	}
	src.Cols = d.sourceCols(selectItems(toks[1:from], 0), handle.text, src.Table, columns)
	return src, true
}

// oneRef reads a FROM's one table and its alias (tNone without one) from toks,
// what follows the FROM. ok is false when it is not a table, or not the only
// one.
func oneRef(toks []tok) (parts []tok, alias tok, ok bool) {
	i := 0
	at := func() tok {
		if i < len(toks) {
			return toks[i]
		}
		return tok{}
	}
	word := func(w string) bool { return at().kind == tWord && at().low == w }
	free := func() bool { return at().isName() && !(at().kind == tWord && reserved[at().low]) }

	if word("only") {
		i++
	}
	for free() {
		parts = append(parts, at())
		if i++; !at().isPunct(".") {
			break
		}
		i++
	}
	if len(parts) == 0 {
		return nil, tok{}, false
	}
	if at().isPunct("*") { // FROM t *: Postgres's old way to say "with its inheritors"
		i++
	}
	if word("as") {
		i++
	}
	if free() {
		alias = at()
		i++
	}
	// a "(" makes it a function, or gives its columns names of their own
	return parts, alias, !at().isPunct(",") && !at().isPunct("(")
}

// tableNamed is the catalog's table a statement's name for it means, or nil.
func (d *dialect) tableNamed(sc *erd.Schema, parts []tok, path []string) *erd.Table {
	if sc == nil {
		return nil
	}
	name := parts[len(parts)-1]
	var in []*erd.Table
	for _, exact := range []bool{true, false} {
		for _, t := range sc.Tables {
			if d.names(name, t.Name, exact) {
				in = append(in, t)
			}
		}
		if len(in) > 0 {
			break
		}
	}
	schemas := path
	if len(parts) > 1 {
		schemas = []string{parts[len(parts)-2].text}
	} else if schemas == nil {
		schemas = d.defaultSchemas
	}
	if schemas == nil { // one schema to a connection
		if len(in) == 1 {
			return in[0]
		}
		return nil
	}
	for _, s := range schemas {
		for _, t := range in {
			if strings.EqualFold(t.Schema, s) {
				return t
			}
		}
	}
	return nil
}

// names reports whether t, as written, is the catalog's name: exactly, after
// the engine's folding of an unquoted one, or but for its case, which MySQL
// and SQLite overlook.
func (d *dialect) names(t tok, name string, exact bool) bool {
	if !exact {
		return d.fold == 0 && strings.EqualFold(t.text, name)
	}
	return t.text == name || (d.fold == 'l' && t.kind == tWord && t.low == name)
}

// sourceCols is Source.Cols for a SELECT list's items over table t, which the
// list calls handle.
func (d *dialect) sourceCols(items [][]tok, handle string, t *erd.Table, columns []string) []string {
	var out []string
	for _, it := range items {
		if len(it) > 2 && it[0].isName() && it[1].isPunct(".") && strings.EqualFold(it[0].text, handle) {
			it = it[2:]
		}
		if len(it) == 1 && it[0].isPunct("*") {
			// the names are checked: the catalog may have been read before a
			// column was added, or list one the engine hides from a *
			for _, c := range t.Cols {
				if len(out) >= len(columns) || columns[len(out)] != c.Name {
					return nil
				}
				out = append(out, c.Name)
			}
			continue
		}
		// a column, alone or under a name of its own: col, col AS x, col x
		n := len(it)
		if n == 3 && it[1].kind == tWord && it[1].low == "as" || n == 2 && it[1].isName() {
			n = 1
		}
		col := ""
		if n == 1 && it[0].isName() {
			for _, exact := range []bool{true, false} {
				for _, c := range t.Cols {
					if col == "" && d.names(it[0], c.Name, exact) {
						col = c.Name
					}
				}
			}
		}
		out = append(out, col)
	}
	if len(out) != len(columns) {
		return nil
	}
	return out
}

// Quote writes a name as driver's SQL needs it: as it is where the engine
// reads it back unchanged, else in the engine's quotes.
func Quote(driver, name string) string { return dialectFor(driver).quote(name) }
