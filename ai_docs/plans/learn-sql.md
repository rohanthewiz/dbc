# Learn SQL: an interactive SQL course in `dbc web`

Raised 2026-11-29. The ask: "an interactive full SQL tutorial within DBC".
Scope, as the user set it: **dbc web only**. The TUI version is on the Next
list's Roadmap (N-340).

## The one-paragraph version

A **✎ Learn** button (Alt+L) opens a right-hand pane, like the assistant's.
The pane holds a course of chapters and lessons that runs from `SELECT` to
window functions, DML, DDL, views, indexes and transactions. Each lesson is
prose with runnable examples, then exercises. The learner writes SQL in dbc's
own editor, in a query tab on a built-in SQLite connection, `learn-sql`, that
holds a small coffee-and-tea shop. They run it with Ctrl+Enter as usual, and
the result lands in the grid. **✓ Check** in the pane grades the editor's
SQL. The server runs it against a **fresh private copy** of the shop, runs
the exercise's solution against another, and compares the results. A
mismatch says what's wrong: row or column counts, a value that differs, the
right rows in the wrong order, a missing keyword. Progress (passed, and the
last attempt at each exercise) is kept in dbc web's bytdb store.

## Decisions

| Fork | Chosen | Why / alternatives |
|---|---|---|
| Where | **dbc web pane** (the assistant's slot, so the two don't open together) | The user's call. TUI later (N-340) |
| Engine | **SQLite (modernc)**: window functions, CTEs, UPSERT, RETURNING, views, triggers, `EXPLAIN QUERY PLAN` | Embedded and always there. Lessons add dialect notes for Postgres and MySQL where they differ |
| Where the learner types | **dbc's own editor and grid**, in a tab on `learn-sql` | A mini editor in the pane would teach a toy, not dbc. Completion, Explain, history and export all work |
| How a check runs | **Two fresh in-memory SQLite DBs per check**: learner's SQL in one, the solution in the other | The live `learn-sql` DB drifts as the learner experiments. A check never depends on it, and never changes it |
| Comparing | Column count, then rows: as multisets unless `ordered`; names only if `names`; numbers compared to 10 significant digits, so `3` = `3.0` | Exact float equality fails `AVG`. Comparing names everywhere fails every unaliased expression |
| Order with ties | An ordered exercise's solution must be total. A test runs it again with its ties turned over (`flipTies` adds `row_number() OVER () DESC` as a last sort key), and the two must match. An answer is held to the same: no ORDER BY of its own, or one that leaves ties, is refused | Otherwise a correct answer could fail on how ties happen to fall, and one that never sorts could pass. (The first version used `PRAGMA reverse_unordered_selects`, which SQLite ignores in a query with an ORDER BY, so it tested nothing) |
| Required syntax | `require = ["LEFT JOIN"]` / `forbid = ["JOIN"]`: keywords, matched with `sqlsplit.HasKeyword` (not in strings or comments) | A lesson about CTEs wants a CTE, even when a subquery gives the same rows |
| Changes (DML/DDL) | `verify` queries run after the learner's SQL and after the solution, then compared | The effect is what counts, not the statement's text |
| Content format | **One Markdown file per lesson, with TOML front matter for its exercises**, ordered by `course.toml` | Prose in Go string literals is miserable to write. TOML is in go.mod already |
| Rendering | **A small Markdown subset rendered on the server with element** (headings, paragraphs, lists, tables, quotes, fenced code, inline code, bold and italics, links) | dbc web renders everything server-side. No Markdown dependency for a subset this small |
| Progress | **A `learn` table in web.bytdb** (exercise → passed, last attempt) | The user's rule: bytdb for persistence. The store is already bytdb |
| The live DB | **`learn-sql`, a SQLite file in the OS cache dir** (beside the bytdb demo). It is registered when the course starts, and at boot once the file exists. **⟲ Reset the shop** reseeds it | A file keeps the learner's experiments across restarts. Registering it lazily keeps it out of the list for people who never open the course |

## Package layout

```
learn/                      the course: content, rendering, checking (no web dependency)
    learn.go                Course / Chapter / Lesson / Exercise; Load (embedded), Find
    markdown.go             the Markdown subset → HTML (element), code blocks marked for "▶ Try"
    check.go                Check, Expected: sandboxes, running, comparing, the verdict's words
    seed.go                 the dataset: Seed, Reset (drop everything, reseed), DBPath
    content/
        course.toml         chapters and lesson order
        dataset.sql         the shop
        lessons/*.md        a lesson each: TOML front matter (title, exercises) + Markdown body
web/learn.go                the API, the connection, progress in the Store
web/static/js/learn.js      the pane
```

## API

```
GET  /api/v1/learn                    outline: chapters, lessons, exercises, progress, the current one
GET  /api/v1/learn/lessons/:id        {html, exercises:[{id, prompt html, starter, attempt, passed}]}
POST /api/v1/learn/start              register learn-sql (seed it if new); {conn}
POST /api/v1/learn/check              {exercise, sql} → verdict {pass, title, details[], got, want}
GET  /api/v1/learn/expected/:ex       the expected result, as a table
GET  /api/v1/learn/solution/:ex       the solution SQL (after "Show solution" is confirmed)
PUT  /api/v1/learn/attempt/:ex        {sql}: the editor's text, kept per exercise
POST /api/v1/learn/reset              reseed learn-sql (refused while a tab's session holds a transaction on it)
POST /api/v1/learn/forget             clear progress
```

## Tests

- Every exercise's solution passes its own check, and every query exercise's
  solution returns at least one row.
- An ordered exercise's solution gives the same result with its ties turned
  over.
- What an exercise `require`s, its prompt says.
- Each `require`d keyword is in the solution, and each `forbid`den one is not.
- Every ```sql example in a lesson body runs on the dataset without error.
- Verdicts for wrong answers: row count, column count, names, order, values,
  a SQL error, no result set, require and forbid, and verify for a change.
- Markdown escapes HTML, and renders each construct.
- Web handlers: outline, lesson, check, attempt round-trip, start registers
  the connection, reset.

## What was built (2026-11-29)

- **`learn/`**: the course loader (TOML front matter, unknown keys refused),
  `RenderMarkdown` (every piece of text escaped here: element writes what it
  is given as is), `Check` / `ExpectedResult` (two `:memory:` sandboxes per
  check, a 10 s timeout, a 10,000-row cap, the expected side cached per
  exercise), `Seed` / `Reset` (one `BEGIN IMMEDIATE` transaction, foreign keys
  and `busy_timeout` set and put back around it). `AUTHORING.md` is the guide
  for lesson writers.
- **Content**: 14 chapters, 39 lessons, 149 exercises. Chapter 1 was written here. Chapters
  2–14 were written by four content writers in parallel against
  `AUTHORING.md` and `go test ./learn/`, each in its own lesson files.
- **`web/learn.go`, `web/learnstore.go`**: the API above, the `learn` table
  in web.bytdb (the pass is sticky: `passed = learn.passed OR
  EXCLUDED.passed`), the `learn-sql` connection (`Options.LearnDB`; memory
  when unset, which is what the tests use).
- **Page**: `✎ Learn` (Alt+L) in the topbar, the pane (`pages.Workbench.learn`),
  `static/js/learn.js`, and `learnTab` in app.js (find or make the Learn SQL
  tab, then wait for it to be connected and its console settled). The
  assistant and the pane close each other.
- **Tests**: `learn/learn_test.go` (the course itself; verdicts; markdown;
  reset), `web/learn_test.go` (API, sticky progress on both stores, boot
  registration, reset under a lock), and the e2e step `learn sql: the course
  pane` (`DBC_E2E_STEPS=learn`).

**Added 2026-12-22**: lessons `json`, `table-design` and `triggers` (now 42
lessons, 161 exercises). A trigger is graded by a `verify` that makes the
change itself, with RETURNING. `alter-drop.4` also checks foreign keys and
the CHECK now: an answer that renamed the old table away first left
`order_items` pointing at a dropped table, and passed.

Found on the way:

- **The reset can't use the session badge.** `db.Session.Stateful` stays up
  after any write, so refusing a reset on it would block every learner who
  ran an INSERT. A file shop relies on SQLite's lock, with a 1 s busy timeout
  during the reset. A shared-cache memory shop can't: modernc waits on a
  mutex no context reaches. So there (no cache directory, and the tests) the
  badge is used after all, conservatively.
- **"undefined rows affected"**: `affected` is `omitempty` in the grid's
  JSON, so every DDL showed it. grid.js now reads a missing count as 0.
- **Class clashes**: `.lhead` and `.lbody` were the pipeline canvas's
  already. The pane's are `.learn-head` and `.learn-body`.
- **Examples in quotes**: `CodeBlocks` now reads fences inside a `>` quote
  too, since the renderer draws them with ▶ Try.
- **Verify may read what the exercise creates.** The well-posed test once
  required every `verify` to run on an untouched shop, which pushed the view
  and table exercises into "end with a SELECT from it", an answer the
  checker couldn't tie to the new object. A `verify` that fails on the
  untouched shop now counts as well-posed (doing nothing fails the check).
  So those exercises read the view or table, and its `pragma_table_info`,
  directly. A `verify` that is a statement, not a query, compares as empty
  rather than dereferencing nil.
