+++
title = "Recursive CTEs"
summary = "A CTE that builds on its own rows: generate series, walk org charts and referral chains."

[[exercise]]
prompt = """
With a recursive CTE, list the first day of every month of 2025, from
`2025-01-01` to `2025-12-01`, one per row, earliest first.
"""
solution = '''
WITH RECURSIVE months(first_day) AS (
  SELECT '2025-01-01'
  UNION ALL
  SELECT date(first_day, '+1 month') FROM months
  WHERE first_day < '2025-12-01'
)
SELECT first_day FROM months
ORDER BY first_day
'''
ordered = true
require = ["RECURSIVE"]
hints = [
  "The anchor is the one row `SELECT '2025-01-01'`.",
  "The recursive member moves on a month: `SELECT date(first_day, '+1 month') FROM months`.",
  "Stop it with `WHERE first_day < '2025-12-01'`: the round that starts from December gives nothing.",
]

[[exercise]]
prompt = """
List everyone who works under Priya Sharma, directly or further down: each
one's `name` and their depth below her, 1 for the people who report to her
directly, 2 for the people who report to them, and so on. Leave Priya out.
Use a recursive CTE.
"""
solution = '''
WITH RECURSIVE team(id, name, depth) AS (
  SELECT id, name, 1
  FROM employees
  WHERE manager_id = (SELECT id FROM employees WHERE name = 'Priya Sharma')
  UNION ALL
  SELECT e.id, e.name, t.depth + 1
  FROM employees e
  JOIN team t ON e.manager_id = t.id
)
SELECT name, depth FROM team
'''
require = ["RECURSIVE"]
hints = [
  "The anchor is Priya's direct reports, at depth 1. (Or start from Priya at 0 and leave her out at the end.)",
  "The recursive member finds the people whose `manager_id` is someone already in the CTE: `JOIN team t ON e.manager_id = t.id`, with `t.depth + 1`.",
  "Carry `id` in the CTE too: the next round needs it to find who reports to whom.",
]

[[exercise]]
prompt = """
Ava Thompson referred some customers, and some of them referred others in
turn. List the `id`, `first_name` and `last_name` of every customer Ava
referred, directly or through someone she referred. Leave Ava out. Use a
recursive CTE.
"""
solution = '''
WITH RECURSIVE referred(id) AS (
  SELECT id FROM customers
  WHERE referred_by = (SELECT id FROM customers
                       WHERE first_name = 'Ava' AND last_name = 'Thompson')
  UNION ALL
  SELECT c.id
  FROM customers c
  JOIN referred r ON c.referred_by = r.id
)
SELECT c.id, c.first_name, c.last_name
FROM referred r
JOIN customers c ON c.id = r.id
'''
require = ["RECURSIVE"]
hints = [
  "`customers.referred_by` is the id of the customer who referred them, as `manager_id` is for employees.",
  "Anchor: the customers whose `referred_by` is Ava's id. Recursive member: the customers referred by someone already found.",
  "`JOIN referred r ON c.referred_by = r.id` in the recursive member, then join the ids to `customers` for the names.",
]

[[exercise]]
prompt = """
For each day from `2026-06-08` to `2026-06-14`, show the date and the
number of orders placed that day, with 0 for a day that had none, earliest
day first. Make the days with a recursive CTE.
"""
solution = '''
WITH RECURSIVE days(day) AS (
  SELECT '2026-06-08'
  UNION ALL
  SELECT date(day, '+1 day') FROM days
  WHERE day < '2026-06-14'
)
SELECT d.day, COUNT(o.id) AS orders
FROM days d
LEFT JOIN orders o ON date(o.ordered_at) = d.day
GROUP BY d.day
ORDER BY d.day
'''
ordered = true
require = ["RECURSIVE"]
hints = [
  "GROUP BY alone only sees days that have orders. Generate the seven days first, with a recursive CTE.",
  "LEFT JOIN orders to the days on `date(o.ordered_at) = d.day`, so the days with no orders stay.",
  "`COUNT(o.id)` counts only the matched orders, so an empty day gives 0. `COUNT(*)` would give 1.",
]
+++
A CTE can refer to **itself**. That sounds like a loop with no end, and
it can be, but used right it does two things nothing else in SQL can:
generate rows out of nothing, and follow a chain of links (a manager's
manager's manager) however long it is. A self join follows one link per
join, so it has to know the depth in advance. A recursive CTE doesn't.

```sql
WITH RECURSIVE counter(n) AS (
  SELECT 1                    -- the anchor: where to start
  UNION ALL
  SELECT n + 1 FROM counter   -- the recursive member: the next row
  WHERE n < 10                -- the stop
)
SELECT n FROM counter;
```

## How it runs

A recursive CTE is two queries joined by `UNION ALL`:

1. The **anchor** runs once. Its rows are the first rows of the result.
2. The **recursive member** runs on the rows the last round added (here,
   `counter` means just those rows), and what it returns is added to the
   result.
3. Step 2 repeats until a round returns no rows. Then it stops.

So the anchor gives 1, the next rounds give 2, 3, and so on. When the
last row is 10, `WHERE n < 10` keeps it from making an 11, the round
returns nothing, and it's done.

## Stopping

The WHERE in the recursive member is what ends it. Leave it out and the
CTE counts forever. If an answer does that, ✓ Check gives it 10 seconds,
then stops it and tells you why, so a recursion with no stop fails cleanly
instead of hanging.

In SQLite, a LIMIT on the outer query also stops the recursion once it has
enough rows. It's a handy safety net while you work one out:

```sql
WITH RECURSIVE counter(n) AS (
  SELECT 1
  UNION ALL
  SELECT n + 1 FROM counter
)
SELECT n FROM counter LIMIT 5;
```

## A series of dates

The recursive member can do anything to the last row, including move a
date on. This makes every day of June 2025:

```sql
WITH RECURSIVE days(day) AS (
  SELECT '2025-06-01'
  UNION ALL
  SELECT date(day, '+1 day') FROM days
  WHERE day < '2025-06-30'
)
SELECT day, strftime('%w', day) AS weekday FROM days;
```

A series like this is how you report on days (or months) that have no
data. GROUP BY can only group the rows there are. LEFT JOIN your rows to
the series instead, and the empty days show up with a count of 0.

## Walking a tree

Each employee's `manager_id` points at their manager, which makes the
staff a tree. Start the anchor at the top (the one employee with no
manager), and let the recursive member find everyone whose manager was
found in the last round:

```sql
WITH RECURSIVE chart(id, name, depth, path) AS (
  SELECT id, name, 0, name
  FROM employees
  WHERE manager_id IS NULL
  UNION ALL
  SELECT e.id, e.name, c.depth + 1, c.path || ' > ' || e.name
  FROM employees e
  JOIN chart c ON e.manager_id = c.id
)
SELECT depth, name, path FROM chart ORDER BY path;
```

Each round goes one level down, adding 1 to the depth and the name to the
path. It stops by itself: the packers manage nobody, so the round after
them finds no one. Sorting by the path lists each manager just before
their team.

Turn the join around and you walk up instead. Yuki Tanaka's line of
managers, all the way to the top:

```sql
WITH RECURSIVE bosses(id, name, title, manager_id) AS (
  SELECT id, name, title, manager_id
  FROM employees
  WHERE name = 'Yuki Tanaka'
  UNION ALL
  SELECT e.id, e.name, e.title, e.manager_id
  FROM employees e
  JOIN bosses b ON e.id = b.manager_id
)
SELECT name, title FROM bosses;
```

## UNION ALL or UNION

`UNION ALL` adds every row the recursive member returns. Plain `UNION`
leaves out a row that is already in the result, and so doesn't follow it
again. In data with a loop, that's what stops it. This one goes 1, 2, 3,
then back to 1, which UNION has already seen:

```sql
WITH RECURSIVE hops(n) AS (
  SELECT 1
  UNION
  SELECT (n % 3) + 1 FROM hops
)
SELECT n FROM hops;
```

With UNION ALL it would go round forever. But UNION only catches a row
that is the same in every column, so a depth or a path column (new in
every row) defeats it. Use UNION ALL, which is also faster, and put the
stop in the WHERE yourself: a condition on the data, or a depth limit
like `WHERE c.depth < 20`.

> **Dialects.** Postgres and MySQL 8 need the word RECURSIVE. SQLite
> accepts a recursive CTE without it, but write it anyway: it tells the
> reader. MySQL stops a recursion at 1,000 rounds by default
> (`cte_max_recursion_depth`). Postgres makes series without recursion,
> with `generate_series(1, 10)`, and version 14 added `SEARCH` and `CYCLE`
> clauses for ordering a tree walk and stopping at loops.
