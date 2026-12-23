// Package commands is the one table of what dbc's two UIs can be told to do
// (N-358): what a command is called, the keys that give it in the TUI and in
// dbc web, the pane it belongs to, and what it needs before it can run.
//
//	commands.go  the commands            ─┬─► the palette (F1), both UIs
//	                                      ├─► which command a key gives
//	                                      └─► the key shown beside a menu row
//	keys.go      the keys list's sections ──► the palette with nothing typed
//	match.go     what a typed text finds
//
// The table says what there is, not how it is done. Each UI carries a
// command out itself (tui/commands.go, web/static/js/commands.js), and a
// test on each side fails when it has no way to, or answers a key that no
// command here has.
package commands

import "strings"

// UI is one of the two, or both.
type UI uint8

const (
	TUI UI = 1 << iota
	Web
	Both = TUI | Web
)

// Where is the pane a command belongs to. Its key works only there, but the
// palette can give it from anywhere: it moves the focus there first.
type Where string

const (
	Anywhere Where = ""
	Editor   Where = "editor"
	Results  Where = "results"
	Plan     Where = "plan"
	Log      Where = "log"
	Conns    Where = "connections"
	Tables   Where = "tables"
)

// Need is what a command cannot run without. Each UI says whether it has it;
// why it is missing reads the same in both (Why).
type Need string

const (
	NeedConn   Need = "conn"   // the tab is on a connection
	NeedResult Need = "result" // a result is on screen
	NeedPlan   Need = "plan"   // the tab has a plan
	NeedRun    Need = "run"    // something is running, or dialing
	NeedTx     Need = "tx"     // a transaction is open
	NeedTab    Need = "tab"    // another query tab is open
	NeedSQL    Need = "sql"    // the tab is a query tab, not a script's, a pipeline's or a job's
	NeedFile   Need = "file"   // the tab is one of those
	NeedCats   Need = "cats"   // dbc runs inside a Cats pane
	NeedCut    Need = "cut"    // the result on screen was cut at max_rows
	NeedFilter Need = "filter" // the grid's rows are filtered
	NeedRef    Need = "ref"    // the grid's cursor is on a foreign key's value
	NeedSpot   Need = "spot"   // the last run failed, on a statement still in the editor
)

var why = map[Need]string{
	NeedConn:   "no connection yet",
	NeedResult: "no result yet",
	NeedPlan:   "no plan yet",
	NeedRun:    "nothing is running",
	NeedTx:     "no transaction is open",
	NeedTab:    "this is the only tab",
	NeedSQL:    "for a query tab",
	NeedFile:   "for a script, pipeline or job tab",
	NeedCats:   "only inside Cats",
	NeedCut:    "the result has every row",
	NeedFilter: "the rows are not filtered",
	NeedRef:    "the cursor is on no foreign key's value",
	NeedSpot:   "no failed statement in the editor",
}

// Why is what is said of a command whose need n is not met.
func (n Need) Why() string { return why[n] }

// Command is one thing a UI can be told to do.
//
// TUI and Web are its chords in that UI, apart by spaces, the one to show
// first: "ctrl+r", with letters as typed when they stand alone ("y", "Y").
// NoKey is a command a UI has and no key gives; "" is one it does not have.
type Command struct {
	ID    string `json:"id"`
	Name  string `json:"name"`           // the palette's row
	Also  string `json:"also,omitempty"` // other words to find it by
	In    Where  `json:"in,omitempty"`
	TUI   string `json:"-"`
	Web   string `json:"-"`
	Needs []Need `json:"needs,omitempty"`
}

// NoKey is the chords of a command that only the palette, a menu or a button
// gives.
const NoKey = "none"

func needs(n ...Need) []Need { return n }

// All is every command, in the order two equal matches are listed.
var All = []Command{
	{ID: "run", Name: "Run the statement", Also: "execute query selection", TUI: "ctrl+r", Web: "ctrl+enter ctrl+r", Needs: needs(NeedConn)},
	{ID: "run-all", Name: "Run every statement", Also: "execute all buffer script", TUI: "ctrl+shift+r alt+r", Web: "ctrl+shift+enter ctrl+shift+r", Needs: needs(NeedConn)},
	{ID: "explain", Name: "Explain the statement", Also: "query plan", TUI: "ctrl+x", Web: "ctrl+x", Needs: needs(NeedSQL, NeedConn)},
	{ID: "analyze", Name: "Explain analyze: run it and time each step", Also: "query plan slow performance", TUI: "alt+x ctrl+shift+x", Web: "ctrl+shift+x alt+x", Needs: needs(NeedSQL, NeedConn)},
	{ID: "stop", Name: "Stop what is running", Also: "cancel kill abort query connect", TUI: "ctrl+k", Web: "ctrl+k", Needs: needs(NeedRun)},
	{ID: "commit", Name: "Commit the transaction", TUI: NoKey, Web: NoKey, Needs: needs(NeedTx)},
	{ID: "rollback", Name: "Roll back the transaction", Also: "rollback undo", TUI: NoKey, Web: NoKey, Needs: needs(NeedTx)},
	{ID: "tx", Name: "Transaction: commit or roll back…", TUI: "alt+e", Needs: needs(NeedTx)},

	{ID: "format", Name: "Format the SQL", Also: "pretty indent beautify", TUI: "alt+shift+f", Web: "shift+alt+f", Needs: needs(NeedSQL)},
	{ID: "suggest", Name: "Suggest a completion", Also: "autocomplete intellisense", In: Editor, TUI: "ctrl+space", Web: "ctrl+space"},
	{ID: "snippets", Name: "Snippets…", Also: "template insert", TUI: "alt+s", Web: "alt+s"},
	{ID: "definition", Name: "Go to the definition", Also: "declaration alias cte", In: Editor, TUI: "f12", Web: "f12"},
	{ID: "usages", Name: "Find the usages", Also: "references highlight", In: Editor, TUI: "shift+f12 f24", Web: "shift+f12"},
	{ID: "rename", Name: "Rename the alias or column", Also: "refactor symbol", In: Editor, TUI: "f2", Web: "f2"},
	{ID: "error", Name: "Go to the error", Also: "failed statement mistake syntax position mark", TUI: "f8", Web: "f8", Needs: needs(NeedSpot)},
	{ID: "undo", Name: "Undo", In: Editor, TUI: "ctrl+z", Web: "ctrl+z"},
	{ID: "redo", Name: "Redo", In: Editor, TUI: "alt+z ctrl+shift+z", Web: "ctrl+shift+z"},
	{ID: "select-all", Name: "Select all", In: Editor, TUI: "alt+a super+a", Web: "ctrl+a"},
	{ID: "fold", Name: "Fold the statement", Also: "collapse", In: Editor, Web: "ctrl+shift+["},
	{ID: "unfold", Name: "Unfold the statement", Also: "expand", In: Editor, Web: "ctrl+shift+]"},
	{ID: "save", Name: "Save", Also: "write file script pipeline job", Web: "ctrl+s", Needs: needs(NeedFile)},
	{ID: "check", Name: "Check without running", Also: "compile validate lint", Web: NoKey, Needs: needs(NeedFile)},

	{ID: "history", Name: "History…", Also: "past recent statements queries", TUI: "ctrl+p", Web: "ctrl+p"},
	{ID: "export", Name: "Export the result…", Also: "save download csv json html markdown clipboard", TUI: "ctrl+e", Web: "ctrl+e", Needs: needs(NeedResult)},
	{ID: "fetch-more", Name: "Fetch more rows of a cut result", Also: "rest limit max_rows truncated next", TUI: NoKey, Web: NoKey, Needs: needs(NeedResult, NeedCut)},
	{ID: "fetch-all", Name: "Fetch all rows of a cut result", Also: "rest limit max_rows truncated whole", TUI: NoKey, Web: NoKey, Needs: needs(NeedResult, NeedCut)},
	{ID: "export-all", Name: "Export all rows of a cut result…", Also: "rest save download csv tsv json max_rows truncated whole stream", TUI: NoKey, Web: NoKey, Needs: needs(NeedResult, NeedCut)},
	{ID: "only-value", Name: "Only the rows with this value", Also: "filter where equals cell", TUI: NoKey, Web: NoKey, Needs: needs(NeedResult)},
	{ID: "not-value", Name: "Only the rows without this value", Also: "filter where exclude not cell", TUI: NoKey, Web: NoKey, Needs: needs(NeedResult)},
	{ID: "unfilter", Name: "Clear the filter of the rows", Also: "every row show all", TUI: NoKey, Web: NoKey, Needs: needs(NeedResult, NeedFilter)},
	{ID: "scripts", Name: "Scripts…", Also: "go plugins browser", TUI: "ctrl+o"},
	{ID: "scripts", Name: "Scripts, pipelines and jobs…", Also: "go plugins browser new", Web: "ctrl+o"},
	{ID: "pipes", Name: "Pipelines and jobs…", Also: "etl dag", TUI: "ctrl+j"},
	{ID: "runs", Name: "Runs of pipelines and jobs…", Also: "history etl", TUI: "alt+j", Web: "alt+r"},
	{ID: "chat", Name: "Assistant", Also: "ai ask claude codex", TUI: "ctrl+a", Web: "ctrl+i"},
	{ID: "learn", Name: "Learn SQL", Also: "course tutorial exercises", Web: "alt+l"},
	{ID: "agents", Name: "Hand the statement to an agent pane…", Also: "cats", TUI: "ctrl+g", Needs: needs(NeedCats)},
	{ID: "find", Name: "Find in the pane", Also: "search", TUI: "ctrl+f"},
	{ID: "list-tables", Name: "List the tables and views as a result", TUI: "ctrl+t", Needs: needs(NeedConn)},
	{ID: "sidebar", Name: "Hide or show the sidebar", Also: "toggle fold connections tables", TUI: "ctrl+b", Web: "ctrl+b"},
	{ID: "log-fold", Name: "Fold the log to one line, or open it", Also: "messages hide show collapse toggle", TUI: "alt+m", Web: "alt+m"},
	{ID: "next-pane", Name: "Go to the next pane", Also: "focus cycle sidebar editor results log", Web: "f6"},
	{ID: "prev-pane", Name: "Go to the previous pane", Also: "focus cycle sidebar editor results log", Web: "shift+f6"},
	{ID: "theme", Name: "Switch between light and dark", Also: "theme colour color mode", Web: NoKey},
	{ID: "keys", Name: "Every key", Also: "help shortcuts commands palette", TUI: "f1 ?", Web: "f1 ?"},
	{ID: "quit", Name: "Quit dbc", Also: "exit close", TUI: "ctrl+q"},

	{ID: "new-tab", Name: "New query tab", TUI: "alt+t", Web: "alt+t"},
	{ID: "close-tab", Name: "Close the query tab", TUI: "alt+w", Web: "alt+w", Needs: needs(NeedTab)},
	{ID: "groups", Name: "Tab groups…", Also: "add remove", TUI: "alt+g"},
	{ID: "new-console", Name: "New console", Also: "buffer scratch", TUI: "alt+n", Web: "alt+n", Needs: needs(NeedSQL, NeedConn)},
	{ID: "next-console", Name: "Next console of the database", Also: "buffer switch", TUI: "alt+c", Web: "alt+c", Needs: needs(NeedSQL, NeedConn)},
	{ID: "design", Name: "New query design", Also: "designer canvas visual builder", Web: "alt+d"},
	{ID: "new-script", Name: "New script…", Also: "go plugin template create", Web: NoKey},
	{ID: "new-pipeline", Name: "New pipeline…", Also: "etl create", Web: NoKey},
	{ID: "new-job", Name: "New job…", Also: "dag schedule cron create", Web: NoKey},
	{ID: "designs", Name: "Saved query designs…", Also: "designer open", Web: "alt+shift+d"},

	{ID: "connections", Name: "Go to the connections list", TUI: "ctrl+l"},
	{ID: "add-conn", Name: "Add a connection…", Also: "new database dsn", In: Conns, TUI: "a", Web: NoKey},
	{ID: "add-menu", Name: "Add a connection, or Postgres in Docker…", Also: "new database container", In: Conns, TUI: "+"},
	{ID: "docker", Name: "Postgres in Docker…", Also: "container start new database", Web: NoKey},
	{ID: "edit-conn", Name: "Edit the connection under the cursor…", Also: "dsn label colour color read-only", In: Conns, TUI: "e"},
	{ID: "disconnect", Name: "Disconnect", Also: "leave close connection", In: Conns, TUI: "x", Web: NoKey, Needs: needs(NeedConn)},
	{ID: "refresh", Name: "Refresh the schema", Also: "reload tables catalog connection", In: Conns, TUI: "r", Web: NoKey, Needs: needs(NeedConn)},

	{ID: "find-table", Name: "Find a table", Also: "search filter view", In: Tables, TUI: "/", Web: NoKey, Needs: needs(NeedConn)},
	{ID: "columns", Name: "Show the table's columns", Also: "describe types structure", In: Tables, TUI: "c", Needs: needs(NeedConn)},
	{ID: "erd", Name: "Diagram the table and its neighbours", Also: "erd entity relationship", In: Tables, TUI: "e", Needs: needs(NeedConn)},
	{ID: "erd-all", Name: "Diagram every table (ERD)", Also: "entity relationship schema", TUI: NoKey, Web: NoKey, Needs: needs(NeedConn)},
	{ID: "database", Name: "Pick a database…", Also: "switch", In: Tables, TUI: "d", Needs: needs(NeedConn)},
	{ID: "schema", Name: "Pick a schema…", Also: "switch", In: Tables, TUI: "s", Needs: needs(NeedConn)},
	{ID: "counts", Name: "Show or hide row counts", Also: "rows tables", In: Tables, TUI: "#", Web: NoKey, Needs: needs(NeedConn)},
	{ID: "sec-tables", Name: "Fold or show the Tables section", In: Tables, TUI: "t", Needs: needs(NeedConn)},
	{ID: "sec-views", Name: "Fold or show the Views section", In: Tables, TUI: "v", Needs: needs(NeedConn)},
	{ID: "sec-routines", Name: "Fold or show the Routines section", Also: "functions procedures", In: Tables, TUI: "f", Needs: needs(NeedConn)},
	{ID: "ddl", Name: "Show the view's DDL", Also: "create source", In: Tables, TUI: "D", Needs: needs(NeedConn)},

	{ID: "inspect", Name: "Inspect the value", Also: "cell full json", In: Results, TUI: "enter", Web: "enter", Needs: needs(NeedResult)},
	{ID: "go-ref", Name: "Go to the row a foreign key points to", Also: "reference parent follow open related", In: Results, TUI: "d", Web: "d", Needs: needs(NeedResult, NeedRef)},
	{ID: "copy", Name: "Copy the value or range", Also: "clipboard cell yank", In: Results, TUI: "y", Web: "y", Needs: needs(NeedResult)},
	{ID: "copy-row", Name: "Copy the row", Also: "clipboard yank", In: Results, TUI: "Y", Web: "Y", Needs: needs(NeedResult)},
	{ID: "copy-as", Name: "Copy the result as…", Also: "clipboard csv json html markdown menu", In: Results, TUI: "c", Web: "c", Needs: needs(NeedResult)},
	{ID: "transpose", Name: "Transpose the result", Also: "turn flip side rows columns pivot", In: Results, TUI: "t", Web: "t", Needs: needs(NeedResult)},
	{ID: "sort", Name: "Sort by the column", Also: "order", In: Results, TUI: "o s", Web: "s", Needs: needs(NeedResult)},
	{ID: "hide-col", Name: "Hide the column", In: Results, TUI: "-", Web: "-", Needs: needs(NeedResult)},
	{ID: "show-cols", Name: "Show every hidden column", Also: "unhide", In: Results, TUI: "+", Web: "+", Needs: needs(NeedResult)},
	{ID: "fit-col", Name: "Fit the column to its content", Also: "width auto", In: Results, TUI: "=", Web: "=", Needs: needs(NeedResult)},
	{ID: "narrow", Name: "Make the column narrower", Also: "width", In: Results, TUI: "<", Needs: needs(NeedResult)},
	{ID: "widen", Name: "Make the column wider", Also: "width", In: Results, TUI: ">", Needs: needs(NeedResult)},
	{ID: "find-cell", Name: "Find in the result", Also: "search cell", In: Results, TUI: "/", Web: "/", Needs: needs(NeedResult)},
	{ID: "filter", Name: "Filter the rows of the result", Also: "search narrow where only matching", In: Results, TUI: "f", Web: "f", Needs: needs(NeedResult)},
	{ID: "zoom", Name: "Give the results the whole column", Also: "zoom maximize full height", In: Results, TUI: "z", Web: "z"},
	{ID: "row-height", Name: "Comfortable or compact rows", Also: "density height taller spacing touch", In: Results, Web: NoKey},
	{ID: "prev-set", Name: "Previous result of the script", In: Results, TUI: "[", Needs: needs(NeedResult)},
	{ID: "next-set", Name: "Next result of the script", In: Results, TUI: "]", Needs: needs(NeedResult)},
	{ID: "prev-result", Name: "Previous result tab", In: Results, TUI: "{", Web: "{", Needs: needs(NeedResult)},
	{ID: "next-result", Name: "Next result tab", In: Results, TUI: "}", Web: "}", Needs: needs(NeedResult)},
	{ID: "rerun", Name: "Rerun the result's query", Also: "again reload refresh", In: Results, TUI: "r", Web: "r", Needs: needs(NeedResult)},
	{ID: "pin", Name: "Pin or unpin the result tab", Also: "keep", In: Results, TUI: "P", Web: "P", Needs: needs(NeedResult)},
	{ID: "share", Name: "Share the result with the assistant, or stop", Also: "ai rows", In: Results, TUI: "S", Web: "S", Needs: needs(NeedResult)},
	{ID: "close-result", Name: "Close the result tab", In: Results, TUI: "x", Web: "x", Needs: needs(NeedResult)},
	{ID: "show-plan", Name: "Show the plan", In: Results, TUI: "p", Web: "p", Needs: needs(NeedPlan)},

	{ID: "plan-tree", Name: "Plan as a tree", In: Plan, TUI: "1", Needs: needs(NeedPlan)},
	{ID: "plan-flame", Name: "Plan as a flame graph", In: Plan, TUI: "2", Needs: needs(NeedPlan)},
	{ID: "plan-insights", Name: "Plan insights", Also: "advice index slow", In: Plan, TUI: "3", Needs: needs(NeedPlan)},
	{ID: "plan-view", Name: "Next view of the plan", In: Plan, TUI: "v", Needs: needs(NeedPlan)},
	{ID: "plan-metric", Name: "Size the plan by the next metric", Also: "time cost rows", In: Plan, TUI: "m", Needs: needs(NeedPlan)},
	{ID: "plan-again", Name: "Explain the plan's statement again", Also: "compare", In: Plan, TUI: "e", Web: "e", Needs: needs(NeedPlan)},
	{ID: "plan-analyze", Name: "Analyze the plan's statement", Also: "run time", In: Plan, TUI: "a", Web: "a", Needs: needs(NeedPlan)},
	{ID: "plan-copy", Name: "Copy the plan as text", Also: "clipboard", In: Plan, TUI: "y", Web: "y", Needs: needs(NeedPlan)},
	{ID: "plan-raw", Name: "Copy the engine's own plan output", Also: "clipboard raw json", In: Plan, TUI: "Y", Web: "Y", Needs: needs(NeedPlan)},
	{ID: "plan-mermaid", Name: "Copy the plan as Mermaid", Also: "clipboard diagram", In: Plan, Web: "m", Needs: needs(NeedPlan)},
	{ID: "plan-save", Name: "Save the plan as an image or PDF…", Also: "png jpeg export", In: Plan, Web: "s", Needs: needs(NeedPlan)},
	{ID: "plan-menu", Name: "Plan menu…", Also: "save pdf png jpeg mermaid image export", In: Plan, TUI: "c", Needs: needs(NeedPlan)},
	{ID: "plan-browser", Name: "Open the plan in the browser", In: Plan, TUI: "b", Needs: needs(NeedPlan)},
	{ID: "plan-browser", Name: "Open the plan as a page", In: Plan, Web: "b", Needs: needs(NeedPlan)},
	{ID: "plan-ask", Name: "Ask the assistant about the plan", Also: "ai chat", In: Plan, TUI: "A", Web: "A", Needs: needs(NeedPlan)},
	{ID: "plan-back", Name: "Back from the plan to the results", In: Plan, TUI: "p", Web: "p", Needs: needs(NeedPlan)},

	{ID: "copy-log", Name: "Copy the log", Also: "clipboard messages", In: Log, TUI: "y", Web: NoKey},
	{ID: "clear-log", Name: "Clear the log", Also: "empty messages", In: Log, TUI: "x", Web: NoKey},
	{ID: "find-log", Name: "Find in the log", Also: "search messages", In: Log, TUI: "/"},
}

// chords is c's in ui, "" when ui does not have the command.
func (c Command) chords(ui UI) string {
	if ui == TUI {
		return c.TUI
	}
	return c.Web
}

// Has reports whether ui has the command.
func (c Command) Has(ui UI) bool { return c.chords(ui) != "" }

// Chords are the keys that give the command in ui, the one to show first;
// none for one without a key.
func (c Command) Chords(ui UI) []string {
	if s := c.chords(ui); s != NoKey {
		return strings.Fields(s)
	}
	return nil
}

// Of is ui's commands, in table order.
func Of(ui UI) []Command {
	var out []Command
	for _, c := range All {
		if c.Has(ui) {
			out = append(out, c)
		}
	}
	return out
}

// Get is ui's command id.
func Get(ui UI, id string) (Command, bool) {
	for _, c := range All {
		if c.ID == id && c.Has(ui) {
			return c, true
		}
	}
	return Command{}, false
}

// For is the command chord gives in ui while the focus is in, or anywhere
// when in is Anywhere; "" for none.
func For(ui UI, in Where, chord string) string { return byChord[chordKey{ui, in, chord}] }

type chordKey struct {
	ui    UI
	in    Where
	chord string
}

// byChord is For's index, made once: a key press looks here before it is
// typed.
var byChord = func() map[chordKey]string {
	m := map[chordKey]string{}
	for _, c := range All {
		for _, ui := range []UI{TUI, Web} {
			for _, ch := range c.Chords(ui) {
				m[chordKey{ui, c.In, ch}] = c.ID
			}
		}
	}
	return m
}()

// Key is the command's first chord as ui writes it ("^R", "Ctrl+Enter"), for
// a menu row or a button; "" for one with none.
func Key(ui UI, id string) string {
	c, _ := Get(ui, id)
	if ch := c.Chords(ui); len(ch) > 0 {
		return Spell(ui, ch[0])
	}
	return ""
}

// Keys is every chord of the command as ui writes it, apart by " · ".
func Keys(ui UI, id string) string {
	c, _ := Get(ui, id)
	var out []string
	for _, ch := range c.Chords(ui) {
		// what some terminals send for ⇧F12, and ⌘A where a terminal passes
		// it on: not keys to look for
		if ch != "f24" && ch != "super+a" {
			out = append(out, Spell(ui, ch))
		}
	}
	return strings.Join(out, " · ")
}

// Spell writes a chord as ui shows it: "ctrl+shift+r" is ^⇧R in the TUI,
// whose rows are short, and Ctrl+Shift+R in the browser. A letter standing
// alone is as typed, since y and Y are two keys.
func Spell(ui UI, chord string) string {
	parts := strings.Split(chord, "+")
	if chord == "+" || len(parts) == 1 {
		if len(chord) > 1 {
			return strings.ToUpper(chord[:1]) + chord[1:]
		}
		return chord
	}
	var b strings.Builder
	for _, p := range parts[:len(parts)-1] {
		if ui == TUI {
			b.WriteString(map[string]string{"ctrl": "^", "alt": "⌥", "shift": "⇧"}[p])
		} else {
			b.WriteString(strings.ToUpper(p[:1]) + p[1:] + "+")
		}
	}
	k := parts[len(parts)-1]
	return b.String() + strings.ToUpper(k[:1]) + k[1:]
}
