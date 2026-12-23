package workspace

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rohanthewiz/serr"

	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/errtext"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

// Where in a statement its error is (N-370).
//
// An engine that refuses a statement says where in one of three ways, and each
// comes down to a span of the statement for the editors to mark:
//
//	Postgres  a position, in characters       column "nope" … ─► 13 ─┐
//	bytdb     a position in bytes, or a name  pos=9 · column=nope    ├─► From, To
//	MySQL     the rest of the statement       near 'FORM t' at line 2│
//	SQLite    a token, or a name              near "FORM": …       ──┘
//
// A token or a name says where only when the statement has it once. Of two
// `nope`s either may be the wrong one, and a mark on the good one is worse than
// none, so then, as when the engine says nothing of a place (a division by
// zero), the span is the whole statement: in a run of twenty, which one failed
// is still news.
//
// The span is of the statement, not of the editor's text, which may have been
// edited while the statement ran. Find looks the statement up there, each time
// it is drawn: a mark on a statement that was changed since would point at
// something else, so with the first edit in it the mark is gone.

// Spot is where the statement that a run failed on went wrong.
type Spot struct {
	Stmt string // the statement, as it ran
	At   int    // where it was in the editor's text then; -1 when it did not come from there
	Part bool   // it was selected there, so it may be less than a whole statement
	// From and To are the bytes of Stmt the engine points at, Exact, or else
	// its code, past the comments heading it. Caret is where to go to mend it:
	// From, but the end of a statement that ended too soon.
	From, To, Caret int
	Exact           bool
}

// spotOf is where err says stmt is wrong. driver is the connection's.
func spotOf(err error, stmt, driver string) *Spot {
	d := sqlsplit.DialectOf(driver)
	s := &Spot{Stmt: stmt, At: -1, To: len(stmt)}
	if all := d.Split(stmt); len(all) > 0 {
		s.From = all[0].CodeStart
	}
	s.Caret = s.From
	set := func(from, to, caret int) *Spot {
		s.From, s.To, s.Caret, s.Exact = from, to, caret, true
		return s
	}

	p := placeOf(err, stmt, driver)
	toks := wordsOf(stmt, d)
	switch {
	case len(toks) == 0:
	case p.end || p.at >= len(stmt):
		// nothing is there to mark, so the last thing before it is
		last := toks[len(toks)-1]
		return set(last.from, last.to, len(stmt))
	case p.at >= 0:
		// read from there on: a place inside a DO block's body is inside one
		// token of the statement
		rest := wordsOf(stmt[p.at:], d)
		if len(rest) == 0 {
			break
		}
		end := rest[0].to
		for i := 2; i < len(rest) && rest[0].name && rest[i-1].text == "." && rest[i].name && rest[i-1].from == end && rest[i].from == end+1; i += 2 {
			end = rest[i].to // "z.nope" is one name
		}
		return set(p.at+rest[0].from, p.at+end, p.at+rest[0].from)
	case p.near != "":
		at := -1
		for i, t := range toks {
			if t.text == p.near {
				if at >= 0 {
					return s
				}
				at = i
			}
		}
		if at >= 0 {
			return set(toks[at].from, toks[at].to, toks[at].from)
		}
	}
	for _, name := range p.names {
		// "dbc.pets" for what the statement calls pets: without its first
		// parts, one at a time
		for name != "" {
			switch at := nameIn(toks, name, d); len(at) {
			case 0:
			case 1:
				return set(at[0][0], at[0][1], at[0][0])
			default:
				return s
			}
			_, name, _ = strings.Cut(name, ".")
		}
	}
	return s
}

// place is what an error says of where it is.
type place struct {
	at    int      // a byte offset into the statement; -1 for none
	end   bool     // at its end: something is missing there
	near  string   // a token, as the statement has it
	names []string // a column, table or function; the most telling first
}

// What SQLite and MySQL say, whose drivers give the place in the message only.
// modernc's SQLite ends its message with the code: " (1)".
var (
	mysqlNear  = regexp.MustCompile(`(?s)right syntax to use near '(.*)' at line \d+$`)
	sqliteNear = regexp.MustCompile(`(?s)near "(.*)": syntax error|unrecognized token: "(.*)"`)
	sqliteName = regexp.MustCompile(`(?:no such (?:column|table|function|view|index)|ambiguous column name): (.+?)(?: \(\d+\))?$|has no column named (.+?)(?: \(\d+\))?$`)
	mysqlName  = regexp.MustCompile(`^Error \d+ \(\w+\): (?:Unknown column|Column|Table|Unknown table) '(.+?)' |^Error \d+ \(\w+\): (?:FUNCTION|PROCEDURE) (\S+) does not exist`)
)

// placeOf reads an error for its place in stmt.
func placeOf(err error, stmt, driver string) place {
	p := place{at: -1}
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		if pe.Position > 0 {
			// counted in characters, from 1
			p.at = 0
			for n := pe.Position - 1; n > 0 && p.at < len(stmt); n-- {
				_, w := utf8.DecodeRuneInString(stmt[p.at:])
				p.at += w
			}
		}
		return p
	}
	if strings.EqualFold(driver, "bytdb") {
		// its errors carry the place as fields
		var se *serr.SErr
		if !errors.As(err, &se) {
			return p
		}
		f := map[string]string{}
		for kv := range slices.Chunk(se.UserFields(), 2) {
			if len(kv) == 2 && f[kv[0]] == "" { // the innermost, which is bytdb's own
				f[kv[0]] = kv[1]
			}
		}
		if n, e := strconv.Atoi(f["pos"]); e == nil && n >= 0 && n <= len(stmt) {
			p.at, p.end = n, f["got"] == "end of input"
		}
		if col, table := f["column"], f["table"]; col != "" {
			p.names = []string{col}
			if table != "" {
				p.names = []string{table + "." + col}
			}
		} else if table != "" && strings.HasPrefix(errtext.Cause(err), "no such") {
			p.names = []string{table}
		}
		return p
	}

	text := errtext.Cause(err)
	if m := mysqlNear.FindStringSubmatch(text); m != nil {
		// the rest of the statement, or the first 80 characters of it
		switch rest := m[1]; {
		case rest == "":
			p.end = true
		case strings.HasSuffix(stmt, rest):
			p.at = len(stmt) - len(rest)
		case strings.Count(stmt, rest) == 1:
			p.at = strings.Index(stmt, rest)
		}
		return p
	}
	if m := sqliteNear.FindStringSubmatch(text); m != nil {
		p.near = m[1] + m[2]
		return p
	}
	if strings.Contains(text, "incomplete input") {
		p.end = true
		return p
	}
	for _, re := range []*regexp.Regexp{sqliteName, mysqlName} {
		if m := re.FindStringSubmatch(text); m != nil {
			p.names = []string{m[1] + m[2]}
		}
	}
	return p
}

// sqlWord is a piece of a statement's code: a word, a quoted name, a string, a
// number, or one operator.
type sqlWord struct {
	from, to int
	text     string
	name     bool // it can be a name, or a part of one
}

// wordsOf cuts sql into its words, without the comments.
func wordsOf(sql string, d sqlsplit.Dialect) []sqlWord {
	var out []sqlWord
	put := func(from, to int, name bool) { out = append(out, sqlWord{from, to, sql[from:to], name}) }
	plain := func(from, to int) { // code that Lex gives no token
		for i := from; i < to; {
			r, w := utf8.DecodeRuneInString(sql[i:])
			switch {
			case strings.ContainsRune(" \t\r\n\f\v", r):
			case wordRune(r):
				start := i
				for i < to && wordRune(r) {
					i += w
					r, w = utf8.DecodeRuneInString(sql[i:])
				}
				put(start, i, true)
				continue
			case i+2 <= to && slices.Contains(twoCharOps, sql[i:i+2]):
				w = 2
				put(i, i+2, false)
			default:
				put(i, i+w, false)
			}
			i += w
		}
	}
	at := 0
	for _, t := range d.Lex(sql) {
		plain(at, t.Start)
		at = t.End
		if t.Kind != sqlsplit.TokComment {
			put(t.Start, t.End, t.Kind == sqlsplit.TokKeyword || t.Kind == sqlsplit.TokIdent)
		}
	}
	plain(at, len(sql))
	return out
}

var twoCharOps = []string{"||", "<<", ">>", "<=", ">=", "==", "!=", "<>", "->", "::", ":="}

func wordRune(r rune) bool {
	return r == '_' || r == '$' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= utf8.RuneSelf
}

// nameIn is where toks has name, which an engine spells without quotes: as one
// word or quoted name, or in parts ("z.nope").
func nameIn(toks []sqlWord, name string, d sqlsplit.Dialect) (at [][2]int) {
	parts := wordsOf(name, d)
	for i, t := range toks {
		if t.name && strings.EqualFold(unquoted(t.text), name) {
			at = append(at, [2]int{t.from, t.to})
			continue
		}
		if len(parts) < 2 || i+len(parts) > len(toks) {
			continue
		}
		same := true
		for k, p := range parts {
			same = same && strings.EqualFold(unquoted(toks[i+k].text), unquoted(p.text))
		}
		if same {
			at = append(at, [2]int{t.from, toks[i+len(parts)-1].to})
		}
	}
	return at
}

// unquoted is a quoted name without its quotes.
func unquoted(s string) string {
	if n := len(s); n >= 2 && (s[0] == '"' || s[0] == '`') && s[n-1] == s[0] {
		q := s[:1]
		return strings.ReplaceAll(s[1:n-1], q+q, q)
	}
	return s
}

// Find is where the statement is in an editor's text now: of the statements
// there that are the same, the one nearest to where it was when it ran. stmts
// is text, split. Only a selected part is looked for inside a longer one: a
// statement that was added to since is another statement.
func (s *Spot) Find(text string, stmts []sqlsplit.Stmt) (at int, ok bool) {
	for _, st := range stmts {
		if st.Text == s.Stmt && (!ok || abs(st.Start-s.At) < abs(at-s.At)) {
			at, ok = st.Start, true
		}
	}
	if !ok && s.Part && s.At >= 0 && s.At <= len(text) && strings.HasPrefix(text[s.At:], s.Stmt) {
		return s.At, true
	}
	return at, ok
}

func abs(n int) int { return max(n, -n) }

// spotText is an error's text, with the token it is about if it has a place and
// does not say so itself: bytdb's "syntax error" is `syntax error at "FORM"`.
func (s *Spot) spotText(text string) string {
	if s == nil || !s.Exact {
		return text
	}
	if s.Caret == len(s.Stmt) {
		if strings.Contains(text, "end of input") || strings.Contains(text, "incomplete") {
			return text
		}
		return text + " at the end of the statement"
	}
	tok := s.Stmt[s.From:s.To]
	if strings.Contains(strings.ToLower(text), strings.ToLower(unquoted(tok))) || strings.Contains(text, " near '") {
		return text
	}
	return text + ` at "` + Preview(unquoted(tok)) + `"`
}

// offsetsIn is where in ed's text the statements a run picked are, in their
// order: with all, every statement; else the selection's, or the one at the
// caret. nil when a selection is not at the caret, where an editor has it.
func offsetsIn(ed Editor, d sqlsplit.Dialect, all bool) []int {
	starts := func(stmts []sqlsplit.Stmt, base int) (out []int) {
		for _, st := range stmts {
			out = append(out, base+st.Start)
		}
		return out
	}
	if !all && strings.TrimSpace(ed.Selection) != "" {
		for _, at := range []int{ed.Caret - len(ed.Selection), ed.Caret} {
			if at >= 0 && at <= len(ed.Text) && strings.HasPrefix(ed.Text[at:], ed.Selection) {
				return starts(d.Split(ed.Selection), at)
			}
		}
		return nil
	}
	stmts := ed.stmts(d)
	if all || len(stmts) == 0 {
		return starts(stmts, 0)
	}
	i := sqlsplit.IndexAt(stmts, ed.Caret)
	return starts(stmts[i:i+1], 0)
}

// spotFor is the Spot of a run's failure at its statement i, or nil for a run
// that was stopped. from is offsetsIn's, for a run from the editor, and part
// that it was of a selection. bound is the statement as it was sent, whose
// parameters had other names (params.go): the engine's place is in that.
func spotFor(err error, stmts []string, i int, from []int, part bool, driver string, bound sqlsplit.Bound) *Spot {
	if err == nil || errors.Is(err, db.ErrCanceled) || i >= len(stmts) {
		return nil
	}
	s := spotOf(err, bound.SQL, driver)
	s.Stmt, s.From, s.To, s.Caret = stmts[i], bound.Offset(s.From), bound.Offset(s.To), bound.Offset(s.Caret)
	if len(from) == len(stmts) {
		s.At, s.Part = from[i], part
	}
	return s
}
