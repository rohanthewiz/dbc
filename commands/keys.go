package commands

import (
	"regexp"
	"strings"
)

// The keys list: what F1 shows with nothing typed. It is more than the
// commands: a drag, a right-click, a mark and its meaning, or the keys of a
// dialog are nothing the palette could give, and are found only here.
//
// A row's Keys names a command as {id}, which becomes the command's chords
// as the UI writes them, so a chord is spelled once, in the table; what is
// around it is text. {id:1} is the first chord alone.

// Row is one line of the list: a key, or a gesture, and what it does.
type Row struct {
	UI   UI // the UIs it is for; 0 is the section's
	Keys string
	What string
}

// Section is one heading of the list and its rows.
type Section struct {
	Name string
	UI   UI // the UIs it is for; 0 is both
	Rows []Row
}

// KeyRow is a Row as one UI shows it. IDs are the commands it names, by
// which the palette leaves out a row that says no more than its matches do.
type KeyRow struct {
	Keys string   `json:"keys"`
	What string   `json:"what"`
	IDs  []string `json:"ids,omitempty"`
}

// KeySection is a Section as one UI shows it.
type KeySection struct {
	Name string   `json:"name"`
	Rows []KeyRow `json:"rows"`
}

var idRef = regexp.MustCompile(`\{([a-z-]+)(:1)?\}`)

// KeyList is ui's keys list.
func KeyList(ui UI) []KeySection {
	var out []KeySection
	for _, s := range Sections {
		if s.UI != 0 && s.UI&ui == 0 {
			continue
		}
		ks := KeySection{Name: s.Name}
		for _, r := range s.Rows {
			if r.UI != 0 && r.UI&ui == 0 {
				continue
			}
			row := KeyRow{What: r.What}
			row.Keys = idRef.ReplaceAllStringFunc(r.Keys, func(ref string) string {
				m := idRef.FindStringSubmatch(ref)
				row.IDs = append(row.IDs, m[1])
				if m[2] != "" {
					return Key(ui, m[1])
				}
				return Keys(ui, m[1])
			})
			ks.Rows = append(ks.Rows, row)
		}
		out = append(out, ks)
	}
	return out
}

// Holds reports whether the row, or its section's name, holds q, any case:
// the list's filter.
func (r KeyRow) Holds(section, q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	has := func(s string) bool { return strings.Contains(strings.ToLower(s), q) }
	return q == "" || has(r.Keys) || has(r.What) || has(section)
}

// Sections is the list. The order is each UI's own reading order: what a
// first look needs, first.
var Sections = []Section{
	{Name: "Editor", Rows: []Row{
		{Keys: "{run}", What: "run the statement under the caret (or the selection)"},
		{Keys: "{run-all}", What: "run every statement (either asks before a risky one)"},
		{UI: TUI, Keys: "{explain} · {analyze}", What: "explain · explain analyze (runs it to time each step)"},
		{UI: Web, Keys: "{explain} (nothing selected)", What: "explain the statement"},
		{UI: Web, Keys: "{analyze}", What: "explain analyze — runs it to time each step"},
		{UI: TUI, Keys: "{tx}", What: "commit or roll back the open transaction (or click it in the status bar)"},
		{UI: TUI, Keys: "{stop}", What: "stop the run, a connect still dialing, or the assistant's answer"},
		{UI: Web, Keys: "{stop}", What: "stop the run or the connect"},
		{Keys: "{suggest}", What: "suggestions from the schema (also as you type, and after . and ::)"},
		{Keys: "Tab · Enter · Esc", What: "in the suggestions: pick · pick · close"},
		{UI: TUI, Keys: "{definition}", What: "on a table alias, a CTE name or a column the query names: go to where it is declared"},
		{UI: Web, Keys: "{definition} · Ctrl+click", What: "on a table alias, a CTE name or a column the query names: go to where it is declared"},
		{UI: TUI, Keys: "{usages}", What: "highlight its uses and list them; Enter goes to one"},
		{UI: Web, Keys: "{usages}", What: "Go to Usages: list its uses in the statement"},
		{UI: TUI, Keys: "{rename}", What: "rename it everywhere in the statement"},
		{UI: Web, Keys: "{rename}", What: "rename it everywhere in the statement (also in the right-click menu)"},
		{UI: TUI, Keys: "{error}", What: "after a failed run: the caret to where the statement went wrong, which is marked in red (or click the note's → line 2)"},
		{UI: Web, Keys: "{error}", What: "after a failed run: the caret to where the statement went wrong, which is marked (or click the note's → line 2); in a script tab, the next finding"},
		{Keys: "{undo} · {redo:1} · {select-all}", What: "undo · redo · select all"},
		{Keys: "{format}", What: `format the selection, or the whole buffer (unwraps a query pasted from a log line, quotes and \n escapes)`},
		{UI: TUI, Keys: "name Tab", What: "expand the SQL snippet of that name (the suggestions list snippets too, marked §; Go ones expand in dbc web's script tabs); then Tab / ⇧Tab step through its fields, Esc ends"},
		{UI: Web, Keys: "name Tab", What: "expand the snippet of that name — a SQL one in a query tab, a Go one in a script tab; then Tab / Shift+Tab step through its fields, Esc ends"},
		{Keys: "{snippets}", What: "snippets — insert one (a $SELECTION$ snippet wraps the selection), new, edit, delete"},
		{UI: TUI, Keys: "{new-console} · {next-console}", What: "new console · next console of the database"},
		{UI: Web, Keys: "{fold} · {unfold}", What: "fold · unfold the statement or (…) block at the caret — also the gutter's arrows; fold the other statements in the right-click menu (on a Mac: Ctrl, or ⌘⌥)"},
		{UI: TUI, Keys: "right-click", What: "run, copy, consoles (new, rename, delete), ask the assistant"},
		{UI: Web, Keys: "right-click · Shift+F10", What: "the editor's menu: run, explain, stop, the clipboard, history, folding, the tab's consoles"},
	}},
	{Name: "Anywhere", Rows: []Row{
		{UI: TUI, Keys: "{history}", What: "history — insert a past statement (never runs it)"},
		{UI: Web, Keys: "{history}", What: "history of the tab's database (Tab: every database) — insert a past statement"},
		{Keys: "{export}", What: "export the result (file or clipboard)"},
		{UI: TUI, Keys: "{scripts}", What: "scripts and plugin files — run, edit ($EDITOR), make from a template, examples, trash"},
		{UI: Web, Keys: "{scripts}", What: "scripts, pipelines and jobs — run, edit or start one (see Script tabs, Pipeline tabs, Job tabs)"},
		{UI: TUI, Keys: "{pipes}", What: "pipelines & jobs — run, edit the JSON ($EDITOR), new, examples, trash"},
		{UI: TUI, Keys: "{find}", What: "find in the editor (the match selected; :42 goes to line 42), the results or the log · Enter / ⇧Enter next / previous · Esc closes"},
		{UI: TUI, Keys: "{runs}", What: "the runs: every pipeline and job run, live and recorded; Enter opens one"},
		{UI: Web, Keys: "{runs}", What: "every run of a job or a pipeline, and each one drilled into (see Runs)"},
		{UI: TUI, Keys: "{list-tables}", What: "list the tables and views"},
		{Keys: "{chat}", What: "the assistant — and back"},
		{UI: Web, Keys: "{learn}", What: "Learn SQL: the interactive SQL course, in a pane beside the editor — and back"},
		{UI: TUI, Keys: "{sidebar}", What: "hide the sidebar — and back (or click ‹ / ›)"},
		{UI: Web, Keys: "{sidebar}", What: "hide the sidebar — and back"},
		{Keys: "{log-fold}", What: "fold the log to one line — and back"},
		{UI: TUI, Keys: "{connections}", What: "the connections list"},
		{UI: TUI, Keys: "{agents}", What: "(inside Cats) hand the statement to an agent pane"},
		{UI: TUI, Keys: "Tab · ⇧Tab", What: "next · previous pane"},
		{UI: Web, Keys: "{next-pane} · {prev-pane}", What: "next · previous pane: the sidebar, the editor, the results, the log"},
		{UI: TUI, Keys: "{keys}", What: "find a command, a table, a connection… and every key (? outside the editor and the assistant)"},
		{UI: Web, Keys: "{keys}", What: "find a command, a table, a connection… and every key"},
		{UI: TUI, Keys: "^C · {quit}", What: "stop what runs, else quit · quit"},
	}},
	{Name: "Query tabs", Rows: []Row{
		{UI: Web, Keys: "▾ beside the tabs", What: "every tab by name, once they do not all fit"},
		{Keys: "{new-tab} · {close-tab}", What: "new tab (its own session and console) · close the tab"},
		{UI: TUI, Keys: "⌥1 … ⌥9", What: "go to tab N"},
		{UI: Web, Keys: "Alt+1 … Alt+9", What: "go to tab N"},
		{UI: Web, Keys: "{new-console} · {next-console}", What: "new console · next console of the tab's database (right-click a tab for the list)"},
		{UI: TUI, Keys: "click · double-click a tab", What: "switch to it · rename it"},
		{UI: TUI, Keys: "right-click a tab", What: "rename, close, new tab, its group, its consoles"},
		{UI: Web, Keys: "double-click a tab", What: "rename it"},
		{Keys: "● · • · ◆", What: "running · finished in the background · a transaction is open"},
		{UI: TUI, Keys: "{groups}", What: "tab groups: add the tab to one, remove it, each group's menu"},
		{UI: TUI, Keys: "automatic groups", What: "2+ tabs: one per connection, named short (repm) · rename keeps it · ungroup stops it"},
		{UI: TUI, Keys: "click · right-click a group", What: "fold or unfold it · its menu (new tab in it, rename, ungroup…)"},
		{UI: TUI, Keys: "[name] · right-click +", What: "a connection group with no tab: click opens one · a new tab in any group"},
		{UI: Web, Keys: "right-click a tab → Add to group…", What: "group tabs: by hand, or every tab on a connection"},
		{UI: Web, Keys: "right-click +", What: "new tab in a group of your choice (+ is coloured for the group Alt+T joins)"},
		{UI: Web, Keys: "click · right-click a group's chip", What: "collapse or expand it · its menu (rename, ungroup, its tabs)"},
	}},

	{Name: "Script tabs", UI: Web, Rows: []Row{
		{Keys: "{scripts} · + New ▾", What: "the scripts browser: Enter runs · Shift+Enter edits · F2 renames · Ctrl+Delete trashes · Alt+N new"},
		{Keys: "{run:1} · ▶ Run", What: "save the script, then run it"},
		{Keys: "{save}", What: "save it (a script never autosaves; unsaved edits survive a reload in this browser)"},
		{Keys: "✓ Check", What: "compile it without running — errors are also marked as you type, each message shown after its line"},
		{Keys: "{definition} · Ctrl+click", What: "on a name the script declares: go to its declaration"},
		{Keys: "{usages}", What: "Go to Usages: list them — scope-aware, so a shadowing err is its own; an sdb member's from the same s"},
		{Keys: "{suggest} · s. · sdb.", What: "the sdb API: methods, fields and their docs; connection names inside a connection argument"},
		{Keys: "click a connection", What: "put its name in at the caret"},
		{Keys: "Result 1 · 2 · 3", What: "on the results bar: each result the script showed"},
	}},
	{Name: "Design tabs", UI: Web, Rows: []Row{
		{Keys: "{design} · + New ▾", What: "a new design: a query built on a canvas, checked as you build it"},
		{Keys: "click · drag a table", What: "from the list on the left: onto the canvas, joined by its foreign keys (related tables are listed first)"},
		{Keys: "tick a column · click a column", What: "show it in the result · its menu: aggregates, filter on it, sort by it"},
		{Keys: "drag a column onto another table's", What: "join on those columns; click the join's label to change its kind — inner, left, full, has any, has none, summarize"},
		{Keys: "Guide", What: "what is wrong or slow, why, and fixes to apply (Ctrl+Z takes one back) — and the engine's own plan"},
		{Keys: "Story · SQL", What: "the query in plain words · the statement it writes"},
		{Keys: "{run:1} · {explain}", What: "run it into the grid · explain it"},
		{Keys: "drag the background · wheel · Ctrl+wheel · f", What: "pan · pan · zoom · fit"},
		{Keys: "Delete · {undo} · {redo}", What: "remove the selected table or join · undo · redo"},
		{Keys: "⤓ Save as… · {designs}", What: "keep the design under a name, saved as you go, so it outlives its tab · the saved designs: open one, Alt+D deletes"},
		{Keys: "right-click a query → ◇ Open as a design", What: "the statement Run would run, on the canvas for the guide to judge — what a design cannot say is refused, with why"},
	}},
	{Name: "Pipeline tabs", UI: Web, Rows: []Row{
		{Keys: "{scripts} → Pipelines", What: "open one, copy an example, or start a new one (the browser's + New)"},
		{Keys: "drag a plugin", What: "from the palette onto a lane: a node there · onto empty canvas: a new fragment · a click adds it after the selected node"},
		{Keys: "drag an output ● to a card", What: "wire them: rows flow from one into the other (a node takes one input; a new wire replaces it)"},
		{Keys: "click · Delete · Ctrl+D", What: "select a card, wire or lane · remove it · duplicate the node"},
		{Keys: "drag the background · wheel · Ctrl+wheel · f", What: "pan · pan · zoom · fit"},
		{Keys: "◎ Preview", What: "run it on real data, writing nothing: every sink's rows land in the grid (a lane's ◎: that fragment alone)"},
		{Keys: "{run:1} · ▶ Run · ■ Stop", What: "save, then run it in the server's engine — the cards count rows as it goes · stop it"},
		{Keys: "{save} · ✓ Check", What: "save it · list what the check finds (also marked ⚠ as you edit)"},
		{Keys: "{ } JSON · ⇪ Go", What: "edit the same pipeline as JSON · export it as a dbc script in a script tab"},
		{Keys: "click a connection", What: "set it on the selected node"},
	}},
	{Name: "Job tabs", UI: Web, Rows: []Row{
		{Keys: "{scripts} → Jobs", What: "open one, copy an example, or start a new one (+ New ▾ → Job)"},
		{Keys: "drag a pipeline", What: "from the palette onto a card: a step that waits for it · onto the canvas: a step (after the selected one) · a click adds it after the selected step"},
		{Keys: "drag an output ● to a card", What: "that card's step now waits for this one (a loop is refused)"},
		{Keys: "click · Delete · Ctrl+D", What: "select a step or a dependency · remove it · duplicate the step"},
		{Keys: "drag the background · wheel · Ctrl+wheel · f", What: "pan · pan · zoom · fit — the cards are placed by the server, ranked by their dependencies"},
		{Keys: "the inspector", What: "with nothing selected: the job's params, cron lines (each with its next fires), zone, webhook and policy"},
		{Keys: "{run:1} · ▶ Run · ■ Stop", What: "save, then run it — the tab turns to its runs, on the new run's page · stop it"},
		{Keys: "⊞ Design · ◷ Runs", What: "the canvas · this job's runs (the cards show the newest run's states)"},
		{Keys: "{save} · ✓ Check · { } JSON", What: "save · list what the check finds · edit the same job as JSON"},
	}},
	{Name: "Runs", UI: Web, Rows: []Row{
		{Keys: "{runs} · ◷ Runs", What: "every run of a job or a pipeline: this page's, scheduled ones, a cron's dbc job run"},
		{Keys: "↑↓ · Enter · click", What: "move · open the run's page"},
		{Keys: "a step's card · a fragment's row", What: "a job's step: its fragments on the run's time axis · a fragment: its nodes' counters"},
		{Keys: "Backspace · ‹ Runs", What: "back to the list"},
		{Keys: "■ Stop · ⧉ id · ↗", What: "stop a running run · copy its id (dbc run show ID) · open its job or pipeline"},
	}},

	{Name: "Scripts browser (^O)", UI: TUI, Rows: []Row{
		{Keys: "Enter · double-click", What: "run it · edit it (an example: copy it; a trashed one: restore it)"},
		{Keys: "e", What: "edit in $VISUAL / $EDITOR (else vi); dbc checks it when the editor exits"},
		{Keys: "n · d", What: "new from a template · duplicate (an example: copy into your scripts)"},
		{Keys: "r · F2 · Del · x", What: "rename · rename · move to the trash · the same"},
		{Keys: "y · t", What: "copy its path · show or hide the Trash"},
		{Keys: "/ · Esc", What: "filter by name and description · back to the list, then close"},
		{Keys: "right-click", What: "everything above for the row"},
		{Keys: "Plugins section", What: "your pipeline plugins (plugins_dir): Enter edits one; on return it is checked and loaded (n: new from an example)"},
	}},
	{Name: "Pipelines & jobs (^J)", UI: TUI, Rows: []Row{
		{Keys: "Enter · p", What: "run it (asks for a parameter with no default) · run it, asking for every parameter"},
		{Keys: "e · double-click", What: "edit the JSON in $VISUAL / $EDITOR; dbc checks it when the editor exits (an example: copy it first)"},
		{Keys: "n · d", What: "new pipeline or job · duplicate (an example: copy it into yours)"},
		{Keys: "r · F2 · Del · x", What: "rename · rename · move to the trash · the same"},
		{Keys: "h · {runs}", What: "its runs · every run"},
		{Keys: "y · t · /", What: "copy its path · show or hide the Trash · filter"},
		{Keys: "right-click", What: "everything above for the row"},
	}},
	{Name: "Runs (⌥J) and a run", UI: TUI, Rows: []Row{
		{Keys: "Enter · ⌫", What: "open the run: its pipelines, fragments and nodes, live · back to the list"},
		{Keys: "↑↓ · Enter · ← →", What: "move · fold or unfold · fold (or go up) · unfold"},
		{Keys: "{stop}", What: "stop the run (a run another process runs: says where to stop it)"},
		{Keys: "y · Y", What: "copy the run's id · the run as text (as dbc run show prints it)"},
		{Keys: "a · /", What: "(the list) every run, not only one job's · filter"},
		{Keys: "● nightly 3m12s", What: "(status bar) a run going here — click it to open the run"},
	}},

	{Name: "Results grid", Rows: []Row{
		{UI: TUI, Keys: "arrows · ⇧arrows", What: "move · extend the range"},
		{UI: Web, Keys: "arrows · Shift+arrows", What: "move · extend the range"},
		{UI: Web, Keys: "g · G", What: "first · last row"},
		{Keys: "{inspect} · double-click", What: "inspect the value"},
		{Keys: "{go-ref}", What: "go to the row that a foreign key's value (↗) points to, in a result tab of its own"},
		{Keys: "{copy} · {copy-row} · {copy-as}", What: "copy the value or range · the row · the copy menu"},
		{UI: TUI, Keys: "{narrow} · {widen} · {fit-col}", What: "narrow · widen · fit the column"},
		{UI: Web, Keys: "{fit-col}", What: "fit the column"},
		{Keys: "{hide-col} · {show-cols}", What: "hide the column (or the range's) · show every hidden one"},
		{UI: TUI, Keys: "{transpose}", What: "transpose — each row a column; copies and exports follow"},
		{UI: Web, Keys: "{transpose} · ⇄ Transpose", What: "turn the grid on its side — each row a column; copies and exports follow"},
		{Keys: "{sort} · click a header", What: "sort by the cursor's column, or the one clicked: ascending, descending, off"},
		{UI: TUI, Keys: "{find-cell} · {find} · n · N", What: "find a cell by its text (Enter / ⇧Enter step, Esc closes) · next · previous match"},
		{UI: Web, Keys: "{find-cell} · n · N", What: "find a cell by its text, in every row (Enter / Shift+Enter step, Esc closes) · next · previous match"},
		{Keys: "{filter}", What: "filter the rows in hand by a text (Enter keeps it, Esc clears it); right-click a cell for only, or not, its value"},
		{Keys: "{show-plan}", What: "the plan, when there is one"},
		{UI: TUI, Keys: "{prev-set} · {next-set}", What: "a script's previous · next shown result (or click a number on the title)"},
		{UI: TUI, Keys: "{prev-result} · {next-result}", What: "the connection's previous · next result tab (or click one on the bottom border)"},
		{UI: TUI, Keys: "{pin} · {close-result}", What: "pin the result tab — the next run opens a new one — or unpin it · close it"},
		{UI: TUI, Keys: "{rerun}", What: "rerun the result tab's query into that tab, pinned or not (a write asks first) — or click its ↻"},
		{UI: TUI, Keys: "{share}", What: "share the result tab with the assistant (✦: it goes with every question; needs ai_rows) — or stop"},
		{UI: TUI, Keys: "right-click a result tab", What: "rerun, pin or unpin, share, close, close the unpinned ones"},
		{UI: TUI, Keys: "{zoom}", What: "give the results the whole column — and back"},
		{UI: Web, Keys: "{zoom} · double-click the results bar", What: "give the results the whole column — and back"},
	}},
	{Name: "Result tabs", UI: Web, Rows: []Row{
		{Keys: "click a tab · {prev-result} · {next-result}", What: "show it · the previous · the next (in the grid or the plan)"},
		{Keys: "{pin} · right-click a tab", What: "pin it: a run then opens a new tab instead of replacing it · rerun, pin, share, close"},
		{Keys: "{rerun} · ↻", What: "rerun its query into the same tab, pinned or not (a statement that writes asks first) — ↻ is on the tab on screen"},
		{Keys: "{share}", What: "share it with the assistant: it goes with every question on the connection (needs ai_rows = true) · again stops"},
		{Keys: "F2 · double-click a tab", What: "rename it — ↻ keeps the name, another query run into the tab clears it; empty: named after its query again"},
		{Keys: "{close-result} · × on a tab", What: "close it"},
		{Keys: "switch the connection", What: "its own result tabs, plan and log come back as they were left"},
	}},
	{Name: "Plan", Rows: []Row{
		{UI: TUI, Keys: "{plan-tree} · {plan-flame} · {plan-insights} · {plan-view}", What: "tree · flame graph · insights · next view"},
		{UI: TUI, Keys: "{plan-metric}", What: "size by the next metric (time, cost, rows)"},
		{UI: TUI, Keys: "↑↓ · Enter", What: "walk the steps · fold"},
		{UI: Web, Keys: "←↑↓→ · Enter", What: "walk the steps · fold"},
		{UI: Web, Keys: "1–4", What: "the metric"},
		{UI: Web, Keys: "f · g", What: "fit · graph"},
		{Keys: "{plan-again} · {plan-analyze}", What: "explain again (compares) · explain analyze"},
		{Keys: "{plan-copy} · {plan-raw}", What: "copy as text · the engine's own output"},
		{UI: TUI, Keys: "{plan-browser} · {plan-menu}", What: "open in the browser · the plan menu (PDF, PNG, JPEG, Mermaid)"},
		{UI: Web, Keys: "{plan-browser} · {plan-mermaid} · {plan-save}", What: "open as a page · copy as Mermaid · save it (PDF, PNG, JPEG)"},
		{UI: TUI, Keys: "{plan-ask}", What: "send to the chat (✦ Chat): the plan goes with every question, and a question about it is drafted"},
		{UI: Web, Keys: "{plan-ask}", What: "ask the assistant about it"},
		{Keys: "{plan-back}", What: "back to the results"},
		{UI: TUI, Keys: "{prev-result} · {next-result} · {pin} · {share} · {close-result}", What: "result tabs, as in the grid"},
	}},
	{Name: "Log", Rows: []Row{
		{UI: TUI, Keys: "{copy-log} · {clear-log}", What: "copy the connection's log · clear it (or ⧉ copy / ✕ clear on its title)"},
		{UI: TUI, Keys: "↑↓ · PgUp/PgDn · g/G", What: "scroll · to the top / the newest line"},
		{UI: TUI, Keys: "{find-log} · {find} · n · N", What: "find a line by its text (lit where it is) · next · previous match"},
		{UI: Web, Keys: "⧉ Copy · ✕ Clear", What: "copy · clear the log of the connection on screen (each connection keeps its own)"},
	}},
	{Name: "Sidebar", UI: TUI, Rows: []Row{
		{Keys: "Enter · click", What: "connect · preview a table's rows"},
		{Keys: "{disconnect}", What: "(connections) disconnect"},
		{Keys: "{refresh}", What: "(connections) refresh: read its databases, schemas and tables again"},
		{Keys: "{add-conn} · {add-menu} · {edit-conn}", What: "(connections) add a connection · add one, or start Postgres in Docker · edit the one under the cursor"},
		{Keys: "right-click", What: "(connections) connect, refresh, edit, remove, add; dump a Postgres database; stop a Postgres in Docker container"},
		{Keys: "● · ○", What: "(connections) this tab's connection · another tab's"},
		{Keys: "{database} · {schema}", What: "(tables) pick a database · a schema"},
		{Keys: "→ · ← · click its ▸", What: "(tables) open a table to its columns, with their types and keys · fold it"},
		{Keys: "Enter · click", What: "(columns) put the name in the editor at the caret; one after another makes a list"},
		{Keys: "{columns} · {erd}", What: "(tables) show its columns in the grid, with defaults and the rest · diagram it (ERD)"},
		{Keys: "{counts}", What: "(tables) show or hide row counts (an exact count(*) per table)"},
		{Keys: "{sec-tables} · {sec-views} · {sec-routines}", What: "(tables) fold or show the Tables · Views · Routines sections (routines are read only once shown)"},
		{Keys: "Enter · click", What: "(tables) on a section's ▾/▸ header: fold or show it"},
		{Keys: "{ddl}", What: "(views) show its DDL — y copies it, i inserts it in the editor"},
		{Keys: "{find-table}", What: "(tables) find in the shown sections: type to narrow the list · Enter previews · Esc clears"},
		{Keys: "Enter · 2×click", What: "(routines) show its DDL — y copies it, i inserts it in the editor"},
	}},
	{Name: "Assistant", Rows: []Row{
		{UI: TUI, Keys: "Enter · ⇧Enter", What: "send · new line"},
		{UI: Web, Keys: "Enter · Shift+Enter", What: "send · new line"},
		{Keys: "{stop}", What: "stop the answer"},
		{Keys: "Esc", What: "back to the editor"},
	}},
	{Name: "Sidebar", UI: Web, Rows: []Row{
		{Keys: "click a connection", What: "switch this tab to it"},
		{Keys: "+ beside Connections", What: "add a connection, or start Postgres in Docker"},
		{Keys: "right-click a connection", What: "connect · refresh its schemas and tables · remove one added here · stop a Postgres in Docker container"},
		{Keys: "‹ beside Connections · {sidebar}", What: "hide it; the › tab on the left edge brings it back"},
		{Keys: "drag its right edge", What: "resize it (double-click the edge: the default width)"},
		{Keys: "drag the bar above Tables", What: "share the column between the lists"},
		{Keys: "db · schema box: type, then Enter · Tab", What: "pick it · pick it and move on: to the schema box, to the table box"},
		{Keys: "table box: type", What: "find a table — the list narrows as you type; ↑↓ move, Enter previews, Esc clears"},
		{Keys: "on a table: Enter · c · e", What: "preview its rows · show its columns · diagram it and its neighbours (ERD)"},
		{Keys: "on a table: → · ← · click its ▸", What: "open it to its columns, with their types and keys · fold it"},
		{Keys: "on a column: Enter · click", What: "put its name in the editor at the caret; one after another makes a list"},
		{Keys: "on a table: another letter · /", What: "find a table starting with it · back to the table box"},
		{Keys: "ERD beside Tables", What: "diagram every table and key: PNG, JPEG or Mermaid"},
		{Keys: "Tables · Routines", What: "list the schema's tables, or its functions and procedures (Postgres, MySQL)"},
		{Keys: "on a routine: Enter · double-click", What: "show its DDL — y copies it, i inserts it at the editor's caret"},
	}},
	{Name: "Splitters", UI: Web, Rows: []Row{
		{Keys: "drag a bar", What: "resize the panes either side — the size is saved"},
		{Keys: "double-click a bar", What: "back to the default size"},
	}},
}
