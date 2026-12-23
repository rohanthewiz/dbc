package sqlsplit

import (
	"slices"
	"strconv"
	"strings"
)

// Parameters: the places in a statement that stand for a value given when it
// runs (N-371).
//
//	SELECT * FROM orders WHERE id = :id AND placed > :since::date
//	                                ──┬              ───┬──
//	                                 a parameter        a parameter, then a cast
//
// Three spellings are read, whichever the engine's own is: :name, $1, and, on
// MySQL and SQLite, ? (an operator on Postgres). Bind writes them as the engine
// has them. What looks like one and is not:
//
//	x::int                 a cast
//	a[lo:hi], a[:hi]       a slice, inside a subscript's brackets — but
//	                       ARRAY[:a, :b] holds two parameters
//	'10:30', $$ … :x … $$  strings; comments and "quoted:names" too
//	JSON_OBJECT('k':v)     a separator: a parameter does not follow a value
//	loop1:BEGIN            a label, likewise
type Param struct {
	Start, End int    // its bytes in the statement
	Name       string // as it is written, ":id" or "$1"; a bare ? has its number, "?2"
}

// bindable are the statements an engine takes values for. In the others a $1 is
// not one to fill in here: a CREATE FUNCTION's body and a PREPARE have their
// own, given when the function or the plan is used.
var bindable = map[string]bool{"select": true, "with": true, "values": true, "table": true, "insert": true, "update": true,
	"delete": true, "merge": true, "replace": true, "call": true, "explain": true, "describe": true, "desc": true}

// Params is the parameters of one statement, in order.
func (d Dialect) Params(stmt string) []Param {
	if !strings.ContainsAny(stmt, ":$?") || !bindable[FirstKeyword(stmt)] {
		return nil
	}
	if d == Postgres && d.HasKeyword(stmt, "generic_plan") {
		return nil // EXPLAIN (GENERIC_PLAN): a plan for no values is what is asked
	}
	var out []Param
	// open is the brackets the scan is inside: '(' for a parenthesis, 'A' for an
	// array constructor's, '[' for a subscript's
	var open []byte
	in := func() byte {
		if len(open) == 0 {
			return 0
		}
		return open[len(open)-1]
	}
	at, marks := 0, 0
	plain := func(to int) {
		for ; at < to; at++ {
			switch c := stmt[at]; c {
			case '(':
				open = append(open, c)
			case '[':
				before := strings.TrimRight(stmt[:at], " \t\r\n")
				if wordEnds(before, "array") || in() == 'A' && (strings.HasSuffix(before, "[") || strings.HasSuffix(before, ",")) {
					c = 'A'
				}
				open = append(open, c)
			case ')', ']':
				if len(open) > 0 {
					open = open[:len(open)-1]
				}
			}
		}
	}
	for _, t := range d.Lex(stmt) {
		plain(t.Start)
		at = t.End
		if t.Kind != TokParam {
			continue
		}
		p := Param{Start: t.Start, End: t.End, Name: stmt[t.Start:t.End]}
		switch stmt[t.Start] {
		case ':':
			if in() == '[' || t.Start > 0 && endsValue(stmt[t.Start-1]) {
				continue
			}
			for p.End < len(stmt) && (isWordByte(stmt[p.End]) || stmt[p.End] >= 0x80) {
				p.End++ // ":naïve", which the colouring reads as ":na"
			}
			p.Name, at = stmt[p.Start:p.End], p.End
		case '?':
			if d != MySQL && d != SQLite {
				continue
			}
			if marks++; d == SQLite { // which has ?1 too
				for p.End < len(stmt) && isDigit(stmt[p.End]) {
					p.End++
				}
				p.Name, at = stmt[p.Start:p.End], p.End
			}
			if p.Name == "?" {
				p.Name += strconv.Itoa(marks)
			}
		}
		out = append(out, p)
	}
	return out
}

// endsValue reports whether a ':' right after c separates two things rather
// than opening a name.
func endsValue(c byte) bool {
	return isWordByte(c) || c >= 0x80 || strings.IndexByte("'\"`)]", c) >= 0
}

// wordEnds reports whether s ends with the word w, in any case.
func wordEnds(s, w string) bool {
	n := len(s) - len(w)
	return n >= 0 && strings.EqualFold(s[n:], w) && (n == 0 || !isWordByte(s[n-1]))
}

// Bound is a statement as its engine takes it with values: SQL, and in Args the
// name of the parameter each value is for, in the order the driver wants them.
type Bound struct {
	SQL  string
	Args []string
	subs []sub
}

// sub is one parameter's place in the statement and in Bound.SQL.
type sub struct{ from, to, outFrom, outTo int }

// Bind writes stmt's parameters as d's engine has them:
//
//	Postgres, bytdb   $1, $2 …   one for each name, however often it is used
//	SQLite            ?1, ?2 …   the same
//	MySQL             ?          one for each use, its value given again
//
// They are numbered as they come, whatever they were called: Postgres refuses a
// statement with a $2 and no $1.
func (d Dialect) Bind(stmt string, ps []Param) Bound {
	var b Bound
	var sql strings.Builder
	at := 0
	for _, p := range ps {
		sql.WriteString(stmt[at:p.Start])
		at = p.End
		from := sql.Len()
		n := slices.Index(b.Args, p.Name)
		if n < 0 || d == MySQL {
			b.Args = append(b.Args, p.Name)
			n = len(b.Args) - 1
		}
		switch d {
		case MySQL:
			sql.WriteByte('?')
		case SQLite:
			sql.WriteString("?" + strconv.Itoa(n+1))
		default:
			sql.WriteString("$" + strconv.Itoa(n+1))
		}
		b.subs = append(b.subs, sub{p.Start, p.End, from, sql.Len()})
	}
	sql.WriteString(stmt[at:])
	b.SQL = sql.String()
	return b
}

// Offset is where in the statement byte n of b.SQL came from: an engine's error
// is placed in what it was sent. Inside a parameter it is the parameter's start.
func (b Bound) Offset(n int) int {
	shift := 0
	for _, s := range b.subs {
		if n < s.outFrom {
			break
		}
		if n < s.outTo {
			return s.from
		}
		shift = s.to - s.outTo
	}
	return n + shift
}
