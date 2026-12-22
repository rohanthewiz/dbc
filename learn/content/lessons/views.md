+++
title = "Views: saved queries"
summary = "Give a query a name, and select from it as if it were a table."

[[exercise]]
prompt = """
Create a view `tea_products` with the `id`, `name` and `price` of every
product in the Tea category (`category_id` 2). Then show what's in it with
`SELECT * FROM tea_products`.
"""
solution = '''
CREATE VIEW tea_products AS
SELECT id, name, price
FROM products
WHERE category_id = 2;

SELECT * FROM tea_products
'''
require = ["CREATE VIEW"]
verify = "SELECT id, name, price FROM tea_products ORDER BY id"
hints = [
  "`CREATE VIEW tea_products AS`, followed by the SELECT the view stands for.",
  "Then, as a statement of its own, `SELECT * FROM tea_products`.",
]

[[exercise]]
prompt = """
Create a view `low_stock` with the `id`, `name` and `stock` of every
product that isn't discontinued and has fewer than 10 in stock. Then
restock the Burr Grinder (product 12) to 20, and finish with `SELECT * FROM
low_stock` to see that the view has kept up.
"""
solution = '''
CREATE VIEW low_stock AS
SELECT id, name, stock
FROM products
WHERE discontinued = 0 AND stock < 10;

UPDATE products SET stock = 20 WHERE id = 12;

SELECT * FROM low_stock
'''
require = ["CREATE VIEW"]
verify = '''
SELECT id, name, stock FROM low_stock ORDER BY id;
SELECT id, stock FROM products WHERE id = 12;
'''
hints = [
  "Create the view first, as in the last exercise, with `discontinued = 0 AND stock < 10` in its WHERE.",
  "The UPDATE changes `products`, not the view. The view picks the change up by itself the next time it's read.",
]

[[exercise]]
prompt = """
Create a view `monthly_revenue` with two columns: `month`, the month as
`YYYY-MM` (`strftime('%Y-%m', ordered_at)`), and `revenue`, the total of
`quantity * unit_price` over the items of that month's orders, leaving
cancelled orders out. One row per month that has any such order. Finish
with `SELECT month, revenue FROM monthly_revenue`.
"""
solution = '''
CREATE VIEW monthly_revenue AS
SELECT strftime('%Y-%m', o.ordered_at) AS month,
       SUM(oi.quantity * oi.unit_price) AS revenue
FROM orders o
JOIN order_items oi ON oi.order_id = o.id
WHERE o.status <> 'cancelled'
GROUP BY month;

SELECT month, revenue FROM monthly_revenue
'''
require = ["CREATE VIEW"]
verify = "SELECT month, revenue FROM monthly_revenue ORDER BY month"
hints = [
  "Write the SELECT on its own first and run it: `orders` joined to `order_items`, cancelled ones left out, grouped by the month.",
  "Name the columns with AS (`AS month`, `AS revenue`): a query on the view refers to them by those names.",
  "Then put `CREATE VIEW monthly_revenue AS` in front of it.",
]
+++
A **view** is a query with a name. You create it once, then select from it
as if it were a table:

```sql
CREATE VIEW in_stock AS
SELECT id, name, price, stock
FROM products
WHERE stock > 0 AND discontinued = 0;

SELECT * FROM in_stock WHERE price < 10 ORDER BY price;
```

In a SELECT, a view goes anywhere a table can: it can be filtered, sorted,
joined and grouped. Its columns take their names from its query, so give
any computed column an alias.

## A view stores the query, not the rows

A view holds no data of its own. Each time you select from it, its query
runs again on the tables as they are at that moment, so a view is never
out of date:

```sql
CREATE VIEW available AS
SELECT id, name, stock FROM products WHERE stock > 0;

UPDATE products SET stock = 0 WHERE id = 1;

SELECT * FROM available;
```

House Blend's stock went to 0, and it left the view without anyone
touching the view.

That makes a view a cheap way to define an idea once ("in stock",
"revenue", "an active customer") and have every query that uses it agree
on what it means.

## Naming a complex query

Views pay off most for a query you'd otherwise copy from place to place.
Revenue per category takes three joins and a GROUP BY. As a view, it's one
name:

```sql
CREATE VIEW category_revenue AS
SELECT c.name AS category,
       SUM(oi.quantity * oi.unit_price) AS revenue
FROM order_items oi
JOIN orders o     ON o.id = oi.order_id
JOIN products p   ON p.id = oi.product_id
JOIN categories c ON c.id = p.category_id
WHERE o.status <> 'cancelled'
GROUP BY c.name;

SELECT category, revenue
FROM category_revenue
ORDER BY revenue DESC;
```

A query on the view can build on it: `WHERE revenue > 200`, a join to
another table, even another view defined on this one.

## Dropping and changing a view

**DROP VIEW** removes a view. The tables it reads, and their rows, aren't
touched:

```sql
CREATE VIEW cheap AS SELECT id, name, price FROM products WHERE price < 10;

DROP VIEW cheap;
```

To change a view in SQLite, drop it and create it again. `DROP VIEW IF
EXISTS` doesn't fail when there's no such view. Views are listed in
`sqlite_schema` alongside tables, with `type = 'view'` and the query
they stand for:

```sql
CREATE VIEW bargains AS SELECT id, name, price FROM products WHERE price < 8;

SELECT type, name, sql FROM sqlite_schema WHERE type = 'view';
```

> **Dialects.** Postgres and MySQL have `CREATE OR REPLACE VIEW`, which
> changes a view in one statement; SQLite doesn't. A SQLite view is
> read-only (the lesson on triggers shows a way round that), while Postgres
> and MySQL let you INSERT, UPDATE and DELETE through a simple one (a single
> table, no GROUP BY). Postgres also has `CREATE MATERIALIZED VIEW`, which
> does store its rows, and is brought up to date with `REFRESH MATERIALIZED
> VIEW`.
