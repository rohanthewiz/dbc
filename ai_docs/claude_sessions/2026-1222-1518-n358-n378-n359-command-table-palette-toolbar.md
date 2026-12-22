# One command table, F1 as the palette, a toolbar in groups (N-358, N-378, N-359)

Session: `4af01257-1c23-4be3-8517-8a803b00312d`

## Ask

The fourth wrap of an unattended `/work-next-list` run over the whole Open
section. It carries on with phase 3 of the UI/UX plan: finding things.

## What was done

| Commit | Item |
|---|---|
| `05dcaa1` | N-358, first half: package `commands`, and F1 is the TUI's palette |
| `9d94e35` | N-358, second half: dbc web's palette, over the same table |
| `5081d8b` | N-378: the usages list is closed once it has settled |
| `1b8e1dd` | The colour step waits for the tab strip |
| `8841bdf` | N-359: a toolbar in groups, in both UIs |

### One command table (N-358)

- `commands.All` holds each command's id, name, other words for it, its key in
  each UI, where it works and what it needs. Keys, menus, the keys list, the
  buttons' titles and the palette all read it.
- F1 finds a command by its words and runs it. One that cannot run now says why.
- The TUI's global keys go through `commands.For` and `give`. A pane's command
  picked from the palette presses its key in that pane.
- The page gets the table as JSON. Its key handler and Monaco's bindings loop
  over it, and chords match exactly: Ctrl+Shift+K no longer stops a run.
- The README's key tables are checked against the table by a test. 7 TUI keys
  and 23 web keys had never been listed.
- A script picked in the palette opens. It never runs from there.
- Also fixed: a transposed grid carried over to a query tab with no result.

### The usages list (N-378)

- The error came from closing Monaco's usages list in the same tick as a
  selection change: it rejects every time then, and never a turn later. The
  browser steps go through `closeUsages`.

### A toolbar in groups (N-359)

    dbc web   [▶ Run|▾] [■ Stop]  [+ New ▾]  [⟲ History] [◷ Runs]  [✦ Assistant] [✎ Learn] [◐]
              at 1100 px and below, the last two groups are rows of [⋯]

    TUI       ▶ Run ^R  ■ Stop ^K  ◈ Explain ^X  ⧉ Copy ▾  …   wide
              ▶ Run  ■ Stop  ◈ Explain  ⧉ Copy  …              about 115 columns
              ▶ Run  ■ Stop  ⧉ Copy  ✦ Ask  ⋯ More             about 66
              ▶  ■  ⧉  ✦  ⋯                                    less

- The TUI's status bar names the button under the mouse, with its key, or says
  why it does nothing now.
- `New script…`, `New pipeline…` and `New job…` became commands of dbc web,
  with no key, so F1 finds them too.
- Opening scripts and saved designs went under `+ New ▾`. The plan named no
  place for them.

### A race in a browser step

A connect draws the page's header at once, and its tab strip after the
connection's console has been fetched. The connection-colour step read both in
the same instant and failed once in a full run. It waits for the strip now.

## Tests

- New: `commands/commands_test.go`, `tui/commands_test.go`,
  `web/commands_test.go`, `tui/toolbar_test.go`, and the web e2e steps "F1 finds
  and runs, every command does something" and "the top bar in groups, and its
  menus".
- After N-359: every unit part, vet, staticcheck, the terminal suite and web
  shards 1, 2, 3, 4 and 6 passed. Shard 5 stopped at the colour step. With that
  fixed, shards 1, 2, 3, 5 and 6 were run again and passed, and the step alone
  passed six times at once.
- N-378: 1 of 14 parallel runs failed before, none of 49 after.
- Looked at in screenshots: the palette at 1400, 900 and 420 px (dark theme
  only); the top bar at 1400 and 420 px in the dark theme and at 900 px in the
  light one; the TUI's bar as text at 120, 100, 80, 60 and 50 columns.
- Not run: the live Postgres and MySQL suites, since no database code changed,
  and `-race`.

## Next

Closed: N-358, N-378, N-359. Declined: None. Raised: None. Deferred: None.
Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
