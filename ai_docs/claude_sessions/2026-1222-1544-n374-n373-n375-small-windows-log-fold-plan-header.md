# Small windows, a log that folds, the plan's header (N-374, N-373, N-375)

Session: `4af01257-1c23-4be3-8517-8a803b00312d`

## Ask

The fifth wrap of an unattended `/work-next-list` run over the whole Open
section. This part is phase 6 of the UI/UX plan: fitting the window.

## What was done

| Commit | Item |
|---|---|
| `756fcb9` | N-374: small windows get a layout, not a squeeze |
| `c1bf0bb` | N-373: the log folds to one line, and an error opens it |
| `9ba107c` | Monaco's sticky scroll race is benign noise to the browser suite |
| `b3e501e` | N-375: the plan starts at the plan |

### Small windows (N-374)

- **A choice per size.** Under 100 columns the TUI's sidebar starts folded. What
  the user chooses there is kept apart from what they chose in a wide window
  (`sideHidden`, `sideShown`; `sideFolded` and `foldSide` in `tui/layout.go`).
  One flag for both would have carried a laptop split's choice to the big
  screen, and could not tell "shown" from "never touched".
- **The assistant and the work column take turns** under 100 columns. The one
  with the keyboard is on screen. A run, an explain or a tab switch brings the
  work forward (`showWork`), so nobody runs a statement they cannot see.
- `render`'s drawing of the work column moved to `drawWork`, unchanged.
- **dbc web under 700 px**: the sidebar is a drawer (`setDrawer` in `app.js`),
  closed by a run, `Esc`, a press beside it, or the keyboard going to the work.
  Picking a connection keeps it open. It is never saved.
- The top bar is one row at 420 px. An open transaction takes a second line.

### The log folds (N-373)

- `Alt+M` in both UIs, the `▾` on the title, or a click on the line.
- A short window starts folded (under 30 rows, or 600 px and less), a tall one
  open, with a choice kept for each.
- An error opens a folded log until a run on that connection succeeds, not until
  the next run starts: rerunning a statement that keeps failing would have moved
  the grid twice a run.
- Errors that a reload brings back do not open it.
- At 80×24 the grid has 10 rows of data. It had 6.

### The plan's header (N-375)

| Window | Header before | Graph seen before | Header now |
|---|---|---|---|
| 1440 px | 222 px | 68 px | one row |
| 900 px | 257 px | none | one row |
| 420 px | 361 px | none | two rows |

- The pane is 336 px high in all three. The graph now has over 55% of it.
- `▸ SQL` opens the facts and the statement, and stays as left for the next plan.
- The standalone page is the same module, and keeps its rows.

### Found on the way

- Monaco's sticky scroll throws when text is replaced by a shorter one while it
  waits for the folding ranges. Provoked, it threw 17 times in 120, and was drawn
  right each time. The browser harness ignores that one rejection, by its message
  and function.
- A `dbc web` left by one of this session's own browser runs was found and
  stopped by its process id. Which run left it is known; why it outlived the run
  is not.

## Tests

- New: `tui/narrow_test.go`, `tui/logfold_test.go`, a step in the terminal
  suite's narrow session, and the web e2e steps "a drawer for the sidebar in a
  phone's window", "the log folds to one line" and "the plan starts at the plan".
- N-374: every part passed but the terminal suite, whose 80×24 session waited for
  the sidebar that now starts folded. That session was updated and passed.
- N-373: every unit part, the terminal suite and all six web shards passed.
- N-375: the terminal suite and web shards 1 to 5 passed. Shard 6 stopped at the
  Monaco error; after the harness change shards 1, 2 and 6 passed. The unit parts,
  vet and staticcheck passed on the commit.
- Looked at in screenshots, dark theme only: the drawer, the top bar, the folded
  log, the plan at three widths, the standalone plan page.
- Not run: the live Postgres and MySQL suites, since no database code changed,
  and `-race`.

## Next

Closed: N-374, N-373, N-375. Declined: None. Raised: None. Deferred: None.
Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
