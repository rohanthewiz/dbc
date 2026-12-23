package workspace

import (
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/rohanthewiz/dbc/errtext"
	"github.com/rohanthewiz/dbc/sqlsplit"
	"github.com/rohanthewiz/dbc/userdata"
)

// Values for a statement's parameters (N-371).
//
// A statement with :name or $1 in it (sqlsplit.Params) cannot run without a
// value for each, so running one from the editor is a question first, in the way
// of Ask and before it:
//
//	RunAsked(ed, all, Answers{}) ─► Refusal{NeedsValues, Params: the fields}
//	      ▲                               │ the UI's form, last values filled in
//	      └── Answers{Values} ────────────┘
//	              │
//	              ├─► risky? Refusal{NeedsOK, Ask} ─► Answers{Values, OK} ─┐
//	              ▼                                                        ▼
//	      the engine's own placeholders and the values beside them, bound by the
//	      driver: a value is never pasted into the SQL, so no quote in it can
//	      end a string
//
// The text everybody sees stays the user's: the history, the result tab and its
// rerun have ":id", and the tab keeps the values, so that a rerun, "Get more"
// and "Export all rows" ask again the very question they are of.
//
// The last values are remembered per console, in a file beside it that goes
// where it goes (userdata.ConsoleValues), and for a text that is no console's
// per connection, as long as the workspace lives.

// Answers are a user's to the questions of a run: none at first, then what the
// Refusal asked for, added to what was there.
type Answers struct {
	OK     string            // the Ask's Key: yes, run it
	Values map[string]string // by ParamField.Key
}

// ParamAsk is the question for a statement's values: a form.
type ParamAsk struct {
	Title  string       `json:"title"`
	Fields []ParamField `json:"fields"`
	Yes    string       `json:"yes"` // the button that goes on
	Hint   string       `json:"hint"`
}

// ParamField is one value to give.
type ParamField struct {
	Key   string `json:"key"`   // names it in Answers.Values
	Label string `json:"label"` // ":id", "$1 of statement 2"
	Value string `json:"value"` // the last one given in this console, "" for none
}

// paramHint says how a value is read (bindValue).
const paramHint = "5 is a number · NULL is null · anything else is text, and so is '5'"

// refusal is a as the error RunAsked returns.
func (a *ParamAsk) refusal() *Refusal {
	var names []string
	for _, f := range a.Fields {
		names = append(names, f.Label)
	}
	r := refuse(NeedsValues, Info, "not run, it needs a value for %s", strings.Join(names, ", "))
	r.Params = a
	return r
}

// stmtValues are the values one statement runs with, by its parameters' names;
// nil for one without parameters.
type stmtValues map[string]string

// String is them as a line shows them: ":id = 5, :name = O'Brien".
func (v stmtValues) String() string {
	var out []string
	for _, k := range slices.Sorted(maps.Keys(v)) {
		out = append(out, k+" = "+Preview(v[k]))
	}
	return strings.Join(out, ", ")
}

// ValuesText is a history entry's values as a line shows them.
func ValuesText(v map[string]string) string { return stmtValues(v).String() }

// valuesFor is the values of each of stmts, in order, out of ans, or the
// question for them when any is missing. yes is the form's button. nil and nil
// when no statement has a parameter.
//
// A name is one value however many of the statements have it. A number is a
// statement's own: $1 of the second has nothing to do with $1 of the first.
func (w *Workspace) valuesFor(ed Editor, stmts []string, d sqlsplit.Dialect, ans Answers, yes string) ([]stmtValues, *ParamAsk) {
	var fields []ParamField
	vals := make([]stmtValues, len(stmts))
	seen, missing := map[string]bool{}, false
	for i, st := range stmts {
		for _, p := range d.Params(st) {
			key, label := p.Name, p.Name
			if p.Name[0] != ':' && len(stmts) > 1 {
				key, label = fmt.Sprintf("%s@%d", p.Name, i+1), fmt.Sprintf("%s of statement %d", p.Name, i+1)
			}
			// a blank is a value not given yet, so that an Enter too many does
			// not bind an empty string: that one is typed as ''
			v := ans.Values[key]
			missing = missing || v == ""
			if vals[i] == nil {
				vals[i] = stmtValues{}
			}
			vals[i][p.Name] = v
			if !seen[key] {
				seen[key] = true
				fields = append(fields, ParamField{Key: key, Label: label, Value: v})
			}
		}
	}
	if len(fields) == 0 {
		return nil, nil
	}
	if !missing {
		return vals, nil
	}
	last := w.lastValues(ed)
	for i := range fields {
		if f := &fields[i]; f.Value == "" {
			name, _, _ := strings.Cut(f.Key, "@")
			f.Value = last[name]
		}
	}
	title := "Values for the statement"
	if len(stmts) > 1 {
		title = "Values for the statements"
	}
	return nil, &ParamAsk{Title: title, Fields: fields, Yes: yes, Hint: paramHint}
}

// lastValues are the values last given in ed's console, by name.
func (w *Workspace) lastValues(ed Editor) map[string]string {
	if ed.Console != "" {
		return userdata.LoadConsoleValues(ed.Console)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return maps.Clone(w.params[w.active])
}

// keepValues remembers what a run was given. A file that cannot be written is
// told once, as the history's is: the run goes on.
func (w *Workspace) keepValues(ed Editor, vals []stmtValues) (Note, bool) {
	all := map[string]string{}
	for _, v := range vals {
		maps.Copy(all, v)
	}
	if len(all) == 0 {
		return Note{}, false
	}
	if ed.Console != "" {
		err := userdata.SaveConsoleValues(ed.Console, all)
		w.mu.Lock()
		defer w.mu.Unlock()
		if err == nil || w.valuesWarned {
			return Note{}, false
		}
		w.valuesWarned = true
		return notef(Warn, "the values are not being saved for the next time: %s", errtext.ForLog(err)), true
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.params == nil {
		w.params = map[string]map[string]string{}
	}
	if w.params[w.active] == nil {
		w.params[w.active] = map[string]string{}
	}
	maps.Copy(w.params[w.active], all)
	return Note{}, false
}

// bindStmt is stmt as d's engine takes it, and the values for its driver. With
// no values it is stmt itself: a parameter in it is then the engine's to refuse.
func bindStmt(stmt string, v stmtValues, d sqlsplit.Dialect) (b sqlsplit.Bound, args []any) {
	if len(v) == 0 {
		return sqlsplit.Bound{SQL: stmt}, nil
	}
	b = d.Bind(stmt, d.Params(stmt))
	for _, name := range b.Args {
		args = append(args, bindValue(v[name], d))
	}
	return b, args
}

var (
	intValue     = regexp.MustCompile(`^-?(0|[1-9][0-9]*)$`) // "007" is a code, not a number
	decimalValue = regexp.MustCompile(`^-?(0|[1-9][0-9]*)?\.[0-9]+([eE][-+]?[0-9]+)?$|^-?(0|[1-9][0-9]*)[eE][-+]?[0-9]+$`)
)

// bindValue is a typed value as d's driver takes it. It is read as SQL would
// read it: NULL, a number, true and false, and 'text' in quotes; what is none of
// these is text without its quotes, which is how one types a name or a date.
//
// Postgres works out each parameter's type itself, from where it stands, and
// reads the value's text by it: "5" is a number there for a number's column and
// text for a text's. So it gets the text, and only NULL is not one. The others
// go by the type they are given (length(s) = '5' is false on SQLite).
func bindValue(s string, d sqlsplit.Dialect) any {
	t := strings.TrimSpace(s)
	if strings.EqualFold(t, "null") {
		return nil
	}
	if n := len(t); n >= 2 && t[0] == '\'' && t[n-1] == '\'' {
		return strings.ReplaceAll(t[1:n-1], "''", "'")
	}
	if d == sqlsplit.Postgres {
		return s
	}
	switch {
	case intValue.MatchString(t):
		if n, err := strconv.ParseInt(t, 10, 64); err == nil {
			return n
		}
	case decimalValue.MatchString(t):
		// a decimal is exact as text on MySQL, which reads it as one; SQLite's
		// numbers are floats anyway
		if f, err := strconv.ParseFloat(t, 64); err == nil && d != sqlsplit.MySQL && !math.IsInf(f, 0) {
			return f
		}
	case strings.EqualFold(t, "true"):
		return true
	case strings.EqualFold(t, "false"):
		return false
	}
	return s
}

// withValues is " · :id = 5" after a statement in the log, "" without values.
func withValues(vals ...stmtValues) string {
	all := stmtValues{}
	for _, v := range vals {
		maps.Copy(all, v)
	}
	if len(all) == 0 {
		return ""
	}
	return " · " + all.String()
}

// valuesAt is vals[i], for a run that may have none.
func valuesAt(vals []stmtValues, i int) stmtValues {
	if i < len(vals) {
		return vals[i]
	}
	return nil
}
