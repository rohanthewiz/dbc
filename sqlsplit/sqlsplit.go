// Package sqlsplit splits a SQL buffer into individual statements while
// tracking byte offsets, so the editor can run just the statement under the
// cursor.
//
// The scanner understands the lexical constructs that can legally contain a
// semicolon: single-quoted strings, double-quoted and backquoted identifiers,
// line and block comments, and PostgreSQL dollar-quoted bodies. Anything
// else is opaque — it is a splitter, not a parser.
//
// Where a string ends depends on the engine (a backslash escapes on MySQL,
// not on Postgres, SQLite or bytdb), and so does what a comment is (# is one
// on MySQL alone, only Postgres nests /* */), so every scan runs under a
// Dialect: a caller that knows its connection scans as DialectOf(driver)
// does, and the package-level functions are the Generic dialect's — see
// dialect.go and commentAt.
package sqlsplit

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Stmt is one statement found in a buffer.
//
// Comments on their own lines above a statement head it: they are part of
// Text (they run with it, and a caret in them picks it), but CodeStart skips
// them, so an editor's marker can sit beside the code alone.
//
//	SELECT 1; -- note⏎
//	---⏎                 ← Start: Text begins with the header comment
//	SELECT 2;            ← CodeStart: the first byte outside blanks/comments
//
// Only the comments touching the statement head it, though: a blank line
// detaches everything above it. That is how a commented-out statement or a
// note left between queries reads, and running it along with the query
// would put it in the run's log and history as if it belonged there. A
// caret in a detached comment still picks the statement below (IndexAt goes
// by the whole span), as a caret on a blank line does.
//
//	-- CREATE SCHEMA s;⏎  ┐ detached: in the span, not in Text
//	---⏎                  ┘
//	⏎                     ← the blank line that detaches them
//	-- all jobs⏎          ← Start: the comment block touching the code
//	SELECT * FROM jobs;   ← CodeStart
type Stmt struct {
	Text      string // statement text, trimmed, terminating semicolon removed
	Start     int    // byte offset of Text in the buffer
	End       int    // byte offset just past Text in the buffer
	CodeStart int    // byte offset of Text's first code, past any heading comments; Start when there are none

	spanStart int // start of the whole chunk, leading comments/blanks included
	spanEnd   int // end of the whole chunk: its semicolon and that line's trailing remark included
}

// chunk is a raw semicolon-delimited span, before trimming.
//
// end and tail differ only when the semicolon is followed, on its own line,
// by nothing but blanks and comments ("SELECT 1; -- ran at 15:29"). That rest
// of the line is the ended statement's remark: end stays just past the
// semicolon so the statement's text is cut there, while tail runs to the end
// of the line so a caret in the remark still belongs to this statement — and
// the next chunk starts after it rather than claiming it as a header.
//
//	SELECT 1; -- note⏎---⏎SELECT 2;
//	└──────┘                          chunk 1's text
//	└───────┘                         start … end
//	└───────────────┘                 start … tail (what IndexAt matches on)
//	                 └────────────┘   chunk 2, from the newline: "---" heads it
type chunk struct {
	start, end int
	tail       int  // end of the span: end, or past a same-line trailing remark
	term       int  // length of the terminator that ends sql[start:end]: 1 for ;, a DELIMITER's, 0 at the buffer's end
	hasCode    bool // saw something outside whitespace and comments
	cmd        bool // a MySQL DELIMITER command's line (and the comments before it): no code
	custom     bool // scanned under a delimiter of the user's, not ;
	// delim is the terminator in force where the chunk starts, as an index
	// into the scan's table of them (delimTable): ; unless a MySQL
	// DELIMITER command before it changed it. It is all the scan carries
	// from one chunk into the next (see scanFrom), so it is what a scan
	// resumed at this chunk's start needs (Splitting.Edit). An index, not
	// the string: it fits in the padding after the bools, where a string
	// made every chunk 16 bytes bigger and a whole Split of 3.5 MB 8%
	// slower, for a value that is ; in all but MySQL scripts.
	delim uint32
}

// delimTable is the terminators a scan has met, indexed by chunk.delim;
// ";" is always 0. It only ever grows, so an index stays good in every
// later table made from it (Splitting.Edit appends to a clipped copy).
type delimTable []string

// index returns d's index, adding d when it is new.
func (t *delimTable) index(d string) uint32 {
	for i, x := range *t {
		if x == d {
			return uint32(i)
		}
	}
	*t = append(*t, d)
	return uint32(len(*t) - 1)
}

// Split returns the runnable statements in sql, in buffer order, read as
// the Generic dialect (Dialect.Split).
func Split(sql string) []Stmt { return Generic.Split(sql) }

// Split returns the runnable statements in sql, in buffer order, its
// strings read as d's engine reads them. Spans that hold only whitespace or
// comments are dropped.
func (d Dialect) Split(sql string) []Stmt { return d.stmtsOf(sql, scan(sql, d), nil) }

// stmtsOf appends to out the statements of chunks, scanned from sql.
func (d Dialect) stmtsOf(sql string, chunks []chunk, out []Stmt) []Stmt {
	for _, c := range chunks {
		if !c.hasCode {
			continue
		}
		// the terminator, when there is one, ends the span: a ;, or what
		// MySQL's DELIMITER made the terminator
		// MySQL's DELIMITER made the terminator. Blanks are Unicode's
		// (a no-break space pasted from a web page or a chat is one), and
		// the same set is trimmed off Text and counted into its offset:
		// trimmed by TrimSpace but counted by " \t\r\n", a statement led
		// by \v or a no-break space got an offset short of its text, and
		// lost its last bytes (FuzzSplit found it).
		body := strings.TrimRightFunc(sql[c.start:c.end-c.term], unicode.IsSpace)
		text := strings.TrimLeftFunc(body, unicode.IsSpace)
		lead := len(body) - len(text)
		if text == "" {
			continue
		}
		start := c.start + lead
		end := start + len(text)
		// the chunk has code (hasCode), so codeAt stops inside Text; it
		// starts on a token boundary (only blanks were skipped to reach
		// Start), so it cannot mistake a comment's inside for code
		code := codeAt(sql, start, d)
		if code >= end {
			// all its "code" was a Unicode blank the scan counted and the
			// trim took (U+2000 before a comment): nothing to run
			continue
		}
		// drop heading comments a blank line cuts off from the code; start
		// only moves forward, onto a comment or the code itself, so Text
		// stays a trimmed slice of the buffer
		start = headStart(sql, start, code, d)
		out = append(out, Stmt{
			Text:      sql[start:end],
			Start:     start,
			End:       end,
			CodeStart: code,
			spanStart: c.start,
			spanEnd:   c.tail,
		})
	}
	return out
}

// IndexAt returns the index in stmts of the statement the cursor sits in,
// where offset is a byte offset into the same buffer stmts came from. A
// cursor after a statement's semicolon but still on its line, among nothing
// but blanks and comments, belongs to that statement; one in the blank space
// or comments on the lines between two statements belongs to the following
// one; past the last statement it belongs to that last one. It returns -1
// when stmts is empty.
func IndexAt(stmts []Stmt, offset int) int {
	if len(stmts) == 0 {
		return -1
	}
	for i, s := range stmts {
		if offset <= s.spanEnd {
			return i
		}
	}
	return len(stmts) - 1
}

// FirstKeyword returns the leading keyword of a statement, lowercased, with
// any leading comments, whitespace, and open parens skipped. It returns ""
// when the statement holds no keyword.
func FirstKeyword(sql string) string {
	return wordAt(sql, keywordAt(sql, 0, Generic))
}

// ddlVerbs are the leading keywords of the statements IsDDL counts as data
// definition: the ones that change what the database holds as structure, or
// who may use it, rather than the rows in it.
//
// The engines do not agree on the edges, so this is their union:
//
//	CREATE ALTER DROP RENAME COMMENT   DDL everywhere it exists
//	TRUNCATE                           DDL to MySQL (it commits implicitly
//	                                   and cannot be rolled back there);
//	                                   Postgres logs it as data modification
//	GRANT REVOKE                       strictly DCL, but Postgres's
//	                                   log_statement = 'ddl' logs them too
//
// A wider net suits the one caller, a log of schema changes: a TRUNCATE or
// a REVOKE missing from it is worse than one line too many.
var ddlVerbs = map[string]bool{
	"create": true, "alter": true, "drop": true, "rename": true, "comment": true,
	"truncate": true, "grant": true, "revoke": true,
}

// IsDDL reports whether stmt is a data definition statement, by its leading
// keyword (ddlVerbs). It is lexical like the rest of the package, so DDL
// that runs out of sight of the statement's first word — inside a function
// body, a Postgres DO block, an EXECUTE of a string — is not seen.
func IsDDL(stmt string) bool {
	return ddlVerbs[FirstKeyword(stmt)]
}

// catalogVerbs are the leading keywords of the statements ChangesCatalog
// counts: the ones that may change what a catalog read lists — the
// tables, their columns and comments, the schemas (SQLite's ATTACH and
// DETACH add and remove one).
//
// It is not ddlVerbs, which answers another question (what belongs in a
// log of schema changes), and the two differ on purpose at the edges:
//
//	              IsDDL  ChangesCatalog
//	TRUNCATE        ✓         ·          rows go, the table stays
//	GRANT REVOKE    ✓         ·          who may use it, not what exists
//	ATTACH DETACH   ·         ✓          a whole schema comes or goes
var catalogVerbs = map[string]bool{
	"create": true, "alter": true, "drop": true, "rename": true, "comment": true,
	"attach": true, "detach": true,
}

// ChangesCatalog reports whether stmt may change what the database's
// catalog lists, by its leading keyword (catalogVerbs): what a cached
// schema (completion's, a sidebar's table list) is stale after. It is
// lexical as IsDDL is, with the same blind spots: DDL inside a function
// body, a DO block or an EXECUTE is not seen.
func ChangesCatalog(stmt string) bool {
	return catalogVerbs[FirstKeyword(stmt)]
}

// ChangesCatalog is the package's ChangesCatalog read as d reads SQL: a
// Postgres (or bytdb) SELECT whose main statement holds INTO — past any
// CTE list, as Verbs finds it — makes a table (`SELECT … INTO newtable`,
// `INTO TEMP t`), so it changes the catalog too (N-320); the verb alone
// said no, and the new table was missing from the sidebar and completion
// until a refresh. MySQL's and SQLite's SELECT … INTO make no table
// (MySQL's fills variables or a file; SQLite has none), so on those the
// verb decides alone, and a MySQL `SELECT … INTO @v` costs no relist. An
// unknown engine (Generic) counts it: a needless relist is cheap, a
// missing table is not.
func (d Dialect) ChangesCatalog(stmt string) bool {
	if ChangesCatalog(stmt) {
		return true
	}
	if d == MySQL || d == SQLite {
		return false
	}
	v := d.Verbs(stmt)
	return v.Main == "select" && d.HasKeyword(stmt[v.MainAt:], "into")
}

// StmtVerbs is the shape of a statement's verbs: what it does at the top
// level, and — for a WITH — what each of its CTEs does.
type StmtVerbs struct {
	// Main is the leading keyword of the main statement, lowercased. For a
	// WITH it is the verb after the CTE list (`WITH x AS (…) DELETE …` is a
	// "delete"); when that verb cannot be found it stays "with".
	Main string
	// MainAt is the byte offset in sql where Main starts, so a caller can
	// look for a clause (RETURNING, say) in the main statement alone and not
	// pick it up from a CTE body.
	MainAt int
	// CTEs holds the leading keyword of each CTE body, in order. Only
	// Postgres lets a CTE be a write (`WITH d AS (DELETE … RETURNING *)
	// SELECT …`), and that is what this is for: a SELECT that writes.
	CTEs []string
	// cteAt is where each CTE's body starts in sql, for NoWhere.
	cteAt []int
}

// withMainVerbs are the words that can start the statement a CTE list
// introduces. Any of them at the top level of a WITH, outside the CTE bodies,
// is the main statement: none is a word the CTE list itself uses (AS,
// RECURSIVE, [NOT] MATERIALIZED, Postgres's SEARCH … SET and CYCLE … USING),
// and as reserved words none can be an unquoted CTE or column name.
var withMainVerbs = map[string]bool{
	"select": true, "insert": true, "update": true, "delete": true,
	"merge": true, "values": true, "table": true,
}

// Verbs finds the verbs of a statement: the leading keyword, and for a WITH
// the verb of the main statement past the CTE list and the verb of each CTE
// body. Like the rest of the package it is lexical, not a parse: a WITH is
// walked word by word at paren depth 0, skipping strings, quoted identifiers,
// comments and everything inside parentheses.
//
//	WITH [RECURSIVE] name [(cols)] AS [NOT MATERIALIZED] ( body ) , … main
//	                               │                     │              │
//	                  prev word "as" / "materialized"  '(' → CTE verb   │
//	          first withMainVerbs word at depth 0 ─────────────────────┘
//
// A '(' at depth 0 right after a ')' is neither a column list (which follows
// a name) nor a CTE body (which follows AS): it is a parenthesized main
// statement, `WITH x AS (…) (SELECT …)`, and its verb is read inside it.
//
// The package-level Verbs reads strings as the Generic dialect does.
func Verbs(sql string) StmtVerbs { return Generic.Verbs(sql) }

// Verbs is the package-level Verbs with sql's strings read as d's engine
// reads them, so a string ending in a backslash on Postgres cannot hide the
// main verb or a CTE's past its closing quote.
func (d Dialect) Verbs(sql string) StmtVerbs {
	at := keywordAt(sql, 0, d)
	kw := wordAt(sql, at)
	if kw != "with" {
		return StmtVerbs{Main: kw, MainAt: at}
	}
	v := StmtVerbs{Main: kw, MainAt: at}
	var (
		depth      int
		prevWord   string // the last depth-0 word, "" once any other token follows it
		afterClose bool   // the last depth-0 token was a ')'
	)
	i := at + len(kw)
	for i < len(sql) {
		c := sql[i]
		k, end := d.commentAt(sql, i)
		switch {
		case isSpace(c):
			i++
			continue // whitespace does not change what came before
		case k == lineComment, k == blockComment:
			i = end
			continue // nor does a comment
		case k == execComment:
			i = end // code, though no word: it ends what came before
		case c == '\'', c == '"', c == '`':
			i = skipQuoted(sql, i, c, d)
		case c == '$':
			if tag, ok := d.dollarTag(sql, i); ok {
				i = skipDollarQuoted(sql, i, tag)
			} else {
				i++
			}
		case c == '(':
			if depth == 0 {
				switch {
				case prevWord == "as" || prevWord == "materialized":
					body := keywordAt(sql, i+1, d)
					v.CTEs, v.cteAt = append(v.CTEs, wordAt(sql, body)), append(v.cteAt, body)
				case afterClose:
					// a parenthesized main statement; a nested WITH in it
					// has its own CTE list, so read it the same way
					inner := d.Verbs(sql[i:])
					v.Main, v.MainAt = inner.Main, i+inner.MainAt
					v.CTEs = append(v.CTEs, inner.CTEs...)
					for _, at := range inner.cteAt {
						v.cteAt = append(v.cteAt, i+at)
					}
					return v
				}
			}
			depth++
			i++
		case c == ')':
			depth--
			i++
			if depth == 0 {
				prevWord, afterClose = "", true
				continue
			}
		case isWordByte(c):
			start := i
			for i < len(sql) && isWordByte(sql[i]) {
				i++
			}
			if depth == 0 {
				w := strings.ToLower(sql[start:i])
				if withMainVerbs[w] {
					v.Main, v.MainAt = w, start
					return v
				}
				prevWord, afterClose = w, false
				continue
			}
		default:
			i++
		}
		if depth == 0 {
			prevWord, afterClose = "", false
		}
	}
	return v
}

// keywordAt returns the offset of the first keyword at or after i, skipping
// whitespace, comments (as d reads them) and open parens as FirstKeyword
// does; len(sql) when there is none. It stops at an executable comment,
// which is code, though not a keyword: the word there is "".
func keywordAt(sql string, i int, d Dialect) int {
	for i < len(sql) {
		if isSpace(sql[i]) || sql[i] == '(' {
			i++
			continue
		}
		end := d.skippedCommentAt(sql, i)
		if end == i {
			return i
		}
		i = end
	}
	return len(sql)
}

// codeAt returns the offset of the first byte at or after i that is neither
// whitespace nor inside a comment the engine skips; len(sql) when there is
// none. Unlike keywordAt it stops at an open paren, which is code: a
// statement such as `(SELECT 1) UNION (SELECT 2)` starts there.
func codeAt(sql string, i int, d Dialect) int {
	for i < len(sql) {
		if isSpace(sql[i]) {
			i++
			continue
		}
		end := d.skippedCommentAt(sql, i)
		if end == i {
			return i
		}
		i = end
	}
	return len(sql)
}

// headStart returns where a statement's heading comments begin, given that
// sql[i:code] holds only blanks and comments, i is on a non-blank, and code
// is the statement's first code: the first comment after the last blank line
// in that run, or code when a blank line sits right above it. A blank line
// is one holding only whitespace outside any comment, so an empty line
// inside a block comment does not detach anything.
//
//	-- a⏎        i (on a non-blank, so its line is never blank)
//	⏎            blank: cut
//	-- b⏎        first comment after a cut → head
//	SELECT 1     code
//
// The walk tracks whether the line so far is empty. A line comment eats its
// own newline, so the line after it starts empty; a block comment leaves
// the walk on the line it closes on, which then holds content.
func headStart(sql string, i, code int, d Dialect) int {
	head := i
	empty := false // the current line holds nothing but whitespace so far
	cut := false   // a blank line has passed since the last comment
	for i < code {
		switch k, end := d.commentAt(sql, i); {
		case sql[i] == '\n':
			if empty {
				cut = true
			}
			empty = true
			i++
		case isSpace(sql[i]):
			i++
		case k == lineComment, k == blockComment:
			if cut {
				head, cut = i, false
			}
			i, empty = end, k == lineComment
		default:
			return head // not reached: only blanks and comments precede code
		}
	}
	if cut {
		return code
	}
	return head
}

// wordAt returns the word starting at i, lowercased ("" when there is none).
func wordAt(sql string, i int) string {
	end := i
	for end < len(sql) && isWordByte(sql[end]) {
		end++
	}
	return strings.ToLower(sql[i:end])
}

// HasKeyword reports whether word (lowercase) appears as a bare keyword in
// sql: a whole word, in any case, outside strings, quoted identifiers,
// comments, and dollar-quoted bodies. So `RETURNING id` counts, while
// 'returning' in a string literal, "returning" as a quoted column name, or
// -- returning in a comment does not.
//
// Words that are plainly not keywords are skipped too: one right after a
// '.' is part of a qualified name (t.returning), and one right after ':' or
// '@' is a named parameter or variable (:returning, @returning). Past that it
// is lexical like the rest of the package — a keyword used unquoted as an
// identifier would still count, which the dialects dbc speaks mostly forbid
// for reserved words anyway.
//
// The package-level HasKeyword reads strings as the Generic dialect does.
func HasKeyword(sql, word string) bool { return Generic.HasKeyword(sql, word) }

// HasKeyword is the package-level HasKeyword with sql's strings and
// comments read as d's engine reads them: on Postgres, `VALUES ('a\')
// RETURNING id` has its RETURNING outside the string, where the Generic
// reading would have the string run on over it.
//
// A MySQL executable comment (/*!…*/) is passed over whole, as a comment
// is: its body is code to the server, but no caller looks there for a word
// (the one asked about is RETURNING, which MySQL lacks and MariaDB's dumps
// do not hide in one).
func (d Dialect) HasKeyword(sql, word string) bool {
	i := 0
	for i < len(sql) {
		c := sql[i]
		if k, end := d.commentAt(sql, i); k != noComment {
			i = end
			continue
		}
		switch {
		case c == '\'', c == '"', c == '`':
			i = skipQuoted(sql, i, c, d)
		case c == '$':
			if tag, ok := d.dollarTag(sql, i); ok {
				i = skipDollarQuoted(sql, i, tag)
				continue
			}
			// a placeholder such as $1: step past its digits so they are
			// not read as the start of a word
			i++
			for i < len(sql) && isDigit(sql[i]) {
				i++
			}
		case isWordByte(c):
			start := i
			for i < len(sql) && isWordByte(sql[i]) {
				i++
			}
			if start > 0 {
				// a$returning is one name, and $returning a parameter
				if p := sql[start-1]; p == '.' || p == ':' || p == '@' || p == '$' {
					continue
				}
			}
			if i-start == len(word) && strings.EqualFold(sql[start:i], word) {
				return true
			}
		default:
			i++
		}
	}
	return false
}

// scan cuts sql into semicolon-delimited chunks, its strings and comments
// read as d's engine reads them.
//
// A ; ends a statement except where the statement's own text holds it: in
// a trigger's, routine's or event's BEGIN … END body, or a rule's ( … )
// action list (body, in body.go). On MySQL the client's DELIMITER command
// changes what ends one, as the mysql client does: from the command's line
// on, only the new delimiter does, and a ; is plain text —
//
//	DELIMITER //                                 a chunk with no code: dropped
//	CREATE PROCEDURE p() BEGIN SELECT 1; END //  one statement, // removed
//	DELIMITER ;                                  back to ;
func scan(sql string, d Dialect) []chunk {
	tab := delimTable{";"}
	out, _ := scanFrom(sql, d, 0, ";", &tab, nil)
	return out
}

// scanFrom is scan begun at from, a chunk's start, with delim the
// terminator in force there — scan itself is scanFrom(sql, d, 0, ";",
// a fresh table, nil). Each chunk's terminator goes into tab (chunk.delim).
//
// A chunk's start is a clean break: the scan holds nothing there but the
// terminator. hasCode is false and the body tracker reset (cut does both),
// and every token before it ended before it. So a scan resumed at any
// chunk's start with that chunk's delim makes the same chunks from there
// on as the scan from the top did, which is what lets Splitting.Edit
// split again only around an edit.
//
// rejoin, when set, is asked at each chunk start the scan reaches past
// from (start, the delimiter in force) whether the chunks from there on
// are known already. When it says yes the scan stops and reports
// stopped; the caller supplies the rest.
func scanFrom(sql string, d Dialect, from int, delim string, tab *delimTable, rejoin func(start int, delim string) bool) (out []chunk, stopped bool) {
	var (
		start   = from
		hasCode bool
		i       = from
		b       body // the statement's body, if it has one
	)
	// a UTF-8 byte order mark, which Windows editors put at the head of a
	// saved .sql file, is no code: kept in, it heads the first statement,
	// which every engine then refuses (and FirstKeyword reads as no
	// keyword, so it is classed as a write). It stays outside every chunk.
	if from == 0 && strings.HasPrefix(sql, bom) {
		start, i = len(bom), len(bom)
	}
	// the terminator in force now, and where the current chunk began, by
	// their index in tab: looked up when a DELIMITER command changes it,
	// not per chunk
	cur := tab.index(delim)
	startDelim := cur
	// emit appends a chunk ending at end (its span ending at tail) and
	// begins the next one at tail, asking rejoin whether it is known
	emit := func(c chunk) {
		c.start, c.delim = start, startDelim
		out = append(out, c)
		start, hasCode, i = c.tail, false, c.tail
		startDelim = cur
		b.reset()
		if rejoin != nil && rejoin(start, delim) {
			stopped = true
		}
	}
	// cut ends the chunk at i, just past its terminator of term bytes, and
	// starts the next one past the terminator's same-line remark. The
	// remark holds no terminator that could end a statement (its comments
	// were skipped whole), so the scan resumes past it.
	cut := func(term int) {
		emit(chunk{end: i, tail: remarkEnd(sql, i, d), term: term, hasCode: hasCode, custom: delim != ";"})
	}
	for i < len(sql) && !stopped {
		c := sql[i]
		// a delimiter of the user's ends a statement wherever it stands
		// outside a string or a comment, body or no body, and it is looked
		// for first, as the mysql client does: $$ or // there is no quote
		if delim != ";" && strings.HasPrefix(sql[i:], delim) {
			i += len(delim)
			cut(len(delim))
			continue
		}
		if k, end := d.commentAt(sql, i); k != noComment {
			// an executable comment is code (and holds no ; that ends a
			// statement); the others are skipped as blanks are
			if k == execComment {
				hasCode = true
				b.code()
			}
			i = end
			continue
		}
		// the client's DELIMITER command: the first thing on its line, with
		// nothing of a statement before it. Its line is a chunk with no
		// code, which Split drops — it is the client's, never sent.
		if d == MySQL && !hasCode && (c == 'd' || c == 'D') && atLineStart(sql, i) {
			if nd, next, ok := delimiterCmd(sql, i); ok {
				// the command's chunk began under the old terminator
				// (startDelim, which emit records); the chunk after it
				// begins under the new one
				delim, cur = nd, tab.index(nd)
				emit(chunk{end: next, tail: next, cmd: true})
				continue
			}
		}
		switch c {
		case '\'', '"', '`':
			i = skipQuoted(sql, i, c, d)
			hasCode = true
			b.code()
		case '$':
			if tag, ok := d.dollarTag(sql, i); ok {
				i = skipDollarQuoted(sql, i, tag)
			} else {
				i++ // a placeholder such as $1
			}
			hasCode = true
			b.code()
		case ';':
			i++
			if delim != ";" || b.holds() {
				// plain text under another delimiter, or inside a body
				hasCode = true
				continue
			}
			cut(1)
		case '(':
			hasCode = true
			b.open()
			i++
		case ')':
			hasCode = true
			b.close()
			i++
		default:
			switch {
			case isWordByte(c):
				// a word, read whole for the body's sake; a $ past its
				// first byte is part of it (a$b), as dollarTag reads it —
				// up to a delimiter of the user's, which ends it as it
				// would anything else (END$$ under DELIMITER $$)
				j := i + 1
				for j < len(sql) && (isWordByte(sql[j]) || sql[j] == '$') {
					if delim != ";" && strings.HasPrefix(sql[j:], delim) {
						break
					}
					j++
				}
				if b.active() {
					qualified := i > 0 && strings.IndexByte(".:@$", sql[i-1]) >= 0
					b.word(sql, i, j, qualified, d, delim)
				}
				hasCode, i = true, j
			case isSpace(c):
				i++
			default:
				hasCode = true
				b.code()
				i++
			}
		}
	}
	if !stopped && start < len(sql) {
		out = append(out, chunk{start: start, end: len(sql), tail: len(sql), hasCode: hasCode, custom: delim != ";", delim: startDelim})
	}
	return out, stopped
}

// bom is the UTF-8 byte order mark, U+FEFF.
const bom = "\uFEFF"

// remarkEnd returns where the trailing remark after a semicolon ends, where i
// is just past the semicolon: the end of the line (before its newline, so a
// caret at the start of the next line is not in it) when the rest of the line
// holds only blanks and comments, else i itself — code on the same line
// starts the next statement there, and any comment before that code is the
// next statement's, as it was before.
//
// A block comment that opens on the line counts even when it closes on a
// later one: it started as a remark on this statement, and what decides is
// the line it closes on. The end of the buffer ends the line too, which
// covers an unterminated comment. An executable comment (MySQL's /*!…*/) is
// code, so it starts the next statement as any other code would.
func remarkEnd(s string, i int, d Dialect) int {
	j := i
	for j < len(s) {
		switch k, end := d.commentAt(s, j); {
		case s[j] == '\n':
			return j
		case s[j] == ' ', s[j] == '\t', s[j] == '\r', s[j] == '\v', s[j] == '\f':
			j++
		case k == lineComment:
			// a line comment runs to the newline, which ends the remark
			// (end is past it; the remark stops before it)
			if end > j && s[end-1] == '\n' {
				return end - 1
			}
			return end
		case k == blockComment:
			j = end
		default:
			return i // code follows on the same line
		}
	}
	return len(s)
}

// commentKind is what commentAt found at an offset.
type commentKind uint8

const (
	noComment    commentKind = iota
	lineComment              // -- …, or # … on MySQL; runs to the end of the line
	blockComment             // /* … */
	// execComment is MySQL's executable comment, /*!…*/ (with or without a
	// version after the !) or MariaDB's /*M!…*/: comment syntax, but the
	// server runs what is inside. mysqldump writes its session settings
	// that way (`/*!40101 SET NAMES utf8mb4 */;`), so a scanner that skipped
	// one as a comment would find no code in that statement and drop it.
	// Every scanner here treats one as a single opaque piece of code: it
	// gives its statement code, is never a heading comment or a remark, and
	// holds no semicolon that ends a statement. That last is what dumps
	// need: their trigger bodies sit inside /*!50003 … */, inner ; and all.
	execComment
)

// commentAt reports the comment, if any, that opens at s[i] as d's engine
// reads comments, and the offset just past it: past the newline for a line
// comment, len(s) for a comment left open.
//
// The engines part on three points, and getting the first wrong is what
// made this per-dialect. A scanner that misses a comment the server skips
// can cut a statement at a ; inside it, and the piece before the cut runs
// on its own — `DELETE FROM t # old; …⏎WHERE id = 1` would delete every
// row — while one that sees a comment the server does not only merges two
// statements, which the server then refuses.
//
//	            # …        /* /* */ */      /*!…*/  /*M!…*/
//	MySQL       comment    first */ ends    code    code
//	Postgres    operator   nests            —       —
//	SQLite      (error)    first */ ends    —       —
//	bytdb       (error)    first */ ends    —       —
//	Generic     operator   nests            —       —
//
// Generic keeps the reading every scan had before dialects (no #, nesting)
// for the same reason it keeps the backslash rule: it is what the package
// functions give a caller with no engine to name, and # is an operator to
// Postgres (`a # b`, `j #> '{a}'`). A dash pair is a comment on every
// engine here, MySQL included, though MySQL's server wants a blank or a
// control byte after it: a `--x` the scanner takes for a comment can only
// merge two statements, never cut one, and it keeps the commented-out line
// with no space after its dashes working as it does in the mysql client.
func (d Dialect) commentAt(s string, i int) (commentKind, int) {
	switch s[i] {
	case '-':
		if i+1 < len(s) && s[i+1] == '-' {
			return lineComment, skipLineComment(s, i)
		}
	case '#':
		if d == MySQL {
			return lineComment, skipLineComment(s, i)
		}
	case '/':
		if i+1 < len(s) && s[i+1] == '*' {
			if d == MySQL && (strings.HasPrefix(s[i+2:], "!") || strings.HasPrefix(s[i+2:], "M!")) {
				return execComment, skipExecComment(s, i, d)
			}
			return blockComment, d.skipBlockComment(s, i)
		}
	}
	return noComment, i
}

// skippedCommentAt is commentAt for the scanners that pass over comments
// as they pass over blanks: it reports the end of a comment the engine
// skips at s[i] (a line or block comment, never an executable one, which
// is code), or i when there is none.
func (d Dialect) skippedCommentAt(s string, i int) int {
	if k, end := d.commentAt(s, i); k == lineComment || k == blockComment {
		return end
	}
	return i
}

func skipLineComment(s string, i int) int {
	if nl := strings.IndexByte(s[i:], '\n'); nl >= 0 {
		return i + nl + 1
	}
	return len(s)
}

// skipBlockComment returns the offset past the /* … */ opening at s[i].
// Only Postgres nests them (and Generic, whose reading is Postgres's): on
// MySQL, SQLite and bytdb the first */ closes the comment, so
// `/* see /* note */ DELETE …` has its DELETE outside it there, where a
// nesting scan would read the rest of the buffer as a comment left open.
func (d Dialect) skipBlockComment(s string, i int) int {
	nests := d == Postgres || d == Generic
	depth := 0
	for i < len(s) {
		switch {
		case s[i] == '/' && i+1 < len(s) && s[i+1] == '*' && (nests || depth == 0):
			depth++
			i += 2
		case s[i] == '*' && i+1 < len(s) && s[i+1] == '/':
			i += 2
			if depth--; depth == 0 {
				return i
			}
		default:
			i++
		}
	}
	return len(s) // unterminated
}

// skipExecComment returns the offset past the executable comment (/*!…*/
// or /*M!…*/) opening at s[i]. Its body is code to the server, which reads
// its strings and names as anywhere else, so a */ inside one of them does
// not close it; nothing else in the body is looked at.
func skipExecComment(s string, i int, d Dialect) int {
	for i += 2; i < len(s); {
		switch c := s[i]; {
		case c == '\'', c == '"', c == '`':
			i = skipQuoted(s, i, c, d)
		case c == '*' && i+1 < len(s) && s[i+1] == '/':
			return i + 2
		default:
			i++
		}
	}
	return len(s) // unterminated
}

// skipQuoted consumes a quoted run starting at the opening quote. A doubled
// quote is an embedded quote in every dialect we speak. A backslash escapes
// the byte after it only where d's engine says so (backslashEscapes): in
// every '…' on MySQL and Generic, in an E'…' on Postgres and bytdb, nowhere
// on SQLite — so 'a\' ends at its quote on Postgres and runs on past it on
// MySQL, as each engine reads it.
func skipQuoted(s string, i int, q byte, d Dialect) int {
	esc := d.backslashEscapes(s, i, q)
	for i++; i < len(s); i++ {
		switch {
		case esc && s[i] == '\\' && i+1 < len(s):
			i++
		case s[i] == q:
			if i+1 < len(s) && s[i+1] == q {
				i++
				continue
			}
			return i + 1
		}
	}
	return len(s) // unterminated
}

// dollarTag reports whether a PostgreSQL dollar-quote tag ($$ or $tag$) opens
// at i, as opposed to a positional parameter such as $1.
//
// Only Postgres has dollar quotes (and Generic, whose reading is Postgres's
// in everything but the backslash). Elsewhere a $ is something else, and
// reading a quote into it hides every ; up to a closing tag that is not
// coming, merging the statements after it:
//
//	MySQL    a$b$c is one name ($ is a name byte); DELIMITER $$ ends a
//	         statement (N-248)
//	SQLite   $name is a parameter
//	bytdb    $1 is a parameter, as on Postgres; its lexer has no quote
//
// Nor does a $ open one inside a name, on Postgres either: a$b$c is one
// identifier there (a name may hold a $ past its first byte), and Postgres
// reads a dollar quote only where a token starts.
func (d Dialect) dollarTag(s string, i int) (string, bool) {
	if d != Postgres && d != Generic {
		return "", false
	}
	// a$b: the $ continues the name — and so does every $ of a run after
	// one (a$$$), as a word is read (FuzzSplit found 0$$$ read as one word
	// by the scan and as 0, $ and a quote by Lex)
	// A byte past ASCII counts as a name's too: Postgres takes UTF-8
	// letters into names (é$$ is one), as the formatter does (fmtWordByte)
	// — FuzzFormat found the two parting on one.
	k := i
	for k > 0 && s[k-1] == '$' {
		k--
	}
	if k > 0 && (isWordByte(s[k-1]) || s[k-1] >= utf8.RuneSelf) {
		return "", false
	}
	j := i + 1
	if j < len(s) && isDigit(s[j]) {
		return "", false // $1, $2, …
	}
	for j < len(s) && isWordByte(s[j]) {
		j++
	}
	if j < len(s) && s[j] == '$' {
		return s[i : j+1], true
	}
	return "", false
}

func skipDollarQuoted(s string, i int, tag string) int {
	body := i + len(tag)
	if end := strings.Index(s[body:], tag); end >= 0 {
		return body + end + len(tag)
	}
	return len(s) // unterminated
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\v' || c == '\f'
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isWordByte(c byte) bool {
	return c == '_' || isDigit(c) ||
		(c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
