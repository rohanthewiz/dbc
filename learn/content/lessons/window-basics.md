+++
title = "Window functions: OVER"
summary = "Put a total, an average or a count beside every row, without collapsing the rows."

[[exercise]]
prompt = """
Show every product's `name` and `price`, and beside each one the average
price of all the products, rounded to 2 decimal places. Use a window function.
"""
solution = '''
SELECT name, price, ROUND(AVG(price) OVER (), 2) AS avg_price
FROM products
'''
require = ["OVER"]
hints = [
  "`AVG(price)` on its own collapses the rows into one. `OVER ()` makes it a window function, which keeps them.",
  "`ROUND(AVG(price) OVER (), 2)`",
]

[[exercise]]
prompt = """
Show every product's `name`, the `name` of its category, its `price`, and
the average price of the products in its category, rounded to 2 decimal
places. Use a window function.
"""
solution = '''
SELECT p.name, c.name AS category, p.price,
  ROUND(AVG(p.price) OVER (PARTITION BY p.category_id), 2) AS category_avg
FROM products p
JOIN categories c ON c.id = p.category_id
'''
require = ["OVER"]
hints = [
  "Join products to categories for the category's name.",
  "`PARTITION BY` inside the OVER splits the rows into groups, and the average is worked out per group.",
  "`ROUND(AVG(p.price) OVER (PARTITION BY p.category_id), 2)`",
]

[[exercise]]
prompt = """
For every row of `order_items`, show the `order_id`, the `product_id`, the
line's total (`quantity * unit_price`), and the line's share of its whole
order's total, as a percentage rounded to 1 decimal place. Use a window
function.
"""
solution = '''
SELECT order_id, product_id,
  quantity * unit_price AS line_total,
  ROUND(100.0 * quantity * unit_price
        / SUM(quantity * unit_price) OVER (PARTITION BY order_id), 1) AS pct
FROM order_items
'''
require = ["OVER"]
hints = [
  "The order's total is a SUM of line totals per order: `SUM(quantity * unit_price) OVER (PARTITION BY order_id)`.",
  "Divide the line's total by that, with `100.0 *` in front so it isn't integer division, and `ROUND(…, 1)`.",
]

[[exercise]]
prompt = """
List every customer's `first_name`, `last_name` and `joined_on`, with a
fourth column: how many customers had joined by that day, counting the
customer themselves. Show the earliest joiner first. Use a window function.
"""
solution = '''
SELECT first_name, last_name, joined_on,
  COUNT(*) OVER (ORDER BY joined_on) AS joined_so_far
FROM customers
ORDER BY joined_on
'''
ordered = true
require = ["OVER"]
hints = [
  "With an ORDER BY inside OVER, the window is every row up to and including this one.",
  "`COUNT(*) OVER (ORDER BY joined_on)` counts the customers who joined on or before this one's day.",
  "The ORDER BY inside OVER doesn't sort the result. Add `ORDER BY joined_on` at the end too.",
]
+++
An aggregate with GROUP BY squeezes each group into one row. That's what
you want for a report of totals, but often you want the rows **and** the
total: each product beside the average price, each order line beside the
order's total. A **window function** does that. It's an aggregate (or one
of a few special functions) followed by **OVER**:

```sql
SELECT name, price, AVG(price) OVER () AS avg_price
FROM products;
```

All 20 products come back, each with the same average beside it. `OVER
()` says which rows the function looks at, its *window*. Empty
parentheses mean every row of the result.

Because the window value is right there on the row, you can compute with
it. How far each price is from the average, and each product's share of
all the stock:

```sql
SELECT name, price,
  price - AVG(price) OVER () AS above_avg,
  round(100.0 * stock / SUM(stock) OVER (), 1) AS pct_of_stock
FROM products;
```

## The window sees the query's rows

A window function runs on the rows the query has after FROM, WHERE,
GROUP BY and HAVING, just before the ORDER BY. So a WHERE narrows the
window too:

```sql
SELECT name, price,
  AVG(price) OVER () AS window_avg,
  (SELECT AVG(price) FROM products) AS subquery_avg
FROM products
WHERE category_id = 2;
```

The window average is the tea average, because only teas are left. The
subquery is a query of its own and averages every product.

## PARTITION BY

`PARTITION BY` splits the rows into groups, and the function works on
each group separately, the way GROUP BY does. The difference is that the
rows stay:

```sql
SELECT p.name, c.name AS category, p.price,
  AVG(p.price) OVER (PARTITION BY p.category_id) AS category_avg
FROM products p
JOIN categories c ON c.id = p.category_id;
```

Each product is shown beside the average of its own category. Compare it
with the GROUP BY version, which gives one row per category and can't
show the products:

```sql
SELECT category_id, AVG(price) AS category_avg
FROM products
GROUP BY category_id;
```

A window can partition by anything a GROUP BY could. On orders, how many
orders each order's customer has placed in all:

```sql
SELECT id, customer_id, ordered_at,
  COUNT(*) OVER (PARTITION BY customer_id) AS customer_orders
FROM orders;
```

Window functions go in the SELECT list and in ORDER BY. They are worked
out after WHERE, so WHERE can't use them. The next lesson shows the way
around that.

## A first look at ORDER BY inside OVER

Put an ORDER BY inside the OVER and the window changes meaning: it is no
longer the whole partition, but the rows **up to this one** in that order.
A COUNT becomes a running count:

```sql
SELECT id, ordered_at,
  COUNT(*) OVER (ORDER BY ordered_at) AS orders_so_far
FROM orders
ORDER BY ordered_at;
```

The ORDER BY inside OVER decides what the window sees. It doesn't sort the
result, so the query has its own ORDER BY at the end. Running totals, and
how to set the window's edges exactly, are the subject of the last lesson
in this chapter.

> **Dialects.** Window functions are standard, and Postgres, MySQL 8 and
> SQLite (since 3.25) write them the same way. MySQL 5.7 doesn't have
> them.
