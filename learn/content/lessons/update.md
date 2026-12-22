+++
title = "Changing rows with UPDATE"
summary = "Change values in rows that are already there, and only in the rows you mean."

[[exercise]]
prompt = """
Mia Johnson (customer 5) has moved to Portland, and has given the shop her
email address, `mia.johnson@example.com`. Update her `city` and `email`.
"""
solution = '''
UPDATE customers
SET city = 'Portland', email = 'mia.johnson@example.com'
WHERE id = 5
'''
verify = '''
SELECT id, email, city FROM customers ORDER BY id;
'''
hints = [
  "One SET can change several columns: `SET city = …, email = …`.",
  "`WHERE id = 5` keeps the change to Mia's row.",
]

[[exercise]]
prompt = """
Brewing gear (`category_id` 3) is going up by 10%. Raise the `price` of
each product in that category by 10%, rounded to 2 decimal places with
`ROUND(…, 2)`.
"""
solution = '''
UPDATE products
SET price = ROUND(price * 1.10, 2)
WHERE category_id = 3
'''
verify = '''
SELECT id, price FROM products ORDER BY id;
'''
hints = [
  "The new value can use the old one: `SET price = price * 1.10`.",
  "Wrap that in `ROUND(…, 2)`, and keep the change to category 3 with WHERE.",
]

[[exercise]]
prompt = """
Products nobody has reviewed yet get 20% off, to tempt buyers. Lower the
`price` of every product that has no row in `reviews` by 20%, rounded to 2
decimal places.
"""
solution = '''
UPDATE products
SET price = ROUND(price * 0.80, 2)
WHERE id NOT IN (SELECT product_id FROM reviews)
'''
verify = '''
SELECT id, price FROM products ORDER BY id;
'''
hints = [
  "Find them first: `SELECT id, name FROM products WHERE id NOT IN (SELECT product_id FROM reviews)`.",
  "Keep that WHERE, and turn the SELECT into `UPDATE products SET price = ROUND(price * 0.80, 2)`.",
]

[[exercise]]
prompt = """
Take the items on placed orders out of stock: lower each product's `stock`
by the total `quantity` of it on orders whose `status` is `placed`.
Products that are on no placed order keep their stock as it is.
"""
solution = '''
UPDATE products
SET stock = products.stock - placed.qty
FROM (
  SELECT oi.product_id, SUM(oi.quantity) AS qty
  FROM order_items oi
  JOIN orders o ON o.id = oi.order_id
  WHERE o.status = 'placed'
  GROUP BY oi.product_id
) AS placed
WHERE placed.product_id = products.id
'''
verify = '''
SELECT id, stock FROM products ORDER BY id;
'''
hints = [
  "Start with a query: each product on a placed order, and its total quantity. Join `order_items` to `orders` and GROUP BY `product_id`.",
  "UPDATE … FROM can join that query in as a subquery: `FROM (…) AS placed WHERE placed.product_id = products.id`.",
  "`SET stock = products.stock - placed.qty`",
]
+++
**UPDATE** changes values in rows that are already in a table. Espresso
Roast (product 5) is sold out, and a delivery of 25 bags has come in:

```sql
UPDATE products
SET stock = 25
WHERE id = 5;

SELECT id, name, stock FROM products WHERE id = 5;
```

**SET** says which column gets which value. **WHERE** says which rows get
it: here one row, found by its primary key. Rows that don't match the WHERE
aren't touched.

One SET can change several columns, separated by commas. Order 30 has
shipped:

```sql
UPDATE orders
SET status = 'shipped', shipped_on = '2026-06-15'
WHERE id = 30;
```

## The new value can use the old one

The right side of `=` can be any expression, and a column in it means that
row's current value. To raise the price of every tea by 10%:

```sql
UPDATE products
SET price = ROUND(price * 1.10, 2)
WHERE category_id = 2;

SELECT id, name, price FROM products WHERE category_id = 2;
```

Each row's new price is worked out from its own old one. `ROUND(…, 2)`
keeps the result to cents: without it, floating-point arithmetic leaves
prices like `10.725000000000001`.

Every expression in a SET sees the row as it was before the UPDATE, so
`SET a = b, b = a` swaps two columns.

> **Dialects.** MySQL is the exception. It applies a single-table UPDATE's
> assignments left to right, and a later one sees the value an earlier one
> just set, so there `SET a = b, b = a` leaves both columns holding `b`.

## Forget the WHERE, change every row

An UPDATE with no WHERE changes every row in the table. It's the classic
expensive mistake in SQL:

```text
UPDATE products SET price = 9.99;   -- every product now costs 9.99
```

There's no undo. (Transactions, in a later chapter, give you one.) So make
this a habit: write the WHERE as a SELECT first, look at the rows it
finds, and only then turn it into the UPDATE.

```sql
SELECT id, name, price
FROM products
WHERE category_id = 2 AND stock < 20;
```

Happy with those rows? Keep the WHERE as it is, and replace `SELECT … FROM
products` with `UPDATE products SET …`.

## A subquery in WHERE

An UPDATE's WHERE can test anything a SELECT's can, subqueries included.
Here every product nobody has ever ordered is marked discontinued:

```sql
UPDATE products
SET discontinued = 1
WHERE id NOT IN (SELECT product_id FROM order_items);

SELECT id, name, discontinued FROM products WHERE discontinued = 1;
```

## UPDATE … FROM

Sometimes the rows to change, or their new values, come from another
table. **UPDATE … FROM** joins one in: FROM names the other table, and the
WHERE says how its rows match the rows being updated. Every Snacks product
gets 5 more in stock:

```sql
UPDATE products
SET stock = stock + 5
FROM categories
WHERE categories.id = products.category_id
  AND categories.name = 'Snacks';
```

The FROM can be a subquery too, which is how you update from a summary:
GROUP BY in the subquery, then match its rows on their key. Make sure each
row being updated matches at most one row of the FROM. If it matches
several, which one sets the value is up to the database.

## A subquery as the new value

The new value can come from a subquery as well, one that refers to the row
being updated. Here the Black Friday order (21) goes back to list prices:

```sql
UPDATE order_items
SET unit_price = (SELECT price FROM products WHERE products.id = order_items.product_id)
WHERE order_id = 21;

SELECT * FROM order_items WHERE order_id = 21;
```

This form works in every database. It has one trap. A row that finds no match
in UPDATE … FROM is left as it was, but here the subquery's value is then
NULL, and NULL is what the column gets (or the UPDATE fails, if the column is
NOT NULL). So use WHERE to leave such rows out, or keep the old value with
`COALESCE((SELECT …), unit_price)`.

> **Dialects.** UPDATE … FROM works in SQLite (3.33 and later) and
> Postgres. MySQL writes the join into the UPDATE itself:
> `UPDATE products p JOIN categories c ON c.id = p.category_id SET p.stock
> = p.stock + 5 WHERE c.name = 'Snacks'`.
