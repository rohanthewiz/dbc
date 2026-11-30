# Learn SQL: an interactive SQL course in dbc web

Session: `70c5ae00-7f32-4fbe-9172-d01378eb58cc`

## Ask

"Create an interactive full SQL tutorial within DBC." Partway through
exploring (the TUI and dbc web both), the user narrowed it: "Don't worry
about the tutorial in the TUI mode - just web for now. We could add a
Next-list item to the roadmap for the TUI version." Then `/sw`.

Plan and decisions: `ai_docs/plans/learn-sql.md`.

## What was there already

- `dbc tutorial` (package `tutorial/`) is the *scripting and ETL* tutorial:
  headless, a workspace of files, lessons that run dbc as a child process.
  Its plan listed a dbc web panel as "later". The SQL course shares nothing
  with it but the idea, and is a package of its own (`learn/`).
- The assistant pane (`chat.js`, `.app.chat-on`) was the model for a
  right-hand pane: its grid column, its drag edge, its layout keys.
- `newTab(g, opts)` already took `{conn, buffer}`. A tab's text follows a
  console of its database once connected (`followConsole`), so text written
  into a tab before its console swap lands can be swapped out.
- `POST /ws/:id/run` runs whatever buffer it is sent, not the editor's. That
  is what lets ▶ Try run a lesson's example without touching the learner's
  editor.
- **element (v0.6.0) escapes nothing**, neither text nor attribute values,
  though `pages/workbench.go`'s comment says it does. The course's Markdown
  renderer escapes everything itself (`html.EscapeString`).

## What was built

**`learn/`**, the course with no web dependency:

- `learn.go` loads `content/course.toml` (chapters → lesson ids) and each
  `content/lessons/<id>.md`: TOML front matter (title, summary,
  `[[exercise]]` with prompt, starter, solution, ordered, names, verify,
  require, forbid, hints), then a Markdown body. An unknown key fails the
  load. Ids (`where`, `where.2`) are what progress is kept under.
  `EditorText` is the prompt as a `--` comment block.
- `markdown.go` renders a small subset to HTML with element: headings,
  paragraphs, `-`/`1.` lists (code blocks inside items), `>` quotes, pipe
  tables (a `|` inside backticks stays in the cell), fences that carry their
  language, and inline code, bold, em and http(s) links. `CodeBlocks` finds
  a language's fences, inside quotes too.
- `check.go` holds `Check` and `ExpectedResult`. Each side gets its own
  `:memory:` SQLite, seeded from `content/dataset.sql`: the answer's SQL on
  one, the solution on the other (cached per exercise). A query exercise
  compares the last statement that returns rows: column count, names only
  if `names`, rows as a multiset unless `ordered`. Cell keys put numbers at
  10 significant digits (3 = 3.0); text never equals a number. A change
  exercise runs its `verify` queries on both. Verdicts say what differs:
  counts, missing or not-expected rows (three shown), wrong order, columns
  in another order, duplicates, the SQL error with a hint, a missing
  `require` keyword. A check is capped at 10 s and 10,000 rows.
- `seed.go` has `Seed` and `Reset`. Reset drops every view, trigger and
  table, then seeds again, in one `BEGIN IMMEDIATE`. It turns foreign keys
  off and sets busy_timeout to 1 s around the work, and puts both back
  after. It also has `DBPath` (the OS cache dir, `learn-sql.db`), `DSN` and
  `IsLocked` / `ErrLocked`.
- `content/dataset.sql` is **Bean & Leaf**, a coffee-and-tea shop:
  categories 5, products 20, customers 16, orders 31, order_items 64,
  employees 11, reviews 22. NULLs, unmatched rows, two self references,
  prices in quarters (exact float sums), and unit prices that differ from
  list prices.
- `AUTHORING.md` is the guide for writing a lesson.

**Content.** 14 chapters, 39 lessons, 149 exercises, about 7,300 lines. I
wrote chapter 1 (welcome, select, expressions) as the house style. Four
general-purpose agents wrote chapters 2–4, 5–7, 8–10 and 11–14 in parallel,
each only in its own lesson files, against `AUTHORING.md` and
`go test ./learn/`. Model and effort weren't set, so they used the
session's.

**dbc web**:

- `web/learn.go` holds the API under `/api/v1/learn` (outline, a lesson,
  start, check, expected, solution, attempt, reset, forget) and the
  `learn-sql` connection. That connection is added to the config in memory
  only, on start, or at boot when its file exists (`Options.LearnDB`; ""
  means a memory DSN, which the tests use). `AIRows` is on, since it is a
  scratch shop.
- `web/learnstore.go` keeps the `learn` table in web.bytdb. A pass is
  sticky (`passed = learn.passed OR EXCLUDED.passed`), with the same rule in
  the memory store.
- `pages/workbench.go` adds `✎ Learn` to the topbar and the `aside.learn`
  pane. `learn.js` comes before `app.js`.
- `static/js/learn.js` draws the pane. One exercise is "open": ✎ Open keeps
  the editor's text as the previous one's attempt and puts this one's
  attempt (or prompt) in its place as one undoable `replaceDoc`. ✓ Check
  opens the exercise if it isn't open, then grades `dbc.editor.text()`.
  ▶ Try sends the example as the run's buffer, and ⤓ Insert inserts it.
  Hints show one at a time, and the expected result and the solution come
  after a confirm. The contents view (☰) shows ✓ ○ · per exercise, with
  forget-progress at its foot. Its layout keys are `learnOpen`,
  `learnWidth`, `learnAt` and `learnEx`.
- In `app.js`, `newTab` takes `opts.title`. `learnTab(conn, title, seed)`
  finds or makes the plain query tab on conn, then polls until it is on
  screen, connected, and past its console chain. Alt+L, its line in the
  key help, and `dbc.learn.boot` are added. In `chat.js`, the assistant and
  the course close each other, and `dbc.chat.hide` is exposed.
- `webcmd.go` passes `LearnDB: learn.DBPath()`.

## Found on the way

- **The session badge can't gate a reset.** `db.Session.Stateful` goes up
  on any write and stays up, so refusing a reset while it is up would block
  everyone after the INSERT lessons. On the file shop the real lock decides
  instead: a 1 s busy_timeout, then a 409 naming COMMIT/ROLLBACK.
- **A shared-cache memory database blocks with no way out.** With a
  transaction open elsewhere, modernc's `conn.retry` waits on a mutex that
  no context reaches (found from a goroutine dump of a hung test). So on
  the in-memory fallback the reset is refused, conservatively, while any
  tab's session on `learn-sql` is stateful (`hub.statefulOn`).
- **"undefined rows affected"** showed for every DDL in dbc web. `affected`
  is `omitempty` in the grid JSON. `grid.js` now reads a missing count as
  0. This bug was there before the session.
- **Class clashes.** `.lhead` and `.lbody` were the pipeline canvas's
  already. The first screenshot showed the lesson header laid out as a
  lane head, and `.lbody`'s padding would have hit pipeline lanes. The
  pane's classes are `.learn-head` and `.learn-body`. Every other `l*`
  class was checked for a clash.
- **The writers' notes, acted on**:
  - `CodeBlocks` missed fences inside `>` quotes, which the renderer still
    draws with ▶ Try. It reads them now.
  - Keywords as aliases (`AS right`) are in AUTHORING.md.
  - A `verify` that is a statement gave a nil result and a nil dereference.
    It is an empty result now.
  - The well-posed test made every `verify` run on an untouched shop, so a
    verify couldn't read a table or view the exercise creates. A verify that
    *fails* there now counts as well-posed, since doing nothing then fails
    the check. Three views exercises and create-table 3 and 4 were turned
    into change exercises that read the view or table, and its
    `pragma_table_info` / `pragma_table_list.strict`, directly. Before, an
    answer could create the view and compute its final SELECT another way.
- The welcome lesson said ▶ Try puts the example in the editor. It runs it
  and leaves the editor alone. Fixed.

## Verification

- `go test ./learn/` covers the course: every solution passes its own check,
  no query exercise expects zero rows, and every change exercise's `verify`
  sees a difference or fails on an untouched shop. Every `ordered` solution
  gives the same rows under `PRAGMA reverse_unordered_selects`, `require` and
  `forbid` hold for the solution, and every ```sql example runs. Beside
  those, the tests cover the verdict table (27 cases), change verdicts
  (equivalent UPDATE, wrong, dropped table, rolled back, committed), verify
  shapes, the timeout (an endless recursive CTE stopped at 300 ms), the
  expected result, the editor text, the Markdown (escaping, javascript:
  links refused) and the reset (dropped, created, view, index, trigger →
  exactly the shop).
- `go test ./web/ -run TestLearn` covers the outline, a lesson, start
  (registers, idempotent, a taken name refused), check (wrong, right, sticky,
  SQL error, 404), forget, attempt, expected, solution, boot registration
  from a file, sticky pass on the file and memory stores, reset on a file
  shop with a write transaction open (409, then 200 after ROLLBACK), and the
  in-memory refusal.
- In e2e, the new step `learn sql: the course pane` (`DBC_E2E_STEPS=learn`)
  walks the pane: open, the connection in the sidebar, ✎ Open, ▶ Try leaving
  the editor as it was, a failing then a passing check with the progress
  counted, a run on learn-sql, the attempt kept across exercises, a reset
  bringing a dropped table back, the contents ticks, and close. The full
  suite passed: 84 s, every step.
- `go build ./... && go vet ./... && go test ./...` is green apart from
  `pgdump`'s `TestLocateOrDocker`, which wants Docker or pg_dump. This
  machine has neither, and pgdump was not touched.
- Screenshots of the pane (welcome, a failing verdict, a passing one, the
  contents) were looked at, dark theme, 1400×900.

## Notes

- Lessons are content: add one by writing `lessons/<id>.md` and listing it
  in `course.toml`. Never rename an id or reorder a lesson's exercises once
  shipped, because progress is keyed on them.
- `require` is strict by design. A correct RIGHT JOIN answer to a LEFT JOIN
  exercise is refused, and the message says why.
- The chapter 5–7 lessons run longer (170–230 lines each) than the rest.

## Next

Closed: None. Declined: None. Raised: N-340, N-341. Deferred: N-340 (the
TUI version, straight to Roadmap as the user asked). Promoted: None.
Moved: None. Updated: None. Full list: `ai_docs/todo/next-list.md`.
