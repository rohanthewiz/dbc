# TRIGGER and INSTEAD in the SQL keyword list (N-344)

Session: `f54e331c-9501-4940-9f8e-b89698d94066`

## Ask

N-344 from the Next list: in `CREATE TRIGGER t AFTER DELETE ON …` a code block
colored `CREATE`, `DELETE` and `ON` and left the rest plain. The item suggested
adding `trigger` and `instead` alone.

## What was done

Commit `dec7de1`.

- `trigger` and `instead` joined `keywords` in `sqlsplit/lex.go` and its copy in
  `web/static/js/hl.js`. `codehl` and the TUI's editor read the Go list, and
  `TestHLKeywordsMatchCodehl` holds hl.js to it.
- **Left out: `before`, `after`, `each`, `raise`.** They are likelier as column
  names (an audit table's before and after). The scan has no context to tell the
  two uses apart: `LexRange` promises that a resumed scan decides as the whole
  one did, looking back one byte at most. The comment above the list says so.

## The list drives more than color

`fmtKeywords` (`sqlsplit/format.go`) is built on the same list, so a word added
to it is also re-cased by Format SQL. Output before and after was compared:

- Better: `CREATE trigger t instead OF DELETE` is now
  `CREATE TRIGGER t INSTEAD OF DELETE`. (A trigger with a `BEGIN … END` body is
  kept as written either way; this is Postgres's form, and `DROP TRIGGER`.)
- Worse: a bare column named `trigger` is upper-cased, as `key` and `first`
  already were. dbc's own run records have such a column (`jobscmd.go`).
  Accepted as the list's existing behavior; `format_keywords = "keep"` avoids it.

The other readers don't change: `sqlcomplete/scope.go` reads a keyword as any
other word, and `learn/check.go` `flipTies` looks only for ORDER BY and LIMIT.

`OF` and `FOR` are still uncolored, though Format re-cases both (they are in
`fmtKeywords`' own additions), so `INSTEAD OF` is half colored. Not raised.

## Tests

- New `TestLexTriggerWords` (`sqlsplit/lex_test.go`): the two words are keywords
  in either case, and the four left out are not.
- `TestBodyFormat` looked for lower-case `trigger` in the output for a broken
  trigger; it now looks for `TRIGGER`.
- The full `go test ./...` had only that failure, and passes with it fixed.
  `FuzzFormat` ran 20 s clean.
- The page's `hl.js` was run in node with a stub DOM, not looked at in a browser.

## Next

Closed: N-344. Declined: None. Raised: None. Deferred: None.
Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
