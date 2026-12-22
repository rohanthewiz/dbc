# Learn SQL, a second pass: wrong answers that passed, and the gaps in the lessons

Session: `a22929a0-3118-49b5-82cb-bb1fa3b61006`

## Ask

"Take another pass at the SQL tutorial to see if anything was missed." The
session before this one had updated Learn SQL. This one looked for what that
missed, fixed the defects and filled the small gaps. It added no new lesson.

## How it was looked at

- All 42 lessons read again.
- **Wrong answers.** A throwaway test changed each solution in small ways (drop
  the ORDER BY, the ROUND, a constraint or a statement; LEFT JOIN to JOIN; `<` to
  `<=`) and listed the ones ✓ Check still passed: 78 of 567 at first. After the
  fixes it was 50 of 579, and those were judged harmless, because the shop's
  data makes the two the same.
- **Right answers written another way.** 48 of 50 passed. The other two lacked a
  construct the exercise insisted on without saying so.
- The lessons' facts (error texts, dates, plans) were run on SQLite 3.53.3, and
  held.

The throwaway tests were deleted. `AUTHORING.md` now tells an author to try to
pass with a wrong answer.

## What was done

**The grader (`learn/check.go`)**

- **An order that is only luck is refused** (`luckyOrder`). Eleven ordered
  exercises passed with no ORDER BY, since a small, freshly loaded shop often
  comes back sorted. Now the query needs an ORDER BY of its own (one inside
  `OVER (…)`, a subquery or a CTE doesn't count), and one that leaves no ties.
- **A change never committed is refused.** `verify` reads on the answer's own
  connection, so it saw uncommitted changes. An open transaction is now rolled
  back first, and the verdict says that is what happened.
- **Hints** for a misused aggregate or window function, also through an alias,
  and for functions SQLite doesn't have.

**The database (`learn/seed.go`, `web/learn.go`)**

- Opened with `_dqs=0`, in the pane and in a check, so `"USA"` is a column's
  name and not text. dbc's catalog, ERD and Explain were tried on it. The saved
  Learn SQL console keeps its place, since the DSN's options aren't part of its
  path.

**The exercises**

- 22 prompts now name the construct they insist on, and `TestRequireSaid` holds
  them to it.
- `numbers.1` uses 8.875% tax. At 8% every price came to whole cents, so an
  answer without ROUND passed.
- Foreign key checks read the column referred to as well (`create-table.2`,
  `table-design.2` and `.3`, `alter-drop.4`). `create-table.3` tries its CHECK at
  0, 1, 100 and 101. `transactions.3` needs BEGIN and COMMIT.
- Two new ones, at the end of their lessons, make 161: `expressions.4` (an
  apostrophe in text) and `capstone.7` (merge two customers in a transaction).

**The lessons**, each a short section or note: `''` in text, `IS NOT` and
`IS DISTINCT FROM`, `COLLATE NOCASE`, a warning on NATURAL JOIN, `'floor'` for
month ends, a total row with UNION ALL, a subquery as the new value in UPDATE,
covering and partial indexes, NULL in a trigger's WHEN, and SQL run from a
program (placeholders and injection). The ranking lesson's aliases are no longer
MySQL's reserved words. The capstone no longer claims to be the whole language.

**The editor's comment** (`plain` in `learn/learn.go`): `*em*` loses its
asterisks, and code such as `quantity * unit_price` keeps its own.

README, `learn/AUTHORING.md` and `ai_docs/plans/learn-sql.md` are up to date.

## Worth knowing

- **`PRAGMA reverse_unordered_selects` can't find ties.** SQLite ignores it in a
  query that has an ORDER BY, so the course's test that every solution's order
  is total had tested nothing. `flipTies` replaces it: it adds
  `row_number() OVER () DESC` as a last sort key and runs the query again. With
  the real test in place, every solution's order did turn out to be total.
- **A compound SELECT takes only its own columns as sort keys**, so its ties
  can't be turned over. An answer written with a UNION isn't held to the tie
  rule, and `set-operations.4` was checked by hand (`handChecked` in the tests).
- **ROLLBACK's success is how the grader learns a transaction was open.** It is
  an error when none is, and `database/sql` has no way to ask.
- An exercise somebody already solved stays solved, though its prompt or its
  check may have changed. No id changed.
- `gofmt -l` lists `learn/learn.go` and `learn/learn_test.go`, as it did before
  this session.

## Verification

- `go vet ./... && go test ./...`: passes.
- `web/e2e`, only the two Learn SQL steps (`DBC_E2E_STEPS=learn` and `button`):
  pass. The rest of the browser suite wasn't run.
- Each wrong answer above that used to pass is now a case in `TestNearMisses`,
  and the hints are in `TestErrorHints`.

Not checked: the two new verdicts on screen, a screen reader, and a real learner
(all N-341). The Postgres and MySQL notes are from knowledge, not run on those
servers.

## Next

Closed: None. Declined: None. Raised: N-345. Deferred: None.
Promoted: None. Moved: None. Updated: N-341.
Full list: `ai_docs/todo/next-list.md`.
