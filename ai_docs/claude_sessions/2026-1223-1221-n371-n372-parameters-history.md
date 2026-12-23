# Values for a statement, and a history worth searching (N-371, N-372)

Session: `4af01257-1c23-4be3-8517-8a803b00312d`

## Ask

The tenth wrap of an unattended `/work-next-list` run over the whole Open
section of `ai_docs/todo/next-list.md`. These two items finish phase 5 of the
UI/UX plan (`ai_docs/plans/opus5.6-uiux-improv.md`, U-27 and U-28).

## What was done

| Commit | What |
| --- | --- |
| `6dfd24c` | N-371: a statement with parameters asks for its values |
| `fcd7c81` | A plan replaced within a frame no longer fits the one before it (no ID) |
| `6419579` | N-372: a history that says how each run ended, and runs one again |

### N-371, parameters

- `sqlsplit/params.go`: `Params` finds `:name`, `$1` and, on MySQL and SQLite,
  `?`, and leaves casts, slices, strings, `:=` and function bodies alone. `Bind`
  writes the engine's own placeholders; `Bound.Offset` maps a place in the SQL
  that was sent back to the SQL as typed, for the error's mark.
- `workspace/params.go`: the form (`ParamAsk`) comes before the `confirm_writes`
  question. `RunAsked` and `ExplainEditor` take `Answers`, which has both. A
  value is read as SQL would read it, except on Postgres, which types a
  parameter from where it stands and so gets the text.
- The result tab keeps the values for a rerun, "Get more" and "Export all rows";
  the plan keeps them for "explain again".
- Kept per console in `<console>.values.json` (0600), renamed and deleted with
  it; outside of a console, in memory by connection.
- `db.ExplainOptions.Args`. `hasParams` no longer takes Postgres's jsonb `?` for
  a parameter.
- Left: the editor colours only `:na` of `:naïve`, though the parameter is the
  whole name.

### N-372, history

- `userdata.Entry` has `Values`, `Result` and `Star`; `EntryID` names an entry by
  its time and connection. How a run ended and a star are lines of their own
  after the entry (`amendment`), without SQL, which an older dbc skips; the trim
  at start-up folds them in and passes over starred entries.
- `workspace/history.go`: `histRun` gathers how each statement ended and writes
  once per run; `HowItEnded` has the words for both UIs; `RunAgain` runs an entry
  into a result tab of its own. It refuses a statement of another database, and
  one of which the history kept only the start.
- TUI: the dialog moved from `tui/modals.go` to `tui/history.go`. dbc web:
  `POST …/again`, `POST …/history/star`, and the total beside the 200 listed.

### The plan view's race

`plan.js` fits the graph one frame after mounting. A second plan in that frame
left the first one's fit without a graph, or with the other's. `destroy` cancels
it now. It was in the code before this run and showed up in the browser suite.

## Tests

- Unit, browser and terminal suites, `go vet` and staticcheck, in parallel
  shards, for each commit. N-371's run passed whole. N-372's had one failing
  browser shard, the plan view's race; it passed after the fix.
- N-371 on all four engines, live Postgres 17 and MySQL 8.4 included: numbers,
  decimals, dates, booleans, NULL, `LIMIT`, `IN`, a quote in a value, a rerun, an
  error's place, an explain, and MySQL's cells with and without a parameter. The
  full live suites passed on its tree. They were not run again for N-372, whose
  outcomes were tested on SQLite.
- Looked at: both dialogs at 100×30, 80×24, 1400 and 420 px. Not looked at: the
  light theme.

## Next

Closed: N-371, N-372. Declined: None. Raised: None. Deferred: None.
Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
