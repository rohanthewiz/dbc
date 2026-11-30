+++
title = "Naming subqueries with WITH"
summary = "Give a subquery a name up front, then build the query on it step by step."

[[exercise]]
prompt = """
Using WITH, first work out the units sold of each product (the sum of
`quantity` per `product_id` over all of `order_items`). Then list the
`name` and units sold of every product that sold more than 5 units.
"""
solution = '''
WITH units AS (
  SELECT product_id, SUM(quantity) AS sold
  FROM order_items
  GROUP BY product_id
)
SELECT p.name, u.sold
FROM units u
JOIN products p ON p.id = u.product_id
WHERE u.sold > 5
'''
require = ["WITH"]
hints = [
  "Start with `WITH units AS (SELECT product_id, SUM(quantity) AS sold FROM order_items GROUP BY product_id)`.",
  "After the parenthesis comes the query that uses it: join `units` to `products` as you would a table.",
  "`… SELECT p.name, u.sold FROM units u JOIN products p ON p.id = u.product_id WHERE u.sold > 5`",
]

[[exercise]]
prompt = """
Which customers spend more than the average customer? With a CTE that
totals each customer's spending (`quantity * unit_price` over their orders
that weren't cancelled), list the `first_name`, `last_name` and total of
every customer whose total is above the average of those totals.
"""
solution = '''
WITH spend AS (
  SELECT o.customer_id, SUM(oi.quantity * oi.unit_price) AS spent
  FROM orders o
  JOIN order_items oi ON oi.order_id = o.id
  WHERE o.status <> 'cancelled'
  GROUP BY o.customer_id
)
SELECT c.first_name, c.last_name, s.spent
FROM spend s
JOIN customers c ON c.id = s.customer_id
WHERE s.spent > (SELECT AVG(spent) FROM spend)
'''
require = ["WITH"]
hints = [
  "The CTE joins orders to order_items, leaves out cancelled orders, and groups by `customer_id`.",
  "A CTE can be used more than once: once in FROM, and again in a subquery for the average.",
  "`WHERE s.spent > (SELECT AVG(spent) FROM spend)`",
]

[[exercise]]
prompt = """
For each category, show its `name`, its revenue (`quantity * unit_price`
over orders that weren't cancelled), and its share of the revenue of all
categories together, as a percentage rounded to 1 decimal place.
"""
solution = '''
WITH lines AS (
  SELECT p.category_id, oi.quantity * oi.unit_price AS amount
  FROM order_items oi
  JOIN orders o   ON o.id = oi.order_id
  JOIN products p ON p.id = oi.product_id
  WHERE o.status <> 'cancelled'
),
by_category AS (
  SELECT category_id, SUM(amount) AS revenue
  FROM lines
  GROUP BY category_id
)
SELECT c.name, b.revenue,
  ROUND(100.0 * b.revenue / (SELECT SUM(revenue) FROM by_category), 1) AS pct
FROM by_category b
JOIN categories c ON c.id = b.category_id
'''
hints = [
  "Build it in steps: one CTE for the revenue of each category, then a query on it.",
  "The total of all categories is the SUM of the first CTE's revenue column: `(SELECT SUM(revenue) FROM by_category)`.",
  "Start with `100.0 *` so the percentage isn't integer division, and `ROUND(…, 1)` it.",
]
+++
A derived table is a subquery in FROM. It works, but a query with two or
three of them nests inside out: you read it from the middle. **WITH** lets
you pull each subquery out, name it, and write it first. The name is then
used like a table in the query that follows. Each named subquery is a
**common table expression**, or CTE.

```sql
WITH order_totals AS (
  SELECT order_id, SUM(quantity * unit_price) AS total
  FROM order_items
  GROUP BY order_id
)
SELECT o.id, o.ordered_at, t.total
FROM orders o
JOIN order_totals t ON t.order_id = o.id
WHERE t.total > 50
ORDER BY t.total DESC;
```

`WITH name AS ( … )` comes first, then the statement that uses it, with
no semicolon between: they are one statement. The CTE exists only while
that statement runs. It isn't saved anywhere, and the next query can't see
it. (A *view*, later in the course, is the saved kind.)

## Several CTEs in a row

Separate CTEs with commas. Each one can use the ones before it, so a
query becomes a list of steps, read top to bottom. Here the first step
totals each order, the second averages those totals per customer, and the
query at the end adds the names:

```sql
WITH order_totals AS (
  SELECT order_id, SUM(quantity * unit_price) AS total
  FROM order_items
  GROUP BY order_id
),
customer_orders AS (
  SELECT o.customer_id, COUNT(*) AS orders, AVG(t.total) AS avg_order
  FROM orders o
  JOIN order_totals t ON t.order_id = o.id
  WHERE o.status <> 'cancelled'
  GROUP BY o.customer_id
)
SELECT c.first_name, c.last_name, co.orders, round(co.avg_order, 2) AS avg_order
FROM customer_orders co
JOIN customers c ON c.id = co.customer_id
ORDER BY co.avg_order DESC, c.last_name;
```

The same query with derived tables gives the same rows, but the first
step is now buried two levels deep:

```sql
SELECT c.first_name, c.last_name, co.orders, round(co.avg_order, 2) AS avg_order
FROM (
  SELECT o.customer_id, COUNT(*) AS orders, AVG(t.total) AS avg_order
  FROM orders o
  JOIN (
    SELECT order_id, SUM(quantity * unit_price) AS total
    FROM order_items
    GROUP BY order_id
  ) t ON t.order_id = o.id
  WHERE o.status <> 'cancelled'
  GROUP BY o.customer_id
) co
JOIN customers c ON c.id = co.customer_id
ORDER BY co.avg_order DESC, c.last_name;
```

The database doesn't care which you write. People do: the WITH version
can be read, and checked, one step at a time. To see what a step gives,
run its SELECT on its own.

## Using a CTE twice

A derived table can only be used where it's written. A CTE has a name, so
you can use it as often as you like. Which month had the most orders? You
need the monthly counts twice, once to list them and once to find the
biggest:

```sql
WITH monthly AS (
  SELECT strftime('%Y-%m', ordered_at) AS month, COUNT(*) AS orders
  FROM orders
  GROUP BY month
)
SELECT month, orders
FROM monthly
WHERE orders = (SELECT MAX(orders) FROM monthly);
```

Without WITH you would write the grouping query out twice, and have to
keep the two copies the same.

## Naming the columns

The CTE's columns are named by its SELECT, as a derived table's are. You
can also list them after the CTE's name, which keeps the names in view:

```sql
WITH monthly (month, orders) AS (
  SELECT strftime('%Y-%m', ordered_at), COUNT(*)
  FROM orders
  GROUP BY 1
)
SELECT month, orders FROM monthly ORDER BY month;
```

> **Dialects.** WITH is standard and works in Postgres, SQLite and MySQL 8
> (MySQL 5.7 doesn't have it). Postgres 12 and later fold a CTE that is
> used once into the query, as if it were a derived table. Write
> `AS MATERIALIZED (…)` to make it work the CTE out once and keep the
> result instead. SQLite accepts the same words.
