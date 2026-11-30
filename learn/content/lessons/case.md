+++
title = "Choosing values with CASE"
summary = "Pick a value row by row: labels, custom sort orders and conditional counts."

[[exercise]]
prompt = """
Show every product's `name`, its `price`, and a price band: `budget` when
the price is under 10, `standard` from 10 up to (but not including) 20, and
`premium` for 20 or more.
"""
solution = '''
SELECT name, price,
  CASE
    WHEN price < 10 THEN 'budget'
    WHEN price < 20 THEN 'standard'
    ELSE 'premium'
  END AS band
FROM products
'''
hints = [
  "A searched CASE: `CASE WHEN … THEN … WHEN … THEN … ELSE … END`.",
  "The first WHEN that is true wins, so test the lowest band first: `WHEN price < 10 THEN 'budget' WHEN price < 20 THEN 'standard'`.",
  "`CASE WHEN price < 10 THEN 'budget' WHEN price < 20 THEN 'standard' ELSE 'premium' END`",
]

[[exercise]]
prompt = """
List every customer's `first_name`, `last_name` and `country`, with
customers in the USA first, then Canada, then every other country in
alphabetical order. Within a country, sort by last name.
"""
solution = '''
SELECT first_name, last_name, country
FROM customers
ORDER BY
  CASE country
    WHEN 'USA'    THEN 1
    WHEN 'Canada' THEN 2
    ELSE 3
  END,
  country,
  last_name
'''
ordered = true
hints = [
  "ORDER BY can sort on a CASE that turns each country into a number: 1 for the USA, 2 for Canada, 3 for the rest.",
  "The CASE alone puts all the other countries level at 3. Sort on `country` next to put them in alphabetical order, then on `last_name`.",
  "`ORDER BY CASE country WHEN 'USA' THEN 1 WHEN 'Canada' THEN 2 ELSE 3 END, country, last_name`",
]

[[exercise]]
prompt = """
For each category, show its `name`, how many products it has, and how many
of those are out of stock (`stock` is 0). A category with nothing out of
stock should show 0, not NULL.
"""
solution = '''
SELECT c.name,
  COUNT(*) AS products,
  SUM(CASE WHEN p.stock = 0 THEN 1 ELSE 0 END) AS out_of_stock
FROM categories c
JOIN products p ON p.category_id = c.id
GROUP BY c.name
'''
hints = [
  "Join `categories` to `products` and GROUP BY the category name.",
  "Count the out-of-stock ones with `SUM(CASE WHEN p.stock = 0 THEN 1 ELSE 0 END)`, or with `COUNT(*) FILTER (WHERE …)`.",
  "Without the `ELSE 0`, a category with no matches sums nothing but NULLs, and the SUM is NULL.",
]

[[exercise]]
prompt = """
For each category, show its `name`, its revenue from orders placed in 2025,
and its revenue from orders placed in 2026, as three columns. Revenue is
`quantity * unit_price` from `order_items`. Leave out cancelled orders.
"""
solution = '''
SELECT c.name,
  SUM(CASE WHEN o.ordered_at < '2026-01-01'
           THEN oi.quantity * oi.unit_price ELSE 0 END) AS revenue_2025,
  SUM(CASE WHEN o.ordered_at >= '2026-01-01'
           THEN oi.quantity * oi.unit_price ELSE 0 END) AS revenue_2026
FROM categories c
JOIN products p     ON p.category_id = c.id
JOIN order_items oi ON oi.product_id = p.id
JOIN orders o       ON o.id = oi.order_id
WHERE o.status <> 'cancelled'
GROUP BY c.name
'''
hints = [
  "You need four tables: categories, products, order_items and orders. Filter out cancelled orders in WHERE.",
  "Each revenue column is a SUM over a CASE that gives the line's total for the right year and 0 otherwise.",
  "Every order in the shop is from 2025 or 2026: `CASE WHEN o.ordered_at < '2026-01-01' THEN oi.quantity * oi.unit_price ELSE 0 END` is the 2025 one.",
]
+++
Sometimes a value depends on a condition: a label for a price range, a
friendlier word for a status, a 1 for the rows you want to count. **CASE**
is SQL's if-then-else. It is an expression, so it goes anywhere a value
does: in SELECT, WHERE, ORDER BY, GROUP BY, even inside a function call.

## Searched CASE

The general form tests one condition after another:

```sql
SELECT name, stock,
  CASE
    WHEN stock = 0  THEN 'sold out'
    WHEN stock < 10 THEN 'running low'
    ELSE 'plenty'
  END AS stock_level
FROM products;
```

The conditions are tried in order, and the **first one that is true wins**.
That's why `stock < 10` doesn't have to say `AND stock > 0`: a row with
stock 0 never gets that far. Put the narrow cases first. `END` closes the
CASE, and `AS` names the column as usual.

## Simple CASE

When every test compares the same expression with a value, the short form
reads better. It names the expression once, after CASE:

```sql
SELECT id, status,
  CASE status
    WHEN 'placed'    THEN 'Waiting to ship'
    WHEN 'shipped'   THEN 'On its way'
    WHEN 'delivered' THEN 'Arrived'
    ELSE 'Cancelled'
  END AS for_the_customer
FROM orders;
```

The simple form compares with `=`, so it can never match NULL. `WHEN NULL`
is a test that is never true. For NULL, use the searched form with
`IS NULL`:

```sql
SELECT first_name, city,
  CASE city WHEN NULL THEN 'no city' ELSE 'has one' END AS when_null,
  CASE WHEN city IS NULL THEN 'no city' ELSE 'has one' END AS is_null
FROM customers;
```

## No ELSE means NULL

ELSE is optional. A row that matches no WHEN gets NULL:

```sql
SELECT name, stock,
  CASE WHEN stock = 0 THEN 'sold out' END AS note
FROM products;
```

Sometimes that's what you want. Often it's a NULL you didn't plan for, so
when in doubt, write the ELSE.

## A custom sort order

Sorting `status` alphabetically gives cancelled, delivered, placed,
shipped, which is no use to anyone. CASE in ORDER BY turns each status
into a number that sorts the way the business thinks:

```sql
SELECT id, status, ordered_at
FROM orders
ORDER BY
  CASE status
    WHEN 'placed'    THEN 1
    WHEN 'shipped'   THEN 2
    WHEN 'delivered' THEN 3
    ELSE 4
  END,
  id;
```

The CASE only sorts. It isn't in the SELECT list, so it isn't shown. The
`id` after it orders the rows within each status.

## Counting with CASE

CASE inside an aggregate counts or sums only the rows you pick. This is
how you turn rows into columns: one row per customer, with a count for
each status beside it.

```sql
SELECT customer_id,
  COUNT(*) AS orders,
  SUM(CASE WHEN status = 'delivered' THEN 1 ELSE 0 END) AS delivered,
  SUM(CASE WHEN status = 'cancelled' THEN 1 ELSE 0 END) AS cancelled
FROM orders
GROUP BY customer_id;
```

Each row adds 1 to a column when it matches and 0 when it doesn't. The
same trick sums money: `SUM(CASE WHEN … THEN quantity * unit_price ELSE 0
END)` totals only the lines you pick. `COUNT(CASE WHEN … THEN 1 END)` works
too, because COUNT skips the NULL that a CASE with no ELSE gives.

Standard SQL has a tidier way to say the same, **FILTER**, which SQLite
and Postgres support:

```sql
SELECT customer_id,
  COUNT(*) AS orders,
  COUNT(*) FILTER (WHERE status = 'delivered') AS delivered,
  COUNT(*) FILTER (WHERE status = 'cancelled') AS cancelled
FROM orders
GROUP BY customer_id;
```

FILTER works with any aggregate: `SUM(quantity) FILTER (WHERE …)`. Mind
the empty case: a COUNT that matches no rows is 0, but a SUM that matches
none is NULL, with FILTER just as with a CASE that has no ELSE. A SUM over
a CASE with `ELSE 0` is the one that gives 0.

## IIF

For a single two-way choice, SQLite has `IIF(condition, if_true,
if_false)`, which is short for a CASE with one WHEN and an ELSE:

```sql
SELECT name, stock, IIF(stock = 0, 'sold out', 'in stock') AS availability
FROM products;
```

> **Dialects.** CASE is standard and works everywhere. Postgres has no
> `IIF`, so you write the CASE. MySQL spells it `IF(condition, a, b)`, and
> SQL Server has `IIF` too. MySQL has no FILTER clause. There you write the
> CASE, or `SUM(status = 'cancelled')`, since a comparison in MySQL is 1 or
> 0 (that works in SQLite as well).
