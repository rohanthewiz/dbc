package sqlsplit

import "strings"

// NoWhere returns the verbs, "update" or "delete" in order, of the UPDATEs
// and DELETEs in stmt that have no WHERE of their own: the ones that touch
// every row they name. It looks at the main statement and at each CTE body,
// since Postgres lets a CTE write:
//
//	WITH gone AS (DELETE FROM t RETURNING *) SELECT * FROM gone WHERE id = 1
//	              └─ no WHERE of its own ─┘                     └─ the SELECT's
//
// A WHERE counts only when it can be the statement's own (hasWhere). dbc
// asks before running what this returns (N-356), so the two mistakes are
// not alike: a WHERE it fails to see costs a needless question, one it
// takes from a subquery, a comment or a name lets a DELETE of a whole table
// run unasked. Every doubt is settled as "no WHERE".
//
// stmt is one statement, as Split gives it.
func (d Dialect) NoWhere(stmt string) []string {
	v := d.Verbs(stmt)
	var out []string
	look := func(verb string, at int) {
		if (verb == "update" || verb == "delete") && !d.hasWhere(stmt, at) {
			out = append(out, verb)
		}
	}
	for i, verb := range v.CTEs {
		look(verb, v.cteAt[i])
	}
	look(v.Main, v.MainAt)
	return out
}

// hasWhere reports whether the statement that starts at sql[at:] has a
// WHERE clause: a bare word WHERE at the statement's own paren level,
//
//   - before the paren that closes it (a CTE body, a parenthesized main
//     statement), and before a ';' — what follows is another statement;
//   - before RETURNING, which no WHERE follows, and where Postgres takes any
//     word as a column's label (RETURNING id AS where);
//   - not part of a name (t.where, MySQL's one place for an unquoted
//     reserved word), not a label (AS where), and not a variable or a
//     parameter (@where, :where, $where).
//
// Strings, quoted names and comments are passed over as d reads them. A
// MySQL executable comment is too, so a WHERE inside one is not seen.
func (d Dialect) hasWhere(sql string, at int) bool {
	depth := 0
	prev := "" // the token before: a word in lower case, one byte, or "" for a quoted one
	for i := at; i < len(sql); {
		c := sql[i]
		if isSpace(c) {
			i++
			continue
		}
		if k, end := d.commentAt(sql, i); k != noComment {
			i = end // t./* x */where is still one name: prev stands
			continue
		}
		if end := d.codeEnd(sql, i); end > i {
			prev, i = "", end
			continue
		}
		if !isWordByte(c) {
			switch c {
			case '(':
				depth++
			case ')':
				if depth--; depth < 0 {
					return false
				}
			case ';':
				if depth == 0 {
					return false
				}
			}
			prev = sql[i : i+1]
			i++
			continue
		}
		start := i
		for i < len(sql) && (isWordByte(sql[i]) || sql[i] == '$') {
			i++
		}
		word := strings.ToLower(sql[start:i])
		if depth == 0 {
			switch word {
			case "where":
				switch prev {
				case ".", "as", "@", ":", "$":
				default:
					return true
				}
			case "returning":
				return false
			}
		}
		prev = word
	}
	return false
}
