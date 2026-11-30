+++
title = "Subqueries in FROM"
summary = "Use a query's result as a table: aggregate an aggregate, then join the result back."

[[exercise]]
prompt = """
What does an average order come to? Total each order (`quantity` times
`unit_price`, summed over its lines), leaving out cancelled orders, then
take the average of those totals. Show that one number, rounded to 2
decimal places.
"""
solution = '''
SELECT ROUND(AVG(t.total), 2)
FROM (
  SELECT oi.order_id, SUM(oi.quantity * oi.unit_price) AS total
  FROM order_items oi
  JOIN orders o ON o.id = oi.order_id
  WHERE o.status <> 'cancelled'
  GROUP BY oi.order_id
) AS t
'''
hints = [
  "`AVG(quantity * unit_price)` is the average order *line*, not the average order. You need the order totals first.",
  "Inside: one row per order with `SUM(oi.quantity * oi.unit_price) AS total`, joined to `orders` to leave out the cancelled ones.",
  "Outside: `SELECT ROUND(AVG(t.total), 2) FROM (…) AS t`.",
]

[[exercise]]
prompt = """
How many lines do orders have? For each number of lines an order has, show
that number and how many orders have that many lines, ordered by the number
of lines.
"""
solution = '''
SELECT t.line_count, count(*) AS orders
FROM (
  SELECT order_id, count(*) AS line_count
  FROM order_items
  GROUP BY order_id
) AS t
GROUP BY t.line_count
ORDER BY t.line_count
'''
ordered = true
hints = [
  "First count each order's lines: `SELECT order_id, count(*) AS line_count FROM order_items GROUP BY order_id`.",
  "Then use that as a derived table, and GROUP BY its `line_count`.",
]

[[exercise]]
prompt = """
For each customer whose biggest single order comes to more than 60, show
their `first_name`, `last_name`, and that order's total. An order's total is
`quantity` times `unit_price`, summed over its lines. Leave out cancelled
orders.
"""
solution = '''
SELECT c.first_name, c.last_name, MAX(t.total) AS biggest
FROM (
  SELECT o.id, o.customer_id, SUM(oi.quantity * oi.unit_price) AS total
  FROM orders o
  JOIN order_items oi ON oi.order_id = o.id
  WHERE o.status <> 'cancelled'
  GROUP BY o.id, o.customer_id
) AS t
JOIN customers c ON c.id = t.customer_id
GROUP BY c.id, c.first_name, c.last_name
HAVING MAX(t.total) > 60
'''
hints = [
  "Start with a derived table of order totals that keeps each order's `customer_id`.",
  "Join it to `customers`, GROUP BY the customer, and take `MAX(t.total)`.",
  "Keep the customers whose biggest order is over 60 with `HAVING MAX(t.total) > 60`.",
]

[[exercise]]
prompt = """
For each category, show its `name`, its revenue (`quantity` times
`unit_price`, leaving out cancelled orders) and the number of reviews its
products have.
"""
solution = '''
SELECT cat.name, s.revenue, r.reviews
FROM categories cat
JOIN (
  SELECT p.category_id, SUM(oi.quantity * oi.unit_price) AS revenue
  FROM order_items oi
  JOIN orders o ON o.id = oi.order_id
  JOIN products p ON p.id = oi.product_id
  WHERE o.status <> 'cancelled'
  GROUP BY p.category_id
) AS s ON s.category_id = cat.id
JOIN (
  SELECT p.category_id, count(*) AS reviews
  FROM reviews rv
  JOIN products p ON p.id = rv.product_id
  GROUP BY p.category_id
) AS r ON r.category_id = cat.id
'''
hints = [
  "Joining order items and reviews to the same products multiplies the rows, and the revenue comes out too big.",
  "Make two derived tables, one per category each: revenue from order_items (joined to orders and products), and a review count from reviews (joined to products).",
  "Then join both to `categories` on `category_id`.",
]
+++
A query's result is a table: rows, with named columns. So a subquery can go
in FROM, where a table would go, and the outer query reads it like any
other table. A subquery used this way is a **derived table**:

```sql
SELECT t.order_id, t.total
FROM (
  SELECT order_id, SUM(quantity * unit_price) AS total
  FROM order_items
  GROUP BY order_id
) AS t
WHERE t.total > 75;
```

The inner query makes one row per order, with its total. The outer query
filters those rows like any others. (HAVING could do this one. The rest of
the lesson does things HAVING can't.)

Two things to get right. The derived table needs a name, here `t`, which the
outer query uses for its columns. And the columns computed inside need
names (`AS total`), or the outer query has no sensible way to refer to them.

> **Dialects.** MySQL insists on the name ("Every derived table must have
> its own alias"), and so did Postgres before version 16. SQLite doesn't,
> but name it anyway: you'll want to write `t.total`.

## Aggregating an aggregate

What does each customer's typical order come to? That's an average of order
totals: a SUM for each order, then an AVG of those sums for each customer.
You can't nest the two in one query:

```text
SELECT customer_id, AVG(SUM(quantity * unit_price)) FROM …
-- error: misuse of aggregate function SUM()
```

And `AVG(quantity * unit_price)` runs, but answers another question: the
average order *line*. Do it in two steps instead. The derived table totals
each order, and the outer query averages the totals:

```sql
SELECT t.customer_id, AVG(t.total) AS avg_order
FROM (
  SELECT o.id, o.customer_id, SUM(oi.quantity * oi.unit_price) AS total
  FROM orders o
  JOIN order_items oi ON oi.order_id = o.id
  WHERE o.status <> 'cancelled'
  GROUP BY o.id, o.customer_id
) AS t
GROUP BY t.customer_id
ORDER BY avg_order DESC;
```

The inner query keeps `customer_id` beside each total so that the outer
query can group by it. Each step is a query you could run and check on its
own, which is a good way to build one like this: write the inside, run it,
then wrap it.

## Joining a derived table

A derived table joins like any other table. Join this one to `customers` for
names, and LIMIT 1 for the customer with the highest average order:

```sql
SELECT c.first_name, c.last_name, ROUND(AVG(t.total), 2) AS avg_order
FROM (
  SELECT o.id, o.customer_id, SUM(oi.quantity * oi.unit_price) AS total
  FROM orders o
  JOIN order_items oi ON oi.order_id = o.id
  WHERE o.status <> 'cancelled'
  GROUP BY o.id, o.customer_id
) AS t
JOIN customers c ON c.id = t.customer_id
GROUP BY c.id, c.first_name, c.last_name
ORDER BY avg_order DESC
LIMIT 1;
```

Liam Chen's three orders average 87.08.

## Fixing rows that multiply

The lesson on joining several tables ended with a trap: join order items
and reviews to the same products, and every line pairs with every review,
so sums come out too big. Derived tables are the fix. Total each child
table on its own, one row per product, and join the totals, which can't
multiply because each has one row per product:

```sql
SELECT p.name, s.units, r.reviews
FROM products p
JOIN (
  SELECT product_id, SUM(quantity) AS units
  FROM order_items
  GROUP BY product_id
) AS s ON s.product_id = p.id
JOIN (
  SELECT product_id, count(*) AS reviews
  FROM reviews
  GROUP BY product_id
) AS r ON r.product_id = p.id;
```

House Blend now shows 15 units and 2 reviews, the true numbers. These are
inner joins, so a product with no sales or no reviews drops out. LEFT JOIN
the derived tables to keep every product, with NULL where it has none.

> **Tip.** Once derived tables nest two or three deep, they get hard to read.
> Common table expressions (WITH), later in the course, let you name each
> step and write them top to bottom.
