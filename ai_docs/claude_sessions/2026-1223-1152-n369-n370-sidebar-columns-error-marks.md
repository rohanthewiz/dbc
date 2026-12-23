# Columns in the sidebar, and a mark where a statement failed (N-369, N-370)

Session: `4af01257-1c23-4be3-8517-8a803b00312d`

## Ask

The ninth wrap of an unattended `/work-next-list` run over the whole Open
section of `ai_docs/todo/next-list.md`. These are the first two items of phase 5
of the UI/UX plan (`ai_docs/plans/opus5.6-uiux-improv.md`, U-25 and U-26).

## What was done

| Commit | What |
| --- | --- |
| `7c9192c` | N-369: a table in the sidebar opens to its columns; a click or Enter puts a name in the editor |
| `175a55e` | N-370: a failed statement is marked where it went wrong, in both editors |

### N-369, columns in the sidebar

- `workspace/tablecols.go`: `OpenTable`, `OpenTables`. The columns are those of
  the schema completion keeps, so opening a table reads nothing of its own. The
  ones last seen stay while the schema is read again.
- TUI `tui/tablecols.go`: `▸`/`▾` on a table's row, `→` and `←` as in a tree,
  sections included. dbc web: `web/tablecols.go` (`GET`/`POST …/opencols`) and
  the rows in `app.js`.
- Names taken one right after another make a list. A click goes on in the
  editor; Enter, and a click in a narrow window's drawer, stay in the list.
- Found by the browser step: a second `→` while the columns were still being
  read went on to the next table. It now goes only to a row under the table, in
  both UIs. And an insert took the focus, which closed the narrow drawer:
  `dbc.editor.insert(s, stay)` can leave it.

### N-370, where the error is

- `workspace/errspot.go`: `Spot`, from Postgres's position in characters,
  bytdb's `pos`/`column`/`table` fields, the rest of the statement MySQL quotes,
  and SQLite's token or name. A token or name counts only when the statement's
  code has it once; otherwise the statement's lines are marked.
- The statement is looked up in the editor's text at each draw, so the mark
  moves with edits around it and goes with an edit in it.
- `F8`, "Go to the error" in the palette, and `→ line 3` on the note.
- Found by the browser step: decorations set inside Monaco's change event are an
  error to it, so the page marks once the event is over.
- An EXPLAIN that fails has no mark: it has no note over the results either.

## Tests

- Unit, browser and terminal suites, `go vet` and staticcheck, in parallel
  shards, for each commit. Both full runs had one failing browser shard, which
  passed when rerun after a fix of the test:
  - "copy chords on a table" selected the row's first `span`, now the `▸`.
  - "a drawer for the sidebar in a phone's window" looked at the page one frame
    after a resize, before the page had heard of the width. It waits now.
- Live: `TestLiveTableCols` and `TestLiveSpots` on Postgres 17 and MySQL 8.4, and
  the workspace's other live tests.
- Looked at: the sidebar at 1400 and 420 px, the marks at 1400 and 420 px, the
  TUI's frames at 100×30 and 80×24. Not looked at: the light theme.

## Next

Closed: N-369, N-370. Declined: None. Raised: None. Deferred: None.
Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
