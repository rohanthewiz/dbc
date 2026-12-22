# A cut result says so everywhere (N-346)

Session: `ed996188-6211-4a8c-a2fc-593055932163`

## Ask

N-346 from the Next list (UI/UX plan U-1, phase 1): a result cut at `max_rows`
read as a whole one in dbc web's results bar, and in the log line of every
export and whole-result copy in both UIs. Done when no path takes a cut result
out of dbc without the words.

## What was done

Commit `df702b6`.

| Where | What it says |
|---|---|
| Results bar, web and TUI | `first 1,000 rows · more on the server`, in the warning colour |
| TUI export dialog, web Export menu | `▲ incomplete: the first 1,000 rows — more on the server` |
| Log line of an export or a whole copy | `the result (incomplete: the first 1,000 rows) as CSV` |
| A range over every row shown | `1000×5 cells (incomplete: the first 1,000 rows)` |
| Exported HTML page | `(truncated)` in its summary line |
| A script's `s.Export` | `note: <path> is incomplete: the first 1,000 rows of its query, cut at max_rows (s.Reader reads them all)` |
| Web result tab's hover card | `first 1,000 rows` |

- **One place for the words:** `export/cut.go`. It is in `export` because `sdb`
  needs them and can't import `workspace`. `core.js` mirrors two of them
  (`dbc.firstRows`, `dbc.cutNote`).
- **`workspace.Project` dropped `Truncated`**, and every copy and export goes
  through it. It now keeps the flag when the piece has every row of its source.
  A smaller piece is what the user picked, so it isn't marked.
- **Pipeline previews** say `more in the source`. The preview sink cuts them, and
  their rows may come from a file. They are told by the `preview …` name the sink
  gives the result, which both UIs' `landPreview` already read.
- **TUI title:** a pane's title is drawn in one style, so `warnCut` recolours the
  notice's cells after. It comes first in the title, so shortening takes it last.
- **Web export's log words** are now taken before the fetch. Taken after, they
  could describe a different result that had landed meanwhile.
- **`#grid-info` is an `aria-live` region** and was rewritten on every frame. It
  is now written only when its text changes.

Left as they were: the status bar and the `query completed` line (both already
said "truncated"), and the headless notes on stderr, which name `--max-rows`.

## The bar had no room for it

The e2e check at 420 px failed: the info line had zero width. Measured with the
notice in place, it was also zero with two result tabs at 900 px, and 51 px with
four at 1400. The info and the actions are now one item of the bar (`.rend`), and
for a cut result the bar wraps, putting both on a second line. The width asked for
is fixed (235 px), not the text's own, because the text grows as cells are
selected and the grid must not move under a drag.

A whole result's info line still has the problem, measured again on the committed
code: raised as N-377.

## Tests

- New: `TestCutWords`, `TestProjectCarriesTheCut`, `TestGridSaysCut`,
  `TestExportSaysCut` (one in `sdb`, one in `tui`), `TestResultsTitleSaysCut`
  (three window sizes, and beside ◈ Plan), `TestResultsTitleOfAWholeResult`,
  `TestCopySaysCut`, and the web e2e step "a cut result says so" at four widths.
- Passing: `go test ./...`, `go vet ./...`, `-race` on `tui`, `web`, `workspace`,
  `export` and `sdb`, the web e2e suite, and `tui/e2e`.
- `tui/e2e` is switched on by `DBC_TUI_E2E=1`, not `DBC_E2E=1`. With the wrong
  one it skips and still prints `ok`.
- `s.Export`'s note was also seen from the real binary. The web layout was looked
  at in screenshots at 1400, 900 and 420 px, dark theme only. The TUI was checked
  by its rendered frames, not by eye.
- Not run: the live Postgres and MySQL tests, and the web e2e steps that need a
  Postgres (they skip without `DBC_LIVE_PG_DSN`).

## Next

Closed: N-346. Declined: None. Raised: N-377. Deferred: None.
Promoted: None. Moved: None. Updated: N-363.
Full list: `ai_docs/todo/next-list.md`.
