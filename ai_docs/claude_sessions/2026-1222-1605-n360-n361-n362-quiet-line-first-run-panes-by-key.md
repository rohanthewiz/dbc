# A quiet line, a first run, panes by key (N-360, N-361, N-362)

Session: `4af01257-1c23-4be3-8517-8a803b00312d`

## Ask

The sixth wrap of an unattended `/work-next-list` run over the whole Open
section. This part is the rest of phase 3 of the UI/UX plan.

## What was done

| Commit | Item |
|---|---|
| `7e0cf7b` | N-360: a copy or a download is said in one quiet line |
| `a506ae4` | N-361: a first run is offered ways to start |
| `26713fc` | N-362: `F6` goes from pane to pane, and `/` finds in the grid |

### The quiet line (N-360)

- dbc web says it at the right end of the status bar (`dbc.tell` in `core.js`),
  in place of the key hints. A box over the page would have had something under
  it to cover, and could not have stayed for an error.
- Good news goes after five seconds. An error stays until its `✕` or the next
  such line.
- The TUI uses its status bar (`tell` in `tui/app.go`), but not while a query
  runs: that status is written once, when the run starts.
- It covers copies, exports, plan and diagram files, and a dump's download. The
  server's own news stays in the log.

### The first run (N-361)

- The list and its words are the engine's (`workspace/firstrun.go`): a sample
  query, add a connection, Postgres in Docker, Learn SQL.
- The sample is offered on a demo connection only. It is put in the editor,
  after any draft, and run from there.
- Learn SQL is left out of the TUI by the command table, and will appear by
  itself when N-340 gives the TUI that command.
- The test is "the history is empty", so an installation that keeps no history
  sees the list at each start, until something is run.

### Panes and find by key (N-362)

- `F6` / `Shift+F6` in dbc web: sidebar, editor, results, log. Folded panes are
  passed over. The one reached is ringed until the next key or click.
- `/`, `n`, `N` in the grid are the TUI's find. The search is on the server
  (`GET …/find`), since the page holds only some of the rows and only the heads
  of long values. The matching code moved from `tui/find.go` to
  `workspace/find.go`, and both UIs use it.
- The browser's own `Ctrl+F` was left alone.

## Tests

- New: `workspace/firstrun_test.go`, `tui/firstrun_test.go`, `web/find_test.go`,
  additions to `tui/app_test.go` and `tui/cut_test.go`, and the browser steps "a
  quiet line for copies and downloads", "a first run's ways to start" and "F6
  round the panes, and / in the grid". The "boot" step now checks what a home
  with no history is offered.
- The full set (unit parts, vet, staticcheck, the terminal suite, six browser
  shards) passed on N-362's tree, but for one CSS rule changed after it, for
  which the item's own step was run again.
- On the way, in full runs: a later step took N-360's log lines for its own, and
  N-361's step met console text an earlier step had left. Both were the steps'
  faults and were fixed there.
- Looked at in screenshots, dark theme only: each item at 1400 px, and N-360 and
  N-361 at 420 px.
- Not run: the live Postgres and MySQL suites, since no database code changed,
  and `-race`.

## Next

Closed: N-360, N-361, N-362. Declined: None. Raised: None. Deferred: None.
Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
