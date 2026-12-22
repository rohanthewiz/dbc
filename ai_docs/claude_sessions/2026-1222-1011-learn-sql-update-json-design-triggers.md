# Learn SQL updated: lessons edited, JSON, table design and triggers added, the pane fixed

Session: `a94e6901-3928-4eef-a25a-92bb05f831db`

## Ask

"Update the SQL tutorial." Nothing in the course was broken or out of date, so
the user was asked what to update, and chose three of the four options offered:
edit the lessons, add new lessons, fix the Learn pane. (The fourth was the
scripting and ETL tutorial, `dbc tutorial`, which was not touched.)

## What was done

**The lessons, read through.** All 39 were read, and the doubtful claims
(error texts, rounding, row counts) were run on a scratch shop. Those all held.
What was fixed:

- **A grading hole in `alter-drop.4`** (rebuild a table to change a column's
  type). An answer that renamed `products` out of the way first passed, though
  SQLite makes `order_items` follow the rename, so it ended up referencing a
  dropped table. The `verify` now also reads both tables' foreign keys and
  whether the CHECK survived. The lesson has a caution about it, and
  `TestRebuildKeepsReferences` holds it.
- **Three hints used `*em*`**, which the pane shows with its asterisks, since
  it draws only `` `code` `` in a hint. Reworded, and `TestHintsPlain` refuses
  it from now on. Six exercises with a single hint got a second one.
- Small ones: `7 / 2` in MySQL, a sorting tip that claimed to work
  "everywhere", pointers from joins and views to the new lessons.

**Three new lessons**, ten exercises. The course is 14 chapters, 42 lessons and
159 exercises. No existing id changed, so kept progress stands, but some lesson
*numbers* in chapter 12 moved.

- `json` (end of chapter 8): `->>` and `->`, paths, `json_each`, building JSON.
- `table-design` (after create-table): anomalies, the three normal forms as
  questions, relationships, choosing a key, repeating on purpose.
- `triggers` (after indexes): OLD and NEW, WHEN, RAISE, INSTEAD OF on a view.

**The pane** (`learn.js`, `app.css`):

- ✎ Learn closes the pane when it is open. Alt+L still only moves between the
  pane and the editor. The button can't share `toggle()`: the click takes the
  focus, so `toggle()` never sees the keyboard inside the pane.
- Under 1000px the Learn and assistant panes are laid over the grid's middle
  row, in place of `position: fixed; top: 40px`, which covered the topbar once
  it wrapped. It needs no script to measure the topbar. This is the UI/UX
  plan's U-6.
- In the contents, the current lesson's number and ticks were 4.1:1 on
  `--sel`, in both themes. They use `--fg` now.

README, `learn/AUTHORING.md` and the two plans are up to date with this.

## Worth knowing

- **A `verify` can make a change itself.** That is how a trigger is graded:
  `UPDATE … RETURNING`, then a SELECT of what the trigger wrote. RETURNING
  gives "Expected result" some rows to show. The prompt has to tell the learner
  to leave their own test changes out. `AUTHORING.md` says so.
- **☰ toggles, and the pane keeps its view when closed.** The new e2e step
  first failed because the step before it leaves the pane on the contents.
- `gofmt -l` lists `learn/learn.go` and `learn/learn_test.go`. Both were so
  before this session, and were left alone.

## Verification

- `go build ./... && go vet ./... && go test ./...`: passes, `pgdump` included.
- `web/e2e`, the full suite: passes, 88 s. Its new step, "learn sql: the pane's
  button, narrow windows and themes" (`DBC_E2E_STEPS=button`), checks the
  button, both panes' place at 980 and 760px with every topbar button in reach,
  the Learn pane at 600px, and 4.5:1 contrast for every text in a lesson and in
  the contents, in both themes.
- Screenshots looked at: the contents at 760px (dark), and the triggers lesson
  and the contents at 1400px (light).

Not checked: a screen reader on ✓ Check, and a real learner on any chapter
(N-341). The Postgres and MySQL notes in the new lessons are from knowledge,
not run on those servers.

## Next

Closed: None. Declined: None. Raised: N-344. Deferred: None.
Promoted: None. Moved: None. Updated: N-341, N-343.
Full list: `ai_docs/todo/next-list.md`.
