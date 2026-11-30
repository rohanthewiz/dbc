+++
title = "Correlated subqueries and EXISTS"
summary = "Subqueries that look at the outer row, and EXISTS to ask whether a matching row exists."

[[exercise]]
prompt = """
List the `first_name` and `last_name` of every customer who has written at
least one review. Use EXISTS.
"""
solution = '''
SELECT c.first_name, c.last_name
FROM customers c
WHERE EXISTS (SELECT 1 FROM reviews r WHERE r.customer_id = c.id)
'''
require = ["EXISTS"]
hints = [
  "The subquery looks for a review by the outer query's customer: `WHERE r.customer_id = c.id`.",
  "`WHERE EXISTS (SELECT 1 FROM reviews r WHERE r.customer_id = c.id)`",
]

[[exercise]]
prompt = "List the `name` of every product that has never been ordered. Use NOT EXISTS."
solution = '''
SELECT p.name
FROM products p
WHERE NOT EXISTS (SELECT 1 FROM order_items oi WHERE oi.product_id = p.id)
'''
require = ["NOT EXISTS"]
hints = [
  "An order line for the product is a row of `order_items` whose `product_id` is the product's `id`.",
  "`WHERE NOT EXISTS (SELECT 1 FROM order_items oi WHERE oi.product_id = p.id)`",
]

[[exercise]]
prompt = """
List the `id` and `ordered_at` of every order that has at least one line
sold for less than the product's list price (`unit_price` below `price`).
Each order once. Use EXISTS.
"""
solution = '''
SELECT o.id, o.ordered_at
FROM orders o
WHERE EXISTS (
  SELECT 1
  FROM order_items oi
  JOIN products p ON p.id = oi.product_id
  WHERE oi.order_id = o.id AND oi.unit_price < p.price
)
'''
require = ["EXISTS"]
hints = [
  "The subquery needs `order_items` for `unit_price` and `products` for `price`, joined on the product.",
  "Tie it to the outer order with `oi.order_id = o.id`, and test `oi.unit_price < p.price`.",
  "A join from orders would list order 21 three times, once per discounted line. EXISTS lists it once.",
]

[[exercise]]
prompt = """
For every product, show its `name`, its list `price`, and the lowest
`unit_price` it has ever been sold for, on any order. A product that has
never been sold shows NULL.
"""
solution = '''
SELECT p.name, p.price,
       (SELECT MIN(oi.unit_price) FROM order_items oi WHERE oi.product_id = p.id) AS lowest
FROM products p
'''
hints = [
  "A correlated subquery in the SELECT list gives one value per product.",
  "`(SELECT MIN(oi.unit_price) FROM order_items oi WHERE oi.product_id = p.id)`",
  "MIN over no rows is NULL, which is what a product never sold should show.",
]
+++
The subqueries so far stood on their own: `(SELECT AVG(price) FROM products)`
has the same value whatever row the outer query is on. A **correlated
subquery** refers to a column of the outer query's row, so it can give a
different answer for each one:

```sql
SELECT p.name,
       (SELECT count(*) FROM reviews r WHERE r.product_id = p.id) AS reviews
FROM products p;
```

`p.id` belongs to the outer query. For each product, the subquery counts
the reviews of *that* product. A product nobody has reviewed gets 0, since
counting no rows gives 0. A LEFT JOIN with GROUP BY gets the same numbers;
for one extra value per row, the subquery is often easier to read.

Give the outer table an alias and qualify the columns. Inside the
subquery, a bare column name means the subquery's own table first:
`WHERE product_id = id` would compare `reviews.product_id` with
`reviews.id`, which runs without error and counts the wrong thing.

## EXISTS

`EXISTS (subquery)` is true when the subquery returns at least one row,
and false when it returns none. What the subquery selects doesn't matter,
only whether it finds anything, so by convention it selects `1`.

Which customers have ordered something from the Tea category?

```sql
SELECT c.first_name, c.last_name
FROM customers c
WHERE EXISTS (
  SELECT 1
  FROM orders o
  JOIN order_items oi ON oi.order_id = o.id
  JOIN products p ON p.id = oi.product_id
  JOIN categories cat ON cat.id = p.category_id
  WHERE o.customer_id = c.id AND cat.name = 'Tea'
);
```

Read it as "customers for whom there exists an order line, on one of their
orders, for a product in Tea". The subquery can join as many tables as it
needs; the correlation, `o.customer_id = c.id`, ties it to the outer row.

## EXISTS or a join?

Here are the same customers with a plain join:

```sql
SELECT c.first_name, c.last_name
FROM customers c
JOIN orders o ON o.customer_id = c.id
JOIN order_items oi ON oi.order_id = o.id
JOIN products p ON p.id = oi.product_id
JOIN categories cat ON cat.id = p.category_id
WHERE cat.name = 'Tea';
```

Emma comes back three times (she bought two teas on one order and one on
another), and Chloe, Oliver and Isabella twice each. A join returns a row
per match. EXISTS asks a yes-or-no question about each customer, and
returns each one at most once. `SELECT DISTINCT` would hide the repeats,
but it removes rows you never wanted in the first place, and on a big join
that's wasted work.

So: use EXISTS when you only need to know *whether* a match exists. Use a
join when you need columns from the matching rows.

## NOT EXISTS

NOT EXISTS keeps the rows for which the subquery finds nothing. The
products nobody has reviewed:

```sql
SELECT p.name
FROM products p
WHERE NOT EXISTS (SELECT 1 FROM reviews r WHERE r.product_id = p.id);
```

Unlike NOT IN, NOT EXISTS has no NULL trap: the subquery either finds a row
or it doesn't. Here are the customers who never referred anyone, which
NOT IN got wrong in the last lesson:

```sql
SELECT c.first_name, c.last_name
FROM customers c
WHERE NOT EXISTS (SELECT 1 FROM customers x WHERE x.referred_by = c.id);
```

The subquery reads `customers` too, under another alias, much as a self
join does. For a customer nobody names in `referred_by`, it finds no row,
and NULLs in that column change nothing.

> **Tip.** For "rows with no match", NOT EXISTS gives the same answer as a
> LEFT JOIN with `WHERE x.id IS NULL`. Many people prefer NOT EXISTS: it
> reads like the question, and it's safe with NULLs.
