# The UI/UX plan is accepted, and its items are on the list (N-343)

Session: `2c8f2dc5-91ec-4e1b-8b2c-6e428480f1c9`

## Ask

N-343 from the Next list: decide on `ai_docs/plans/opus5.6-uiux-improv.md`,
which needed the author's answers to its four questions, then raise each
accepted item under its own N-number. No product code changed.

## The decisions

The author was asked four questions and took the recommended answer to each.

- **Scope:** all six phases, worked in the plan's order. Editing cells in the
  grid stays out, for a plan of its own considered after phase 2. The option to
  raise an item for that plan now was not taken, so only the UI/UX plan's
  "Later, if wanted" section and its Decisions table hold it.
- **Which writes ask (U-12, N-356):** "risky" on every connection, labelled
  production or not: `UPDATE` or `DELETE` with no `WHERE`, `DROP`, `TRUNCATE`.
- **F1 (U-14, N-358):** becomes the command palette in both UIs; an empty box
  shows the keys list.
- **`s` in the TUI's grid (U-8, N-352):** sorts, as in dbc web. Only `S` shares.

## What was done

- 31 items raised in Open, N-346 … N-376, in U order. U-6 was done already, and
  so was the Learn button's part of U-8. Each entry has its evidence, fix,
  dependencies as N-numbers, and "(UI/UX plan U-n, phase p)". The medium and low
  values are the assistant's, not the author's.
- The plan now says it is accepted, maps U-numbers to N-numbers by phase, and
  has a Decisions table in place of the open questions.

## Found while checking the plan against the code

The plan was written the same day at `4048bf0`. Its main file and line
references were looked up again at `7c4e625`; nothing was run or rendered again.

- The text banner already says "(truncated)" (`export.truncNote`). What lacks it
  is dbc web's results bar and the export and copy messages (N-346).
- `s` also shares from the TUI's plan view, which goes through the same
  `resultTabKey` (`tui/explain.go:146`). There is nothing to sort there, so
  N-352 has it do nothing in that view.
- dbc web's results bar already says "1 row"; the places that still glue a count
  to "rows" are listed in N-352.
- The plan doesn't say whether a script, pipeline or job started from a UI asks
  before a risky write. N-356 leaves that to settle when it is built.

## Where to start

N-346 (U-1), a result cut at `max_rows`. Phase 1 is independent small commits;
the plan puts U-1, U-2, U-4 and U-5 first (N-346, N-347, N-349, N-350). N-350
also gives the e2e suites their narrow sizes.

## Next

Closed: N-343. Declined: None. Raised: N-346 … N-376 (31 items).
Deferred: None. Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
