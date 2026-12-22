package db

import (
	"strings"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/explain"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

// AskFirst says whether stmt is one to ask about before it runs on a
// connection with the given confirm_writes (config.Care), and why, in the
// words the question shows: "DELETE with no WHERE". "" is no question.
//
//	risky (the default)  UPDATE or DELETE with no WHERE, a CTE's included
//	                     DROP …, TRUNCATE, ALTER TABLE … DROP [COLUMN]
//	                     EXPLAIN ANALYZE of one of these, which runs it
//	all                  those, and whatever else may write
//	off                  nothing
//
// Risky is about what one keystroke loses and nothing brings back, so it
// is a short list on purpose: a question on every INSERT is one that is
// answered without being read.
func AskFirst(stmt string, d sqlsplit.Dialect, level string) string {
	if level == config.ConfirmOff {
		return ""
	}
	for _, st := range d.Split(stmt) {
		if why := riskOf(st.Text, d); why != "" {
			return why
		}
		if level == config.ConfirmAll && mayWrite(st.Text, d) {
			return "may change the database"
		}
	}
	return ""
}

// riskOf is why one statement is risky, "" when it is not.
func riskOf(stmt string, d sqlsplit.Dialect) string {
	if verbs := d.NoWhere(stmt); len(verbs) > 0 {
		return strings.ToUpper(verbs[0]) + " with no WHERE"
	}
	v := d.Verbs(stmt)
	main := stmt[v.MainAt:]
	switch v.Main {
	case "drop", "truncate":
		return strings.ToUpper(v.Main)
	case "alter":
		if dropsColumn(main, d) {
			return "ALTER … DROP"
		}
	case "explain":
		if inner, analyze, ok := explain.Strip(main); ok && analyze {
			if why := riskOf(inner, d); why != "" {
				return "EXPLAIN ANALYZE runs it: " + why
			}
		}
	}
	return ""
}

// keptByAlter are the words after an ALTER's DROP that lose no rows: a rule
// about the data goes, not the data.
var keptByAlter = map[string]bool{
	"constraint": true, "default": true, "not": true, "expression": true, "identity": true,
	"index": true, "key": true, "primary": true, "foreign": true, "check": true,
}

// dropsColumn reports whether an ALTER drops something that holds data: a
// column, with or without the word COLUMN, or a partition.
func dropsColumn(stmt string, d sqlsplit.Dialect) bool {
	words := d.Words(stmt)
	for i, w := range words {
		if w.Depth == 0 && w.Text == "drop" && !(i+1 < len(words) && keptByAlter[words[i+1].Text]) {
			return true
		}
	}
	return false
}

// mayWrite reports whether a statement may write: anything the read-only
// rule (roVerdictOf) would refuse or leave to the engine. The one
// difference is a statement that only makes its session writable, which
// writes nothing itself.
func mayWrite(stmt string, d sqlsplit.Dialect) bool { return writeVerdict(stmt, d) != roFine }
