# UI/UX improvement: what gets in the way today, and the order to fix it

Raised 2026-12-22. The ask: take a deep look at dbc's UI/UX and plan its
improvement, with ease of use, intuitiveness, convenience and responsiveness
as the keys.

**Accepted 2026-12-22**, all six phases (N-343, now closed). Items are numbered
U-1 to U-32 here, and each one not yet built is on the living list
(`ai_docs/todo/next-list.md`) under its own N-number. The list says what is
done; this file holds the order, the evidence and the decisions.

| Phase | On the list as |
|---|---|
| 1 · fix what misleads | U-1 … U-5 = N-346 … N-350 · U-6 done · U-7 … U-9 = N-351 … N-353 |
| 2 · make writes safe | U-10 … U-13 = N-354 … N-357 |
| 3 · make features findable | U-14 … U-18 = N-358 … N-362 |
| 4 · results easier to work with | U-19 … U-24 = N-363 … N-368 |
| 5 · queries easier to write | U-25 … U-28 = N-369 … N-372 |
| 6 · fit the window | U-29 … U-32 = N-373 … N-376 |

## The one-paragraph version

dbc is fast and does a great deal. What holds it back is that it often
doesn't tell you what just happened, and that most of what it can do is found
only by reading. A click on Run shows 1,000 rows in about 16 ms, but the web
grid doesn't say the result was cut, an export of it doesn't either, and a
failed connect leaves the status bar reading "ready". The keys list in dbc web
is an unfilterable dialog that scrolls sideways through nine screens. A
`DELETE` with no `WHERE` runs on any connection with no question, and nothing
marks which connection is production. The plan has six phases: fix what
misleads or is broken, make writes safe, make features findable, make results
easier to work with, make queries easier to write, then fit the layout to the
window. Phase 1 is small commits and should go first whatever happens to the
rest.

## How it was checked

On 2026-12-22, against `main` at `4048bf0`, with a fresh build, a scratch HOME
and a scratch SQLite shop database (5 tables, 1 view, about 15,000 rows).

- **dbc web, rendered:** headless Chrome at 1440, 1100, 900, 700 and 420 px
  wide. About 30 screens: first load, first run with no config, runs, errors, a
  dead server, menus, dialogs, 15 tabs, light theme, assistant, Learn, design.
  Suspected defects were then measured in the page.
- **The TUI, rendered:** the real binary in a pseudo-terminal at 140×45,
  100×30 and 80×24.
- **Read:** the README, the earlier plans, the living list with its Roadmap
  and Non-goals, and the code each item names.

Each finding says **seen** (on screen or measured) or **read** (from code).

**Not checked:** Postgres and MySQL (so schema pickers, notices and error
positions are from code), Safari and Firefox, Windows and Linux, a real
terminal emulator, a screen reader, a live assistant, and the pipeline and job
canvases. No user was watched using dbc: the priorities are a reviewer's
judgement.

## What already works, and stays

- Speed. Click to rows is 16 ms for 1,000 rows on local SQLite, and the page
  is ready in 167 ms on loopback. "Responsive" here means feedback and layout.
- One engine under both UIs (`workspace`), so a fix to wording or behaviour
  usually lands in both at once.
- Real sessions per tab, consoles kept per database, results kept per
  connection, and pinning.
- Dimmed menu rows that say why they can't run. The TUI's hints that follow
  the focused pane. Rich copy into Teams. The plan view.

## Rules the items follow

1. **Say it where the user is looking.** The log is the record, not the
   message.
2. **Never let a partial thing look whole.** This covers a cut result, a failed
   connect and a stale grid.
3. **One action, one name, one key** in both UIs, from one table in code.
4. **Everything reachable by typing its name.** Keys are a shortcut, not the
   only way in.
5. **Ask before the irreversible, and only then.** A prompt that fires on
   harmless things teaches people to click through it.
6. **An item lands in both UIs, or says why not.**

## Findings

| What happens | Evidence |
|---|---|
| Web: the results bar says "1000 rows" for a cut result. Only the log and the status bar say "truncated", and the next status replaces the latter. The TUI's title does say it | seen; `drawInfo`, `web/static/js/grid.js:606` |
| Web: exporting that result logs "downloaded … the result (1000 rows)", with no word that rows are missing. The TUI's export has no warning either | seen (web); read (TUI, `tui/modals.go:323`) |
| A connect that fails leaves "ready on shop" (web) or the last result's summary (TUI) in the status bar. The reason is in the log only | seen in both |
| Errors in the log end in Go internals: `location[db/manager.go:1078], function[dbc/db.wrapRunErr]`. At 80×24 those are the only lines left in view. Headless output was already cleaned up (`errline.go`) | seen in both |
| After a failed query the grid still shows the previous result, unmarked | seen (web) |
| Web: the F1 dialog's content is 7,722 px wide in an 858 px box, 115 rows, no filter | seen; `.keyhelp`, `app.css:1173` |
| Web: with 15 tabs the active tab and the **+** are both outside the strip, and nothing scrolls them into view | seen; `renderTabs`, `app.js:4706` |
| TUI: with nine tabs at 100 columns and below, every "Query N" reads "Que…" | seen; `tui/tabs.go:836` |
| TUI: at 100 columns and below, the toolbar is nine bare glyphs (`▶ ■ ◈ ⧉ ⤓ ⌕ ƒ ▦ ✦`), and hovering one doesn't name it | seen; `tui/layout.go:116` |
| Web below 1000 px: the assistant and Learn panes start 40 px down, but the wrapped topbar is 65 px tall, so they cover its buttons | seen (assistant); read (Learn). `app.css:909,1038` |
| Web: SQL strings are pure red, functions magenta, and `JOIN`, `LIKE` and `AND` grey, in both themes. Monaco's own `string.sql` rules win over dbc's `string` | seen; `defineTheme`, `editor.js:1076` |
| The Learn button opens its pane but doesn't close it; the Assistant button does both | seen; `learn.js:93` |
| `s` in the grid sorts in the web and shares the result with the assistant in the TUI | read; `grid.js`, `tui/resulttabs.go:436` |
| No guard on `DELETE`/`UPDATE` without `WHERE`, no read-only connection, no colour or label for production | seen (`DELETE`); read (`config.Connection`) |
| The "session state" badge appears after any statement that isn't a plain read, so an autocommitted `INSERT` later triggers "may hold a transaction" prompts | seen (the badge); read (the prompts). `db/effect.go:13`, `db/manager.go:894` |
| Run stays enabled during a run, and the results pane keeps showing the old result with no sign of the new one | seen |
| Web: "copied…" and "downloaded…" appear only in the log | seen |
| Web: the grid has no find (`/` does nothing), and no key moves from the editor to the grid | seen; read |
| First run: an empty editor and one line of grey text. The TUI's editor has a prompt; the web's Monaco has none | seen |
| Neither UI can filter rows, total a selection, fetch past `max_rows`, or show a column's type in the header | read; `model.Result` has no types |

## Phase 1: fix what misleads or is broken

Small commits, each with a test. **S** is one or two files, **M** is several
files or both UIs, **L** is several commits.

- **U-1 · A cut result says so everywhere (M).** Send `Truncated` with the web
  grid's payload. Draw `first 1,000 rows · more on the server` in the warning
  colour in both UIs' results bar. Export and whole-result copy say
  "incomplete: the first 1,000 rows" in the message, and the export dialog says
  it before the file is written.
  *Done when:* no path takes a cut result out of dbc without the words.
- **U-2 · Failures reach the eye (M).** A failed connect sets the status bar to
  the error and marks the connection's row until the next try. A failed run
  puts the error above the grid, with the old result dimmed under
  "previous result". This revisits N-291, which chose the status bar alone; the
  bar stays, and the grid stops looking current.
- **U-3 · Plain errors in the UI (S).** Move `errline.go`'s wording into a
  shared package and use it for the log in `workspace`. Print Postgres's
  repeated dial error once. `DBC_LOG_ERRORS=1` keeps the internals.
- **U-4 · The web keys dialog reads top to bottom (S).** Scroll an outer box
  and put the columns on an inner one, so the height limit stops forcing
  sideways columns. Add the TUI's filter box. U-14 later builds on it.
- **U-5 · Tabs stay findable (S).** Web: scroll the active tab into view on
  every redraw, and keep **+** fixed at the right with a `▾` list of all tabs.
  TUI: shorten from the middle (`Qu…9`) or show the number alone, never nine
  equal labels.
- **U-6 · Side panes clear the topbar (S).** *Done 2026-12-22.* Position the
  narrow-width assistant and Learn panes from the topbar's real height.
- **U-7 · SQL colours are dbc's (S).** Add `string.sql`, `operator.sql` and
  `predefined.sql` rules to the theme. `JOIN`, `AND` and `LIKE` should look
  like `FROM`, as they do in the plan view.
- **U-8 · Small inconsistencies (S).** Learn's button toggles (*done
  2026-12-22*). Say "1 row", not
  "1 rows". In both grids `o` and `s` sort and only `S` shares. A new tab stops
  logging two lines about its console.
- **U-9 · Run and Stop tell the truth (S).** While a run is going, Run is
  disabled and Stop is lit. The results pane shows `running… 3.2s · Stop` over
  the dimmed old result.

## Phase 2: make writes safe

- **U-10 · A connection has a colour and a role (M).** Two optional keys,
  `label = "prod"` and `color = "red"`, in the config and both connection
  forms. The colour marks the connection's row, its tabs, the topbar name and a
  thin line over the editor. The label is always written out, so nothing rests
  on colour alone.
- **U-11 · Read-only connections (M).** `read_only = true`. Where the engine
  can enforce it, it does (Postgres `default_transaction_read_only`, SQLite
  `query_only`, MySQL `SET SESSION TRANSACTION READ ONLY`). dbc also refuses
  writes by its own classifier (`db/effect.go`), so the message is clear. It
  covers scripts, pipelines and `dbc copy` too, or it isn't a promise.
- **U-12 · Ask before the statement you'd regret (M).** `UPDATE` or `DELETE`
  with no `WHERE`, `DROP` and `TRUNCATE` ask once, naming the connection and
  the statement, with Cancel focused. `confirm_writes = "risky" | "all" |
  "off"` sets it per connection. Headless runs never ask. Needs a "has a
  top-level WHERE" test in `sqlsplit`, with fuzz cases, because a wrong "yes"
  is the dangerous answer.
- **U-13 · Show the real transaction (M).** Replace "session state" with
  `transaction open`, carrying **Commit** and **Rollback**. Postgres reports
  the true state (`pgconn.TxStatus`). For SQLite, MySQL and bytdb, find out
  what the drivers expose, and keep today's cautious guess where they expose
  nothing. The close and disconnect prompts then fire only when something would
  be lost.

## Phase 3: make features findable

- **U-14 · One command table, one palette (L).** Today the same keys are
  written by hand in `tui/help.go`, `app.js` `KEYS`, the README and the menus.
  Put them in one Go package: id, name, keys per UI, where it applies, and why
  it can't run now. From it draw F1 as a palette in both UIs: type "transp",
  press Enter, it runs. Tables, connections, consoles and scripts are findable
  in the same box. F1 because browsers keep some other chords for themselves.
  A test fails when a command has no entry.
- **U-15 · A toolbar in groups (M).** Web: eleven controls of equal weight
  become `Run ▾` (run, run all, explain, analyze) with Stop, then `New ▾`
  (query, design, script, pipeline, job), then History and Runs, then the
  Assistant and Learn toggles at the right. Below 1100 px the last groups fold
  into `⋯` instead of wrapping. TUI: when labels don't fit, keep them on Run,
  Stop, Copy and Ask, and move the rest behind `⋯ More`. Hovering any button
  names it in the status bar.
- **U-16 · Short messages near the action (S).** Web: one quiet line at the
  bottom right for "copied 3×4 cells" and "downloaded x.csv". Errors stay until
  dismissed. The TUI uses its status bar. The log still gets every line.
- **U-17 · A first run that leads somewhere (M).** With no saved history, the
  results pane offers four actions: run a sample on the demo, add a connection,
  start Postgres in Docker, open Learn SQL. The web editor gets the TUI's
  prompt text. Empty states elsewhere name the next step.
- **U-18 · Keyboard reach in the web (S).** `F6` and `Shift+F6` cycle sidebar,
  editor, results and log, with a visible focus ring. `/` in the grid finds, as
  in the TUI, with `n` and `N`.

## Phase 4: make results easier to work with

- **U-19 · Get the rest (M).** Next to the cut notice: `fetch 10,000`,
  `fetch all` and `export all`. Each reruns the statement with another cap, and
  only when it is a plain read. "Export all" streams to the file, so memory
  doesn't grow with the result.
- **U-20 · Filter the rows in hand (M).** Type to keep matching rows, or
  right-click a cell for "only this value" and "not this value". It works on
  rows already fetched and says so when the result was cut. Both grids already
  draw through a display order, so a filter is a shorter order. Copy and export
  follow the view.
- **U-21 · Selection totals (S).** Selecting numbers shows `12 cells · sum
  1,204.50 · avg 100.38 · min · max` in the results bar.
- **U-22 · Copy as SQL (S).** `IN ('a','b')` from a column, and `INSERT`
  statements from rows, quoted by the connection's dialect.
- **U-23 · Columns that explain themselves (M).** Carry types on
  `model.Result`. Show the type under or beside the name, and mark keys when
  the result is one table's preview. On a foreign key's value, "go to
  customers 42" opens that row in a new result tab.
- **U-24 · Zoom the results in the web (S).** `z`, as in the TUI, and a
  double-click on the results bar.

## Phase 5: make queries easier to write

- **U-25 · Columns in the sidebar (M).** A `▸` on a table opens its columns
  with types and keys, from the schema completion already reads. Click inserts
  a name. "Show columns" stays for the full listing.
- **U-26 · Point at the error (M).** Postgres sends the character position;
  mark it in both editors and put the caret there on click. Where an engine
  names only a token (`near "x"`), mark it when it occurs once in the
  statement, and otherwise mark the statement.
- **U-27 · Parameters (M).** A statement with `:name` or `$1` asks for values
  before it runs, remembers the last ones per console, and binds them rather
  than pasting text. The scanner has to tell `:name` from `::type`, strings and
  a slice, so `sqlsplit` finds them.
- **U-28 · A history worth searching (M).** Record outcome, duration and row
  count (new optional fields, so old files still read). Show the full statement
  beside the list, mark failures, star a statement to keep it, and add "run
  again" in a new tab. Show the database's name, not its key
  (`shop.db-938973a1`).

## Phase 6: fit the window

- **U-29 · The log folds to one line (M).** Its last message stays visible, and
  it opens by itself on an error. At 80×24 the log takes 7 of 24 rows and the
  grid shows 6 rows of data.
- **U-30 · Small windows get a layout, not a squeeze (M).** Web below 700 px:
  the sidebar becomes a drawer, and the toolbar is one row (three today). TUI
  below 100 columns: the sidebar starts folded unless the user chose otherwise,
  and the assistant takes the work column instead of leaving a 22-column
  editor.
- **U-31 · The plan starts at the plan (S).** Its title, buttons, facts and
  statement take about 250 px before the graph, which had about 90 px at
  1440×900. Use one header row and fold the statement.
- **U-32 · Targets you can hit (S).** The sidebar's `+` and `‹` are 17×14 px,
  and the log's buttons 16 px tall. Make them at least 24×24. Offer
  "comfortable" and "compact" rows in the grid.

## Later, if wanted

- **Editing cells in the grid.** It is the largest convenience missing compared
  with other clients, and the riskiest. It needs a single-table result with its
  primary key, a review of the SQL before it runs, and U-10 to U-13 in place
  first. It deserves its own plan.
- Saved layouts per kind of work (write, read, explain).

Left alone, as already decided: noticing dropped connections (N-099), stopping
a container that is in use (N-160). Already on the Roadmap and not repeated: a
light/dark switch in the TUI (N-117), renaming result tabs there (N-219), the
designer there (N-230), Learn SQL there (N-340).

## Decisions

Answered by the author on 2026-12-22.

| Question | Decided | Turned down |
|---|---|---|
| Which writes ask by default (U-12)? | "risky" on every connection | Ask only on connections labelled production; ask nothing by default |
| F1 becomes the palette (U-14)? | Yes, with the keys list as what an empty box shows | Keep F1 for keys and give the palette its own chord |
| `s` in the TUI's grid sorts instead of sharing (U-8)? | Yes. Sharing by accident sends rows out | Remove `s` from both; leave it |
| Is cell editing in scope? | Not in this plan. A plan of its own, considered after phase 2 | Raise that plan now |

## Order, and what depends on what

```
phase 1  U-1 … U-9      independent; any order. U-1, U-2, U-4, U-5 first
phase 2  U-10 ─► U-11 ─► U-12        U-13 stands alone
phase 3  U-14 ─► U-15                U-16, U-17, U-18 stand alone
phase 4  U-1 ─► U-19                 U-23 needs types on model.Result
phase 5  independent of each other
phase 6  U-15 ─► U-30                U-29, U-31, U-32 stand alone
```

If only one more phase follows phase 1, make it phase 2: it is the only one
that prevents lost data.

## Working it

- One commit per item with its N-number, both UIs together, README and help
  updated in the same commit. After U-14, help comes from the table.
- **Test at more than one size.** `tui/e2e` runs only at 140×45, and `web/e2e`
  at 1400×900 but for one accessibility step. That is why the narrow-window
  defects got through. Add 100×30 and 80×24, and 900 and 420 px, for the steps
  that look at layout.
- U-11, U-12 and U-13 need the live Postgres and MySQL suites, and U-26 needs
  Postgres.
- Keep today's speed: the frame, keystroke and completion budgets already in
  the tests must still pass with the palette, the filter and the totals in.

## How we'll know it worked

- Someone new gets from first launch to their own query's rows without opening
  the README.
- Any command is reached by typing part of its name.
- No cut result, failed connect or stale grid can be mistaken for a good one.
- No unqualified write reaches a production connection without a question.
- Every control is reachable at 420 px wide and at 80×24.
