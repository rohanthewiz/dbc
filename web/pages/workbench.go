// Package pages renders dbc web's HTML with element: the workbench shell,
// the result table the page swaps in after a run, and the sign-in notice.
//
// The server renders everything that is not live — the layout, the
// connection list, empty states, a result's table. The page's JavaScript
// owns only what has to change without a request: the editor, the log, the
// stream of events. So there is no client-side templating to keep in step
// with this file, and everything here is escaped by element on the way out.
package pages

import (
	"strconv"
	"strings"

	"github.com/rohanthewiz/element"

	"github.com/rohanthewiz/dbc/commands"
	"github.com/rohanthewiz/dbc/config"
)

// Workbench is the page shell.
type Workbench struct {
	Conns  []config.Connection // names and drivers are shown; a DSN never leaves the server
	Active string              // the connection a new workspace starts on
	Ver    string              // asset version, for cache busting (?v=)
	Theme  string              // "light", or "" for the dark default
	// SideHidden: the sidebar was folded away (‹, Ctrl+B, or dragging its
	// edge shut). Rendered into the page, like the theme, so a reload with
	// it folded does not flash the column first; the layout's "sideHidden"
	// key remembers it.
	SideHidden bool
}

// Render returns the whole document.
//
//	┌ topbar: dbc · connection · [transaction open, Commit, Rollback] · ▶ Run ▾ ■ Stop · + New ▾ · ⟲ History ◷ Runs · ✦ ✎ ◐ ┐
//	  (a script tab: dbc · ▷ name.go ● · ▶ Run ✓ Check ⤓ Save ■ Stop · the rest as above)
//	  (a pipeline tab: the same with ⛓ name.json ●, and its canvas in the editor's place;
//	   a job tab: ⧉ name.json ●, its DAG canvas — or its runs — in the editor's place;
//	   a design tab ◇: a query tab with the query designer's canvas in the editor's place)
//	├ sidebar ──────┬ [Query 1][Query 2 ●][+]   query tabs ────────────────┬┬ assistant (Ctrl+I) ──────┤
//	│               ├ editor (textarea, upgraded to Monaco) ────────────────┤│                          │
//	│ Connections   ├ ═ splitter (drag; the height is saved) ═══════════════┤│ ✦ Copilot · model ▾  ⟲ ✕ │
//	│ Tables        │ results bar: [Results][◈ Plan] [1 cats][2 ⚑ owners] · 8 rows ⇄ ⧉ ⤓ ││ transcript │
//	│               │ the grid (virtualized) — or the plan view             ││ [✓] with: query, …       │
//	│               ├ ═ log-split (drag; the log's height is saved) ═════════┤│                          │
//	│               │ Log · conn                         ⧉ Copy  ✕ Clear    ││                          │
//	│               │ log lines (the tab's connection's)                    ││ composer          ⏎ send │
//	└ status bar ──────────────────────────────────────────────── keys · ⌨ keys ┴──────────────────────────┘
//
// The assistant pane is hidden until opened; ║ on its left edge drags its
// width. Opening it and its width are saved with the layout.
//
// The sidebar mirrors it on the left: ║ on its right edge (side-split) drags
// its width, and ‹ beside Connections folds it away. Folded, that same edge
// widens into a thin strip carrying a › tab that brings the column back:
//
//	shown                                folded
//	┌ sidebar ─────║┬ work ───      ┌›┬ work ─────────────
//	│ CONNECTIONS +‹║│                │ │
//	│ …             ║│                │ │
//
// Its width and the fold are saved with the layout too. Every bar resets
// to its default size on a double-click.
//
// The body carries the asset version (data-ver) for the scripts that load
// more files themselves — Monaco's loader versions every module with it.
func (p Workbench) Render() string {
	b := element.AcquireBuilder()
	defer element.ReleaseBuilder(b)
	theme := "dark"
	if p.Theme == "light" {
		theme = "light"
	}
	b.Html("lang", "en", "data-theme", theme).R(
		head(b, "dbc web", p.Ver),
		b.Body("data-ver", p.Ver).R(
			// the commands table, for commands.js: data, not a script, so
			// the CSP has nothing to say about it
			b.Script("type", "application/json", "id", "commands").T(commands.PageJSON),
			b.DivClass(p.appClass()).R(
				p.topbar(b),
				p.sidebar(b),
				// the sidebar's drag edge — and, folded, its reveal tab. A
				// sibling of the aside rather than inside it, so it survives
				// the aside going display:none (see "sidebar edge" in app.css)
				b.DivClass("side-split", "id", "side-split", "role", "separator",
					"aria-orientation", "vertical", "title", sideSplitTitle(p.SideHidden)).R(),
				b.MainClass("work").R(
					// the query tabs; app.js draws them from the saved ones
					// into #qtabs, which scrolls when they outrun the bar. + and
					// the ▾ list are beside it, not in it, so they stay in reach
					b.DivClass("qbar", "id", "qbar").R(
						b.DivClass("qtabs", "id", "qtabs", "role", "tablist", "aria-label", "Query tabs").R(),
						b.ButtonClass("qnew", "id", "qnew", "type", "button", "title", tip("New query tab", "new-tab")).T("+"),
						b.ButtonClass("qall", "id", "qall", "type", "button", "hidden", "hidden", "aria-haspopup", "menu",
							"title", "All tabs", "aria-label", "All tabs").T("▾"),
					),
					b.DivClass("editor-wrap", "id", "editor-wrap").R(
						b.TextArea("id", "editor", "spellcheck", "false", "autocomplete", "off",
							"autocapitalize", "off", "aria-label", "SQL editor",
							"placeholder", "Type SQL here, then Ctrl+Enter (or ▶ Run) to run it…").R(),
						b.DivClass("monaco", "id", "monaco").R(),
						// a pipeline tab's canvas (pipelines.js), laid over the
						// editor in its place, so the splitter sizes it as it does
						// the editor; its JSON view shows the editor again
						b.DivClass("pipe", "id", "pipe", "hidden", "hidden").R(),
						// a job tab's canvas (jobs.js) — the same kind of box,
						// with its runs as a second face
						b.DivClass("pipe", "id", "jobp", "hidden", "hidden").R(),
						// a design tab's canvas (designer.js), the same way
						b.DivClass("pipe qd", "id", "qd", "hidden", "hidden").R(),
					),
					b.DivClass("splitter", "id", "splitter", "role", "separator",
						"aria-orientation", "horizontal", "title", "Drag to resize the editor (double-click to reset)").R(),
					b.SectionClass("results", "id", "results", "aria-label", "Results").R(
						b.DivClass("rbar").R(
							b.DivClass("rtabs", "id", "rtabs", "role", "tablist").R(
								b.ButtonClass("rtab on", "type", "button", "role", "tab", "data-rtab", "results",
									"title", "The result grid (p from the plan)").T("▦ Results"),
								b.ButtonClass("rtab", "id", "plan-tab", "type", "button", "role", "tab", "data-rtab", "plan", "hidden", "hidden",
									"title", "The last plan (p from the grid)").T("◈ Plan"),
							),
							// the result tabs of the query tab's connection: a run
							// replaces the one on screen unless it is pinned (app.js
							// drawResultTabs, web/resulttabs.go)
							b.DivClass("rstrip", "id", "rstrip", "hidden", "hidden", "role", "tablist",
								"aria-label", "Result tabs — { } switch, r reruns, P pins, x closes").R(),
							// a script run's results, when it showed more than one:
							// "Result 1 · 2 · 3" (app.js drawSets)
							b.SpanClass("rsets", "id", "rsets", "hidden", "hidden", "role", "group", "aria-label", "The script's results").R(),
							// what the grid holds, and what can be done with it: one
							// item of the bar, so that when the line needs room the
							// tabs do not leave, the two go to a second one together
							// (app.css)
							b.DivClass("rend").R(
								b.SpanClass("grid-info", "id", "grid-info", "aria-live", "polite").R(),
								b.DivClass("ractions").R(
									// beside the notice of a cut result, and only
									// there (grid.js drawInfo)
									b.Button("id", "rest-btn", "type", "button", "hidden", "hidden",
										"title", "These are not all the rows: fetch more, or export every one").T("Get more ▾"),
									// a toggle: aria-pressed carries its state, for the
									// CSS that lights it and for a screen reader
									b.Button("id", "flip-btn", "type", "button", "aria-pressed", "false",
										"title", "Transpose: each row becomes a column — copies and exports follow (t)").R(
										b.T("⇄"), b.SpanClass("w").T(" Transpose")),
									b.Button("id", "copy-btn", "type", "button", "title", "Copy the result or the selection").T("⧉ Copy ▾"),
									b.Button("id", "export-btn", "type", "button", "title", tip("Download the result", "export")).T("⤓ Export ▾"),
								),
							),
						),
						// the note over the grid: a run going, or one that
						// failed and left the rows below it behind (app.js
						// drawNote). Not a live region: the status bar's
						// announcer has said it already
						b.DivClass("rnote", "id", "rnote", "hidden", "hidden").R(),
						b.DivClass("rpane", "id", "rpane-results").R(
							// tabindex -1: a click on the message (an exec's "n
							// rows affected", a released result's note) puts the
							// focus in the results pane, so its keys — r reruns,
							// { } step tabs — work from there; Tab still skips it
							b.DivClass("grid-msg", "id", "grid-msg", "tabindex", "-1").R(),
							// role=grid: grid.js draws its rows and cells with
							// the matching roles and indices, and moves
							// aria-activedescendant with the cursor
							b.DivClass("grid", "id", "grid", "tabindex", "0", "hidden", "hidden",
								"role", "grid", "aria-readonly", "true", "aria-multiselectable", "true",
								"aria-label", "Result grid — arrows move, Shift extends, y copies, Enter inspects").R(),
						),
						// the plan view (explain/assets/plan.js) is mounted here
						b.DivClass("rpane", "id", "rpane-plan", "hidden", "hidden").R(
							b.Div("id", "plan", "tabindex", "0", "aria-label",
								"Query plan — arrows walk the steps, e / a explain again, y copies, p back to the results").R(),
						),
					),
					// results | log: the same kind of bar as the editor's, it
					// sizes the log (its height is saved as "logHeight")
					b.DivClass("splitter", "id", "log-split", "role", "separator",
						"aria-orientation", "horizontal", "title", "Drag to resize the log (double-click to reset)").R(),
					// a log per connection (core.js dbc.log): the header names
					// the one shown — the query tab's connection's — and copies
					// or clears it; #log holds its lines
					b.SectionClass("logbox", "id", "logbox", "aria-label", "Log").R(
						b.DivClass("loghead").R(
							// folds the box to this one row, which then has the
							// newest message in it (app.js foldLog)
							b.ButtonClass("logbtn logtitle", "id", "log-fold", "type", "button", "aria-expanded", "true", "aria-controls", "log",
								"title", tip("Fold the log to one line", "log-fold")).T("Log"),
							b.SpanClass("logconn", "id", "log-conn").R(),
							b.SpanClass("loglast", "id", "log-last", "aria-hidden", "true").R(), // #log says it aloud
							b.ButtonClass("logbtn", "id", "log-copy", "type", "button",
								"title", "Copy this connection's log").T("⧉ Copy"),
							b.ButtonClass("logbtn", "id", "log-clear", "type", "button",
								"title", "Clear this connection's log").T("✕ Clear"),
						),
						b.DivClass("log", "id", "log", "role", "log", "tabindex", "0", "aria-label", "Log").R(),
					),
				),
				p.chat(b),
				p.learn(b),
				b.FooterClass("statusbar").R(
					b.Span("id", "status").T("starting…"),
					// the status line's spoken copy: a live region the
					// ticking status bar can't be (dbc.setStatus, core.js)
					b.SpanClass("sr-only", "id", "announce", "role", "status", "aria-live", "polite", "aria-atomic", "true").R(),
					// what a copy or a download came to (dbc.tell, core.js);
					// the hints after it give way while it shows
					b.Span("id", "note", "hidden", "hidden").R(
						b.Span().R(),
						b.Button("type", "button", "title", "Dismiss", "aria-label", "Dismiss").T("✕"),
					),
					b.SpanClass("keys").T(hints("run", "run", "explain", "explain", "stop", "stop", "history", "history", "chat", "assistant", "new-tab", "new tab")),
					b.ButtonClass("help-btn", "id", "help-btn", "type", "button", "title", tip("Every command and key", "keys")).T("⌨ keys"),
				),
			),
		),
	)
	return b.String()
}

// appClass is the layout root's class list: side-off when the sidebar
// starts folded.
func (p Workbench) appClass() string {
	if p.SideHidden {
		return "app side-off"
	}
	return "app"
}

// sideSplitTitle is the sidebar edge's tooltip, which says what a press on
// it does in each state. app.js keeps it in step (syncSideTitle) once the
// page is live; the wording must match there.
func sideSplitTitle(hidden bool) string {
	if hidden {
		return tip("Show the sidebar", "sidebar")
	}
	return "Drag to resize the sidebar (double-click to reset, " + key("sidebar") + " to hide)"
}

func (p Workbench) topbar(b *element.Builder) any {
	// word is a button's word beside its glyph: at a phone's width it is
	// hidden from the eye alone, so the button keeps its name
	word := func(w string) any { b.SpanClass("w").T(w); return nil }
	b.HeaderClass("topbar").R(
		// below 700 px the sidebar is a drawer, and this is its handle
		// (app.js setDrawer); the stylesheet hides it above that
		b.ButtonClass("iconbtn", "id", "side-btn", "type", "button", "aria-expanded", "false", "aria-controls", "sidebar",
			"title", tip("Connections and tables", "sidebar"), "aria-label", "Connections and tables").T("☰"),
		b.SpanClass("brand").T("dbc"),
		// Build badge placeholder: buildbadge's script appends the short
		// commit hash here (hover for the subject and commit time). It is a
		// sibling of the brand rather than inside it, so it doesn't inherit
		// the brand's weight and letter-spacing. Left empty for an unknown
		// build, and app.css hides it then so the topbar's gap doesn't double.
		b.Span("class", "topbar-build", "data-build-badge", "").R(),
		// where the tab is: one box in a narrow window, whose name is cut
		// before its marks are; no box at all in a wide one
		b.DivClass("where").R(
			b.SpanClass("active-conn", "id", "active-conn").T(p.Active),
			// its label, in its colour (app.js drawCare)
			b.SpanClass("clabel", "id", "conn-label", "hidden", "hidden").R(),
			b.SpanClass("clabel", "id", "conn-ro", "hidden", "hidden",
				"title", "read_only = true: every write on this connection is refused").T("read-only"),
		),
		// "transaction open", while the tab's session has one, and what ends
		// it (app.js drawTx)
		b.SpanClass("tx", "id", "tx", "hidden", "hidden", "role", "group", "aria-label", "Open transaction").R(
			b.SpanClass("badge", "id", "tx-word").R(),
			b.Button("id", "tx-commit", "type", "button", "title", "Commit the open transaction").T("Commit"),
			b.Button("id", "tx-rollback", "type", "button", "title", "Roll back the open transaction").T("Rollback"),
		),
		b.SpanClass("busy", "id", "busy", "hidden", "hidden").T("●"),
		// The bar's groups, most used first (N-359): what runs, what starts
		// something new, the past, and the panes. Below 1100 px the last two
		// are rows of ⋯ instead, so the bar keeps to its line. The menus are
		// app.js's ("the top bar's menus").
		b.DivClass("actions").R(
			b.DivClass("agroup").R(
				b.DivClass("split").R(
					b.Button("id", "run", "type", "button", "title", tip("Run the statement under the caret", "run")).T("▶ Run"),
					b.Button("id", "run-menu", "type", "button", "aria-haspopup", "menu", "aria-label", "Other ways to run",
						"title", "Run every statement ("+key("run-all")+"), explain ("+key("explain")+"), explain analyze ("+key("analyze")+")").T("▾"),
				),
				// a script, pipeline or job tab's two (app.js "script tabs"),
				// in place of Run's menu; hidden in a query tab by the stylesheet
				b.Button("id", "check-btn", "type", "button",
					"title", "Compile the script without running it, and list what is wrong (errors are also marked as you type)").R(b.T("✓"), word(" Check")),
				b.Button("id", "save-btn", "type", "button", "title", tip("Save the script", "save")+" — Run saves first too").R(b.T("⤓"), word(" Save")),
				b.Button("id", "stop", "type", "button", "disabled", "disabled", "title", tip("Stop the run or connect", "stop")).R(b.T("■"), word(" Stop")),
			),
			b.DivClass("agroup").R(
				b.Button("id", "new-btn", "type", "button", "aria-haspopup", "menu",
					"title", "A new query tab, design, Go script, pipeline or job — or open one ("+key("scripts")+")").R(b.T("+"), word(" New"), b.T(" ▾")),
			),
			b.DivClass("agroup", "data-fold", "").R(
				b.Button("id", "history-btn", "type", "button", "title", tip("Past statements, here and in the TUI", "history")).T("⟲ History"),
				b.Button("id", "runs-btn", "type", "button", "title", tip("Every run of a job or a pipeline, drilled into", "runs")).T("◷ Runs"),
			),
			b.DivClass("agroup", "data-fold", "").R(
				b.Button("id", "chat-btn", "type", "button", "title", tip("The assistant: ask about the query or result", "chat")).T("✦ Assistant"),
				// the Learn SQL pane (learn.js): the interactive SQL course
				b.Button("id", "learn-btn", "type", "button", "title", tip("Learn SQL: an interactive course, from SELECT to window functions", "learn")).T("✎ Learn"),
				b.ButtonClass("iconbtn", "id", "theme-btn", "type", "button", "title", "Switch light / dark", "aria-label", "Switch light / dark").T("◐"),
			),
			b.Button("id", "more-btn", "type", "button", "aria-haspopup", "menu", "aria-label", "More: history, runs, the assistant, Learn SQL",
				"title", "History, runs, the assistant, Learn SQL, light or dark").T("⋯"),
		),
	)
	return nil
}

// sidebar is the left column: Connections over Tables, split by a bar that
// drags the Connections list's height (saved as "connsHeight"). Each half
// scrolls on its own, so a long table list never pushes the connections
// out of view — the column itself no longer scrolls.
//
//	┌ side-conns ─────────┐  natural height, capped (app.css); a drag fixes it
//	│ CONNECTIONS     + ‹ │
//	│ …                   │
//	├ side-hsplit ════════┤
//	│ TABLES ROUTINES 12 ☐rows ERD│  side-tables: the rest; the two
//	│                     │  words switch the list below
//	│ [type a schema…]    │  tfilter: only when several schemas
//	│ [type to find…]     │  find-filter: narrows the list below
//	│ …                   │  #tables scrolls; the lines above stay put
//	└─────────────────────┘
func (p Workbench) sidebar(b *element.Builder) any {
	b.AsideClass("sidebar", "id", "sidebar").R(
		b.SectionClass("side-conns", "id", "side-conns").R(
			p.connsList(b),
		),
		b.DivClass("side-hsplit", "id", "side-hsplit", "role", "separator", "aria-orientation", "horizontal",
			"title", "Drag to resize the connections list (double-click to reset)").R(),
		b.SectionClass("side-tables").R(
			// hrow, like the Connections heading: the label left, the
			// rows box and ERD button right. The button draws the whole
			// connection's diagram; one table's neighbourhood is on the
			// table's own right-click menu (app.js).
			//
			// The rows box is unticked on every new tab: each count is an
			// exact count(*), a scan of the table, so it runs only when
			// asked for (db/rowcount.go). app.js ticks it to the tab's
			// state (sideState.RowCounts) whenever it draws a sidebar.
			//
			// The list below is the schema's catalog in three headed,
			// foldable sections — Tables, Views, Routines (app.js
			// drawTables) — so the heading names it all: the pickers
			// above and the find box serve every section. Routines is a
			// section only on a driver that stores them, and is read
			// only once unfolded (Workspace.ShowRoutines).
			b.H2Class("hrow").R(
				b.SpanClass("smodes").R(
					b.SpanClass("smode on", "title", "The schema's tables, views and routines — click a section's ▾/▸ to fold or show it").T("Catalog"),
					b.SpanClass("count", "id", "table-count").R(),
				),
				b.SpanClass("hbtns").R(
					b.LabelClass("hchk", "id", "row-counts-box",
						"title", "Show each table's row count — an exact count(*) per table, which can take a while on big tables").R(
						b.Input("type", "checkbox", "id", "row-counts").R(),
						b.T("rows"),
					),
					b.ButtonClass("hadd herd", "id", "erd-all", "type", "button",
						"title", "Diagram the connection's tables and keys (ERD)", "aria-label", "Entity-relationship diagram").T("ERD"),
				),
			),
			// the database and schema pickers: the levels above the
			// tables, so a server with many databases, each with many
			// schemas, is browsed a level at a time rather than listed
			// whole (db/navigate.go). Each is hidden until there is more
			// than one thing to pick. Type-to-filter comboboxes rather
			// than <select>s (whose popup the page cannot make scroll or
			// search): app.js fills each list as you type, and remembers
			// the schema per connection. Picking a database connects to
			// it; picking a schema loads its tables.
			b.DivClass("tfilter", "id", "db-filter", "hidden", "hidden").R(
				b.DivClass("trow").R(
					b.LabelClass("tlabel", "for", "table-db").T("db"),
					b.Input("id", "table-db", "type", "search", "role", "combobox",
						"aria-label", "Database", "aria-autocomplete", "list",
						"aria-expanded", "false", "aria-controls", "db-list",
						"title", "Switch to another database on this server: type to find it, Enter to pick (Tab: pick and go on to its schemas)",
						"spellcheck", "false", "autocomplete", "off").R(),
				),
				b.UlClass("schema-list", "id", "db-list", "role", "listbox", "hidden", "hidden").R(),
			),
			b.DivClass("tfilter", "id", "table-filter", "hidden", "hidden").R(
				b.DivClass("trow").R(
					b.LabelClass("tlabel", "for", "table-schema").T("schema"),
					b.Input("id", "table-schema", "type", "search", "role", "combobox",
						"aria-label", "Schema", "aria-autocomplete", "list",
						"aria-expanded", "false", "aria-controls", "schema-list",
						"title", "Show the tables of one schema: type to find it, Enter to pick (Tab: pick and go on to find a table)",
						"spellcheck", "false", "autocomplete", "off").R(),
				),
				b.UlClass("schema-list", "id", "schema-list", "role", "listbox", "hidden", "hidden").R(),
			),
			// the level below the schema: a find box over the tables list
			// itself. A schema picked with Tab or Enter moves the keyboard
			// here, so typing finds a table at once. It narrows #tables in
			// place (no list of its own), and its arrows and Enter act on
			// that list's selected row. A box rather than type-ahead on
			// the rows, whose c and e are keys of their own: a name
			// starting with either could not be typed there. Shown while
			// the tab is on a connection (app.js drawFindBox).
			b.DivClass("tfilter", "id", "find-filter", "hidden", "hidden").R(
				b.DivClass("trow").R(
					b.LabelClass("tlabel", "id", "find-label", "for", "table-find").T("name"),
					b.Input("id", "table-find", "type", "search",
						"aria-label", "Find a table, view or routine", "aria-controls", "tables",
						"placeholder", "type to find a table, view or routine",
						"title", "Find in the open sections: type part of a name — ↑↓ move, Enter previews its rows, Esc clears",
						"spellcheck", "false", "autocomplete", "off").R(),
				),
			),
			b.Ul("id", "tables").R(),
		),
	)
	return nil
}

// connsList is the Connections heading and list.
func (p Workbench) connsList(b *element.Builder) any {
	b.Wrap(func() {
		b.H2Class("hrow").R(
			b.T("Connections"),
			// the row's buttons are grouped so the heading's space-between
			// keeps the label left and both buttons together on the right
			b.SpanClass("hbtns").R(
				b.ButtonClass("hadd", "id", "conn-add", "type", "button",
					"title", "Add a connection, or start Postgres in Docker", "aria-label", "Add a connection", "aria-haspopup", "menu").T("+"),
				// folds the column away; the › tab on the edge (side-split)
				// is its mirror and brings it back
				b.ButtonClass("hadd side-fold", "id", "side-fold", "type", "button",
					"title", tip("Hide the sidebar", "sidebar"), "aria-label", "Hide the sidebar").T("‹"),
			),
		)
		// conns.js redraws this list when a connection is added, edited or
		// removed (draw): keep the two in step
		b.Ul("id", "conns").R(
			element.ForEach(p.Conns, func(c config.Connection) {
				cls := "conn-item"
				if c.Name == p.Active {
					cls += " active"
				}
				attrs := []string{"type", "button", "data-conn", c.Name, "data-driver", c.Driver}
				if c.Web {
					// added in the browser: the one kind it may edit or remove
					attrs = append(attrs, "data-saved", "1", "title", c.Name+" — added here; right-click to edit or remove")
				}
				if c.AIRows {
					// the edit form's checkbox starts from this
					attrs = append(attrs, "data-airows", "1")
				}
				if c.Introspect != "" {
					// the edit form's Introspect select starts from this
					attrs = append(attrs, "data-introspect", c.Introspect)
				}
				// what marks the connection (config.Care): the row's own
				// colour, and where app.js careOf reads both for the tabs
				// and the header
				if c.Label != "" {
					attrs = append(attrs, "data-label", c.Label)
				}
				if c.Color != "" {
					attrs = append(attrs, "data-color", c.Color)
				}
				if c.ReadOnly {
					attrs = append(attrs, "data-readonly", "1")
				}
				if c.ConfirmWrites != "" {
					attrs = append(attrs, "data-confirm", c.ConfirmWrites)
				}
				// the edit form's TLS fields start from these, and data-tls
				// marks the entry in the list (css: .conn-item[data-tls])
				for _, kv := range [][2]string{{"data-tls", c.TLS}, {"data-tls-ca", c.TLSCA},
					{"data-tls-cert", c.TLSCert}, {"data-tls-key", c.TLSKey},
					// a ${VAR} reference (config.TLSOpts.Check), never the passphrase
					{"data-tls-key-password", c.TLSKeyPassword}} {
					if kv[1] != "" {
						attrs = append(attrs, kv[0], kv[1])
					}
				}
				b.Li().R(
					b.ButtonClass(cls, attrs...).R(
						b.SpanClass("name").T(c.Name),
						b.Wrap(func() {
							if c.Label != "" {
								b.SpanClass("clabel").T(c.Label)
							}
						}),
						b.SpanClass("driver").T(c.Driver),
					),
				)
			}),
		)
	})
	return nil
}

// chat is the assistant pane. Everything in it but the chrome is drawn by
// chat.js from the server's transcript, so it arrives empty.
func (p Workbench) chat(b *element.Builder) any {
	b.AsideClass("chat", "id", "chat", "hidden", "hidden", "aria-label", "Assistant").R(
		b.DivClass("chat-split", "id", "chat-split", "role", "separator", "aria-orientation", "vertical",
			"title", "Drag to resize (double-click to reset)").R(),
		b.DivClass("cbar").R(
			b.ButtonClass("cmodel", "id", "chat-model", "type", "button", "title", "Model, effort and assistant").T("✦ Assistant ▾"),
			b.ButtonClass("cstop", "id", "chat-stop", "type", "button", "hidden", "hidden", "title", tip("Stop the answer", "stop")).T("■ stop"),
			b.Button("id", "chat-new", "type", "button", "title", "Save this conversation and start a new one").T("⟲ new"),
			b.ButtonClass("mclose", "id", "chat-close", "type", "button", "title", "Close the pane (the conversation stays)").T("✕"),
		),
		b.DivClass("ctrans", "id", "chat-trans", "tabindex", "-1", "aria-live", "polite").R(),
		b.DivClass("csign", "id", "chat-sign", "hidden", "hidden").R(),
		b.LabelClass("cctx", "title", "What goes with the next question — click to send the question alone").R(
			b.Input("type", "checkbox", "id", "chat-attach", "checked", "checked").R(),
			b.Span("id", "chat-ctx").T("with: …"),
		),
		b.DivClass("ccomp").R(
			b.TextArea("id", "chat-input", "rows", "2", "spellcheck", "true", "aria-label", "Ask the assistant",
				"placeholder", "ask about the query or result…").R(),
			b.Button("id", "chat-send", "type", "button", "title", "Send (Enter; Shift+Enter adds a line)").T("⏎ send"),
		),
	)
	return nil
}

// learn is the Learn SQL pane: the course's chrome, its content drawn by
// learn.js from the server's outline and lessons (web/learn.go), so it
// arrives empty. It takes the assistant's column — the two open one at a
// time — and has its own width (--learn-w), dragged on its left edge.
//
//	┌ ☰ Learn SQL ─────────── 12 / 96 ✓ ✕ ┐
//	│ the lesson (or the contents, ☰)      │  scrolls
//	│   prose, ```sql blocks: ▶ Try ⤓ ⧉    │
//	│   ┌ Exercise 2.1.1 ─────────── ✓ ┐   │
//	│   │ prompt                         │   │
//	│   │ ✎ Open ✓ Check Hint Expected … │   │
//	│   │ the verdict                    │   │
//	│   └────────────────────────────────┘   │
//	├ ‹ Prev     ⟲ Reset the shop   Next › ┤
//	└────────────────────────────────────────┘
func (p Workbench) learn(b *element.Builder) any {
	b.AsideClass("learn", "id", "learn", "hidden", "hidden", "aria-label", "Learn SQL").R(
		b.DivClass("learn-split", "id", "learn-split", "role", "separator", "aria-orientation", "vertical",
			"title", "Drag to resize (double-click to reset)").R(),
		b.DivClass("lbar").R(
			b.ButtonClass("ltoc", "id", "learn-toc", "type", "button", "aria-pressed", "false",
				"title", "The course's contents — every lesson, with your progress").T("☰ Learn SQL"),
			b.SpanClass("lprog", "id", "learn-prog", "aria-live", "polite").R(),
			b.ButtonClass("mclose", "id", "learn-close", "type", "button", "title", "Close the pane (your progress stays)").T("✕"),
		),
		b.DivClass("learn-body", "id", "learn-body", "tabindex", "-1").R(),
		b.DivClass("lfoot").R(
			b.Button("id", "learn-prev", "type", "button", "title", "The lesson before").T("‹ Prev"),
			b.Button("id", "learn-reset", "type", "button",
				"title", "Put the shop's tables and rows back as the course found them — your progress stays").T("⟲ Reset the shop"),
			b.Button("id", "learn-next", "type", "button", "title", "The next lesson").T("Next ›"),
		),
	)
	return nil
}

// key is the key that gives a command in the page (package commands, the
// one table of them), as it is shown: "Ctrl+Enter".
func key(id string) string { return commands.Key(commands.Web, id) }

// tip is a button's title: what it does, then its command's key.
func tip(what, id string) string { return what + " (" + key(id) + ")" }

// hints is the status bar's row of keys, from pairs of a command and the
// word for it.
func hints(pairs ...string) string {
	var out []string
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, key(pairs[i])+" "+pairs[i+1])
	}
	return strings.Join(out, " · ")
}

// scripts are the workbench's modules, in load order: core first (the
// shared API, log and state), app last (boot, which uses all the others).
var scripts = []string{"core.js", "ui.js", "commands.js", "editor.js", "grid.js", "plan.js", "planview.js", "erdview.js", "hl.js", "chat.js", "conns.js", "tabgroups.js", "drafts.js", "snippets.js", "scripts.js", "stage.js", "pipelines.js", "runs.js", "jobs.js", "designer.js", "learn.js", "palette.js", "app.js"}

// head is the <head> every page shares: the theme as CSS variables, the
// stylesheet, and the script (deferred, so it runs once the DOM is parsed).
func head(b *element.Builder, title, ver string) any {
	b.Head().R(
		b.Meta("charset", "utf-8").R(),
		b.Meta("name", "viewport", "content", "width=device-width, initial-scale=1").R(),
		b.Title().T(title),
		b.Link("rel", "icon", "href", "/favicon.ico").R(),
		// Build badge: the commit this binary was built from, shown beside the
		// topbar brand (see topbar) so a stale install or a lagging Mac app
		// bundle is visible at a glance. Head() inlines the badge's styles, the
		// build data and its small script, and is "" for an unknown build.
		//
		// It goes BEFORE app.css deliberately: the package declares its --bb-*
		// colours on :root, and app.css re-points them at the theme variables.
		// Coming later at equal specificity is what lets app.css win.
		//
		// Its scripts are inline; the CSP allows them by hash (see
		// buildbadge.go), which is why this reads the cached copy.
		b.Text(badgeHead()),
		b.Link("rel", "stylesheet", "href", "/theme.css").R(),
		b.Link("rel", "stylesheet", "href", "/static/css/app.css?v="+ver).R(),
		b.Link("rel", "stylesheet", "href", "/static/css/plan.css?v="+ver).R(),
		b.Wrap(func() {
			// deferred, so they run in this order once the DOM is parsed;
			// see core.js for what each one hangs on window.dbc
			for _, js := range scripts {
				b.Script("src", "/static/js/"+js+"?v="+ver, "defer", "defer").R()
			}
		}),
	)
	return nil
}

// SignIn is what a browser without a session gets: where to find the link.
// There is no password form — the secret travels in the URL dbc web opened
// (and printed), and that is the only way in for a browser.
func SignIn(ver string) string {
	b := element.AcquireBuilder()
	defer element.ReleaseBuilder(b)
	b.Html("lang", "en").R(
		b.Head().R(
			b.Meta("charset", "utf-8").R(),
			b.Title().T("dbc web — sign in"),
			b.Link("rel", "stylesheet", "href", "/theme.css").R(),
			b.Link("rel", "stylesheet", "href", "/static/css/app.css?v="+ver).R(),
		),
		b.Body().R(
			b.DivClass("signin").R(
				b.H1().T("dbc web"),
				b.P().T("This browser is not signed in. Open the link dbc web printed in the terminal "+
					"when it started — it carries this launch's secret."),
				b.P().R(
					b.T("Restarted dbc web? Every restart signs browsers out; the new link is in the terminal."),
				),
			),
		),
	)
	return b.String()
}

// Error is the page for a request that went nowhere (404) or failed (500):
// the status, what happened, and the way back to the workbench.
func Error(ver string, status int, title, msg string) string {
	b := element.AcquireBuilder()
	defer element.ReleaseBuilder(b)
	b.Html("lang", "en").R(
		b.Head().R(
			b.Meta("charset", "utf-8").R(),
			b.Meta("name", "viewport", "content", "width=device-width, initial-scale=1").R(),
			b.Title().T("dbc web — "+title),
			b.Link("rel", "icon", "href", "/favicon.ico").R(),
			b.Link("rel", "stylesheet", "href", "/theme.css").R(),
			b.Link("rel", "stylesheet", "href", "/static/css/app.css?v="+ver).R(),
		),
		b.Body().R(
			b.DivClass("signin").R(
				b.H1().R(b.SpanClass("errcode").T(strconv.Itoa(status)), b.T(" "+title)),
				b.P().T(msg),
				b.P().R(b.A("href", "/").T("← back to the workbench")),
			),
		),
	)
	return b.String()
}
