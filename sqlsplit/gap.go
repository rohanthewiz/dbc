package sqlsplit

import (
	"strings"
	"unicode"
)

// Gap is what to put between sql, a whole buffer, and a statement appended to
// it, for the two to be two statements with a blank line between them: "" for
// a blank buffer, line ends alone after a finished statement or after nothing
// but comments, and otherwise a semicolon first. That goes on a line of its own
// when the buffer ends in a comment, or the comment would hold it:
//
//	SELECT 1 -- note;          SELECT 1 -- note
//	                           ;
//	CREATE INDEX …             CREATE INDEX …
//	(one statement)            (two)
//
// The browser has the same rule over its own lexer (hl.js dbc.sqlGap);
// testdata/gap.json holds the cases that both are tested with.
func (d Dialect) Gap(sql string) string {
	if strings.TrimSpace(sql) == "" {
		return ""
	}
	nl := "\n\n"
	if strings.HasSuffix(sql, "\n") {
		nl = "\n"
	}
	// back over the comments that end the buffer, to the last of its code
	code, toks, remark := strings.TrimRightFunc(sql, unicode.IsSpace), d.Lex(sql), false
	for len(toks) > 0 && code != "" {
		last := toks[len(toks)-1]
		if last.Kind != TokComment || last.End < len(code) || runs(sql[last.Start:last.End]) {
			break
		}
		code, toks, remark = strings.TrimRightFunc(sql[:last.Start], unicode.IsSpace), toks[:len(toks)-1], true
	}
	switch {
	case code == "" || strings.HasSuffix(code, ";"):
		return nl
	case remark && nl == "\n\n":
		return "\n;" + nl
	}
	return ";" + nl
}

// runs reports whether comment is one that MySQL executes: /*!…*/, and
// MariaDB's /*M!…*/.
func runs(comment string) bool {
	return strings.HasPrefix(comment, "/*!") || strings.HasPrefix(comment, "/*M!")
}
