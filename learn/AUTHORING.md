# Writing a Learn SQL lesson

The course lives in `learn/content/`: `course.toml` orders the lessons, each
lesson is `lessons/<id>.md`, and `dataset.sql` is the shop they all query.
`go test ./learn/` checks every lesson. It runs each solution, each example
and each order, and says what is wrong per exercise.

## A lesson file

```
+++
title = "Filtering rows with WHERE"        # the page's heading
summary = "Keep only the rows you want."   # one line, for the outline

[[exercise]]
prompt = """
List the `name` and `price` of every product that costs more than 20.
"""
solution = "SELECT name, price FROM products WHERE price > 20"
hints = ["Compare price with `>`.", "`WHERE price > 20` goes after FROM."]

[[exercise]]
prompt = "…"
solution = '''
SELECT …
'''
ordered = true        # rows are compared in order (the prompt must ask for one)
names = true          # column names must match too (only where the prompt names them)
require = ["LEFT JOIN"]   # keywords the answer must use (each word, as a keyword)
forbid = ["JOIN"]         # keywords it must not use
starter = "SELECT"        # SQL the editor starts with, under the prompt's comment
verify = '''
SELECT id, price FROM products ORDER BY id;
'''                   # makes it a change exercise (see below)
+++
The body, in Markdown.
```

An unknown key fails the load, so a typo can't silently change how an
exercise is graded.

**Ids are forever.** Progress is kept under `<lesson id>.<n>`, so never
rename a lesson file, and never reorder or delete a lesson's exercises once
shipped. Add new exercises at the end.

## How an answer is graded

The learner's SQL runs on a fresh in-memory copy of the shop, and so does
the solution. Neither sees the live `learn-sql` database.

- **A query exercise** (no `verify`) compares the result of the *last*
  statement that returns rows: column count first, then rows. Rows are
  compared as a multiset unless `ordered = true`. Numbers compare by value
  to 10 significant digits (`3` = `3.0`). Text compares exactly. A number
  never equals text. Column names count only with `names = true`.
- **With `ordered = true`, a right order must also be asked for.** An answer
  with no ORDER BY of its own is refused (one inside `OVER (…)`, a subquery
  or a CTE isn't its own), and so is one whose ORDER BY leaves rows tied: the
  check runs it again with the ties turned over (`flipTies`).
- **A change exercise** (`verify` set) runs the answer, then each `verify`
  query, and compares their results with the same after the solution. The
  effect counts, not how the statement was written. A transaction the answer
  leaves open is rolled back before `verify` runs, so a missing COMMIT fails.
  A `verify` may itself make a change, which is how a trigger is graded:
  write it with RETURNING, so **Expected result** has rows to show for it,
  and tell the learner in the prompt that ✓ Check makes the change, since a
  test of their own left in the answer would count too.
- `require` / `forbid` are checked after the rows match, with
  `sqlsplit.HasKeyword` (outside strings and comments).

## Rules the tests enforce

- Every solution passes its own check.
- A query exercise's solution returns at least one row, or any query that
  finds nothing would pass.
- A change exercise's `verify` queries see something different after the
  solution than on a fresh shop, or doing nothing would pass. A `verify`
  that *fails* on a fresh shop (it reads a table, view or column the
  exercise creates) is fine: doing nothing then fails the check.
- An `ordered` solution gives the same rows with its ties turned over, so
  its order is total. **Add a tie-breaker** (`ORDER BY price DESC, name`),
  and say so in the prompt. (`PRAGMA reverse_unordered_selects` can't test
  this: SQLite ignores it in a query that has an ORDER BY.)
- `require` and `forbid` hold for the solution, and **the prompt says so**:
  "Use LEFT JOIN.", "Use a window function." (`TestRequireSaid`).
- Every ```` ```sql ```` block (in a body or a prompt, inside a `>` quote
  too) runs on a fresh shop without error, since ▶ Try runs it. Show other dialects in ```` ```pgsql ````
  or ```` ```mysql ```` blocks, and SQL that fails on purpose in
  ```` ```text ````. Those are shown, never run.
- Every lesson has a summary and at least one exercise.

## Rules the tests can't enforce

- **The prompt says exactly what to return**: which columns, in which
  order, any rounding (`ROUND(x, 2)`), and the full sort order when
  `ordered`. The learner can't see the solution, so anything it does that
  the prompt doesn't say is a trap.
- **No time-dependent results.** Never `date('now')`, `CURRENT_TIMESTAMP` or
  `random()` in a solution or a `verify`. The result would change from day
  to day. Fix the date in the query (`'2026-06-30'`) instead. Examples may
  show `'now'`.
- **Self-contained.** Every exercise starts from the untouched shop, never
  from an earlier exercise's change. A change exercise that needs a table
  creates it in its own answer.
- **Inserted rows name their ids** (`INSERT INTO categories (id, name) …`)
  unless the exercise is about letting the database pick them.
- `names = true` only where the prompt names the columns and the lesson is
  about naming them (AS), or the name is the point.
- **Text goes in single quotes.** The course's databases are opened with
  `_dqs=0`, so SQLite doesn't let `"USA"` pass for text.
- **Try to pass with a wrong answer.** Drop the ORDER BY, the ROUND, the
  DISTINCT, a constraint, one of the statements; turn LEFT JOIN into JOIN and
  `<` into `<=`. If the check still says "Correct!", either the data makes the
  two the same (fine) or the exercise needs another number, row or `verify`.
- **No keywords as aliases.** `left`, `right`, `order`, `group` and the like
  are keywords in SQLite 3.53 (`left` and `right` since RIGHT JOIN), so
  `… AS right` fails. `rank` and `row_number` run here but are reserved in
  MySQL. Pick a plain word (`l`, `r`, `ord`, `rnk`).

## Style

- Teach one idea per lesson, with short examples on the shop's real data,
  then 2–4 exercises from easy to harder. The last can combine earlier
  lessons.
- Second person, plain and friendly, short sentences. Explain why as well
  as how: what the clause is for, and the mistake people make with it.
- End examples with `;`. The editor runs the statement under the caret.
- `##` for sections (the lesson's title is the page heading).
- Dialect differences go in a quote: `> **Dialects.** Postgres … MySQL …`.
  Tips the same way: `> **Tip.** …`.
- Hints are progressive: the first nudges, the last nearly gives it away.
  Usually 2–3. The only markup in a hint is `` `code` ``: the pane shows
  `*em*` and `**bold**` with their asterisks (a test refuses them).

## The Markdown

Headings (`##`, `###`), paragraphs, `-` and `1.` lists (one level, with a
line indented two spaces continuing an item), `>` quotes (Markdown inside),
pipe tables, fenced code, and inline `` `code` ``, `**bold**`, `*em*`,
`[text](https://…)`. Nothing else: no HTML (it's escaped), no nested lists,
no images. Don't write three backticks inside a paragraph.

## Trying queries while writing

Seed a scratch copy of the shop and run queries against it with a fresh
build (strip `CATS_*` and isolate `HOME`, as the dbc skill says):

```sh
dbc --driver sqlite --dsn file:$SCRATCH/shop.db -f learn/content/dataset.sql
dbc --driver sqlite --dsn file:$SCRATCH/shop.db -t markdown "SELECT …"
```

Then `go test ./learn/ -run 'TestSolutionsPass|TestExercisesWellPosed|TestExamplesRun'`.
