# Columns that explain themselves, copy as SQL, zoomed results (N-367, N-366, N-368)

Session: `4af01257-1c23-4be3-8517-8a803b00312d`

## Ask

The eighth wrap of an unattended `/work-next-list` run over the whole Open
section. This part ends phase 4 of the UI/UX plan, "read results better".
N-367 went first because N-366 needs its types, its literals and its reading
of a statement's one table.

## What was done

| Commit | Item |
|---|---|
| `fce1ec0`, `7c0e8b5` | N-367: types and keys on the columns, and following a foreign key |
| `0e7ea12` | N-366: rows as `INSERT`s, a column as an `IN` |
| `34d481c` | a closed query tab no longer comes back at a reload (no item) |
| `eb106d9` | N-368: the results with the whole column in dbc web |

`fce1ec0` was pushed broken: `db/cell_test.go` had no package line, so the tests
of `db` did not build, and the list was not updated. The check before the commit
failed and the commit did not wait for it. `7c0e8b5`, half a minute later, puts
both right. Commit commands now run under `set -e`.

### Columns that explain themselves (N-367)

- `model.Result.Types` comes from the driver. `workspace.Describe` adds the keys
  when the result is one table's, which `sqlcomplete.SourceOf` reads from the
  statement: only a plain SELECT from one table has an answer.
- The keys are from the schema completion keeps, so no catalog is read for them
  alone, and none with `introspect = "off"`.
- The type is under the name in the page and beside it in the TUI, where a line
  costs a row; the TUI's strip has the cursor's column in full. The marks are
  `PK` and `↗`.
- `d`, or "Go to owners 7", opens the row in a result tab of its own. The value
  is written as a literal (`export.SQLLiteral`), since the statement is shown,
  kept and rerun.
- Digits in a column of text no longer count in a range's totals.

### Copy as SQL (N-366)

- "SQL INSERTs" is one statement a row, by the table's own names, or into
  `table_name` for a join. "SQL IN (…)" has each value once and leaves NULLs out,
  which it says.
- bytdb reads a bare string as a date, timestamp or uuid after an `=` and not in
  an `IN`, where it finds nothing without an error. Its literals name the type.
- The TUI's grid menu had outgrown 24 lines. A menu taller than the screen now
  scrolls with its cursor and the wheel, and counts the rows past each edge.

### A closed tab that came back (`34d481c`)

- The browser step "tab groups" failed once, with a tab too many. The time in
  that tab's key showed it was one the step before had closed.
- Its last save had reached the server after its delete and written it again.
  The server now remembers the tabs it has closed and takes such a save without
  writing it. `TestLateSaveOfClosedTab` fails without the change.

### The results with the whole column (N-368)

- `z`, or a double-click on the results bar. Three lines of the editor stay,
  scrolled to the caret; the log goes. It is a class over the heights, so what
  drags had set is as it was afterwards, and it is not saved.
- `Alt+M` ends it and shows the log, in both UIs. In the TUI it used to change a
  log that was out of sight.

## Tests

- New: `export/sql_test.go`, `sqlcomplete/source_test.go`, `db/cell_test.go`,
  `workspace/describe_test.go` and `sqlcopy_test.go`, `tui/describe_test.go` and
  `menu_test.go`, `web/describe_test.go`, `TestLateSaveOfClosedTab`, and the
  browser steps "columns that explain" and "the results with the whole column".
- The full set (unit parts, vet, staticcheck, the terminal suite, six browser
  shards) passed on the tree of `34d481c` and `eb106d9` together. `34d481c` by
  itself had only its own tests.
- The live Postgres 17 and MySQL 8.4 suites passed on N-367's tree, before the
  change to how an unnamed array type reads. `TestLiveDescribe` passed again on
  N-366's: each value is found by its literal and by its `IN`, and a deleted row
  is made again by its `INSERT`.
- Not run: the light theme for the typed header.

## Next

Closed: N-366, N-367, N-368. Declined: None. Raised: None.
Deferred: None. Promoted: None. Moved: None.
Updated: N-363, N-364, N-365 (closed on 2026-12-23, not the 22nd). Full list:
`ai_docs/todo/next-list.md`.
