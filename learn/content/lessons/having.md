+++
title = "Filtering groups with HAVING"
summary = "Keep only the groups you want, and see the order a query's clauses really run in."

[[exercise]]
prompt = """
Which customers have placed at least three orders? Show the `customer_id`
and their number of orders.
"""
solution = "SELECT customer_id, COUNT(*) FROM orders GROUP BY customer_id HAVING COUNT(*) >= 3"
hints = [
  "Group the orders by customer, then keep the groups whose count is 3 or more.",
  "A condition on an aggregate goes in HAVING, after GROUP BY.",
  "`GROUP BY customer_id HAVING COUNT(*) >= 3`",
]

[[exercise]]
prompt = """
Find the well-liked products: those with at least two reviews and an
average rating of 4.5 or more. Show the `product_id`, the number of
reviews and the average rating.
"""
solution = "SELECT product_id, COUNT(*), AVG(rating) FROM reviews GROUP BY product_id HAVING COUNT(*) >= 2 AND AVG(rating) >= 4.5"
hints = [
  "HAVING combines conditions with AND and OR, as WHERE does.",
  "`GROUP BY product_id HAVING COUNT(*) >= 2 AND AVG(rating) >= 4.5`",
]

[[exercise]]
prompt = """
Which customers have at least two orders that weren't cancelled? Show the
`customer_id` and their number of orders that weren't cancelled.
"""
solution = '''
SELECT customer_id, COUNT(*)
FROM orders
WHERE status <> 'cancelled'
GROUP BY customer_id
HAVING COUNT(*) >= 2
'''
hints = [
  "There are two filters here: one on rows (not cancelled) and one on groups (at least two).",
  "Drop the cancelled orders with WHERE, before grouping. Test the count with HAVING, after.",
  "`WHERE status <> 'cancelled' GROUP BY customer_id HAVING COUNT(*) >= 2`",
]

[[exercise]]
prompt = """
For every customer who has placed an order, show the `customer_id`, their
number of orders, and how many of those orders were cancelled (0 if
none). Use FILTER.
"""
solution = '''
SELECT customer_id, COUNT(*), COUNT(*) FILTER (WHERE status = 'cancelled')
FROM orders
GROUP BY customer_id
'''
require = ["FILTER"]
hints = [
  "WHERE can't do this: dropping the other orders would spoil the total.",
  "`COUNT(*) FILTER (WHERE status = 'cancelled')` counts only the cancelled orders in each group.",
]
+++
WHERE filters rows. But some questions are about groups: *which customers
have ordered three times or more?* That count only exists once GROUP BY
has made the groups, and WHERE has already done its work by then.
**HAVING** is a WHERE for groups:

```sql
SELECT customer_id, COUNT(*) AS orders
FROM orders
GROUP BY customer_id
HAVING COUNT(*) >= 3;
```

HAVING comes right after GROUP BY, and its condition can use aggregates.
Put the same test in WHERE and SQLite stops you:

```text
SELECT customer_id, COUNT(*) FROM orders WHERE COUNT(*) >= 3 GROUP BY customer_id;
-- misuse of aggregate: COUNT()
```

## WHERE and HAVING together

They answer different questions, so a query often has both. WHERE decides
which rows go into the groups, and HAVING decides which groups come out.
Here are the departments with at least two people paid 50,000 or more:

```sql
SELECT department, COUNT(*) AS people
FROM employees
WHERE salary >= 50000
GROUP BY department
HAVING COUNT(*) >= 2;
```

WHERE drops the three people paid less before any group exists. Operations
has five people, but only two are left once WHERE is done. Management has
one, and HAVING drops it.

A condition on a grouped column itself, rather than on an aggregate,
could go in either clause: `HAVING department <> 'Management'` works. Put
it in WHERE. It throws the rows away before the work of grouping them,
and it reads as what it is, a test on rows.

## The order a query runs in

You write a query's clauses in one order, but they take effect in
another:

| step | clause | what it does |
|---|---|---|
| 1 | FROM | picks the table (later on, joins tables) |
| 2 | WHERE | keeps the rows that pass |
| 3 | GROUP BY | makes the groups |
| 4 | HAVING | keeps the groups that pass |
| 5 | SELECT | works out the output columns and their aliases, then DISTINCT |
| 6 | ORDER BY | sorts the result |
| 7 | LIMIT | cuts it |

That order explains most of the rules from the last few lessons:

- WHERE can't use an aggregate, because at step 2 there are no groups yet.
- ORDER BY can use a column alias, because SELECT named the columns at
  step 5.
- In standard SQL, WHERE and HAVING can't use an alias, which doesn't
  exist yet when they run.
- LIMIT cuts the sorted result, which is why ORDER BY and LIMIT together
  make a top-N.

This is the *logical* order, which fixes what a query means. The database
may do the work differently (using an index to skip rows, say), but the
result is always as if it had followed these steps.

The alias rule is where the engines disagree. This runs in SQLite:

```sql
SELECT customer_id, COUNT(*) AS n
FROM orders
GROUP BY customer_id
HAVING n >= 3;
```

> **Dialects.** MySQL accepts an alias in HAVING (not in WHERE), and
> SQLite accepts one in both. Postgres sticks to the standard and says
> `column "n" does not exist`. Repeating the aggregate,
> `HAVING COUNT(*) >= 3`, works everywhere.

## FILTER: aggregating part of a group

HAVING keeps or drops whole groups. Sometimes you want to keep every group
but aggregate only some of its rows: each year's orders, and how many of
them were delivered. WHERE can't do that, since it would take the other
orders out of the total as well. The **FILTER** clause gives a single
aggregate a WHERE of its own:

```sql
SELECT substr(ordered_at, 1, 4) AS year,
       COUNT(*) AS orders,
       COUNT(*) FILTER (WHERE status = 'delivered') AS delivered,
       COUNT(*) FILTER (WHERE status IN ('placed', 'shipped')) AS on_the_way
FROM orders
GROUP BY substr(ordered_at, 1, 4);
```

Every aggregate can take a FILTER, as in
`AVG(rating) FILTER (WHERE comment IS NOT NULL)`, and a filtered aggregate
works in HAVING too.
`HAVING COUNT(*) FILTER (WHERE status = 'cancelled') > 0` keeps the
customers who have cancelled something.

> **Dialects.** FILTER is standard SQL, and SQLite and Postgres have it.
> MySQL doesn't. There, put a CASE inside the aggregate:
> `SUM(CASE WHEN status = 'delivered' THEN 1 ELSE 0 END)`, which works
> everywhere. CASE gets a lesson of its own later on.
