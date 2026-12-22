package sqlsplit

import (
	"slices"
	"strings"
)

// Token classes for syntax highlighting.
//
// This is deliberately the SAME scanner the splitter uses (skipQuoted,
// skipBlockComment, dollarTag…), not a second lexer beside it. The editor
// both colors the buffer and runs "the statement under the cursor"; if the
// two disagreed about where a string or a comment ends, a user would see a
// semicolon drawn as code that the splitter treats as inside a string, and
// the statement that ran would not be the one on screen. One scanner makes
// that impossible.
//
// Like the splitter it is lexical only: a keyword is a word on a fixed list,
// not a parse. Highlighting `select` as a keyword inside an identifier
// position is a cost worth paying for a scanner with no grammar to maintain.

// TokenKind classifies a span of a SQL buffer.
type TokenKind int

const (
	TokText    TokenKind = iota // anything not classified below
	TokKeyword                  // a reserved word
	TokString                   // '…' or a dollar-quoted body
	TokIdent                    // "…" or `…` quoted identifier
	TokNumber                   // a numeric literal
	TokComment                  // -- … or /* … */
	TokParam                    // $1, ?, :name
)

// Token is one classified span, as byte offsets into the buffer.
type Token struct {
	Start, End int
	Kind       TokenKind
}

// Lex classifies every non-text span of sql, read as the Generic dialect
// (Dialect.Lex).
func Lex(sql string) []Token { return Generic.Lex(sql) }

// Lex classifies every non-text span of sql, its strings read as d's engine
// reads them — the reading d.Split gives, so an editor that colors with one
// and runs with the other draws the statement it runs. Spans not covered by
// a token are TokText; returning only the interesting ones keeps the slice
// short for the per-frame redraw that calls this.
func (d Dialect) Lex(sql string) []Token { return d.LexRange(sql, 0, len(sql)) }

// LexRange is Lex over part of sql: the tokens the scan meets from byte
// from until it reaches byte to, with the offsets still into the whole of
// sql. The last token may run past to, as a comment or a string opened
// before it does: the scan finishes the token it is in.
//
// from must be a byte the whole-buffer scan stops at between tokens, or
// the tokens would differ from Lex's: 0, a token's Start, or a line's
// first byte when no token runs over that line's start. An editor that
// colors only the lines it shows resumes there (tui's highlight cache),
// reading the earlier lines no more than it has to. Every rule here looks
// back at most one byte (a :name after a ':', a number after a word), and
// the scan reads that byte from sql itself, so a resumed scan decides as
// the whole one did.
func (d Dialect) LexRange(sql string, from, to int) []Token {
	var out []Token
	d.lexEach(sql, from, to, func(start, end int, k TokenKind) {
		out = append(out, Token{Start: start, End: end, Kind: k})
	})
	return out
}

// lexEach is LexRange's scan, handing each token to emit (never an empty
// one) instead of collecting them: LexRange collects every token, and
// Folds keeps only the few kinds it needs (the spans no bracket is in),
// where building all of them first was most of its cost (N-338).
func (d Dialect) lexEach(sql string, from, to int, yield func(start, end int, k TokenKind)) {
	emit := func(start, end int, k TokenKind) {
		if end > start {
			yield(start, end, k)
		}
	}
	to = min(to, len(sql))
	i := max(from, 0)
	for i < to {
		c := sql[i]
		if k, j := d.commentAt(sql, i); k != noComment {
			// the newline that ends a line comment is not part of it
			end := j
			if k == lineComment && end > i && sql[end-1] == '\n' {
				end--
			}
			// a MySQL executable comment (/*!…*/) is code to the server
			// but drawn as the comment it looks like: one span, so the
			// ; and brackets inside it are hidden here as they are from
			// Split and Folds
			emit(i, end, TokComment)
			i = j
			continue
		}
		switch {
		case c == '\'':
			j := skipQuoted(sql, i, c, d)
			emit(i, j, TokString)
			i = j
		case c == '"', c == '`':
			j := skipQuoted(sql, i, c, d)
			emit(i, j, TokIdent)
			i = j
		case c == '$':
			if tag, ok := d.dollarTag(sql, i); ok {
				j := skipDollarQuoted(sql, i, tag)
				emit(i, j, TokString)
				i = j
				continue
			}
			j := i + 1
			for j < len(sql) && isDigit(sql[j]) {
				j++
			}
			emit(i, j, TokParam)
			i = j
		case c == '?':
			emit(i, i+1, TokParam)
			i++
		case c == ':' && i+1 < len(sql) && isWordByte(sql[i+1]) && !isDigit(sql[i+1]) &&
			(i == 0 || sql[i-1] != ':'):
			// :name is a named parameter; ::type is a Postgres cast and
			// is left as text
			j := i + 1
			for j < len(sql) && isWordByte(sql[j]) {
				j++
			}
			emit(i, j, TokParam)
			i = j
		case isDigit(c) && (i == 0 || !isWordByte(sql[i-1])):
			j := i
			for j < len(sql) && (isDigit(sql[j]) || sql[j] == '.' || sql[j] == 'e' || sql[j] == 'E') {
				j++
			}
			emit(i, j, TokNumber)
			i = j
		case isWordByte(c):
			// a name may hold a $ past its first byte (a$b, on Postgres
			// and MySQL), which is not a parameter in the middle of it
			j := i
			for j < len(sql) && (isWordByte(sql[j]) || sql[j] == '$') {
				j++
			}
			if isKeyword(sql[i:j]) {
				emit(i, j, TokKeyword)
			}
			i = j
		default:
			i++
		}
	}
}

// isKeyword reports whether w is on the keyword list, in any case, without
// allocating. strings.ToLower makes a new string for every word holding a
// capital — every keyword of a SELECT written the usual way — which was
// the lexer's one allocation per token: 0.31 a token, 109k on a 3.5 MB
// migration (N-338). The word is lowered into a buffer on the stack
// instead, and the map is indexed with string(buf[:n]), a conversion the
// compiler does not copy for a map lookup. No keyword is longer than the
// buffer, so a longer word is no keyword.
func isKeyword(w string) bool {
	var buf [24]byte
	if len(w) > len(buf) {
		return false
	}
	for i := 0; i < len(w); i++ {
		c := w[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		buf[i] = c
	}
	return keywords[string(buf[:len(w)])]
}

// keywords is the highlighted vocabulary: the common reserved words of the
// four dialects dbc speaks. Not exhaustive on purpose — a word missing here
// is merely uncolored, while a type name colored as a keyword everywhere it
// appears as a column would be noise.
//
// Of a trigger's own words only TRIGGER and INSTEAD are here (N-344). The
// others are left plain because they are likelier as column names: before
// and after (an audit table's two images of a row), raise, each. The scan
// has no context to tell the two uses apart, and LexRange's promise that a
// resumed scan decides as the whole one did keeps it from looking back for
// a CREATE TRIGGER.
//
// Format re-cases these words too (fmtKeywords is built on this list), so a
// word added here is also upper-cased where it is a bare column's name, as
// key and first are.
var keywords = func() map[string]bool {
	m := map[string]bool{}
	for w := range strings.FieldsSeq(`
		select from where and or not in is null like ilike between exists
		insert into values update set delete returning
		create alter drop table view index sequence schema database if
		trigger instead
		primary key foreign references unique check default constraint
		join inner left right full outer cross on using natural
		group by order having limit offset fetch first next rows only
		union all intersect except distinct as asc desc nulls last
		case when then else end cast
		begin commit rollback transaction savepoint release
		with recursive over partition window
		grant revoke explain analyze vacuum pragma show describe
		true false`) {
		m[w] = true
	}
	return m
}()

// Keywords returns the highlighted vocabulary, sorted. Other highlighters
// (codehl, and through its test the web pane's hl.js) read it from here so
// a SQL keyword is colored the same in the editor and in an answer.
func Keywords() []string {
	out := make([]string, 0, len(keywords))
	for w := range keywords {
		out = append(out, w)
	}
	slices.Sort(out)
	return out
}
