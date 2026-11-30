+++
title = "Grouping rows with GROUP BY"
summary = "Compute an aggregate once per group: per status, per country, per category."

[[exercise]]
prompt = "How many orders are there in each status? Show the `status` and the number of orders with it."
solution = "SELECT status, COUNT(*) FROM orders GROUP BY status"
hints = [
  "`GROUP BY status` makes one group, and so one result row, per status.",
  "`SELECT status, COUNT(*) FROM orders GROUP BY status`",
]

[[exercise]]
prompt = """
Show each `country` and its number of customers, the country with the most
customers first. Countries with the same number of customers come in
alphabetical order.
"""
solution = "SELECT country, COUNT(*) FROM customers GROUP BY country ORDER BY COUNT(*) DESC, country"
ordered = true
hints = [
  "ORDER BY can sort by an aggregate: `ORDER BY COUNT(*) DESC`.",
  "Canada and the UK both have 3 customers, so `country` has to break the tie.",
  "`GROUP BY country ORDER BY COUNT(*) DESC, country`",
]

[[exercise]]
prompt = """
For the products still for sale (not discontinued), show each
`category_id`, how many products it has, and their average price rounded
to 2 decimal places.
"""
solution = "SELECT category_id, COUNT(*), ROUND(AVG(price), 2) FROM products WHERE discontinued = 0 GROUP BY category_id"
hints = [
  "WHERE removes the discontinued products before the groups are made.",
  "`GROUP BY category_id`, with `COUNT(*)` and `ROUND(AVG(price), 2)` in the SELECT.",
]

[[exercise]]
prompt = """
Count the orders per year and status. Show the year (the first four
characters of `ordered_at`, as text such as `2025`), the `status`, and the
number of orders with that year and status.
"""
solution = '''
SELECT substr(ordered_at, 1, 4) AS year, status, COUNT(*)
FROM orders
GROUP BY substr(ordered_at, 1, 4), status
'''
hints = [
  "`substr(ordered_at, 1, 4)` is the year.",
  "Group by two things: the year expression, and `status`.",
  "`GROUP BY substr(ordered_at, 1, 4), status`",
]
+++
The last lesson's aggregates summed up a whole table in one row.
**GROUP BY** first splits the rows into groups, one for each different
value of the columns you name, and the aggregates then run once per group.
The result has one row per group:

```sql
SELECT status, COUNT(*) AS orders
FROM orders
GROUP BY status;
```

SQL sorted the 31 orders into four piles, one per status, and counted each
pile:

```text
31 orders           4 groups                         4 result rows
─────────────       ──────────────────────────       ──────────────
 1 delivered        delivered: 1, 2, 3, 4, 5, …  →   delivered  24
 2 delivered        cancelled: 6, 15, 27         →   cancelled   3
 …                  shipped:   28, 29            →   shipped     2
 6 cancelled        placed:    30, 31            →   placed      2
 …
31 placed
```

## The rule: grouped or aggregated

Every column in the SELECT must either be in the GROUP BY or be inside an
aggregate. Think about why. A group stands for many rows. `status` has one
value per group, since that's what made the group, and `COUNT(*)` has one
value per group. But `ordered_at` has a different value on each row of the
group: which one should the result show?

```sql
SELECT status, ordered_at, COUNT(*) FROM orders GROUP BY status;
```

SQLite runs that, and picks one order's date per group, as it did with a
bare column in the last lesson. Postgres and MySQL refuse it. The date
SQLite shows means nothing, so treat this as an error even where it runs.

> **Dialects.** Postgres relaxes the rule in one case: once you group by a
> table's primary key, you may select that table's other columns, since
> the key fixes them. That comes in handy with joins.

## Several columns

GROUP BY with several columns makes one group for each combination that
occurs:

```sql
SELECT country, city, COUNT(*) AS customers
FROM customers
GROUP BY country, city;
```

GROUP BY puts NULLs together in one group, as DISTINCT does. Here the two
customers with no city are in different countries, so each gets a group of
their own country with a NULL city.

## Grouping by an expression

You can group by a computed value. `substr(text, start, length)` cuts a
piece out of text, and the first seven characters of an ISO timestamp are
its year and month. So this counts the orders per month:

```sql
SELECT substr(ordered_at, 1, 7) AS month, COUNT(*) AS orders
FROM orders
GROUP BY substr(ordered_at, 1, 7)
ORDER BY month;
```

SQLite, Postgres and MySQL also let you group by the alias,
`GROUP BY month`, though standard SQL doesn't.

## WHERE first, ORDER BY last

WHERE filters the rows before they're grouped, so the groups only hold
rows that passed:

```sql
SELECT product_id, COUNT(*) AS five_star_reviews
FROM reviews
WHERE rating = 5
GROUP BY product_id;
```

ORDER BY comes after GROUP BY and sorts the groups. It can sort by an
aggregate, and LIMIT then cuts the sorted groups as usual. These are the
five biggest orders by what was paid:

```sql
SELECT order_id, COUNT(*) AS lines, SUM(quantity * unit_price) AS total
FROM order_items
GROUP BY order_id
ORDER BY total DESC, order_id
LIMIT 5;
```

Order 6 is in there although it was cancelled: `order_items` doesn't know
an order's status. Leaving it out needs the `orders` table as well, which
is what joins, in chapter 5, are for.

The clauses so far, in the order you write them: SELECT, FROM, WHERE,
GROUP BY, ORDER BY, LIMIT.

> **Tip.** GROUP BY without any aggregate just gives the different
> groups: `SELECT country FROM customers GROUP BY country` returns the same
> rows as `SELECT DISTINCT country FROM customers`.
